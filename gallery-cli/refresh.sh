#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Load .env
if [ -f "$SCRIPT_DIR/.env" ]; then
  set -a
  source "$SCRIPT_DIR/.env"
  set +a
fi

GALLERY_BIN="$SCRIPT_DIR/gallery"
GALLERY_TSV="$SCRIPT_DIR/Gallery.tsv"
CALENDAR_CSV="$SCRIPT_DIR/Export Events.csv"

echo "==> fetch-gallery"
"$GALLERY_BIN" fetch-gallery --output "$GALLERY_TSV"

echo "==> fetch-calendar"
"$GALLERY_BIN" fetch-calendar \
  --username "${TWH_USERNAME}" \
  --site-url "${TWH_SITE_URL}" \
  --output "$CALENDAR_CSV"

echo "==> find-missing"
"$GALLERY_BIN" find-missing \
  --calendar "$CALENDAR_CSV" \
  --gallery "$GALLERY_TSV"
