package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"timme/internal/domain"
)

type menuItem struct {
	page     page
	label    string
	shortcut string
}

func menuItems() []menuItem {
	return []menuItem{
		{page: calendar, label: "Calendar", shortcut: "1"},
		{page: entries, label: "Entries", shortcut: "2"},
		{page: customers, label: "Customers", shortcut: "3"},
		{page: projects, label: "Projects", shortcut: "4"},
		{page: settings, label: "Settings", shortcut: "5"},
		{page: reports, label: "Reports", shortcut: "6"},
	}
}

func (m Model) hasUnsavedWork() bool {
	return m.form.kind != noForm || m.table.editor.isActive || m.table.draft != nil || m.isDeleting
}

func (m Model) activate(target page) (tea.Model, tea.Cmd) {
	if m.hasUnsavedWork() {
		if target != m.page {
			m.notice = "Save or cancel the current edit before changing views."
			return m, nil
		}
		m.focus = contentPane
		return m, m.focusInput()
	}
	m.page, m.focus, m.selection = target, contentPane, 0
	if target == settings {
		m.settingsPage, m.focus = defaultsTab, settingsMenuPane
	}
	if target == reports && m.report.period.IsZero() {
		m.report.period = m.date
	}
	m.clampSelection()
	for i, item := range menuItems() {
		if item.page == target {
			m.menuCursor = i
		}
	}
	m.notice = ""
	m.isBusy = true
	return m, m.load()
}

func (m *Model) focusInput() tea.Cmd {
	if m.table.editor.isActive {
		return m.table.editor.input.Focus()
	}
	if m.form.kind != noForm && m.form.focus < len(m.form.inputs) {
		return m.form.inputs[m.form.focus].Focus()
	}
	return nil
}

func (m Model) updateKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		return m, tea.Quit
	}
	if m.width < 60 || m.height < 20 {
		// Do not accept actions when their confirmation controls cannot be shown.
		return m, nil
	}
	if m.isBusy {
		return m, nil
	}
	if m.isDeleting {
		return m.updateDeletion(key)
	}
	switch m.focus {
	case menuPane:
		switch key {
		case "tab":
			m.menuCursor = (m.menuCursor + 1) % len(menuItems())
			return m, nil
		case "shift+tab":
			m.menuCursor = (m.menuCursor + len(menuItems()) - 1) % len(menuItems())
			return m, nil
		case "up", "k":
			m.menuCursor = max(0, m.menuCursor-1)
			return m, nil
		case "down", "j":
			m.menuCursor = min(len(menuItems())-1, m.menuCursor+1)
			return m, nil
		case "enter":
			return m.activate(menuItems()[m.menuCursor].page)
		case "esc":
			m.focus = contentPane
			return m, m.focusInput()
		}
	case settingsMenuPane:
		if key != "q" && key != "r" {
			return m.updateSettingsMenu(key)
		}
	default:
		if m.form.kind != noForm {
			return m.updateForm(msg)
		}
		if m.table.editor.isActive {
			return m.updateCell(msg)
		}
	}
	if key == "q" {
		return m, tea.Quit
	}
	if key == "r" {
		if m.hasUnsavedWork() {
			m.notice = "Save or cancel the current edit before refreshing."
			return m, nil
		}
		m.isBusy, m.notice = true, ""
		return m, m.load()
	}
	if !m.isLoaded {
		return m, nil
	}
	for _, item := range menuItems() {
		if key == item.shortcut {
			return m.activate(item.page)
		}
	}
	switch key {
	case "c":
		return m.activate(customers)
	case "p":
		return m.activate(projects)
	case "s":
		return m.activate(settings)
	case "v":
		if m.page == entries {
			return m.activate(calendar)
		}
		return m.activate(entries)
	}
	if m.focus != contentPane {
		return m, nil
	}
	m.notice = ""
	switch m.page {
	case calendar:
		return m.updateCalendar(key)
	case entries:
		return m.updateTable(key)
	case customers:
		switch key {
		case "d", "delete":
			m.confirmCatalogDeletion()
		case "up", "k":
			m.selection--
		case "down", "j":
			m.selection++
		case "a":
			m.openForm(customerForm, domain.Entry{})
			return m, textinput.Blink
		case "enter":
			if len(m.data.customers) > 0 {
				m.openCustomer(m.data.customers[m.selection])
				return m, textinput.Blink
			}
		}
	case projects:
		switch key {
		case "d", "delete":
			m.confirmCatalogDeletion()
		case "up", "k":
			m.selection--
		case "down", "j":
			m.selection++
		case "a":
			m.openForm(projectForm, domain.Entry{})
			return m, textinput.Blink
		case "enter":
			if len(m.data.projects) > 0 {
				m.openProject(m.data.projects[m.selection])
				return m, textinput.Blink
			}
		}
	case settings:
		return m.updateSettings(key)
	case reports:
		return m.updateReports(key)
	}
	m.clampSelection()
	return m, nil
}

func (m Model) selectedEntry() (domain.Entry, bool) {
	values, index := m.dayEntries(), m.selection
	if m.page == entries {
		values, index = m.tableEntries(), m.table.row
	}
	if index < 0 || index >= len(values) {
		return domain.Entry{}, false
	}
	return values[index], true
}
