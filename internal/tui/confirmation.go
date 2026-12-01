package tui

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

type deleteConfirmation struct {
	entry    domain.Entry
	customer domain.Customer
	project  domain.Project
	isDraft  bool
	focus    int // Cancel is the default. Delete is the second button.
}

func (m *Model) confirmDeletion(entry domain.Entry, isDraft bool) {
	m.deletion = deleteConfirmation{entry: entry, isDraft: isDraft}
	m.isDeleting = true
	m.notice = ""
}

func (m *Model) confirmCatalogDeletion() {
	confirmation := deleteConfirmation{}
	switch m.page {
	case customers:
		if len(m.data.customers) == 0 {
			return
		}
		confirmation.customer = m.data.customers[m.selection]
	case projects:
		if len(m.data.projects) == 0 {
			return
		}
		confirmation.project = m.data.projects[m.selection]
	default:
		return
	}
	m.deletion, m.isDeleting, m.notice = confirmation, true, ""
}

func (m Model) updateDeletion(key string) (tea.Model, tea.Cmd) {
	switch strings.ToLower(key) {
	case "tab", "shift+tab", "left", "right":
		m.deletion.focus = 1 - m.deletion.focus
		return m, nil
	case "n", "esc":
		m.isDeleting, m.notice = false, ""
		return m, nil
	case "enter":
		if m.deletion.focus == 0 {
			m.isDeleting, m.notice = false, ""
			return m, nil
		}
	case "y":
	default:
		return m, nil
	}
	if m.deletion.isDraft {
		m.table.draft, m.table.pending = nil, nil
		m.table.editor = cellEditor{}
		m.isDeleting = false
		m.notice = "Draft discarded."
		m.clampSelection()
		return m, nil
	}
	d := m.deletion
	m.isBusy = true
	if d.customer.ID != 0 {
		return m, m.write(func(ctx context.Context) error { return m.service.DeleteCustomer(ctx, d.customer.ID) })
	}
	if d.project.ID != 0 {
		return m, m.write(func(ctx context.Context) error { return m.service.DeleteProject(ctx, d.project.ID) })
	}
	e := d.entry
	return m, m.write(func(ctx context.Context) error { return m.service.DeleteEntry(ctx, e.ID, e.Revision) })
}

func (m Model) button(label string, focused, dangerous bool) string {
	style := m.renderer.NewStyle().
		Border(lipgloss.RoundedBorder()).Padding(0, 1).
		Foreground(lipgloss.Color("252")).Background(lipgloss.Color("236")).
		BorderForeground(lipgloss.Color("245"))
	if dangerous {
		style = style.Foreground(lipgloss.Color("203")).BorderForeground(lipgloss.Color("203"))
	}
	if focused {
		label = "> " + label
		style = style.Bold(true).Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81")).BorderForeground(lipgloss.Color("81"))
		if dangerous {
			style = style.Foreground(lipgloss.Color("231")).Background(lipgloss.Color("160")).BorderForeground(lipgloss.Color("203"))
		}
	}
	return style.Render(label)
}

func (m Model) buttons(values ...string) string {
	return lipgloss.JoinHorizontal(lipgloss.Top, intersperse(values, " ")...)
}

func (m Model) deletionModal() string {
	width := min(52, m.width-6)
	inner := width - 4
	title, action := "Delete entry?", "Delete"
	warning := "This action cannot be undone."
	e := m.deletion.entry
	detail, label := e.Date+"  "+e.Start+"–"+e.End, m.projectLabel(e.ProjectID)
	if m.deletion.customer.ID != 0 {
		title = "Delete customer?"
		detail, label = m.deletion.customer.Name, "Shared customer"
	}
	if m.deletion.project.ID != 0 {
		title = "Delete project?"
		detail, label = m.deletion.project.Name, m.deletion.project.CustomerName
		warning += " Saved defaults that use this project will change to None."
	}
	if m.deletion.isDraft {
		title, action, warning = "Discard draft row?", "Discard", "The unsaved row will be removed."
	}
	if m.notice != "" {
		warning = m.notice
	}
	if m.isBusy {
		warning = "Deleting..."
	}
	content := strings.Join([]string{
		"", m.accent(title), "",
		ansi.Truncate(detail, inner, "…"),
		ansi.Truncate(label, inner, "…"), "",
		ansi.Hardwrap(warning, inner, true), "",
		m.buttons(m.button("Cancel", m.deletion.focus == 0, false), m.button(action, m.deletion.focus == 1, true)),
		"", m.muted("Tab chooses · Enter acts · Esc cancels"), "",
	}, "\n")
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		lines[i] = " " + ansi.Truncate(line, width-3, "…")
	}
	return m.renderer.NewStyle().Width(width - 2).
		Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("203")).
		Background(lipgloss.Color("235")).Render(strings.Join(lines, "\n"))
}

func (m Model) overlayDeletion(base string) string {
	modal := m.deletionModal()
	return m.overlayPanel(base, modal, (m.height-lipgloss.Height(modal))/2)
}

func (m Model) overlayPanel(base, panel string, top int) string {
	width := lipgloss.Width(panel)
	left := (m.width - width) / 2
	lines := strings.Split(base, "\n")
	for i, line := range strings.Split(panel, "\n") {
		row := top + i
		if row < 0 || row >= len(lines) {
			continue
		}
		background := lines[row] + strings.Repeat(" ", max(0, m.width-ansi.StringWidth(lines[row])))
		prefix := ansi.Cut(background, 0, left)
		prefix += strings.Repeat(" ", max(0, left-ansi.StringWidth(prefix)))
		suffix := ansi.Cut(background, left+width, m.width)
		right := m.width - left - width
		if overflow := ansi.StringWidth(suffix) - right; overflow > 0 {
			// Skip a wide character that straddles the panel's right edge.
			suffix = ansi.Cut(background, left+width+overflow, m.width)
		}
		suffix = strings.Repeat(" ", max(0, right-ansi.StringWidth(suffix))) + suffix
		lines[row] = prefix + line + suffix
	}
	return strings.Join(lines, "\n")
}
