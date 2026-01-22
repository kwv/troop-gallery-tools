// Package testutil provides test helpers for integration tests.
package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// CreateTempTSV creates a temporary TSV file with the given content and returns its path.
// The file is automatically cleaned up when the test completes.
func CreateTempTSV(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp TSV: %v", err)
	}
	return path
}

// CreateTempCSV creates a temporary CSV file with the given content and returns its path.
// The file is automatically cleaned up when the test completes.
func CreateTempCSV(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp CSV: %v", err)
	}
	return path
}

// SampleGalleryTSV returns sample gallery TSV content for testing.
// Uses the new format with ISO date columns.
func SampleGalleryTSV() string {
	return `Event Name	Event Date	Start Date (ISO)	End Date (ISO)	Album URL	shortcode	Thumbnail URL	Album ID
Camping Trip	January 17-18, 2026	2026-01-17	2026-01-18	https://photos.app.goo.gl/abc	x1y2	https://lh3.google.com/thumb1	AF1QipN1
Float Trip	July 31 - August 3, 2025	2025-07-31	2025-08-03	https://photos.app.goo.gl/def	a2b3	https://lh3.google.com/thumb2	AF1QipN2
Summer Camp 2025	Summer 2025			https://photos.app.goo.gl/ghi	b3c4	https://lh3.google.com/thumb3	AF1QipN3
Scouting For Food	November 22, 2025	2025-11-22	2025-11-22	https://photos.app.goo.gl/jkl	c4d5	https://lh3.google.com/thumb4	AF1QipN4
`
}

// SampleGalleryTSVLegacy returns sample gallery TSV content in the old format without ISO columns.
func SampleGalleryTSVLegacy() string {
	return `Event Name	Event Date	Album URL	shortcode	Thumbnail URL
Camping Trip	January 17-18, 2026	https://photos.app.goo.gl/abc	x1y2	https://lh3.google.com/thumb1
Float Trip	July 31 - August 3, 2025	https://photos.app.goo.gl/def	a2b3	https://lh3.google.com/thumb2
Summer Camp 2025	Summer 2025	https://photos.app.goo.gl/ghi	b3c4	https://lh3.google.com/thumb3
`
}

// SampleCalendarCSV returns sample calendar CSV content for testing.
func SampleCalendarCSV() string {
	return `Title,Type,Start Date,End Date
Winter Camping,Activity,2026-01-17,2026-01-18
Float Trip,Activity,2025-07-31,2025-08-03
Troop Meeting,Meeting,2026-01-20,2026-01-20
Scouting For Food,Service,2025-11-22,2025-11-22
Philmont Expedition,Activity,2026-06-15,2026-06-28
Spring Training,Training,2026-03-01,2026-03-01
`
}

// AssertContains checks if needle is found in haystack.
func AssertContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if !contains(haystack, needle) {
		t.Errorf("Expected to find %q in output, but didn't.\nOutput: %s", needle, haystack)
	}
}

// AssertNotContains checks if needle is NOT found in haystack.
func AssertNotContains(t *testing.T, haystack, needle string) {
	t.Helper()
	if contains(haystack, needle) {
		t.Errorf("Expected NOT to find %q in output, but did.\nOutput: %s", needle, haystack)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || (len(s) > 0 && len(substr) > 0 && findIndex(s, substr) >= 0))
}

func findIndex(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
