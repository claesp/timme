package tui

import (
	"fmt"
	"testing"
)

func TestModifiedTabEncodings(t *testing.T) {
	t.Parallel()
	for _, sequence := range []string{"9;5u", "9;6u", "9;5:1u", "27;5;9~", "27;6;9~"} {
		t.Run(sequence, func(t *testing.T) {
			m, _ := newModel(t)
			updated, _ := m.Update(testCSIMessage(fmt.Sprintf("?CSI%v?", []byte(sequence))))
			if updated.(Model).focus != menuPane {
				t.Fatal("modified Tab must change pane focus")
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
		t.Fatal("F6 must provide pane switching on legacy terminals")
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
