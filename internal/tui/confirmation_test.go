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
			m, _ = press(m, "ctrl+tab")
			m, _ = press(m, "a")
			m, _ = press(m, "down")
			if m.focus != contentPane || m.form.kind != noForm || m.table.draft != nil || len(repo.entries) != 1 {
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
