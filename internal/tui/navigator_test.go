package tui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

func TestMatchingMenuOptions(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		input string
		want  []menuMatch
	}{
		{input: "", want: []menuMatch{
			{path: "1", label: "Calendar"}, {path: "2", label: "Entries"},
			{path: "3", label: "Customers"}, {path: "4", label: "Projects"},
			{path: "5", label: "Settings", hasSubmenu: true}, {path: "6", label: "Reports", hasSubmenu: true},
		}},
		{input: "5", want: []menuMatch{{path: "5", label: "Settings", hasSubmenu: true}}},
		{input: "5.", want: []menuMatch{
			{path: "5.1", label: "Entry defaults"}, {path: "5.2", label: "User"},
		}},
		{input: " 5.2 ", want: []menuMatch{{path: "5.2", label: "User"}}},
		{input: "6.", want: []menuMatch{
			{path: "6.1", label: "Year"}, {path: "6.2", label: "Month"},
			{path: "6.3", label: "Day"}, {path: "6.4", label: "Project"},
			{path: "6.5", label: "Customer"},
		}},
		{input: "6.3", want: []menuMatch{{path: "6.3", label: "Day"}}},
	} {
		t.Run(test.input, func(t *testing.T) {
			if got := matchingMenuOptions(test.input); !slices.Equal(got, test.want) {
				t.Fatalf("input %q: matches=%v, want=%v", test.input, got, test.want)
			}
		})
	}
	for _, input := range []string{
		"0", "7", "7.", "05.", ".", "5..", "5.x", "5.3", "6.6", "1.", "1.1", "5.1.", "5 .", "5\t.",
		strings.Repeat("9", 64),
	} {
		if got := matchingMenuOptions(input); len(got) != 0 {
			t.Errorf("invalid input %q must have no matches, got %v", input, got)
		}
	}
}

func TestNavigatorMatchesUpdateWhileTyping(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m, _ = press(m, "f6")
	view := ansi.Strip(m.navigatorView())
	if !strings.Contains(view, "[1]  Calendar") || !strings.Contains(view, "[6]  Reports") {
		t.Fatal("an empty navigator must show Workspace choices")
	}
	m, _ = press(m, "5.")
	view = ansi.Strip(m.navigatorView())
	if !strings.Contains(view, "[5.1]  Entry defaults") || !strings.Contains(view, "[5.2]  User") {
		t.Fatal("typing 5. must show Settings choices before Enter")
	}
	if strings.Contains(view, "[1]  Calendar") || m.screen != workspaceScreen || m.isBusy {
		t.Fatal("matches must use the typed path without navigating")
	}
	m, _ = press(m, "2")
	view = ansi.Strip(m.navigatorView())
	if strings.Contains(view, "[5.1]") || !strings.Contains(view, "[5.2]  User") {
		t.Fatal("a longer path must narrow the choices")
	}
	m, _ = press(m, "backspace")
	if !strings.Contains(ansi.Strip(m.navigatorView()), "[5.1]  Entry defaults") {
		t.Fatal("removing a digit must restore matching choices")
	}
	m, _ = press(m, "3")
	if !strings.Contains(ansi.Strip(m.navigatorView()), "No matching menu options.") || m.navigator.error != "" {
		t.Fatal("an unmatched path must show a message before submission")
	}
	m, _ = press(m, "enter")
	if !strings.Contains(m.navigator.error, "Settings has no option 3") || m.screen != workspaceScreen {
		t.Fatal("Enter must retain the navigator and report the invalid path")
	}
}

func TestNavigatorMatchesFitTerminal(t *testing.T) {
	t.Parallel()
	for _, size := range []tea.WindowSizeMsg{
		{Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 160, Height: 50},
	} {
		for _, path := range []string{"", "5.", "6.", "5.1.1"} {
			m, _ := newWorkspace(t)
			updated, _ := m.Update(size)
			m = updated.(Model)
			m, _ = press(m, "f6")
			m, _ = press(m, path)
			if path == "5.1.1" {
				m, _ = press(m, "enter")
			}
			panel := ansi.Strip(m.navigatorView())
			lines := strings.Split(ansi.Strip(m.View()), "\n")
			if len(lines) != size.Height || lipgloss.Height(panel)+1 > m.contentHeight()+2 {
				t.Fatalf("navigator must fit above the footer at %dx%d", size.Width, size.Height)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > size.Width {
					t.Fatalf("navigator exceeds terminal width: %q", line)
				}
			}
			for _, match := range matchingMenuOptions(path) {
				label := "[" + match.path + "]  " + match.label
				if !strings.Contains(panel, label) || !strings.Contains(strings.Join(lines, "\n"), label) {
					t.Fatalf("matching option %q must remain visible", label)
				}
			}
		}
	}
}

