package tui

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

type testCSIMessage string

func (m testCSIMessage) String() string { return string(m) }

func TestModifiedTabEncodingsDoNotSwitchPanes(t *testing.T) {
	t.Parallel()
	for _, sequence := range []string{"9;5u", "9;6u", "9;5:1u", "9;6:1u", "27;5;9~", "27;6;9~"} {
		t.Run(sequence, func(t *testing.T) {
			m, _ := newModel(t)
			updated, _ := m.Update(testCSIMessage(fmt.Sprintf("?CSI%v?", []byte(sequence))))
			if updated.(Model).focus != contentPane {
				t.Fatal("modified Tab must not change pane focus")
			}
		})
	}
}

func TestPaneSwitchKey(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		message tea.Msg
		want    bool
	}{
		{name: "F6", message: tea.KeyMsg{Type: tea.KeyF6}, want: true},
		{name: "Alt+F6", message: tea.KeyMsg{Type: tea.KeyF6, Alt: true}},
		{name: "Tab", message: tea.KeyMsg{Type: tea.KeyTab}},
		{name: "Shift+Tab", message: tea.KeyMsg{Type: tea.KeyShiftTab}},
		{name: "typed F6", message: tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f6")}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := isPaneSwitch(test.message); got != test.want {
				t.Fatalf("isPaneSwitch() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestTabsTraverseFormFieldsAndButtons(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "shift+tab")
	if m.form.focus != 3 || m.focus != contentPane {
		t.Fatal("Shift+Tab must select the previous form field")
	}
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	if m.form.focus != len(m.form.inputs)+1 {
		t.Fatal("Tab must reach the Cancel button")
	}
	m, _ = press(m, "enter")
	if m.form.kind != noForm || len(repo.entries) != 0 {
		t.Fatal("the Cancel button must close without saving")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "tab")
	m, _ = press(m, "tab")
	if m.form.focus != 0 {
		t.Fatal("Tab must wrap from the buttons to the first field")
	}
	m, _ = press(m, "f6")
	if m.focus != menuPane {
		t.Fatal("F6 must switch panes while a form is open")
	}
}

func TestTabsTraverseTableEditorsWithoutLosingValues(t *testing.T) {
	t.Parallel()
	m, _ := openTable(t)
	m, _ = press(m, "a")
	m.table.column = commentColumn
	m = replaceCell(t, m, "Tab-edited comment")
	m, _ = press(m, "tab")
	if m.table.column != dateColumn || !m.table.editor.isActive {
		t.Fatal("Tab must edit the next table field")
	}
	m, _ = press(m, "shift+tab")
	if m.table.editor.input.Value() != "Tab-edited comment" {
		t.Fatal("reverse traversal must retain earlier field edits")
	}
	m, _ = press(m, "enter")
	if m.table.draft.Comment != "Tab-edited comment" {
		t.Fatal("the draft must retain the field value")
	}
}
