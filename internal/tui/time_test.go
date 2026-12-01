package tui

import (
	"fmt"
	"strings"
	"testing"

	"timme/internal/domain"
)

func TestSettingsTimeIntervalChoices(t *testing.T) {
	t.Parallel()
	for index, minutes := range domain.TimeIntervals() {
		t.Run(intervalLabel(minutes), func(t *testing.T) {
			m, repo := newModel(t)
			m, cmd := openView(t, m, "5")
			m = finish(t, m, cmd)
			m, cmd = press(m, "2")
			m = finish(t, m, cmd)
			m, _ = press(m, "tab")
			if m.form.focus != 1 || m.form.isChoosing {
				t.Fatal("the interval field must start collapsed")
			}
			m, cmd = press(m, "enter")
			if cmd != nil || !m.form.isChoosing {
				t.Fatal("Enter must open the interval list without saving")
			}
			for range index {
				m, _ = press(m, "down")
			}
			if !strings.Contains(m.formView(), intervalLabel(minutes)) || strings.Contains(m.formView(), "1 minute") {
				t.Fatal("the list must show Off and the supported intervals")
			}
			m, _ = press(m, "enter")
			if m.form.isChoosing || repo.profile.TimeInterval != 0 {
				t.Fatal("applying the choice must collapse the unsaved list")
			}
			m, _ = press(m, "tab")
			m, cmd = press(m, "enter")
			m = finish(t, m, cmd)
			if repo.profile.TimeInterval != minutes || m.data.profile.TimeInterval != minutes || repo.lastUser != "alice" {
				t.Fatalf("interval did not save: %+v", repo.profile)
			}
			if m.screen != settingsMenuScreen || m.form.kind != noForm {
				t.Fatal("saving must return to the Settings menu")
			}
			m, cmd = press(m, "2")
			m = finish(t, m, cmd)
			if m.form.choice != index || !strings.Contains(m.formView(), intervalLabel(minutes)) {
				t.Fatal("reopening User must show the saved interval")
			}
		})
	}
}

func TestCancelTimeIntervalChoice(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m.openForm(profileForm, domain.Entry{})
	m, _ = press(m, "tab")
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "down")
	m, _ = press(m, "up")
	if m.form.choice != 1 {
		t.Fatal("Up must select the previous interval")
	}
	m, _ = press(m, "esc")
	if m.form.choice != 0 || m.form.isChoosing || m.form.kind != profileForm {
		t.Fatal("Esc must restore the previous interval and retain the form")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "down")
	m, _ = press(m, "shift+tab")
	if m.form.focus != 0 || m.form.isChoosing || m.form.choice != 1 {
		t.Fatal("Shift+Tab must retain the draft choice and select User ID")
	}
	m, _ = press(m, "esc")
	if repo.profile.TimeInterval != 0 || m.form.kind != noForm {
		t.Fatal("canceling the form must leave the saved interval unchanged")
	}
}

func TestTimeStepsInEntryAndDefaultsForms(t *testing.T) {
	t.Parallel()
	for _, kind := range []formKind{entryForm, defaultsForm} {
		for _, minutes := range []int{10, 15, 30, 45, 60} {
			t.Run(fmt.Sprintf("%d/%d", kind, minutes), func(t *testing.T) {
				m, repo := newModel(t)
				m.data.profile.TimeInterval = minutes
				repo.profile = m.data.profile
				m.openForm(kind, domain.Entry{})
				for range 3 {
					m, _ = press(m, "shift+tab")
				}
				if m.form.focus != 1 {
					t.Fatal("Tab traversal must reach Start")
				}
				m, _ = press(m, "right")
				wantStart := fmt.Sprintf("%02d:%02d", (8*60+30+minutes)/60, (30+minutes)%60)
				if m.form.inputs[1].Value() != wantStart {
					t.Fatalf("Start = %q, want %q", m.form.inputs[1].Value(), wantStart)
				}
				m, _ = press(m, "left")
				m, _ = press(m, "ctrl+u")
				m, _ = press(m, "11:00")
				if m.form.inputs[1].Value() != "08:30" {
					t.Fatal("Left must reverse the step and text editing must stay disabled")
				}
				m, _ = press(m, "tab")
				m, _ = press(m, "right")
				wantEnd := fmt.Sprintf("%02d:%02d", (16*60+30+minutes)/60, (30+minutes)%60)
				if m.form.inputs[2].Value() != wantEnd || !strings.Contains(m.formView(), "< "+wantEnd+" >") {
					t.Fatal("End must use the same interval control")
				}
				m, cmd := press(m, "enter")
				m = finish(t, m, cmd)
				if m.form.kind != noForm {
					t.Fatal("the changed times must save")
				}
				if kind == entryForm {
					if len(repo.entries) != 1 || repo.entries[0].Start != "08:30" || repo.entries[0].End != wantEnd {
						t.Fatal("the entry must retain the selected times")
					}
				} else if repo.defaults.Start != "08:30" || repo.defaults.End != wantEnd {
					t.Fatal("the defaults must retain the selected times")
				}
			})
		}
	}
}

