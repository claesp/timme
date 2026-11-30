//go:build integration

package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"timme/internal/app"
	"timme/internal/domain"
	"timme/internal/sqlite"
)

func openStore(t *testing.T, path string) *sqlite.Store {
	t.Helper()
	store, err := sqlite.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func TestStoreSharedCatalogAndPrivateRecords(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "timme.db")
	store := openStore(t, path)
	alice, bob := app.New(store, "alice"), app.New(store, "bob")
	ctx := t.Context()
	if err := alice.AddCustomer(ctx, "Acme"); err != nil {
		t.Fatal(err)
	}
	customers, err := bob.Customers(ctx)
	if err != nil || len(customers) != 1 {
		t.Fatalf("shared customers: %v %v", customers, err)
	}
	if err := bob.AddProject(ctx, customers[0].ID, "Development"); err != nil {
		t.Fatal(err)
	}
	projects, err := alice.Projects(ctx)
	if err != nil || len(projects) != 1 {
		t.Fatalf("shared projects: %v %v", projects, err)
	}
	d := domain.Defaults{ProjectID: projects[0].ID, Start: "08:00", End: "16:00", Comment: "Consulting"}
	if err := alice.SaveDefaults(ctx, d); err != nil {
		t.Fatal(err)
	}
	bobDefaults, err := bob.Defaults(ctx)
	if err != nil || bobDefaults != domain.InitialDefaults() {
		t.Fatalf("private defaults: %v %v", bobDefaults, err)
	}
	e := domain.Entry{Date: "2026-11-18", ProjectID: d.ProjectID, Start: d.Start, End: d.End, Comment: d.Comment}
	if err := alice.SaveEntry(ctx, e); err != nil {
		t.Fatal(err)
	}
	month := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	aliceEntries, err := alice.Entries(ctx, month)
	if err != nil || len(aliceEntries) != 1 {
		t.Fatalf("alice entries: %v %v", aliceEntries, err)
	}
	if entries, err := bob.Entries(ctx, month); err != nil || len(entries) != 0 {
		t.Fatalf("private entries: %v %v", entries, err)
	}
	stolen := aliceEntries[0]
	stolen.Comment = "tampered"
	if err := bob.SaveEntry(ctx, stolen); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-user edit: %v", err)
	}
	if err := bob.DeleteEntry(ctx, stolen.ID, stolen.Revision); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("cross-user delete: %v", err)
	}
	if err := bob.SaveEntry(ctx, e); err != nil {
		t.Fatalf("different users can overlap: %v", err)
	}
	second := openStore(t, path)
	loaded, err := app.New(second, "alice").Defaults(ctx)
	if err != nil || loaded != d {
		t.Fatalf("persistent defaults: %v %v", loaded, err)
	}
	if entries, err := app.New(second, "alice").Entries(ctx, month); err != nil || len(entries) != 1 || entries[0].Comment != "Consulting" {
		t.Fatalf("persistent entries: %v %v", entries, err)
	}
	if err := bob.AddCustomer(ctx, "Beta"); err != nil {
		t.Fatal(err)
	}
	customers, err = bob.Customers(ctx)
	if err != nil || len(customers) != 2 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	project := projects[0]
	project.Name, project.CustomerID = " Advisory ", customers[1].ID
	if err := bob.UpdateProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	alice = app.New(second, "alice")
	projects, err = alice.Projects(ctx)
	if err != nil || len(projects) != 1 || projects[0].ID != project.ID || projects[0].Name != "Advisory" || projects[0].CustomerName != "Beta" {
		t.Fatalf("shared project update: %v %v", projects, err)
	}
	if loaded, err := alice.Defaults(ctx); err != nil || loaded != d {
		t.Fatalf("project edit must retain defaults: %v %v", loaded, err)
	}
	if loaded, err := alice.Entries(ctx, month); err != nil || len(loaded) != 1 || loaded[0] != aliceEntries[0] {
		t.Fatalf("project edit must retain entries: %v %v", loaded, err)
	}
	customer := customers[1]
	customer.Name = " Bravo "
	if err := bob.UpdateCustomer(ctx, customer); err != nil {
		t.Fatal(err)
	}
	customers, err = alice.Customers(ctx)
	if err != nil || len(customers) != 2 || customers[1].ID != customer.ID || customers[1].Name != "Bravo" {
		t.Fatalf("shared customer update: %v %v", customers, err)
	}
	renamedProjects, err := alice.Projects(ctx)
	expectedProject := projects[0]
	expectedProject.CustomerName = "Bravo"
	if err != nil || len(renamedProjects) != 1 || renamedProjects[0] != expectedProject {
		t.Fatalf("customer edit must retain projects: %v %v", renamedProjects, err)
	}
	if loaded, err := alice.Defaults(ctx); err != nil || loaded != d {
		t.Fatalf("customer edit must retain defaults: %v %v", loaded, err)
	}
	if loaded, err := alice.Entries(ctx, month); err != nil || len(loaded) != 1 || loaded[0] != aliceEntries[0] {
		t.Fatalf("customer edit must retain entries: %v %v", loaded, err)
	}
}

