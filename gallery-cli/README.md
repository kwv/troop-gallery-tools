# Gallery CLI Tool

A Go CLI tool for managing the troop's photo gallery - find missing albums, refresh thumbnails, and sync data.

## Prerequisites

- Go 1.21 or later
- Chrome/Chromium (for `fetch-calendar` command only)

## Building

```bash
# From the project root
go build -o gallery ./gallery-cli/cmd/gallery/
```

## Commands

### find-missing

Compare TroopWebHost calendar export against the gallery to find events that need photo albums.

```bash
./gallery find-missing \
  --calendar "Export Events.csv" \
  --gallery "Gallery.tsv" \
  --days-back 14 \
  --days-forward 62 \
  --threshold 0.8
```

**Flags:**
- `-c, --calendar` - Calendar CSV file (required)
- `-g, --gallery` - Gallery TSV file (local path)
- `--gallery-url` - Gallery TSV URL (public Google Sheet export)
- `--days-back` - Days back from today to include (default: 14)
- `--days-forward` - Days forward from today to include (default: 62)
- `-t, --threshold` - Fuzzy match threshold 0.0-1.0 (default: 0.8)
- `-o, --out` - Output TSV path (default: missing_albums.tsv)
- `--skip-meetings` - Skip events based on Type/keywords (default: true)

**Output:** TSV file with missing events + bot commands printed to stdout.

### fetch-gallery

Download the gallery index from a published Google Sheet.

```bash
./gallery fetch-gallery \
  --url "https://docs.google.com/spreadsheets/d/e/YOUR-SHEET-ID/pub?output=tsv" \
  --output "Gallery.tsv"
```

Or set the URL via environment variable:

```bash
export GALLERY_SHEET_URL="https://docs.google.com/spreadsheets/d/e/YOUR-SHEET-ID/pub?output=tsv"
./gallery fetch-gallery
```

### fetch-calendar

Download calendar CSV from TroopWebHost using automated browser login.

```bash
export TWH_PASSWORD="your-password"
./gallery fetch-calendar \
  --username "user@example.com" \
  --output "Export Events.csv"
```

**Flags:**
- `--username` - TroopWebHost username (required)
- `--password-env` - Environment variable containing password (default: TWH_PASSWORD)
- `--site-url` - TroopWebHost site URL (default: https://www.troopwebhost.org)
- `--export-path` - Export URL path (default configured for calendar export)
- `-o, --output` - Output CSV file path

**Note:** Requires Chrome/Chromium installed. Uses headless browser to automate login.

### refresh-thumbnails

Update thumbnail URLs in the gallery Google Sheet by scraping og:image from album links.

```bash
./gallery refresh-thumbnails \
  --spreadsheet-id "YOUR_SPREADSHEET_ID" \
  --credentials "service-account.json"
```

**Flags:**
- `--spreadsheet-id` - Google Spreadsheet ID (required)
- `--credentials` - Service account JSON file (default: service-account.json)
- `--delete-old-empty` - Delete rows for empty albums >6 months old (default: true)
- `--dry-run` - Show changes without applying them

**Setup:** Requires a Google Cloud service account with Sheets API access. Share the spreadsheet with the service account email.

## Local Validation

### 1. Validate find-missing against Python version

```bash
# Run the old Python script (requires PYTHONPATH to scout-data-wrangler)
cd /mnt/d/projects/scout/scripts
PYTHONPATH=/mnt/d/projects/scout-data-wrangler python3 find_missing_albums.py \
  --calendar "data/Export Events 20260113212307.CSV" \
  --gallery "data/Gallery - gallery.tsv" \
  --days-back 14 --days-forward 62 \
  --out test_missing_py.tsv

# Run the new Go tool
cd gallery
./gallery find-missing \
  --calendar "../data/Export Events 20260113212307.CSV" \
  --gallery "../data/Gallery - gallery.tsv" \
  --days-back 14 --days-forward 62 \
  --out test_missing_go.tsv

# Compare counts (should match)
wc -l ../test_missing_py.tsv test_missing_go.tsv
```

**Note:** The "ClosestMatch" column may differ slightly because:
- Python uses slugified titles (e.g., "ironchef")
- Go uses original titles (e.g., "Iron Chef")

The important metrics (scanned/skipped/matched/missing counts) should match exactly.

### 2. Test date parsing

```bash
go test ./internal/matcher/... -v
```

### 3. Test fetch-gallery

```bash
# Fetch from your public sheet
./gallery fetch-gallery \
  --url "https://docs.google.com/spreadsheets/d/e/2PACX-YOUR-ID/pub?output=tsv" \
  --output test_gallery.tsv

# Verify it downloaded correctly
head test_gallery.tsv
```

### 4. Test fetch-calendar (requires credentials)

```bash
export TWH_PASSWORD="your-password"
./gallery fetch-calendar \
  --username "your-email@example.com" \
  --output test_calendar.csv

# Verify CSV structure
head test_calendar.csv
```

### 5. Test refresh-thumbnails (dry run)

```bash
./gallery refresh-thumbnails \
  --spreadsheet-id "YOUR_SHEET_ID" \
  --credentials "service-account.json" \
  --dry-run
```

## Migration Notes

### Date Format Change

The gallery now uses ISO 8601 dates (`2026-01-17`) instead of human-readable (`Jan 17, 2026`).

**Code.gs** has been updated to output ISO format for new albums. The Go tool supports both formats during the transition period.

To migrate existing rows, you can use a Google Sheets formula or script to convert dates.

### Replacing Old Scripts

Once validated, you can remove:
- `scripts/find_missing_albums.py`
- `scripts/refresh-thumbnails.js`
- `scripts/refresh_events.sh`
- `scripts/refresh_gallery.sh`
- `scripts/package.json`

The dependency on `scout-data-wrangler/clean_gallery.py` is also eliminated.

## Service Account Setup (for refresh-thumbnails)

1. Go to [Google Cloud Console](https://console.cloud.google.com/)
2. Create a new project or select existing
3. Enable the Google Sheets API
4. Go to IAM & Admin > Service Accounts
5. Create a service account
6. Create a JSON key and download it as `service-account.json`
7. Share your Google Sheet with the service account email (found in the JSON file)

## Environment Variables

| Variable | Command | Description |
|----------|---------|-------------|
| `GALLERY_SHEET_URL` | fetch-gallery | Public Google Sheet TSV export URL |
| `TWH_PASSWORD` | fetch-calendar | TroopWebHost password |
| `SPREADSHEET_ID` | refresh-thumbnails | Can be used instead of --spreadsheet-id flag |

## Backlog

- [ ] **Add OAuth 2.0 Authentication support**: Implement OAuth flow for Google API access as an alternative to Service Accounts. This would allow users to authenticate using their own Google account via a browser redirect.
- [ ] **Automate `refresh-thumbnails`**: Setup a GitHub Action or local cron job to periodically run the thumbnail refresh logic.
- [ ] **Fuzzy Matching Improvements**: Fine-tune the fuzzy matching logic for specific edge cases (e.g., matching "Iron Chef (TBD)" to "Iron Chef").

