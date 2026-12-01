package tui

import tea "github.com/charmbracelet/bubbletea"

func isPaneSwitch(message tea.Msg) bool {
	key, ok := message.(tea.KeyMsg)
	return ok && key.Type == tea.KeyF6 && !key.Alt
}

func (m Model) switchPane() (tea.Model, tea.Cmd) {
	if m.isDeleting {
		return m, nil
	}
	for i := range m.form.inputs {
		m.form.inputs[i].Blur()
	}
	m.table.editor.input.Blur()
	if m.page == settings && m.focus == menuPane {
		m.focus = settingsMenuPane
		return m, nil
	}
	if m.focus == menuPane || m.focus == settingsMenuPane {
		m.focus = contentPane
		return m, m.focusInput()
	}
	m.focus = menuPane
	return m, nil
}
