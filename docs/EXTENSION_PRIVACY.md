# VivaZipline Download Catcher — Privacy Policy

VivaZipline Download Catcher connects your web browser exclusively to the **VivaZipline Download Manager** desktop application running on **your own computer**. It communicates only via:
- Browser Native Messaging (`app.vivazipline.host`), or
- A paired local-only HTTP bridge (`http://127.0.0.1:17890`) signed with a local per-browser key.

The extension operates zero external servers, collects no analytics or telemetry, displays no ads, and loads no remote code.

## Data Processed Locally
- **Links and Media URLs:** Processed only when you trigger "Download with VivaZipline", use the `Alt+Click` / `Alt+Shift+Z` shortcut, paste a link in the popup, or click a detected video stream entry.
- **Detected Media Streams per Tab:** Temporary video/audio manifest metadata (URL, title, `Referer`, `Origin`, `User-Agent`) held in browser session storage for open tabs and cleared automatically when tabs or the browser close.
- **Browser Downloads (Optional):** Only when "Take over browser downloads" is enabled (off by default), intercepts qualifying downloads and passes request headers/form metadata directly to your local VivaZipline desktop app.
- **Cookies:** Read locally only for the exact download URL you send to VivaZipline so authenticated downloads work from your active browser session or private/container tab. Private-window downloads are marked `private` in VivaZipline and not persisted after completion.

## Permissions Justification
- `downloads`: Intercept downloads when takeover is enabled, and return dismissed downloads back to the browser.
- `cookies`: Include session cookies with the specific file URL sent to VivaZipline.
- `webRequest` (`webRequestBlocking`, `webRequestFilterResponse` on Firefox): Inspect media stream manifests and original request headers/POST metadata of intercepted downloads.
- `declarativeNetRequestWithHostAccess` (Chrome/Edge): Preserve player `Referer`/`Origin` headers when reading stream playlists.
- `contextMenus`: Provide right-click "Download with VivaZipline" actions for links and media.
- `storage` & `alarms`: Store local settings copy, pairing keys, and periodic local health checks with the desktop app.
- `nativeMessaging`: Launch or wake the local VivaZipline desktop application when requested by user action.
- `<all_urls>`: Support download catching and media detection on websites you visit.
