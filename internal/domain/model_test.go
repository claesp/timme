package domain

import "testing"

func TestValidateText(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, value string
		required    bool
		wantError   bool
	}{
		{"name", "Ångström AB", true, false},
		{"missing name", "  ", true, true},
		{"optional comment", "", false, false},
		{"escape sequence", "\x1b[2J", false, true},
		{"newline", "line\nline", false, true},
		{"invalid utf8", string([]byte{0xff}), false, true},
		{"too long", "123456789012345678901", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateText(tt.value, "name", 20, tt.required); (err != nil) != tt.wantError {
				t.Fatalf("ValidateText = %v", err)
			}
		})
	}
}

func TestValidateDate(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, date string
		wantError  bool
	}{
		{"leap day", "2024-02-29", false},
		{"non-leap day", "2025-02-29", true},
		{"missing padding", "2026-1-02", true},
		{"year zero", "0000-01-01", true},
		{"date only", "2026-11-18T09:00:00Z", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateDate(tt.date); (err != nil) != tt.wantError {
				t.Fatalf("ValidateDate = %v", err)
			}
		})
	}
}

func TestValidateTimes(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, start, end string
		wantError        bool
	}{
		{"working day", "08:00", "17:00", false},
		{"one minute", "00:00", "00:01", false},
		{"equal", "08:00", "08:00", true},
		{"overnight", "22:00", "06:00", true},
		{"missing padding", "8:00", "17:00", true},
		{"invalid hour", "24:00", "25:00", true},
		{"invalid minute", "08:60", "17:00", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateTimes(tt.start, tt.end); (err != nil) != tt.wantError {
				t.Fatalf("ValidateTimes = %v", err)
			}
		})
	}
}

func TestEntryMinutes(t *testing.T) {
	t.Parallel()
	if got := (Entry{Start: "08:15", End: "12:45"}).Minutes(); got != 270 {
		t.Fatalf("Minutes = %d", got)
	}
}
