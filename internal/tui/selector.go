package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m Model) projectChoices(includeNone bool) []string {
	choices := make([]string, 0, len(m.data.projects)+1)
	if includeNone {
		choices = append(choices, "None")
	}
	for _, p := range m.data.projects {
		choices = append(choices, p.Label())
	}
	return choices
}

func (m Model) projectValue(choice int, includeNone bool) string {
	choices := m.projectChoices(includeNone)
	if choice < 0 || choice >= len(choices) {
		return m.muted("No projects")
	}
	return ansi.Truncate(choices[choice], max(3, m.contentWidth()-15), "…") + " ▾"
}

func (m Model) projectSelector(choice int, includeNone, focused bool) string {
	choices := m.projectChoices(includeNone)
	if len(choices) == 0 {
		return m.muted("No projects")
	}
	return m.choiceSelector(choices, choice, focused)
}

func (m Model) choiceSelector(choices []string, choice int, focused bool) string {
	count := min(3, len(choices))
	first := max(0, min(choice-1, len(choices)-count))
	lines := make([]string, 0, count)
	for i := first; i < first+count; i++ {
		line := "  " + choices[i]
		if i == choice {
			line = "> " + choices[i]
		}
		line = ansi.Truncate(line, max(5, m.contentWidth()-13), "…")
		if i == choice {
			line = m.highlight(line, focused)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (f form) choiceSelected() bool {
	return (f.focus == 0 && f.hasProjectChoice()) || (f.kind == profileForm && f.focus == 1)
}

func (f form) hasProjectChoice() bool {
	return f.kind == entryForm || f.kind == defaultsForm
}

func (f form) isTimeField(index int) bool {
	return f.hasProjectChoice() && (index == 1 || index == 2)
}
