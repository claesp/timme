package tui

import (
	"context"
	"io"
	"log/slog"
	"sort"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"timme/internal/app"
	"timme/internal/domain"
)

type memoryRepo struct {
	customers []domain.Customer
	projects  []domain.Project
	entries   []domain.Entry
	defaults  domain.Defaults
	profile   domain.UserProfile
	lastUser  string
	saveErr   error
}

func (r *memoryRepo) Customers(context.Context) ([]domain.Customer, error) { return r.customers, nil }
func (r *memoryRepo) Projects(context.Context) ([]domain.Project, error)   { return r.projects, nil }
func (r *memoryRepo) Entries(_ context.Context, user, _, _ string) ([]domain.Entry, error) {
	r.lastUser = user
	return r.entries, nil
}
func (r *memoryRepo) Defaults(_ context.Context, user string) (domain.Defaults, error) {
	r.lastUser = user
	return r.defaults, nil
}
func (r *memoryRepo) AddCustomer(_ context.Context, name, referenceID string) error {
	r.customers = append(r.customers, domain.Customer{ID: 2, Name: name, ReferenceID: referenceID})
	return nil
}
func (r *memoryRepo) UpdateCustomer(_ context.Context, c domain.Customer) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	for i, existing := range r.customers {
		if existing.ID == c.ID {
			r.customers[i] = c
			for j := range r.projects {
				if r.projects[j].CustomerID == c.ID {
					r.projects[j].CustomerName = c.Name
				}
			}
			return nil
		}
	}
	return domain.ErrNotFound
}
func (r *memoryRepo) DeleteCustomer(_ context.Context, id int64) error {
	for _, p := range r.projects {
		if p.CustomerID == id {
			return domain.ErrCustomerHasProjects
		}
	}
	for i, c := range r.customers {
		if c.ID == id {
			r.customers = append(r.customers[:i], r.customers[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}
func (r *memoryRepo) AddProject(_ context.Context, id int64, name, referenceID string) error {
	r.projects = append(r.projects, domain.Project{ID: 2, CustomerID: id, Name: name, ReferenceID: referenceID})
	return nil
}
func (r *memoryRepo) UpdateProject(_ context.Context, p domain.Project) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	for i, existing := range r.projects {
		if existing.ID == p.ID {
			for _, c := range r.customers {
				if c.ID == p.CustomerID {
					p.CustomerName = c.Name
				}
			}
			r.projects[i] = p
			return nil
		}
	}
	return domain.ErrNotFound
}
func (r *memoryRepo) DeleteProject(_ context.Context, id int64) error {
	for _, e := range r.entries {
		if e.ProjectID == id {
			return domain.ErrProjectHasEntries
		}
	}
	for i, p := range r.projects {
		if p.ID == id {
			r.projects = append(r.projects[:i], r.projects[i+1:]...)
			if r.defaults.ProjectID == id {
				r.defaults.ProjectID = 0
			}
			return nil
		}
	}
	return domain.ErrNotFound
}
func (r *memoryRepo) SaveEntry(_ context.Context, user string, e domain.Entry) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.lastUser = user
	if e.ID == 0 {
		for _, existing := range r.entries {
			e.ID = max(e.ID, existing.ID)
		}
		e.ID++
		e.Revision = 1
		r.entries = append(r.entries, e)
	} else {
		for i, existing := range r.entries {
			if existing.ID == e.ID {
				e.Revision++
				r.entries[i] = e
			}
		}
	}
	sort.Slice(r.entries, func(i, j int) bool {
		if r.entries[i].Date != r.entries[j].Date {
			return r.entries[i].Date < r.entries[j].Date
		}
		return r.entries[i].Start < r.entries[j].Start
	})
	return nil
}
func (r *memoryRepo) DeleteEntry(_ context.Context, user string, id, _ int64) error {
	r.lastUser = user
	for i, existing := range r.entries {
		if existing.ID == id {
			r.entries = append(r.entries[:i], r.entries[i+1:]...)
			break
		}
	}
	return nil
}
func (r *memoryRepo) SaveDefaults(_ context.Context, user string, d domain.Defaults) error {
	r.lastUser = user
	r.defaults = d
	return nil
}
func (r *memoryRepo) Profile(_ context.Context, user string) (domain.UserProfile, error) {
	r.lastUser = user
	if r.profile.ID == "" {
		r.profile.ID = "U001"
	}
	return r.profile, nil
}
func (r *memoryRepo) SaveProfile(_ context.Context, user string, p domain.UserProfile) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.lastUser, r.profile = user, p
	return nil
}

func newWorkspace(t *testing.T) (Model, *memoryRepo) {
	t.Helper()
	r := &memoryRepo{
		customers: []domain.Customer{{ID: 1, Name: "Acme", ReferenceID: "C001"}},
		projects:  []domain.Project{{ID: 1, CustomerID: 1, CustomerName: "Acme", Name: "Development", ReferenceID: "P001"}},
		defaults:  domain.Defaults{ProjectID: 1, Start: "08:30", End: "16:30", Comment: "Consulting"},
	}
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.Ascii)
	m := New(t.Context(), app.New(r, "alice"), "alice", time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC), renderer, slog.New(slog.NewTextHandler(io.Discard, nil)))
	updated, _ := m.Update(m.Init()())
	return updated.(Model), r
}

