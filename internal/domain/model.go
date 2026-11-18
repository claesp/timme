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
	ErrNotFound  = errors.New("record not found")
	ErrConflict  = errors.New("record changed in another session, refresh and try again")
	ErrOverlap   = errors.New("time overlaps another entry on this day")
	ErrDuplicate = errors.New("name already exists")
)

type Customer struct {
	ID   int64
	Name string
}

type Project struct {
	ID           int64
	CustomerID   int64
	CustomerName string
	Name         string
}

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

func InitialDefaults() Defaults { return Defaults{Start: "08:00", End: "17:00"} }

type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func Invalid(message string) error { return &ValidationError{Message: message} }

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

func ValidateDate(date string) error {
	t, err := time.Parse("2006-01-02", date)
	if err != nil || t.Format("2006-01-02") != date || t.Year() < 1 || t.Year() > 9999 {
		return Invalid("date must use YYYY-MM-DD")
	}
	return nil
}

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
