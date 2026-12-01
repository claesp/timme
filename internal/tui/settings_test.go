package tui

import (
	"strings"
	"testing"

	"timme/internal/domain"
)

func TestSettingsFormsReturnToMenu(t *testing.T) {
	t.Parallel()
	for _, number := range []string{"1", "2"} {
		for _, action := range []string{"save", "esc", "cancel"} {
			t.Run(number+"/"+action, func(t *testing.T) {
				m, repo := openSettings(t)
				m, cmd := press(m, number)
				m = finish(t, m, cmd)
				kind, field, value := defaultsForm, 1, "09:00"
				if number == "2" {
					kind, field, value = profileForm, 0, "NEW1"
				}
				if m.form.kind != kind || m.screen != contentScreen {
					t.Fatal("selecting a Settings item must open its form directly")
				}
				m.form.inputs[field].SetValue(value)
				key := "enter"
				switch action {
				case "esc":
					key = "esc"
				case "cancel":
					for m.form.focus != len(m.form.inputs)+1 {
						m, _ = press(m, "tab")
					}
				}
				m, cmd = press(m, key)
				m = finish(t, m, cmd)
				if m.screen != settingsMenuScreen || m.form.kind != noForm || m.isBusy {
					t.Fatal("save, Esc, and Cancel must return to the Settings menu")
				}
				if !strings.Contains(m.View(), "> ["+number+"] ") {
					t.Fatal("the menu must retain the selected Settings item")
				}
				got := repo.defaults.Start
				if number == "2" {
					got = repo.profile.ID
				}
				if (got == value) != (action == "save") {
					t.Fatalf("action %s stored %q", action, got)
				}
			})
		}
	}
}

func TestSettingsSaveErrorsRetainForms(t *testing.T) {
	t.Parallel()
	for _, number := range []string{"1", "2"} {
		m, repo := openSettings(t)
		m, cmd := press(m, number)
		m = finish(t, m, cmd)
		if number == "1" {
			m.form.inputs[1].SetValue("23:00")
		} else {
			m.form.inputs[0].SetValue("NEW1")
			repo.saveErr = domain.ErrDuplicateReferenceID
		}
		m, cmd = press(m, "enter")
		m = finish(t, m, cmd)
		if m.screen != contentScreen || m.form.kind == noForm || m.notice == "" {
			t.Fatal("a save error must keep the form open")
		}
		m, _ = press(m, "esc")
		if m.screen != settingsMenuScreen {
			t.Fatal("Esc after a save error must return to Settings")
		}
	}
}

func TestSettingsLoadErrorReturnsToMenu(t *testing.T) {
	t.Parallel()
	m, _ := openSettings(t)
	m, _ = press(m, "2")
	updated, _ := m.Update(snapshot{err: domain.Invalid("settings load failed")})
	m = updated.(Model)
	if m.screen != settingsMenuScreen || m.form.kind != noForm || m.notice != "settings load failed" {
		t.Fatal("a load error must return to the menu without opening stale values")
	}
}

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
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "id7")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.profile.ID != "ID7" || repo.profile.TimeInterval != 30 || repo.lastUser != "alice" || m.user != "alice" {
		t.Fatal("editing a user ID must retain the authenticated username")
	}
	if m.screen != settingsMenuScreen || m.form.kind != noForm {
		t.Fatal("saving must return to the Settings menu")
	}
	m, cmd = press(m, "1")
	m = finish(t, m, cmd)
	if m.settingsPage != defaultsTab || m.form.kind != defaultsForm {
		t.Fatal("the first Settings menu item must open entry defaults")
	}
}
