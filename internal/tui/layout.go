package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) contentWidth() int { return m.width - 4 }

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

func (m Model) highlight(value string) string {
	return m.renderer.NewStyle().Bold(true).
		Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81")).Render(value)
}

func (m Model) renderScreen(content string) string {
	lines := strings.Split(content, "\n")
	lines = lines[:min(len(lines), m.contentHeight())]
	for i, line := range lines {
		lines[i] = " " + ansi.Truncate(line, m.width-3, "…")
	}
	return m.renderer.NewStyle().
		Width(m.width - 2).Height(m.contentHeight()).
		Border(lipgloss.DoubleBorder()).BorderForeground(lipgloss.Color("81")).
		Render(strings.Join(lines, "\n"))
}

func (m Model) numberedMenu(title string, items []string, selected int) string {
	var b strings.Builder
	b.WriteString(m.accent(title) + "\n\n")
	for i, label := range items {
		line := fmt.Sprintf("  %d %s", i+1, label)
		if i == selected {
			line = m.highlight(fmt.Sprintf("> %d %s", i+1, label))
		}
		b.WriteString(line + "\n\n")
	}
	return strings.TrimSuffix(b.String(), "\n\n")
}

func (m Model) menuView() string {
	labels := []string{}
	for _, item := range menuItems() {
		labels = append(labels, item.label)
	}
	return m.numberedMenu("WORKSPACE", labels, m.menuCursor)
}

func (m Model) screenView() string {
	switch m.screen {
	case workspaceScreen:
		return m.menuView()
	case settingsMenuScreen:
		return m.settingsMenuView()
	case reportsMenuScreen:
		return m.numberedMenu("REPORTS", reportNames(), int(m.report.group))
	default:
		return m.contentView()
	}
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
	switch m.screen {
	case workspaceScreen:
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("Enter", "open")},
			{binding("1–6", "open"), binding("q", "quit")},
		}
	case settingsMenuScreen:
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("Enter", "open")},
			{binding("1/2", "open"), binding("Esc", "Workspace")},
		}
	case reportsMenuScreen:
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("Enter", "open")},
			{binding("1–5", "open"), binding("Esc", "Workspace")},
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
			{binding("Enter", "edit"), binding("Esc", "Settings menu")},
			{binding("r", "refresh"), binding("q", "quit")},
		}
	case reports:
		return [][]key.Binding{
			{binding("↑/↓", "row"), binding("Esc", "Reports menu")},
			{binding("Shift+↑", "prev period"), binding("Shift+↓", "next period"), binding("r", "refresh")},
		}
	}
	return [][]key.Binding{{binding("r", "retry")}, {binding("q", "quit")}}
}

// View renders one full-screen menu or content view.
func (m Model) View() string {
	if m.width < 60 || m.height < 20 {
		return "Timme needs a terminal of at least 60 columns and 20 rows.\nResize the terminal. Press Ctrl+C to disconnect.\n"
	}
	header := m.accent("TIMME") + m.muted("  /  "+m.user) + "  Time reporting"
	status := m.notice
	if status == "" && m.screen != contentScreen && !m.isBusy {
		status = "Select an option."
	}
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
	global := "Esc back or cancel · Ctrl+C quit"
	view := strings.Join([]string{
		ansi.Truncate(header, m.width, "…"),
		m.renderScreen(m.screenView()),
		ansi.Truncate(status, m.width, "…"),
		helper.ShortHelpView(rows[0]), helper.ShortHelpView(rows[1]),
		m.muted(global),
	}, "\n")
	if m.isDeleting {
		return m.overlayDeletion(view)
	}
	return view
}