func TestNavigatorOpensTheSelectedMatch(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		keys   []string
		path   string
		label  string
		page   page
		screen screen
		form   formKind
		group  domain.ReportGroup
	}{
		{name: "empty field", path: "1", label: "Calendar", page: calendar, screen: contentScreen},
		{
			name: "next Workspace item", keys: []string{"down"},
			path: "2", label: "Entries", page: entries, screen: contentScreen,
		},
		{
			name: "first Workspace item", keys: []string{"up"},
			path: "1", label: "Calendar", page: calendar, screen: contentScreen,
		},
		{
			name: "last Workspace item", keys: []string{"down", "down", "down", "down", "down", "down"},
			path: "6", label: "Reports", page: reports, screen: reportsMenuScreen,
		},
		{
			name: "Settings menu", keys: []string{"5"},
			path: "5", label: "Settings", page: settings, screen: settingsMenuScreen,
		},
		{
			name: "first Settings choice", keys: []string{"5.", "down", "up", "up"},
			path: "5.1", label: "Entry defaults", page: settings, screen: contentScreen, form: defaultsForm,
		},
		{
			name: "last Settings choice", keys: []string{"5.", "down", "down"},
			path: "5.2", label: "User", page: settings, screen: contentScreen, form: profileForm,
		},
		{
			name: "Day report", keys: []string{"6.", "down", "down"},
			path: "6.3", label: "Day", page: reports, screen: contentScreen, group: domain.DayReport,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, _ := newWorkspace(t)
			m, _ = press(m, "f6")
			for _, key := range test.keys {
				before := m.navigator.input.Value()
				m, _ = press(m, key)
				if (key == "up" || key == "down") && m.navigator.input.Value() != before {
					t.Fatal("selecting a match must preserve the typed path")
				}
			}
			selected := "> [" + test.path + "]  " + test.label
			if !strings.Contains(ansi.Strip(m.navigatorView()), selected) || m.screen != workspaceScreen || m.isBusy {
				t.Fatalf("expected highlighted choice %q before navigation", selected)
			}
			m, cmd := press(m, "enter")
			m = finish(t, m, cmd)
			if m.navigator.isActive || m.page != test.page || m.screen != test.screen || m.form.kind != test.form {
				t.Fatalf("selected path %s: page=%d, screen=%d, form=%d", test.path, m.page, m.screen, m.form.kind)
			}
			if test.page == reports && m.report.group != test.group {
				t.Fatal("Enter must open the selected report")
			}
		})
	}
}

func TestNavigatorCompletesSelectedPaths(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		keys []string
		path string
	}{
		{name: "Workspace leaf", keys: []string{"tab"}, path: "1"},
		{name: "Workspace submenu", keys: []string{"down", "down", "down", "down", "tab"}, path: "5."},
		{name: "typed submenu", keys: []string{"5", "tab"}, path: "5."},
		{name: "Settings leaf", keys: []string{"5.", "down", "tab"}, path: "5.2"},
		{name: "repeated leaf completion", keys: []string{"5.", "down", "tab", "tab"}, path: "5.2"},
		{name: "Reports submenu", keys: []string{"6", "tab"}, path: "6."},
		{name: "report leaf", keys: []string{"6", "tab", "down", "down", "tab"}, path: "6.3"},
		{name: "no matches", keys: []string{"5.3", "up", "down", "tab"}, path: "5.3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m, _ := newWorkspace(t)
			m, _ = press(m, "f6")
			for _, key := range test.keys {
				m, _ = press(m, key)
			}
			if m.navigator.input.Value() != test.path || m.navigator.input.Position() != len(test.path) {
				t.Fatalf("Tab must complete %q with the cursor at the end, got %q", test.path, m.navigator.input.Value())
			}
			if m.navigator.selection != 0 || !m.navigator.input.Focused() || m.isBusy || m.screen != workspaceScreen {
				t.Fatal("completion must select the first new match and retain field focus without navigation")
			}
			if strings.HasSuffix(test.path, ".") && !strings.Contains(ansi.Strip(m.navigatorView()), "["+test.path+"1]") {
				t.Fatal("completing a submenu must show its children")
			}
		})
	}
}

