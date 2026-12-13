package age

import (
	"testing"
	"time"
)

func TestWindow(t *testing.T) {
	today := time.Date(2026, 11, 27, 15, 0, 0, 0, time.UTC)
	tests := []struct {
		dob   string
		label string
		years int
		ok    bool
	}{
		{dob: "2023-11-27", label: "3-4", years: 3, ok: true},
		{dob: "2023-11-28", label: "", years: 2, ok: false},
		{dob: "2022-11-27", label: "4-5", years: 4, ok: true},
		{dob: "2021-11-27", label: "5-6", years: 5, ok: true},
		{dob: "2009-11-27", label: "17-18", years: 17, ok: true},
		{dob: "2008-11-28", label: "17-18", years: 17, ok: true},
		{dob: "2008-11-27", label: "", years: 18, ok: false},
		{dob: "2026-11-28", label: "", years: -1, ok: false},
	}
	for _, test := range tests {
		label, years, ok := Window(test.dob, today)
		if label != test.label || years != test.years || ok != test.ok {
			t.Fatalf("Window(%s) = %q %d %v, want %q %d %v", test.dob, label, years, ok, test.label, test.years, test.ok)
		}
	}
}
