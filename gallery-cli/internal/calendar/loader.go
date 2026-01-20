package calendar

import (
	"encoding/csv"
	"io"
	"os"
	"strings"
	"time"

	"github.com/scout/gallery/internal/matcher"
)

// Event represents a calendar event from TroopWebHost export.
type Event struct {
	Type      string
	Title     string
	StartDate time.Time
	EndDate   time.Time
	RawStart  string
	RawEnd    string
}

// IsMultiDay returns true if the event spans multiple days.
func (e Event) IsMultiDay() bool {
	return !e.StartDate.Equal(e.EndDate) && !e.EndDate.IsZero()
}

// DateRange returns the event's date range for matching.
func (e Event) DateRange() matcher.DateRange {
	end := e.EndDate
	if end.IsZero() {
		end = e.StartDate
	}
	return matcher.DateRange{Start: e.StartDate, End: end}
}

// LoadCSV loads calendar events from a TroopWebHost CSV export.
func LoadCSV(path string) ([]Event, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return ParseCSV(f)
}

// ParseCSV parses calendar events from a reader.
func ParseCSV(r io.Reader) ([]Event, error) {
	reader := csv.NewReader(r)

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}
	if len(header) > 0 {
		// Strip UTF-8 BOM from first column name if present
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}

	// Find column indices (case-insensitive)
	colIndex := make(map[string]int)
	for i, h := range header {
		colIndex[strings.ToLower(strings.TrimSpace(h))] = i
	}

	// Map possible column names
	typeCol := findColumn(colIndex, "type", "event type")
	titleCol := findColumn(colIndex, "event", "summary", "title", "name")
	startCol := findColumn(colIndex, "start", "start date", "startdate", "begin")
	endCol := findColumn(colIndex, "end", "end date", "enddate")

	if titleCol < 0 || startCol < 0 {
		return nil, &ParseError{Message: "required columns not found: need 'Event' and 'Start'"}
	}

	var events []Event
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue // Skip malformed rows
		}

		eventType := ""
		if typeCol >= 0 && typeCol < len(record) {
			eventType = strings.TrimSpace(record[typeCol])
		}

		title := ""
		if titleCol < len(record) {
			title = strings.TrimSpace(record[titleCol])
		}
		if title == "" {
			continue
		}

		rawStart := ""
		if startCol < len(record) {
			rawStart = strings.TrimSpace(record[startCol])
		}

		rawEnd := ""
		if endCol >= 0 && endCol < len(record) {
			rawEnd = strings.TrimSpace(record[endCol])
		}

		startRange, ok := matcher.ParseDate(rawStart)
		if !ok {
			continue // Skip events with unparseable dates
		}

		endDate := startRange.End
		if rawEnd != "" {
			if endRange, ok := matcher.ParseDate(rawEnd); ok {
				endDate = endRange.Start
			}
		}

		events = append(events, Event{
			Title:     title,
			Type:      eventType,
			StartDate: startRange.Start,
			EndDate:   endDate,
			RawStart:  rawStart,
			RawEnd:    rawEnd,
		})
	}

	return events, nil
}

func findColumn(index map[string]int, names ...string) int {
	for _, name := range names {
		if i, ok := index[name]; ok {
			return i
		}
	}
	return -1
}

// ParseError represents a CSV parsing error.
type ParseError struct {
	Message string
}

func (e *ParseError) Error() string {
	return e.Message
}