func newModel(t *testing.T) (Model, *memoryRepo) {
	t.Helper()
	m, repo := newWorkspace(t)
	m, cmd := press(m, "1")
	return finish(t, m, cmd), repo
}

func openView(t *testing.T, m Model, number string) (Model, tea.Cmd) {
	t.Helper()
	if m.hasUnsavedWork() {
		t.Fatal("save or cancel the edit before selecting another Workspace item")
	}
	for range 3 {
		if m.screen == workspaceScreen {
			return press(m, number)
		}
		m, _ = press(m, "esc")
	}
	t.Fatal("Esc did not return to Workspace")
	return m, nil
}

func press(m Model, key string) (Model, tea.Cmd) {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	switch key {
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "shift+up":
		msg = tea.KeyMsg{Type: tea.KeyShiftUp}
	case "shift+down":
		msg = tea.KeyMsg{Type: tea.KeyShiftDown}
	case "shift+left":
		msg = tea.KeyMsg{Type: tea.KeyShiftLeft}
	case "shift+right":
		msg = tea.KeyMsg{Type: tea.KeyShiftRight}
	case "pgup":
		msg = tea.KeyMsg{Type: tea.KeyPgUp}
	case "pgdown":
		msg = tea.KeyMsg{Type: tea.KeyPgDown}
	case "shift+tab":
		msg = tea.KeyMsg{Type: tea.KeyShiftTab}
	case "f6":
		msg = tea.KeyMsg{Type: tea.KeyF6}
	case "tab":
		msg = tea.KeyMsg{Type: tea.KeyTab}
	case "delete":
		msg = tea.KeyMsg{Type: tea.KeyDelete}
	case "esc":
		msg = tea.KeyMsg{Type: tea.KeyEsc}
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "left":
		msg = tea.KeyMsg{Type: tea.KeyLeft}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		msg = tea.KeyMsg{Type: tea.KeyUp}
	case "ctrl+s":
		msg = tea.KeyMsg{Type: tea.KeyCtrlS}
	case "ctrl+u":
		msg = tea.KeyMsg{Type: tea.KeyCtrlU}
	case "ctrl+f":
		msg = tea.KeyMsg{Type: tea.KeyCtrlF}
	case "ctrl+b":
		msg = tea.KeyMsg{Type: tea.KeyCtrlB}
	}
	updated, cmd := m.Update(msg)
	return updated.(Model), cmd
}

func finish(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	updated, next := m.Update(cmd())
	m = updated.(Model)
	if next != nil {
		updated, _ = m.Update(next())
		m = updated.(Model)
	}
	return m
}

func TestModelDefaultEntryWorkflow(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, _ = press(m, "enter")
	if m.form.kind != entryForm || m.form.focus != len(m.form.inputs) {
		t.Fatal("new entry must focus Save")
	}
	var cmd tea.Cmd
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.entries) != 1 {
		t.Fatal("entry was not saved")
	}
	e := repo.entries[0]
	if e.Date != "2026-11-18" || e.ProjectID != 1 || e.Start != "08:30" || e.End != "16:30" || e.Comment != "Consulting" || repo.lastUser != "alice" {
		t.Fatalf("wrong defaults: %+v for %q", e, repo.lastUser)
	}
	if !strings.Contains(m.View(), "8h00m") {
		t.Fatal("calendar does not show recorded time")
	}
	m, _ = press(m, "enter")
	if m.form.entry.ID != 1 {
		t.Fatal("Enter must edit the selected existing entry")
	}
	m, _ = press(m, "esc")
	m, _ = press(m, "d")
	if !m.isDeleting || len(repo.entries) != 1 {
		t.Fatal("deletion must require confirmation")
	}
	m, _ = press(m, "n")
	if m.isDeleting || len(repo.entries) != 1 {
		t.Fatal("cancel must retain the entry")
	}
	m, _ = press(m, "d")
	m, cmd = press(m, "y")
	m = finish(t, m, cmd)
	if len(repo.entries) != 0 || m.isDeleting {
		t.Fatal("confirmed entry was not deleted")
	}
}

