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
