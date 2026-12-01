package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"timme/internal/domain"
)

// Report summarizes only the authenticated user's entries in the selected period.
func (s *Service) Report(ctx context.Context, group domain.ReportGroup, period time.Time) (domain.Report, error) {
	var result domain.Report
	if group < domain.YearReport || group > domain.CustomerReport || period.Year() < 1 || period.Year() > 9999 {
		return result, domain.Invalid("select a report and a valid year")
	}
	first := time.Date(period.Year(), 1, 1, 0, 0, 0, 0, time.UTC)
	until := first.AddDate(1, 0, 0)
	if group == domain.DayReport {
		first = time.Date(period.Year(), period.Month(), 1, 0, 0, 0, 0, time.UTC)
		until = first.AddDate(0, 1, 0)
	}
	entries, err := s.repo.Entries(ctx, s.user, first.Format("2006-01-02"), dateBoundary(until))
	if err != nil {
		return result, err
	}
	projects := make(map[int64]domain.Project)
	customers := make(map[int64]domain.Customer)
	if group == domain.ProjectReport || group == domain.CustomerReport {
		values, err := s.repo.Projects(ctx)
		if err != nil {
			return result, err
		}
		for _, p := range values {
			projects[p.ID] = p
		}
	}
	if group == domain.CustomerReport {
		values, err := s.repo.Customers(ctx)
		if err != nil {
			return result, err
		}
		for _, c := range values {
			customers[c.ID] = c
		}
	}
	rows := make(map[string]domain.Summary)
	switch group {
	case domain.YearReport:
		rows[first.Format("2006")] = domain.Summary{Label: first.Format("2006")}
	case domain.MonthReport:
		for i := 0; i < 12; i++ {
			month := first.AddDate(0, i, 0)
			rows[month.Format("2006-01")] = domain.Summary{Label: month.Format("January")}
		}
	case domain.DayReport:
		for day := first; day.Before(until); day = day.AddDate(0, 0, 1) {
			rows[day.Format("2006-01-02")] = domain.Summary{Label: day.Format("2006-01-02")}
		}
	}
	for _, e := range entries {
		key, label, id := "", "", ""
		switch group {
		case domain.YearReport:
			key = e.Date[:4]
			label = key
		case domain.MonthReport:
			key = e.Date[:7]
		case domain.DayReport:
			key, label = e.Date, e.Date
		case domain.ProjectReport:
			p := projects[e.ProjectID]
			key, label, id = strconv.FormatInt(e.ProjectID, 10), p.Label(), p.ReferenceID
		case domain.CustomerReport:
			c := customers[projects[e.ProjectID].CustomerID]
			key, label, id = strconv.FormatInt(c.ID, 10), c.Name, c.ReferenceID
		}
		row := rows[key]
		if row.Label == "" {
			row.Label = label
		}
		row.ID = id
		minutes := e.Minutes()
		row.Minutes += minutes
		row.Entries++
		rows[key] = row
		result.Minutes += minutes
		result.Entries++
	}
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		result.Rows = append(result.Rows, rows[key])
	}
	if group == domain.ProjectReport || group == domain.CustomerReport {
		sort.Slice(result.Rows, func(i, j int) bool { return result.Rows[i].Label < result.Rows[j].Label })
	}
	return result, nil
}

func dateBoundary(date time.Time) string {
	if date.Year() > 9999 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", date.Year(), date.Month(), date.Day())
}