func TestNavigatorTypingResetsSelection(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m, _ = press(m, "f6")
	m, _ = press(m, "6.")
	for range 4 {
		m, _ = press(m, "down")
	}
	m, _ = press(m, "3")
	if !strings.Contains(ansi.Strip(m.navigatorView()), "> [6.3]  Day") {
		t.Fatal("narrowing matches must select the first remaining match")
	}
	m, _ = press(m, "backspace")
	if !strings.Contains(ansi.Strip(m.navigatorView()), "> [6.1]  Year") {
		t.Fatal("expanding matches must select the first match")
	}
	m, _ = press(m, "ctrl+u")
	if !strings.Contains(ansi.Strip(m.navigatorView()), "> [1]  Calendar") {
		t.Fatal("clearing the field must reset selection to Calendar")
	}
}

func jump(t *testing.T, m Model, path string) Model {
	t.Helper()
	m, _ = press(m, "f6")
	if !m.navigator.isActive {
		t.Fatal("F6 must open the quick navigator")
	}
	m, _ = press(m, path)
	m, cmd := press(m, "enter")
	return finish(t, m, cmd)
}

func TestNavigatorResolvesWorkspacePaths(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		path   string
		page   page
		screen screen
		form   formKind
		group  domain.ReportGroup
	}{
		{path: "1", page: calendar, screen: contentScreen},
		{path: "2", page: entries, screen: contentScreen},
		{path: "3", page: customers, screen: contentScreen},
		{path: "4", page: projects, screen: contentScreen},
		{path: "5", page: settings, screen: settingsMenuScreen},
		{path: "5.1", page: settings, screen: contentScreen, form: defaultsForm},
		{path: "5.2", page: settings, screen: contentScreen, form: profileForm},
		{path: " 5.1 ", page: settings, screen: contentScreen, form: defaultsForm},
		{path: "6", page: reports, screen: reportsMenuScreen},
		{path: "6.1", page: reports, screen: contentScreen, group: domain.YearReport},
		{path: "6.2", page: reports, screen: contentScreen, group: domain.MonthReport},
		{path: "6.3", page: reports, screen: contentScreen, group: domain.DayReport},
		{path: "6.4", page: reports, screen: contentScreen, group: domain.ProjectReport},
		{path: "6.5", page: reports, screen: contentScreen, group: domain.CustomerReport},
	} {
		t.Run(test.path, func(t *testing.T) {
			m, _ := openSettings(t)
			m = jump(t, m, test.path)
			if m.navigator.isActive || m.page != test.page || m.screen != test.screen || m.form.kind != test.form {
				t.Fatalf("path %q: page=%d, screen=%d, form=%d", test.path, m.page, m.screen, m.form.kind)
			}
			if test.page == reports && m.report.group != test.group {
				t.Fatal("the path must select the matching report")
			}
			if test.form != noForm {
				m, _ = press(m, "esc")
				if m.screen != settingsMenuScreen {
					t.Fatal("jumped Settings forms must return to the Settings menu")
				}
			}
		})
	}
}

func TestNavigatorRejectsInvalidPathsWithoutNavigating(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ path, message string }{
		{path: "0", message: "positive menu numbers"},
		{path: "-1", message: "positive menu numbers"},
		{path: "05.1", message: "positive menu numbers"},
		{path: "5..1", message: "positive menu numbers"},
		{path: "5.x", message: "positive menu numbers"},
		{path: "7", message: "Workspace has no option 7"},
		{path: "5.3", message: "Settings has no option 3"},
		{path: "6.6", message: "Reports has no option 6"},
		{path: "1.1", message: "Calendar) has no submenu"},
		{path: "5.1.1", message: "Entry defaults) has no submenu"},
		{path: "6.2.1", message: "Month) has no submenu"},
		{path: strings.Repeat("9", 64), message: "positive menu numbers"},
	} {
		t.Run(test.path, func(t *testing.T) {
			m, _ := newModel(t)
			date, cursor := m.date, m.menuCursor
			m = jump(t, m, test.path)
			if !m.navigator.isActive || !strings.Contains(m.navigator.error, test.message) {
				t.Fatalf("path %q: error=%q", test.path, m.navigator.error)
			}
			if m.page != calendar || m.screen != contentScreen || m.date != date || m.menuCursor != cursor || m.isBusy {
				t.Fatal("an invalid path must not partially navigate")
			}
			m, _ = press(m, "ctrl+u")
			m, _ = press(m, "2")
			if m.navigator.error != "" {
				t.Fatal("editing the path must clear its previous error")
			}
			m, cmd := press(m, "enter")
			m = finish(t, m, cmd)
			if m.navigator.isActive || m.page != entries {
				t.Fatal("a corrected path must navigate")
			}
		})
	}
}

