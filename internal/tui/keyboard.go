package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// Bubble Tea v1 exposes unknown CSI sequences through fmt.Stringer. Match only
// the modified Tab encodings here, without treating typed text as terminal keys.
var paneSwitchSequences = func() map[string]bool {
	sequences := []string{"9;5u", "9;6u", "9;5:1u", "9;6:1u", "27;5;9~", "27;6;9~"}
	result := make(map[string]bool, len(sequences))
	for _, sequence := range sequences {
		result[fmt.Sprintf("?CSI%v?", []byte(sequence))] = true
	}
	return result
}()

func isPaneSwitch(message tea.Msg) bool {
	if key, ok := message.(tea.KeyMsg); ok {
		return key.Type == tea.KeyF6
	}
	if sequence, ok := message.(fmt.Stringer); ok {
		return paneSwitchSequences[sequence.String()]
	}
	return false
}

func (m Model) switchPane() (tea.Model, tea.Cmd) {
	if m.isDeleting {
		return m, nil
	}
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