func TestModelFormsAndClipboard(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, _ = openView(t, m, "3")
	// Changing views loads shared records again.
	updated, _ := m.Update(m.load()())
	m = updated.(Model)
	m, _ = press(m, "a")
	for _, input := range m.form.inputs {
		if input.KeyMap.Paste.Enabled() {
			t.Fatal("server clipboard paste must be disabled")
		}
	}
	m, _ = press(m, "New customer")
	var cmd tea.Cmd
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.customers) != 2 || repo.customers[1].Name != "New customer" {
		t.Fatal("customer form did not save")
	}
	m, cmd = openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "a")
	m, _ = press(m, "New project")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if len(repo.projects) != 2 || repo.projects[1].CustomerID != 1 {
		t.Fatal("project form did not select a customer")
	}
	m, cmd = openView(t, m, "5")
	m = finish(t, m, cmd)
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	m.form.inputs[1].SetValue("09:00")
	m, cmd = press(m, "enter")
	m = finish(t, m, cmd)
	if repo.defaults.Start != "09:00" || repo.lastUser != "alice" {
		t.Fatal("settings did not save private defaults")
	}
}

func TestModelCalendarNavigationAndLayout(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	unsized, _ := m.Update(tea.WindowSizeMsg{})
	if !strings.Contains(unsized.(Model).View(), "November 2026") {
		t.Fatal("a client without dimensions must retain the initial calendar layout")
	}
	for _, tt := range []struct {
		name          string
		width, height int
	}{
		{"standard terminal", 80, 24}, {"minimum terminal", 60, 20}, {"wide terminal", 120, 40},
	} {
		t.Run(tt.name, func(t *testing.T) {
			updated, _ := m.Update(tea.WindowSizeMsg{Width: tt.width, Height: tt.height})
			view := updated.(Model).View()
			lines := strings.Split(view, "\n")
			if len(lines) > tt.height {
				t.Fatalf("view uses %d lines for %d rows", len(lines), tt.height)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > tt.width {
					t.Fatalf("line exceeds %d columns: %s", tt.width, line)
				}
			}
		})
	}
	if got := moveMonth(time.Date(2024, 1, 31, 12, 0, 0, 0, time.UTC), 1).Format("2006-01-02"); got != "2024-02-29" {
		t.Fatalf("month clamp: %s", got)
	}
	m.date = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	var cmd tea.Cmd
	m, cmd = press(m, "right")
	if m.date.Format("2006-01-02") != "2026-12-01" || cmd == nil {
		t.Fatal("month crossing must refresh entries")
	}
}

func TestModelNoProjectAndValidation(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.data.projects = nil
	m, _ = press(m, "enter")
	if m.form.kind != noForm || !strings.Contains(m.notice, "Add a customer") {
		t.Fatal("missing project must explain the next step")
	}
	m, _ = newModel(t)
	m, _ = press(m, "enter")
	m.form.inputs[2].SetValue("07:00")
	m, cmd := press(m, "enter")
	m = finish(t, m, cmd)
	if m.form.kind != entryForm || !strings.Contains(m.notice, "end time") || m.isBusy {
		t.Fatal("validation must preserve the form and explain the error")
	}
}

func TestProjectSelectionFollowsReorderedCatalog(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.projects = append(repo.projects, domain.Project{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Support"})
	m, cmd := openView(t, m, "4")
	m = finish(t, m, cmd)
	m, _ = press(m, "down")
	reloaded := m.data
	reloaded.projects = []domain.Project{repo.projects[1], repo.projects[0]}
	updated, _ := m.Update(reloaded)
	m = updated.(Model)
	if m.selection != 0 || m.data.projects[m.selection].ID != 2 {
		t.Fatal("catalog reload must retain the selected project after its order changes")
	}
}

func TestCustomerSelectionFollowsReorderedCatalog(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	repo.customers = append(repo.customers, domain.Customer{ID: 2, Name: "Beta"})
	m, cmd := openView(t, m, "3")
	m = finish(t, m, cmd)
	m, _ = press(m, "down")
	reloaded := m.data
	reloaded.customers = []domain.Customer{repo.customers[1], repo.customers[0]}
	updated, _ := m.Update(reloaded)
	m = updated.(Model)
	if m.selection != 0 || m.data.customers[m.selection].ID != 2 {
		t.Fatal("catalog reload must retain the selected customer after its order changes")
	}
}
