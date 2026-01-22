/**
 * Phase 2: Gallery Intake Automation - GroupMe Edition
 * 
 * Deployment Settings:
 * - Execute as: Me (Authorized as webmaster@example.com)
 * - Who has access: Anyone (to receive webhooks from GroupMe)
 */

var PHOTOS_API_BASE = "https://photoslibrary.googleapis.com/v1";
var SPREADSHEET_ID = PropertiesService.getScriptProperties().getProperty("SPREADSHEET_ID");
var SHEET_NAME = PropertiesService.getScriptProperties().getProperty("SHEET_NAME");
var GALLERY_URL = PropertiesService.getScriptProperties().getProperty("GALLERY_URL");


/**
 * Handle incoming webhooks from GroupMe.
 */
function doPost(e) {
  try {
    if (!e || !e.postData || !e.postData.contents) {
      console.warn("doPost called with missing or empty postData");
      return ContentService.createTextOutput("no data");
    }

    const postData = JSON.parse(e.postData.contents);
    const text = (postData.text || "").trim();
    const senderType = postData.sender_type;

    console.log(`Received message: "${text}" from ${senderType}`);

    // Ignore messages from bots (including ourselves)
    if (senderType === "bot") return ContentService.createTextOutput("ok");

    const cmd = text.toLowerCase();
    if (cmd === "/ping") {
      sendGroupMeMessage("🏓 Pong! Bot is active");
    } else if (cmd.startsWith("/new")) {
      handleNewCommand(text);
    } else if (cmd.startsWith("/link")) {
      handleLinkCommand(text);
    }

    return ContentService.createTextOutput("ok");
  } catch (err) {
    console.error("FATAL doPost Error: " + err.toString());
    return ContentService.createTextOutput("error: " + err.toString());
  }
}

/**
 * Handle /new "Event Name" "Date"
 * Accepts both straight quotes (") and curly/smart quotes (" ")
 */
