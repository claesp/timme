package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"timme/internal/domain"
)

func TestProjectSelectorRowsAndNavigation(t *testing.T) {
	t.Parallel()
	for _, count := range []int{1, 2, 3, 7} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			m, repo := newModel(t)
			repo.projects = nil
			for i := range count {
				repo.projects = append(repo.projects, domain.Project{ID: int64(i + 1), CustomerID: 1, Name: fmt.Sprintf("Project %d", i+1), ReferenceID: fmt.Sprintf("P%03d", i+1)})
			}
			m.data.projects = repo.projects
			m.openForm(entryForm, domain.Entry{})
			// Shift+Tab wraps from Save to Comment, then End, Start, and Project.
			for range 4 {
				m, _ = press(m, "shift+tab")
			}
			if m.form.focus != 0 {
				t.Fatal("Tab traversal must reach Project")
			}
			for range count {
				m, _ = press(m, "down")
			}
			if m.form.choice != count-1 || m.form.focus != 0 {
				t.Fatal("Down must select projects without leaving the field")
			}
			list := ansi.Strip(m.projectSelector(m.form.choice, false, true))
			if len(strings.Split(list, "\n")) != min(3, count) || !strings.Contains(list, fmt.Sprintf("> P%03d", count)) {
				t.Fatalf("visible choices: %q", list)
			}
			m, _ = press(m, "right")
			if m.form.choice != count-1 {
				t.Fatal("Right must not change the project")
			}
			m, _ = press(m, "tab")
			if m.form.focus != 1 {
				t.Fatal("Tab must leave the project list for Start")
			}
		})
	}
}

func TestDefaultsSelectorAllowsNoneWithoutProjects(t *testing.T) {
	t.Parallel()
	m, _ := newModel(t)
	m.data.projects = nil
	m.openForm(defaultsForm, domain.Entry{})
	if m.form.kind != defaultsForm || ansi.Strip(m.projectSelector(0, true, false)) != "> None" {
		t.Fatal("defaults must offer None without requiring a project")
	}
}
