//go:build integration

package server_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	charmssh "github.com/charmbracelet/ssh"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/crypto/ssh"

	"timme/internal/app"
	"timme/internal/domain"
	"timme/internal/server"
	"timme/internal/sqlite"
)

type screen struct {
	mu   sync.Mutex
	data bytes.Buffer
}

type cancelOnListen struct{ cancel context.CancelFunc }

func (w cancelOnListen) Write(data []byte) (int, error) {
	if bytes.Contains(data, []byte("server listening")) {
		w.cancel()
	}
	return len(data), nil
}

func closeResource(t *testing.T, resource io.Closer) {
	t.Helper()
	if err := resource.Close(); err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
		t.Error(err)
	}
}

func (s *screen) Write(data []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data.Write(data)
}
func (s *screen) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.data.String() }

func signer(t *testing.T) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func eventually(t *testing.T, predicate func() bool) {
	t.Helper()
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		if predicate() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatal("timed out waiting for SSH application")
		case <-tick.C:
		}
	}
}

func TestServerSSHWorkflow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keys := filepath.Join(dir, "keys")
	if err := os.Mkdir(keys, 0700); err != nil {
		t.Fatal(err)
	}
	aliceKey, wrongKey := signer(t), signer(t)
	if err := os.WriteFile(filepath.Join(keys, "alice"), ssh.MarshalAuthorizedKey(aliceKey.PublicKey()), 0600); err != nil {
		t.Fatal(err)
	}
	store, err := sqlite.Open(t.Context(), filepath.Join(dir, "timme.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	service := app.New(store, "alice")
	if err := service.AddCustomer(t.Context(), "Acme", ""); err != nil {
		t.Fatal(err)
	}
	cs, err := service.Customers(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AddProject(t.Context(), domain.Project{CustomerID: cs[0].ID, Name: "Consulting"}); err != nil {
		t.Fatal(err)
	}
	ps, err := service.Projects(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defaults := domain.Defaults{ProjectID: ps[0].ID, Start: "08:00", End: "16:00", Comment: "SSH workflow"}
	if err := service.SaveDefaults(t.Context(), defaults); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, closeAuth, err := server.New(server.Config{Address: "127.0.0.1:0", HostKey: filepath.Join(dir, "host_key"), AuthorizedKeys: keys, Timezone: "UTC"}, store, logger)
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
	address := listener.Addr().String()
	hostKey := srv.HostSigners[0].PublicKey()
	connect := func(user string, key ssh.Signer) (*ssh.Client, error) {
		return ssh.Dial("tcp", address, &ssh.ClientConfig{User: user, Auth: []ssh.AuthMethod{ssh.PublicKeys(key)}, HostKeyCallback: ssh.FixedHostKey(hostKey), Timeout: 5 * time.Second})
	}
	for _, tt := range []struct {
		name, user string
		key        ssh.Signer
	}{
		{"wrong key", "alice", wrongKey}, {"unknown user", "bob", aliceKey}, {"username path", "../alice", aliceKey},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, err := connect(tt.user, tt.key)
			if err == nil {
				closeResource(t, client)
				t.Fatal("unauthorized connection succeeded")
			}
		})
	}
	client, err := connect("alice", aliceKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeResource(t, client) })
	for _, name := range []string{"command", "no terminal", "subsystem"} {
		t.Run(name, func(t *testing.T) {
			session, err := client.NewSession()
			if err != nil {
				t.Fatal(err)
			}
			defer closeResource(t, session)
			switch name {
			case "command":
				if err := session.Run("uname -a"); err == nil {
					t.Fatal("remote command accepted")
				}
			case "no terminal":
				if err := session.Shell(); err == nil {
					t.Fatal("shell without a terminal accepted")
				}
			case "subsystem":
				if err := session.RequestSubsystem("sftp"); err == nil {
					t.Fatal("subsystem accepted")
				}
			}
		})
	}
	if conn, err := client.Dial("tcp", "127.0.0.1:22"); err == nil {
		closeResource(t, conn)
		t.Fatal("port forwarding accepted")
	}
	session, err := client.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	defer closeResource(t, session)
	var output screen
	defer func() {
		if t.Failed() {
			t.Logf("terminal output: %q", output.String())
		}
	}()
	session.Stdout = &output
	session.Stderr = &output
	input, err := session.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := session.RequestPty("xterm", 24, 80, ssh.TerminalModes{ssh.ECHO: 0}); err != nil {
		t.Fatal(err)
	}
	if err := session.Shell(); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Select an option.") })
	if !strings.Contains(output.String(), "WORKSPACE") || strings.Contains(output.String(), "No entries.") {
		t.Fatal("SSH must start with the Workspace menu alone")
	}
	if !regexp.MustCompile("\x1b\\[[0-9;]+m").MatchString(output.String()) {
		t.Fatal("a color-capable SSH terminal must receive color styles")
	}
	backToMenu := func(title string) {
		t.Helper()
		before := strings.Count(output.String(), title)
		if _, err := io.WriteString(input, "\x1b"); err != nil {
			t.Fatal(err)
		}
		eventually(t, func() bool { return strings.Count(output.String(), title) > before })
	}
	openNavigator := func() {
		t.Helper()
		before := strings.Count(output.String(), "QUICK NAVIGATOR")
		if _, err := io.WriteString(input, "\x1b[17~"); err != nil {
			t.Fatal(err)
		}
		eventually(t, func() bool { return strings.Count(output.String(), "QUICK NAVIGATOR") > before })
	}
	quickPath := func(path string) {
		t.Helper()
		openNavigator()
		if _, err := io.WriteString(input, path+"\r"); err != nil {
			t.Fatal(err)
		}
	}
	openNavigator()
	if _, err := io.WriteString(input, "5."); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		text := ansi.Strip(output.String())
		return strings.Contains(text, "[5.1]  Entry defaults") && strings.Contains(text, "[5.2]  User")
	})
	if _, err := io.WriteString(input, "\x151.1\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Calendar) has no submenu") })
	if _, err := io.WriteString(input, "\x151\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "No entries.") })
	if _, err := io.WriteString(input, "\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "New entry for") })
	// Shift+Tab selects the previous field. Tab returns to Save.
	if _, err := io.WriteString(input, "\x1b[Z\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		entries, err := service.Entries(t.Context(), time.Now().UTC())
		return err == nil && len(entries) == 1 && entries[0].Comment == defaults.Comment && entries[0].Start == defaults.Start
	})
	eventually(t, func() bool { return strings.Contains(output.String(), "Saved.") })
	// Focus the daily entries list, move within its bounds, and edit its entry.
	if _, err := io.WriteString(input, "\t\x1b[B\x1b[A\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Edit entry for") })
	listHelpCount := strings.Count(ansi.Strip(output.String()), "Tab calendar")
	if _, err := io.WriteString(input, "\x1b"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		return strings.Count(ansi.Strip(output.String()), "Tab calendar") > listHelpCount
	})
	if _, err := io.WriteString(input, "v"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Row 1/1") })
	savedCount := strings.Count(output.String(), "Saved.")
	// Move to Comment, edit that cell, and apply the change through SSH.
	if _, err := io.WriteString(input, "\x1b[C\x1b[C\x1b[C\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "EDITING") })
	if _, err := io.WriteString(input, "\x15Edited through SSH\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		values, err := service.Entries(t.Context(), time.Now().UTC())
		return err == nil && len(values) == 1 && values[0].Comment == "Edited through SSH"
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	// Insert a second row and change its date before saving the defaults.
	if _, err := io.WriteString(input, "a"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "DRAFT") })
	// The new start is 16:00, the previous end. End receives focus because
	// its default also equals 16:00. Set a later end before editing the date.
	if _, err := io.WriteString(input, "\r\x1517:00\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Draft updated.") })
	if _, err := io.WriteString(input, "\x1b[C\x1b[C\r"); err != nil {
		t.Fatal(err)
	}
	nextDate := time.Now().UTC().AddDate(0, 0, 1)
	if _, err := io.WriteString(input, "\x15"+nextDate.Format("2006-01-02")+"\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Draft updated.") })
	savedCount = strings.Count(output.String(), "Saved.")
	if _, err := io.WriteString(input, "\x13"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		values, err := service.Entries(t.Context(), nextDate)
		if err != nil {
			return false
		}
		for _, value := range values {
			if value.Date == nextDate.Format("2006-01-02") && value.Comment == defaults.Comment && value.Start == defaults.End && value.End == "17:00" {
				return true
			}
		}
		return false
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	if _, err := io.WriteString(input, "d"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Delete entry?") })
	savedCount = strings.Count(output.String(), "Saved.")
	// Enter first cancels. A second delete requires a new modal and an
	// explicit move from Cancel to Delete before Enter removes the row.
	if _, err := io.WriteString(input, "\rd\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		values, err := service.Entries(t.Context(), nextDate)
		if err != nil {
			return false
		}
		for _, value := range values {
			if value.Date == nextDate.Format("2006-01-02") {
				return false
			}
		}
		return true
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	currentMonth := time.Date(nextDate.Year(), nextDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	currentHeader := "Entries · " + currentMonth.Format("January 2006")
	previousHeader := "Entries · " + currentMonth.AddDate(0, -1, 0).Format("January 2006")
	previousCount := strings.Count(output.String(), previousHeader)
	emptyCount := strings.Count(output.String(), "No entries.")
	rowCount := strings.Count(output.String(), "Row 1/1")
	if _, err := io.WriteString(input, "\x1b[1;2A"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		text := output.String()
		dataChanged := strings.Count(text, "No entries.") > emptyCount || strings.Count(text, "Row 1/1") > rowCount
		return strings.Count(text, previousHeader) > previousCount && dataChanged
	})
	currentCount := strings.Count(output.String(), currentHeader)
	emptyCount = strings.Count(output.String(), "No entries.")
	rowCount = strings.Count(output.String(), "Row 1/1")
	if _, err := io.WriteString(input, "\x1b[1;2B"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		text := output.String()
		dataChanged := strings.Count(text, "No entries.") > emptyCount || strings.Count(text, "Row 1/1") > rowCount
		return strings.Count(text, currentHeader) > currentCount && dataChanged
	})
	backToMenu("WORKSPACE")
	if _, err := io.WriteString(input, "p"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Shared projects") })
	if _, err := io.WriteString(input, "\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Edit a shared project") })
	if _, err := io.WriteString(input, "\x15Advisory\t\tAlex <alex@example.org>\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		projects, err := service.Projects(t.Context())
		if err != nil || len(projects) != 1 {
			return false
		}
		return projects[0].ID == defaults.ProjectID && projects[0].Name == "Advisory" &&
			projects[0].Contact == "Alex <alex@example.org>"
	})
	eventually(t, func() bool { return strings.Contains(output.String(), "Acme / Advisory") })
	savedCount = strings.Count(output.String(), "Saved.")
	backToMenu("WORKSPACE")
	if _, err := io.WriteString(input, "c"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Shared customers") })
	if _, err := io.WriteString(input, "\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Edit a shared customer") })
	if _, err := io.WriteString(input, "\x15Aster\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		customers, err := service.Customers(t.Context())
		return err == nil && len(customers) == 1 && customers[0].ID == cs[0].ID && customers[0].Name == "Aster"
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	if _, err := io.WriteString(input, "d"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Delete customer?") })
	if _, err := io.WriteString(input, "y"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), domain.ErrCustomerHasProjects.Error()) })
	// Cancel the refusal, then load a new empty project created by another session.
	if err := service.AddProject(t.Context(), domain.Project{CustomerID: cs[0].ID, Name: "Disposable"}); err != nil {
		t.Fatal(err)
	}
	customerHelpCount := strings.Count(output.String(), "edit customer")
	if _, err := io.WriteString(input, "\x1b"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Count(output.String(), "edit customer") > customerHelpCount })
	backToMenu("WORKSPACE")
	if _, err := io.WriteString(input, "p"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Aster / Disposable") })
	if _, err := io.WriteString(input, "\x1b[Bd"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "Delete project?") })
	savedCount = strings.Count(output.String(), "Saved.")
	if _, err := io.WriteString(input, "\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		projects, err := service.Projects(t.Context())
		return err == nil && len(projects) == 1 && projects[0].ID == defaults.ProjectID
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	backToMenu("WORKSPACE")
	if _, err := io.WriteString(input, "5"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		return strings.Contains(output.String(), "SETTINGS") && strings.Contains(ansi.Strip(output.String()), "> [1]  Entry defaults")
	})
	openNavigator()
	// Complete Settings, select User with the arrows, and complete its leaf path.
	if _, err := io.WriteString(input, "5\t\x1b[B\x1b[A\x1b[B\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		return strings.Contains(output.String(), "Your user settings") && strings.Contains(output.String(), "SSH user  alice")
	})
	settingsCount := strings.Count(output.String(), "SETTINGS")
	savedCount = strings.Count(output.String(), "Saved.")
	if _, err := io.WriteString(input, "\x15U9A1\t\r\x1b[B\x1b[B\r\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		profile, err := service.Profile(t.Context())
		return err == nil && profile.ID == "U9A1" && profile.TimeInterval == 15
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	savedCount = strings.Count(output.String(), "Saved.")
	// Select Start in entry defaults and increase it by the saved interval.
	eventually(t, func() bool { return strings.Count(output.String(), "SETTINGS") > settingsCount })
	settingsCount = strings.Count(output.String(), "SETTINGS")
	quickPath("5.1")
	eventually(t, func() bool { return strings.Contains(output.String(), "Your entry defaults") })
	if _, err := io.WriteString(input, "\x1b[Z\x1b[Z\x1b[Z\x1b[C\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		updated, err := service.Defaults(t.Context())
		return err == nil && updated.Start == "08:15" && updated.End == defaults.End
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	eventually(t, func() bool { return strings.Count(output.String(), "SETTINGS") > settingsCount })
	// Restore manual times, then edit both defaults without Enter submitting them.
	userCount := strings.Count(output.String(), "Your user settings")
	quickPath("5.2")
	eventually(t, func() bool { return strings.Count(output.String(), "Your user settings") > userCount })
	savedCount = strings.Count(output.String(), "Saved.")
	settingsCount = strings.Count(output.String(), "SETTINGS")
	if _, err := io.WriteString(input, "\t\r\x1b[A\x1b[A\r\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		profile, err := service.Profile(t.Context())
		return err == nil && profile.TimeInterval == 0
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	eventually(t, func() bool { return strings.Count(output.String(), "SETTINGS") > settingsCount })
	defaultsCount := strings.Count(output.String(), "Your entry defaults")
	quickPath("5.1")
	eventually(t, func() bool { return strings.Count(output.String(), "Your entry defaults") > defaultsCount })
	savedCount = strings.Count(output.String(), "Saved.")
	settingsCount = strings.Count(output.String(), "SETTINGS")
	if _, err := io.WriteString(input, "\x1b[Z\x1b[Z\x1b[Z\r09:07\t\r17:13\t\t\r"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		updated, err := service.Defaults(t.Context())
		return err == nil && updated.Start == "09:07" && updated.End == "17:13"
	})
	eventually(t, func() bool { return strings.Count(output.String(), "Saved.") > savedCount })
	eventually(t, func() bool { return strings.Count(output.String(), "SETTINGS") > settingsCount })
	backToMenu("WORKSPACE")
	if _, err := io.WriteString(input, "6"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return strings.Contains(output.String(), "REPORTS") })
	if _, err := io.WriteString(input, "1"); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool {
		text := output.String()
		return strings.Contains(text, "Reports · Year") && strings.Contains(text, "Total 8h00m") && strings.Contains(text, "User ID U9A1")
	})
	if _, err := io.WriteString(input, "q"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- session.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("session did not disconnect")
	}
	// Revocation affects new connections without restarting the server.
	if err := os.Remove(filepath.Join(keys, "alice")); err != nil {
		t.Fatal(err)
	}
	if revoked, err := connect("alice", aliceKey); err == nil {
		closeResource(t, revoked)
		t.Fatal("revoked key accepted")
	}
}

func TestRunCancellation(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"before startup", "during startup"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if name == "before startup" {
				cancel()
			}
			srv := &charmssh.Server{Addr: "127.0.0.1:0"}
			logger := slog.New(slog.NewTextHandler(cancelOnListen{cancel: cancel}, nil))
			if err := server.Run(ctx, srv, logger); err != nil {
				t.Fatalf("shutdown: %v", err)
			}
		})
	}
}
