# Intake Automation (Gallery Bot) 🤖

This directory contains the code for the **Gallery Bot**, which automates the creation and sharing of Google Photos albums.



## 📁 File Structure
- `Code.gs`: The core logic (GroupMe webhooks, Photos API, ID Generation).
- `Index.html`: The fallback web UI for manual provisioning.
- `appsscript.json`: Manifest with required OAuth scopes.
- `YOUTH_WEBMASTER_GUIDE.md`: Instructions for Scouts on how to use the bot.


## 🚀 Setup & Deployment
1. **GCP Linking**: Your Apps Script **must** be linked to a Standard Google Cloud Project with the **Google Photos Library API** enabled. (See [GCLOUD_SETUP.md](../GCLOUD_SETUP.md)).
2. **Script Properties**: In Apps Script **Project Settings**, add a Property:
   - `BOT_ID`: Your GroupMe Bot ID (from dev.groupme.com).
3. **Authorization**: Run the `diagnose()` function in the editor once to grant permissions.
4. **Deploy**:
   - Type: **Web App**
   - Execute as: **Me**  (this needs to be our pictures@troop account)
   - Who has access: **Anyone**
5. **GroupMe Callback**: Copy the Web App URL and paste it as the **Callback URL** in your GroupMe Bot settings.

## ⚙️ Maintenance & Automation
- **Thumbnail Refresh**: The thumbnail scraper runs on a timer. To set this up, select the `createTriggers` function in the Apps Script editor and click **Run**.
- **Adjusting Interval**: To change how often it runs, go to the **Triggers** sidebar (clock icon), edit the existing trigger, and change "Every hour" to your preferred interval.

## 💬 Usage
Follow the [Youth Webmaster Guide](./YOUTH_WEBMASTER_GUIDE.md) for command instructions.

---

*Tip: You can find a direct link to this page in the **Troop Webmaster Dashboard** doc.*

