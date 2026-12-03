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
	entries
	reports
)

type screen int

const (
	workspaceScreen screen = iota
	settingsMenuScreen
	reportsMenuScreen
	contentScreen
)

type calendarPane int

const (
	calendarGridPane calendarPane = iota
	calendarEntriesPane
)

const (
	calendarCellWidth = 5
	calendarGridWidth = 7 * calendarCellWidth
	calendarRowWidth  = 36
)

type formKind int

const (
	noForm formKind = iota
	entryForm
	customerForm
	projectForm
	defaultsForm
	profileForm
)

type snapshot struct {
	customers []domain.Customer
	projects  []domain.Project
	entries   []domain.Entry
	defaults  domain.Defaults
	profile   domain.UserProfile
	report    domain.Report
	err       error
}

type savedMsg struct{ err error }

type form struct {
	kind            formKind
	inputs          []textinput.Model
	labels          []string
	choice          int
	previousChoice  int
	isChoosing      bool
	isReplacingTime bool
	focus           int
	entry           domain.Entry
	project         domain.Project
	customer        domain.Customer
}

type Model struct {
	ctx          context.Context
	service      *app.Service
	logger       *slog.Logger
	user         string
	renderer     *lipgloss.Renderer
	today        time.Time
	date         time.Time
	page         page
	screen       screen
	menuCursor   int
	calendarPane calendarPane
	calendarX    int // Horizontal offset in the Calendar entry columns.
	table        entryTable
	data         snapshot
	form         form
	selection    int
	settingsPage settingsTab
	report       reportState
	width        int
	height       int
	isBusy       bool
	isLoaded     bool
	isDeleting   bool
	deletion     deleteConfirmation
	notice       string
	navigator    quickNavigator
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
		if s.profile, s.err = m.service.Profile(ctx); s.err != nil {
			return s
		}
		s.entries, s.err = m.service.Entries(ctx, m.date)
		if s.err == nil && m.page == reports {
			s.report, s.err = m.service.Report(ctx, m.report.group, m.report.period)
		}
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
	case errors.As(err, &validation), errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrOverlap), errors.Is(err, domain.ErrDuplicate), errors.Is(err, domain.ErrDuplicateReferenceID),
		errors.Is(err, domain.ErrCustomerHasProjects), errors.Is(err, domain.ErrProjectHasEntries):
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
		m.resizeInputs()
		m.calendarX = min(m.calendarX, m.calendarScrollLimit())
		return m, nil
	case snapshot:
		isOpeningSettingsForm := m.page == settings && m.screen == contentScreen && m.form.kind == noForm
		m.isBusy = false
		if msg.err != nil {
			if isOpeningSettingsForm {
				m.screen = settingsMenuScreen
			}
			m.showError(msg.err)
			return m, nil
		}
		var projectID, customerID int64
		if m.page == projects && m.selection < len(m.data.projects) {
			projectID = m.data.projects[m.selection].ID
		}
		if m.page == customers && m.selection < len(m.data.customers) {
			customerID = m.data.customers[m.selection].ID
		}
		m.data, m.isLoaded = msg, true
		if projectID != 0 {
			for i, p := range m.data.projects {
				if p.ID == projectID {
					m.selection = i
					break
				}
			}
		}
		if customerID != 0 {
			for i, c := range m.data.customers {
				if c.ID == customerID {
					m.selection = i
					break
				}
			}
		}
		m.clampSelection()
		m.restoreTableSelection()
		if isOpeningSettingsForm {
			kind := defaultsForm
			if m.settingsPage == profileTab {
				kind = profileForm
			}
			m.openForm(kind, domain.Entry{})
			return m, textinput.Blink
		}
		return m, nil
	case savedMsg:
		m.isBusy = false
		if msg.err != nil {
			m.showError(msg.err)
			return m, nil
		}
		m.closeForm()
		m.isDeleting = false
		if m.table.pending != nil {
			m.date, _ = time.Parse("2006-01-02", m.table.pending.Date)
			m.table.draft = nil
			m.table.editor = cellEditor{}
		}
		m.notice = "Saved."
		m.clampSelection()
		m.isBusy = true
		return m, m.load()
	case tea.KeyMsg:
		return m.updateKey(msg)
	}
	if m.navigator.isActive {
		var cmd tea.Cmd
		m.navigator.input, cmd = m.navigator.input.Update(message)
		return m, cmd
	}
	if m.screen == contentScreen {
		if m.table.editor.isActive {
			var cmd tea.Cmd
			m.table.editor.input, cmd = m.table.editor.input.Update(message)
			return m, cmd
		}
		if m.form.kind != noForm && m.form.focus < len(m.form.inputs) {
			var cmd tea.Cmd
			index := m.form.focus
			m.form.inputs[index], cmd = m.form.inputs[index].Update(message)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) updateCalendar(key string) (tea.Model, tea.Cmd) {
	previousMonth := m.date.Format("2006-01")
	switch key {
	case "shift+left", "shift+right":
		if m.calendarPane == calendarEntriesPane {
			step := 8
			if key == "shift+left" {
				step = -8
			}
			m.calendarX = max(0, min(m.calendarScrollLimit(), m.calendarX+step))
		}
	case "tab", "shift+tab":
		if m.calendarPane == calendarGridPane {
			m.calendarPane = calendarEntriesPane
		} else {
			m.calendarPane = calendarGridPane
		}
	case "left":
		m.date = m.date.AddDate(0, 0, -1)
		m.selection = 0
	case "right":
		m.date = m.date.AddDate(0, 0, 1)
		m.selection = 0
	case "up":
		if m.calendarPane == calendarEntriesPane {
			m.selection--
		} else {
			m.date = m.date.AddDate(0, 0, -7)
			m.selection = 0
		}
	case "down":
		if m.calendarPane == calendarEntriesPane {
			m.selection++
		} else {
			m.date = m.date.AddDate(0, 0, 7)
			m.selection = 0
		}
	case "pgup", "shift+up":
		m.date = moveMonth(m.date, -1)
		m.selection = 0
	case "pgdown", "shift+down":
		m.date = moveMonth(m.date, 1)
		m.selection = 0
	case "home", "t":
		m.date = m.today
		m.selection = 0
	case "j":
		m.selection++
	case "k":
		m.selection--
	case "a":
		m.openForm(entryForm, domain.Entry{})
		return m, textinput.Blink
	case "enter", "e":
		entries := m.dayEntries()
		if len(entries) == 0 {
			if m.calendarPane == calendarEntriesPane {
				return m, nil
			}
			m.openForm(entryForm, domain.Entry{})
		} else {
			m.openForm(entryForm, entries[m.selection])
		}
		return m, textinput.Blink
	case "d", "delete":
		if e, ok := m.selectedEntry(); ok {
			m.confirmDeletion(e, false)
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
	case entries:
		m.table.row = max(0, min(m.table.row, len(m.tableEntries())-1))
	case reports:
		m.report.row = max(0, min(m.report.row, len(m.data.report.Rows)-1))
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

func (m Model) projectName(id int64) string {
	for _, p := range m.data.projects {
		if p.ID == id {
			return p.Name
		}
	}
	return "None"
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
	prefix := "  "
	if m.calendarPane == calendarGridPane {
		prefix = "> "
	}
	fmt.Fprintf(
		&b,
		"%s%s  %s\n",
		prefix,
		m.accent(m.date.Format("January 2006")),
		m.muted(duration(monthTotal)+" recorded"),
	)
	for _, day := range []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"} {
		b.WriteString(m.renderer.NewStyle().Width(calendarCellWidth).Align(lipgloss.Center).Render(m.muted(day)))
	}
	b.WriteByte('\n')
	for week := 0; week < 6; week++ {
		for weekday := 0; weekday < 7; weekday++ {
			day := week*7 + weekday - offset + 1
			if day < 1 || day > days {
				b.WriteString(strings.Repeat(" ", calendarCellWidth))
				continue
			}
			mark := " "
			if totals[day] > 0 {
				mark = "*"
			}
			cell := fmt.Sprintf("%d%s", day, mark)
			if day == m.date.Day() {
				cell = m.highlight("[" + strings.TrimSpace(cell) + "]")
			} else if totals[day] > 0 {
				cell = m.success(cell)
			}
			b.WriteString(m.renderer.NewStyle().Width(calendarCellWidth).Align(lipgloss.Center).Render(cell))
		}
		b.WriteByte('\n')
	}
	entriesWidth := m.calendarEntriesWidth()
	height := m.contentHeight() - 2
	panel := m.renderer.NewStyle().Height(height).
		Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("245"))
	gridStyle, listStyle := panel.Width(calendarGridWidth), panel.Width(entriesWidth)
	if m.calendarPane == calendarGridPane {
		gridStyle = gridStyle.BorderForeground(lipgloss.Color("81"))
	} else {
		listStyle = listStyle.BorderForeground(lipgloss.Color("81"))
	}
	grid := gridStyle.Render(strings.TrimSuffix(b.String(), "\n"))
	list := listStyle.Render(m.calendarEntriesView(entriesWidth, height))
	return lipgloss.JoinHorizontal(lipgloss.Top, grid, " ", list)
}

func (m Model) calendarEntriesWidth() int {
	return m.contentWidth() - calendarGridWidth - 5 // Two borders for each panel and a gap.
}

func (m Model) calendarScrollLimit() int {
	return max(0, calendarRowWidth-m.calendarEntriesWidth())
}

func (m Model) calendarEntriesView(width, height int) string {
	entries := m.dayEntries()
	var total int
	for _, e := range entries {
		total += e.Minutes()
	}
	lines := make([]string, height)
	prefix := "  "
	if m.calendarPane == calendarEntriesPane {
		prefix = "> "
	}
	lines[0] = m.accent(prefix + m.date.Format("Mon 02 Jan"))
	lines[1] = m.muted(duration(total) + " recorded")
	rowWidth := max(width, calendarRowWidth)
	durationWidth, durationHeader := 8, "Duration"
	if rowWidth < 38 {
		durationWidth, durationHeader = 6, "Dur."
	}
	remaining := rowWidth - 16 - durationWidth // Selection marker, times, and column gaps.
	projectWidth := max(7, remaining*45/100)
	widths := []int{5, 5, durationWidth, projectWidth, remaining - projectWidth}
	offset := min(m.calendarX, max(0, rowWidth-width))
	formatRow := func(values []string) string {
		cells := make([]string, len(values))
		for i, value := range values {
			value = ansi.Truncate(value, widths[i], "…")
			cells[i] = value + strings.Repeat(" ", max(0, widths[i]-ansi.StringWidth(value)))
		}
		return ansi.Cut(strings.Join(cells, " "), offset, offset+width-2)
	}
	lines[2] = m.muted("  " + formatRow([]string{"Start", "End", durationHeader, "Project", "Comment"}))
	if len(entries) == 0 {
		lines[3] = "No entries."
		hint := "Enter uses your defaults."
		if m.calendarPane == calendarEntriesPane {
			hint = "Press a to add an entry."
		}
		copy(lines[4:], strings.Split(ansi.Wrap(hint, width, ""), "\n"))
		return strings.Join(lines, "\n")
	}
	limit := max(1, height-4) // Three header rows and the entry counter.
	start := max(0, m.selection-limit+1)
	for i := start; i < min(len(entries), start+limit); i++ {
		e := entries[i]
		prefix := "  "
		if i == m.selection {
			prefix = "> "
		}
		line := prefix + formatRow([]string{
			e.Start, e.End, duration(e.Minutes()), m.projectName(e.ProjectID), e.Comment,
		})
		switch {
		case i == m.selection && m.calendarPane == calendarEntriesPane:
			line += strings.Repeat(" ", max(0, width-ansi.StringWidth(line)))
			line = m.highlight(line)
		case i == m.selection:
			line = m.accent(line)
		}
		lines[3+i-start] = line
	}
	lines[height-1] = m.muted(fmt.Sprintf("Entry %d/%d", m.selection+1, len(entries)))
	if rowWidth > width {
		lines[height-1] += m.muted(" ↔")
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "…")
	}
	return strings.Join(lines, "\n")
}

func (m Model) catalogView() string {
	var labels []string
	title := "Shared customers"
	header := "  ID    Name"
	if m.page == customers {
		for _, c := range m.data.customers {
			labels = append(labels, fmt.Sprintf("%-4s  %s", c.ReferenceID, c.Name))
		}
	} else {
		title = "Shared projects"
		nameWidth := (m.contentWidth() - 10) * 55 / 100
		contactWidth := m.contentWidth() - 10 - nameWidth
		cell := func(value string, width int) string {
			value = ansi.Truncate(value, width, "…")
			return value + strings.Repeat(" ", max(0, width-ansi.StringWidth(value)))
		}
		header = "  ID    " + cell("Name", nameWidth) + "  " + cell("Contact", contactWidth)
		for _, p := range m.data.projects {
			labels = append(labels, fmt.Sprintf(
				"%-4s  %s  %s",
				p.ReferenceID,
				cell(p.Label(), nameWidth),
				cell(p.Contact, contactWidth),
			))
		}
	}
	if len(labels) == 0 {
		return m.accent(title) + "\n\nNo records yet. Press a to add one."
	}
	var b strings.Builder
	fmt.Fprintf(
		&b,
		"%s  %d records\n\n%s\n",
		m.accent(title),
		len(labels),
		m.muted(header),
	)
	limit := max(1, m.contentHeight()-6)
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
