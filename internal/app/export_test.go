package app

import (
	"context"
	"errors"
	"testing"

	"timme/internal/domain"
)

type exportRepository struct {
	reportRepository
	profileUser string
}

func (r *exportRepository) Profile(_ context.Context, user string) (domain.UserProfile, error) {
	r.profileUser = user
	return domain.UserProfile{ID: "A001"}, nil
}

func (r *exportRepository) Projects(context.Context) ([]domain.Project, error) {
	return []domain.Project{
		{ID: 1, CustomerID: 1, Name: "Development", ReferenceID: "P001"},
		{ID: 2, CustomerID: 1, Name: "Support", ReferenceID: "P002"},
		{ID: 3, CustomerID: 2, Name: "Development", ReferenceID: "P003"},
		{ID: 4, CustomerID: 2, Name: "P001", ReferenceID: "P004"},
	}, nil
}

func TestExportPeriodsAndFilters(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name    string
		options ExportOptions
		rows    int
		minutes int
	}{
		{"year", ExportOptions{Period: "2026"}, 3, 210},
		{"month", ExportOptions{Period: "2026-12"}, 2, 150},
		{"day", ExportOptions{Period: "2026-12-01"}, 1, 30},
		{"empty", ExportOptions{Period: "2026-11"}, 0, 0},
		{"project ID", ExportOptions{Period: "2026", Project: "p001"}, 2, 180},
		{"project name", ExportOptions{Period: "2026", Project: "support"}, 1, 30},
		{"customer ID", ExportOptions{Period: "2026", Customer: "c001"}, 3, 210},
		{"customer name", ExportOptions{Period: "2026", Customer: "acme"}, 3, 210},
		{"empty project", ExportOptions{Period: "2026", Project: "P003"}, 0, 0},
		{"empty customer", ExportOptions{Period: "2026", Customer: "Beta"}, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &exportRepository{reportRepository: reportRepository{entries: []domain.Entry{
				{ProjectID: 1, Date: "2025-12-31", Start: "08:00", End: "09:00"},
				{ProjectID: 1, Date: "2026-01-01", Start: "08:00", End: "09:00", Comment: "Planning"},
				{ProjectID: 2, Date: "2026-12-01", Start: "08:00", End: "08:30"},
				{ProjectID: 1, Date: "2026-12-31", Start: "08:00", End: "10:00"},
				{ProjectID: 1, Date: "2027-01-01", Start: "08:00", End: "09:00"},
			}}}
			got, err := New(repo, "alice").Export(t.Context(), test.options)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Rows) != test.rows || got.Minutes != test.minutes {
				t.Fatalf("export = %+v, want %d rows and %d minutes", got, test.rows, test.minutes)
			}
			if got.Username != "alice" || got.UserID != "A001" || repo.user != "alice" || repo.profileUser != "alice" {
				t.Fatalf("export identity: %+v, repository: %+v", got, repo)
			}
			for _, row := range got.Rows {
				if row.CustomerID != "C001" || row.Customer != "Acme" || row.ProjectID == "" || row.Project == "" {
					t.Fatalf("missing reference data: %+v", row)
				}
			}
		})
	}
}

func TestExportPeriodBoundaries(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ period, from, until string }{
		{"2024", "2024-01-01", "2025-01-01"},
		{"2024-02", "2024-02-01", "2024-03-01"},
		{"2024-02-29", "2024-02-29", "2024-03-01"},
		{"0001", "0001-01-01", "0002-01-01"},
		{"9999", "9999-01-01", ""},
		{"9999-12", "9999-12-01", ""},
		{"9999-12-31", "9999-12-31", ""},
	} {
		from, until, err := exportPeriod(test.period)
		if err != nil || from != test.from || until != test.until {
			t.Errorf("period %q: %q, %q, %v", test.period, from, until, err)
		}
	}
	for _, period := range []string{"", "0000", "10000", "26", "2026-1", "2026-13", "2026-02-29", "2026-04-31", "2026-01-1", " 2026", "2026-12-01T00:00:00Z"} {
		_, err := New(nil, "alice").Export(t.Context(), ExportOptions{Period: period})
		var invalid *domain.ValidationError
		if !errors.As(err, &invalid) {
			t.Errorf("period %q: want validation error, got %v", period, err)
		}
	}
}

func TestExportRejectsInvalidFilters(t *testing.T) {
	t.Parallel()
	for _, options := range []ExportOptions{
		{Period: "2026", Project: "P001", Customer: "C001"},
		{Period: "2026", Project: "Development"},
		{Period: "2026", Project: "missing"},
		{Period: "2026", Customer: "missing"},
		{Period: "2026", Project: " "},
		{Period: "2026", Customer: " "},
	} {
		repo := &exportRepository{}
		_, err := New(repo, "alice").Export(t.Context(), options)
		var invalid *domain.ValidationError
		if !errors.As(err, &invalid) || repo.user != "" {
			t.Errorf("options %+v: want validation before entries, got %v", options, err)
		}
	}
}
