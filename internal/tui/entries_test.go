package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

func openTable(t *testing.T) (Model, *memoryRepo) {
	t.Helper()
	m, repo := newModel(t)
	m, cmd := press(m, "v")
	return finish(t, m, cmd), repo
}

func TestEntriesMonthNavigation(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, key, expected string }{
		{name: "previous month", key: "shift+up", expected: "2026-10"},
		{name: "next month", key: "shift+down", expected: "2026-12"},
		{name: "page up", key: "pgup", expected: "2026-10"},
		{name: "page down", key: "pgdown", expected: "2026-12"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := openTable(t)
			m, cmd := press(m, tt.key)
			m = finish(t, m, cmd)
			if m.date.Format("2006-01") != tt.expected || m.page != entries {
				t.Fatal("the month key must reload the Entries view")
			}
		})
	}
}

func TestEntriesMonthNavigationKeepsDraftAndIgnoresSlash(t *testing.T) {
	t.Parallel()
	m, _ := openTable(t)
	before := m.date
	m, cmd := press(m, "/")
	if cmd != nil || m.date != before || m.form.kind != noForm {
		t.Fatal("slash must remain unbound")
	}
	m, _ = press(m, "a")
	m, cmd = press(m, "shift+down")
	if cmd != nil || m.date != before || m.table.draft == nil {
		t.Fatal("month navigation must retain unsaved entries")
	}
}

func TestEntriesMonthNavigationAcrossYear(t *testing.T) {
	t.Parallel()
	m, _ := openTable(t)
	m.date = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	m, cmd := press(m, "shift+down")
	m = finish(t, m, cmd)
	if m.date.Format("2006-01-02") != "2027-01-31" {
		t.Fatal("next month must cross the year boundary")
	}
}

func replaceCell(t *testing.T, m Model, value string) Model {
	t.Helper()
	m, _ = press(m, "enter")
	if !m.table.editor.isActive {
		t.Fatal("Enter did not enter cell edit mode")
	}
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, value)
	return m
}

func TestTableInsertsAndSavesAdditionalRows(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	m, _ = press(m, "a")
	if len(m.tableEntries()) != 1 || len(repo.entries) != 0 {
		t.Fatal("a must insert an unsaved table row")
	}
	draft := *m.table.draft
	if draft.Date != "2026-11-18" || draft.ProjectID != repo.defaults.ProjectID || draft.Comment != repo.defaults.Comment {
		t.Fatalf("draft defaults: %+v", draft)
	}
	var cmd tea.Cmd
	m, cmd = press(m, "ctrl+s")
	m = finish(t, m, cmd)
	if len(repo.entries) != 1 || m.table.draft != nil || m.table.row != 0 {
		t.Fatal("the draft was not saved and selected")
	}
	m, _ = press(m, "a")
	if len(m.tableEntries()) != 2 || m.table.row != 1 {
		t.Fatal("a new entry must add a row after the selected row")
	}
	m, _ = press(m, "ctrl+s")
	if !m.isBusy {
		t.Fatal("Ctrl+S must save the draft")
	}
}

func TestTableRendersWhileSavedDraftReloads(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	repo.entries = []domain.Entry{{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "12:00"}}
	m.data.entries = append([]domain.Entry{}, repo.entries...)
	m, _ = press(m, "a")
	m, cmd := press(m, "ctrl+s")
	updated, reload := m.Update(cmd())
	m = updated.(Model)
	if m.table.draft != nil || !m.isBusy {
		t.Fatal("the saved draft must close before its database reload")
	}
	if !strings.Contains(m.View(), "Saving or loading") {
		t.Fatal("the intermediate render must retain its operation status")
	}
	updated, _ = m.Update(reload())
	m = updated.(Model)
	if m.table.row != 1 || !strings.Contains(m.View(), "Row 2/2") {
		t.Fatal("the reload must select the newly saved entry")
	}
}

func TestTableArrowNavigationAndCellEditing(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	repo.entries = []domain.Entry{
		{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "12:00", Comment: "Morning"},
		{ID: 2, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "13:00", End: "17:00", Comment: "Afternoon"},
	}
	m.data.entries = append([]domain.Entry{}, repo.entries...)
	m, _ = press(m, "down")
	for range 3 {
		m, _ = press(m, "right")
	}
	if m.table.row != 1 || m.table.column != commentColumn {
		t.Fatal("arrows must select a row and column")
	}
	m = replaceCell(t, m, "Updated comment")
	if m.table.editor.input.KeyMap.Paste.Enabled() {
		t.Fatal("remote editors must not access the server clipboard")
	}
	var cmd tea.Cmd
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.entries[0].Comment != "Morning" || repo.entries[1].Comment != "Updated comment" {
		t.Fatal("cell editing changed the wrong entry")
	}
	if m.table.row != 1 || m.table.column != commentColumn || m.table.editor.isActive {
		t.Fatal("the saved cell must retain its selection")
	}
	m, _ = press(m, "left")
	m, _ = press(m, "up")
	if m.table.row != 0 || m.table.column != endColumn {
		t.Fatal("reverse navigation failed")
	}
	for range 10 {
		m, _ = press(m, "right")
		m, _ = press(m, "down")
	}
	if m.table.row != 1 || m.table.column != dateColumn {
		t.Fatal("table navigation must stop at its edges")
	}
}

