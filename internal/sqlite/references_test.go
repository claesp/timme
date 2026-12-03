//go:build integration

package sqlite_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"timme/internal/app"
	"timme/internal/domain"
	"timme/internal/sqlite"
)

func TestReferenceIDsAndUserProfiles(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "timme.db")
	store := openStore(t, path)
	alice, bob := app.New(store, "alice"), app.New(store, "bob")
	if err := alice.AddCustomer(t.Context(), "Acme", "ac01"); err != nil {
		t.Fatal(err)
	}
	customers, err := bob.Customers(t.Context())
	if err != nil || len(customers) != 1 || customers[0].ReferenceID != "AC01" {
		t.Fatalf("customer ID: %+v %v", customers, err)
	}
	if err := bob.AddProject(t.Context(), domain.Project{CustomerID: customers[0].ID, Name: "Work"}); err != nil {
		t.Fatal(err)
	}
	projects, err := alice.Projects(t.Context())
	if err != nil || len(projects) != 1 || len(projects[0].ReferenceID) != 4 {
		t.Fatalf("generated project ID: %+v %v", projects, err)
	}
	customer := customers[0]
	customer.ReferenceID = "NEW1"
	if err := alice.UpdateCustomer(t.Context(), customer); err != nil {
		t.Fatal(err)
	}
	project := projects[0]
	project.ReferenceID = "NEW2"
	if err := alice.UpdateProject(t.Context(), project); err != nil {
		t.Fatal(err)
	}
	if err := bob.AddCustomer(t.Context(), "Duplicate ID", "new1"); !errors.Is(err, domain.ErrDuplicateReferenceID) {
		t.Fatalf("duplicate customer ID: %v", err)
	}
	if err := bob.AddProject(t.Context(), domain.Project{
		CustomerID: customer.ID, Name: "Duplicate ID", ReferenceID: "new2",
	}); !errors.Is(err, domain.ErrDuplicateReferenceID) {
		t.Fatalf("duplicate project ID: %v", err)
	}
	initial, err := alice.Profile(t.Context())
	if err != nil || len(initial.ID) != 4 || initial.TimeInterval != 0 {
		t.Fatalf("initial user ID: %+v %v", initial, err)
	}
	if again, err := alice.Profile(t.Context()); err != nil || again != initial {
		t.Fatalf("user ID must remain stable: %+v %v", again, err)
	}
	bobProfile, err := bob.Profile(t.Context())
	if err != nil || bobProfile.ID == initial.ID {
		t.Fatalf("separate user profiles: %+v %v", bobProfile, err)
	}
	if err := alice.SaveEntry(t.Context(), domain.Entry{ProjectID: project.ID, Date: "2026-11-18", Start: "08:00", End: "09:00"}); err != nil {
		t.Fatal(err)
	}
	if err := alice.SaveProfile(t.Context(), domain.UserProfile{ID: "a123", TimeInterval: 30}); err != nil {
		t.Fatal(err)
	}
	if err := bob.SaveProfile(t.Context(), domain.UserProfile{ID: "A123"}); !errors.Is(err, domain.ErrDuplicateReferenceID) {
		t.Fatalf("duplicate user ID: %v", err)
	}
	second := openStore(t, path)
	if got, err := app.New(second, "alice").Profile(t.Context()); err != nil || got.ID != "A123" || got.TimeInterval != 30 {
		t.Fatalf("persistent profile: %+v %v", got, err)
	}
	if got, err := bob.Profile(t.Context()); err != nil || got != bobProfile {
		t.Fatalf("private profile: %+v %v", got, err)
	}
	month := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if got, err := alice.Entries(t.Context(), month); err != nil || len(got) != 1 || got[0].ProjectID != project.ID {
		t.Fatalf("ID changes must retain entry ownership: %+v %v", got, err)
	}
	if got, err := bob.Entries(t.Context(), month); err != nil || len(got) != 0 {
		t.Fatalf("ID changes must not grant access: %+v %v", got, err)
	}
}

func TestOldDevelopmentDatabaseIsRejectedWithoutUpgrade(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := db.ExecContext(t.Context(), "CREATE TABLE customer (id INTEGER PRIMARY KEY, name TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "INSERT INTO customer(name) VALUES('Keep this record')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "PRAGMA user_version=1"); err != nil {
		t.Fatal(err)
	}
	rejected, err := sqlite.Open(t.Context(), path)
	if rejected != nil {
		if err := rejected.Close(); err != nil {
			t.Error(err)
		}
	}
	if !errors.Is(err, sqlite.ErrIncompatibleSchema) {
		t.Fatalf("old database must require recreation: %v", err)
	}
	var name string
	if err := db.QueryRowContext(t.Context(), "SELECT name FROM customer").Scan(&name); err != nil || name != "Keep this record" {
		t.Fatalf("old data must remain unchanged: %q %v", name, err)
	}
	var revision int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("old database must not be upgraded: %d %v", revision, err)
	}
}

func TestReportsKeepUserAndPeriodBoundaries(t *testing.T) {
	t.Parallel()
	store, _, project := catalogForDeletion(t, filepath.Join(t.TempDir(), "timme.db"))
	alice, bob := app.New(store, "alice"), app.New(store, "bob")
	entry := domain.Entry{ProjectID: project.ID, Date: "2026-11-18", Start: "08:00", End: "09:00"}
	if err := alice.SaveEntry(t.Context(), entry); err != nil {
		t.Fatal(err)
	}
	entry.End = "12:00"
	if err := bob.SaveEntry(t.Context(), entry); err != nil {
		t.Fatal(err)
	}
	if err := alice.SaveProfile(t.Context(), domain.UserProfile{ID: "A001"}); err != nil {
		t.Fatal(err)
	}
	period := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name    string
		service *app.Service
		minutes int
	}{{"alice", alice, 60}, {"bob", bob, 240}} {
		report, err := test.service.Report(t.Context(), domain.ProjectReport, period)
		if err != nil || report.Minutes != test.minutes || report.Entries != 1 || len(report.Rows) != 1 {
			t.Fatalf("private report %s: %+v %v", test.name, report, err)
		}
	}
	entry.Date, entry.End = "9999-12-31", "08:30"
	if err := alice.SaveEntry(t.Context(), entry); err != nil {
		t.Fatal(err)
	}
	report, err := alice.Report(t.Context(), domain.YearReport, time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil || report.Minutes != 30 || report.Entries != 1 {
		t.Fatalf("final supported date must appear in reports: %+v %v", report, err)
	}
}
