package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

func TestDeleteModalBlocksNavigationAndDefaultsToCancel(t *testing.T) {
	t.Parallel()
	for _, view := range []string{"calendar", "table"} {
		t.Run(view, func(t *testing.T) {
			m, repo := newModel(t)
			repo.entries = []domain.Entry{{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "12:00"}}
			m.data.entries = repo.entries
			if view == "table" {
				m.page = entries
			}
			m, _ = press(m, "d")
			if !m.isDeleting || !strings.Contains(ansi.Strip(m.View()), "Delete entry?") {
				t.Fatal("delete must open a confirmation modal")
			}
			m, _ = press(m, "f6")
			m, _ = press(m, "a")
			m, _ = press(m, "down")
			if m.screen != contentScreen || m.form.kind != noForm || m.table.draft != nil || len(repo.entries) != 1 {
				t.Fatal("the modal must block underlying actions")
			}
			m, _ = press(m, "enter")
			if m.isDeleting || len(repo.entries) != 1 {
				t.Fatal("Enter on the default Cancel button must retain the record")
			}
			m, _ = press(m, "d")
			m, _ = press(m, "tab")
			m, cmd := press(m, "enter")
			m = finish(t, m, cmd)
			if len(repo.entries) != 0 || m.isDeleting {
				t.Fatal("the focused Delete button must delete after explicit confirmation")
			}
		})
	}
}

func TestDraftDeletionAndDiscardRequireModal(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"d", "esc"} {
		t.Run(key, func(t *testing.T) {
			m, repo := openTable(t)
			m, _ = press(m, "a")
			m, _ = press(m, key)
			if !m.isDeleting || !strings.Contains(m.View(), "Discard draft row?") || m.table.draft == nil {
				t.Fatal("discarding a draft requires its own modal")
			}
			m, _ = press(m, "esc")
			if m.isDeleting || m.table.draft == nil {
				t.Fatal("cancel must preserve the draft")
			}
			m, _ = press(m, key)
			m, _ = press(m, "y")
			if m.table.draft != nil || len(repo.entries) != 0 {
				t.Fatal("confirmed discard must remove only the draft")
			}
		})
	}
}

func TestDeleteModalKeepsCapturedTarget(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.entries = []domain.Entry{
		{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "12:00"},
		{ID: 2, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "13:00", End: "17:00"},
	}
	m.data.entries = repo.entries
	m, _ = press(m, "d")
	m.selection = 1
	m, cmd := press(m, "y")
	m = finish(t, m, cmd)
	if len(repo.entries) != 1 || repo.entries[0].ID != 2 {
		t.Fatal("confirmation must delete the captured record, not a later selection")
	}
}

func TestButtonsAndModalFitTerminal(t *testing.T) {
	t.Parallel()
	for _, dimensions := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 120, Height: 40}} {
		m, _ := newModel(t)
		updated, _ := m.Update(dimensions)
		m = updated.(Model)
		m.confirmDeletion(domain.Entry{ID: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "17:00"}, false)
		view := ansi.Strip(m.View())
		if len(strings.Split(view, "\n")) != dimensions.Height {
			t.Fatal("the modal must keep the terminal height")
		}
		for _, line := range strings.Split(view, "\n") {
			if ansi.StringWidth(line) > dimensions.Width {
				t.Fatalf("modal exceeds terminal width: %s", line)
			}
		}
		for _, label := range []string{"Delete entry?", "Cancel", "Delete", "2026-11-18"} {
			if !strings.Contains(view, label) {
				t.Fatalf("modal is missing %q", label)
			}
		}
		if !strings.Contains(m.button("Save", true, false), "╭") {
			t.Fatal("buttons need a visible frame")
		}
		if !strings.Contains(m.button("Save", true, false), "> Save") {
			t.Fatal("button focus must remain visible without color")
		}
		if dimensions.Width == 80 {
			t.Log("\n" + view)
		}
	}
}

func TestDeleteWaitsForVisibleConfirmationControls(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.entries = []domain.Entry{{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "17:00"}}
	m.data.entries = repo.entries
	m, _ = press(m, "d")
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	m = updated.(Model)
	m, cmd := press(m, "y")
	if cmd != nil || len(repo.entries) != 1 || !m.isDeleting {
		t.Fatal("a hidden confirmation must not accept deletion")
	}
	updated, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(Model)
	m, _ = press(m, "esc")
	if m.isDeleting {
		t.Fatal("restoring the terminal must allow cancellation")
	}
}

