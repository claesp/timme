package tui

import (
	"context"
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"timme/internal/domain"
)

type entryColumn int

const (
	projectColumn entryColumn = iota
	startColumn
	endColumn
	commentColumn
	dateColumn
)

func columnNames() []string { return []string{"Project", "Start", "End", "Comment", "Date"} }

type cellEditor struct {
	isActive bool
	input    textinput.Model
	choice   int
	entry    domain.Entry
}

type entryTable struct {
	row        int
	column     entryColumn
	draft      *domain.Entry
	draftIndex int
	editor     cellEditor
	pending    *domain.Entry
}

func (m Model) tableEntries() []domain.Entry {
	if m.table.draft == nil {
		return m.data.entries
	}
	index := min(m.table.draftIndex, len(m.data.entries))
	rows := make([]domain.Entry, 0, len(m.data.entries)+1)
	rows = append(rows, m.data.entries[:index]...)
	rows = append(rows, *m.table.draft)
	return append(rows, m.data.entries[index:]...)
}

func (m *Model) restoreTableSelection() {
	if m.table.pending == nil {
		return
	}
	target := *m.table.pending
	for i, e := range m.data.entries {
		if e.ID == target.ID || (target.ID == 0 && sameEntryValues(e, target)) {
			m.table.row = i
			break
		}
	}
	m.table.pending = nil
}

func sameEntryValues(a, b domain.Entry) bool {
	return a.ProjectID == b.ProjectID && a.Date == b.Date && a.Start == b.Start && a.End == b.End && a.Comment == b.Comment
}

func (m *Model) insertDraft() {
	if m.table.draft != nil {
		m.notice = "Save or discard the draft before adding another row."
		return
	}
	if len(m.data.projects) == 0 {
		m.notice = "Add a customer and a project first."
		return
	}
	date := m.date.Format("2006-01-02")
	if selected, ok := m.selectedEntry(); ok {
		date = selected.Date
	}
	e := m.newEntry(date)
	m.table.draft = &e
	m.table.draftIndex = min(m.table.row+1, len(m.data.entries))
	m.table.row = m.table.draftIndex
	m.notice = "New draft row. Enter edits a cell. Ctrl+S saves. Esc discards."
	if e.End <= e.Start {
		m.table.column = endColumn
		m.notice = "The suggested start reaches the default end. Set a later end time."
	}
}

func (m Model) updateTable(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "left":
		m.table.column = max(projectColumn, m.table.column-1)
	case "right":
		m.table.column = min(dateColumn, m.table.column+1)
	case "up", "k":
		m.table.row--
	case "down", "j":
		m.table.row++
	case "ctrl+f":
		m.table.row += m.visibleEntryRows()
	case "ctrl+b":
		m.table.row -= m.visibleEntryRows()
	case "home":
		m.table.row = 0
	case "end":
		m.table.row = len(m.tableEntries()) - 1
	case "tab":
		m.table.column = (m.table.column + 1) % 5
	case "shift+tab":
		m.table.column = (m.table.column + 4) % 5
	case "a":
		m.insertDraft()
	case "esc":
		if m.table.draft != nil {
			m.confirmDeletion(*m.table.draft, true)
		}
	case "enter", "e":
		e, ok := m.selectedEntry()
		if !ok {
			m.notice = "Press a to add an entry row."
			return m, nil
		}
		if m.table.draft != nil && e.ID != 0 {
			m.notice = "Save or discard the draft before editing another row."
			return m, nil
		}
		return m.beginCell(e)
	case "ctrl+s":
		e, ok := m.selectedEntry()
		if ok && e.ID == 0 {
			return m.saveTableEntry(e)
		}
		m.notice = "Enter edits a saved row. Select the draft row to save it."
	case "d", "delete":
		if m.table.draft != nil {
			if e, ok := m.selectedEntry(); ok && e.ID == 0 {
				m.confirmDeletion(e, true)
				return m, nil
			}
			m.notice = "Save or discard the draft before deleting an entry."
			return m, nil
		}
		if e, ok := m.selectedEntry(); ok {
			m.confirmDeletion(e, false)
		}
	case "shift+up", "pgup", "shift+down", "pgdown", "t":
		if m.hasUnsavedWork() {
			m.notice = "Save or discard the draft before changing months."
			return m, nil
		}
		delta := -1
		if key == "shift+down" || key == "pgdown" {
			delta = 1
		}
		next := moveMonth(m.date, delta)
		if key == "t" {
			next = m.today
		}
		if next.Year() < 1 || next.Year() > 9999 {
			return m, nil
		}
		m.date, m.table.row, m.isBusy = next, 0, true
		return m, m.load()
	}
	m.clampSelection()
	return m, nil
}

