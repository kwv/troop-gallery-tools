package matcher

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DateRange represents a date or date range for an event/album.
type DateRange struct {
	Start time.Time
	End   time.Time // Same as Start for single-day events
}

// Contains checks if a given date falls within this range (inclusive).
func (dr DateRange) Contains(t time.Time) bool {
	start := dr.Start.Truncate(24 * time.Hour)
	end := dr.End.Truncate(24 * time.Hour)
	check := t.Truncate(24 * time.Hour)
	return !check.Before(start) && !check.After(end)
}

var (
	// ISO format: 2026-01-17 or 2026-01-17/2026-01-18
	isoDateRegex      = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:/(\d{4}-\d{2}-\d{2}))?$`)
	isoSingleRegex    = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)

	// US format: 1/17/26 or 01/17/2026
	usDateRegex = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})/(\d{2,4})\b`)

	// Human format: "Jan 17, 2026" or "January 17-18, 2026"
	humanSingleRegex = regexp.MustCompile(`(?i)\b(January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+(\d{1,2}),?\s*(\d{4})\b`)
	humanRangeRegex  = regexp.MustCompile(`(?i)\b(January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+(\d{1,2})-(\d{1,2}),?\s*(\d{4})\b`)

	// Cross-month range: "July 31 - August 3, 2025"
	crossMonthRegex = regexp.MustCompile(`(?i)\b(January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+(\d{1,2})\s*-\s*(January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+(\d{1,2}),?\s*(\d{4})\b`)

	// Year only fallback
	yearRegex = regexp.MustCompile(`\b(19\d{2}|20\d{2})\b`)
)

var monthMap = map[string]time.Month{
	"january": time.January, "jan": time.January,
	"february": time.February, "feb": time.February,
	"march": time.March, "mar": time.March,
	"april": time.April, "apr": time.April,
	"may": time.May,
	"june": time.June, "jun": time.June,
	"july": time.July, "jul": time.July,
	"august": time.August, "aug": time.August,
	"september": time.September, "sep": time.September,
	"october": time.October, "oct": time.October,
	"november": time.November, "nov": time.November,
	"december": time.December, "dec": time.December,
}

// ParseDate attempts to parse a date string in various formats.
// Returns a DateRange and whether parsing was successful.
func ParseDate(s string) (DateRange, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return DateRange{}, false
	}

	// Normalize dash variants (en-dash, em-dash) to regular hyphen
	s = strings.ReplaceAll(s, "–", "-") // en-dash
	s = strings.ReplaceAll(s, "—", "-") // em-dash

	// Strip ordinal suffixes from day numbers (1st, 2nd, 3rd, 4th, etc.)
	s = regexp.MustCompile(`(\d)(st|nd|rd|th)\b`).ReplaceAllString(s, "$1")

	// Fix incomplete ranges like "February 28-, 2020" → "February 28, 2020"
	s = regexp.MustCompile(`(\d)-,\s*(\d{4})`).ReplaceAllString(s, "$1, $2")

	// 1. Try ISO format first (preferred)
	if m := isoDateRegex.FindStringSubmatch(s); m != nil {
		start, err := time.Parse("2006-01-02", m[1])
		if err != nil {
			return DateRange{}, false
		}
		end := start
		if m[2] != "" {
			end, err = time.Parse("2006-01-02", m[2])
			if err != nil {
				return DateRange{}, false
			}
		}
		return DateRange{Start: start, End: end}, true
	}

	// 2. Try cross-month range: "July 31 - August 3, 2025"
	if m := crossMonthRegex.FindStringSubmatch(s); m != nil {
		month1 := monthMap[strings.ToLower(m[1])]
		day1, _ := strconv.Atoi(m[2])
		month2 := monthMap[strings.ToLower(m[3])]
		day2, _ := strconv.Atoi(m[4])
		year, _ := strconv.Atoi(m[5])
		start := time.Date(year, month1, day1, 0, 0, 0, 0, time.Local)
		end := time.Date(year, month2, day2, 0, 0, 0, 0, time.Local)
		return DateRange{Start: start, End: end}, true
	}

	// 3. Try human range format: "January 17-18, 2026"
	if m := humanRangeRegex.FindStringSubmatch(s); m != nil {
		month := monthMap[strings.ToLower(m[1])]
		day1, _ := strconv.Atoi(m[2])
		day2, _ := strconv.Atoi(m[3])
		year, _ := strconv.Atoi(m[4])
		start := time.Date(year, month, day1, 0, 0, 0, 0, time.Local)
		end := time.Date(year, month, day2, 0, 0, 0, 0, time.Local)
		return DateRange{Start: start, End: end}, true
	}

	// 4. Try human single format: "Jan 17, 2026"
	if m := humanSingleRegex.FindStringSubmatch(s); m != nil {
		month := monthMap[strings.ToLower(m[1])]
		day, _ := strconv.Atoi(m[2])
		year, _ := strconv.Atoi(m[3])
		t := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
		return DateRange{Start: t, End: t}, true
	}

	// 5. Try US format: M/D/YY or MM/DD/YYYY
	if m := usDateRegex.FindStringSubmatch(s); m != nil {
		month, _ := strconv.Atoi(m[1])
		day, _ := strconv.Atoi(m[2])
		year, _ := strconv.Atoi(m[3])
		if year < 100 {
			if year < 50 {
				year += 2000
			} else {
				year += 1900
			}
		}
		t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
		return DateRange{Start: t, End: t}, true
	}

	// 6. Try to find embedded ISO date
	if m := isoSingleRegex.FindStringSubmatch(s); m != nil {
		year, _ := strconv.Atoi(m[1])
		month, _ := strconv.Atoi(m[2])
		day, _ := strconv.Atoi(m[3])
		t := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
		return DateRange{Start: t, End: t}, true
	}

	// 7. Try month + year only: "July, 2020" or "July 2020" (use 1st of month)
	monthYearRegex := regexp.MustCompile(`(?i)^(January|February|March|April|May|June|July|August|September|October|November|December|Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec),?\s*(\d{4})$`)
	if m := monthYearRegex.FindStringSubmatch(s); m != nil {
		month := monthMap[strings.ToLower(m[1])]
		year, _ := strconv.Atoi(m[2])
		t := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
		return DateRange{Start: t, End: t}, true
	}

	return DateRange{}, false
}

// ExtractYear tries to find a 4-digit year in the string.
func ExtractYear(s string) (int, bool) {
	if m := yearRegex.FindStringSubmatch(s); m != nil {
		year, _ := strconv.Atoi(m[1])
		return year, true
	}
	return 0, false
}

// FormatISO formats a DateRange as ISO string(s).
func (dr DateRange) FormatISO() string {
	if dr.Start.Equal(dr.End) {
		return dr.Start.Format("2006-01-02")
	}
	return dr.Start.Format("2006-01-02") + "/" + dr.End.Format("2006-01-02")
}

// FormatHuman formats a DateRange in human-readable form.
func (dr DateRange) FormatHuman() string {
	if dr.Start.Equal(dr.End) {
		return dr.Start.Format("January 2, 2006")
	}
	if dr.Start.Month() == dr.End.Month() && dr.Start.Year() == dr.End.Year() {
		return dr.Start.Format("January 2") + "-" + strconv.Itoa(dr.End.Day()) + ", " + strconv.Itoa(dr.End.Year())
	}
	return dr.Start.Format("January 2") + " - " + dr.End.Format("January 2, 2006")
}
