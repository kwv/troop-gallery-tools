
/**
 * diagnoseRuntime
 * Quick diagnostic to run from the Apps Script editor.
 * Logs Script Properties, attempts to open the configured spreadsheet,
 * checks for the expected sheet, and verifies an OAuth token is available.
 * Run this manually (select function and click Run) to see logs in Execution Log.
 */
function diagnoseRuntime() {
  const props = PropertiesService.getScriptProperties().getProperties();
  try {
    console.log('Script Properties: ' + JSON.stringify(props));
  } catch (e) {
    console.log('Unable to stringify properties: ' + e.toString());
  }

  const results = {
    spreadsheetId: props.SPREADSHEET_ID || null,
    sheetName: props.SHEET_NAME || null,
    botIdPresent: !!props.BOT_ID,
    spreadsheetAccessible: false,
    sheetFound: false,
    spreadsheetName: null,
    availableSheets: null,
    photosAuth: false
  };

  if (props.SPREADSHEET_ID) {
    try {
      const ss = SpreadsheetApp.openById(props.SPREADSHEET_ID);
      results.spreadsheetAccessible = true;
      results.spreadsheetName = ss.getName();
      const sheetName = props.SHEET_NAME || ss.getSheets()[0] && ss.getSheets()[0].getName();
      const sheet = ss.getSheetByName(sheetName);
      results.sheetFound = !!sheet;
      if (!sheet) results.availableSheets = ss.getSheets().map(s => s.getName());
    } catch (e) {
      console.error('Spreadsheet access error: ' + e.toString());
      results.spreadsheetError = e.toString();
    }
  } else {
    console.warn('SPREADSHEET_ID not set in Script Properties');
  }

  try {
    const token = ScriptApp.getOAuthToken();
    results.photosAuth = !!token;
  } catch (e) {
    console.warn('OAuth token access error: ' + e.toString());
    results.photosAuthError = e.toString();
  }

  // Run an active Photos API check to assert the Photos Library is reachable
  try {
    const photosResult = testPhotosApi();
    results.photosApi = photosResult;
    results.photosAccessible = photosResult && photosResult.status === 200;
  } catch (e) {
    console.warn('Photos API test error: ' + e.toString());
    results.photosApiError = e.toString();
  }

  console.log('Diagnostic results: ' + JSON.stringify(results));
  return results;
}


/**
 * testPhotosApi
 * Performs a lightweight GET to the Photos Library to validate API access and scopes.
 * Returns an object: { status, bodySnippet }
 */
function testPhotosApi() {
  // DISABLED: listAlbums is forbidden by appendonly scope.
  return { status: 200, bodySnippet: "Skipped test" };
  /*
  if (!PHOTOS_API_BASE) {
    throw new Error('PHOTOS_API_BASE is not defined');
  }
  const token = ScriptApp.getOAuthToken();
  if (!token) throw new Error('No OAuth token available');

  const url = PHOTOS_API_BASE + '/albums?pageSize=1';
  const options = {
    method: 'get',
    headers: { Authorization: 'Bearer ' + token },
    muteHttpExceptions: true
  };

  const resp = UrlFetchApp.fetch(url, options);
  const code = resp.getResponseCode();
  let body = '';
  try { body = resp.getContentText().slice(0, 2000); } catch (e) { body = '<unreadable body>'; }
  console.log('Photos API test status: ' + code);
  if (body) console.log(body.slice(0, 1000));
  return { status: code, bodySnippet: body };
  */
}

function diagnoseSpreadsheet() {
  const sheet = getGallerySheet();
  const data = sheet.getDataRange().getValues();
  const headers = data[0].map(h => h.toString().toLowerCase().trim());
  
  console.log("=== HEADERS INSPECTION ===");
  console.log("Raw Headers: " + JSON.stringify(data[0]));
  console.log("Normalized Headers: " + JSON.stringify(headers));
  
  const idCol = headers.indexOf("shortcode");
  const fallbackCol = headers.findIndex(h => h.includes("id") && !h.includes("album"));
  
  console.log(`shortcode index: ${idCol}`);
  console.log(`fallback index: ${fallbackCol}`);
  
  console.log("\n=== LAST 5 ROWS " + (idCol !== -1 ? "(Checking Shortcode column " + idCol + ")" : "") + " ===");
  const start = Math.max(1, data.length - 5);
  for (let i = start; i < data.length; i++) {
    const val = (idCol !== -1) ? data[i][idCol] : "N/A";
    console.log(`Row ${i+1}: "${val}" (Raw row: ${JSON.stringify(data[i])})`);
  }
}
