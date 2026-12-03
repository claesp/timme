// Package domain defines records and input rules without transport or storage dependencies.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrNotFound             = errors.New("record not found")
	ErrConflict             = errors.New("record changed in another session, refresh and try again")
	ErrOverlap              = errors.New("time overlaps another entry on this day")
	ErrDuplicate            = errors.New("name already exists")
	ErrCustomerHasProjects  = errors.New("cannot delete a customer that has projects")
	ErrProjectHasEntries    = errors.New("cannot delete a project that has time entries")
	ErrDuplicateReferenceID = errors.New("ID already exists")
)

type Customer struct {
	ID          int64
	Name        string
	ReferenceID string
}

type Project struct {
	ID           int64
	CustomerID   int64
	CustomerName string
	Name         string
	ReferenceID  string
	Contact      string
}

type UserProfile struct {
	ID           string
	TimeInterval int
}

// TimeIntervals lists supported time steps in minutes. Zero permits manual input.
func TimeIntervals() []int { return []int{0, 10, 15, 30, 45, 60} }

type ReportGroup int

const (
	YearReport ReportGroup = iota
	MonthReport
	DayReport
	ProjectReport
	CustomerReport
)

type Summary struct {
	ID      string
	Label   string
	Minutes int
	Entries int
}

type Report struct {
	Rows    []Summary
	Minutes int
	Entries int
}

type ExportRow struct {
	Date       string
	Start      string
	End        string
	Minutes    int
	CustomerID string
	Customer   string
	ProjectID  string
	Project    string
	Comment    string
}

type Export struct {
	Username string
	UserID   string
	Period   string
	Filter   string
	Rows     []ExportRow
	Minutes  int
}

// Label includes the customer so that projects with the same name remain distinct.
func (p Project) Label() string { return p.CustomerName + " / " + p.Name }

type Entry struct {
	ID        int64
	ProjectID int64
	Date      string
	Start     string
	End       string
	Comment   string
	Revision  int64
}

type Defaults struct {
	ProjectID int64
	Start     string
	End       string
	Comment   string
}

// InitialDefaults supplies entry times before a user saves personal defaults.
func InitialDefaults() Defaults { return Defaults{Start: "08:00", End: "17:00"} }

type ValidationError struct{ Message string }

// Error returns a message that the terminal interface can show to the user.
func (e *ValidationError) Error() string { return e.Message }

// Invalid creates an expected input error that the interface can show directly.
func Invalid(message string) error { return &ValidationError{Message: message} }

// ValidateText limits text length and rejects control characters before terminal rendering.
func ValidateText(value, label string, limit int, required bool) error {
	if required && strings.TrimSpace(value) == "" {
		return Invalid(label + " is required")
	}
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > limit {
		return Invalid(fmt.Sprintf("%s must contain at most %d characters", label, limit))
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return Invalid(label + " must not contain control characters")
		}
	}
	return nil
}

// ValidateDate accepts calendar dates in the supported four-digit year range.
func ValidateDate(date string) error {
	t, err := time.Parse("2006-01-02", date)
	if err != nil || t.Format("2006-01-02") != date || t.Year() < 1 || t.Year() > 9999 {
		return Invalid("date must use YYYY-MM-DD")
	}
	return nil
}

// ValidateTimes accepts strictly ordered clock times within one day.
func ValidateTimes(start, end string) error {
	for _, value := range []string{start, end} {
		t, err := time.Parse("15:04", value)
		if err != nil || t.Format("15:04") != value {
			return Invalid("time must use HH:MM in 24-hour format")
		}
	}
	if end <= start {
		return Invalid("end time must be after start time on the same day")
	}
	return nil
}

// Minutes returns the clock duration without timezone conversion or break deductions.
func (e Entry) Minutes() int {
	start, err := time.Parse("15:04", e.Start)
	if err != nil {
		return 0
	}
	end, err := time.Parse("15:04", e.End)
	if err != nil {
		return 0
	}
	return int(end.Sub(start).Minutes())
}
