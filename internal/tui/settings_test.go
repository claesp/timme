package tui

import (
	"strings"
	"testing"
)

func TestSettingsUserIDPage(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.projects = nil
	repo.profile.TimeInterval = 30
	m, cmd := openView(t, m, "5")
	m = finish(t, m, cmd)
	m, cmd = press(m, "2")
	m = finish(t, m, cmd)
	if m.settingsPage != profileTab || !strings.Contains(m.View(), "User ID") {
		t.Fatal("Settings must offer a User page without projects")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "id7")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.profile.ID != "ID7" || repo.profile.TimeInterval != 30 || repo.lastUser != "alice" || m.user != "alice" {
		t.Fatal("editing a user ID must retain the authenticated username")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "1")
	if m.settingsPage != defaultsTab {
		t.Fatal("the first Settings menu item must open entry defaults")
	}
}
