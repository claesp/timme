package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m Model) contentWidth() int {
	isWidePage := m.page == calendar || m.page == projects
	isContentView := m.screen == contentScreen && m.form.kind == noForm
	if isWidePage && isContentView {
		return m.width - 4
	}
	return min(112, m.width-4)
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

func (m Model) highlight(value string) string {
	return m.renderer.NewStyle().Bold(true).
		Foreground(lipgloss.Color("16")).Background(lipgloss.Color("81")).Render(value)
}

func (m Model) menuNumber(number string, selected bool) string {
	style := m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("183"))
	if selected {
		style = style.Foreground(lipgloss.Color("16")).Background(lipgloss.Color("183"))
	}
	return style.Render("[" + number + "]")
}

func (m Model) renderScreen(content string) string {
	lines := strings.Split(content, "\n")
	lines = lines[:min(len(lines), m.contentHeight())]
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, m.contentWidth(), "…")
	}
	content = strings.Join(lines, "\n")
	content = m.renderer.NewStyle().Width(lipgloss.Width(content)).Render(content)
	content = m.renderer.Place(
		m.width-2,
		m.contentHeight(),
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
	return m.renderer.NewStyle().
		Width(m.width - 2).Height(m.contentHeight()).
		Border(lipgloss.DoubleBorder()).BorderForeground(lipgloss.Color("81")).
		Render(content)
}

func (m Model) numberedMenu(title string, items []string, selected int) string {
	var b strings.Builder
	width := min(44, m.contentWidth())
	b.WriteString(m.renderer.NewStyle().Width(width).Align(lipgloss.Center).
		Bold(true).Foreground(lipgloss.Color("81")).Render(title))
	b.WriteString("\n" + m.muted(strings.Repeat("─", width)) + "\n\n")
	spaced := m.contentHeight() >= len(items)*2+2
	for i, label := range items {
		number := m.menuNumber(strconv.Itoa(i+1), false)
		line := "  " + number + "  " + label
		if i == selected {
			number = m.menuNumber(strconv.Itoa(i+1), true)
			line = "> " + number + "  " + label
			line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)-2)) + " <"
			line = m.highlight(line)
		} else {
			line = m.renderer.NewStyle().Width(width).Render(line)
		}
		b.WriteString(line)
		if i < len(items)-1 {
			b.WriteByte('\n')
			if spaced {
				b.WriteByte('\n')
			}
		}
	}
	return b.String()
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
		return "Loading settings..."
	case reports:
		return m.reportsView()
	}
	return ""
}

func binding(keys, description string) key.Binding {
	return key.NewBinding(key.WithKeys(keys), key.WithHelp(keys, description))
}

func (m Model) helpRows() [][]key.Binding {
	if m.navigator.isActive {
		return [][]key.Binding{
			{binding("↑/↓", "select"), binding("Tab", "complete"), binding("Enter", "open selection")},
			{binding("Esc/F6", "cancel"), binding("5.1", "Entry defaults"), binding("6.3", "Day report")},
		}
	}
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
		} else if m.form.isTimeField(m.form.focus) {
			if m.data.profile.TimeInterval > 0 {
				controls = append(controls, binding("←/→", intervalLabel(m.data.profile.TimeInterval)))
			} else {
				controls = append(controls, binding("Ctrl+U", "clear time"))
				enter = "replace time"
			}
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
		arrows, tab := binding("Arrows", "day"), binding("Tab", "entries")
		if m.calendarPane == calendarEntriesPane {
			return [][]key.Binding{
				{binding("↑/↓", "entry"), binding("Tab", "calendar"), binding("Shift+←/→", "columns")},
				{binding("Enter", "edit"), binding("a", "add"), binding("j/k", "entry"), binding("d", "delete"), binding("v", "table")},
			}
		}
		return [][]key.Binding{
			{arrows, tab, binding("Shift+↑", "prev month"), binding("Shift+↓", "next month")},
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
	header = m.renderer.NewStyle().Width(m.width).Align(lipgloss.Center).
		Render(ansi.Truncate(header, m.width, "…"))
	status := m.notice
	if status == "" && m.screen != contentScreen && !m.isBusy {
		status = "Select an option."
	}
	if status == "Saved." {
		status = m.success(status)
	} else {
		status = m.renderer.NewStyle().Foreground(lipgloss.Color("183")).Render(status)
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
	global := "F6 quick navigator · Esc back or cancel · Ctrl+C quit"
	view := strings.Join([]string{
		header,
		m.renderScreen(m.screenView()),
		ansi.Truncate(status, m.width, "…"),
		helper.ShortHelpView(rows[0]), helper.ShortHelpView(rows[1]),
		m.muted(global),
	}, "\n")
	if m.isDeleting {
		return m.overlayDeletion(view)
	}
	if m.navigator.isActive {
		return m.overlayPanel(view, m.navigatorView(), 1)
	}
	return view
}
