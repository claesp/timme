//go:build integration

package server_test

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	charmssh "github.com/charmbracelet/ssh"
	"golang.org/x/crypto/ssh"

	"timme/internal/app"
	"timme/internal/domain"
	"timme/internal/server"
	"timme/internal/sqlite"
)

func TestSSHExports(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keys := filepath.Join(dir, "keys")
	if err := os.Mkdir(keys, 0700); err != nil {
		t.Fatal(err)
	}
	key := signer(t)
	for _, user := range []string{"alice", "bob"} {
		if err := os.WriteFile(filepath.Join(keys, user), ssh.MarshalAuthorizedKey(key.PublicKey()), 0600); err != nil {
			t.Fatal(err)
		}
	}
	store, err := sqlite.Open(t.Context(), filepath.Join(dir, "timme.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeResource(t, store) })
	service := app.New(store, "alice")
	for _, customer := range []domain.Customer{{Name: "Acme Ltd", ReferenceID: "C001"}, {Name: "Beta", ReferenceID: "C002"}} {
		if err := service.AddCustomer(t.Context(), customer.Name, customer.ReferenceID); err != nil {
			t.Fatal(err)
		}
	}
	customers, err := service.Customers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AddProject(t.Context(), domain.Project{
		CustomerID: customers[0].ID, Name: "Consulting", ReferenceID: "P001",
	}); err != nil {
		t.Fatal(err)
	}
	if err := service.AddProject(t.Context(), domain.Project{
		CustomerID: customers[1].ID, Name: "Consulting", ReferenceID: "P002",
	}); err != nil {
		t.Fatal(err)
	}
	projects, err := service.Projects(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.SaveProfile(t.Context(), domain.UserProfile{ID: "A001"}); err != nil {
		t.Fatal(err)
	}
	for _, date := range []string{"2025-12-31", "2026-01-01", "2026-12-01", "2026-12-31", "2027-01-01"} {
		if err := service.SaveEntry(t.Context(), domain.Entry{ProjectID: projects[0].ID, Date: date, Start: "08:00", End: "09:30", Comment: "Planning, review"}); err != nil {
			t.Fatal(err)
		}
	}
	srv, closeAuth, err := server.New(server.Config{Address: "127.0.0.1:0", HostKey: filepath.Join(dir, "host_key"), AuthorizedKeys: keys, Timezone: "UTC"}, store, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := closeAuth(); err != nil {
			t.Error(err)
		}
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Error(err)
		}
		if err := <-result; err != nil && !errors.Is(err, charmssh.ErrServerClosed) {
			t.Error(err)
		}
	})
	connect := func(user string) *ssh.Client {
		t.Helper()
		client, err := ssh.Dial("tcp", listener.Addr().String(), &ssh.ClientConfig{User: user, Auth: []ssh.AuthMethod{ssh.PublicKeys(key)}, HostKeyCallback: ssh.FixedHostKey(srv.HostSigners[0].PublicKey()), Timeout: 5 * time.Second})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { closeResource(t, client) })
		return client
	}
	alice, bob := connect("alice"), connect("bob")
	run := func(t *testing.T, client *ssh.Client, command string) (string, string, error) {
		t.Helper()
		session, err := client.NewSession()
		if err != nil {
			t.Fatal(err)
		}
		defer closeResource(t, session)
		var stdout, stderr bytes.Buffer
		session.Stdout, session.Stderr = &stdout, &stderr
		err = session.Run(command)
		return stdout.String(), stderr.String(), err
	}
	for _, test := range []struct {
		command string
		rows    int
	}{
		{"export entries --period 2026", 3},
		{"export entries --period 2026-12", 2},
		{"export entries --period 2026-12-31", 1},
		{"export entries --period 2026-11", 0},
		{"export entries --period 2026 --customer 'Acme Ltd'", 3},
		{"export entries --period 2026 --customer c001", 3},
		{"export entries --period 2026 --project p001", 3},
		{"export entries --period 2026 --project P002", 0},
		{"export entries --period 2026 --customer Beta", 0},
	} {
		t.Run(test.command, func(t *testing.T) {
			stdout, stderr, err := run(t, alice, test.command)
			if err != nil || stderr != "" || strings.Count(stdout, "\n") != test.rows+1 {
				t.Fatalf("output=%q, stderr=%q, error=%v", stdout, stderr, err)
			}
			if !strings.HasPrefix(stdout, "user_id,username,date,") || strings.Contains(stdout, "\x1b") || strings.Contains(stdout, "\r") {
				t.Fatalf("invalid CSV output: %q", stdout)
			}
			if test.rows > 0 && !strings.Contains(stdout, "A001,alice,") {
				t.Fatalf("missing identity: %q", stdout)
			}
		})
	}
	for _, command := range []string{
		"export entries", "export entries --period 2026-02-29", "export entries --period 2026 --format pdf",
		"export entries --period 2026 --project missing", "export entries --period 2026 --customer missing",
		"export entries --period 2026 --project Consulting", "export entries --period 2026 --project P001 --customer C001",
		"export entries --period 2026 --project ''", "export entries --period 2026 --customer ' '",
		"export entries --period 2026 --user bob", "export entries --month 2026-12", "export entries --period '2026",
		"export entries --period 2026 ; uname -a",
	} {
		t.Run(command, func(t *testing.T) {
			stdout, stderr, err := run(t, alice, command)
			var exit *ssh.ExitError
			if !errors.As(err, &exit) || exit.ExitStatus() != 2 || stdout != "" || !strings.HasPrefix(stderr, "Error:") {
				t.Fatalf("output=%q, stderr=%q, error=%v", stdout, stderr, err)
			}
		})
	}
	stdout, stderr, err := run(t, bob, "export entries --period 2026")
	if err != nil || stderr != "" || strings.Count(stdout, "\n") != 1 || strings.Contains(stdout, "alice") {
		t.Fatalf("owner isolation: output=%q, stderr=%q, error=%v", stdout, stderr, err)
	}
	stdout, stderr, err = run(t, alice, "export entries --period 2026-12 --project P001 --format text")
	if err != nil || stderr != "" || stdout != strings.ToUpper(stdout) || !strings.Contains(stdout, "TOTAL HOURS: 3:00") || strings.Contains(stdout, "\x1b") {
		t.Fatalf("text: output=%q, stderr=%q, error=%v", stdout, stderr, err)
	}
	for _, id := range []string{"A001", "C001", "P001", "USER ID", "C-ID", "P-ID"} {
		if strings.Contains(stdout, id) {
			t.Errorf("text report contains ID %q", id)
		}
	}
	stdout, stderr, err = run(t, alice, "export entries --period 2026-12 --customer C001 --format text")
	if err != nil || stderr != "" || !strings.Contains(stdout, "FILTER: CUSTOMER ACME LTD") || strings.Contains(stdout, "C001") {
		t.Fatalf("customer filter: output=%q, stderr=%q, error=%v", stdout, stderr, err)
	}
	t.Run("export with terminal rejected", func(t *testing.T) {
		session, err := alice.NewSession()
		if err != nil {
			t.Fatal(err)
		}
		defer closeResource(t, session)
		if err := session.RequestPty("xterm", 24, 80, ssh.TerminalModes{}); err != nil {
			t.Fatal(err)
		}
		if err := session.Run("export entries --period 2026"); err == nil {
			t.Fatal("export accepted with terminal transformations")
		}
	})
}
