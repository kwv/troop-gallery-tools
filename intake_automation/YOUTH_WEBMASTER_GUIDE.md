# Youth Webmaster Guide: Gallery Bot ⚜️

This guide explains how to use the **Gallery Bot** to create and share new photo albums for the Troop Gallery.

## 🚀 Quick Start Workflow

```mermaid
sequenceDiagram
    participant Webmaster as Youth Webmaster
    participant Bot as Gallery Bot
    participant Photos as Google Photos
    participant Sheet as Master Spreadsheet

    Webmaster->>Bot: /new "Event Name" "Date"
    Bot->>Photos: Creates Empty Album
    Bot->>Sheet: Logs "PENDING" entry
    Bot-->>Webmaster: "Album Created! ID: a1b2" + Owner Link
    
    Webmaster->>Bot: /link a1b2 https://photos.app.goo.gl/...
    
    Bot->>Sheet: Updates "PENDING" with Share Link
    Bot-->>Webmaster: "🚀 Link Captured! View at the gallery"
```

---

## 💬 Commands

### 1. Create a New Album
Use this to scaffold a new event.
- **Command**: `/new "[Event Name]" "[Date]"`
- **Example**: `/new "Philmont 2025" "July 12-28, 2025"`
- **Note**: Always put quotes around the name and date.

### 2. Submit the Share Link
Use this once you have generated the "Create Link" sharing URL in Google Photos.
- **Command**: `/link [ID] [URL]`
- **Example**: `/link a1b2 https://photos.app.goo.gl/XYZ123`

### 3. Alternative: Web Interface
If GroupMe is unavailable, you can use the Web Interface.

The link to the **Web App** is stored in the **"Troop Webmaster Dashboard"** Google Doc on our Shared Drive.

1.  Open the [Troop Webmaster Dashboard](#) (Ask your Adult Webmaster for access).
2.  Click the **"Launch Gallery Creator"** link.
3.  Follow the on-screen instructions.
- Follow the on-screen instructions to create or link albums.

---

## 🛠️ Troubleshooting & Maintenance

### ❌ How to remove "Bad" or Duplicate Records
If you make a mistake or a command fails halfway, you must clean it up manually in the **Master Spreadsheet**:
1. Open the [Master Spreadsheet]([YOUR_SPREADSHEET_URL]).
2. Find the row with the incorrect data.
3. **Right-click** the row number and select **Delete Row**. 
    - *Warning: Deleting a row is permanent! Make sure it's the right one.*

### 🖼️ Thumbnails aren't showing up
- **Note**: Thumbnails will only appear **after** someone has uploaded a photo to the album.
- The bot fetches thumbnails automatically **weekly** (every Sunday night). 

### ❓ Bot isn't responding
- Try typing `/ping`. If the bot doesn't reply "Pong!", it might be offline or undergoing maintenance. Notify the Scoutmaster or Adult Webmaster.

---

## 💡 Best Practices
- **Naming**: Use descriptive event names (e.g., "Scouting for Food" instead of just "SFF").
- **Double-Check**: Ensure you are creating the **Share Link** (anyone with the link can view), not just copying the URL from your browser's address bar.
