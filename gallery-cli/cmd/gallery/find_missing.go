package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/scout/gallery/internal/calendar"
	"github.com/scout/gallery/internal/gallery"
	"github.com/scout/gallery/internal/matcher"
	"github.com/spf13/cobra"
)

var (
	calendarPath string
	galleryPath  string
	galleryURL   string
	daysBack     int
	daysForward  int
	threshold    float64
	outputPath   string
	skipMeetings bool
)

// Types that indicate meetings/non-photo events
var skipTypes = []string{
	"meeting", "training", "deadline", "holiday", "district event",
	"fundraiser", "virtual meeting", "job meeting",
}

func init() {
	findMissingCmd.Flags().StringVarP(&calendarPath, "calendar", "c", "", "Calendar CSV file (required)")
	findMissingCmd.Flags().StringVarP(&galleryPath, "gallery", "g", "", "Gallery TSV file (local path)")
	findMissingCmd.Flags().StringVar(&galleryURL, "gallery-url", "", "Gallery TSV URL (falls back to GALLERY_SHEET_URL env)")
	findMissingCmd.Flags().IntVar(&daysBack, "days-back", 14, "Days back from today to include")
	findMissingCmd.Flags().IntVar(&daysForward, "days-forward", 62, "Days forward from today to include")
	findMissingCmd.Flags().Float64VarP(&threshold, "threshold", "t", 0.8, "Fuzzy match threshold (0.0-1.0)")
	findMissingCmd.Flags().StringVarP(&outputPath, "out", "o", "missing_albums.tsv", "Output TSV path")
	findMissingCmd.Flags().BoolVar(&skipMeetings, "skip-meetings", true, "Skip events that look like meetings (default true)")

	findMissingCmd.MarkFlagRequired("calendar")

	rootCmd.AddCommand(findMissingCmd)
}

var findMissingCmd = &cobra.Command{
	Use:   "find-missing",
	Short: "Find calendar events without photo albums",
	Long:  "Compare TroopWebHost calendar export against the gallery to find events that need photo albums.",
	RunE:  runFindMissing,
}

func runFindMissing(cmd *cobra.Command, args []string) error {
	// Fallback for gallery URL
	if galleryURL == "" {
		galleryURL = os.Getenv("GALLERY_SHEET_URL")
	}

	// Load calendar
	events, err := calendar.LoadCSV(calendarPath)
	if err != nil {
		return fmt.Errorf("loading calendar: %w", err)
	}
	fmt.Printf("Loaded %d calendar events\n", len(events))

	// Load gallery
	var albums []gallery.Album
	if galleryPath != "" {
		albums, err = gallery.LoadTSV(galleryPath)
	} else if galleryURL != "" {
		albums, err = gallery.FetchAndParseTSV(galleryURL)
	} else {
		// Try default path
		defaultPath := filepath.Join(filepath.Dir(calendarPath), "data", "Gallery - gallery.tsv")
		albums, err = gallery.LoadTSV(defaultPath)
	}
	if err != nil {
		return fmt.Errorf("loading gallery: %w", err)
	}
	fmt.Printf("Loaded %d gallery albums\n", len(albums))

	// Calculate date window
	now := time.Now()
	windowStart := now.AddDate(0, 0, -daysBack)
	windowEnd := now.AddDate(0, 0, daysForward)

	// Process events
	albumTitles := gallery.Titles(albums)

	var scanned, skipped, matched, missing int
	var missingEvents []missingEvent

	for _, event := range events {
		// Check if in window
		if event.StartDate.Before(windowStart) || event.StartDate.After(windowEnd) {
			continue
		}
		scanned++

		// Check skip keywords and weekday
		if reason := shouldSkip(event); reason != "" {
			skipped++
			continue
		}

		// Find best match
		match, ok := matcher.MatchesAboveThreshold(event.Title, albumTitles, threshold)

		if ok {
			// Get all albums with this title
			candidateAlbums := gallery.FindAllByTitle(albums, match.Title)
			eventRange := event.DateRange()

			hasMatch := false
			hasUndated := false

			for _, album := range candidateAlbums {
				if album.HasDate {
					if album.DateRange.Contains(eventRange.Start) || eventRange.Contains(album.DateRange.Start) {
						hasMatch = true
						break
					}
				} else {
					hasUndated = true
				}
			}

			if hasMatch || hasUndated {
				matched++
				continue
			}
		}

		// Event is missing
		missing++
		missingEvents = append(missingEvents, missingEvent{
			Event:        event,
			ClosestMatch: match.Title,
			MatchScore:   match.Score,
		})
	}

	// Output results
	fmt.Printf("\nScanned events in window: %d\n", scanned)
	fmt.Printf("Skipped (non-photo types): %d\n", skipped)
	fmt.Printf("Matched to gallery: %d\n", matched)
	fmt.Printf("Missing (no album): %d\n", missing)

	if len(missingEvents) > 0 {
		// Write TSV
		if err := writeMissingTSV(missingEvents); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}

		// Print bot commands
		fmt.Println("\nBot commands for missing events:")
		for _, me := range missingEvents {
			dateStr := me.Event.DateRange().FormatHuman()
			safeTitle := strings.ReplaceAll(me.Event.Title, "\"", "'")
			fmt.Printf("/new \"%s\" \"%s\"\n", safeTitle, dateStr)
		}

		// Print GroupMe reminder message
		fmt.Println("\n--- GroupMe message ---")
		printGroupMeMessage(missingEvents, now)
		fmt.Println("---")
	}

	return nil
}

type missingEvent struct {
	Event        calendar.Event
	ClosestMatch string
	MatchScore   float64
}

func shouldSkip(event calendar.Event) string {
	if !skipMeetings {
		return ""
	}

	t := strings.ToLower(event.Type)
	for _, skipType := range skipTypes {
		if strings.Contains(t, skipType) {
			return skipType
		}
	}

	return ""
}

func printGroupMeMessage(events []missingEvent, now time.Time) {
	today := now.Truncate(24 * time.Hour)

	fmt.Println("We have events coming up in the next few weeks that need albums:")
	for _, me := range events {
		dr := me.Event.DateRange()
		dateStr := dr.FormatHuman()
		safeTitle := strings.ReplaceAll(me.Event.Title, "\"", "'")
		prefix := " "
		if dr.Start.Before(today) {
			prefix = "*"
		}
		fmt.Printf("%s \"%s\" \"%s\"\n", prefix, safeTitle, dateStr)
	}

	// Use first event as the example in the footer
	first := events[0]
	firstDate := first.Event.DateRange().FormatHuman()
	firstTitle := strings.ReplaceAll(first.Event.Title, "\"", "'")

	fmt.Printf(`
As a reminder - you can create these albums through the Troop 677 Webmaster Tools (https://sites.google.com/troop677.org/tools/home) or directly in this GroupMe channel via the command /new  (e.g. /new "%s" "%s")
`, firstTitle, firstDate)
}

func writeMissingTSV(events []missingEvent) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	w.Comma = '\t'

	// Header
	w.Write([]string{"Event", "Start Display", "ISO", "Year", "ClosestMatch", "MatchScore"})

	for _, me := range events {
		dr := me.Event.DateRange()
		w.Write([]string{
			me.Event.Title,
			dr.FormatHuman(),
			dr.FormatISO(),
			fmt.Sprintf("%d", dr.Start.Year()),
			me.ClosestMatch,
			fmt.Sprintf("%.2f", me.MatchScore),
		})
	}

	w.Flush()
	fmt.Printf("\nWrote missing list to: %s\n", outputPath)
	return w.Error()
}
