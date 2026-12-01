package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"timme/internal/domain"
)

type settingsTab int

const (
	defaultsTab settingsTab = iota
	profileTab
)

func settingsItems() []string { return []string{"Entry defaults", "User"} }

func (m Model) settingsMenuView() string {
	return m.numberedMenu("SETTINGS", settingsItems(), int(m.settingsPage))
}

func (m Model) updateSettingsMenu(key string) (tea.Model, tea.Cmd) {
	selected, open := menuSelection(key, int(m.settingsPage), len(settingsItems()))
	m.settingsPage = settingsTab(selected)
	if open {
		m.screen, m.isBusy = contentScreen, true
		return m, m.load()
	}
	return m, nil
}

func (m Model) settingsView() string {
	if m.settingsPage == profileTab {
		return m.accent("Your user settings") + "\n\n" +
			"User ID   " + m.data.profile.ID + "\nSSH user  " + m.user + "\n\n" +
			"Interval  " + intervalLabel(m.data.profile.TimeInterval) + "\n\n" +
			m.muted("Your ID uses up to four letters or digits.")
	}
	d := m.data.defaults
	return m.accent("Your entry defaults") + "\n\n" +
		"Project  " + m.projectLabel(d.ProjectID) + "\n\n" +
		"Start    " + d.Start + "\nEnd      " + d.End + "\n\nComment  " + d.Comment
}

func intervalLabel(minutes int) string {
	switch minutes {
	case 0:
		return "Off"
	case 60:
		return "1 hour"
	default:
		return fmt.Sprintf("%d minutes", minutes)
	}
}

func intervalChoices() []string {
	choices := []string{}
	for _, minutes := range domain.TimeIntervals() {
		choices = append(choices, intervalLabel(minutes))
	}
	return choices
}

func (m Model) updateSettings(key string) (tea.Model, tea.Cmd) {
	switch key {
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
