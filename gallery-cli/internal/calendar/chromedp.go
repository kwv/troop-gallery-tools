package calendar

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/chromedp"
)

// TroopWebHostConfig holds configuration for TroopWebHost authentication.
type TroopWebHostConfig struct {
	Username   string
	Password   string
	SiteURL    string // e.g., "https://www.troopwebhost.org/Troop123City"
	ExportPath string // e.g., "/FormReport.aspx?Menu_Item_ID=53104&Stack=1&ReportFormat=XLS"
	Debug      bool   // Run in non-headless mode for debugging
}

// FetchCalendarWithBrowser logs into TroopWebHost and downloads the calendar export.
func FetchCalendarWithBrowser(ctx context.Context, cfg TroopWebHostConfig, outputPath string) error {
	// Create a temporary directory for downloads
	downloadDir, err := os.MkdirTemp("", "gallery-downloads-")
	if err != nil {
		return fmt.Errorf("creating temp dir: %w", err)
	}
	defer os.RemoveAll(downloadDir)

	// Set up Chrome options
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
	)

	if cfg.Debug {
		// Visible browser mode - disable headless entirely
		opts = append(opts, chromedp.Flag("headless", false))
		fmt.Println("[DEBUG] Running in visible browser mode")
	} else {
		// Use new headless mode which is more compatible
		opts = append(opts, chromedp.Flag("headless", "new"))
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	// Set timeout
	browserCtx, cancel := context.WithTimeout(browserCtx, 2*time.Minute)
	defer cancel()

	// Set download behavior
	if err := chromedp.Run(browserCtx,
		browser.SetDownloadBehavior(browser.SetDownloadBehaviorBehaviorAllow).
			WithDownloadPath(downloadDir).
			WithEventsEnabled(true),
	); err != nil {
		return fmt.Errorf("setting download behavior: %w", err)
	}

	indexURL := cfg.SiteURL + "/Index.htm"

	// Construct export URL relative to the host, not the site path
	// FormReport.aspx is at the root (https://www.troopwebhost.org/FormReport.aspx), not under the troop path
	u, err := url.Parse(cfg.SiteURL)
	if err != nil {
		return fmt.Errorf("parsing site url: %w", err)
	}
	exportURL := fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, cfg.ExportPath)

	fmt.Printf("Navigating to troop site: %s\n", indexURL)

	// Step 1: Navigate to the index page
	if err := chromedp.Run(browserCtx,
		chromedp.Navigate(indexURL),
	); err != nil {
		return fmt.Errorf("navigating to index: %w", err)
	}

	// Wait for body or frameset
	waitCtx, waitCancel := context.WithTimeout(browserCtx, 30*time.Second)
	defer waitCancel()

	// Try to wait for body or frameset, but don't fail hard if it times out as long as we can proceed
	_ = chromedp.Run(waitCtx,
		chromedp.WaitReady("body, frameset", chromedp.ByQuery),
	)

	// Give page time to fully load (JS, etc.)
	if err := chromedp.Run(browserCtx,
		chromedp.Sleep(2*time.Second),
	); err != nil {
		return fmt.Errorf("waiting for page load: %w", err)
	}

	// The page uses a frameset - we need to get the frame's URL and navigate directly to it
	var frameSrc string
	if err := chromedp.Run(browserCtx,
		chromedp.Evaluate(`document.querySelector('frame') ? document.querySelector('frame').src : ''`, &frameSrc),
	); err != nil {
		// Ignore error, might not have frames
	}

	if frameSrc != "" {
		fmt.Println("Found frame, navigating to content...")
		// Navigate to the frame URL directly
		if err := chromedp.Run(browserCtx,
			chromedp.Navigate(frameSrc),
			chromedp.WaitReady("body", chromedp.ByQuery),
			chromedp.Sleep(3*time.Second),
		); err != nil {
			return fmt.Errorf("navigating to frame content: %w", err)
		}
	}

	fmt.Println("Attempting login...")

	// Step 2: Open the Bootstrap modal
	// The link uses Bootstrap's data-toggle="modal" data-target="#ModalLogon"
	// We'll use JavaScript to directly show the modal, which is more reliable than clicking
	if err := chromedp.Run(browserCtx,
		chromedp.Evaluate(`if (typeof $ !== 'undefined') { $('#ModalLogon').modal('show'); }`, nil),
	); err != nil {
		// If jQuery/Bootstrap modal doesn't work, try clicking the link directly
		if clickErr := chromedp.Run(browserCtx,
			chromedp.Click(`a[data-target="#ModalLogon"]`, chromedp.ByQuery),
		); clickErr != nil {
			return fmt.Errorf("opening login modal: click failed: %w (js failed: %v)", clickErr, err)
		}
	}

	// Wait for modal animation and input to be visible
	if err := chromedp.Run(browserCtx,
		chromedp.Sleep(1*time.Second),
		chromedp.WaitVisible(`#User_Login`, chromedp.ByID),
	); err != nil {
		// Try alternative: maybe modal is already there but hidden differently
		if waitErr := chromedp.Run(browserCtx,
			chromedp.WaitReady(`#User_Login`, chromedp.ByID),
		); waitErr != nil {
			return fmt.Errorf("waiting for login modal: %w", err)
		}
	}

	// Step 3: Fill credentials in the modal form
	if err := chromedp.Run(browserCtx,
		chromedp.Clear(`#User_Login`, chromedp.ByID),
		chromedp.SendKeys(`#User_Login`, cfg.Username, chromedp.ByID),
		chromedp.Clear(`#User_Password`, chromedp.ByID),
		chromedp.SendKeys(`#User_Password`, cfg.Password, chromedp.ByID),
	); err != nil {
		return fmt.Errorf("filling credentials: %w", err)
	}

	if cfg.Debug {
		time.Sleep(1 * time.Second)
	}

	// Step 4: Click the "Log On" button
	if err := chromedp.Run(browserCtx,
		chromedp.Click(`#login`, chromedp.ByID),
	); err != nil {
		return fmt.Errorf("clicking login button: %w", err)
	}

	// Wait for login to complete and page to reload/redirect
	fmt.Println("Login submitted, waiting for redirect...")
	if err := chromedp.Run(browserCtx,
		chromedp.Sleep(3*time.Second),
	); err != nil {
		return fmt.Errorf("waiting after login: %w", err)
	}

	// Extract cookies from the browser session
	var cookies string
	if err := chromedp.Run(browserCtx,
		chromedp.Evaluate(`document.cookie`, &cookies),
	); err != nil {
		return fmt.Errorf("extracting cookies: %w", err)
	}

	// Use HTTP client with cookies to download the file (like the original curl)
	fmt.Printf("Downloading export from: %s\n", exportURL)

	client := &http.Client{}
	req, err := http.NewRequest("GET", exportURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Cookie", cookies)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("downloading export: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Read response body and write to output file
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading response: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	fmt.Printf("Successfully downloaded calendar to: %s\n", outputPath)
	return nil
}
