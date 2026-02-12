package gallery

import (
	"encoding/csv"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/scout/gallery/internal/matcher"
)

// Album represents a photo album in the gallery.
type Album struct {
	Title        string
	DateDisplay  string
	DateRange    matcher.DateRange
	HasDate      bool
	AlbumURL     string
	ThumbnailURL string
	Shortcode    string
}

// LoadTSV loads gallery albums from a local TSV file.
func LoadTSV(path string) ([]Album, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return ParseTSV(f)
}

// FetchAndParseTSV downloads a TSV from a URL and parses it.
func FetchAndParseTSV(url string) ([]Album, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return ParseTSV(resp.Body)
}

// ParseTSV parses gallery albums from a TSV reader.
func ParseTSV(r io.Reader) ([]Album, error) {
	reader := csv.NewReader(r)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1 // Variable field count

	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, err
	}

	// Find column indices
	colIndex := make(map[string]int)
	for i, h := range header {
		colIndex[strings.ToLower(strings.TrimSpace(h))] = i
	}

	titleCol := findColumn(colIndex, "event name", "event", "title", "name")
	dateCol := findColumn(colIndex, "event date", "date")
	isoStartCol := findColumn(colIndex, "start date (iso)", "iso start date", "start date iso", "start_date_iso", "iso_start")
	isoEndCol := findColumn(colIndex, "end date (iso)", "iso end date", "end date iso", "end_date_iso", "iso_end")
	urlCol := findColumn(colIndex, "album url", "link", "url")
	thumbCol := findColumn(colIndex, "thumbnail", "thumbnail url")
	shortCol := findColumn(colIndex, "shortcode", "id")

	if titleCol < 0 {
		return nil, &ParseError{Message: "required column not found: need 'Event Name'"}
	}

	var albums []Album
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		title := ""
		if titleCol < len(record) {
			title = strings.TrimSpace(record[titleCol])
		}
		if title == "" {
			continue
		}

		album := Album{Title: title}

		// Try ISO date columns first (more reliable), then fall back to display date
		var isoStart, isoEnd string
		if isoStartCol >= 0 && isoStartCol < len(record) {
			isoStart = strings.TrimSpace(record[isoStartCol])
		}
		if isoEndCol >= 0 && isoEndCol < len(record) {
			isoEnd = strings.TrimSpace(record[isoEndCol])
		}

		if dateCol >= 0 && dateCol < len(record) {
			album.DateDisplay = strings.TrimSpace(record[dateCol])
		}

		// Prefer ISO columns if available
		if isoStart != "" {
			isoDate := isoStart
			if isoEnd != "" && isoEnd != isoStart {
				isoDate = isoStart + "/" + isoEnd
			}
			if dr, ok := matcher.ParseDate(isoDate); ok {
				album.DateRange = dr
				album.HasDate = true
			}
		} else if album.DateDisplay != "" {
			// Fall back to parsing the display date
			if dr, ok := matcher.ParseDate(album.DateDisplay); ok {
				album.DateRange = dr
				album.HasDate = true
			}
		}

		if urlCol >= 0 && urlCol < len(record) {
			album.AlbumURL = strings.TrimSpace(record[urlCol])
		}

		if thumbCol >= 0 && thumbCol < len(record) {
			album.ThumbnailURL = strings.TrimSpace(record[thumbCol])
		}

		if shortCol >= 0 && shortCol < len(record) {
			album.Shortcode = strings.TrimSpace(record[shortCol])
		}

		albums = append(albums, album)
	}

	return albums, nil
}

func findColumn(index map[string]int, names ...string) int {
	for _, name := range names {
		if i, ok := index[name]; ok {
			return i
		}
	}
	return -1
}

// ParseError represents a parsing error.
type ParseError struct {
	Message string
}

func (e *ParseError) Error() string {
	return e.Message
}

// Titles returns a slice of all album titles for matching.
func Titles(albums []Album) []string {
	titles := make([]string, len(albums))
	for i, a := range albums {
		titles[i] = a.Title
	}
	return titles
}

// FindByTitle returns the album with the given title, or nil.
func FindByTitle(albums []Album, title string) *Album {
	for i := range albums {
		if albums[i].Title == title {
			return &albums[i]
		}
	}
	return nil
}

// FindAllByTitle returns all albums with the given title.
func FindAllByTitle(albums []Album, title string) []*Album {
	var matches []*Album
	for i := range albums {
		if albums[i].Title == title {
			matches = append(matches, &albums[i])
		}
	}
	return matches
}
