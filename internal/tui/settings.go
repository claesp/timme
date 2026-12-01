package tui

import (
	"fmt"
	"strings"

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
	var b strings.Builder
	b.WriteString(m.accent("SETTINGS") + "\n\n")
	for i, label := range settingsItems() {
		line := fmt.Sprintf("  %d %s", i+1, label)
		if settingsTab(i) == m.settingsPage {
			line = m.accent(fmt.Sprintf("• %d %s", i+1, label))
			if m.focus == settingsMenuPane {
				line = m.highlight(fmt.Sprintf("> %d %s", i+1, label), true)
			}
		}
		b.WriteString(line + "\n\n")
	}
	return strings.TrimSuffix(b.String(), "\n\n")
}

func (m Model) selectSettings(target settingsTab, open bool) (tea.Model, tea.Cmd) {
	if target != m.settingsPage && m.hasUnsavedWork() {
		m.notice = "Save or cancel the current edit before changing settings pages."
		return m, nil
	}
	m.settingsPage, m.notice = target, ""
	if open {
		m.focus = contentPane
		return m, m.focusInput()
	}
	return m, nil
}

func (m Model) updateSettingsMenu(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "1":
		return m.selectSettings(defaultsTab, true)
	case "2":
		return m.selectSettings(profileTab, true)
	case "enter":
		return m.selectSettings(m.settingsPage, true)
	case "up", "k":
		return m.selectSettings(max(defaultsTab, m.settingsPage-1), false)
	case "down", "j":
		return m.selectSettings(min(profileTab, m.settingsPage+1), false)
	case "tab", "shift+tab":
		return m.selectSettings(1-m.settingsPage, false)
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
