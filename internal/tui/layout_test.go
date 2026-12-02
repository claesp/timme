package tui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"timme/internal/domain"
)

func TestCalendarPositionStaysFixedBetweenDays(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ width, height int }{
		{width: 60, height: 20}, {width: 80, height: 24}, {width: 120, height: 40},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			m, _ := newModel(t)
			m.width, m.height = size.width, size.height
			for _, day := range []int{19, 20, 21} {
				count := 1
				if day == 20 {
					count = 12
				}
				for i := range count {
					comment := ""
					if day != 21 {
						comment = strings.Repeat("A long comment 界 ", 20)
					}
					start := time.Date(2026, 11, day, 8, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Hour)
					m.data.entries = append(m.data.entries, domain.Entry{
						ID: int64(len(m.data.entries) + 1), ProjectID: 1, Date: start.Format("2006-01-02"),
						Start: start.Format("15:04"), End: start.Add(time.Hour).Format("15:04"), Comment: comment,
					})
				}
			}
			anchor := func() [2]int {
				for row, line := range strings.Split(ansi.Strip(m.View()), "\n") {
					if column := strings.Index(line, "Tue"); column >= 0 {
						return [2]int{row, ansi.StringWidth(line[:column])}
					}
				}
				t.Fatal("the calendar weekday header is missing")
				return [2]int{}
			}
			want := anchor()
			for _, key := range []string{"right", "right", "right", "left", "left", "left"} {
				m, _ = press(m, key)
				if got := anchor(); got != want {
					t.Fatalf("calendar moved on %s: position=%v, want=%v", m.date.Format("2006-01-02"), got, want)
				}
				lines := strings.Split(ansi.Strip(m.View()), "\n")
				if len(lines) != size.height {
					t.Fatalf("calendar uses %d rows, want %d", len(lines), size.height)
				}
				for _, line := range lines {
					if ansi.StringWidth(line) > size.width {
						t.Fatalf("calendar exceeds %d columns: %q", size.width, line)
					}
				}
			}
		})
	}
}

func TestCalendarEntriesScrollOnTheRight(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ width, height int }{
		{width: 60, height: 20}, {width: 80, height: 24}, {width: 120, height: 40},
	} {
		t.Run(fmt.Sprintf("%dx%d", size.width, size.height), func(t *testing.T) {
			m, _ := newModel(t)
			m.width, m.height = size.width, size.height
			m.data.projects[0].Name = strings.Repeat("Long project 界 ", 20)
			for i := range 40 {
				start := time.Date(m.date.Year(), m.date.Month(), m.date.Day(), 8, 0, 0, 0, time.UTC).
					Add(time.Duration(i) * 15 * time.Minute)
				m.data.entries = append(m.data.entries, domain.Entry{
					ID: int64(i + 1), ProjectID: 1, Date: m.date.Format("2006-01-02"),
					Start: start.Format("15:04"), End: start.Add(15 * time.Minute).Format("15:04"),
					Comment: fmt.Sprintf("C%d 界 %s", i+1, strings.Repeat("more ", 30)),
				})
			}
			position := func(label string) [2]int {
				for row, line := range strings.Split(ansi.Strip(m.View()), "\n") {
					if column := strings.Index(line, label); column >= 0 {
						return [2]int{row, ansi.StringWidth(line[:column])}
					}
				}
				t.Fatalf("calendar label %q is missing", label)
				return [2]int{}
			}
			month, day := position("November 2026"), position("Wed 18 Nov")
			if day[0] != month[0] || day[1] <= month[1]+35 {
				t.Fatal("the entries header must appear to the right of the calendar header")
			}
			m, _ = press(m, "tab")
			for range 39 {
				m, _ = press(m, "down")
			}
			view := ansi.Strip(m.View())
			if size.width == 80 {
				t.Log("\n" + view)
			}
			for _, label := range []string{"> 17:45 18:00", "Entry 40/40"} {
				if !strings.Contains(view, label) {
					t.Fatalf("the selected entry must remain visible: missing %q", label)
				}
			}
			if strings.Contains(view, "08:00 08:15") {
				t.Fatal("earlier entries must scroll out of the list")
			}
			if position("November 2026") != month {
				t.Fatal("scrolling must keep the calendar in a fixed position")
			}
			for _, line := range strings.Split(view, "\n") {
				if ansi.StringWidth(line) > size.width {
					t.Fatalf("long names and comments exceed %d columns: %q", size.width, line)
				}
			}
			for range 4 {
				m, _ = press(m, "shift+right")
			}
			if !strings.Contains(ansi.Strip(m.View()), "C40") {
				t.Fatal("horizontal scrolling must reveal the selected entry's comment")
			}
			for range 4 {
				m, _ = press(m, "shift+left")
			}
			for range 39 {
				m, _ = press(m, "up")
			}
			if !strings.Contains(ansi.Strip(m.View()), "> 08:00 08:15") {
				t.Fatal("scrolling backward must show the first entry")
			}
		})
	}
}

