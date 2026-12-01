package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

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
		if strings.Contains(text, "F6") || strings.Contains(text, "switch pane") {
			t.Fatal("help must not describe pane navigation")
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
