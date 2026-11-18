package tui

import (
	"testing"

	"timme/internal/domain"
)

func TestNewEntrySuggestedStart(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		entries  []domain.Entry
		expected string
	}{
		{name: "empty day uses defaults", expected: "08:30"},
		{name: "continue the same day", entries: []domain.Entry{{Date: "2026-11-18", End: "12:00"}}, expected: "12:00"},
		{name: "latest end across unordered projects", entries: []domain.Entry{
			{Date: "2026-11-18", ProjectID: 2, End: "15:45"},
			{Date: "2026-11-18", ProjectID: 1, End: "10:00"},
			{Date: "2026-11-17", End: "23:00"},
		}, expected: "15:45"},
		{name: "existing end before default start", entries: []domain.Entry{{Date: "2026-11-18", End: "07:45"}}, expected: "07:45"},
		{name: "another day does not change defaults", entries: []domain.Entry{{Date: "2026-11-19", End: "18:00"}}, expected: "08:30"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := newModel(t)
			m.data.entries = tt.entries
			e := m.newEntry("2026-11-18")
			if e.Start != tt.expected {
				t.Fatalf("start = %s, expected %s", e.Start, tt.expected)
			}
			if e.End != m.data.defaults.End || e.Comment != m.data.defaults.Comment || e.ProjectID != m.data.defaults.ProjectID {
				t.Fatal("unrelated defaults changed")
			}
			m, _ = press(m, "a")
			if m.form.entry.Start != tt.expected {
				t.Fatal("calendar add did not use the suggested start")
			}
		})
	}
}

func TestSuggestedStartInTableAndEndTimeFocus(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.data.entries = []domain.Entry{{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:30", End: "17:00"}}
	m, _ = press(m, "a")
	if m.form.entry.Start != "17:00" || m.form.focus != 2 {
		t.Fatal("an exhausted default interval must focus the end-time field")
	}
	m, _ = press(m, "esc")
	m, cmd := press(m, "v")
	m = finish(t, m, cmd)
	m.data.entries = []domain.Entry{{ID: 1, Revision: 1, ProjectID: 1, Date: "2026-11-18", Start: "08:30", End: "17:00"}}
	m, _ = press(m, "a")
	if m.table.draft.Start != "17:00" || m.table.column != endColumn {
		t.Fatal("the table draft must suggest the latest end and select End")
	}
}
