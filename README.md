# browser-bridge

Exposes browser tabs (Zen, Firefox, etc.) to local scripts via a small HTTP API.

## Why

Google doesn't provide a native macOS app for YouTube Music. This project was built to fill that gap.

## Architecture

```
script / Raycast
     │
     │ HTTP (localhost:4625)
     ▼
 Go binary  ←──── native messaging (stdin/stdout) ────→  extension/handler.js
                                                                │
                                                         browser.tabs API
```

- **`extension/`** — a WebExtension installed in your browser. It has access to `browser.tabs` and communicates with the Go binary via native messaging.
- **Go binary** — acts as the native messaging host. Bridges HTTP requests to commands sent to the extension.

## HTTP API

| Method | Endpoint              | Description                                   |
| ------ | --------------------- | --------------------------------------------- |
| GET    | `/list_tabs`          | Returns all open tabs as JSON                 |
| GET    | `/activate_tab/<id>`  | Switches to the tab with the given numeric ID |
| GET    | `/open_url?url=<url>` | Opens a URL in a new tab                      |

### Tab object

```json
{
  "id": "1.42",
  "title": "YouTube Music",
  "url": "https://music.youtube.com"
}
```

The `id` format is `window_id.tab_id`, use the `tab_id` part for `/activate_tab/`.

## Setup

### 1. Build

```bash
go build .
```

### 2. Register the native messaging host

Run the setup script. It builds the binary if needed and installs the manifest into `~/Library/Application Support/Mozilla/NativeMessagingHosts/`:

```bash
./setup.sh
```

### 3. Install the extension

In Zen/Firefox, go to `about:debugging` → "This Firefox" → "Load Temporary Add-on" and select `extension/manifest.json`.

## Usage example

Check if YouTube Music is open, switch to it or open it, then bring the browser to the foreground. See the full [Raycast script](https://github.com/Fuzznimp/dotfiles/blob/main/.config/raycast/scripts/youtube-music.sh).

```bash
TAB=$(curl -s http://localhost:4625/list_tabs | jq -r '.[] | select(.url | contains("music.youtube.com")) | .id' | head -1)

if [ -n "$TAB" ]; then
  ID=$(echo "$TAB" | cut -d. -f2)
  curl -s "http://localhost:4625/activate_tab/$ID"
else
  curl -s "http://localhost:4625/open_url?url=https://music.youtube.com"
fi

open -a "Zen"
```

## Credits

Architecture and native messaging protocol inspired by [brotab](https://github.com/balta2ar/brotab).
