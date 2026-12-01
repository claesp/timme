package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func openSettings(t *testing.T) (Model, *memoryRepo) {
	t.Helper()
	m, repo := newModel(t)
	m, _ = press(m, "f6")
	m, cmd := press(m, "5")
	return finish(t, m, cmd), repo
}

func TestSettingsMenuNumberedNavigation(t *testing.T) {
	t.Parallel()
	m, _ := openSettings(t)
	if m.page != settings || m.focus != settingsMenuPane || m.settingsPage != defaultsTab || m.menuCursor != 4 {
		t.Fatal("Workspace 5 must select Entry defaults and focus the Settings menu")
	}
	if !strings.Contains(m.settingsMenuView(), "> 1 Entry defaults") || !strings.Contains(m.settingsMenuView(), "2 User") {
		t.Fatal("the Settings menu must show its numbered items and highlight Entry defaults")
	}
	m, _ = press(m, "2")
	if m.page != settings || m.settingsPage != profileTab || m.focus != contentPane {
		t.Fatal("Settings 2 must open User in the content pane")
	}
	if !strings.Contains(m.contentView(), "Your user settings") {
		t.Fatal("the User menu item must show user settings")
	}
	m, _ = press(m, "f6")
	if m.focus != menuPane {
		t.Fatal("F6 from Settings content must focus Workspace")
	}
	m, _ = press(m, "f6")
	if m.focus != settingsMenuPane {
		t.Fatal("F6 from Workspace must focus the Settings menu")
	}
	m, _ = press(m, "f6")
	if m.focus != contentPane {
		t.Fatal("F6 from the Settings menu must focus content")
	}
	m, _ = press(m, "f6")
	m, cmd := press(m, "5")
	m = finish(t, m, cmd)
	if m.settingsPage != defaultsTab || m.focus != settingsMenuPane {
		t.Fatal("reopening Settings must select Entry defaults")
	}
	m, _ = press(m, "f6")
	m, _ = press(m, "f6")
	m, cmd = press(m, "2")
	m = finish(t, m, cmd)
	if m.page != entries || m.focus != contentPane {
		t.Fatal("Workspace 2 must still open Entries")
	}
}

func TestSettingsMenuArrowsAndTabs(t *testing.T) {
	t.Parallel()
	m, _ := openSettings(t)
	for _, key := range []string{"down", "up", "tab", "shift+tab"} {
		before := m.settingsPage
		m, _ = press(m, key)
		if m.settingsPage == before || m.page != settings || m.focus != settingsMenuPane {
			t.Fatalf("%s must select a Settings item without leaving the menu", key)
		}
	}
	m, _ = press(m, "down")
	m, _ = press(m, "enter")
	if m.focus != contentPane || m.settingsPage != profileTab || m.form.kind != noForm {
		t.Fatal("Enter must open the selected page before editing")
	}
	m, _ = press(m, "enter")
	if m.form.kind != profileForm {
		t.Fatal("Enter in User content must open its form")
	}
}

func TestSettingsMenuPreservesUnsavedEdits(t *testing.T) {
	t.Parallel()
	m, repo := openSettings(t)
	m, _ = press(m, "2")
	m, _ = press(m, "enter")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "U12")
	m, _ = press(m, "f6")
	m, _ = press(m, "f6")
	for _, key := range []string{"1", "up", "tab", "shift+tab"} {
		m, _ = press(m, key)
		if m.settingsPage != profileTab || m.form.kind != profileForm || m.form.inputs[0].Value() != "U12" {
			t.Fatal("Settings navigation must preserve unsaved values and their page")
		}
		if !strings.Contains(m.notice, "Save or cancel") {
			t.Fatal("blocked navigation must explain how to resume")
		}
	}
	m, _ = press(m, "2")
	if m.focus != contentPane || m.form.inputs[0].Value() != "U12" {
		t.Fatal("opening the same Settings page must resume its edit")
	}
	m, _ = press(m, "2")
	if m.form.inputs[0].Value() != "U122" || repo.profile.ID == "U122" {
		t.Fatal("digits in a Settings form must stay unsaved text input")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "f6")
	m, _ = press(m, "f6")
	m, _ = press(m, "1")
	if m.settingsPage != defaultsTab || m.focus != contentPane {
		t.Fatal("canceling the edit must permit switching Settings pages")
	}
}

func TestSettingsThreePaneLayout(t *testing.T) {
	t.Parallel()
	for _, dimensions := range []tea.WindowSizeMsg{
		{Width: 60, Height: 20},
		{Width: 80, Height: 24},
		{Width: 120, Height: 40},
	} {
		m, _ := openSettings(t)
		updated, _ := m.Update(dimensions)
		m = updated.(Model)
		for _, key := range []string{"", "2", "enter", "tab", "enter"} {
			if key != "" {
				m, _ = press(m, key)
			}
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			if len(lines) != dimensions.Height || strings.Count(lines[1], "╔") != 1 || strings.Count(lines[1], "╭") != 2 {
				t.Fatalf("expected three panes and one focused pane at %dx%d", dimensions.Width, dimensions.Height)
			}
			workspace := strings.Index(lines[2], "WORKSPACE")
			settings := strings.Index(lines[2], "SETTINGS")
			if workspace < 0 || settings <= workspace {
				t.Fatal("Settings must appear between Workspace and content")
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > dimensions.Width {
					t.Fatalf("Settings exceeds terminal width: %q", line)
				}
			}
			if dimensions.Width == 80 && key == "" {
				t.Log("\n" + strings.Join(lines, "\n"))
			}
		}
	}
}
