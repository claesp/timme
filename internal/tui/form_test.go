package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

func TestProjectContactCreateEditAndCancel(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, cmd := openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "a")
	m, _ = press(m, "New project")
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, " Alice <alice@example.org> ")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.projects) != 2 || repo.projects[1].Contact != "Alice <alice@example.org>" {
		t.Fatalf("creating a project must save its contact: %+v", repo.projects)
	}
	if !strings.Contains(m.View(), "Contact") || !strings.Contains(m.View(), "Alice <alice@example.org>") {
		t.Fatal("the Projects list must show the saved contact without opening its form")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.form.inputs[3].Value() != "Alice <alice@example.org>" || !strings.Contains(m.View(), "Contact") {
		t.Fatal("editing must show the saved Contact field")
	}
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "Bob")
	m, _ = press(m, "esc")
	if repo.projects[1].Contact != "Alice <alice@example.org>" {
		t.Fatal("cancel must retain the saved contact")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, "ctrl+u")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.projects[1].Contact != "" {
		t.Fatal("saving an empty Contact field must clear it")
	}
	m.width = 200
	if width := ansi.StringWidth(strings.Split(m.catalogView(), "\n")[2]); width != 196 {
		t.Fatalf("the Projects columns must fill the available width: got %d, want 196", width)
	}
}

func TestProjectSelectionEditsExistingProject(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.customers = append(repo.customers, domain.Customer{ID: 2, Name: "Beta", ReferenceID: "C002"})
	repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 2, CustomerName: "Beta", Name: "Support", ReferenceID: "P002"})
	m, cmd := openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if !strings.Contains(m.View(), "Edit a shared project") || m.form.inputs[1].Value() != "Support" || m.form.choice != 1 {
		t.Fatal("Enter must open the selected project's current values")
	}
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, " Advisory ")
	m, _ = press(m, "shift+tab")
	m, _ = press(m, "left")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.projects) != 2 || repo.projects[1].ID != 2 || repo.projects[1].CustomerID != 1 || repo.projects[1].Name != "Advisory" {
		t.Fatalf("edit must update the selected project: %+v", repo.projects)
	}
	if m.form.kind != noForm || !strings.Contains(m.View(), "Acme / Advisory") {
		t.Fatal("saved project must appear in the shared catalog")
	}
	m, _ = press(m, "a")
	if m.form.project.ID != 0 || m.form.inputs[1].Value() != "" {
		t.Fatal("a must still open a blank add form")
	}
}

func TestProjectEditCancellationAndValidation(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, cmd := openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "enter")
	m, _ = press(m, "ctrl+u")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.form.kind != projectForm || !strings.Contains(m.notice, "project name is required") || repo.projects[0].Name != "Development" {
		t.Fatal("invalid edits must retain the form and the saved project")
	}
	m, _ = press(m, "Unsaved")
	repo.saveErr = domain.ErrDuplicate
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.form.project.ID != 1 || m.form.inputs[1].Value() != "Unsaved" || m.notice != domain.ErrDuplicate.Error() {
		t.Fatal("storage errors must retain the edit and show the error")
	}
	m, _ = press(m, "esc")
	if m.form.kind != noForm || repo.projects[0].Name != "Development" {
		t.Fatal("cancel must retain the saved project")
	}
}

func TestEmptyProjectSelectionDoesNotAdd(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.projects = nil
	m, cmd := openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "enter")
	if m.form.kind != noForm {
		t.Fatal("Enter must require an existing project")
	}
	m, _ = press(m, "a")
	if m.form.kind != projectForm {
		t.Fatal("a must permit the first project")
	}
}

func TestCustomerSelectionEditsExistingCustomer(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.customers = append(repo.customers, domain.Customer{ID: 2, Name: "Beta", ReferenceID: "C002"})
	m, cmd := openView(t, m, "3")
	m = finish(t, m, cmd)
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.form.kind != customerForm || !strings.Contains(m.View(), "Edit a shared customer") || m.form.inputs[0].Value() != "Beta" {
		t.Fatal("Enter must edit the selected customer instead of adding a project")
	}
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, " Bravo ")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.customers) != 2 || repo.customers[1] != (domain.Customer{ID: 2, Name: "Bravo", ReferenceID: "C002"}) || repo.customers[0].Name != "Acme" || len(repo.projects) != 1 {
		t.Fatalf("edit must update only the selected customer: %+v", repo.customers)
	}
	if m.form.kind != noForm || !strings.Contains(m.View(), "Bravo") {
		t.Fatal("saved customer must appear in the shared catalog")
	}
	m, _ = press(m, "a")
	if m.form.kind != customerForm || m.form.customer.ID != 0 || m.form.inputs[0].Value() != "" {
		t.Fatal("a must still open a blank add form")
	}
}

func TestCustomerEditCancellationAndValidation(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, cmd := openView(t, m, "3")
	m = finish(t, m, cmd)
	m, _ = press(m, "enter")
	m, _ = press(m, "ctrl+u")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.form.kind != customerForm || !strings.Contains(m.notice, "customer name is required") || repo.customers[0].Name != "Acme" {
		t.Fatal("invalid edits must retain the form and the saved customer")
	}
	m, _ = press(m, "Unsaved")
	repo.saveErr = domain.ErrDuplicate
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.form.customer.ID != 1 || m.form.inputs[0].Value() != "Unsaved" || m.notice != domain.ErrDuplicate.Error() {
		t.Fatal("storage errors must retain the customer edit and show the error")
	}
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	m, _ = press(m, "enter")
	if m.form.kind != noForm || repo.customers[0].Name != "Acme" {
		t.Fatal("Cancel must retain the saved customer")
	}
}

func TestEmptyCustomerSelectionDoesNotAdd(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.customers = nil
	m, cmd := openView(t, m, "3")
	m = finish(t, m, cmd)
	m, _ = press(m, "enter")
	if m.form.kind != noForm {
		t.Fatal("Enter must require an existing customer")
	}
	m, _ = press(m, "a")
	if m.form.kind != customerForm {
		t.Fatal("a must permit the first customer")
	}
}
