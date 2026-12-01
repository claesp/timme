package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type quickNavigator struct {
	isActive  bool
	input     textinput.Model
	selection int
	error     string
}

type menuRoute struct {
	label    string
	page     page
	choice   int
	children []menuRoute
}

type menuMatch struct {
	path       string
	label      string
	hasSubmenu bool
}

func navigationTree() []menuRoute {
	items := []menuRoute{}
	for _, item := range menuItems() {
		route := menuRoute{label: item.label, page: item.page, choice: -1}
		children := []string{}
		switch item.page {
		case settings:
			children = settingsItems()
		case reports:
			children = reportNames()
		}
		for i, label := range children {
			route.children = append(route.children, menuRoute{label: label, page: item.page, choice: i})
		}
		items = append(items, route)
	}
	return items
}

func resolveMenuPath(value string) (menuRoute, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return menuRoute{}, errors.New("enter a menu path, such as 1 or 5.1")
	}
	parts := strings.Split(value, ".")
	choices, menu := navigationTree(), "Workspace"
	var target menuRoute
	for depth, part := range parts {
		valid := part != "" && part[0] != '0'
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				valid = false
			}
		}
		number, err := strconv.Atoi(part)
		if !valid || err != nil {
			return menuRoute{}, errors.New("use positive menu numbers separated by dots, such as 5.1")
		}
		if number > len(choices) {
			return menuRoute{}, fmt.Errorf("%s has no option %d", menu, number)
		}
		target = choices[number-1]
		if depth < len(parts)-1 && len(target.children) == 0 {
			prefix := strings.Join(parts[:depth+1], ".")
			return menuRoute{}, fmt.Errorf("option %s (%s) has no submenu", prefix, target.label)
		}
		choices, menu = target.children, target.label
	}
	return target, nil
}

func matchingMenuOptions(value string) []menuMatch {
	value = strings.TrimSpace(value)
	choices := navigationTree()
	prefix, partial := "", value
	if dot := strings.LastIndexByte(value, '.'); dot >= 0 {
		parent := value[:dot]
		if parent != strings.TrimSpace(parent) {
			return []menuMatch{}
		}
		target, err := resolveMenuPath(parent)
		if err != nil {
			return []menuMatch{}
		}
		choices = target.children
		prefix, partial = value[:dot+1], value[dot+1:]
	}
	matches := []menuMatch{}
	for i, choice := range choices {
		number := strconv.Itoa(i + 1)
		if strings.HasPrefix(number, partial) {
			matches = append(matches, menuMatch{
				path: prefix + number, label: choice.label, hasSubmenu: len(choice.children) > 0,
			})
		}
	}
	return matches
}

func (m Model) navigatorWidth() int { return min(52, max(20, m.width-4)) }

func (m Model) navigatorInputWidth() int {
	// Reserve the prompt, cursor, padding, and border around one input row.
	return max(5, m.navigatorWidth()-12)
}

func (m Model) openNavigator() (tea.Model, tea.Cmd) {
	input := textinput.New()
	input.KeyMap.Paste.SetEnabled(false)
	input.Prompt = "Path > "
	input.Placeholder = "1, 5.1, or 6.3"
	input.CharLimit = 64
	input.Width = m.navigatorInputWidth()
	input.TextStyle = m.renderer.NewStyle().Foreground(lipgloss.Color("252"))
	input.PromptStyle = m.renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("81"))
	for i := range m.form.inputs {
		m.form.inputs[i].Blur()
	}
	m.table.editor.input.Blur()
	m.navigator = quickNavigator{isActive: true, input: input}
	return m, m.navigator.input.Focus()
}

func (m *Model) resumeEditor() tea.Cmd {
	if m.table.editor.isActive {
		isTime := m.table.column == startColumn || m.table.column == endColumn
		if m.table.column != projectColumn && (!isTime || m.data.profile.TimeInterval <= 0) {
			return m.table.editor.input.Focus()
		}
	}
	f := &m.form
	if f.kind == noForm || f.focus >= len(f.inputs) || f.choiceSelected() {
		return nil
	}
	if f.focus == 0 && f.kind == projectForm {
		return nil
	}
	if f.isTimeField(f.focus) && m.data.profile.TimeInterval > 0 {
		return nil
	}
	return f.inputs[f.focus].Focus()
}

func (m Model) updateNavigator(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "esc" || (msg.Type == tea.KeyF6 && !msg.Alt) {
		m.navigator = quickNavigator{}
		return m, m.resumeEditor()
	}
	matches := matchingMenuOptions(m.navigator.input.Value())
	switch msg.String() {
	case "up", "down":
		if len(matches) > 0 {
			step := 1
			if msg.String() == "up" {
				step = -1
			}
			m.navigator.selection = max(0, min(len(matches)-1, m.navigator.selection+step))
		}
		return m, nil
	case "tab":
		if len(matches) == 0 {
			return m, nil
		}
		match := matches[m.navigator.selection]
		path := match.path
		if match.hasSubmenu {
			path += "."
		}
		m.navigator.input.SetValue(path)
		m.navigator.input.CursorEnd()
		m.navigator.selection, m.navigator.error = 0, ""
		return m, nil
	}
	if msg.String() == "enter" {
		path := m.navigator.input.Value()
		if len(matches) > 0 {
			path = matches[m.navigator.selection].path
		}
		target, err := resolveMenuPath(path)
		if err != nil {
			m.navigator.error = err.Error()
			return m, nil
		}
		if m.hasUnsavedWork() {
			m.navigator.error = "Save or cancel the current edit before navigating."
			return m, nil
		}
		m.navigator = quickNavigator{}
		updated, cmd := m.activate(target.page)
		m = updated.(Model)
		if target.choice < 0 {
			return m, cmd
		}
		key := strconv.Itoa(target.choice + 1)
		if target.page == settings {
			return m.updateSettingsMenu(key)
		}
		return m.updateReportsMenu(key)
	}
	before := m.navigator.input.Value()
	var cmd tea.Cmd
	m.navigator.input, cmd = m.navigator.input.Update(msg)
	if m.navigator.input.Value() != before {
		m.navigator.selection, m.navigator.error = 0, ""
	}
	return m, cmd
}

func (m Model) navigatorView() string {
	width := m.navigatorWidth()
	lines := []string{
		m.accent("QUICK NAVIGATOR"),
		m.navigator.input.View(),
	}
	matches := matchingMenuOptions(m.navigator.input.Value())
	if len(matches) == 0 {
		lines = append(lines, m.muted("No matching menu options."))
	}
	for i, match := range matches {
		selected := i == m.navigator.selection
		badge := m.menuNumber(match.path, selected)
		label := "  " + badge + "  " + match.label
		if selected {
			label = "> " + badge + "  " + match.label
			label = ansi.Truncate(label, width-6, "…")
			label += strings.Repeat(" ", max(0, width-ansi.StringWidth(label)-6)) + " <"
			label = m.highlight(label)
		}
		lines = append(lines, ansi.Truncate(label, width-4, "…"))
	}
	lines = append(lines, m.muted("↑/↓ select · Tab complete · Enter opens"), m.muted("Esc or F6 cancels"))
	color := lipgloss.Color("81")
	if m.navigator.error != "" {
		color = lipgloss.Color("203")
		message := ansi.Wrap(m.navigator.error, width-4, "")
		lines = append(lines, m.renderer.NewStyle().Foreground(color).Render(message))
	}
	return m.renderer.NewStyle().Width(width-2).Padding(0, 1).
		Border(lipgloss.RoundedBorder()).BorderForeground(color).
		Background(lipgloss.Color("235")).Render(strings.Join(lines, "\n"))
}
