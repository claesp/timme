package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const menuWidth = 18

func (m Model) settingsMenuWidth() int {
	// Reserve at least 24 columns for the content pane at the minimum terminal width.
	return min(22, max(16, m.width-menuWidth-2-24))
}

func (m Model) contentWidth() int {
	width := m.width - menuWidth - 4
	if m.page == settings {
		width -= m.settingsMenuWidth() + 1
	}
	return width
}

func (m Model) contentHeight() int { return m.height - 7 }

func (m Model) accent(value string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color("81")).Bold(true).Render(value)
}

func (m Model) muted(value string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color("245")).Render(value)
}

func (m Model) success(value string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color("156")).Render(value)
}

func (m Model) highlight(value string, active bool) string {
	style := m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	if active {
		style = style.Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81"))
	}
	return style.Render(value)
}

func (m Model) renderPane(content string, width int, active bool) string {
	lines := strings.Split(content, "\n")
	lines = lines[:min(len(lines), m.contentHeight())]
	for i, line := range lines {
		lines[i] = " " + ansi.Truncate(line, width-3, "…")
	}
	border := lipgloss.RoundedBorder()
	color := lipgloss.Color("240")
	if active {
		border, color = lipgloss.DoubleBorder(), lipgloss.Color("81")
	}
	return m.renderer.NewStyle().
		Width(width - 2).Height(m.contentHeight()).
		Border(border).BorderForeground(color).
		Render(strings.Join(lines, "\n"))
}

func (m Model) menuView() string {
	var b strings.Builder
	b.WriteString(m.accent("WORKSPACE") + "\n\n")
	for i, item := range menuItems() {
		marker := "  "
		if item.page == m.page {
			marker = "• "
		}
		line := marker + item.shortcut + " " + item.label
		if m.focus == menuPane && i == m.menuCursor {
			line = m.highlight("> "+item.shortcut+" "+item.label, true)
		}
		if m.focus != menuPane && item.page == m.page {
			line = m.accent(line)
		}
		b.WriteString(line + "\n\n")
	}
	return strings.TrimSuffix(b.String(), "\n\n")
}

func (m Model) contentView() string {
	if m.form.kind != noForm {
		return m.formView()
	}
	if !m.isLoaded {
		return "Loading your workspace..."
	}
	switch m.page {
	case calendar:
		return m.calendarView()
	case entries:
		return m.tableView()
	case customers, projects:
		return m.catalogView()
	case settings:
		return m.settingsView()
	case reports:
		return m.reportsView()
	}
	return ""
}

func binding(keys, description string) key.Binding {
	return key.NewBinding(key.WithKeys(keys), key.WithHelp(keys, description))
}