function handleNewCommand(text) {
  try {
    // Normalize all quote variants (curly, angled, etc.) to straight quotes
    // Using unicode escapes to avoid encoding issues: " " „ ‟ « » ‹ › ❝ ❞ ❮ ❯ 〝 〞 ＂
    const normalized = text.replace(/[\u201c\u201d\u201e\u201f\u00ab\u00bb\u2039\u203a\u275d\u275e\u276e\u276f\u301d\u301e\uff02]/g, '"');
    const parts = normalized.match(/"([^"]+)"/g);
    if (!parts || parts.length < 2) {
      sendGroupMeMessage("⚠️ Usage: /new \"Event Name\" \"Date\"");
      return;
    }

    const title = parts[0].replace(/"/g, "");
    const rawDate = parts[1].replace(/"/g, "");
    const dateInfo = normalizeDate(rawDate);
    const shortId = generateShortId();

    // Use display date for album title, or ISO start date as fallback
    const displayDate = dateInfo.display || dateInfo.isoStart || rawDate;
    const decoratedTitle = `${title} (${displayDate})`;
    const album = createAlbum(decoratedTitle);
    const productUrl = album.productUrl;
    const albumId = album.id;

    updateSpreadsheet(title, dateInfo, "PENDING", shortId, albumId);

    const message = `✅ Album Scaffolding Created!\n\nID: ${shortId}\nEvent: ${title}\n\n1. Open: ${productUrl}\n2. Click Share -> Create Link\n3. Reply with: /link ${shortId} [link]`;
    sendGroupMeMessage(message);
  } catch (e) {
    console.error("Error in handleNewCommand: " + e.toString());
    sendGroupMeMessage("❌ Error creating album: " + e.toString());
  }
}

/**
 * Handle /link [ID] [URL]
 */
function handleLinkCommand(text) {
  try {
    const parts = text.split(/\s+/);
    if (parts.length < 3) {
      sendGroupMeMessage("⚠️ Usage: /link [ID] [Share Link]");
      return;
    }

    const id = parts[1];
    const url = parts[2];

    if (!url.includes("photos.app.goo.gl")) {
      sendGroupMeMessage("⚠️ That doesn't look like a Google Photos share link. It should start with https://photos.app.goo.gl/");
      return;
    }

    const updated = updateLinkInSheet(id, url);
    if (updated) {
      sendGroupMeMessage(`🚀 Link captured for ID: ${id}. The gallery will update shortly!\n\nView here: ${GALLERY_URL}`);
    } else {
      sendGroupMeMessage(`❌ Could not find an entry with ID: ${id}`);
    }
  } catch (e) {
    console.error("Error in handleLinkCommand: " + e.toString());
    sendGroupMeMessage("❌ Error updating link: " + e.toString());
  }
}

function sendGroupMeMessage(text) {
  try {
    const botId = PropertiesService.getScriptProperties().getProperty("BOT_ID");
    if (!botId) {
      console.error("BOT_ID not set in Script Properties");
      return;
    }

    const url = "https://api.groupme.com/v3/bots/post";
    const payload = {
      bot_id: botId,
      text: text
    };

    const options = {
      method: "POST",
      contentType: "application/json",
      payload: JSON.stringify(payload),
      muteHttpExceptions: true
    };

    const response = UrlFetchApp.fetch(url, options);
    if (response.getResponseCode() !== 202) {
      console.error(`GroupMe API Error (${response.getResponseCode()}): ${response.getContentText()}`);
    }
  } catch (e) {
    console.error("Failed to send GroupMe message: " + e.toString());
  }
}

/**
 * Generates a non-deterministic, short, and "safe" ID.
 */
function generateShortId() {
  // 5-char alphanumeric, skipping homoglyphs: 0, O, 1, I, l
  const chars = "23456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz";
  let id = "";
  for (let i = 0; i < 5; i++) {
    id += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  return id;
}

/**
 * Web UI entry point
 */
function doGet() {
  const template = HtmlService.createTemplateFromFile('index');
  template.galleryUrl = PropertiesService.getScriptProperties().getProperty('GALLERY_URL') || 'gallery.example.org';
  
  return template.evaluate()
    .setTitle('Gallery Album Creator')
    .setXFrameOptionsMode(HtmlService.XFrameOptionsMode.ALLOWALL);
}

function processIntake(title, dateString) {
  const dateInfo = normalizeDate(dateString);
  // Use display date for album title, or ISO start date as fallback
  const displayDate = dateInfo.display || dateInfo.isoStart || dateString;
  const decoratedTitle = `${title} (${displayDate})`;
  const album = createAlbum(decoratedTitle);
  const shortId = generateShortId();
  updateSpreadsheet(title, dateInfo, "PENDING", shortId, album.id);
  return {
    success: true,
    url: album.productUrl,
    id: shortId,
    title: title
  };
}

/**
 * Normalizes date strings to ISO 8601 format (YYYY-MM-DD) and generates friendly display names.
 * Handles common typos, single dates, date ranges, and US numeric formats.
 *
 * @param {string} dateStr - Input date string (e.g., "7/3/2026", "Jan 17, 2026", "June 12-28, 2025")
 * @returns {Object} - { display: string, isoStart: string, isoEnd: string }
 */
function normalizeDate(dateStr) {
  if (!dateStr) return { display: "", isoStart: "", isoEnd: "" };

  // 1. Fix common typos
  let clean = dateStr.toString()
    .replace(/febuary/i, "February")
    .replace(/janurary/i, "January");

  // Month name mapping (for parsing)
  const monthNames = {
    'january': 0, 'jan': 0, 'february': 1, 'feb': 1, 'march': 2, 'mar': 2,
    'april': 3, 'apr': 3, 'may': 4, 'june': 5, 'jun': 5, 'july': 6, 'jul': 6,
    'august': 7, 'aug': 7, 'september': 8, 'sep': 8, 'sept': 8,
    'october': 9, 'oct': 9, 'november': 10, 'nov': 10, 'december': 11, 'dec': 11
  };

  // Full month names (for display output)
  const monthFull = ['January', 'February', 'March', 'April', 'May', 'June',
                     'July', 'August', 'September', 'October', 'November', 'December'];

  // Helper to format as ISO
  function toISO(year, month, day) {
    return `${year}-${String(month + 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
  }

  // Helper to format friendly display
  function toDisplaySingle(year, month, day) {
    return `${monthFull[month]} ${day}, ${year}`;
  }

  function toDisplaySameMonth(year, month, startDay, endDay) {
    return `${monthFull[month]} ${startDay}-${endDay}, ${year}`;
  }

  function toDisplayCrossMonth(year, startMonth, startDay, endMonth, endDay) {
    return `${monthFull[startMonth]} ${startDay} - ${monthFull[endMonth]} ${endDay}, ${year}`;
  }

  // 2. Try US numeric format first: M/D/YYYY or MM/DD/YYYY or M/D/YY
  const usMatch = clean.match(/^(\d{1,2})\/(\d{1,2})\/(\d{2,4})$/);
  if (usMatch) {
    let month = parseInt(usMatch[1]) - 1; // 0-indexed
    const day = parseInt(usMatch[2]);
    let year = parseInt(usMatch[3]);
    if (year < 100) year += (year < 50 ? 2000 : 1900);

    if (month >= 0 && month <= 11 && day >= 1 && day <= 31) {
      const iso = toISO(year, month, day);
      return {
        display: toDisplaySingle(year, month, day),
        isoStart: iso,
        isoEnd: iso
      };
    }
  }

  // 3. Try cross-month range: "July 31 - August 3, 2025"
  const crossMonthMatch = clean.match(/(\w+)\s+(\d{1,2})\s*[-–—]\s*(\w+)\s+(\d{1,2}),?\s*(\d{4})/i);
  if (crossMonthMatch) {
    const startMonth = monthNames[crossMonthMatch[1].toLowerCase()];
    const startDay = parseInt(crossMonthMatch[2]);
    const endMonth = monthNames[crossMonthMatch[3].toLowerCase()];
    const endDay = parseInt(crossMonthMatch[4]);
    const year = parseInt(crossMonthMatch[5]);

    if (startMonth !== undefined && endMonth !== undefined) {
      return {
        display: toDisplayCrossMonth(year, startMonth, startDay, endMonth, endDay),
        isoStart: toISO(year, startMonth, startDay),
        isoEnd: toISO(year, endMonth, endDay)
      };
    }
  }

  // 4. Try same-month range: "January 17-18, 2026" or "June 12-28, 2025"
  const sameMonthMatch = clean.match(/(\w+)\s+(\d{1,2})\s*[-–—]\s*(\d{1,2}),?\s*(\d{4})/i);
  if (sameMonthMatch) {
    const month = monthNames[sameMonthMatch[1].toLowerCase()];
    const startDay = parseInt(sameMonthMatch[2]);
    const endDay = parseInt(sameMonthMatch[3]);
    const year = parseInt(sameMonthMatch[4]);

    if (month !== undefined) {
      return {
        display: toDisplaySameMonth(year, month, startDay, endDay),
        isoStart: toISO(year, month, startDay),
        isoEnd: toISO(year, month, endDay)
      };
    }
  }

  // 5. Try single date: "Jan 17, 2026" or "January 17, 2026"
  const singleMatch = clean.match(/(\w+)\s+(\d{1,2}),?\s*(\d{4})/i);
  if (singleMatch) {
    const month = monthNames[singleMatch[1].toLowerCase()];
    const day = parseInt(singleMatch[2]);
    const year = parseInt(singleMatch[3]);

    if (month !== undefined) {
      const iso = toISO(year, month, day);
      return {
        display: toDisplaySingle(year, month, day),
        isoStart: iso,
        isoEnd: iso
      };
    }
  }

  // 6. Try native Date parsing as fallback for other formats
  const d = new Date(clean);
  if (!isNaN(d.getTime())) {
    const iso = toISO(d.getFullYear(), d.getMonth(), d.getDate());
    return {
      display: toDisplaySingle(d.getFullYear(), d.getMonth(), d.getDate()),
      isoStart: iso,
      isoEnd: iso
    };
  }

  // 7. Imprecise dates (Spring 2025, Summer 2024, TBD) - keep original, no ISO
  return { display: clean, isoStart: "", isoEnd: "" };
}

/**
 * Endpoint for Web UI to submit manual share link.
 */
function processLink(id, url) {
  try {
    const updated = updateLinkInSheet(id, url);
    return { success: updated };
  } catch (e) {
    return { success: false, error: e.toString() };
  }
}

function createAlbum(title) {
  const url = `${PHOTOS_API_BASE}/albums`;
  const options = {
    method: "POST",
    headers: { Authorization: `Bearer ${ScriptApp.getOAuthToken()}` },
    contentType: "application/json",
    payload: JSON.stringify({ album: { title: title } })
  };
  const response = UrlFetchApp.fetch(url, options);
  return JSON.parse(response.getContentText());
}

/**
 * Updates the spreadsheet with a new album entry.
 * Column order: Event Name | Event Date | Start Date (ISO) | End Date (ISO) | Album URL | shortcode | Thumbnail URL | Album ID
 *
 * @param {string} title - Event name
 * @param {Object} dateInfo - { display, isoStart, isoEnd } from normalizeDate()
 * @param {string} link - Album URL (or "PENDING")
 * @param {string} id - Shortcode
 * @param {string} albumId - Google Photos Album ID
 */
function updateSpreadsheet(title, dateInfo, link, id, albumId) {
  const sheet = getGallerySheet();
  // Append as: Event Name, Event Date (display), Start Date (ISO), End Date (ISO), Album URL, shortcode, Thumbnail URL, Album ID
  sheet.appendRow([
    title,
    dateInfo.display || "",
    dateInfo.isoStart || "",
    dateInfo.isoEnd || "",
    link,
    id,
    "",
    albumId || ""
  ]);
  SpreadsheetApp.flush();
}

function updateLinkInSheet(id, url) {
  const sheet = getGallerySheet();
  const data = sheet.getDataRange().getValues();
  const headers = data[0].map(h => h.toString().toLowerCase().trim());

  // Valid logic based on user provided headers: "shortcode" and "Album URL"
  let idCol = headers.indexOf("shortcode"); // Exact match preference
  if (idCol === -1) idCol = headers.findIndex(h => h.includes("shortcode"));
  if (idCol === -1) idCol = headers.findIndex(h => h.includes("id") && !h.includes("album")); // Fallback legacy

  const urlCol = headers.findIndex(h => (h.includes("url") || h.includes("link")) && !h.includes("thumbnail"));

  console.log(`[DEBUG] Found Columns - ID: ${idCol}, URL: ${urlCol}. Search ID: "${id}"`);

  if (idCol === -1 || urlCol === -1) {
    console.error(`[DEBUG] Missing columns. validID: ${idCol !== -1}, validURL: ${urlCol !== -1}`);
    return false;
  }

  const targetId = String(id).trim();

  for (let i = 1; i < data.length; i++) {
    const val = String(data[i][idCol]).trim();
    if (val === targetId) {
      sheet.getRange(i + 1, urlCol + 1).setValue(url);
      console.log(`[DEBUG] Updated row ${i + 1}`);
      return true;
    }
  }
  console.warn(`[DEBUG] ID "${targetId}" not found in ${data.length} rows.`);
  return false;
}

function getGallerySheet() {
  const ss = SpreadsheetApp.openById(SPREADSHEET_ID);
  return ss.getSheetByName(SHEET_NAME) || ss.getSheets()[0];
}

/**
 * Triggered function to fetch thumbnails for albums with share links.
 */
function refreshThumbnails() {
  const sheet = getGallerySheet();
  const data = sheet.getDataRange().getValues();
  const headers = data[0].map(h => h.toLowerCase());
  const linkCol = headers.findIndex(h => (h.includes("link") || h.includes("url") || h.includes("album")) && !h.includes("thumbnail") && !h.includes("id") && !h.includes("shortcode"));
  const thumbCol = headers.findIndex(h => h.includes("thumbnail"));
  const albumIdCol = headers.findIndex(h => h.includes("album id") || h.includes("album_id"));

  if (linkCol === -1 || thumbCol === -1) {
    console.error("Missing columns. Required: Link (not thumbnail), Thumbnail.");
    return;
  }

  let updateCount = 0;
  for (let i = 1; i < data.length; i++) {
    const link = data[i][linkCol];
    const thumb = data[i][thumbCol];
    let albumId = (albumIdCol !== -1) ? data[i][albumIdCol] : null;

    // Check if we need a thumbnail: valid link, not pending, and currently empty/broken
    const needsRefetch = !thumb || (thumb.toString().length < 20);

    if (link && (link.includes("photos.app.goo.gl") || link.includes("photos.google.com")) && needsRefetch) {
      try {
        console.log(`[REFRESH] Processing: "${data[i][0]}"`);
        let thumbUrl = null;
        let discoveredAlbumId = null;

        // 1. Try to find/use Album ID
        if (!albumId || albumId.length < 5) {
          // Try to extract from link via redirect/scraping
          albumId = discoverAlbumIdFromLink(link);
          if (albumId) {
            discoveredAlbumId = albumId;
            console.log(`  -> Discovered Album ID: ${albumId}`);
          }
        }

        // 2. Try API (with logo avoidance)
        if (albumId) {
          thumbUrl = fetchThumbnailViaApi(albumId);
        }

        // 3. Fallback to scraping
        if (!thumbUrl) {
          thumbUrl = fetchThumbnailUrl(link);
        }

        if (thumbUrl) {
          sheet.getRange(i + 1, thumbCol + 1).setValue(thumbUrl);
          // If we found a new Album ID, save it to the sheet too!
          if (discoveredAlbumId && albumIdCol !== -1) {
            sheet.getRange(i + 1, albumIdCol + 1).setValue(discoveredAlbumId);
          }
          updateCount++;
        }
      } catch (e) {
        console.warn(`Failed to process ${link}: ${e.toString()}`);
      }
    }
  }
  console.log(`Refresh complete. Updated ${updateCount} thumbnails.`);
}

/**
 * Tries to extract the internal Album ID or Share Token from a link.
 */
function discoverAlbumIdFromLink(shareLink) {
  try {
    const response = UrlFetchApp.fetch(shareLink, {
      muteHttpExceptions: true,
      followRedirects: true,
      headers: { 'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36' }
    });

    const html = response.getContentText();

    // Extract final URL from og:url meta tag (since HTTPResponse.getUrl() doesn't exist)
    const ogUrlMatch = html.match(/<meta property="og:url" content="([^"]+)"/);
    const finalUrl = ogUrlMatch ? ogUrlMatch[1] : shareLink;

    console.log(`   Original: ${shareLink}`);
    console.log(`   Redirected to: ${finalUrl}`);

    // Try multiple patterns to extract the share token/album ID

    // Pattern 1: /share/AF1Qip... (most common for shared albums)
    let match = finalUrl.match(/\/share\/([A-Za-z0-9_-]+)/);
    if (match && match[1]) {
      console.log(`   Found via /share/ pattern: ${match[1]}`);
      return match[1];
    }

    // Pattern 2: ?key=... (alternative share format)
    match = finalUrl.match(/[?&]key=([A-Za-z0-9_-]+)/);
    if (match && match[1]) {
      console.log(`   Found via ?key= pattern: ${match[1]}`);
      return match[1];
    }

    // Pattern 3: Extract from the HTML content itself
    // (html already fetched above for og:url extraction)

    // Look for data-album-id or similar attributes
    match = html.match(/data-album-id=["']([A-Za-z0-9_-]+)["']/);
    if (match && match[1]) {
      console.log(`   Found via data-album-id: ${match[1]}`);
      return match[1];
    }

    // Look for album ID in JSON data embedded in the page
    match = html.match(/"([A-Z0-9]{20,})"/);  // Long alphanumeric IDs
    if (match && match[1] && match[1].length >= 20) {
      console.log(`   Found via JSON pattern: ${match[1]}`);
      return match[1];
    }

    console.log(`   ⚠️ No Album ID pattern matched`);
    return null;
  } catch (e) {
    console.log(`   ⚠️ Error: ${e.toString()}`);
    return null;
  }
}

/**
 * official way via Google Photos API
 */
function fetchThumbnailViaApi(albumId) {
  try {
    // 1. Try standard Album get
    let url = `${PHOTOS_API_BASE}/albums/${albumId}`;
    const options = {
      method: "GET",
      headers: { Authorization: `Bearer ${ScriptApp.getOAuthToken()}` },
      muteHttpExceptions: true
    };

    let response = UrlFetchApp.fetch(url, options);

    // 2. Fallback to SharedAlbum get if standard fails
    if (response.getResponseCode() !== 200) {
      url = `${PHOTOS_API_BASE}/sharedAlbums/${albumId}`;
      response = UrlFetchApp.fetch(url, options);
    }

    if (response.getResponseCode() === 200) {
      const album = JSON.parse(response.getContentText());
      let coverUrl = album.coverPhotoBaseUrl;
      const coverId = album.coverPhotoMediaItemId;

      if (coverUrl) return coverUrl + "=s400";
    }
  } catch (e) {
    console.error("fetchThumbnailViaApi Error: " + e.toString());
  }
  return null;
}

/**
 * Basic thumbnail extraction logic (translated from Python script logic).
 */
function fetchThumbnailUrl(shareLink) {
  try {
    const response = UrlFetchApp.fetch(shareLink, {
      muteHttpExceptions: true,
      followRedirects: true,
      headers: {
        'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36'
      }
    });

    if (response.getResponseCode() !== 200) return null;
    const html = response.getContentText();

    // Extract final URL from og:url meta tag (since HTTPResponse.getUrl() doesn't exist)
    const ogUrlMatch = html.match(/<meta property="og:url" content="([^"]+)"/);
    const finalUrl = ogUrlMatch ? ogUrlMatch[1] : shareLink;

    // A. ALBUM ID REDIRECT (Best)
    const albumIdMatch = finalUrl.match(/\/share\/([A-Za-z0-9_-]+)/);
    if (albumIdMatch && albumIdMatch[1]) {
      const apiResult = fetchThumbnailViaApi(albumIdMatch[1]);
      if (apiResult) return apiResult;
    }

    // B. OG:IMAGE (Reliable Cover)
    // We prioritize this because og:image is specifically set by Google to the album cover.
    const ogMatch = html.match(/<meta property="og:image" content="([^"]+)"/);
    if (ogMatch && ogMatch[1]) {
      let url = ogMatch[1];
      // If it's a typical LH3 link, ensure we get a decent size but keep it "photo-flavored"
      if (url.includes("googleusercontent.com")) {
        if (url.includes("=")) url = url.split('=')[0];
        return url + "=s400";
      }
      return url; // Return as-is if it's already a complex signed URL
    }

    // C. REGEX FALLBACK (Desperate)
    // If OG:IMAGE failed, look for "p/" or "pw/" links that are long enough to be photos.
    // We EXCLUDE shorter ones or common UI asset patterns.
    const imgRegex = /https:\/\/lh3\.googleusercontent\.com\/(?:p|pw)\/([A-Za-z0-9_-]{100,})/g;
    let match;
    const candidates = [];
    while ((match = imgRegex.exec(html)) !== null) {
      candidates.push(match[0]);
    }

    if (candidates.length > 0) {
      // Pick the first one that appears, as it's usually the main content photo
      let best = candidates[0];
      if (best.includes("=")) best = best.split('=')[0];
      return best + "=s400";
    }

  } catch (e) {
    console.error("fetchThumbnailUrl Error: " + e.toString());
  }
  return null;
}
