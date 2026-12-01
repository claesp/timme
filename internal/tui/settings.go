package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"timme/internal/domain"
)

type settingsTab int

const (
	defaultsTab settingsTab = iota
	profileTab
)

func (m Model) settingsTabs() string {
	defaults, profile := "Entry defaults", "User"
	if m.settingsPage == defaultsTab {
		defaults = m.highlight(defaults, m.focus == contentPane)
	} else {
		profile = m.highlight(profile, m.focus == contentPane)
	}
	return defaults + "  │  " + profile
}

func (m Model) settingsView() string {
	if m.settingsPage == profileTab {
		return m.settingsTabs() + "\n\n" + m.accent("Your user ID") + "\n\n" +
			"User ID   " + m.data.profile.ID + "\nSSH user  " + m.user + "\n\n" +
			m.muted("Your ID uses up to four letters or digits.")
	}
	d := m.data.defaults
	return m.settingsTabs() + "\n\n" + m.accent("Your entry defaults") + "\n\n" +
		"Project  " + m.projectLabel(d.ProjectID) + "\n\n" +
		"Start    " + d.Start + "\nEnd      " + d.End + "\n\nComment  " + d.Comment
}

func (m Model) updateSettings(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left", "right", "tab", "shift+tab":
		m.settingsPage = 1 - m.settingsPage
	case "enter", "e":
		kind := defaultsForm
		if m.settingsPage == profileTab {
			kind = profileForm
		}
		m.openForm(kind, domain.Entry{})
		return m, textinput.Blink
	}
	return m, nil
}
