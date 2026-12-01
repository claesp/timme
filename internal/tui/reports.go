package tui

import (
	"fmt"
	"strconv"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"timme/internal/domain"
)

type reportState struct {
	group  domain.ReportGroup
	period time.Time
	row    int
}

func reportNames() []string { return []string{"Year", "Month", "Day", "Project", "Customer"} }

func (m Model) updateReports(key string) (tea.Model, tea.Cmd) {
	reload := false
	switch key {
	case "left", "right", "tab", "shift+tab":
		delta := domain.ReportGroup(1)
		if key == "left" || key == "shift+tab" {
			delta = 4
		}
		m.report.group = (m.report.group + delta) % 5
		m.report.row, reload = 0, true
	case "shift+up", "shift+down", "pgup", "pgdown":
		delta := 1
		if key == "shift+up" || key == "pgup" {
			delta = -1
		}
		next := m.report.period.AddDate(delta, 0, 0)
		if m.report.group == domain.DayReport {
			next = moveMonth(m.report.period, delta)
		}
		if next.Year() < 1 || next.Year() > 9999 {
			return m, nil
		}
		m.report.period, m.report.row, reload = next, 0, true
	case "up":
		m.report.row--
	case "down":
		m.report.row++
	case "home":
		m.report.row = 0
	case "end":
		m.report.row = len(m.data.report.Rows) - 1
	}
	m.report.row = max(0, min(m.report.row, len(m.data.report.Rows)-1))
	if reload {
		m.isBusy = true
		return m, m.load()
	}
	return m, nil
}

func (m Model) reportsView() string {
	name := reportNames()[m.report.group]
	period := m.report.period.Format("2006")
	if m.report.group == domain.DayReport {
		period = m.report.period.Format("January 2006")
	}
	header := m.accent("Reports · "+name) + "\n" + m.muted(period+" · User ID "+m.data.profile.ID) + "\n"
	data := m.data.report
	total := fmt.Sprintf("Total %s · %d entries", duration(data.Minutes), data.Entries)
	if len(data.Rows) == 0 {
		return header + "\nNo time entries in this period.\n\n" + total
	}
	rows := make([]table.Row, 0, len(data.Rows))
	for _, row := range data.Rows {
		rows = append(rows, table.Row{row.ID, row.Label, duration(row.Minutes), strconv.Itoa(row.Entries)})
	}
	selected := m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81"))
	if m.focus == menuPane {
		selected = m.renderer.NewStyle().Bold(true).Underline(true)
	}
	widget := table.New(
		table.WithColumns([]table.Column{{Title: "ID", Width: 5}, {Title: name, Width: m.contentWidth() - 21}, {Title: "Hours", Width: 8}, {Title: "Entries", Width: 8}}),
		table.WithRows(rows), table.WithWidth(m.contentWidth()),
		table.WithStyles(table.Styles{Header: m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("81")), Cell: m.renderer.NewStyle(), Selected: selected}),
		table.WithHeight(max(2, m.contentHeight()-5)),
	)
	widget.MoveDown(m.report.row)
	return header + widget.View() + "\n" + m.success(total) + "\n" + m.muted(fmt.Sprintf("Row %d/%d", m.report.row+1, len(rows)))
}
