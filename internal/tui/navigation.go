package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"timme/internal/domain"
)

type menuItem struct {
	page  page
	label string
}

func menuItems() []menuItem {
	return []menuItem{
		{page: calendar, label: "Calendar"},
		{page: entries, label: "Entries"},
		{page: customers, label: "Customers"},
		{page: projects, label: "Projects"},
		{page: settings, label: "Settings"},
		{page: reports, label: "Reports"},
	}
}

func (m Model) hasUnsavedWork() bool {
	return m.form.kind != noForm || m.table.editor.isActive || m.table.draft != nil || m.isDeleting
}

func (m Model) activate(target page) (tea.Model, tea.Cmd) {
	if m.hasUnsavedWork() {
		m.notice = "Save or cancel the current edit before changing views."
		return m, nil
	}
	m.page, m.screen, m.selection = target, contentScreen, 0
	if target == calendar {
		m.calendarPane = calendarGridPane
		m.calendarX = 0
	}
	m.clampSelection()
	for i, item := range menuItems() {
		if item.page == target {
			m.menuCursor = i
		}
	}
	m.notice = ""
	if target == settings {
		m.settingsPage, m.screen = defaultsTab, settingsMenuScreen
		return m, nil
	}
	if target == reports {
		m.report.group, m.screen = domain.YearReport, reportsMenuScreen
		if m.report.period.IsZero() {
			m.report.period = m.date
		}
		return m, nil
	}
	m.isBusy = true
	return m, m.load()
}

func menuSelection(key string, selected, count int) (int, bool) {
	if len(key) == 1 && key[0] >= '1' && key[0] < byte('1'+count) {
		return int(key[0] - '1'), true
	}
	switch key {
	case "up", "k":
		selected = max(0, selected-1)
	case "down", "j":
		selected = min(count-1, selected+1)
	case "tab":
		selected = (selected + 1) % count
	case "shift+tab":
		selected = (selected + count - 1) % count
	case "home":
		selected = 0
	case "end":
		selected = count - 1
	case "enter":
		return selected, true
	}
	return selected, false
}

func (m Model) back() (tea.Model, tea.Cmd) {
	m.notice = ""
	switch m.screen {
	case settingsMenuScreen, reportsMenuScreen:
		m.screen = workspaceScreen
	case contentScreen:
		if m.table.draft != nil {
			m.confirmDeletion(*m.table.draft, true)
			return m, nil
		}
		switch m.page {
		case settings:
			m.screen = settingsMenuScreen
		case reports:
			m.screen = reportsMenuScreen
		default:
			m.screen = workspaceScreen
		}
	}
	return m, nil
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
	if m.navigator.isActive {
		return m.updateNavigator(msg)
	}
	if msg.Type == tea.KeyF6 && !msg.Alt && m.isLoaded {
		return m.openNavigator()
	}
	if m.screen == contentScreen {
		if m.form.kind != noForm {
			return m.updateForm(msg)
		}
		if m.table.editor.isActive {
			return m.updateCell(msg)
		}
	}
	if key == "esc" {
		return m.back()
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
	switch m.screen {
	case workspaceScreen:
		switch key {
		case "c":
			return m.activate(customers)
		case "p":
			return m.activate(projects)
		case "s":
			return m.activate(settings)
		}
		var open bool
		m.menuCursor, open = menuSelection(key, m.menuCursor, len(menuItems()))
		if open {
			return m.activate(menuItems()[m.menuCursor].page)
		}
		return m, nil
	case settingsMenuScreen:
		return m.updateSettingsMenu(key)
	case reportsMenuScreen:
		return m.updateReportsMenu(key)
	}
	if key == "v" && (m.page == calendar || m.page == entries) {
		if m.page == entries {
			return m.activate(calendar)
		}
		return m.activate(entries)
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