func TestStoreEntryConflicts(t *testing.T) {
	t.Parallel()
	store := openStore(t, filepath.Join(t.TempDir(), "timme.db"))
	s := app.New(store, "alice")
	ctx := t.Context()
	if err := s.AddCustomer(ctx, "Acme"); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCustomer(ctx, "acme"); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("duplicate customer: %v", err)
	}
	if err := s.AddProject(ctx, 999, "Missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing customer: %v", err)
	}
	cs, err := s.Customers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddProject(ctx, cs[0].ID, "Work"); err != nil {
		t.Fatal(err)
	}
	ps, err := s.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e := domain.Entry{ProjectID: ps[0].ID, Date: "2026-11-18", Start: "08:00", End: "12:00"}
	if err := s.SaveEntry(ctx, e); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, start, end string
		wantError        bool
	}{
		{"same interval", "08:00", "12:00", true},
		{"inside", "09:00", "10:00", true},
		{"surrounding", "07:00", "13:00", true},
		{"touching end", "12:00", "13:00", false},
		{"touching start", "07:00", "08:00", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			candidate := e
			candidate.Start, candidate.End = tt.start, tt.end
			err := s.SaveEntry(ctx, candidate)
			if tt.wantError && !errors.Is(err, domain.ErrOverlap) {
				t.Fatalf("overlap: %v", err)
			}
			if !tt.wantError && err != nil {
				t.Fatal(err)
			}
		})
	}
	month := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	entries, err := s.Entries(ctx, month)
	if err != nil {
		t.Fatal(err)
	}
	current := entries[1]
	current.Comment = "updated"
	if err := s.SaveEntry(ctx, current); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveEntry(ctx, current); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale update: %v", err)
	}
	if err := s.DeleteEntry(ctx, current.ID, current.Revision); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("stale delete: %v", err)
	}
	if err := s.DeleteEntry(ctx, current.ID, current.Revision+1); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDefaults(ctx, domain.Defaults{ProjectID: 999, Start: "08:00", End: "17:00"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing default project: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.SaveEntry(canceled, e); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled operation: %v", err)
	}
}

