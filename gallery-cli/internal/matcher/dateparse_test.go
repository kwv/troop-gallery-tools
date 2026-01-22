package matcher

import (
	"testing"
	"time"
)

func TestParseDate_ISO(t *testing.T) {
	tests := []struct {
		input     string
		wantStart string
		wantEnd   string
		wantOK    bool
	}{
		{"2026-01-17", "2026-01-17", "2026-01-17", true},
		{"2026-01-17/2026-01-18", "2026-01-17", "2026-01-18", true},
		{"2025-07-31/2025-08-03", "2025-07-31", "2025-08-03", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dr, ok := ParseDate(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ParseDate(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if !ok {
				return
			}
			if got := dr.Start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("ParseDate(%q) start = %v, want %v", tt.input, got, tt.wantStart)
			}
			if got := dr.End.Format("2006-01-02"); got != tt.wantEnd {
				t.Errorf("ParseDate(%q) end = %v, want %v", tt.input, got, tt.wantEnd)
			}
		})
	}
}

func TestParseDate_Human(t *testing.T) {
	tests := []struct {
		input     string
		wantStart string
		wantEnd   string
		wantOK    bool
	}{
		{"Jan 17, 2026", "2026-01-17", "2026-01-17", true},
		{"January 17, 2026", "2026-01-17", "2026-01-17", true},
		{"January 17-18, 2026", "2026-01-17", "2026-01-18", true},
		{"July 31 - August 3, 2025", "2025-07-31", "2025-08-03", true},
		{"Feb 1, 2026", "2026-02-01", "2026-02-01", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dr, ok := ParseDate(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ParseDate(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if !ok {
				return
			}
			if got := dr.Start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("ParseDate(%q) start = %v, want %v", tt.input, got, tt.wantStart)
			}
			if got := dr.End.Format("2006-01-02"); got != tt.wantEnd {
				t.Errorf("ParseDate(%q) end = %v, want %v", tt.input, got, tt.wantEnd)
			}
		})
	}
}

func TestParseDate_USFormat(t *testing.T) {
	tests := []struct {
		input     string
		wantStart string
		wantOK    bool
	}{
		{"1/17/26", "2026-01-17", true},
		{"01/17/2026", "2026-01-17", true},
		{"12/31/99", "1999-12-31", true},
		{"7/4/25", "2025-07-04", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dr, ok := ParseDate(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ParseDate(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if !ok {
				return
			}
			if got := dr.Start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("ParseDate(%q) start = %v, want %v", tt.input, got, tt.wantStart)
			}
		})
	}
}

func TestDateRange_Contains(t *testing.T) {
	dr := DateRange{
		Start: time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 19, 0, 0, 0, 0, time.Local),
	}

	tests := []struct {
		date time.Time
		want bool
	}{
		{time.Date(2026, 1, 16, 0, 0, 0, 0, time.Local), false},
		{time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local), true},
		{time.Date(2026, 1, 18, 0, 0, 0, 0, time.Local), true},
		{time.Date(2026, 1, 19, 0, 0, 0, 0, time.Local), true},
		{time.Date(2026, 1, 20, 0, 0, 0, 0, time.Local), false},
	}

	for _, tt := range tests {
		if got := dr.Contains(tt.date); got != tt.want {
			t.Errorf("Contains(%v) = %v, want %v", tt.date, got, tt.want)
		}
	}
}

func TestFormatISO(t *testing.T) {
	single := DateRange{
		Start: time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
	}
	if got := single.FormatISO(); got != "2026-01-17" {
		t.Errorf("FormatISO() = %v, want 2026-01-17", got)
	}

	multi := DateRange{
		Start: time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 18, 0, 0, 0, 0, time.Local),
	}
	if got := multi.FormatISO(); got != "2026-01-17/2026-01-18" {
		t.Errorf("FormatISO() = %v, want 2026-01-17/2026-01-18", got)
	}
}

