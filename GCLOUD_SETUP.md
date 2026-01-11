# Google Cloud Project Setup

You need to perform these steps once to give your Apps Script permission to talk to Google Photos.

### 1. Create the Project
1.  Go to the [Google Cloud Console](https://console.cloud.google.com/).
2.  Click the project dropdown at the top and select **New Project**.
3.  Name it `Troop Gallery Automation` and ensure it's under your **Troop Organization**.

### 2. Enable the API
1.  In the sidebar, go to **APIs & Services** > **Library**.
2.  Search for **"Google Photos Library API"**.
3.  Click **Enable**.
    - *Tip: You can find a direct link to this page in the **Troop Webmaster Dashboard** doc.*

### 3. Configure OAuth Consent Screen
1.  Go to **APIs & Services** > **OAuth consent screen**.
2.  User Type: Select **Internal** (This ensures only troop members can run it).
3.  App name: `Troop Gallery Setup`.
4.  User support email: (Select your email).
5.  **Scopes**: Click **Add or Remove Scopes**.
    - If you don't see "Google Photos Library API" in the list, scroll to the bottom of the sidebar.
    - Under **"Manually add scopes"**, paste these URIs one by one and click **Add to table**:
        - `https://www.googleapis.com/auth/photoslibrary.appendonly`
        - `https://www.googleapis.com/auth/spreadsheets`
        - `https://www.googleapis.com/auth/script.external_request`
    - Click **Update** at the bottom.

### 4. Create Credentials
1.  Go to **APIs & Services** > **Credentials**.
2.  Click **Create Credentials** > **OAuth client ID**.
3.  Application type: **Web application**.
4.  Name: `Apps Script Client`.
5.  **DO NOT** worry about URIs for now, just click **Create**.
6.  Copy your **Client ID** and **Client Secret**—you will need these in the Apps Script stage.

### 5. Link to Apps Script
1.  Go to the [Apps Script Dashboard](https://script.google.com/).
2.  Click the **Settings** (gear icon) on the left of your script project.
3.  Under **Google Cloud Platform (GCP) Project**, click **Change Project**.
4.  Enter the **Project Number**.
    - **Where to find it**: This is stored in the **Troop Webmaster Dashboard** doc.
    - (Alternatively, find it on the [Google Cloud Dashboard](https://console.cloud.google.com/home/dashboard) under "Project info").
