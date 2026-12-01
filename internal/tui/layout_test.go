package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestPaneFocusAndMenuNavigation(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	date := m.date
	m, _ = press(m, "f6")
	if m.focus != menuPane {
		t.Fatal("F6 must focus the menu")
	}
	m, _ = press(m, "down")
	if m.menuCursor != 1 || m.date != date || m.page != calendar {
		t.Fatal("menu arrows must not move the calendar or open a view")
	}
	m, _ = press(m, "f6")
	if m.focus != contentPane || m.page != calendar {
		t.Fatal("F6 must change panes without changing the view")
	}
	m, _ = press(m, "f6")
	m, cmd := press(m, "enter")
	m = finish(t, m, cmd)
	if m.page != entries || m.focus != contentPane {
		t.Fatal("Enter must open the selected menu item in the content pane")
	}
	m, _ = press(m, "f6")
	m, _ = press(m, "up")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if m.page != calendar {
		t.Fatal("the month grid must remain available from the menu")
	}
}

func TestPaneFocusPreservesFormsAndCellEditors(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "up")
	if m.form.focus != 3 {
		t.Fatal("Up must select the previous form field")
	}
	m, _ = press(m, "f6")
	before := m.form.inputs[3].Value()
	m, _ = press(m, "x")
	m, _ = press(m, "5")
	if m.page != calendar || m.form.kind != entryForm || m.form.inputs[3].Value() != before {
		t.Fatal("the menu must retain unsaved form contents")
	}
	m, _ = press(m, "f6")
	m, _ = press(m, "5")
	if m.form.inputs[3].Value() != before+"5" || m.focus != contentPane {
		t.Fatal("digits in form fields must remain text input")
	}
	m, _ = press(m, "esc")
	m, cmd := press(m, "v")
	m = finish(t, m, cmd)
	m, _ = press(m, "a")
	m.table.column = commentColumn
	m = replaceCell(t, m, "Paused edit")
	m, _ = press(m, "f6")
	m, _ = press(m, "down")
	m, _ = press(m, "f6")
	if !m.table.editor.isActive || m.table.editor.input.Value() != "Paused edit" {
		t.Fatal("F6 must preserve a cell edit while focus changes")
	}
	m, _ = press(m, "enter")
	if m.table.draft.Comment != "Paused edit" {
		t.Fatal("returning to content must resume the cell editor")
	}
}

func TestPaneColorsAndLayout(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.renderer.SetColorProfile(termenv.TrueColor)
	view := m.View()
	if !strings.Contains(view, "\x1b[") {
		t.Fatal("color-capable terminals must receive colored content")
	}
	plain := ansi.Strip(view)
	lines := strings.Split(plain, "\n")
	if len(lines) != m.height {
		t.Fatalf("expected %d terminal rows, got %d", m.height, len(lines))
	}
	if !strings.Contains(lines[1], "╭") || !strings.Contains(lines[1], "╔") {
		t.Fatal("the active and inactive panes must have distinct borders")
	}
	for _, text := range []string{"WORKSPACE", "Calendar", "Entries", "Customers", "Projects", "Settings", "November 2026"} {
		if !strings.Contains(plain, text) {
			t.Fatalf("missing %q in the two-pane layout", text)
		}
	}
	for _, dimensions := range []tea.WindowSizeMsg{{Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 120, Height: 40}} {
		updated, _ := m.Update(dimensions)
		for _, line := range strings.Split(updated.(Model).View(), "\n") {
			if ansi.StringWidth(line) > dimensions.Width {
				t.Fatalf("pane exceeds %d columns: %s", dimensions.Width, line)
			}
		}
	}
	t.Log("\n" + plain)
}

func TestNavigationHelpNamesActualKeys(t *testing.T) {
	t.Parallel()
	for _, view := range []page{calendar, entries, reports} {
		m, _ := newModel(t)
		m.page = view
		m.report.period = m.date
		unit := "month"
		if view == reports {
			unit = "period"
		}
		text := ansi.Strip(m.View())
		for _, label := range []string{"Shift+↑ prev " + unit, "Shift+↓ next " + unit, "F6 switch pane"} {
			if !strings.Contains(text, label) {
				t.Fatalf("missing actual key binding %q", label)
			}
		}
		if strings.Contains(text, "[ prev month") || strings.Contains(text, "] next month") || strings.Contains(text, "/ month") {
			t.Fatal("month help must not show obsolete keys")
		}
	}
}

func TestPaneFormsFitContentWidth(t *testing.T) {
	t.Parallel()
	for _, width := range []int{60, 80, 120} {
		m, _ := newModel(t)
		m.width = width
		m.data.defaults.Comment = strings.Repeat("x", 1000)
		m, _ = press(m, "enter")
		for _, line := range strings.Split(m.formView(), "\n") {
			if ansi.StringWidth(line) > m.contentWidth() {
				t.Fatalf("form exceeds its content pane at width %d: %s", width, line)
			}
		}
	}
}