func TestCalendarEntriesUseAlignedSingleRows(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.width, m.height = 120, 40
	m.data.projects[0].Name = "Planning"
	m.data.entries = []domain.Entry{
		{ID: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "09:00", Comment: "First note"},
		{ID: 2, ProjectID: 1, Date: "2026-11-18", Start: "09:00", End: "10:00", Comment: "Second note"},
	}
	m, _ = press(m, "tab")
	lines := strings.Split(ansi.Strip(m.calendarEntriesView(m.calendarEntriesWidth(), m.contentHeight()-2)), "\n")
	headers := []string{"Start", "End", "Duration", "Project", "Comment"}
	for i, values := range [][]string{
		{"08:00", "09:00", "1h00m", "Planning", "First note"},
		{"09:00", "10:00", "1h00m", "Planning", "Second note"},
	} {
		for column, value := range values {
			if strings.Index(lines[3+i], value) != strings.Index(lines[2], headers[column]) {
				t.Fatalf("entry %d must align %q with its header: %q", i+1, value, lines[3+i])
			}
		}
	}
	if strings.Count(strings.Join(lines, "\n"), "First note") != 1 {
		t.Fatal("the comment must appear only in its entry row")
	}
}

func TestCalendarColumnScrollClampsOnResize(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.width = 60
	m.data.entries = []domain.Entry{
		{ID: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "09:00", Comment: "Note123"},
	}
	date := m.date
	m, _ = press(m, "shift+right")
	if m.calendarX != 0 {
		t.Fatal("horizontal scrolling must apply only to the focused entries list")
	}
	m, _ = press(m, "tab")
	for range 10 {
		m, _ = press(m, "shift+right")
	}
	view := ansi.Strip(m.View())
	if m.date != date || !strings.Contains(view, "Comment") || !strings.Contains(view, "Note123") {
		t.Fatal("scrolling to the right must reveal comments without changing the date")
	}
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = updated.(Model)
	view = ansi.Strip(m.View())
	for _, value := range []string{"Start", "End", "Duration", "Project", "Comment", "08:00", "Note123"} {
		if !strings.Contains(view, value) {
			t.Fatalf("resizing wider must show all columns without a stale offset: missing %q", value)
		}
	}
	for range 10 {
		m, _ = press(m, "shift+left")
	}
	if !strings.Contains(ansi.Strip(m.View()), "> 08:00 09:00") {
		t.Fatal("scrolling left must stop at the first column")
	}
}

func TestFullScreenLayoutFitsTerminal(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ width, height int }{
		{width: 60, height: 20}, {width: 80, height: 24}, {width: 120, height: 40},
	} {
		m, _ := newWorkspace(t)
		m.width, m.height = size.width, size.height
		for _, keys := range [][]string{{}, {"1"}, {"5"}, {"5", "1"}, {"5", "2"}, {"6"}, {"6", "1"}} {
			current := m
			for _, key := range keys {
				updated, cmd := press(current, key)
				current = finish(t, updated, cmd)
			}
			lines := strings.Split(ansi.Strip(current.View()), "\n")
			if len(lines) != size.height || strings.Count(lines[1], "╔") != 1 {
				t.Fatalf("expected one full-screen frame at %dx%d", size.width, size.height)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > size.width {
					t.Fatalf("screen exceeds terminal width: %q", line)
				}
			}
			if size.width == 80 && len(keys) == 1 && keys[0] == "5" {
				t.Log("\n" + strings.Join(lines, "\n"))
			}
		}
	}
}