func TestTableDraftCellChangesAndCancellation(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	m, _ = press(m, "a")
	for range 3 {
		m, _ = press(m, "right")
	}
	m = replaceCell(t, m, "Draft comment")
	m, _ = press(m, "enter")
	if m.table.draft.Comment != "Draft comment" || len(repo.entries) != 0 {
		t.Fatal("draft cells must remain local until row confirmation")
	}
	m = replaceCell(t, m, "Discard this edit")
	m, _ = press(m, "esc")
	if m.table.draft.Comment != "Draft comment" || m.table.editor.isActive {
		t.Fatal("Esc must cancel only the current cell edit")
	}
	m, _ = press(m, "v")
	if m.page != entries || m.table.draft == nil {
		t.Fatal("view changes must retain unsaved work")
	}
	m, _ = press(m, "esc")
	if !m.isDeleting || m.table.draft == nil {
		t.Fatal("discarding a draft must open a confirmation modal")
	}
	m, _ = press(m, "y")
	if m.table.draft != nil || len(repo.entries) != 0 {
		t.Fatal("Esc outside the cell editor must discard the draft")
	}
}

func TestTableValidationAndDateChanges(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	m, _ = press(m, "a")
	m.table.column = endColumn
	m = replaceCell(t, m, "07:00")
	m, _ = press(m, "enter")
	m, cmd := press(m, "ctrl+s")
	m = finish(t, m, cmd)
	if m.table.draft == nil || !strings.Contains(m.notice, "end time") || len(repo.entries) != 0 {
		t.Fatal("invalid drafts must remain visible without saving")
	}
	m = replaceCell(t, m, "17:00")
	m, _ = press(m, "enter")
	m.table.column = dateColumn
	m = replaceCell(t, m, "2026-12-01")
	m, _ = press(m, "enter")
	m, cmd = press(m, "ctrl+s")
	m = finish(t, m, cmd)
	if m.date.Format("2006-01-02") != "2026-12-01" || repo.entries[0].Date != "2026-12-01" {
		t.Fatal("saving a new date must follow the entry into its month")
	}
	repo.saveErr = domain.ErrConflict
	m.table.column = commentColumn
	m = replaceCell(t, m, "Stale edit")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if !m.table.editor.isActive || !strings.Contains(m.notice, "another session") || repo.entries[0].Comment == "Stale edit" {
		t.Fatal("conflicts must preserve the editor without replacing stored values")
	}
}

func TestTableProjectSelectionAndDeletion(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Support"})
	m.data.projects = repo.projects
	m, _ = press(m, "a")
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.table.draft.ProjectID != 2 {
		t.Fatal("project cells must select a shared project")
	}
	m, cmd := press(m, "ctrl+s")
	m = finish(t, m, cmd)
	m, _ = press(m, "d")
	if !m.isDeleting || len(repo.entries) != 1 {
		t.Fatal("table deletion must require confirmation")
	}
	m, cmd = press(m, "y")
	m = finish(t, m, cmd)
	if len(repo.entries) != 0 || m.table.row != 0 {
		t.Fatal("confirmed table deletion failed")
	}
}

func TestTableLayoutDateColumnAndScrolling(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	for i := range 30 {
		repo.entries = append(repo.entries, domain.Entry{ID: int64(i + 1), Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "09:00", Comment: fmt.Sprintf("row-%02d ", i+1) + strings.Repeat("x", 990)})
	}
	m.data.entries = repo.entries
	m.table.row, m.table.column = 29, dateColumn
	for _, tt := range []struct {
		name          string
		width, height int
	}{
		{name: "minimum", width: 60, height: 20}, {name: "standard", width: 80, height: 24}, {name: "wide", width: 120, height: 40},
	} {
		t.Run(tt.name, func(t *testing.T) {
			updated, _ := m.Update(tea.WindowSizeMsg{Width: tt.width, Height: tt.height})
			current := updated.(Model)
			view := current.View()
			if len(strings.Split(view, "\n")) > tt.height {
				t.Fatal("table exceeds terminal height")
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > tt.width {
					t.Fatalf("line exceeds terminal width: %s", line)
				}
			}
			grid := ansi.Strip(current.tableView())
			if !strings.Contains(grid, "Row 30/30") {
				t.Fatal("selected row is not visible after scrolling")
			}
			if !strings.Contains(grid, "row-30") {
				t.Fatal("the table must scroll the selected row into its viewport")
			}
			headers := strings.Split(grid, "\n")[2]
			if strings.Index(headers, "Date") < strings.Index(headers, "Comment") {
				t.Fatal("Date must be the rightmost column")
			}
			if !strings.Contains(grid, "2026-11-18") {
				t.Fatal("the full date must remain visible")
			}
		})
	}
}

func TestEntriesPageKeysUseVisibleRows(t *testing.T) {
	t.Parallel()
	for _, height := range []int{20, 24, 40} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			m, _ := openTable(t)
			m.height = height
			for i := range 50 {
				m.data.entries = append(m.data.entries, domain.Entry{ID: int64(i + 1), ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "09:00"})
			}
			m.table.column = commentColumn
			before := ansi.Strip(m.tableView())
			// Every rendered row contains this clock value. The header does not.
			visible := strings.Count(before, "08:00")
			m, _ = press(m, "ctrl+f")
			if visible < 1 || m.table.row != visible || m.table.column != commentColumn {
				t.Fatalf("page size %d, moved to row %d", visible, m.table.row)
			}
			m, _ = press(m, "ctrl+b")
			if m.table.row != 0 {
				t.Fatal("Ctrl+B must move back one visible page")
			}
			m, _ = press(m, "ctrl+b")
			if m.table.row != 0 {
				t.Fatal("backward paging must stop at the first row")
			}
			m.table.row = 49
			m, _ = press(m, "ctrl+f")
			if m.table.row != 49 {
				t.Fatal("forward paging must stop at the last row")
			}
		})
	}
}
