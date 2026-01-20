package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var (
	fetchGalleryOutput string
	fetchGalleryURL    string
)

// Default public Google Sheets export URL (TSV format)
const defaultGalleryExportURL = "https://docs.google.com/spreadsheets/d/e/2PACX-YOUR-SHEET-ID/pub?output=tsv"

func init() {
	fetchGalleryCmd.Flags().StringVarP(&fetchGalleryOutput, "output", "o", "Gallery.tsv", "Output TSV file path")
	fetchGalleryCmd.Flags().StringVar(&fetchGalleryURL, "url", "", "Google Sheets public export URL (with ?output=tsv)")

	rootCmd.AddCommand(fetchGalleryCmd)
}

var fetchGalleryCmd = &cobra.Command{
	Use:   "fetch-gallery",
	Short: "Download gallery TSV from Google Sheets",
	Long:  "Fetch the gallery index from a published Google Sheet and save as TSV.",
	RunE:  runFetchGallery,
}

func runFetchGallery(cmd *cobra.Command, args []string) error {
	url := fetchGalleryURL
	if url == "" {
		// Check environment variable
		url = os.Getenv("GALLERY_SHEET_URL")
	}
	if url == "" {
		return fmt.Errorf("no gallery URL provided. Use --url flag or set GALLERY_SHEET_URL environment variable")
	}

	fmt.Printf("Fetching gallery from: %s\n", url)

	// Backup existing file if present
	if _, err := os.Stat(fetchGalleryOutput); err == nil {
		backupPath := fmt.Sprintf("%s.bak_%s", fetchGalleryOutput, time.Now().Format("20060102_150405"))
		if err := os.Rename(fetchGalleryOutput, backupPath); err != nil {
			fmt.Printf("Warning: could not backup existing file: %v\n", err)
		} else {
			fmt.Printf("Backed up existing file to: %s\n", backupPath)
		}
	}

	// Fetch the TSV
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	// Ensure output directory exists
	if dir := filepath.Dir(fetchGalleryOutput); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating output directory: %w", err)
		}
	}

	// Write to file
	f, err := os.Create(fetchGalleryOutput)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, resp.Body)
	if err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	fmt.Printf("Saved %d bytes to: %s\n", n, fetchGalleryOutput)
	return nil
}
