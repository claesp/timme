package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"timme/internal/domain"
)

func TestReportsViewsAndNavigation(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.entries = []domain.Entry{{ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "10:00"}}
	m, cmd := openView(t, m, "6")
	m = finish(t, m, cmd)
	for i, name := range reportNames() {
		m, cmd = press(m, string(rune('1'+i)))
		m = finish(t, m, cmd)
		view := ansi.Strip(m.View())
		if m.page != reports || !strings.Contains(view, "Reports · "+name) || !strings.Contains(view, "Total 2h00m") {
			t.Fatalf("report %s: %s", name, view)
		}
		m, _ = press(m, "esc")
	}
	m, cmd = press(m, "1")
	m = finish(t, m, cmd)
	year := m.report.period.Year()
	m, cmd = press(m, "shift+down")
	m = finish(t, m, cmd)
	if m.report.period.Year() != year+1 {
		t.Fatal("year report must move one year")
	}
	m, _ = press(m, "esc")
	m, cmd = press(m, "3")
	m = finish(t, m, cmd)
	previousMonth := m.report.period.AddDate(0, -1, 0)
	m, cmd = press(m, "shift+up")
	m = finish(t, m, cmd)
	if m.report.group != domain.DayReport || !m.report.period.Equal(previousMonth) {
		t.Fatal("day report must move one month")
	}
}

func TestReportsFitSmallTerminal(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.entries = []domain.Entry{{ProjectID: 1, Date: "2026-11-18", Start: "08:00", End: "10:00"}}
	m.width, m.height = 60, 20
	m, cmd := openView(t, m, "6")
	m = finish(t, m, cmd)
	for i := range 5 {
		m, cmd = press(m, string(rune('1'+i)))
		m = finish(t, m, cmd)
		view := ansi.Strip(m.View())
		if len(strings.Split(view, "\n")) != 20 {
			t.Fatal("report exceeds terminal height")
		}
		for _, line := range strings.Split(view, "\n") {
			if ansi.StringWidth(line) > 60 {
				t.Fatalf("report exceeds width: %q", line)
			}
		}
		if !strings.Contains(view, "Total 2h00m") {
			t.Fatal("report total must remain visible")
		}
		m, _ = press(m, "esc")
	}
}

func TestReportRefreshClampsSelection(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.page = reports
	m.report.row = 7
	refreshed := m.data
	refreshed.report = domain.Report{Rows: []domain.Summary{{Label: "2026"}}}
	updated, _ := m.Update(refreshed)
	if updated.(Model).report.row != 0 {
		t.Fatal("refresh must retain a valid report row after records disappear")
	}
}
