package domain

import (
	"errors"
	"testing"
)

func TestReferenceID(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ name, input, want string }{
		{"uppercase", "ab9z", "AB9Z"},
		{"short", " A1 ", "A1"},
		{"empty", "", ""},
		{"too long", "ABCDE", ""},
		{"punctuation", "A-12", ""},
		{"Unicode", "Å123", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := ReferenceID(test.input)
			if test.want == "" {
				var invalid *ValidationError
				if !errors.As(err, &invalid) {
					t.Fatalf("invalid ID accepted: %q, %v", got, err)
				}
			} else if err != nil || got != test.want {
				t.Fatalf("ID = %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

func TestNewReferenceID(t *testing.T) {
	t.Parallel()
	for range 32 {
		id, err := NewReferenceID()
		if err != nil || len(id) != 4 {
			t.Fatalf("generated ID: %q %v", id, err)
		}
		if normalized, err := ReferenceID(id); err != nil || normalized != id {
			t.Fatalf("generated alphabet: %q %v", id, err)
		}
	}
}