func TestMenusAndContentStayCentered(t *testing.T) {
	t.Parallel()
	for _, size := range []struct{ width, height int }{
		{width: 60, height: 20}, {width: 80, height: 24}, {width: 120, height: 40}, {width: 200, height: 60},
	} {
		for _, key := range []string{"", "1", "5"} {
			t.Run(fmt.Sprintf("%dx%d/%s", size.width, size.height, key), func(t *testing.T) {
				m, _ := newWorkspace(t)
				m.width, m.height = size.width, size.height
				if key != "" {
					updated, cmd := press(m, key)
					m = finish(t, updated, cmd)
				}
				lines := strings.Split(ansi.Strip(m.View()), "\n")
				first, last, left, right := -1, -1, m.width, 0
				for row := 2; row < m.contentHeight()+2; row++ {
					inner := ansi.Cut(lines[row], 1, m.width-1)
					if strings.TrimSpace(inner) == "" {
						continue
					}
					if first < 0 {
						first = row
					}
					last = row
					left = min(left, len(inner)-len(strings.TrimLeft(inner, " ")))
					right = max(right, ansi.StringWidth(strings.TrimRight(inner, " ")))
				}
				horizontal := left - (m.width - 2 - right)
				vertical := first - 2 - (m.contentHeight() + 1 - last)
				if key == "1" && right-left != m.width-4 {
					t.Fatalf("Calendar uses %d columns, want the full available %d", right-left, m.width-4)
				}
				if horizontal < -1 || horizontal > 1 || vertical < -1 || vertical > 1 {
					t.Fatalf("content is not centered: horizontal=%d, vertical=%d", horizontal, vertical)
				}
				if m.screen == workspaceScreen {
					for _, label := range []string{"[1]  Calendar", "[6]  Reports"} {
						if !strings.Contains(m.View(), label) {
							t.Fatalf("the menu must keep %q visible", label)
						}
					}
				}
			})
		}
	}
}

func TestMenuNumbersHaveTheirOwnHighlight(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m.renderer.SetColorProfile(termenv.TrueColor)
	view := m.menuView()
	styledNumbers := regexp.MustCompile("\x1b\\[[0-9;]+m\\[[1-6]\\]")
	if len(styledNumbers.FindAllString(view, -1)) != len(menuItems()) {
		t.Fatal("each menu number must have its own style")
	}
	plain := ansi.Strip(view)
	selected := ""
	for _, line := range strings.Split(plain, "\n") {
		if strings.HasPrefix(line, "> ") {
			selected = line
		}
	}
	if !strings.Contains(selected, "[1]  Calendar") || !strings.HasSuffix(selected, " <") {
		t.Fatal("selection must have visible markers without color")
	}
	m, _ = press(m, "down")
	if !strings.Contains(ansi.Strip(m.menuView()), "> [2]  Entries") {
		t.Fatal("the selection bar must follow the selected item")
	}
}

func TestFullScreenColorsAndHelp(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m.renderer.SetColorProfile(termenv.TrueColor)
	if !strings.Contains(m.View(), "\x1b[") {
		t.Fatal("color-capable terminals must receive color styles")
	}
	for _, view := range []page{calendar, entries, reports} {
		m.page, m.screen = view, contentScreen
		m.report.period = m.date
		unit := "month"
		if view == reports {
			unit = "period"
		}
		text := ansi.Strip(m.View())
		for _, label := range []string{"Shift+↑ prev " + unit, "Shift+↓ next " + unit, "Esc back or cancel"} {
			if !strings.Contains(text, label) {
				t.Fatalf("missing actual key binding %q", label)
			}
		}
		if !strings.Contains(text, "F6 quick navigator") || strings.Contains(text, "switch pane") {
			t.Fatal("help must describe F6 as the quick navigator")
		}
	}
}

func TestFormsFitFullScreenWidth(t *testing.T) {
	t.Parallel()
	for _, width := range []int{60, 80, 120} {
		m, _ := newModel(t)
		m.width = width
		m.data.defaults.Comment = strings.Repeat("x", 1000)
		m, _ = press(m, "enter")
		for _, line := range strings.Split(m.formView(), "\n") {
			if ansi.StringWidth(line) > m.contentWidth() {
				t.Fatalf("form exceeds content width %d: %s", width, line)
			}
		}
	}
}

func TestResizingPreservesFormValuesAndCursor(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "shift+tab")
	m, _ = press(m, "ctrl+u")
	value := strings.Repeat("long comment ", 40)
	m, _ = press(m, value)
	position := m.form.inputs[3].Position()
	for _, width := range []int{200, 60, 120} {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m = updated.(Model)
		if m.form.inputs[3].Value() != value || m.form.inputs[3].Position() != position {
			t.Fatal("resizing must preserve the field value and cursor")
		}
		for _, line := range strings.Split(m.formView(), "\n") {
			if ansi.StringWidth(line) > m.contentWidth() {
				t.Fatalf("resized form exceeds width %d: %q", width, line)
			}
		}
	}
}

func TestCenteredFormKeepsLabelsAligned(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.width, m.height = 160, 40
	m, _ = press(m, "enter")
	columns := map[string]int{}
	for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		for _, label := range []string{"Project", "Start", "End", "Comment"} {
			if at := strings.Index(line, label); at >= 0 {
				columns[label] = ansi.StringWidth(line[:at])
			}
		}
	}
	for _, label := range []string{"Start", "End", "Comment"} {
		if columns[label] != columns["Project"] || columns[label] <= 1 {
			t.Fatalf("centered form labels must align: %+v", columns)
		}
	}
}