func (m Model) helpRows() [][]key.Binding {
	if m.focus == menuPane {
		return [][]key.Binding{
			{binding("↑/↓", "menu"), binding("Enter", "open view")},
			{binding("1–6", "open view"), binding("q", "quit")},
		}
	}
	if m.focus == settingsMenuPane {
		return [][]key.Binding{
			{binding("↑/↓", "select page"), binding("Enter", "open page")},
			{binding("1/2", "open page"), binding("Tab/Shift+Tab", "select page")},
		}
	}
	if m.form.kind != noForm {
		enter := "save"
		escape := "cancel"
		if m.form.focus == len(m.form.inputs)+1 {
			enter = "cancel"
		}
		controls := []key.Binding{binding("Tab/Shift+Tab", "field")}
		if m.form.choiceSelected() {
			enter = "open list"
			if m.form.isChoosing {
				controls = append(controls, binding("↑/↓", "choice"))
				enter = "apply choice"
				escape = "cancel choice"
			}
		} else if m.form.focus == 0 && m.form.kind == projectForm {
			controls = append(controls, binding("←/→", "customer"))
		} else if m.form.isTimeField(m.form.focus) && m.data.profile.TimeInterval > 0 {
			controls = append(controls, binding("←/→", intervalLabel(m.data.profile.TimeInterval)))
		}
		return [][]key.Binding{
			controls,
			{binding("Enter", enter), binding("Esc", escape)},
		}
	}
	if m.isDeleting {
		return [][]key.Binding{{binding("Tab/←/→", "button"), binding("Enter", "choose")}, {binding("Esc/n", "cancel"), binding("y", "confirm")}}
	}
	if m.table.editor.isActive {
		if m.table.column == projectColumn {
			return [][]key.Binding{
				{binding("↑/↓", "project"), binding("Enter", "apply")},
				{binding("Tab/Shift+Tab", "field"), binding("Esc", "cancel")},
			}
		}
		if (m.table.column == startColumn || m.table.column == endColumn) && m.data.profile.TimeInterval > 0 {
			return [][]key.Binding{
				{binding("←/→", intervalLabel(m.data.profile.TimeInterval)), binding("Enter", "apply")},
				{binding("Tab/Shift+Tab", "field"), binding("Esc", "cancel")},
			}
		}
		return [][]key.Binding{
			{binding("Enter", "apply cell"), binding("Esc", "cancel cell")},
			{binding("Tab/Shift+Tab", "field"), binding("Ctrl+S", "save row")},
		}
	}
	switch m.page {
	case calendar:
		return [][]key.Binding{
			{binding("Arrows", "day"), binding("Shift+↑", "prev month"), binding("Shift+↓", "next month")},
			{binding("Enter", "edit"), binding("a", "add"), binding("j/k", "entry"), binding("d", "delete"), binding("v", "table")},
		}
	case entries:
		return [][]key.Binding{
			{binding("Arrows", "cell"), binding("Enter", "edit"), binding("a", "add"), binding("Ctrl+S", "save")},
			{binding("Ctrl+F/B", "page"), binding("Shift+↑", "prev month"), binding("Shift+↓", "next month"), binding("v", "grid"), binding("d", "delete")},
		}
	case customers:
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("a", "add customer"), binding("d", "delete")},
			{binding("Enter", "edit customer"), binding("r", "refresh")},
		}
	case projects:
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("a", "add project"), binding("d", "delete")},
			{binding("Enter", "edit project"), binding("r", "refresh")},
		}
	case settings:
		return [][]key.Binding{
			{binding("Enter", "edit"), binding("F6", "next pane")},
			{binding("r", "refresh"), binding("q", "quit")},
		}
	case reports:
		return [][]key.Binding{
			{binding("←/→", "report"), binding("↑/↓", "row")},
			{binding("Shift+↑", "prev period"), binding("Shift+↓", "next period"), binding("r", "refresh")},
		}
	}
	return [][]key.Binding{{binding("r", "retry")}, {binding("q", "quit")}}
}

// View renders workspace, optional settings menu, and content panes with visible focus.
func (m Model) View() string {
	if m.width < 60 || m.height < 20 {
		return "Timme needs a terminal of at least 60 columns and 20 rows.\nResize the terminal. Press Ctrl+C to disconnect.\n"
	}
	header := m.accent("TIMME") + m.muted("  /  "+m.user) + "  Time reporting"
	left := m.renderPane(m.menuView(), menuWidth, m.focus == menuPane)
	panes := []string{left}
	if m.page == settings {
		panes = append(panes,
			m.renderPane(m.settingsMenuView(), m.settingsMenuWidth(), m.focus == settingsMenuPane),
		)
	}
	panes = append(panes, m.renderPane(m.contentView(), m.contentWidth()+3, m.focus == contentPane))
	status := m.notice
	if status == "Saved." {
		status = m.success(status)
	} else {
		status = m.renderer.NewStyle().Foreground(lipgloss.Color("222")).Render(status)
	}
	if m.isBusy {
		status = m.muted("Saving or loading...")
	}
	helper := help.New()
	helper.Width = m.width
	helper.ShortSeparator = "   "
	helper.Styles.ShortKey = m.renderer.NewStyle().Foreground(lipgloss.Color("81"))
	helper.Styles.ShortDesc = m.renderer.NewStyle().Foreground(lipgloss.Color("245"))
	helper.Styles.ShortSeparator = m.renderer.NewStyle().Foreground(lipgloss.Color("240"))
	rows := m.helpRows()
	focused := "content"
	switch m.focus {
	case menuPane:
		focused = "Workspace"
	case settingsMenuPane:
		focused = "Settings"
	}
	global := "F6 switch pane · Focus: " + focused + " · Ctrl+C quit"
	view := strings.Join([]string{
		ansi.Truncate(header, m.width, "…"),
		lipgloss.JoinHorizontal(lipgloss.Top, intersperse(panes, " ")...),
		ansi.Truncate(status, m.width, "…"),
		helper.ShortHelpView(rows[0]), helper.ShortHelpView(rows[1]),
		m.muted(global),
	}, "\n")
	if m.isDeleting {
		return m.overlayDeletion(view)
	}
	return view
}
