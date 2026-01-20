package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/scout/gallery/internal/calendar"
)

var (
	twhUsername    string
	twhPasswordEnv string
	twhSiteURL     string
	twhExportPath  string
	calendarOutput string
	twhDebug       bool
)

func init() {
	fetchCalendarCmd.Flags().StringVar(&twhUsername, "username", "", "TroopWebHost username (required)")
	fetchCalendarCmd.Flags().StringVar(&twhPasswordEnv, "password-env", "TWH_PASSWORD", "Environment variable containing password")
	fetchCalendarCmd.Flags().StringVar(&twhSiteURL, "site-url", "https://www.troopwebhost.org/YourTroopPath", "TroopWebHost site URL (include troop path)")
	fetchCalendarCmd.Flags().StringVar(&twhExportPath, "export-path", "/FormReport.aspx?Menu_Item_ID=53104&Stack=1&ReportFormat=XLS", "Export URL path")
	fetchCalendarCmd.Flags().StringVarP(&calendarOutput, "output", "o", "", "Output CSV file path (defaults to timestamped filename)")
	fetchCalendarCmd.Flags().BoolVar(&twhDebug, "debug", false, "Run browser in visible mode for debugging")

	fetchCalendarCmd.MarkFlagRequired("username")

	rootCmd.AddCommand(fetchCalendarCmd)
}

var fetchCalendarCmd = &cobra.Command{
	Use:   "fetch-calendar",
	Short: "Download calendar CSV from TroopWebHost",
	Long: `Login to TroopWebHost using a headless browser and download the calendar export.

This command uses chromedp to automate the login process, which eliminates
the need for manually capturing session cookies.

Example:
  export TWH_PASSWORD="your-password"
  gallery fetch-calendar --username "user@example.com"`,
	RunE: runFetchCalendar,
}

func runFetchCalendar(cmd *cobra.Command, args []string) error {
	password := os.Getenv(twhPasswordEnv)
	if password == "" {
		return fmt.Errorf("password not found in environment variable %s", twhPasswordEnv)
	}

	if calendarOutput == "" {
		calendarOutput = fmt.Sprintf("Export Events %s.CSV", time.Now().Format("20060102150405"))
	}

	cfg := calendar.TroopWebHostConfig{
		Username:   twhUsername,
		Password:   password,
		SiteURL:    twhSiteURL,
		ExportPath: twhExportPath,
		Debug:      twhDebug,
	}

	fmt.Printf("Fetching calendar from TroopWebHost as %s...\n", twhUsername)

	ctx := context.Background()
	if err := calendar.FetchCalendarWithBrowser(ctx, cfg, calendarOutput); err != nil {
		return fmt.Errorf("fetching calendar: %w", err)
	}

	return nil
}
