package tui

import (
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type testCSIMessage string

func (m testCSIMessage) String() string { return string(m) }

func TestModifiedTabEncodingsDoNotNavigate(t *testing.T) {
	t.Parallel()
	for _, sequence := range []string{"9;5u", "9;6u", "9;5:1u", "9;6:1u", "27;5;9~", "27;6;9~"} {
		t.Run(sequence, func(t *testing.T) {
			m, _ := newModel(t)
			updated, _ := m.Update(testCSIMessage(fmt.Sprintf("?CSI%v?", []byte(sequence))))
			if updated.(Model).screen != contentScreen {
				t.Fatal("modified Tab must not change screens")
			}
		})
	}
}

func TestF6DoesNotNavigate(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	for _, key := range []tea.KeyMsg{{Type: tea.KeyF6}, {Type: tea.KeyF6, Alt: true}} {
		updated, cmd := m.Update(key)
		if cmd != nil || updated.(Model).screen != contentScreen {
			t.Fatal("F6 must remain unbound")
		}
	}
}

func TestTabsTraverseFormFieldsAndButtons(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "shift+tab")
	if m.form.focus != 3 || m.screen != contentScreen {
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

func TestShiftArrowsChangeCalendarMonth(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, key, date, want string }{
		{"previous month", "shift+up", "2026-11-18", "2026-10-18"},
		{"next month", "shift+down", "2026-11-18", "2026-12-18"},
		{"previous year", "shift+up", "2026-01-31", "2025-12-31"},
		{"leap month", "shift+down", "2024-01-31", "2024-02-29"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, _ := newModel(t)
			date, err := time.Parse("2006-01-02", test.date)
			if err != nil {
				t.Fatal(err)
			}
			m.date = date
			m, cmd := press(m, test.key)
			m = finish(t, m, cmd)
			if m.date.Format("2006-01-02") != test.want || m.page != calendar {
				t.Fatalf("month navigation: %s, want %s", m.date.Format("2006-01-02"), test.want)
			}
		})
	}
}

func TestBracketKeysNoLongerChangePeriods(t *testing.T) {
	t.Parallel()
	for _, view := range []page{calendar, entries, reports} {
		m, _ := newModel(t)
		m.page = view
		m.report.period = m.date
		for _, key := range []string{"[", "]"} {
			date, period := m.date, m.report.period
			updated, cmd := press(m, key)
			if cmd != nil || updated.date != date || updated.report.period != period {
				t.Fatal("brackets must no longer change months or report periods")
			}
			m = updated
		}
	}
}
