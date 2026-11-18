// Package tui provides the calendar and forms for SSH terminal sessions.
package tui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/app"
	"timme/internal/domain"
)

type page int

const (
	calendar page = iota
	customers
	projects
	settings
)

type formKind int

const (
	noForm formKind = iota
	entryForm
	customerForm
	projectForm
	defaultsForm
)

type snapshot struct {
	customers []domain.Customer
	projects  []domain.Project
	entries   []domain.Entry
	defaults  domain.Defaults
	err       error
}

type savedMsg struct{ err error }

type form struct {
	kind   formKind
	inputs []textinput.Model
	labels []string
	choice int
	focus  int
	entry  domain.Entry
}

type Model struct {
	ctx        context.Context
	service    *app.Service
	logger     *slog.Logger
	user       string
	renderer   *lipgloss.Renderer
	today      time.Time
	date       time.Time
	page       page
	data       snapshot
	form       form
	selection  int
	width      int
	height     int
	isBusy     bool
	isLoaded   bool
	isDeleting bool
	notice     string
}

// New creates session state with a calendar date supplied in the server timezone.
func New(ctx context.Context, service *app.Service, user string, now time.Time, renderer *lipgloss.Renderer, logger *slog.Logger) Model {
	date := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	return Model{ctx: ctx, service: service, user: user, today: date, date: date, renderer: renderer, logger: logger, width: 80, height: 24, isBusy: true}
}

// Init loads records through Bubble Tea before input actions can modify them.
func (m Model) Init() tea.Cmd { return m.load() }

func (m Model) load() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 10*time.Second)
		defer cancel()
		var s snapshot
		if s.customers, s.err = m.service.Customers(ctx); s.err != nil {
			return s
		}
		if s.projects, s.err = m.service.Projects(ctx); s.err != nil {
			return s
		}
		if s.defaults, s.err = m.service.Defaults(ctx); s.err != nil {
			return s
		}
		s.entries, s.err = m.service.Entries(ctx, m.date)
		return s
	}
}

func (m Model) write(operation func(context.Context) error) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 10*time.Second)
		defer cancel()
		return savedMsg{err: operation(ctx)}
	}
}

func (m *Model) showError(err error) {
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &validation), errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrOverlap), errors.Is(err, domain.ErrDuplicate):
		m.notice = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		m.notice = "The record no longer exists. Press Esc, then r to refresh."
	default:
		m.logger.Error("application operation failed", "user", m.user, "error", err)
		m.notice = "The operation failed. Try again or contact the server administrator."
	}
}

// Update serializes user input and database results through the Bubble Tea event loop.
func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case tea.WindowSizeMsg:
		// Some SSH clients send zero dimensions when they force a terminal.
		// Keep the initial dimensions until the client supplies a usable size.
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		return m, nil
	case snapshot:
		m.isBusy = false
		if msg.err != nil {
			m.showError(msg.err)
			return m, nil
		}
		m.data, m.isLoaded = msg, true
		m.clampSelection()
		return m, nil
	case savedMsg:
		m.isBusy = false
		if msg.err != nil {
			m.showError(msg.err)
			return m, nil
		}
		m.form = form{}
		m.isDeleting = false
		m.notice = "Saved."
		m.isBusy = true
		return m, m.load()
	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.isBusy {
			return m, nil
		}
		if m.form.kind != noForm {
			return m.updateForm(msg)
		}
		if m.isDeleting {
			switch key {
			case "y", "Y":
				entries := m.dayEntries()
				if len(entries) == 0 {
					m.isDeleting = false
					return m, nil
				}
				e := entries[m.selection]
				m.isBusy = true
				return m, m.write(func(ctx context.Context) error { return m.service.DeleteEntry(ctx, e.ID, e.Revision) })
			case "n", "N", "esc":
				m.isDeleting = false
				m.notice = ""
			}
			return m, nil
		}
		if key == "q" {
			return m, tea.Quit
		}
		if key == "r" {
			m.isBusy = true
			m.notice = ""
			return m, m.load()
		}
		if !m.isLoaded {
			return m, nil
		}
		m.notice = ""
		switch key {
		case "1", "2", "3", "4", "tab", "shift+tab", "c", "p", "s":
			switch key {
			case "1":
				m.page = calendar
			case "2", "c":
				m.page = customers
			case "3", "p":
				m.page = projects
			case "4", "s":
				m.page = settings
			case "tab":
				m.page = (m.page + 1) % 4
			case "shift+tab":
				m.page = (m.page + 3) % 4
			}
			m.selection = 0
			m.isBusy = true
			return m, m.load()
		}
		switch m.page {
		case calendar:
			return m.updateCalendar(key)
		case customers:
			switch key {
			case "up", "k":
				m.selection--
			case "down", "j":
				m.selection++
			case "n":
				m.openForm(customerForm, domain.Entry{})
				return m, textinput.Blink
			case "enter":
				if len(m.data.customers) > 0 {
					m.openForm(projectForm, domain.Entry{})
					m.form.choice = m.selection
					return m, textinput.Blink
				}
			}
		case projects:
			switch key {
			case "up", "k":
				m.selection--
			case "down", "j":
				m.selection++
			case "n", "enter":
				m.openForm(projectForm, domain.Entry{})
				return m, textinput.Blink
			}
		case settings:
			if key == "enter" || key == "e" {
				m.openForm(defaultsForm, domain.Entry{})
				return m, textinput.Blink
			}
		}
		m.clampSelection()
	}
	if m.form.kind != noForm && m.form.focus < len(m.form.inputs) {
		var cmd tea.Cmd
		index := m.form.focus
		m.form.inputs[index], cmd = m.form.inputs[index].Update(message)
		return m, cmd
	}
	return m, nil
}