func (m Model) beginCell(e domain.Entry) (tea.Model, tea.Cmd) {
	input := textinput.New()
	input.KeyMap.Paste.SetEnabled(false)
	input.Width = max(5, m.contentWidth()-12)
	input.CharLimit = 1000
	value := e.Comment
	switch m.table.column {
	case projectColumn:
		value = m.projectLabel(e.ProjectID)
	case startColumn:
		value, input.CharLimit = e.Start, 5
	case endColumn:
		value, input.CharLimit = e.End, 5
	case dateColumn:
		value, input.CharLimit = e.Date, 10
	}
	input.SetValue(value)
	input.CursorEnd()
	input.PromptStyle = m.renderer.NewStyle().Foreground(lipgloss.Color("81"))
	input.TextStyle = m.renderer.NewStyle()
	m.table.editor = cellEditor{isActive: true, input: input, entry: e}
	for i, p := range m.data.projects {
		if p.ID == e.ProjectID {
			m.table.editor.choice = i
		}
	}
	m.notice = "Editing " + columnNames()[m.table.column] + ". Enter applies. Esc cancels."
	if (m.table.column == startColumn || m.table.column == endColumn) && m.data.profile.TimeInterval > 0 {
		return m, nil
	}
	return m, m.table.editor.input.Focus()
}

func (m Model) editedEntry() domain.Entry {
	editor := m.table.editor
	e := editor.entry
	switch m.table.column {
	case projectColumn:
		e.ProjectID = m.data.projects[editor.choice].ID
	case startColumn:
		e.Start = editor.input.Value()
	case endColumn:
		e.End = editor.input.Value()
	case commentColumn:
		e.Comment = editor.input.Value()
	case dateColumn:
		e.Date = editor.input.Value()
	}
	return e
}

func (m Model) updateCell(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "tab", "shift+tab":
		e := m.editedEntry()
		if e.ID == 0 {
			m.table.draft = &e
		}
		delta := entryColumn(1)
		if msg.String() == "shift+tab" {
			delta = 4
		}
		m.table.column = (m.table.column + delta) % 5
		return m.beginCell(e)
	case "esc":
		m.table.editor, m.table.pending = cellEditor{}, nil
		m.notice = "Cell edit canceled."
		return m, nil
	case "enter", "ctrl+s":
		e := m.editedEntry()
		if e.ID == 0 && msg.String() != "ctrl+s" {
			m.table.draft = &e
			m.table.editor = cellEditor{}
			m.notice = "Draft updated. Ctrl+S saves this row."
			return m, nil
		}
		return m.saveTableEntry(e)
	}
	if m.table.column == projectColumn {
		count := len(m.data.projects)
		switch msg.String() {
		case "up":
			m.table.editor.choice = max(0, m.table.editor.choice-1)
		case "down":
			m.table.editor.choice = min(count-1, m.table.editor.choice+1)
		}
		return m, nil
	}
	if (m.table.column == startColumn || m.table.column == endColumn) && m.data.profile.TimeInterval > 0 {
		m.table.editor.input.SetValue(m.adjustTime(m.table.editor.input.Value(), msg.String()))
		return m, nil
	}
	var cmd tea.Cmd
	m.table.editor.input, cmd = m.table.editor.input.Update(msg)
	return m, cmd
}

