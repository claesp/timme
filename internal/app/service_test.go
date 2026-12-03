package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"timme/internal/domain"
)

func TestProfileRejectsInvalidTimeIntervals(t *testing.T) {
	t.Parallel()
	for _, minutes := range []int{-1, 1, 5, 20, 90} {
		err := New(nil, "alice").SaveProfile(t.Context(), domain.UserProfile{ID: "A001", TimeInterval: minutes})
		var invalid *domain.ValidationError
		if !errors.As(err, &invalid) {
			t.Errorf("interval %d: want validation error, got %v", minutes, err)
		}
	}
}

type projectRepository struct {
	Repository
	updated domain.Project
	calls   int
}

func (r *projectRepository) AddProject(_ context.Context, p domain.Project) error {
	r.calls++
	r.updated = p
	return nil
}

func TestProjectContactValidation(t *testing.T) {
	t.Parallel()
	for _, operation := range []string{"add", "update"} {
		for _, test := range []struct {
			name, contact, want string
			valid               bool
		}{
			{name: "empty", valid: true},
			{name: "trimmed text", contact: " Alice <alice@example.org> ", want: "Alice <alice@example.org>", valid: true},
			{name: "unicode limit", contact: strings.Repeat("界", 120), want: strings.Repeat("界", 120), valid: true},
			{name: "too long", contact: strings.Repeat("a", 121)},
			{name: "control character", contact: "Alice\x1b[31m"},
			{name: "multiple lines", contact: "Alice\nBob"},
			{name: "invalid UTF-8", contact: "\xff"},
		} {
			t.Run(operation+"/"+test.name, func(t *testing.T) {
				repo := &projectRepository{}
				service := New(repo, "alice")
				project := domain.Project{ID: 1, CustomerID: 2, Name: " Work ", ReferenceID: "p001", Contact: test.contact}
				var err error
				if operation == "add" {
					err = service.AddProject(t.Context(), project)
				} else {
					err = service.UpdateProject(t.Context(), project)
				}
				if test.valid {
					if err != nil || repo.calls != 1 || repo.updated.Contact != test.want || repo.updated.ReferenceID != "P001" {
						t.Fatalf("valid contact must reach storage: %+v %v", repo.updated, err)
					}
					return
				}
				var invalid *domain.ValidationError
				if !errors.As(err, &invalid) || repo.calls != 0 {
					t.Fatalf("invalid contact must not reach storage: calls=%d err=%v", repo.calls, err)
				}
			})
		}
	}
}

func (r *projectRepository) UpdateProject(_ context.Context, p domain.Project) error {
	r.calls++
	r.updated = p
	return nil
}

func TestUpdateProjectValidation(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		project domain.Project
		valid   bool
	}{
		{name: "valid", project: domain.Project{ID: 1, CustomerID: 2, Name: " Work ", ReferenceID: "P001"}, valid: true},
		{name: "missing project", project: domain.Project{CustomerID: 2, Name: "Work"}},
		{name: "missing customer", project: domain.Project{ID: 1, Name: "Work"}},
		{name: "blank name", project: domain.Project{ID: 1, CustomerID: 2, Name: "  "}},
		{name: "long name", project: domain.Project{ID: 1, CustomerID: 2, Name: strings.Repeat("a", 121)}},
		{name: "control character", project: domain.Project{ID: 1, CustomerID: 2, Name: "Work\x1b"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &projectRepository{}
			err := New(repo, "alice").UpdateProject(t.Context(), test.project)
			if test.valid {
				if err != nil || repo.calls != 1 || repo.updated.Name != "Work" {
					t.Fatalf("valid update: %+v, %v", repo, err)
				}
			} else {
				var invalid *domain.ValidationError
				if !errors.As(err, &invalid) || repo.calls != 0 {
					t.Fatalf("invalid input must not reach storage: %+v, %v", repo, err)
				}
			}
		})
	}
}

type customerRepository struct {
	Repository
	updated domain.Customer
	calls   int
}

func (r *customerRepository) UpdateCustomer(_ context.Context, c domain.Customer) error {
	r.calls++
	r.updated = c
	return nil
}

func TestUpdateCustomerValidation(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name     string
		customer domain.Customer
		valid    bool
	}{
		{name: "valid", customer: domain.Customer{ID: 1, Name: " Acme ", ReferenceID: "C001"}, valid: true},
		{name: "missing customer", customer: domain.Customer{Name: "Acme"}},
		{name: "negative ID", customer: domain.Customer{ID: -1, Name: "Acme"}},
		{name: "blank name", customer: domain.Customer{ID: 1, Name: "  "}},
		{name: "long name", customer: domain.Customer{ID: 1, Name: strings.Repeat("a", 121)}},
		{name: "control character", customer: domain.Customer{ID: 1, Name: "Acme\x1b"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &customerRepository{}
			err := New(repo, "alice").UpdateCustomer(t.Context(), test.customer)
			if test.valid {
				if err != nil || repo.calls != 1 || repo.updated != (domain.Customer{ID: 1, Name: "Acme", ReferenceID: "C001"}) {
					t.Fatalf("valid update: %+v, %v", repo, err)
				}
			} else {
				var invalid *domain.ValidationError
				if !errors.As(err, &invalid) || repo.calls != 0 {
					t.Fatalf("invalid input must not reach storage: %+v, %v", repo, err)
				}
			}
		})
	}
}