func (m Model) updateCalendar(key string) (tea.Model, tea.Cmd) {
	previousMonth := m.date.Format("2006-01")
	switch key {
	case "left":
		m.date = m.date.AddDate(0, 0, -1)
		m.selection = 0
	case "right":
		m.date = m.date.AddDate(0, 0, 1)
		m.selection = 0
	case "up":
		m.date = m.date.AddDate(0, 0, -7)
		m.selection = 0
	case "down":
		m.date = m.date.AddDate(0, 0, 7)
		m.selection = 0
	case "pgup", "[":
		m.date = moveMonth(m.date, -1)
		m.selection = 0
	case "pgdown", "]":
		m.date = moveMonth(m.date, 1)
		m.selection = 0
	case "home", "t":
		m.date = m.today
		m.selection = 0
	case "j":
		m.selection++
	case "k":
		m.selection--
	case "n":
		m.openForm(entryForm, domain.Entry{})
		return m, textinput.Blink
	case "enter", "e":
		entries := m.dayEntries()
		if len(entries) == 0 {
			m.openForm(entryForm, domain.Entry{})
		} else {
			m.openForm(entryForm, entries[m.selection])
		}
		return m, textinput.Blink
	case "d":
		if len(m.dayEntries()) > 0 {
			m.isDeleting = true
		}
	}
	if m.date.Year() < 1 || m.date.Year() > 9999 {
		m.date = m.today
	}
	if m.date.Format("2006-01") != previousMonth {
		m.isBusy = true
		return m, m.load()
	}
	m.clampSelection()
	return m, nil
}

func moveMonth(date time.Time, delta int) time.Time {
	first := time.Date(date.Year(), date.Month(), 1, 12, 0, 0, 0, time.UTC).AddDate(0, delta, 0)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(date.Day(), last)-1)
}

func (m Model) dayEntries() []domain.Entry {
	var result []domain.Entry
	for _, e := range m.data.entries {
		if e.Date == m.date.Format("2006-01-02") {
			result = append(result, e)
		}
	}
	return result
}

func (m *Model) clampSelection() {
	var length int
	switch m.page {
	case calendar:
		length = len(m.dayEntries())
	case customers:
		length = len(m.data.customers)
	case projects:
		length = len(m.data.projects)
	}
	m.selection = max(0, min(m.selection, length-1))
}

func (m Model) projectLabel(id int64) string {
	for _, p := range m.data.projects {
		if p.ID == id {
			return p.Label()
		}
	}
	return "None"
}

func (m Model) accent(value string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color("81")).Bold(true).Render(value)
}

func (m Model) muted(value string) string {
	return m.renderer.NewStyle().Foreground(lipgloss.Color("245")).Render(value)
}

