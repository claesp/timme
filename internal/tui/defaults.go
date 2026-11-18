package tui

import "timme/internal/domain"

// newEntry uses the latest recorded end time on the chosen day, across projects.
// The configured end time stays unchanged so that the user controls the interval.
func (m Model) newEntry(date string) domain.Entry {
	d := m.data.defaults
	projectID := d.ProjectID
	if projectID == 0 && len(m.data.projects) > 0 {
		projectID = m.data.projects[0].ID
	}
	e := domain.Entry{Date: date, ProjectID: projectID, Start: d.Start, End: d.End, Comment: d.Comment}
	latest := ""
	for _, existing := range m.data.entries {
		if existing.Date == date && existing.End > latest {
			latest = existing.End
		}
	}
	if latest != "" {
		e.Start = latest
	}
	return e
}
