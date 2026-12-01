package app

import (
	"context"
	"testing"
	"time"

	"timme/internal/domain"
)

type reportRepository struct {
	Repository
	user    string
	entries []domain.Entry
}

func (r *reportRepository) Entries(_ context.Context, user, from, until string) ([]domain.Entry, error) {
	r.user = user
	var entries []domain.Entry
	for _, e := range r.entries {
		if e.Date >= from && (until == "" || e.Date < until) {
			entries = append(entries, e)
		}
	}
	return entries, nil
}
func (r *reportRepository) Projects(context.Context) ([]domain.Project, error) {
	return []domain.Project{
		{ID: 1, CustomerID: 1, CustomerName: "Acme", Name: "Development", ReferenceID: "P001"},
		{ID: 2, CustomerID: 1, CustomerName: "Acme", Name: "Support", ReferenceID: "P002"},
		{ID: 3, CustomerID: 2, CustomerName: "Beta", Name: "Other", ReferenceID: "P003"},
	}, nil
}
func (r *reportRepository) Customers(context.Context) ([]domain.Customer, error) {
	return []domain.Customer{{ID: 1, Name: "Acme", ReferenceID: "C001"}, {ID: 2, Name: "Beta", ReferenceID: "C002"}}, nil
}

func TestReportGroupingAndPeriods(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name                   string
		group                  domain.ReportGroup
		minutes, entries, rows int
		want                   map[string]int
	}{
		{"year", domain.YearReport, 390, 4, 1, map[string]int{"2026": 390}},
		{"month", domain.MonthReport, 390, 4, 12, map[string]int{"November": 330, "December": 60}},
		{"day", domain.DayReport, 330, 3, 30, map[string]int{"2026-11-01": 120, "2026-11-02": 180, "2026-11-03": 30}},
		{"project", domain.ProjectReport, 390, 4, 3, map[string]int{"Acme / Development": 180, "Acme / Support": 180, "Beta / Other": 30}},
		{"customer", domain.CustomerReport, 390, 4, 2, map[string]int{"Acme": 360, "Beta": 30}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &reportRepository{entries: []domain.Entry{
				{ProjectID: 1, Date: "2026-11-01", Start: "08:00", End: "10:00"},
				{ProjectID: 2, Date: "2026-11-02", Start: "09:00", End: "12:00"},
				{ProjectID: 1, Date: "2026-12-01", Start: "13:00", End: "14:00"},
				{ProjectID: 3, Date: "2026-11-03", Start: "10:00", End: "10:30"},
				{ProjectID: 1, Date: "2025-11-01", Start: "08:00", End: "17:00"},
			}}
			got, err := New(repo, "alice").Report(t.Context(), test.group, time.Date(2026, 11, 18, 0, 0, 0, 0, time.UTC))
			if err != nil || got.Minutes != test.minutes || got.Entries != test.entries || len(got.Rows) != test.rows || repo.user != "alice" {
				t.Fatalf("report: %+v %v, user %s", got, err, repo.user)
			}
			for _, row := range got.Rows {
				if row.Minutes != test.want[row.Label] {
					t.Fatalf("summary %+v, want %d minutes", row, test.want[row.Label])
				}
			}
		})
	}
}