func TestNavigatorPreservesAndResumesFormInput(t *testing.T) {
	t.Parallel()
	m, repo := newModel(t)
	m, _ = press(m, "enter")
	m, _ = press(m, "shift+tab")
	m, _ = press(m, "ctrl+u")
	m, _ = press(m, "Keep this")
	m = jump(t, m, "5.1")
	if !strings.Contains(m.navigator.error, "Save or cancel") || m.form.inputs[3].Value() != "Keep this" || len(repo.entries) != 0 {
		t.Fatal("quick navigation must preserve unsaved form data")
	}
	if m.navigator.input.KeyMap.Paste.Enabled() {
		t.Fatal("the navigator must not read the server clipboard")
	}
	m, _ = press(m, "esc")
	if m.navigator.isActive || !m.form.inputs[3].Focused() || m.form.kind != entryForm {
		t.Fatal("Esc must close only the navigator and restore field focus")
	}
	m, _ = press(m, "!")
	if m.form.inputs[3].Value() != "Keep this!" {
		t.Fatal("typing must resume in the original field")
	}
}

func TestNavigatorPreservesTableEditorAndDraft(t *testing.T) {
	t.Parallel()
	m, _ := openTable(t)
	m, _ = press(m, "a")
	m.table.column = commentColumn
	m = replaceCell(t, m, "Keep cell")
	m = jump(t, m, "3")
	if !strings.Contains(m.navigator.error, "Save or cancel") || !m.table.editor.isActive || m.table.draft == nil {
		t.Fatal("the navigator must retain the table editor and draft")
	}
	m, _ = press(m, "f6")
	m, _ = press(m, "!")
	if m.navigator.isActive || m.table.editor.input.Value() != "Keep cell!" {
		t.Fatal("F6 must close the navigator and resume the editor")
	}
	m, _ = press(m, "esc")
	m = jump(t, m, "1")
	if !m.navigator.isActive || m.navigator.error == "" || m.table.draft == nil {
		t.Fatal("a draft outside cell editing must also block quick navigation")
	}
}

func TestNavigatorDoesNotCoverConfirmation(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.confirmDeletion(domain.Entry{ID: 1}, false)
	m, _ = press(m, "f6")
	if m.navigator.isActive || !m.isDeleting {
		t.Fatal("F6 must not bypass or obscure a confirmation dialog")
	}
}

func TestNavigatorResizesAtTheTopCenter(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m, _ = press(m, "f6")
	m, _ = press(m, "5.1.1")
	m, _ = press(m, "enter")
	for _, size := range []tea.WindowSizeMsg{
		{Width: 60, Height: 20}, {Width: 80, Height: 24}, {Width: 160, Height: 50},
	} {
		updated, _ := m.Update(size)
		m = updated.(Model)
		lines := strings.Split(ansi.Strip(m.View()), "\n")
		if len(lines) != size.Height || m.navigator.input.Value() != "5.1.1" {
			t.Fatal("resizing must preserve the navigator value and screen height")
		}
		width := lipgloss.Width(m.navigatorView())
		corner := strings.Index(lines[1], "╭")
		if corner < 0 {
			t.Fatal("the navigator panel is missing")
		}
		left := ansi.StringWidth(lines[1][:corner])
		if width != m.navigatorWidth() || left != (size.Width-width)/2 {
			t.Fatalf("navigator width=%d, left=%d, expected left=%d", width, left, (size.Width-width)/2)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > size.Width {
				t.Fatalf("navigator exceeds terminal width: %q", line)
			}
		}
	}
}

func TestNavigatorLongInputFitsOneRow(t *testing.T) {
	t.Parallel()
	m, _ := newWorkspace(t)
	m, _ = press(m, "f6")
	m, _ = press(m, strings.Repeat("9", 64))
	if ansi.StringWidth(m.navigator.input.View()) > m.navigatorWidth()-4 {
		t.Fatal("the prompt and input cursor must fit on one row")
	}
	m, _ = press(m, "enter")
	if !strings.Contains(m.navigator.error, "positive menu numbers") {
		t.Fatal("a number larger than the integer range must produce an error")
	}
}
