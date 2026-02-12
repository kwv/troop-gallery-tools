package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/scout/gallery/internal/gallery"
	"github.com/scout/gallery/internal/thumbnail"
	"github.com/spf13/cobra"
)

var (
	spreadsheetID   string
	credentialsFile string
	deleteOldEmpty  bool
	dryRun          bool
)

func init() {
	refreshThumbnailsCmd.Flags().StringVar(&spreadsheetID, "spreadsheet-id", "", "Google Spreadsheet ID (falls back to SPREADSHEET_ID env)")
	refreshThumbnailsCmd.Flags().StringVar(&credentialsFile, "credentials", "", "Service account credentials JSON file (falls back to GOOGLE_CREDENTIALS_FILE env)")
	refreshThumbnailsCmd.Flags().BoolVar(&deleteOldEmpty, "delete-old-empty", true, "Delete rows for empty albums older than 6 months")
	refreshThumbnailsCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be updated without making changes")

	rootCmd.AddCommand(refreshThumbnailsCmd)
}

var refreshThumbnailsCmd = &cobra.Command{
	Use:   "refresh-thumbnails",
	Short: "Update thumbnail URLs in the gallery spreadsheet",
	Long:  "Fetch og:image from each album's share link and update the thumbnail column in Google Sheets.",
	RunE:  runRefreshThumbnails,
}

func runRefreshThumbnails(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	// Fallback to environment variables
	if spreadsheetID == "" {
		spreadsheetID = os.Getenv("SPREADSHEET_ID")
	}
	if spreadsheetID == "" {
		return fmt.Errorf("spreadsheet ID not provided. Use --spreadsheet-id flag or set SPREADSHEET_ID environment variable")
	}

	if credentialsFile == "" {
		credentialsFile = os.Getenv("GOOGLE_CREDENTIALS_FILE")
	}
	if credentialsFile == "" {
		credentialsFile = "service-account.json" // Default
	}

	fmt.Println("Authenticating with Google Sheets API...")
	client, err := gallery.NewSheetsClient(ctx, credentialsFile, spreadsheetID)
	if err != nil {
		return fmt.Errorf("creating sheets client: %w", err)
	}

	fmt.Println("Reading spreadsheet data...")
	rows, colIndices, err := client.ReadAll(ctx)
	if err != nil {
		return fmt.Errorf("reading spreadsheet: %w", err)
	}

	thumbCol := colIndices["thumbnail"]
	if thumbCol < 0 {
		return fmt.Errorf("thumbnail column not found in spreadsheet")
	}

	fmt.Printf("Found %d rows with album data\n\n", len(rows))

	scraper := thumbnail.NewClient()
	var updates int
	var emptyAlbums []gallery.Row
	var rowsToDelete []int

	cutoffDate := time.Now().AddDate(0, -6, 0) // 6 months ago

	for _, row := range rows {
		if row.AlbumURL == "" || row.AlbumURL == "PENDING" {
			continue
		}

		if !strings.Contains(row.AlbumURL, "photos.app.goo.gl") && !strings.Contains(row.AlbumURL, "photos.google.com") {
			continue
		}

		fmt.Printf("Scanning \"%s\"... ", truncate(row.EventName, 30))

		thumbURL, err := scraper.FetchOGImage(row.AlbumURL)
		if err != nil {
			if strings.Contains(err.Error(), "no og:image") {
				fmt.Print("⚠️  Empty album")
				emptyAlbums = append(emptyAlbums, row)

				// Check if old enough to delete
				if deleteOldEmpty && row.EventDate != "" {
					if eventDate, ok := parseEventDate(row.EventDate); ok {
						if eventDate.Before(cutoffDate) {
							rowsToDelete = append(rowsToDelete, row.RowIndex)
							fmt.Print(" (will delete)")
						}
					}
				}
				fmt.Println()
			} else {
				fmt.Printf("❌ Error: %v\n", err)
			}
			continue
		}

		if thumbURL != row.ThumbnailURL {
			if dryRun {
				fmt.Println("✓ Would update")
			} else {
				if err := client.UpdateThumbnail(ctx, row.RowIndex, thumbCol, thumbURL); err != nil {
					fmt.Printf("❌ Update failed: %v\n", err)
					continue
				}
				fmt.Println("✅ Updated")
			}
			updates++
		} else {
			fmt.Println("✓ No change")
		}
	}

	// Summary
	fmt.Printf("\n--- Summary ---\n")
	fmt.Printf("Updated: %d\n", updates)
	fmt.Printf("Empty albums: %d\n", len(emptyAlbums))

	if len(emptyAlbums) > 0 {
		fmt.Println("\nEmpty albums (no cover photo):")
		for _, a := range emptyAlbums {
			fmt.Printf("  - %s\n    %s\n", a.EventName, a.AlbumURL)
		}
	}

	// Delete old empty rows
	if len(rowsToDelete) > 0 && !dryRun {
		fmt.Printf("\nDeleting %d old empty album rows...\n", len(rowsToDelete))

		sheetID, err := client.GetSheetID(ctx)
		if err != nil {
			return fmt.Errorf("getting sheet ID: %w", err)
		}

		// Delete in reverse order to avoid index shifting
		for i := len(rowsToDelete) - 1; i >= 0; i-- {
			rowIndex := rowsToDelete[i]
			if err := client.DeleteRow(ctx, sheetID, rowIndex); err != nil {
				fmt.Printf("  ❌ Failed to delete row %d: %v\n", rowIndex, err)
			} else {
				fmt.Printf("  ✓ Deleted row %d\n", rowIndex)
			}
		}
	}

	return nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func parseEventDate(dateStr string) (time.Time, bool) {
	// Try ISO format first
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return t, true
	}
	// Try common formats
	formats := []string{
		"Jan 2, 2006",
		"January 2, 2006",
		"1/2/2006",
		"01/02/2006",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, dateStr); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
