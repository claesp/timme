package tui

import (
	"strings"
	"testing"

	"timme/internal/domain"
)

func openSettings(t *testing.T) (Model, *memoryRepo) {
	t.Helper()
	m, repo := newWorkspace(t)
	m, cmd := press(m, "5")
	return finish(t, m, cmd), repo
}

func TestWorkspaceStartsAsAFullScreenMenu(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	if m.screen != workspaceScreen || m.menuCursor != 0 {
		t.Fatal("startup must select Calendar in Workspace")
	}
	for _, text := range []string{"WORKSPACE", "> [1]  Calendar", "[2]  Entries", "[5]  Settings", "[6]  Reports"} {
		if !strings.Contains(m.View(), text) {
			t.Fatalf("menu is missing %q", text)
		}
	}
	if strings.Contains(m.View(), "November 2026") {
		t.Fatal("Workspace must not show calendar content")
	}
	date := m.date
	m, _ = press(m, "down")
	if m.menuCursor != 1 || m.screen != workspaceScreen || m.date != date {
		t.Fatal("Down must select without opening content")
	}
	m, cmd := press(m, "enter")
	m = finish(t, m, cmd)
	if m.screen != contentScreen || m.page != entries || strings.Contains(m.View(), "WORKSPACE") {
		t.Fatal("Enter must replace Workspace with content")
	}
	m, _ = press(m, "esc")
	if m.screen != workspaceScreen || m.menuCursor != 1 {
		t.Fatal("Esc must return to the selected Workspace item")
	}
	m, _ = press(m, "up")
	if m.menuCursor != 0 {
		t.Fatal("Up must select the previous item")
	}
}

func TestMenuNumbersFollowOrder(t *testing.T) {
	t.Parallel()
	for i, item := range menuItems() {
		m, _ := newWorkspace(t)
		number := string(rune('1' + i))
		m, cmd := press(m, number)
		m = finish(t, m, cmd)
		if m.page != item.page || m.menuCursor != i {
			t.Fatalf("menu %s opens wrong view", number)
		}
	}
}

func TestSettingsMenuHierarchy(t *testing.T) {
	t.Parallel()
	m, _ := openSettings(t)
	if m.screen != settingsMenuScreen || m.settingsPage != defaultsTab || m.menuCursor != 4 {
		t.Fatal("Workspace 5 must open Settings on Entry defaults")
	}
	if strings.Contains(m.View(), "WORKSPACE") || strings.Contains(m.View(), "Your entry defaults") {
		t.Fatal("Settings must show only its menu")
	}
	m, cmd := press(m, "1")
	m = finish(t, m, cmd)
	if m.screen != contentScreen || m.form.kind != defaultsForm || !strings.Contains(m.View(), "Your entry defaults") {
		t.Fatal("Settings 1 must replace the menu with Entry defaults")
	}
	m, _ = press(m, "esc")
	if m.screen != settingsMenuScreen {
		t.Fatal("Esc must return from content to Settings")
	}
	m, _ = press(m, "down")
	if m.screen != settingsMenuScreen || m.settingsPage != profileTab {
		t.Fatal("Down must select User without opening it")
	}
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.screen != contentScreen || m.form.kind != profileForm || !strings.Contains(m.View(), "Your user settings") {
		t.Fatal("Enter must open User")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "esc")
	if m.screen != workspaceScreen || m.menuCursor != 4 {
		t.Fatal("two Esc presses must return through Settings to Workspace")
	}
	m, _ = press(m, "5")
	m, cmd = press(m, "2")
	m = finish(t, m, cmd)
	if m.screen != contentScreen || m.settingsPage != profileTab {
		t.Fatal("Settings 2 must open User")
	}
}

func TestReportsMenuHierarchy(t *testing.T) {
	t.Parallel()
	for i, name := range reportNames() {
		m, _ := newWorkspace(t)
		m, _ = press(m, "6")
		if m.screen != reportsMenuScreen || strings.Contains(m.View(), "Reports ·") {
			t.Fatal("Workspace 6 must show only the Reports menu")
		}
		m, cmd := press(m, string(rune('1'+i)))
		m = finish(t, m, cmd)
		if m.screen != contentScreen || m.report.group != domain.ReportGroup(i) || !strings.Contains(m.View(), "Reports · "+name) {
			t.Fatalf("Reports item %d must open %s", i+1, name)
		}
		m, _ = press(m, "esc")
		if m.screen != reportsMenuScreen || int(m.report.group) != i {
			t.Fatal("Esc must return to the selected Reports item")
		}
		m, _ = press(m, "esc")
		if m.screen != workspaceScreen || m.menuCursor != 5 {
			t.Fatal("Esc from Reports must return to Workspace")
		}
	}
}

func TestEscapeClosesEditsBeforeReturningToMenus(t *testing.T) {
	t.Parallel()
	m, repo := openSettings(t)
	m, cmd := press(m, "2")
	m = finish(t, m, cmd)
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "U12")
	if m.form.inputs[0].Value() != "U12" || m.screen != contentScreen {
		t.Fatal("numbers in forms must remain text input")
	}
	m, _ = press(m, "tab")
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "esc")
	if m.form.isChoosing || m.form.kind != profileForm || m.form.choice != 0 {
		t.Fatal("Esc must first cancel the dropdown choice")
	}
	m, _ = press(m, "esc")
	if m.form.kind != noForm || m.screen != settingsMenuScreen || repo.profile.ID == "U12" {
		t.Fatal("Esc must cancel the form and return to Settings")
	}
	m, _ = press(m, "esc")
	if m.screen != workspaceScreen {
		t.Fatal("Esc from Settings must return to Workspace")
	}
}

func TestEscapePreservesDraftUntilConfirmed(t *testing.T) {
	t.Parallel()
	m, _ := openTable(t)
	m, _ = press(m, "a")
	m.table.column = commentColumn
	m = replaceCell(t, m, "Unsaved")
	m, _ = press(m, "esc")
	if m.table.editor.isActive || m.table.draft == nil || m.screen != contentScreen {
		t.Fatal("Esc must cancel the cell editor first")
	}
	m, _ = press(m, "esc")
	if !m.isDeleting || m.screen != contentScreen {
		t.Fatal("Esc must request confirmation before discarding a draft")
	}
	m, _ = press(m, "esc")
	if m.table.draft == nil || m.isDeleting {
		t.Fatal("Esc in the dialog must retain the draft")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "y")
	m, _ = press(m, "esc")
	if m.table.draft != nil || m.screen != workspaceScreen {
		t.Fatal("a confirmed discard must permit returning to Workspace")
	}
}