func TestCatalogDeletionRequiresConfirmation(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, shortcut, title string
	}{
		{name: "customer", shortcut: "c", title: "Delete customer?"},
		{name: "project", shortcut: "p", title: "Delete project?"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, repo := newModel(t)
			if test.name == "customer" {
				repo.projects = nil
				repo.customers = append(repo.customers, domain.Customer{ID: 2, Name: "Beta"})
			} else {
				repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Support"})
			}
			m, cmd := openView(t, m, test.shortcut)
			m = finish(t, m, cmd)
			m, _ = press(m, "delete")
			if !m.isDeleting || !strings.Contains(m.View(), test.title) {
				t.Fatal("Delete must open the catalog confirmation modal")
			}
			if test.name == "project" && !strings.Contains(m.deletionModal(), "None") {
				t.Fatal("project confirmation must explain the effect on defaults")
			}
			m, _ = press(m, "f6")
			m, _ = press(m, "a")
			m, _ = press(m, "down")
			if m.screen != contentScreen || m.form.kind != noForm || m.selection != 0 {
				t.Fatal("the modal must block underlying actions")
			}
			m, _ = press(m, "enter")
			if m.isDeleting {
				t.Fatal("Cancel must close the modal")
			}
			m, _ = press(m, "d")
			// Confirmation must retain the captured target even if selection changes.
			m.selection = 1
			m, _ = press(m, "tab")
			m, cmd = press(m, "enter")
			m = finish(t, m, cmd)
			if m.isDeleting {
				t.Fatal("successful deletion must close the modal")
			}
			if test.name == "customer" {
				if len(repo.customers) != 1 || repo.customers[0].ID != 2 {
					t.Fatalf("confirmed customer target: %+v", repo.customers)
				}
			} else if len(repo.projects) != 1 || repo.projects[0].ID != 2 || repo.defaults.ProjectID != 0 {
				t.Fatalf("confirmed project target: %+v, defaults %+v", repo.projects, repo.defaults)
			}
		})
	}
}

func TestCatalogDeletionShowsDependencyErrors(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, shortcut string
		want           error
	}{
		{name: "customer with projects", shortcut: "c", want: domain.ErrCustomerHasProjects},
		{name: "project with entries", shortcut: "p", want: domain.ErrProjectHasEntries},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, repo := newModel(t)
			repo.entries = []domain.Entry{{ID: 1, ProjectID: 1, Date: "2020-01-01", Start: "08:00", End: "09:00"}}
			m, cmd := openView(t, m, test.shortcut)
			m = finish(t, m, cmd)
			m, _ = press(m, "d")
			m, cmd = press(m, "y")
			m = finish(t, m, cmd)
			if !m.isDeleting || !strings.Contains(m.deletionModal(), test.want.Error()) || len(repo.projects) != 1 || len(repo.customers) != 1 || repo.defaults.ProjectID != 1 {
				t.Fatal("dependency errors must retain the record and explain the refusal in the modal")
			}
			m, _ = press(m, "esc")
			if m.isDeleting {
				t.Fatal("Esc must close a refused deletion")
			}
		})
	}
}

func TestCatalogDeletionEmptyLists(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.projects, repo.customers = nil, nil
	for _, shortcut := range []string{"c", "p"} {
		m, cmd := openView(t, m, shortcut)
		m = finish(t, m, cmd)
		m, _ = press(m, "d")
		if m.isDeleting {
			t.Fatal("an empty catalog must not open a confirmation")
		}
	}
}

func TestCatalogDeletionModalFitsTerminal(t *testing.T) {
	t.Parallel()
	for _, catalog := range []page{customers, projects} {
		for _, width := range []int{60, 80} {
			m, _ := newModel(t)
			m.width, m.height, m.page = width, 20, catalog
			m.data.customers[0].Name = strings.Repeat("界", 120)
			m.data.projects[0].Name = strings.Repeat("界", 120)
			m.confirmCatalogDeletion()
			for _, notice := range []string{"", domain.ErrProjectHasEntries.Error()} {
				m.notice = notice
				view := ansi.Strip(m.View())
				if len(strings.Split(view, "\n")) != m.height || !strings.Contains(view, "Cancel") || !strings.Contains(view, "Delete") {
					t.Fatal("catalog modal must fit the terminal and show both buttons")
				}
				for _, line := range strings.Split(view, "\n") {
					if ansi.StringWidth(line) > width {
						t.Fatalf("catalog %v width %d, line width %d: %q", catalog, width, ansi.StringWidth(line), line)
					}
				}
			}
		}
	}
}