func TestStoreConcurrentOverlap(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "timme.db")
	first, second := openStore(t, path), openStore(t, path)
	ctx := t.Context()
	if err := first.AddCustomer(ctx, "Acme"); err != nil {
		t.Fatal(err)
	}
	cs, err := first.Customers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.AddProject(ctx, cs[0].ID, "Work"); err != nil {
		t.Fatal(err)
	}
	ps, err := first.Projects(ctx)
	if err != nil {
		t.Fatal(err)
	}
	e := domain.Entry{ProjectID: ps[0].ID, Date: "2026-11-18", Start: "08:00", End: "17:00"}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	start := make(chan struct{})
	for _, store := range []*sqlite.Store{first, second} {
		wg.Go(func() { <-start; results <- app.New(store, "alice").SaveEntry(ctx, e) })
	}
	close(start)
	wg.Wait()
	close(results)
	var successes, overlaps int
	for err := range results {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, domain.ErrOverlap):
			overlaps++
		default:
			t.Fatalf("unexpected concurrent error: %v", err)
		}
	}
	if successes != 1 || overlaps != 1 {
		t.Fatalf("successes %d, overlaps %d", successes, overlaps)
	}
}

func TestStoreProjectUpdateConstraints(t *testing.T) {
	t.Parallel()
	store := openStore(t, filepath.Join(t.TempDir(), "timme.db"))
	ctx := t.Context()
	if err := store.AddCustomer(ctx, "Acme"); err != nil {
		t.Fatal(err)
	}
	customers, err := store.Customers(ctx)
	if err != nil || len(customers) != 1 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	for _, name := range []string{"Work", "Support"} {
		if err := store.AddProject(ctx, customers[0].ID, name); err != nil {
			t.Fatal(err)
		}
	}
	projects, err := store.Projects(ctx)
	if err != nil || len(projects) != 2 {
		t.Fatalf("projects: %v %v", projects, err)
	}
	original := projects[0]
	for _, test := range []struct {
		name    string
		project domain.Project
		want    error
	}{
		{name: "unchanged", project: original},
		{name: "missing project", project: domain.Project{ID: 999, CustomerID: original.CustomerID, Name: "Missing"}, want: domain.ErrNotFound},
		{name: "missing customer", project: domain.Project{ID: original.ID, CustomerID: 999, Name: "Changed"}, want: domain.ErrNotFound},
		{name: "duplicate name", project: domain.Project{ID: original.ID, CustomerID: original.CustomerID, Name: "work"}, want: domain.ErrDuplicate},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := store.UpdateProject(ctx, test.project); !errors.Is(err, test.want) {
				t.Fatalf("update error = %v, want %v", err, test.want)
			}
			loaded, err := store.Projects(ctx)
			if err != nil || len(loaded) != 2 || loaded[0] != original || loaded[1] != projects[1] {
				t.Fatalf("update must retain the catalog: %v %v", loaded, err)
			}
		})
	}
}

func TestStoreCustomerUpdateConstraints(t *testing.T) {
	t.Parallel()
	store := openStore(t, filepath.Join(t.TempDir(), "timme.db"))
	ctx := t.Context()
	for _, name := range []string{"Acme", "Beta"} {
		if err := store.AddCustomer(ctx, name); err != nil {
			t.Fatal(err)
		}
	}
	customers, err := store.Customers(ctx)
	if err != nil || len(customers) != 2 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	original := customers[0]
	for _, test := range []struct {
		name     string
		customer domain.Customer
		want     error
	}{
		{name: "unchanged", customer: original},
		{name: "missing customer", customer: domain.Customer{ID: 999, Name: "Missing"}, want: domain.ErrNotFound},
		{name: "duplicate name", customer: domain.Customer{ID: original.ID, Name: "beta"}, want: domain.ErrDuplicate},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := store.UpdateCustomer(ctx, test.customer); !errors.Is(err, test.want) {
				t.Fatalf("update error = %v, want %v", err, test.want)
			}
			loaded, err := store.Customers(ctx)
			if err != nil || len(loaded) != 2 || loaded[0] != original || loaded[1] != customers[1] {
				t.Fatalf("update must retain the catalog: %v %v", loaded, err)
			}
		})
	}
	original.Name = "ACME"
	if err := store.UpdateCustomer(ctx, original); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Customers(ctx)
	if err != nil || len(loaded) != 2 || loaded[0] != original {
		t.Fatalf("case-only rename must retain the customer ID: %v %v", loaded, err)
	}
}
