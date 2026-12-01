package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"timme/internal/domain"
)

type ExportOptions struct {
	Period   string
	Project  string
	Customer string
}

// Export selects the authenticated user's entries and resolves shared catalog filters.
func (s *Service) Export(ctx context.Context, options ExportOptions) (domain.Export, error) {
	result := domain.Export{Username: s.user, Period: options.Period, Rows: []domain.ExportRow{}}
	from, until, err := exportPeriod(options.Period)
	if err != nil {
		return result, err
	}
	if options.Project != "" && options.Customer != "" {
		return result, domain.Invalid("project and customer filters are mutually exclusive")
	}
	projects, err := s.repo.Projects(ctx)
	if err != nil {
		return result, err
	}
	customers, err := s.repo.Customers(ctx)
	if err != nil {
		return result, err
	}
	var projectID, customerID int64
	if options.Project != "" {
		projectID, err = resolveProject(projects, options.Project)
		if err != nil {
			return result, err
		}
	}
	if options.Customer != "" {
		customerID, err = resolveCustomer(customers, options.Customer)
		if err != nil {
			return result, err
		}
	}
	byProject := make(map[int64]domain.Project, len(projects))
	byCustomer := make(map[int64]domain.Customer, len(customers))
	for _, p := range projects {
		byProject[p.ID] = p
		if p.ID == projectID {
			result.Filter = "PROJECT " + p.ReferenceID + " / " + p.Label()
		}
	}
	for _, c := range customers {
		byCustomer[c.ID] = c
		if c.ID == customerID {
			result.Filter = "CUSTOMER " + c.ReferenceID + " / " + c.Name
		}
	}
	profile, err := s.repo.Profile(ctx, s.user)
	if err != nil {
		return result, err
	}
	result.UserID = profile.ID
	entries, err := s.repo.Entries(ctx, s.user, from, until)
	if err != nil {
		return result, err
	}
	for _, e := range entries {
		p, ok := byProject[e.ProjectID]
		if !ok {
			return result, domain.ErrConflict
		}
		c, ok := byCustomer[p.CustomerID]
		if !ok {
			return result, domain.ErrConflict
		}
		if (projectID != 0 && p.ID != projectID) || (customerID != 0 && c.ID != customerID) {
			continue
		}
		row := domain.ExportRow{
			Date: e.Date, Start: e.Start, End: e.End, Minutes: e.Minutes(),
			CustomerID: c.ReferenceID, Customer: c.Name,
			ProjectID: p.ReferenceID, Project: p.Name, Comment: e.Comment,
		}
		result.Rows = append(result.Rows, row)
		result.Minutes += row.Minutes
	}
	return result, nil
}

func exportPeriod(value string) (string, string, error) {
	layout := ""
	switch len(value) {
	case 4:
		layout = "2006"
	case 7:
		layout = "2006-01"
	case 10:
		layout = "2006-01-02"
	default:
		return "", "", domain.Invalid("period must use YYYY, YYYY-MM, or YYYY-MM-DD")
	}
	first, err := time.Parse(layout, value)
	if err != nil || first.Year() < 1 || first.Year() > 9999 || first.Format(layout) != value {
		return "", "", domain.Invalid("period must use a valid year, month, or date")
	}
	until := first.AddDate(0, 0, 1)
	switch layout {
	case "2006":
		until = first.AddDate(1, 0, 0)
	case "2006-01":
		until = first.AddDate(0, 1, 0)
	}
	return first.Format("2006-01-02"), dateBoundary(until), nil
}

type catalogChoice struct {
	id        int64
	name      string
	reference string
}

func resolveProject(projects []domain.Project, value string) (int64, error) {
	choices := make([]catalogChoice, 0, len(projects))
	for _, p := range projects {
		choices = append(choices, catalogChoice{id: p.ID, name: p.Name, reference: p.ReferenceID})
	}
	return resolveCatalog(choices, value, "project")
}

func resolveCustomer(customers []domain.Customer, value string) (int64, error) {
	choices := make([]catalogChoice, 0, len(customers))
	for _, c := range customers {
		choices = append(choices, catalogChoice{id: c.ID, name: c.Name, reference: c.ReferenceID})
	}
	return resolveCatalog(choices, value, "customer")
}

func resolveCatalog(choices []catalogChoice, value, kind string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, domain.Invalid(kind + " must be a name or ID")
	}
	for _, choice := range choices {
		if strings.EqualFold(value, choice.reference) {
			return choice.id, nil
		}
	}
	for _, exact := range []bool{true, false} {
		var found int64
		for _, choice := range choices {
			matches := choice.name == value
			if !exact {
				matches = strings.EqualFold(choice.name, value)
			}
			if !matches {
				continue
			}
			if found != 0 {
				return 0, domain.Invalid(kind + " name is ambiguous. Use its ID")
			}
			found = choice.id
		}
		if found != 0 {
			return found, nil
		}
	}
	return 0, domain.Invalid(fmt.Sprintf("unknown %s name or ID %q", kind, value))
}
