package gallery

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// SheetsClient wraps the Google Sheets API for gallery operations.
type SheetsClient struct {
	service       *sheets.Service
	spreadsheetID string
}

// NewSheetsClient creates a new Google Sheets client using service account credentials.
func NewSheetsClient(ctx context.Context, credentialsFile, spreadsheetID string) (*SheetsClient, error) {
	srv, err := sheets.NewService(ctx, option.WithCredentialsFile(credentialsFile))
	if err != nil {
		return nil, fmt.Errorf("creating sheets service: %w", err)
	}

	return &SheetsClient{
		service:       srv,
		spreadsheetID: spreadsheetID,
	}, nil
}

// Row represents a gallery row with column indices.
type Row struct {
	RowIndex     int
	EventName    string
	EventDate    string
	AlbumURL     string
	ThumbnailURL string
	Shortcode    string
}

// ReadAll reads all gallery rows from the spreadsheet.
func (c *SheetsClient) ReadAll(ctx context.Context) ([]Row, map[string]int, error) {
	resp, err := c.service.Spreadsheets.Values.Get(c.spreadsheetID, "A:G").Context(ctx).Do()
	if err != nil {
		return nil, nil, fmt.Errorf("reading spreadsheet: %w", err)
	}

	if len(resp.Values) < 2 {
		return nil, nil, fmt.Errorf("spreadsheet has no data rows")
	}

	// Parse headers
	headers := make(map[string]int)
	for i, h := range resp.Values[0] {
		headers[strings.ToLower(fmt.Sprint(h))] = i
	}

	// Find columns
	nameCol := findCol(headers, "event name", "event", "title")
	dateCol := findCol(headers, "event date", "date")
	urlCol := findCol(headers, "album url", "link", "url")
	thumbCol := findCol(headers, "thumbnail", "thumbnail url")
	shortCol := findCol(headers, "shortcode", "id")

	colIndices := map[string]int{
		"name":      nameCol,
		"date":      dateCol,
		"url":       urlCol,
		"thumbnail": thumbCol,
		"shortcode": shortCol,
	}

	var rows []Row
	for i := 1; i < len(resp.Values); i++ {
		row := resp.Values[i]
		r := Row{RowIndex: i + 1} // 1-indexed for Sheets API

		if nameCol >= 0 && nameCol < len(row) {
			r.EventName = fmt.Sprint(row[nameCol])
		}
		if dateCol >= 0 && dateCol < len(row) {
			r.EventDate = fmt.Sprint(row[dateCol])
		}
		if urlCol >= 0 && urlCol < len(row) {
			r.AlbumURL = fmt.Sprint(row[urlCol])
		}
		if thumbCol >= 0 && thumbCol < len(row) {
			r.ThumbnailURL = fmt.Sprint(row[thumbCol])
		}
		if shortCol >= 0 && shortCol < len(row) {
			r.Shortcode = fmt.Sprint(row[shortCol])
		}

		if r.EventName != "" {
			rows = append(rows, r)
		}
	}

	return rows, colIndices, nil
}

// UpdateThumbnail updates the thumbnail cell for a specific row.
func (c *SheetsClient) UpdateThumbnail(ctx context.Context, rowIndex int, thumbCol int, thumbnailURL string) error {
	cellRange := fmt.Sprintf("%s%d", columnLetter(thumbCol), rowIndex)
	_, err := c.service.Spreadsheets.Values.Update(c.spreadsheetID, cellRange, &sheets.ValueRange{
		Values: [][]interface{}{{thumbnailURL}},
	}).ValueInputOption("RAW").Context(ctx).Do()

	return err
}

// BatchUpdateThumbnails updates multiple thumbnail cells in one API call.
func (c *SheetsClient) BatchUpdateThumbnails(ctx context.Context, thumbCol int, updates map[int]string) error {
	var data []*sheets.ValueRange

	for rowIndex, thumbnailURL := range updates {
		cellRange := fmt.Sprintf("%s%d", columnLetter(thumbCol), rowIndex)
		data = append(data, &sheets.ValueRange{
			Range:  cellRange,
			Values: [][]interface{}{{thumbnailURL}},
		})
	}

	if len(data) == 0 {
		return nil
	}

	_, err := c.service.Spreadsheets.Values.BatchUpdate(c.spreadsheetID, &sheets.BatchUpdateValuesRequest{
		ValueInputOption: "RAW",
		Data:             data,
	}).Context(ctx).Do()

	return err
}

// DeleteRow deletes a row from the spreadsheet.
func (c *SheetsClient) DeleteRow(ctx context.Context, sheetID int64, rowIndex int) error {
	_, err := c.service.Spreadsheets.BatchUpdate(c.spreadsheetID, &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{
			{
				DeleteDimension: &sheets.DeleteDimensionRequest{
					Range: &sheets.DimensionRange{
						SheetId:    sheetID,
						Dimension:  "ROWS",
						StartIndex: int64(rowIndex - 1), // 0-indexed
						EndIndex:   int64(rowIndex),
					},
				},
			},
		},
	}).Context(ctx).Do()

	return err
}

// GetSheetID returns the ID of the first sheet in the spreadsheet.
func (c *SheetsClient) GetSheetID(ctx context.Context) (int64, error) {
	resp, err := c.service.Spreadsheets.Get(c.spreadsheetID).Context(ctx).Do()
	if err != nil {
		return 0, err
	}

	if len(resp.Sheets) == 0 {
		return 0, fmt.Errorf("spreadsheet has no sheets")
	}

	return resp.Sheets[0].Properties.SheetId, nil
}

func findCol(headers map[string]int, names ...string) int {
	for _, name := range names {
		if i, ok := headers[name]; ok {
			return i
		}
	}
	return -1
}

func columnLetter(index int) string {
	if index < 26 {
		return string(rune('A' + index))
	}
	return string(rune('A'+index/26-1)) + string(rune('A'+index%26))
}
