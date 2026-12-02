package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

func TestCalendarTabSwitchesArrowFocus(t *testing.T) {
	t.Parallel()
	for _, ending := range []string{"save", "cancel"} {
		t.Run(ending, func(t *testing.T) {
			m, repo := newModel(t)
			repo.entries = []domain.Entry{
				{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "12:00"},
				{ID: 2, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "13:00", End: "17:00"},
			}
			m.data.entries = repo.entries
			date := m.date
			m, _ = press(m, "tab")
			m, _ = press(m, "up")
			if m.selection != 0 {
				t.Fatal("Up must stop at the first entry")
			}
			m, _ = press(m, "down")
			m, _ = press(m, "down")
			if m.selection != 1 || m.date != date {
				t.Fatal("Down must stop at the last entry without changing the date")
			}
			m, _ = press(m, "enter")
			if m.form.kind != entryForm || m.form.entry.ID != 2 {
				t.Fatal("Enter must edit the entry selected with Down")
			}
			key := "enter"
			if ending == "cancel" {
				key = "esc"
			}
			m, cmd := press(m, key)
			m = finish(t, m, cmd)
			if m.form.kind != noForm || m.calendarPane != calendarEntriesPane || m.selection != 1 {
				t.Fatal("closing the form must preserve entries focus and selection")
			}
			m, _ = press(m, "tab")
			m, _ = press(m, "down")
			if m.date != date.AddDate(0, 0, 7) || m.selection != 0 {
				t.Fatal("Tab back to the calendar must restore week navigation")
			}
			m, _ = press(m, "up")
			m, _ = press(m, "shift+tab")
			m, _ = press(m, "down")
			m, _ = press(m, "up")
			if m.calendarPane != calendarEntriesPane || m.selection != 0 || m.date != date {
				t.Fatal("Shift+Tab must focus the list and Up must select its previous entry")
			}
		})
	}
}

func TestCalendarEmptyListAndFocusReset(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	date := m.date
	for _, key := range []string{"tab", "up", "down", "enter"} {
		var cmd tea.Cmd
		m, cmd = press(m, key)
		if cmd != nil || m.form.kind != noForm || m.date != date || m.selection != 0 {
			t.Fatal("an empty focused list must not navigate or edit")
		}
	}
	if !strings.Contains(ansi.Strip(m.View()), "Press a to add") {
		t.Fatal("an empty focused list must explain how to add an entry")
	}
	m, _ = press(m, "a")
	if m.form.kind != entryForm {
		t.Fatal("a must still open an entry form from the list")
	}
	m, _ = press(m, "tab")
	if m.calendarPane != calendarEntriesPane {
		t.Fatal("Tab within a form must not switch Calendar panels")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "esc")
	m, cmd := press(m, "1")
	m = finish(t, m, cmd)
	if m.calendarPane != calendarGridPane || m.screen != contentScreen {
		t.Fatal("opening Calendar from Workspace must focus the calendar")
	}
}

func TestCalendarFocusSurvivesNavigatorAndConfirmation(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m, _ = press(m, "tab")
	m, _ = press(m, "f6")
	m, _ = press(m, "tab")
	if m.navigator.input.Value() != "1" || m.calendarPane != calendarEntriesPane {
		t.Fatal("Tab in the navigator must complete its path without switching Calendar focus")
	}
	m, _ = press(m, "esc")
	m.confirmDeletion(domain.Entry{ID: 1}, false)
	m, _ = press(m, "tab")
	if m.deletion.focus != 1 || m.calendarPane != calendarEntriesPane {
		t.Fatal("Tab in a confirmation must select a button without switching Calendar focus")
	}
	m, _ = press(m, "esc")
	if m.calendarPane != calendarEntriesPane {
		t.Fatal("closing overlays must retain the focused Calendar panel")
	}
}

func TestCalendarFocusHasVisibleMarkers(t *testing.T) {
	t.Parallel()
	for _, size := range []tea.WindowSizeMsg{
		{Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 120, Height: 40},
	} {
		m, _ := newModel(t)
		updated, _ := m.Update(size)
		m = updated.(Model)
		view := ansi.Strip(m.View())
		if !strings.Contains(view, "> November 2026") || strings.Contains(view, "> Wed 18 Nov") {
			t.Fatal("the focused calendar must have a marker without color")
		}
		m, _ = press(m, "tab")
		view = ansi.Strip(m.View())
		if !strings.Contains(view, "> Wed 18 Nov") || strings.Contains(view, "> November 2026") {
			t.Fatal("the focus marker must move to the entries list")
		}
		for _, hint := range []string{"↑/↓ entry", "Tab calendar"} {
			if !strings.Contains(view, hint) {
				t.Fatalf("focused list help must show %q", hint)
			}
		}
		if len(strings.Split(view, "\n")) != size.Height {
			t.Fatal("focus markers must preserve the screen height")
		}
		for _, line := range strings.Split(view, "\n") {
			if ansi.StringWidth(line) > size.Width {
				t.Fatalf("focus markers exceed %d columns: %q", size.Width, line)
			}
		}
	}
}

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

func TestAltF6DoesNotOpenNavigator(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyF6, Alt: true})
	if cmd != nil || updated.(Model).navigator.isActive {
		t.Fatal("Alt+F6 must not open the navigator")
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
