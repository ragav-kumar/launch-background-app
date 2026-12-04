# launch-background-app

> **Disclaimer:** This repository is vibe coded. It was written with an AI coding assistant and has only been lightly reviewed. Treat it as a throwaway proof of concept, not production code.

Proof of concept: a web page launches a local Windows program through a custom URL protocol (`launch-poc://`), and the program sends messages back to the page.

```
┌──────────────────────┐  1. navigate to launch-poc://123456   ┌──────────┐
│ React app (browser)  │ ─────────────────────────────────────▶ │ Windows  │
│ http://localhost:5173│                                        └────┬─────┘
│                      │                                             │ 2. registry lookup:
│                      │                                             │    HKCU\Software\Classes\launch-poc
│                      │  3. EventSource → http://127.0.0.1:17321    ▼
│                      │ ◀────────────────────────────────────▶ ┌──────────────────────┐
│  <p>messages</p>     │  4. three messages, one per second     │ background_app.exe   │
└──────────────────────┘                                        │ "launch-poc://123456"│
                                                                │ → background_app_log.txt
                                                                │ 5. exits             │
                                                                └──────────────────────┘
```

## Layout

| Path | What it is |
|------|------------|
| `web/` | React app (Vite). One **Launch** button and one `<p>` showing status and received messages. |
| `background_app/` | Go program that builds to `background_app.exe`. |
| `background_app/remove_association.reg` | Double-click to remove the protocol association. |

## Requirements

- Windows 10/11 (to run the demo).
- [Go](https://go.dev/dl/) 1.21+ to build `background_app.exe` (can be built on Windows, Linux or macOS).
- [Node.js](https://nodejs.org/) 20.19+ for the React app.
- A Chromium-based browser or Firefox.

## Running the demo

### 1. Build the background app

On Windows (PowerShell):

```powershell
cd background_app
.\build.ps1
```

On Linux/macOS (cross-compile, then copy the exe to Windows):

```sh
./background_app/build.sh
```

Either produces `background_app/background_app.exe`. It is built as a GUI app (`-H=windowsgui`), so no console window flashes when the browser launches it; all output goes to message boxes or the log file.

### 2. Register the protocol

Put `background_app.exe` wherever you want it to live, then double-click it (or run it with no arguments). It asks:

> Associate the launch-poc:// protocol with this application?

Click **Yes**. This writes these registry keys under **HKEY_CURRENT_USER** (current user only, no admin rights needed):

```
HKCU\Software\Classes\launch-poc
    (Default)      = "URL:Launch POC Protocol"
    URL Protocol   = ""
HKCU\Software\Classes\launch-poc\DefaultIcon
    (Default)      = "C:\path\to\background_app.exe",0
HKCU\Software\Classes\launch-poc\shell\open\command
    (Default)      = "C:\path\to\background_app.exe" "%1"
```

The `URL Protocol` value is what marks the key as a URL scheme handler. The `command` value tells Windows to start the exe with the full URL (`%1`) as its first argument. The registered path is the exe's location at registration time, so if you move the exe, run it again to re-register. `background_app.exe --register` registers without asking.

### 3. Start the React app

```sh
cd web
npm install
npm run dev
```

Open http://localhost:5173.

### 4. Click Launch

1. The page picks a random number and sets `window.location.href = "launch-poc://<number>"`. Navigating to an external protocol does not leave the page; the browser hands the URL to Windows.
2. The browser asks something like *"Open background_app.exe?"*. Click **Open**. Chrome/Edge offer a checkbox to always allow this for `localhost`.
3. Windows looks up `HKCU\Software\Classes\launch-poc\shell\open\command` and runs `background_app.exe "launch-poc://<number>/"`. Browsers may add a trailing `/`; the app extracts the digits.
4. The app starts a small HTTP server on `127.0.0.1:17321` and waits up to 20 seconds for the page to connect.
5. Meanwhile, the page keeps trying to open a [Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events) connection (`EventSource`) to `http://127.0.0.1:17321/events` every 500 ms for up to 30 seconds. Before the app starts, these attempts fail; that is expected.
6. Once connected, the app sends three messages, one per second, each containing the number:
   ```
   Message 1 of 3 from background_app: number = 123456
   ```
   The page shows each one in the `<p>` tag.
7. The app appends each message, with a timestamp, to `background_app_log.txt` in the **same folder as the exe**. The file is created if it doesn't exist. Example:
   ```
   2026-12-04 03:36:20.343  Launched with "launch-poc://602234/" (number 602234)
   2026-12-04 03:36:21.546  Sent: Message 1 of 3 from background_app: number = 602234
   2026-12-04 03:36:22.546  Sent: Message 2 of 3 from background_app: number = 602234
   2026-12-04 03:36:23.546  Sent: Message 3 of 3 from background_app: number = 602234
   2026-12-04 03:36:23.547  Exiting
   ```
8. The app sends a final `done` event, shuts the server down and exits. The page closes its connection.

If the page never connects (for example, the tab was closed), the app still writes the three messages to the log (marked `Unsent`) after 20 seconds and exits. Errors, such as the port already being in use, are also written to the log.

### Why Server-Sent Events?

The browser can't accept incoming connections, so the background app has to be the server and the page has to connect to it. SSE is plain HTTP, one-way (app → page), and needs no libraries on either side. The server sends `Access-Control-Allow-Origin: *` so the page on `localhost:5173` can read it. A WebSocket would work the same way if two-way messaging were needed.

## Removing the association after the demo

Use any one of these:

- **Run the exe:** `background_app.exe --unregister`
- **Registry file:** double-click `background_app/remove_association.reg` and confirm.
- **Command line:**
  ```cmd
  reg delete HKCU\Software\Classes\launch-poc /f
  ```

Then delete `background_app.exe` and `background_app_log.txt`.

If you ticked "Always allow" in Chrome/Edge, that per-site permission is stored separately by the browser. Removing the registry key is enough to stop anything being launched, but to clear the browser setting too, go to `chrome://settings/content/siteDetails?site=http://localhost:5173` (or `edge://` in Edge) and reset permissions.

## Command-line reference

| Command | Effect |
|---------|--------|
| `background_app.exe` | Prompt to associate `launch-poc://` with this exe |
| `background_app.exe --register` | Associate without prompting |
| `background_app.exe --unregister` | Remove the association |
| `background_app.exe launch-poc://<n>` | What Windows runs on a protocol launch; the demo flow above |

## Notes and limitations

- Port `17321` is fixed in both `background_app/launch.go` and `web/src/App.jsx`. Change both together if it conflicts.
- Only the first page to connect receives the messages; other connections get a `busy` reply.
- Any local page can connect to `127.0.0.1:17321` while the app is running, and any website can trigger `launch-poc://` links (the browser still asks for confirmation). That's acceptable for a demo, but a real app should validate the input and restrict `Access-Control-Allow-Origin`.