// View keeps navigation and operation status visible within the terminal dimensions.
func (m Model) View() string {
	if m.width < 60 || m.height < 20 {
		return "Timme needs a terminal of at least 60 columns and 20 rows.\nResize the terminal. Press Ctrl+C to disconnect.\n"
	}
	header := m.accent("TIMME") + "  Time reporting" + m.muted("  /  "+m.user)
	tabs := []string{"1 Calendar", "2 Customers", "3 Projects", "4 Settings"}
	for i := range tabs {
		if page(i) == m.page {
			tabs[i] = m.accent("[" + tabs[i] + "]")
		}
	}
	var content, help string
	if m.form.kind != noForm {
		content = m.formView()
		help = "Tab field  Left/Right choose  Enter save  Esc cancel"
	} else if !m.isLoaded {
		content = "Loading your workspace..."
		help = "r retry   q disconnect"
	} else {
		switch m.page {
		case calendar:
			content = m.calendarView()
			help = "Arrows day  [/] month  t today  Enter edit/save\nn new  j/k entry  d delete  r refresh  Tab view  q quit"
		case customers:
			content = m.catalogView()
			help = "Up/Down select  n add customer  Enter add project\nr refresh  Tab view  q quit"
		case projects:
			content = m.catalogView()
			help = "Up/Down select  n add project  r refresh  Tab view  q quit"
		case settings:
			d := m.data.defaults
			content = m.accent("Your entry defaults") + "\n\nProject  " + m.projectLabel(d.ProjectID) + "\nStart    " + d.Start + "\nEnd      " + d.End + "\nComment  " + d.Comment + "\n\nNew entries use these values. Enter confirms the entry."
			help = "Enter edit defaults   r refresh   Tab view   q quit"
		}
	}
	status := m.notice
	if m.isBusy {
		status = "Saving or loading..."
	}
	if m.isDeleting {
		e := m.dayEntries()[m.selection]
		status = fmt.Sprintf("Delete %s %s-%s? Press y to delete or n to cancel.", e.Date, e.Start, e.End)
	}
	// Keep navigation and operation status visible on small terminals.
	helpLines := strings.Count(help, "\n") + 1
	available := max(1, m.height-7-helpLines)
	lines := strings.Split(content, "\n")
	if len(lines) > available {
		lines = lines[:available]
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], m.width-2, "...")
	}
	return ansi.Truncate(header, m.width-2, "...") + "\n\n" + strings.Join(tabs, "  ") + "\n\n" + strings.Join(lines, "\n") + "\n\n" + ansi.Truncate(status, m.width-2, "...") + "\n" + m.muted(help)
}

func (m Model) calendarView() string {
	first := time.Date(m.date.Year(), m.date.Month(), 1, 12, 0, 0, 0, time.UTC)
	offset := (int(first.Weekday()) + 6) % 7
	days := first.AddDate(0, 1, -1).Day()
	totals := map[int]int{}
	monthTotal := 0
	for _, e := range m.data.entries {
		date, err := time.Parse("2006-01-02", e.Date)
		if err == nil {
			totals[date.Day()] += e.Minutes()
			monthTotal += e.Minutes()
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", m.accent(m.date.Format("January 2006")), m.muted(duration(monthTotal)+" recorded"))
	b.WriteString("  Mon    Tue    Wed    Thu    Fri    Sat    Sun\n")
	for week := 0; week < 6; week++ {
		for weekday := 0; weekday < 7; weekday++ {
			day := week*7 + weekday - offset + 1
			if day < 1 || day > days {
				b.WriteString("       ")
				continue
			}
			mark := " "
			if totals[day] > 0 {
				mark = "*"
			}
			cell := fmt.Sprintf(" %2d%s   ", day, mark)
			if day == m.date.Day() {
				cell = m.accent(fmt.Sprintf(">[%2d%s] ", day, mark))
			}
			b.WriteString(cell)
		}
		b.WriteByte('\n')
	}
	entries := m.dayEntries()
	fmt.Fprintf(&b, "\n%s", m.accent(m.date.Format("Mon 02 Jan")))
	if len(entries) == 0 {
		b.WriteString("  No entries. Enter uses your defaults.")
		return b.String()
	}
	var total int
	for _, e := range entries {
		total += e.Minutes()
	}
	fmt.Fprintf(&b, "  %s", duration(total))
	// Reserve a second line for the selected comment when space permits.
	limit := max(1, m.height-22)
	start := max(0, m.selection-limit+1)
	for i := start; i < min(len(entries), start+limit); i++ {
		e := entries[i]
		prefix := "  "
		if i == m.selection {
			prefix = "> "
		}
		line := fmt.Sprintf("%s%s-%s  %s  %s", prefix, e.Start, e.End, duration(e.Minutes()), m.projectLabel(e.ProjectID))
		if i == m.selection {
			line = m.accent(line)
		}
		b.WriteString("\n" + line)
	}
	if e := entries[m.selection]; e.Comment != "" {
		b.WriteString("\n  " + e.Comment)
	}
	return b.String()
}

func (m Model) catalogView() string {
	var labels []string
	title := "Shared customers"
	if m.page == customers {
		for _, c := range m.data.customers {
			labels = append(labels, c.Name)
		}
	} else {
		title = "Shared projects"
		for _, p := range m.data.projects {
			labels = append(labels, p.Label())
		}
	}
	if len(labels) == 0 {
		return m.accent(title) + "\n\nNo records yet. Press n to add one."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %d records\n\n", m.accent(title), len(labels))
	limit := max(1, m.height-13)
	start := max(0, m.selection-limit+1)
	for i := start; i < min(len(labels), start+limit); i++ {
		if i == m.selection {
			b.WriteString(m.accent("> " + labels[i]))
		} else {
			b.WriteString("  " + labels[i])
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "\n%d / %d", m.selection+1, len(labels))
	return b.String()
}

func duration(minutes int) string { return fmt.Sprintf("%dh%02dm", minutes/60, minutes%60) }
