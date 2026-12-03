package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"timme/internal/domain"
)

func (m *Model) openForm(kind formKind, entry domain.Entry) {
	if kind == entryForm && len(m.data.projects) == 0 {
		m.notice = "Add a customer and a project first. Use the Customers and Projects views."
		return
	}
	if kind == projectForm && len(m.data.customers) == 0 {
		m.notice = "Add a customer first. Press c for Customers."
		return
	}
	f := form{kind: kind, entry: entry}
	var values []string
	switch kind {
	case customerForm:
		id, err := domain.NewReferenceID()
		if err != nil {
			m.showError(err)
			return
		}
		f.labels = []string{"Name", "ID"}
		values = []string{"", id}
	case projectForm:
		id, err := domain.NewReferenceID()
		if err != nil {
			m.showError(err)
			return
		}
		f.labels = []string{"Customer", "Name", "ID", "Contact"}
		values = []string{"", "", id, ""}
	case profileForm:
		f.labels = []string{"User ID", "Interval"}
		values = []string{m.data.profile.ID, ""}
		for i, minutes := range domain.TimeIntervals() {
			if minutes == m.data.profile.TimeInterval {
				f.choice = i
			}
		}
	case entryForm, defaultsForm:
		d := m.data.defaults
		if kind == entryForm {
			if entry.ID == 0 {
				entry = m.newEntry(m.date.Format("2006-01-02"))
			}
			f.entry = entry
			d = domain.Defaults{ProjectID: entry.ProjectID, Start: entry.Start, End: entry.End, Comment: entry.Comment}
		}
		f.labels = []string{"Project", "Start", "End", "Comment"}
		values = []string{"", d.Start, d.End, d.Comment}
		if kind == defaultsForm {
			for i, p := range m.data.projects {
				if p.ID == d.ProjectID {
					f.choice = i + 1
				}
			}
		} else {
			for i, p := range m.data.projects {
				if p.ID == d.ProjectID {
					f.choice = i
				}
			}
		}
	}
	for i, v := range values {
		input := textinput.New()
		// SSH users must not read the server's desktop clipboard.
		input.KeyMap.Paste.SetEnabled(false)
		input.Prompt = ""
		input.CharLimit = 120
		input.Width = m.formInputWidth(f.labels[i])
		input.TextStyle = m.renderer.NewStyle()
		if f.labels[i] == "ID" || f.labels[i] == "User ID" {
			input.CharLimit = 4
		}
		if f.labels[i] == "Comment" {
			input.CharLimit = 1000
		}
		if f.labels[i] == "Start" || f.labels[i] == "End" {
			input.CharLimit = 5
		}
		input.SetValue(v)
		f.inputs = append(f.inputs, input)
	}
	// Entry and defaults forms start on Save so unchanged defaults need one key.
	f.focus = len(f.inputs)
	if kind == customerForm || kind == profileForm {
		f.focus = 0
		f.inputs[0].Focus()
	}
	if kind == projectForm {
		f.focus = 1
		f.inputs[1].Focus()
	}
	if kind == entryForm && entry.ID == 0 && f.entry.End <= f.entry.Start {
		f.focus = 2
		f.inputs[2].Focus()
		m.notice = "The suggested start reaches the default end. Set a later end time."
	}
	m.form = f
}

func (m *Model) openCustomer(c domain.Customer) {
	m.openForm(customerForm, domain.Entry{})
	m.form.customer = c
	m.form.inputs[0].SetValue(c.Name)
	m.form.inputs[1].SetValue(c.ReferenceID)
}

func (m *Model) openProject(p domain.Project) {
	m.openForm(projectForm, domain.Entry{})
	if m.form.kind != projectForm {
		return
	}
	m.form.project = p
	m.form.inputs[1].SetValue(p.Name)
	m.form.inputs[2].SetValue(p.ReferenceID)
	m.form.inputs[3].SetValue(p.Contact)
	for i, customer := range m.data.customers {
		if customer.ID == p.CustomerID {
			m.form.choice = i
			break
		}
	}
}

