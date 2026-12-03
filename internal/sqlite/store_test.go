//go:build integration

package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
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
	if err := alice.AddCustomer(ctx, "Acme", ""); err != nil {
		t.Fatal(err)
	}
	customers, err := bob.Customers(ctx)
	if err != nil || len(customers) != 1 {
		t.Fatalf("shared customers: %v %v", customers, err)
	}
	if err := bob.AddProject(ctx, domain.Project{
		CustomerID: customers[0].ID, Name: "Development", Contact: " Sam ",
	}); err != nil {
		t.Fatal(err)
	}
	projects, err := alice.Projects(ctx)
	if err != nil || len(projects) != 1 || projects[0].Contact != "Sam" {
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
	if err := bob.AddCustomer(ctx, "Beta", ""); err != nil {
		t.Fatal(err)
	}
	customers, err = bob.Customers(ctx)
	if err != nil || len(customers) != 2 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	project := projects[0]
	project.Name, project.CustomerID = " Advisory ", customers[1].ID
	project.Contact = " Taylor "
	if err := bob.UpdateProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	alice = app.New(second, "alice")
	projects, err = alice.Projects(ctx)
	if err == nil && len(projects) == 1 && projects[0].Contact != "Taylor" {
		t.Fatalf("project contact must remain shared across connections: %+v", projects)
	}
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
	if err := s.AddCustomer(ctx, "Acme", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.AddCustomer(ctx, "acme", ""); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("duplicate customer: %v", err)
	}
	if err := s.AddProject(ctx, domain.Project{CustomerID: 999, Name: "Missing"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing customer: %v", err)
	}
	cs, err := s.Customers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddProject(ctx, domain.Project{CustomerID: cs[0].ID, Name: "Work"}); err != nil {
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
	if err := first.AddCustomer(ctx, "Acme", "ACME"); err != nil {
		t.Fatal(err)
	}
	cs, err := first.Customers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.AddProject(ctx, domain.Project{CustomerID: cs[0].ID, Name: "Work", ReferenceID: "WORK"}); err != nil {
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
	if err := store.AddCustomer(ctx, "Acme", "ACME"); err != nil {
		t.Fatal(err)
	}
	customers, err := store.Customers(ctx)
	if err != nil || len(customers) != 1 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	for _, name := range []string{"Work", "Support"} {
		if err := store.AddProject(ctx, domain.Project{
			CustomerID: customers[0].ID, Name: name, ReferenceID: strings.ToUpper(name[:4]),
		}); err != nil {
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
		{name: "missing project", project: domain.Project{ID: 999, CustomerID: original.CustomerID, Name: "Missing", ReferenceID: original.ReferenceID}, want: domain.ErrNotFound},
		{name: "missing customer", project: domain.Project{ID: original.ID, CustomerID: 999, Name: "Changed", ReferenceID: original.ReferenceID}, want: domain.ErrNotFound},
		{name: "duplicate name", project: domain.Project{ID: original.ID, CustomerID: original.CustomerID, Name: "work", ReferenceID: original.ReferenceID}, want: domain.ErrDuplicate},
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
		if err := store.AddCustomer(ctx, name, strings.ToUpper(name)); err != nil {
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
		{name: "missing customer", customer: domain.Customer{ID: 999, Name: "Missing", ReferenceID: original.ReferenceID}, want: domain.ErrNotFound},
		{name: "duplicate name", customer: domain.Customer{ID: original.ID, Name: "beta", ReferenceID: original.ReferenceID}, want: domain.ErrDuplicate},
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

func catalogForDeletion(t *testing.T, path string) (*sqlite.Store, domain.Customer, domain.Project) {
	t.Helper()
	store := openStore(t, path)
	if err := store.AddCustomer(t.Context(), "Acme", "ACME"); err != nil {
		t.Fatal(err)
	}
	customers, err := store.Customers(t.Context())
	if err != nil || len(customers) != 1 {
		t.Fatalf("customers: %v %v", customers, err)
	}
	if err := store.AddProject(t.Context(), domain.Project{
		CustomerID: customers[0].ID, Name: "Work", ReferenceID: "WORK",
	}); err != nil {
		t.Fatal(err)
	}
	projects, err := store.Projects(t.Context())
	if err != nil || len(projects) != 1 {
		t.Fatalf("projects: %v %v", projects, err)
	}
	return store, customers[0], projects[0]
}

func TestStoreCatalogDeletionProtectsDependencies(t *testing.T) {
	t.Parallel()
	store, customer, project := catalogForDeletion(t, filepath.Join(t.TempDir(), "timme.db"))
	alice, bob := app.New(store, "alice"), app.New(store, "bob")
	ctx := t.Context()
	defaults := domain.Defaults{ProjectID: project.ID, Start: "08:00", End: "16:00", Comment: "Keep me"}
	if err := alice.SaveDefaults(ctx, defaults); err != nil {
		t.Fatal(err)
	}
	if err := alice.DeleteCustomer(ctx, customer.ID); !errors.Is(err, domain.ErrCustomerHasProjects) {
		t.Fatalf("customer with projects: %v", err)
	}
	entry := domain.Entry{ProjectID: project.ID, Date: "2001-02-03", Start: "08:00", End: "09:00"}
	if err := bob.SaveEntry(ctx, entry); err != nil {
		t.Fatal(err)
	}
	if err := alice.DeleteProject(ctx, project.ID); !errors.Is(err, domain.ErrProjectHasEntries) {
		t.Fatalf("project with another user's historical entry: %v", err)
	}
	if got, err := alice.Defaults(ctx); err != nil || got != defaults {
		t.Fatalf("refusal must roll back defaults changes: %+v %v", got, err)
	}
	if got, err := store.Projects(ctx); err != nil || len(got) != 1 || got[0] != project {
		t.Fatalf("refusal must keep project: %+v %v", got, err)
	}
	if got, err := store.Customers(ctx); err != nil || len(got) != 1 || got[0] != customer {
		t.Fatalf("refusal must keep customer: %+v %v", got, err)
	}
	entries, err := bob.Entries(ctx, time.Date(2001, 2, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(entries) != 1 || entries[0].ProjectID != project.ID {
		t.Fatalf("refusal must keep entries: %+v %v", entries, err)
	}
}

func TestStoreCatalogDeletionClearsOnlyMatchingDefaultProjects(t *testing.T) {
	t.Parallel()
	store, customer, project := catalogForDeletion(t, filepath.Join(t.TempDir(), "timme.db"))
	ctx := t.Context()
	if err := store.AddProject(ctx, domain.Project{
		CustomerID: customer.ID, Name: "Other", ReferenceID: "OTHR",
	}); err != nil {
		t.Fatal(err)
	}
	projects, err := store.Projects(ctx)
	if err != nil || len(projects) != 2 {
		t.Fatalf("projects: %+v %v", projects, err)
	}
	other := projects[0]
	if other.ID == project.ID {
		other = projects[1]
	}
	defaults := map[string]domain.Defaults{
		"alice": {ProjectID: project.ID, Start: "08:00", End: "16:00", Comment: "Alice"},
		"bob":   {ProjectID: project.ID, Start: "09:00", End: "17:00", Comment: "Bob"},
		"carol": {ProjectID: other.ID, Start: "10:00", End: "18:00", Comment: "Carol"},
	}
	for user, d := range defaults {
		if err := app.New(store, user).SaveDefaults(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.New(store, "alice").DeleteProject(ctx, project.ID); err != nil {
		t.Fatal(err)
	}
	for user, want := range defaults {
		if want.ProjectID == project.ID {
			want.ProjectID = 0
		}
		if got, err := app.New(store, user).Defaults(ctx); err != nil || got != want {
			t.Fatalf("defaults for %s: %+v %v, want %+v", user, got, err, want)
		}
	}
	if got, err := store.Projects(ctx); err != nil || len(got) != 1 || got[0] != other {
		t.Fatalf("delete must retain unrelated projects: %+v %v", got, err)
	}
	if err := store.DeleteProject(ctx, other.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteCustomer(ctx, customer.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Customers(ctx); err != nil || len(got) != 0 {
		t.Fatalf("empty customer deletion: %+v %v", got, err)
	}
	if err := store.DeleteProject(ctx, project.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing project deletion: %v", err)
	}
	if err := store.DeleteCustomer(ctx, customer.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing customer deletion: %v", err)
	}
}

func TestStoreCatalogDeletionRacesWithDependentWrites(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"customer", "project"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "timme.db")
			first, customer, project := catalogForDeletion(t, path)
			if kind == "customer" {
				if err := first.DeleteProject(t.Context(), project.ID); err != nil {
					t.Fatal(err)
				}
			}
			second := openStore(t, path)
			start := make(chan struct{})
			var wg sync.WaitGroup
			var deleteErr, writeErr error
			wg.Go(func() {
				<-start
				if kind == "customer" {
					deleteErr = first.DeleteCustomer(t.Context(), customer.ID)
				} else {
					deleteErr = first.DeleteProject(t.Context(), project.ID)
				}
			})
			wg.Go(func() {
				<-start
				if kind == "customer" {
					writeErr = second.AddProject(t.Context(), domain.Project{
						CustomerID: customer.ID, Name: "Concurrent", ReferenceID: "CONC",
					})
				} else {
					writeErr = app.New(second, "bob").SaveEntry(t.Context(), domain.Entry{
						ProjectID: project.ID, Date: "2001-02-03", Start: "08:00", End: "09:00",
					})
				}
			})
			close(start)
			wg.Wait()
			blocked := domain.ErrCustomerHasProjects
			if kind == "project" {
				blocked = domain.ErrProjectHasEntries
			}
			switch {
			case deleteErr == nil && errors.Is(writeErr, domain.ErrNotFound):
			case writeErr == nil && errors.Is(deleteErr, blocked):
			default:
				t.Fatalf("deletion and dependent write must exclude each other: delete %v, write %v", deleteErr, writeErr)
			}
		})
	}
}
