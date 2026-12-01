package tui

import (
	"fmt"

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