func (m *Model) closeForm() {
	if m.page == settings && (m.form.kind == defaultsForm || m.form.kind == profileForm) {
		m.screen = settingsMenuScreen
	}
	m.form, m.notice = form{}, ""
}

func (m Model) formInputWidth(label string) int {
	switch label {
	case "ID", "User ID":
		return 6
	case "Start", "End":
		return 8
	default:
		return max(5, min(70, m.contentWidth()-13))
	}
}

func (m *Model) resizeInputs() {
	for i, label := range m.form.labels {
		m.form.inputs[i].Width = m.formInputWidth(label)
		m.form.inputs[i].SetCursor(m.form.inputs[i].Position())
	}
	m.table.editor.input.Width = max(5, m.contentWidth()-12)
	m.table.editor.input.SetCursor(m.table.editor.input.Position())
	if m.navigator.isActive {
		m.navigator.input.Width = m.navigatorInputWidth()
		m.navigator.input.SetCursor(m.navigator.input.Position())
	}
}

func (m Model) updateForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	f := &m.form
	if f.isReplacingTime {
		f.isReplacingTime = false
		if msg.Type == tea.KeyRunes && !msg.Alt {
			f.inputs[f.focus].SetValue("")
		}
	}
	if f.choiceSelected() {
		if !f.isChoosing && key == "enter" {
			f.isChoosing, f.previousChoice = true, f.choice
			return m, nil
		}
		if f.isChoosing {
			count := len(domain.TimeIntervals())
			if f.hasProjectChoice() {
				count = len(m.projectChoices(f.kind == defaultsForm))
			}
			switch key {
			case "up":
				f.choice = max(0, f.choice-1)
			case "down":
				f.choice = min(count-1, f.choice+1)
			case "enter":
				f.isChoosing = false
			case "esc":
				f.choice, f.isChoosing = f.previousChoice, false
			case "tab", "shift+tab", "ctrl+n", "ctrl+p":
				f.isChoosing = false
			default:
				return m, nil
			}
			if key != "tab" && key != "shift+tab" && key != "ctrl+n" && key != "ctrl+p" {
				return m, nil
			}
		}
		if key == "left" || key == "right" || key == " " {
			return m, nil
		}
	}
	switch key {
	case "esc":
		m.closeForm()
		return m, nil
	case "enter":
		if f.isTimeField(f.focus) && m.data.profile.TimeInterval == 0 {
			f.isReplacingTime = true
			return m, nil
		}
		if f.focus == len(f.inputs)+1 {
			m.closeForm()
			return m, nil
		}
		m.isBusy = true
		return m, m.submit()
	case "tab", "shift+tab", "down", "up", "ctrl+n", "ctrl+p":
		for i := range f.inputs {
			f.inputs[i].Blur()
		}
		delta := 1
		if key == "shift+tab" || key == "up" || key == "ctrl+p" {
			delta = -1
		}
		f.focus = (f.focus + delta + len(f.inputs) + 2) % (len(f.inputs) + 2)
		isCustomerChoice := f.focus == 0 && f.kind == projectForm
		isTimeChoice := f.isTimeField(f.focus) && m.data.profile.TimeInterval > 0
		if f.focus < len(f.inputs) && !f.choiceSelected() && !isCustomerChoice && !isTimeChoice {
			return m, f.inputs[f.focus].Focus()
		}
		return m, nil
	}
	if f.choiceSelected() {
		return m, nil
	}
	if f.isTimeField(f.focus) && m.data.profile.TimeInterval > 0 {
		f.inputs[f.focus].SetValue(m.adjustTime(f.inputs[f.focus].Value(), key))
		return m, nil
	}
	if f.focus == 0 && f.kind == projectForm {
		count := len(m.data.customers)
		switch key {
		case "left":
			f.choice = (f.choice + count - 1) % count
		case "right", " ":
			f.choice = (f.choice + 1) % count
		}
		return m, nil
	}
	if f.focus < len(f.inputs) {
		var cmd tea.Cmd
		f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) submit() tea.Cmd {
	f := m.form
	switch f.kind {
	case customerForm:
		c := f.customer
		c.Name = f.inputs[0].Value()
		c.ReferenceID = f.inputs[1].Value()
		return m.write(func(ctx context.Context) error {
			if c.ID != 0 {
				return m.service.UpdateCustomer(ctx, c)
			}
			return m.service.AddCustomer(ctx, c.Name, c.ReferenceID)
		})
	case projectForm:
		p := f.project
		p.CustomerID = m.data.customers[f.choice].ID
		p.Name = f.inputs[1].Value()
		p.ReferenceID = f.inputs[2].Value()
		p.Contact = f.inputs[3].Value()
		return m.write(func(ctx context.Context) error {
			if p.ID != 0 {
				return m.service.UpdateProject(ctx, p)
			}
			return m.service.AddProject(ctx, p)
		})
	case entryForm:
		e := f.entry
		e.ProjectID = m.data.projects[f.choice].ID
		e.Start, e.End, e.Comment = f.inputs[1].Value(), f.inputs[2].Value(), f.inputs[3].Value()
		return m.write(func(ctx context.Context) error { return m.service.SaveEntry(ctx, e) })
	case defaultsForm:
		d := domain.Defaults{Start: f.inputs[1].Value(), End: f.inputs[2].Value(), Comment: f.inputs[3].Value()}
		if f.choice > 0 {
			d.ProjectID = m.data.projects[f.choice-1].ID
		}
		return m.write(func(ctx context.Context) error { return m.service.SaveDefaults(ctx, d) })
	case profileForm:
		p := domain.UserProfile{ID: f.inputs[0].Value(), TimeInterval: domain.TimeIntervals()[f.choice]}
		return m.write(func(ctx context.Context) error { return m.service.SaveProfile(ctx, p) })
	}
	return nil
}

