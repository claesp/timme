package tui

import (
	"strings"
	"testing"

	"timme/internal/domain"
)

func TestProjectSelectionEditsExistingProject(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.customers = append(repo.customers, domain.Customer{ID: 2, Name: "Beta"})
	repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 2, CustomerName: "Beta", Name: "Support"})
	m, cmd := press(m, "p")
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
	m, cmd := press(m, "p")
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
	m, cmd := press(m, "p")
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
