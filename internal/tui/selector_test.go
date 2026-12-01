package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"timme/internal/domain"
)

func TestProjectSelectorRowsAndNavigation(t *testing.T) {
	t.Parallel()
	for _, count := range []int{1, 2, 3, 7} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			m, repo := newModel(t)
			repo.projects = nil
			for i := range count {
				repo.projects = append(repo.projects, domain.Project{ID: int64(i + 1), CustomerID: 1, CustomerName: "Acme", Name: fmt.Sprintf("Project %d", i+1), ReferenceID: fmt.Sprintf("P%03d", i+1)})
			}
			m.data.projects = repo.projects
			m.openForm(entryForm, domain.Entry{})
			// Shift+Tab wraps from Save to Comment, then End, Start, and Project.
			for range 4 {
				m, _ = press(m, "shift+tab")
			}
			if m.form.focus != 0 {
				t.Fatal("Tab traversal must reach Project")
			}
			if m.form.isChoosingProject || strings.Contains(ansi.Strip(m.formView()), "Project 2") {
				t.Fatal("selecting the field must keep the list collapsed")
			}
			m, cmd := press(m, "enter")
			if cmd != nil || !m.form.isChoosingProject {
				t.Fatal("Enter on Project must open choices without saving the form")
			}
			for range count {
				m, _ = press(m, "down")
			}
			if m.form.choice != count-1 || m.form.focus != 0 {
				t.Fatal("Down must select projects without leaving the field")
			}
			list := ansi.Strip(m.projectSelector(m.form.choice, false, true))
			if len(strings.Split(list, "\n")) != min(3, count) || !strings.Contains(list, fmt.Sprintf("> Acme / Project %d", count)) {
				t.Fatalf("visible choices: %q", list)
			}
			m, _ = press(m, "right")
			if m.form.choice != count-1 {
				t.Fatal("Right must not change the project")
			}
			m, _ = press(m, "tab")
			if m.form.focus != 1 || m.form.isChoosingProject {
				t.Fatal("Tab must leave the project list for Start")
			}
		})
	}
}

func TestDefaultsSelectorAllowsNoneWithoutProjects(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.data.projects = nil
	m.openForm(defaultsForm, domain.Entry{})
	if m.form.kind != defaultsForm || ansi.Strip(m.projectSelector(0, true, false)) != "> None" {
		t.Fatal("defaults must offer None without requiring a project")
	}
}

func TestProjectFieldOpensAppliesAndSaves(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		kind formKind
	}{{"entry", entryForm}, {"defaults", defaultsForm}} {
		t.Run(test.name, func(t *testing.T) {
			m, repo := newModel(t)
			repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Support", ReferenceID: "P002"})
			m.data.projects = repo.projects
			m.openForm(test.kind, domain.Entry{})
			for m.form.focus != 0 {
				m, _ = press(m, "shift+tab")
			}
			original := m.form.choice
			m, _ = press(m, "down")
			if m.form.focus != 1 || m.form.choice != original || strings.Contains(m.formView(), "Support") {
				t.Fatal("a collapsed project field must allow field navigation without changing its value")
			}
			m, _ = press(m, "shift+tab")
			m, cmd := press(m, "enter")
			if cmd != nil || !strings.Contains(m.formView(), "Support") {
				t.Fatal("Enter must open the list without saving")
			}
			m, _ = press(m, "down")
			m, cmd = press(m, "enter")
			if cmd != nil || m.form.kind != test.kind || m.form.isChoosingProject || strings.Contains(m.formView(), "Development") || len(repo.entries) != 0 || repo.defaults.ProjectID != 1 {
				t.Fatal("applying a project must collapse the list and retain the unsaved form")
			}
			m, _ = press(m, "tab")
			m, cmd = press(m, "enter")
			m = finish(t, m, cmd)
			if m.form.kind != noForm {
				t.Fatal("Enter outside the project picker must still save")
			}
			if test.kind == entryForm {
				if len(repo.entries) != 1 || repo.entries[0].ProjectID != 2 {
					t.Fatal("the saved entry must use the chosen project")
				}
			} else if repo.defaults.ProjectID != 2 {
				t.Fatal("saved defaults must use the chosen project")
			}
		})
	}
}

func TestProjectPickerEscapeRestoresChoice(t *testing.T) {
	t.Parallel()
	for _, kind := range []formKind{entryForm, defaultsForm} {
		m, _ := newModel(t)
		m.data.projects = append(m.data.projects, domain.Project{ID: 2, CustomerID: 1, Name: "Support"})
		m.openForm(kind, domain.Entry{})
		for m.form.focus != 0 {
			m, _ = press(m, "shift+tab")
		}
		original := m.form.choice
		m, _ = press(m, "enter")
		m, _ = press(m, "down")
		m, _ = press(m, "esc")
		if m.form.kind != kind || m.form.isChoosingProject || m.form.choice != original || strings.Contains(m.formView(), "Support") {
			t.Fatal("Esc must close the picker and restore its previous choice without canceling the form")
		}
		m, _ = press(m, "esc")
		if m.form.kind != noForm {
			t.Fatal("Esc outside the picker must still cancel the form")
		}
	}
}

func TestTableProjectChoicesAppearOnlyDuringCellEditing(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	repo.projects = append(repo.projects,
		domain.Project{ID: 2, CustomerID: 1, Name: "Support"},
		domain.Project{ID: 3, CustomerID: 1, Name: "Review"},
	)
	m.data.projects = repo.projects
	m, _ = press(m, "a")
	if strings.Contains(m.tableView(), "Support") {
		t.Fatal("selecting a project cell must not show the list")
	}
	m, _ = press(m, "enter")
	if !strings.Contains(m.tableView(), "Support") || !strings.Contains(m.tableView(), "Review") {
		t.Fatal("Enter must open the project choices for cell editing")
	}
	m, _ = press(m, "down")
	m, _ = press(m, "esc")
	if m.table.editor.isActive || m.table.draft.ProjectID != 1 || strings.Contains(m.tableView(), "Support") {
		t.Fatal("canceling a project cell edit must collapse the list and retain the original value")
	}
}

func TestSelectionControlsHideReferenceIDs(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	for _, value := range []string{
		m.projectValue(0, false),
		m.projectSelector(0, false, true),
		strings.Join(m.projectChoices(true), "\n"),
	} {
		text := ansi.Strip(value)
		if !strings.Contains(text, "Acme / Development") || strings.Contains(text, "P001") || strings.Contains(text, "C001") {
			t.Fatalf("project controls must show names without reference IDs: %q", text)
		}
	}
	m.openProject(m.data.projects[0])
	text := ansi.Strip(m.formView())
	if !strings.Contains(text, "< Acme >") || strings.Contains(text, "C001") {
		t.Fatal("the customer selector must show only its name")
	}
	if m.form.inputs[2].Value() != "P001" {
		t.Fatal("the project ID must remain editable in its own field")
	}
	m.openCustomer(m.data.customers[0])
	if m.form.inputs[1].Value() != "C001" {
		t.Fatal("the customer ID must remain editable in its own field")
	}
}