func TestFormatHuman(t *testing.T) {
	single := DateRange{
		Start: time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
	}
	if got := single.FormatHuman(); got != "January 17, 2026" {
		t.Errorf("FormatHuman() = %v, want January 17, 2026", got)
	}

	multi := DateRange{
		Start: time.Date(2026, 1, 17, 0, 0, 0, 0, time.Local),
		End:   time.Date(2026, 1, 18, 0, 0, 0, 0, time.Local),
	}
	if got := multi.FormatHuman(); got != "January 17-18, 2026" {
		t.Errorf("FormatHuman() = %v, want January 17-18, 2026", got)
	}
}

func TestParseDate_ImpreciseDates(t *testing.T) {
	// These should NOT parse successfully - they are too imprecise
	imprecise := []string{
		"Spring 2025",
		"Summer 2024",
		"Fall 2023",
		"Winter 2026",
		"TBD",
		"TBA",
		"Ongoing",
		"2025",         // Year only, no month/day
		"Sometime 2025",
	}

	for _, input := range imprecise {
		t.Run(input, func(t *testing.T) {
			_, ok := ParseDate(input)
			if ok {
				t.Errorf("ParseDate(%q) ok = true, want false for imprecise date", input)
			}
		})
	}
}

func TestParseDate_MissingComma(t *testing.T) {
	// Dates without commas should still parse
	tests := []struct {
		input     string
		wantStart string
		wantEnd   string
		wantOK    bool
	}{
		{"January 17-18 2025", "2025-01-17", "2025-01-18", true},
		{"Feb 1 2026", "2026-02-01", "2026-02-01", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dr, ok := ParseDate(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ParseDate(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if !ok {
				return
			}
			if got := dr.Start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("ParseDate(%q) start = %v, want %v", tt.input, got, tt.wantStart)
			}
			if got := dr.End.Format("2006-01-02"); got != tt.wantEnd {
				t.Errorf("ParseDate(%q) end = %v, want %v", tt.input, got, tt.wantEnd)
			}
		})
	}
}

func TestParseDate_EdgeCases(t *testing.T) {
	tests := []struct {
		input     string
		wantStart string
		wantEnd   string
		wantOK    bool
	}{
		// Different dash types
		{"January 17–18, 2026", "2026-01-17", "2026-01-18", true}, // en-dash
		{"January 17—18, 2026", "2026-01-17", "2026-01-18", true}, // em-dash

		// Extra whitespace
		{"  January 17, 2026  ", "2026-01-17", "2026-01-17", true},

		// December edge case
		{"December 31, 2025", "2025-12-31", "2025-12-31", true},

		// Cross-year range (if supported)
		// {"December 30 - January 2, 2026", "2025-12-30", "2026-01-02", true},

		// Embedded ISO in longer string
		{"Event on 2026-03-15 at venue", "2026-03-15", "2026-03-15", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			dr, ok := ParseDate(tt.input)
			if ok != tt.wantOK {
				t.Errorf("ParseDate(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
				return
			}
			if !ok {
				return
			}
			if got := dr.Start.Format("2006-01-02"); got != tt.wantStart {
				t.Errorf("ParseDate(%q) start = %v, want %v", tt.input, got, tt.wantStart)
			}
			if got := dr.End.Format("2006-01-02"); got != tt.wantEnd {
				t.Errorf("ParseDate(%q) end = %v, want %v", tt.input, got, tt.wantEnd)
			}
		})
	}
}

func TestExtractYear(t *testing.T) {
	tests := []struct {
		input string
		want  int
		ok    bool
	}{
		{"2026-01-17", 2026, true},
		{"January 17, 2026", 2026, true},
		{"Spring 2025", 2025, true},
		{"Event 2024", 2024, true},
		{"No year here", 0, false},
		{"TBD", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, ok := ExtractYear(tt.input)
			if ok != tt.ok {
				t.Errorf("ExtractYear(%q) ok = %v, want %v", tt.input, ok, tt.ok)
				return
			}
			if got != tt.want {
				t.Errorf("ExtractYear(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