func (m Model) saveTableEntry(e domain.Entry) (tea.Model, tea.Cmd) {
	m.table.pending = &e
	m.isBusy = true
	return m, m.write(func(ctx context.Context) error { return m.service.SaveEntry(ctx, e) })
}

func (m Model) entryValues(e domain.Entry) []string {
	return []string{m.projectLabel(e.ProjectID), e.Start, e.End, e.Comment, e.Date}
}

func (m Model) visibleEntryRows() int {
	return max(2, m.contentHeight()-10)
}

func (m Model) tableView() string {
	rows := m.tableEntries()
	width := m.contentWidth()
	remaining := width - 24 // Two clock columns, the date, and four separators.
	projectWidth := max(5, remaining*45/100)
	widths := []int{projectWidth, 5, 5, remaining - projectWidth, 10}
	height := m.visibleEntryRows() + 1
	if m.table.editor.isActive && m.table.column == projectColumn {
		height = max(2, height-(min(3, len(m.data.projects))-1))
	}
	columns := make([]string, 0, len(widths))
	for column, name := range columnNames() {
		values := make([]table.Row, 0, len(rows))
		for row, e := range rows {
			if m.table.editor.isActive && row == m.table.row {
				e = m.editedEntry()
			}
			value := m.entryValues(e)[column]
			if e.ID == 0 && column == 0 {
				value = "+ " + value
			}
			values = append(values, table.Row{value})
		}
		selected := m.renderer.NewStyle().Foreground(lipgloss.Color("252")).Background(lipgloss.Color("236"))
		if entryColumn(column) == m.table.column {
			selected = m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81"))
			if m.table.editor.isActive {
				selected = selected.Background(lipgloss.Color("156"))
			}
			if m.focus == menuPane {
				selected = m.renderer.NewStyle().Bold(true).Underline(true)
			}
		}
		styles := table.Styles{
			Header: m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("81")),
			Cell:   m.renderer.NewStyle(), Selected: selected,
		}
		widget := table.New(
			table.WithColumns([]table.Column{{Title: name, Width: widths[column]}}),
			table.WithRows(values), table.WithWidth(widths[column]),
			table.WithHeight(height), table.WithStyles(styles),
		)
		widget.MoveDown(m.table.row)
		columns = append(columns, widget.View())
	}
	grid := lipgloss.JoinHorizontal(lipgloss.Top, intersperse(columns, m.muted("│"))...)
	header := m.accent("Entries · " + m.date.Format("January 2006"))
	toolbar := m.buttons(m.button("Add a", false, false), m.button("Save ^S", false, false), m.button("Delete d", false, true))
	if len(rows) == 0 {
		return header + "\n\n" + grid + "\nNo entries. Press a to add a row.\n" + toolbar
	}
	e := rows[m.table.row]
	detail := fmt.Sprintf("Row %d/%d · %s", m.table.row+1, len(rows), columnNames()[m.table.column])
	value := m.entryValues(e)[m.table.column]
	if e.ID == 0 {
		detail += " · DRAFT"
	}
	if m.table.editor.isActive {
		if m.table.column == projectColumn {
			value = m.projectSelector(m.table.editor.choice, false, m.focus == contentPane)
		} else if (m.table.column == startColumn || m.table.column == endColumn) && m.data.profile.TimeInterval > 0 {
			value = "< " + m.table.editor.input.Value() + " >"
		} else {
			value = m.table.editor.input.View()
		}
		detail += " · EDITING"
	}
	return header + "\n\n" + grid + "\n" + m.muted(detail) + "\n" + value + "\n" + toolbar
}

func intersperse(values []string, separator string) []string {
	result := make([]string, 0, len(values)*2-1)
	for i, value := range values {
		if i > 0 {
			result = append(result, separator)
		}
		result = append(result, value)
	}
	return result
}
