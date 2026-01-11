# Gallery Automation ⚜️🤖

A comprehensive suite of tools for managing the Troop Photo Gallery, featuring automated album creation, GroupMe integration, and a responsive web frontend.  Our troop uses a non-profit Google account that allows us to have a common troop drive, host the gallery, and use the Google Photos API.

## 📂 Project Structure

- **[`intake_automation/`](./intake_automation/)**: The engine of the project. A Google Apps Script that powers the GroupMe bot and web form for creating new albums.
- **[`site_widget/`](./site_widget/)**: The frontend. A standalone HTML/JS widget that embeds into the troop website to display the gallery grid.

## 🚀 Key Features
- **GroupMe Bot**: Create albums with `/new` and `/link` commands directly from chat.
- **Auto-Thumbnails**: Background script that automatically fetches and caches album covers.
- **Master Database**: All data is centrally managed in a single Google Sheet.
- **Youth-Friendly**: Includes a [Youth Webmaster Guide](./intake_automation/YOUTH_WEBMASTER_GUIDE.md) for Scout historians.

## 🛠️ Setup Overview
1.  **Spreadsheet**: Set up the Master Gallery Sheet with columns for `Event`, `Date`, `Link`, `Thumbnail`, and `ID`.
2.  **Apps Script**: Deploy the code in `intake_automation/` as a Web App.
    - **Configuration**: Go to **Project Settings > Script Properties** and add:
        - `SPREADSHEET_ID`: The ID of your Master Gallery Sheet.
        - `BOT_ID`: The Bot ID from GroupMe (see below).
        - `TROOP`: (Optional) Your Troop number (e.g., "Troop 123") for the Web App title.
3.  **GCP**: Link the script to a Google Cloud Project with the Photos Library API enabled.
4.  **GroupMe**: Create a bot at [dev.groupme.com](https://dev.groupme.com) and point it to your script URL.

## 📊 Master Spreadsheet Format
The automation expects a Google Sheet named **"gallery"** with the following column structure (Header row is required):

| Column | Header Name | Description |
| :--- | :--- | :--- |
| **A** | **Event Name** | Title of the event (e.g., "Summer Camp 2025"). |
| **B** | **Date** | Date string (e.g., "July 12, 2025" or "2025-07-12"). Used for sorting. |
| **C** | **Share Link** | Public Google Photos link (`https://photos.app.goo.gl/...`). |
| **D** | **Thumbnail** | Direct image URL for the card cover (Auto-filled by the automated `refreshThumbnails` script). |
| **E** | **Friendly ID** | Short 5-char ID for bot commands (e.g., `a1b2c`). |
| **F** | **Album ID** | Internal Google Photos ID (Hidden, used for API). |

---
*Maintained by the Webmaster Team.*
