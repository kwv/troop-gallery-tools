package thumbnail

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var (
	ogImageRegex = regexp.MustCompile(`<meta property="og:image" content="([^"]+)"`)
)

// Client handles thumbnail fetching with rate limiting.
type Client struct {
	httpClient *http.Client
	userAgent  string
	rateLimit  time.Duration
	lastReq    time.Time
}

// NewClient creates a new thumbnail scraping client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
		userAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0 Safari/537.36",
		rateLimit: 200 * time.Millisecond,
	}
}

// FetchOGImage fetches the og:image URL from a Google Photos share link.
func (c *Client) FetchOGImage(shareURL string) (string, error) {
	// Rate limit
	if elapsed := time.Since(c.lastReq); elapsed < c.rateLimit {
		time.Sleep(c.rateLimit - elapsed)
	}
	c.lastReq = time.Now()

	req, err := http.NewRequest("GET", shareURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	match := ogImageRegex.FindSubmatch(body)
	if match == nil {
		return "", fmt.Errorf("no og:image found")
	}

	imgURL := string(match[1])
	return NormalizeImageURL(imgURL), nil
}

// NormalizeImageURL standardizes a Google Photos image URL to a consistent size.
func NormalizeImageURL(url string) string {
	if url == "" {
		return ""
	}

	// If URL has size params, strip them and add our standard size
	if strings.Contains(url, "googleusercontent.com") {
		if idx := strings.Index(url, "="); idx > 0 {
			url = url[:idx]
		}
		return url + "=s400"
	}

	return url
}

// Result represents the outcome of a thumbnail fetch attempt.
type Result struct {
	AlbumURL     string
	ThumbnailURL string
	Error        error
	IsEmpty      bool // Album exists but has no photos
}

// FetchBatch fetches thumbnails for multiple album URLs.
func (c *Client) FetchBatch(albumURLs []string) []Result {
	results := make([]Result, len(albumURLs))

	for i, url := range albumURLs {
		if url == "" || url == "PENDING" {
			results[i] = Result{AlbumURL: url, Error: fmt.Errorf("no URL")}
			continue
		}

		thumb, err := c.FetchOGImage(url)
		if err != nil {
			results[i] = Result{
				AlbumURL: url,
				Error:    err,
				IsEmpty:  strings.Contains(err.Error(), "no og:image"),
			}
		} else {
			results[i] = Result{
				AlbumURL:     url,
				ThumbnailURL: thumb,
			}
		}
	}

	return results
}