func TestTimeStepsInTableCells(t *testing.T) {
	t.Parallel()
	m, repo := openTable(t)
	m.data.profile.TimeInterval = 15
	repo.profile = m.data.profile
	m, _ = press(m, "a")
	m.table.column = startColumn
	m, _ = press(m, "enter")
	m, _ = press(m, "right")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "10:00")
	if m.table.editor.input.Value() != "08:45" {
		t.Fatal("Start must use steps and ignore manual input")
	}
	m, _ = press(m, "tab")
	if m.table.column != endColumn || m.table.draft.Start != "08:45" {
		t.Fatal("Tab must retain Start and edit End")
	}
	m, _ = press(m, "left")
	if m.table.editor.input.Value() != "16:15" {
		t.Fatal("End must decrease by the configured step")
	}
	m, _ = press(m, "esc")
	if m.table.draft.End != "16:30" {
		t.Fatal("Esc must cancel the time change")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "right")
	m, cmd := press(m, "ctrl+s")
	m = finish(t, m, cmd)
	if len(repo.entries) != 1 || repo.entries[0].Start != "08:45" || repo.entries[0].End != "16:45" {
		t.Fatal("Ctrl+S must save the selected times")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "left")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.entries[0].End != "16:30" {
		t.Fatal("Enter must save a changed time in an existing row")
	}
}

func TestTimeIntervalOffPermitsManualInput(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m.data.profile.TimeInterval = 30
	repo.profile = m.data.profile
	m.openForm(profileForm, domain.Entry{})
	m, _ = press(m, "tab")
	m, _ = press(m, "enter")
	for range 3 {
		m, _ = press(m, "up")
	}
	m, _ = press(m, "enter")
	m, _ = press(m, "tab")
	m, cmd := press(m, "enter")
	m = finish(t, m, cmd)
	if m.data.profile.TimeInterval != 0 || repo.profile.TimeInterval != 0 {
		t.Fatal("selecting Off must remove the saved time step")
	}
	m.openForm(entryForm, domain.Entry{})
	for range 3 {
		m, _ = press(m, "shift+tab")
	}
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "09:07")
	if m.form.inputs[1].Value() != "09:07" {
		t.Fatal("Off must permit manual time input in forms")
	}
	m, _ = openTable(t)
	m, _ = press(m, "a")
	m.table.column = endColumn
	m = replaceCell(t, m, "17:07")
	if m.table.editor.input.Value() != "17:07" {
		t.Fatal("Off must permit manual time input in table cells")
	}
}

func TestTimeStepsStayWithinTheDay(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.data.profile.TimeInterval = 15
	for _, test := range []struct{ value, key, want string }{
		{value: "00:05", key: "left", want: "00:00"},
		{value: "23:50", key: "right", want: "23:59"},
		{value: "00:00", key: "left", want: "00:00"},
		{value: "23:59", key: "right", want: "23:59"},
		{value: "09:07", key: "right", want: "09:22"},
	} {
		if got := m.adjustTime(test.value, test.key); got != test.want {
			t.Errorf("%s %s = %s, want %s", test.value, test.key, got, test.want)
		}
	}
}