func (m Model) formView() string {
	f := m.form
	title := ""
	switch f.kind {
	case customerForm:
		title = "Add a shared customer"
		if f.customer.ID != 0 {
			title = "Edit a shared customer"
		}
	case projectForm:
		title = "Add a shared project"
		if f.project.ID != 0 {
			title = "Edit a shared project"
		}
	case defaultsForm:
		title = "Your entry defaults"
	case profileForm:
		title = "Your user settings"
	case entryForm:
		title = "New entry for " + f.entry.Date
		if f.entry.ID > 0 {
			title = "Edit entry for " + f.entry.Date
		}
	}
	var b strings.Builder
	b.WriteString(m.accent(title) + "\n\n")
	if f.kind == profileForm {
		b.WriteString("SSH user  " + m.user + "\n\n")
	}
	for i, label := range f.labels {
		var value string
		switch {
		case i == 0 && f.kind == projectForm:
			value = "< " + m.data.customers[f.choice].Name + " >"
		case i == 0 && f.hasProjectChoice():
			value = m.projectValue(f.choice, f.kind == defaultsForm)
			if f.isChoosing {
				value = m.projectSelector(f.choice, f.kind == defaultsForm)
			}
		case i == 1 && f.kind == profileForm:
			value = intervalLabel(domain.TimeIntervals()[f.choice]) + " ▾"
			if f.isChoosing {
				value = m.choiceSelector(intervalChoices(), f.choice)
			}
		case f.isTimeField(i) && m.data.profile.TimeInterval > 0:
			value = "< " + f.inputs[i].Value() + " >"
		case f.focus == i && f.isReplacingTime:
			value = m.renderer.NewStyle().Reverse(true).Render(f.inputs[i].Value())
		default:
			value = f.inputs[i].View()
		}
		value = strings.ReplaceAll(value, "\n", "\n            ")
		prefix := "  "
		if f.focus == i {
			prefix = "> "
		}
		fmt.Fprintf(&b, "%s%-9s %s\n", prefix, label, value)
	}
	b.WriteByte('\n')
	b.WriteString(m.buttons(
		m.button("Save", f.focus == len(f.inputs), false),
		m.button("Cancel", f.focus == len(f.inputs)+1, false),
	))
	return b.String()
}
