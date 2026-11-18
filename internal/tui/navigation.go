package tui

import (
	"context"
	"strings"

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
		{page: entries, label: "Entries", shortcut: "5"},
		{page: customers, label: "Customers", shortcut: "2"},
		{page: projects, label: "Projects", shortcut: "3"},
		{page: settings, label: "Settings", shortcut: "4"},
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
	if key == "tab" || key == "shift+tab" {
		if m.focus == menuPane {
			m.focus = contentPane
			return m, m.focusInput()
		}
		m.focus = menuPane
		for i := range m.form.inputs {
			m.form.inputs[i].Blur()
		}
		m.table.editor.input.Blur()
		return m, nil
	}
	if m.isBusy {
		return m, nil
	}
	if m.focus == menuPane {
		switch key {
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
	} else {
		if m.form.kind != noForm {
			return m.updateForm(msg)
		}
		if m.table.editor.isActive {
			return m.updateCell(msg)
		}
		if m.isDeleting {
			return m.updateDeletion(key)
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
	switch key {
	case "1":
		return m.activate(calendar)
	case "2", "c":
		return m.activate(customers)
	case "3", "p":
		return m.activate(projects)
	case "4", "s":
		return m.activate(settings)
	case "5":
		return m.activate(entries)
	case "v":
		if m.page == entries {
			return m.activate(calendar)
		}
		return m.activate(entries)
	}
	if m.focus == menuPane {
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
		case "up", "k":
			m.selection--
		case "down", "j":
			m.selection++
		case "n":
			m.openForm(customerForm, domain.Entry{})
			return m, textinput.Blink
		case "enter":
			if len(m.data.customers) > 0 {
				m.openForm(projectForm, domain.Entry{})
				m.form.choice = m.selection
				return m, textinput.Blink
			}
		}
	case projects:
		switch key {
		case "up", "k":
			m.selection--
		case "down", "j":
			m.selection++
		case "n", "enter":
			m.openForm(projectForm, domain.Entry{})
			return m, textinput.Blink
		}
	case settings:
		if key == "enter" || key == "e" {
			m.openForm(defaultsForm, domain.Entry{})
			return m, textinput.Blink
		}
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

func (m Model) updateDeletion(key string) (tea.Model, tea.Cmd) {
	switch strings.ToLower(key) {
	case "y":
		e, ok := m.selectedEntry()
		if !ok {
			m.isDeleting = false
			return m, nil
		}
		m.isBusy = true
		return m, m.write(func(ctx context.Context) error { return m.service.DeleteEntry(ctx, e.ID, e.Revision) })
	case "n", "esc":
		m.isDeleting, m.notice = false, ""
	}
	return m, nil
}
