# Plugin development guide

English | [简体中文](plugins.zh-CN.md)

YesPlayMusic ships with no online music service. Apart from local music, all music sources come from plugins. A plugin is a folder with a `plugin.json` manifest and a JavaScript module. The app runs plugins in its built-in QuickJS engine and shows the features provided by their exported functions.

The plugin protocol uses MyGo Music's field names, so existing MyGo plugins need few changes to port.

> Security: plugins can access declared websites and local app channels, read and write their own data directory, and start local programs if the user allows it. Only install plugins you trust. See [SECURITY.md](../SECURITY.md).

This guide follows `main` and covers the interfaces in 3.1.0, including `host.pid`, `host.ipc`, `host.files`, `host.cache.invalidate`, `testConnection`, scrobbling and playback-state callbacks, `host.player`, `host.ui`, `lyricsChanged`, and the ReplayGain fields on `AudioStream`. When targeting 3.0.0, see the [3.0.0 plugin guide](https://github.com/qier222/YesPlayMusic/blob/v3.0.0/docs/plugins.md) (in Chinese).

## Contents

- [Quick start](#quick-start)
- [Plugin locations](#plugin-locations)
- [Installing plugins](#installing-plugins)
  - [Updating plugins](#updating-plugins)
- [plugin.json](#pluginjson)
- [Runtime](#runtime)
- [Host API](#host-api)
- [Exported functions](#exported-functions)
- [Data structures](#data-structures)
  - [Image sizes](#image-sizes)
- [Errors](#errors)
- [Caching](#caching)
- [Limits](#limits)
- [Debugging](#debugging)

## Quick start

Create a folder named `hello` with these two files:

`plugin.json`

```json
{
  "id": "yourname.hello",
  "name": "Hello",
  "version": "0.1.0",
  "minAppVersion": "3.0.0",
  "main": "index.js",
  "permissions": { "network": ["example.com"] }
}
```

`index.js`

```js
const tracks = [
  {
    id: "1",
    name: "Hello World",
    artists: [{ id: "a1", name: "Example Artist" }],
    album: { id: "al1", name: "Example Album", imageUrl: "https://example.com/cover.jpg" },
    duration: 180000,
  },
];

export async function search({ query }) {
  return { tracks: tracks.filter((t) => t.name.toLowerCase().includes(query.toLowerCase())) };
}

export async function stream({ id }) {
  return { url: `https://example.com/audio/${id}.mp3`, type: "mp3" };
}
```

Put the folder in the plugin directory (see the next section; Settings → Plugins → Open Plugin Folder opens it for you). Click Reload, then select the plugin under Settings → Plugins → Music Source or use the avatar at the bottom of the sidebar. You can now find the sample song in Search and play it.

## Plugin locations

| System | Plugin directory | Plugin data |
| --- | --- | --- |
| macOS | `~/Library/Application Support/YesPlayMusic/plugins/<id>/` | `~/Library/Application Support/YesPlayMusic/plugin-data/<id>/` |
| Windows | `%APPDATA%\YesPlayMusic\plugins\<id>\` | `%APPDATA%\YesPlayMusic\plugin-data\<id>\` |
| Linux | `$XDG_DATA_HOME/YesPlayMusic/plugins/<id>/` (defaults to `~/.local/share/...`) | `$XDG_DATA_HOME/YesPlayMusic/plugin-data/<id>/` |

You can symlink the plugin folder into place during development. Folders whose names start with `.` are ignored.

## Installing plugins

Under Settings → Plugins → Install Plugin, paste any of these links:

| Link | What gets installed |
| --- | --- |
| `github.com/owner/repo` or `owner/repo` | The latest release's `.zip` asset; if there isn't one, the release source archive; if there is no release, the default branch |
| `github.com/owner/repo/releases/tag/v1.2.0` | That release |
| `github.com/owner/repo/tree/branch/subdir` | That folder at the given branch, tag or commit |
| `github.com/owner/repo/blob/branch/.../plugin.json` | The folder containing that manifest |
| Link ending in `.zip` | The archive is downloaded and unpacked; the shallowest `plugin.json` is used |
| Link ending in `plugin.json` | The manifest, the module named by `main`, and the files it imports using relative paths |

You can also choose Install from Local Folder and select a folder containing `plugin.json`. The app copies it into the plugin directory without following symlinks inside it.

Before installation, the app lists the plugin's requested permissions and capabilities. It reads capabilities from `export` statements without running any plugin code before confirmation. If `minAppVersion` is higher than the current app version, installation is blocked. If an installed plugin has the same ID and origin (the same GitHub repository or link), the button changes to Update. The new version replaces the old one but keeps settings and login state. If the ID matches but the origin differs or is unknown (for example, a manually copied plugin), the dialog warns you and offers Replace. Replacing clears settings, login state and granted permissions, treating it as a fresh install.

### Updating plugins

Plugins installed from a GitHub repository or release link, or with a GitHub repository in their manifest's `repository` field, can check for updates. The app compares the latest release tag (without its leading `v`) with the installed manifest's `version`. For link installs, the recorded origin takes precedence. Without a recorded origin, as with local or manually copied plugins, the app uses `repository`. Installs from a specific branch (`/tree/...` or `/blob/...`), direct `.zip` or `plugin.json` links, and local plugins without a `repository` don't support update checks. Reinstall these to update them.

- The first time you open the Plugins page after launch, the app checks all eligible plugins if it hasn't already checked in the background. Plugins with an update show Update on their card. Clicking it opens the install dialog; confirming keeps settings and login state.
- Choose Check for Updates from a plugin card's ⋯ menu to check that plugin immediately.
- You can turn on Update Automatically under Updates in the plugin settings dialog (off by default). About 10 seconds after launch and every six hours thereafter, the app checks and installs eligible updates in the background. Manual confirmation is still required if a new version adds network, program, local app or player permissions, requires a newer app (`minAppVersion`), changes its ID, or if a song from that plugin is playing.

To publish a new version, update `version` in `plugin.json` and create a GitHub release with a matching tag (`v1.2.0` or `1.2.0`).

Disable a plugin from the card's ⋯ menu. Disabled plugins don't run, but retain their settings and data. Click Enable on the card to bring one back. Only plugins that provide a library or search show up in Music Source. Uninstalling deletes the plugin directory and its data.

The plugin data directory contains:

- `storage.json`: data saved through `host.storage`.
- `settings.json`: values the user entered in the plugin settings dialog.
- `files/`: files written through `host.files`.

## plugin.json

```json
{
  "id": "example.example",
  "name": "Example",
  "version": "1.0.0",
  "description": "An example plugin.",
  "author": "Example",
  "icon": "icon.png",
  "minAppVersion": "3.0.0",
  "main": "index.js",
  "playback": "stream",
  "permissions": {
    "network": ["api.example.com", "*.example-cdn.net", "{setting:server}"],
    "process": ["yt-dlp"]
  },
  "settings": [
    { "key": "server", "label": "Server address", "help": "e.g. http://127.0.0.1:4533" },
    { "key": "token", "label": "Token", "type": "password", "link": "https://example.com/token" },
    { "key": "hq", "label": "High quality", "type": "boolean" },
    {
      "key": "quality",
      "label": "Quality",
      "type": "select",
      "options": [
        { "value": "", "label": "Follow player" },
        { "value": "lossless", "label": "Lossless" }
      ]
    }
  ]
}
```

| Field | Required | Description |
| --- | --- | --- |
| `id` | Yes | Lowercase letters, digits, and `. _ -`, up to 64 characters. `local` is reserved. Use `<author>.<name>` (e.g. `alice.radio`) to avoid collisions. Don't change it after release: settings, login state and granted permissions are stored by ID. |
| `name` | Yes | Name shown to users. |
| `version` | | Plugin version. Update checks compare it with the latest release tag; see [Updating plugins](#updating-plugins). |
| `description` | | A short description shown on the card and in the install dialog. |
| `author` | | Author, as a string or `{ "name": "..." }`. |
| `repository` | | Optional GitHub repository as a string or `{ "url": "..." }`, e.g. `https://github.com/owner/repo`. Used for update checks and auto-updates when the app has no recorded install origin (local or manual installs). |
| `icon` | | Icon from the plugin folder: `.png`, `.jpg` or `.webp` (not SVG), preferably 256 × 256. Shown on the plugin card and sidebar avatar; falls back to the first letter of the name. |
| `minAppVersion` | | Minimum app version, e.g. `3.0.0`. On an older app the plugin won't load, and Settings shows why. |
| `main` | | Entry module: a `.js` or `.mjs` file in the plugin folder. Defaults to `index.js`. |
| `playback` | | `stream` (default): the app plays the URL returned by `stream`. `remote`: playback elsewhere, with the app acting as a remote (reserved). |
| `permissions.network` | | Hosts `fetch` can access; see below. Without it, no network access is allowed. |
| `permissions.process` | | Programs `host.spawn` can start; see [host.spawn](#hostspawncommand-args). `true` is equivalent to `["*"]`. |
| `permissions.ipc` | | Local channels `host.ipc` can connect to; see [host.ipc](#hostipcconnectname). |
| `permissions.player` | | Independent scopes: `"state"` (current playback state), `"lyrics"` (current lyrics and `lyricsChanged`), and `"control"` (request play/pause for the current track). Control also requires a separate user grant; installation alone never grants it. Unknown values make the manifest invalid. |
| `settings` | | Fields shown when Settings is opened from the plugin card. Values are always strings (`"true"` / `""` for `boolean`). Types are `text` (default), `password`, `boolean`, and `select`. `help` is explanatory text and `link` is a link for getting the value. |
| `searchKinds` | | Supported search categories: `tracks`, `albums`, `artists`, `playlists`. When omitted, inferred from exported functions (always includes `tracks`, plus `album` / `artist` / `playlist` if exported); unsupported categories are hidden on the search page. |

Patterns for `permissions.network`:

| Pattern | Matches |
| --- | --- |
| `api.example.com` | Only that host |
| `*.example.com` | Subdomains only (not `example.com` itself) |
| `{setting:server}` | The host of the address entered in the `server` setting, useful for self-hosted servers |
| `*` | Any host (avoid when possible) |

Redirects to hosts outside the list fail.

## Runtime

- The [QuickJS-ng](https://github.com/quickjs-ng/quickjs) runtime supports ES2023 and ES modules. The entry module can import files in the plugin directory, not files outside it.
- There is no Node.js, DOM, or `std` / `os` module. Plugins cannot read or write files or start processes directly.
- Each plugin runs on its own thread so a stalled or crashed plugin doesn't take down the app.

Available globals:

| Name | Description |
| --- | --- |
| `fetch`, `Headers`, `Response` | Mostly browser-compatible. `Response` supports `text()`, `json()`, `bytes()` and `arrayBuffer()`, but not `clone()` or streaming reads. `headers.getSetCookie()` returns every `Set-Cookie`. Requests use the system proxy. On a redirect to a different origin (scheme, host or port), `Authorization`, `Cookie` and `Proxy-Authorization` are not forwarded. |
| `URL`, `URLSearchParams` | |
| `TextEncoder`, `TextDecoder` | UTF-8 only. |
| `AbortController`, `AbortSignal` | Includes `AbortSignal.timeout(ms)`. Can be passed to `fetch`. |
| `setTimeout`, `setInterval`, `clearTimeout`, `clearInterval` | |
| `console.log/info/warn/error/debug` | See [Debugging](#debugging). |
| `atob`, `btoa` | |
| `host` | App-provided capabilities; see below. |

## Host API

| Name | Description |
| --- | --- |
| `host.platform` | `darwin`, `windows` or `linux`. |
| `host.arch` | `arm64`, `amd64`, etc. |
| `host.dir` | Absolute plugin directory path. |
| `host.dataDir` | Absolute plugin data directory path. |
| `host.pid` | The app's process ID. |
| `host.storage.get(key)` / `.set(key, value)` / `.remove(key)` | Synchronous key-value store for JSON values, saved in `storage.json` (8 MB total). Useful for login state and cached data. |
| `host.cache.invalidate(paths?)` | Invalidates this plugin's cached data (never another source's): no argument for everything, a string or an array of strings for specific logical paths. See [Caching](#caching). |
| `host.files.write(name, data)` | Writes `data` (a UTF-8 string, `Uint8Array` or `ArrayBuffer`) to `files/<name>` under the plugin data directory, returning a `file://` URL for use as an `imageUrl` or `AudioStream.url`. Use a relative `name`; subdirectories are allowed (e.g. `covers/1.jpg`), but not `..`, `:`, empty segments or a leading `/`. Maximum 32 MB per file. Useful for cover art and data too large for `storage`. |
| `host.files.read(name)` / `.readText(name)` | Reads `files/<name>` as a `Uint8Array` or string, or returns `null` if missing. |
| `host.files.url(name)` | Returns the file's `file://` URL if it exists, otherwise `null`. |
| `host.files.remove(name)` | Deletes the file. Doesn't error if it is missing. |
| `host.setting(key)` | Reads the user's setting (a string, or `""` if unset). Changes take effect without reloading the plugin. |
| `host.language()` | UI language, e.g. `zh-CN`, `zh-TW`, `en` or `ja`. |
| `host.t(text)` | Translates using `locales/<language>.json` with locale fallbacks (e.g. `zh-CN` → `zh`, `zh-TW` → `zh-Hant`, `en` → `en-US`). Returns the original if untranslated. The same table translates `name`, `description`, `settings` (`label`, `help`, `options[].label`) in `plugin.json`. |
| `host.openURL(url)` | Opens an HTTP(S) URL in the system browser. |
| `host.crypto.md5(text)` | Returns a hexadecimal string. |
| `host.crypto.aesEcbEncrypt(key, text)` | AES-128-ECB + PKCS7, returning a hexadecimal string. |
| `host.signInPrompt({ qr, text })` | Shows a QR code (encoding `qr`) and a message in the app's sign-in dialog. Call repeatedly from `signIn` to update the status (e.g. “Code scanned. Confirm on your phone”). |
| `host.webSignIn({ url, cookiesOf, until, userAgent })` | Opens the service's sign-in page in a separate browser window. Once all cookies in `until` are present, it closes the window and returns `{ cookie }` (the `Cookie` header for requests to `cookiesOf`). `cookiesOf` must be allowed by `permissions.network`. Throws if the user closes the window. Supported on macOS, Windows and Linux. Windows needs an up-to-date WebView2 Runtime; the app does not install it. Linux uses a separate helper process linked to WebKitGTK 4.1 (`libwebkit2gtk-4.1-0` at runtime); without it `host.webSignIn` fails but the app still runs. Every sign-in uses isolated, non-persistent browsing state: macOS uses a non-persistent store, Windows uses an InPrivate WebView2 controller with a unique temporary profile directory, and Linux uses an ephemeral WebKit context. WebView2 may create a temporary profile shell on disk even in InPrivate mode; cleanup is delayed and retried on a best-effort basis, and ownership-validated residue may remain until a later sign-in after the creating app process has exited. Provide a QR-code or manual cookie fallback for unsupported systems or missing runtimes. |
| `host.spawn(command, args)` | See below. |
| `host.ipc.connect(name)` | See below. |
| `host.player.current()` | Read-only current playback snapshot; see below. Requires `permissions.player` to contain `"state"`. |
| `host.player.lyrics()` | Read-only current lyrics snapshot; see below. Requires `permissions.player` to contain `"lyrics"`. |
| `host.player.play()` / `host.player.pause()` | Resume / pause the current track. Requires declared `"control"` and a user grant for this plugin. |
| `host.ui.toast(text)` | Shows a short toast attributed to the plugin. Fire-and-forget; no permission required. |
| `host.ui.dialog(options)` | Shows a confirmation dialog attributed to the plugin and returns `Promise<boolean>`. No permission required. |

### host.ui.toast(text) and host.ui.dialog(options)

These two small UI affordances are available to every installed plugin. They do not require any entry in `permissions`; there is no `permissions.ui` capability.

```js
host.ui.toast("Playlist synchronized");

const ok = await host.ui.dialog({
  title: "Replace local playlist?",
  message: "The server version has 12 newer tracks.",
  confirmText: "Replace",
  cancelText: "Keep mine",
  danger: true,
});
if (ok) {
  // The user explicitly chose the confirm button or pressed Enter.
}
```

`toast(text)` is synchronous and fire-and-forget: valid text is dispatched to the host without waiting for the toast to be displayed or to disappear. Toast calls are not rate-limited; when calls arrive close together, a newer toast may replace the visible one, like the app's own toasts. The app presents the toast as `Plugin name · text`, using the plugin's display name.

`dialog(options)` returns a Promise. It resolves `true` only when the user explicitly confirms (the confirm button or Enter). It resolves `false` for the cancel button, Escape, clicking the backdrop, and when the plugin is disabled, reloaded or uninstalled while its dialog is active or queued. Every accepted request settles exactly once. Once plugin shutdown starts, no further dialog requests are accepted; calls that have not already been accepted reject with `ui.dialog: plugin is closing` instead of appearing or entering the queue.

`options` has this shape:

| Field | Type | Limit | Description |
| --- | --- | --- | --- |
| `title` | string, required | 80 characters | Dialog title. Missing, empty or non-string values throw. |
| `message` | string, optional | 1000 characters | Additional body text. Rendered as plain text, not HTML or Markdown. |
| `confirmText` | string, optional | 24 characters | Confirm button label; the app's localized Confirm label is used when omitted. |
| `cancelText` | string, optional | 24 characters | Cancel button label; the app's localized Cancel label is used when omitted. |
| `danger` | boolean, optional | | Uses dangerous-action styling when `true`; defaults to `false`. |

Invalid types, a missing title and over-limit strings throw; input is never silently truncated. Dialogs have no input fields, at most the two buttons above, and no plugin-supplied colors or icons. Every dialog carries a fixed app-rendered label saying which plugin it comes from.

Dialogs are serialized. At most one plugin dialog is visible at a time, each plugin can have at most two queued dialogs in addition to its active one, and at most five dialogs can be queued globally. Calls beyond those limits throw instead of being queued.

### host.spawn(command, args)

Starts a local program, for example `yt-dlp` to get a playback URL. Both conditions must be met:

1. `command` is in `permissions.process`. Entries may be program names (looked up in PATH and common directories such as Homebrew's) or paths (containing `/`, absolute or relative to the plugin directory). `*` can match within one directory level.
2. The user has selected Allow Running Local Programs in that plugin's menu under Settings → Plugins (off by default).

Returns a process object:

| Member | Description |
| --- | --- |
| `pid` | Process ID. |
| `write(text)` / `closeStdin()` | Write to standard input. |
| `readLine()` | Read a line of stdout as a Promise; returns `null` at EOF. |
| `wait()` | Wait for exit and return the exit code as a Promise. |
| `errorOutput()` | Standard error output collected so far. |
| `kill()` | Stop the process. |

Child processes inherit the system proxy (`HTTPS_PROXY`, etc.). When the plugin stops, so do its child processes. At most 16 can run at once.

### host.ipc.connect(name)

Connect to a local channel opened by another app, such as Discord's `discord-ipc-0`. On macOS and Linux, this is a Unix socket. The app looks for `name` in `$XDG_RUNTIME_DIR`, `$TMPDIR`, `$TMP`, `$TEMP` and `/tmp`, in that order. On Windows it is a named pipe at `\\.\pipe\name`.

`name` must be allowed by `permissions.ipc`. Entries can use `*` within one directory level, e.g. `"discord-ipc-*"` or `"snap.discord/discord-ipc-*"` (Windows doesn't have subdirectories). The list is shown during installation.

Returns a Promise for a connection:

| Member | Description |
| --- | --- |
| `write(bytes)` | Writes a `Uint8Array` or `ArrayBuffer`, returning a Promise. |
| `read()` | Reads the next chunk as a Promise for a `Uint8Array`, or `null` when the other end closes. Chunk boundaries are up to the OS; reassemble frames yourself. |
| `close()` | Closes the connection. |

Reads and writes complete in order, one at a time. Windows pipes can't write during a pending read, so only `read()` when you expect a reply. Each plugin can have at most four open connections; they all close when it stops.


### host.player.play() and host.player.pause() (Go app)

Declare `"permissions": {"player": ["control"]}`. The user must also enable **Allow play and pause** in Settings → Plugins → this plugin’s settings and save. Turning it off and saving revokes the grant. It is off by default, independent of read access to state or lyrics.

Set `minAppVersion` to `3.2.0` when declaring `"control"`. Older hosts reject that permission. A grant takes effect after it is saved. If saving a revocation fails, control is blocked for the current session. Retry saving before restarting to make the revocation permanent.

`await host.player.play()` resumes the selected track; `await host.player.pause()` pauses it. These are not toggles. Both do nothing if there is no current track or it is already in the requested state. Neither returns player data. Ungranted, revoked and stopped plugins cannot control playback. There are no track or position parameters, skip/seek operations or queue reads/writes. Handle Promise rejection when permission is unavailable.

### host.player.current() and host.player.lyrics()

These two read-only snapshot APIs are available since 3.1.0. They are for bridge-style plugins that forward state to another local app; they do not provide desktop windows, overlay UI or arbitrary plugin UI. Reading snapshots neither requires nor grants playback control.

`host.player.current()` requires `"state"` in `permissions.player` and returns a Promise like:

```js
{
  track: {
    source: "netease",
    id: "123",
    name: "Song",
    artists: [{ id: "a", name: "Artist" }],
    album: { id: "al", name: "Album", imageUrl: "https://example.com/cover.jpg" },
    duration: 213000,
    url: "https://example.com/track/123"
  },
  playing: true,
  position: 62340,
  duration: 213000,
  updatedAt: 1795952400000
}
```

`track` is the public `Track` JSON shape, or `null` when nothing is playing. `position` and `duration` are integer milliseconds. `duration` is omitted when unknown, matching the app's compact JSON convention. `updatedAt` is the Unix epoch time in milliseconds when the snapshot was assembled. This is intentionally low-frequency: there is no position stream. While `playing` is true, an external app can estimate the current position as:

```text
estimated position = position + (now - updatedAt)
```

`host.player.lyrics()` requires `"lyrics"` in `permissions.player` and returns a Promise like:

```js
{
  track: { /* same public Track shape, or null */ },
  loading: false,
  lyrics: {
    lrc: "[00:12.00]第一句\n[00:15.50]第二句",
    translation: "[00:12.00]translation",
    lines: [
      {
        start: 12000,
        end: 15500,
        text: "第一句",
        translation: "translation",
        words: [{ start: 12000, end: 12400, text: "第" }]
      }
    ]
  }
}
```

`track` is `null` when nothing is playing. `lyrics` is `null` when nothing is playing, the source does not support lyrics, loading failed, or the track has no lyrics. `loading` is true only while the host is still fetching the current track's lyrics; the API does not wait for that fetch. `lrc` and `translation` are the raw LRC texts when supplied by the source. `lines` is the app's normalized line structure when available: `start` is always milliseconds, `end` is omitted when unknown, and empty optional strings and arrays are omitted. Payloads contain only public track and lyric data — never queue contents, settings, cookies, credentials, plugin storage, or internal objects.

A bridge plugin can forward newline-delimited JSON over a local channel it is already allowed to use. This example is illustrative and offline: the external lyrics app owns the local socket/pipe named `example-lyrics`, and the plugin declares both permissions:

```json
{
  "permissions": {
    "player": ["state", "lyrics"],
    "ipc": ["example-lyrics"]
  }
}
```

```js
const encoder = new TextEncoder();
let conn;

async function send(type, payload) {
  try {
    conn ??= await host.ipc.connect("example-lyrics");
    const line = JSON.stringify({ type, ...payload }) + "\n";
    await conn.write(encoder.encode(line));
  } catch (e) {
    // The external app may not be running. Drop this update; the next one can reconnect.
    try { conn?.close(); } catch {}
    conn = null;
  }
}

// Initial snapshot when the plugin starts. Later updates arrive in lyricsChanged.
setTimeout(async () => send("lyrics", await host.player.lyrics()), 0);

export async function lyricsChanged(snapshot) {
  await send("lyrics", snapshot);
}

// Optional coarse playback sync. There is no high-frequency position stream;
// receivers interpolate with position + (Date.now() - updatedAt) while playing.
export async function playback() {
  await send("state", await host.player.current());
}
```

## Exported functions

Use ES module `export` to expose functions by operation name. The app only calls exported functions and doesn't show features that aren't provided. Each function takes an argument object (`{}` if there are no parameters), can be `async`, and returns a JSON-serializable value.

### Account

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `account` | | `Account \| null` | Current account, or `null` if not signed in. Called at app startup and when the plugin loads. |
| `signIn` | | `Account \| null` | Sign in. Can take up to 10 minutes for the user to scan a QR code or use the web sign-in window. |
| `signOut` | | | Sign out and clear saved login state. |
| `testConnection` | `{ settings }` | `string` or `{ message }` | The Test Connection button in the plugin settings dialog. Use the unsaved `settings` from the dialog (string keys and values), not `host.setting()`. On success return a message, or leave it empty for “Connection successful”; throw on failure. The `{setting:key}` permissions also allow the addresses in `settings` during this call. |
| `profile` | | `Profile` | Profile for the signed-in account, opened through the avatar at the bottom of the sidebar. |

### Discovery

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `home` | | `Browse` | Home. If omitted, the sidebar has no Home entry. |
| `browse` | `{ page }` | `Browse` | Explore (empty `page`) and other plugin pages (`page` is the string supplied in a `Choice`). If omitted, the sidebar has no Explore entry. |
| `search` | `{ query, kind, offset }` | `SearchResult` | `kind`: `tracks`, `albums`, `artists`, `playlists` or `shows`. `offset` is the number already fetched. Return `more: true` if another page is available. |
| `suggest` | `{ query }` | `string[]` | Search suggestions. |
| `hotSearches` | | `(string \| { word, hint })[]` | Popular searches shown when the search box is empty. |

### Library

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `library` | `{ kind, offset }` | `SearchResult` | Full library for sources where the catalog is the user's library, such as a self-hosted server. `kind`: `tracks`, `albums` or `playlists`; pagination matches `search`. Library uses this for songs and albums when provided. Since 3.2.0 the app no longer asks for `artists`: the Artists tab lists only `followedArtists`. |
| `liked` | `{ offset }` | `TrackPage` | Liked songs. |
| `isLiked` | `{ ids }` | `{ [id]: boolean }` or a `boolean[]` in the same order as `ids` | |
| `like` | `{ id, on }` | | Like or unlike a track. |
| `savedAlbums` | `{ offset }` | `Album[]` or `{ albums, more }` | Saved albums. |
| `saveAlbum` | `{ id, on }` | | |
| `followedArtists` | `{ offset, limit }` | `Artist[]` / `{ artists, more }` | The Library artist tab uses this optional list, never catalog artists or artists inferred from songs. Return an empty list when none are followed. Array pages end on an empty page; for the object form, set `more` explicitly. Available since 3.2.0. |
| `followArtist` | `{ id, on }` | | Optional write action. Follow controls require both `followedArtists` and `followArtist`. |
| `recent` | | `Track[]` | Recently played tracks. |
| `played` | `{ id }` | | A track from this source has been listened to long enough (see [Scrobbling](#scrobbling)). Use it to record plays on the source's service. Only the source that owns the track receives it. Errors are ignored. |

### Albums, artists and playlists

| Function | Parameters | Returns |
| --- | --- | --- |
| `album` | `{ id }` | `{ album: Album, tracks: Track[] }` |
| `artist` | `{ id }` | `{ artist: Artist, tracks: Track[], albums: Album[], related: Artist[] }` |
| `playlists` | | `Playlist[]` (created and saved playlists) |
| `playlist` | `{ id }` | `Playlist` (with `tracks`) |
| `savePlaylist` | `{ id, on }` | |
| `createPlaylist` | `{ name }` | `Playlist` |
| `renamePlaylist` | `{ id, name }` | |
| `deletePlaylist` | `{ id }` | |
| `addToPlaylist` | `{ id, trackIds }` | |
| `removeFromPlaylist` | `{ id, trackIds }` | |
| `movePlaylistTrack` | `{ id, from, to }` | |

For `movePlaylistTrack`, `to` is the final zero-based position of the moved item after removing the item at `from`.

### Playback

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `stream` | `{ id, quality }` | `AudioStream` | Playback URL. `quality` is one of `standard`, `high` or `lossless`; return the closest match you have. Times out after 60 seconds. |
| `lyrics` | `{ id }` | `Lyrics` | |
| `similar` | `{ id }` | `Track[]` | Similar Songs on the Now Playing page. |
| `station` | `{ id, seed }` | `TrackPage` | The next batch of station tracks. `id` comes from `Mode.station` or `menuAction`; `seed` is the track to continue from and can be empty. |
| `dislike` | `{ id, station }` | | Dislike a track to see it less often in recommendations. |

### Comments

| Function | Parameters | Returns |
| --- | --- | --- |
| `comments` | `{ id, sort, offset }` | `CommentPage`. `sort` is `hot` or `new`. |
| `postComment` | `{ id, text, replyTo }` | The posted `Comment`, or `null` if not available. |
| `likeComment` | `{ id, commentId, on }` | |

### Track context menu

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `trackMenu` | `{ track, playlist }` | `MenuEntry[]` or `{ items: MenuEntry[], hide: string[] }` | Add context menu entries for a track or hide built-in ones. The menu waits up to 2 seconds, so use the track data and don't make network requests. `hide` can contain `play`, `next`, `queue`, `like`, `addToPlaylist`, `album`, `artist`, `similar`, `dislike` or `remove`. |
| `menuAction` | `{ id, track, playlist }` | `MenuResult` | The user selected an entry you added. |

<a name="听歌上报"></a>

### Scrobbling

| Function | Parameters | Returns | Description |
| --- | --- | --- | --- |
| `nowPlaying` | `{ track }` | | A track started playing. |
| `scrobble` | `{ track, startedAt, played }` | | A track has been heard long enough to record a listen. `startedAt` is the playback start time (ISO 8601 in UTC); `played` is the actual listening time in milliseconds. |
| `playEnded` | `{ track, startedAt, played }` | | This play finished, was skipped or stopped. Same start time and units as `scrobble`, but `played` is the final listening time. Available since 3.2.0. |
| `playback` | `{ track, playing, position }` | | Playback state changed: new track, play/pause, seek or stop. `track` is `null` if nothing is playing, and `position` is the current position in milliseconds. Only the last of a burst of changes is sent. Useful for displaying what is playing in an app like Discord. This existing event does not require a player permission. |
| `lyricsChanged` | `{ track, loading, lyrics }` | | The current track's lyrics load settled (success, empty result or failure), or already loaded lyrics changed after a track/source change. The payload has the same shape as `host.player.lyrics()`. Sent at most once per lyrics load/change, never per playback frame or lyric line. Requires the plugin to export it and `permissions.player` to contain `"lyrics"`. Available since 3.1.0. |

Unlike other functions, these events are called **regardless of the track's source**, including local tracks and tracks from other plugins. Any enabled plugin that exports `nowPlaying`, `scrobble`, `playEnded` or `playback` receives it; `lyricsChanged` additionally requires the `"lyrics"` player permission. Scrobbling-only plugins don't need to provide music and won't appear in Music Source. `track.source` is the source that owns the track (`local` for local music).

The app follows Last.fm's listening rules: tracks under 30 seconds don't count. A listen is recorded once half the track or four minutes have actually played, whichever comes first. Time skipped by seeking doesn't count. At most one scrobble is made per play.

Use the optional `playEnded` instead if your service records time listened. It is sent once per started play, even below the scrobble threshold. Pausing and seeking do not end a play; repeating a track starts a new one. Do not submit both callbacks as two listens. As with other plugin calls, delivery is not guaranteed on app exit.

Errors are ignored and aren't shown to the user. If you want to queue listens during network failures and retry later, use `host.storage`.

Here is a minimal plugin for [ListenBrainz](https://listenbrainz.org). The official [ListenBrainz plugin](https://github.com/qier222/ypm-plugin-listenbrainz) also supports self-hosted servers and retries after network failures. Enter your [User token](https://listenbrainz.org/settings/) in the plugin settings.

`plugin.json`

```json
{
  "id": "yourname.listenbrainz",
  "name": "ListenBrainz",
  "version": "1.0.0",
  "permissions": { "network": ["api.listenbrainz.org"] },
  "settings": [
    { "key": "token", "label": "User token", "type": "password", "link": "https://listenbrainz.org/settings/" }
  ]
}
```

`index.js`

```js
async function submit(type, track, listenedAt) {
  const token = host.setting("token");
  if (!token) return;
  const listen = {
    track_metadata: {
      artist_name: (track.artists ?? []).map((a) => a.name).join(", "),
      track_name: track.name,
      release_name: track.album?.name || undefined,
      additional_info: {
        duration_ms: track.duration || undefined,
        submission_client: "YesPlayMusic",
      },
    },
  };
  if (listenedAt) listen.listened_at = listenedAt;
  const r = await fetch("https://api.listenbrainz.org/1/submit-listens", {
    method: "POST",
    headers: { Authorization: `Token ${token}`, "Content-Type": "application/json" },
    body: JSON.stringify({ listen_type: type, payload: [listen] }),
  });
  if (!r.ok) throw new Error(`ListenBrainz ${r.status}: ${await r.text()}`);
}

export const nowPlaying = ({ track }) => submit("playing_now", track);
export const scrobble = ({ track, startedAt }) =>
  submit("single", track, Math.floor(Date.parse(startedAt) / 1000));
```

Last.fm's policy changes on December 1, 2026, but the methods needed by a scrobbler remain free without Last.fm Pro: `track.scrobble`, `track.updateNowPlaying`, `track.removeNowPlaying`, `auth.getSession` and `auth.getToken`. Creating a new API key requires the key holder to have Pro from that date, but an existing key can continue to be used for scrobbling after Pro expires. Read APIs such as `user.getRecentTracks` still require Pro. Use `host.crypto.md5` to calculate the `api_sig` signature.

The official [Last.fm plugin](https://github.com/qier222/ypm-plugin-lastfm) uses the YesPlayMusic application credentials by default, with an optional user-supplied API key/shared secret override. Application credentials embedded in a desktop client cannot truly be secret: anyone can extract them from an open-source client. They only identify the application; users still authorize their own Last.fm account.

## Data structures

All fields can be omitted; the app uses empty values. Durations are in milliseconds, and dates are ISO 8601 strings. IDs only need to be unique within your plugin.

```ts
type Images = { small?: string; medium?: string; large?: string };  // See Image sizes below

type Artist = { id: string; name: string; imageUrl?: string; images?: Images; following?: boolean };

type Album = {
  id: string; name: string; imageUrl?: string; images?: Images; artists?: Artist[];
  released?: string;          // "2024-03-01" or "2024"
  kind?: "album" | "single" | "ep" | "compilation";
  trackCount?: number; saved?: boolean;
  contentRating?: "clean" | "explicit"; // Only return this when the source provides it. An omitted rating means unknown; only explicit shows an E badge. Rate tracks and albums independently.
  added?: string;             // When added to the library
  copyright?: string;         // Copyright line, shown as-is at the bottom of the album page, e.g. "℗ 2024 XX Records"
};

type Track = {
  id: string; name: string; artists?: Artist[]; album?: Album;
  contentRating?: "clean" | "explicit"; // Only return this when the source provides it. An omitted rating means unknown; only explicit shows an E badge. Rate tracks and albums independently.
  duration?: number;          // Milliseconds
  url?: string;               // Track URL on the service, for sharing
  unavailable?: boolean;      // Unavailable (rights, subscription, etc.): grayed out and cannot be double-clicked to play
  added?: string;
};

type Playlist = {
  id: string; name: string; imageUrl?: string; images?: Images; description?: string;
  owner?: string; subtitle?: string; trackCount?: number; plays?: number;
  mine?: boolean;             // Created by the user
  saved?: boolean;            // Saved from another user
  fixed?: boolean;            // Owned but not editable (e.g. Liked Songs)
  tracks?: Track[];
};

type Account = { id: string; name: string; imageUrl?: string; images?: Images };

type SearchResult = {
  tracks?: Track[]; albums?: Album[]; artists?: Artist[]; playlists?: Playlist[];
  more?: boolean; total?: number;
};

type TrackPage = { tracks: Track[]; more?: boolean };

type AudioStream = {
  url: string;                // http(s)://, or a file:// in the plugin directory or its data directory
  type?: string;              // mp3, flac, m4a, etc.
  quality?: string; bitRate?: number; size?: number;
  // Optional HTTP(S) link deadline: a positive safe integer Unix timestamp
  // in milliseconds (e.g. Date.now() + lifetimeMs). Invalid values are ignored.
  // An already-open stream keeps playing. If the deadline has passed before
  // opening or seeking, the app can call stream again once and resume.
  // Expiring links open at handoff. HTTP status codes alone do not trigger renewal.
  // Return fresh headers too. Completed local cache files need no renewal.
  expiresAt?: number;
  headers?: Record<string, string>;  // Headers the player sends when requesting audio
  // ReplayGain fields for Volume Normalization. Gain is in dB; peak is linear (1 = 0 dBFS).
  // File tags take priority; these fields are useful when server transcoding strips tags.
  // Leave these out if unknown; the app makes no adjustment. See OpenSubsonic track replayGain for an example.
  gain?: number; peak?: number;           // Track
  albumGain?: number; albumPeak?: number; // Album
};

type Lyrics = {
  lrc?: string;               // LRC text
  translation?: string;       // Translated LRC text
  lines?: { start: number; end?: number; text?: string; translation?: string;
            words?: { start: number; end: number; text: string }[] }[];  // Takes precedence when present; can include word-level timing
};

type Browse = {
  sections: Section[];
  tabs?: Choice[];            // Top tabs; clicking one calls browse with its page
  filters?: Choice[][];       // Rows of labels under the tabs
};

type Choice = { title: string; page?: string; selected?: boolean;
                groups?: { title: string; options: Choice[] }[]; images?: string[] };

type Section = {
  title?: string; subtitle?: string;
  style?: "modes" | "shelf" | "songs" | "charts" | "grid";
  tracks?: Track[]; albums?: Album[]; artists?: Artist[]; playlists?: Playlist[];
  modes?: Mode[];
};

type Mode = {                 // Special-mode cards at the top of Home (daily recommendations, personal radio, etc.)
  title: string; subtitle?: string; note?: string; imageUrl?: string; images?: Images;
  tracks?: Track[];           // A set of tracks
  playlist?: string;          // Or a playlist ID
  station?: string;           // Or a station ID, passed to station() to fetch tracks in batches
};

type Profile = {
  name: string; imageUrl?: string; images?: Images; signature?: string;
  badges?: string[];                          // Labels next to the name, e.g. "Lv.9"
  facts?: { label: string; value: string }[]; // Example: { label: "Following", value: "32" }
  stats?: { label: string; value: number; unit?: string;
            link?: "songs" | "albums" | "playlists" | "artists" }[];  // Up to three stats cards
  topArtists?: { artist: Artist; plays: number }[];
  topTracks?: { title?: string; tracks: (Track & { plays?: number })[] };
  playlists?: Playlist[];                     // Playlists created by this user
};

type Comment = { id: string; text: string; user?: { id?: string; name?: string; imageUrl?: string; images?: Images };
                 time?: number; likes?: number; liked?: boolean;
                 replyTo?: { id?: string; user?: { name: string }; text: string } };
type CommentPage = { comments: Comment[]; total?: number; more?: boolean };

type MenuEntry = { id: string; title: string; icon?: string; danger?: boolean };
type MenuResult = {
  toast?: string;                             // Show a message
  copy?: string;                              // Copy to the clipboard
  open?: { kind: "album" | "artist" | "playlist"; id: string };
  tracks?: Track[]; name?: string;            // Play these tracks
  station?: { id: string; seed?: string };    // Play this station
};
```

`Section.style` controls the Home layout:

| Style | Display |
| --- | --- |
| `modes` | Special-mode cards: the first two are large cards, the rest are small rows. |
| `shelf` | Cards for playlists, albums and songs; artists use round avatars. Overflow uses two rows with horizontal scrolling. |
| `songs` | Paged song grids (3 columns × 4 rows). |
| `charts` | Chart cards; the playlist's `tracks` are the top entries. |
| `grid` | Rows of cards that fill the width and extend down the page. |
| Omitted | Standard lists and cards. |

### Image sizes

`Artist`, `Album`, `Playlist`, `Account`, `Mode`, `Profile` and `Comment.user` can carry an optional `images` object next to `imageUrl`, so the app downloads a small image for a list row and a large one for Now Playing. Every field is optional, and plugins that only send `imageUrl` work as before.

| Tier | Recommended source size | Used when the image is drawn at |
| --- | --- | --- |
| `small` | 256 × 256 px | up to 256 device pixels wide |
| `medium` | 512 × 512 px | 257–512 device pixels wide |
| `large` | 1024 × 1024 px or larger | more than 512 device pixels wide |

The drawn width is in device pixels: the on-screen size × the display's pixel ratio × any zoom (a 44 pt list row on a 2× display is 88 px, so it uses `small`). The app picks the tier for that width; if it's missing, it uses the next larger tier, then `imageUrl`, then the largest smaller tier. A large view is never forced onto `small` while a larger image exists. When the app doesn't know the drawn width (system media controls, cover colors), it uses `imageUrl`.

Keep sending `imageUrl`: it's the full image, and it's what the app stores in queues and shows outside its own pages. If you leave it out, the largest tier you send takes its place. Each tier should be the same image at a different size; the app doesn't check that.

```js
album: {
  id: "al1", name: "Example Album",
  imageUrl: "https://example.com/cover.jpg",
  images: {
    small: "https://example.com/cover-256.jpg",
    medium: "https://example.com/cover-512.jpg",
    large: "https://example.com/cover-1024.jpg",
  },
}
```

`Choice.images` (the stacked covers on a group card) stays a plain list of URLs.

## Errors

Throw an object or `Error` with a `code`. The app handles errors according to that code and shows `message` to the user:

```js
const e = new Error("Please sign in first");
e.code = "signIn";
throw e;
```

| Code | Meaning | App behavior |
| --- | --- | --- |
| `signIn` | Sign-in required | Prompt to sign in |
| `setup` | A required setting is missing (server address, token, etc.) | Prompt to open Settings |
| `unavailable` | The track cannot play | Notify the user and skip it |
| `unsupported` | The operation is not supported | Treat it as an unavailable feature |
| Other or omitted | Other errors | Show `message` and allow retry |

## Caching

The app caches plugin data and can show it on the next visit while refetching in the background. Home data stays fresh for 5 minutes, albums for 1 day, artists for 1 hour, playlists for 10 minutes, lyrics for much longer, and searches for 5 minutes (memory only). Liked songs, the user's own playlists, the library and profiles are refetched each time they open. Accounts have separate caches. Plugins don't need their own page-level caches.

### host.cache.invalidate (since 3.1.0)

When remote data changes — a playlist edited on another device, a reorganized home page — a plugin can invalidate the app's cached copies instead of waiting for them to expire:

```js
host.cache.invalidate();                   // everything cached for this plugin
host.cache.invalidate("playlist/123");     // one playlist
host.cache.invalidate(["home", "browse"]); // several paths at once
```

- The argument is optional: no argument, a single string, or an array of strings (at most 32). Anything else throws a `TypeError`; an empty array does nothing.
- Invalidation is scoped to the calling plugin: it never touches local music or another plugin's cache, and it never deletes the plugin's own storage, settings, files or sign-in state.
- Matching spans all account and UI-language namespaces at once: invalidating `playlist/123` also drops copies stored for other accounts and other UI languages. Account separation itself is unchanged — new data is still fetched and stored per account.
- Paths are prefixes: `playlist` invalidates every playlist detail while `playlist/123` targets one (`playlist/1234` is not matched); `browse` invalidates every browse page, `browse/charts` just that one. Supported roots:

| Path | Covers |
| --- | --- |
| `home` | Home page (no subpaths) |
| `browse`, `browse/<page>` | Browse pages |
| `profile` | The plugin's own profile (no subpaths) |
| `hotSearches` | Hot searches (no subpaths) |
| `library`, `library/tracks`, `library/albums`, `library/artists`, `library/playlists` | The user's library (`library/artists` is the `followedArtists` list); also drops the in-memory library snapshot so it is reloaded |
| `album/<id>`, `artist/<id>`, `playlist/<id>` | Detail pages; the bare roots work as prefixes (`artist` covers every artist) |
| `lyrics/<id>`, `similar/<id>` | Lyrics and similar tracks; the bare roots work as prefixes |
| `stream`, `stream/<trackId>` | Cached audio files: `stream/<trackId>` covers one track, `stream` all cached audio of the plugin. Also drops a matching preloaded stream and cancels matching downloads in progress |

- Invalid paths, unknown roots and subpaths of `home`/`profile`/`hotSearches` throw synchronously, so typos surface during development.
- The call is fire-and-forget: it returns once the host has accepted the invalidation, not after anything is refetched. Pages refetch when they are next shown, following the usual freshness rules — invalidating never triggers a stampede of requests for pages nobody is looking at.
- Bursts are coalesced and rate-limited: calls within 100 ms merge into one invalidation, at most one invalidation per second is applied per plugin (later calls are queued, not dropped), and more than 64 distinct pending paths collapse into a full invalidation of the plugin's cache.

## Limits

| Item | Limit |
| --- | --- |
| Function call | 30 seconds (`stream`: 60 seconds; `signIn`: 10 minutes) |
| Loading the entry module | Has a timeout; don't make top-level network requests |
| Memory | 128 MB |
| Connection timeout | 15 seconds; the response is closed if no data arrives for 60 seconds |
| Redirects | At most 10 |
| Response body | 32 MB |
| Simultaneous timers | 1,000 |
| Simultaneous child processes | 16 |

Plugins stuck in an infinite loop are stopped. The reason is shown in Settings.

## Debugging

- The app prints `console.*` output to stdout with the plugin ID. Launch the app from a terminal to see it:
  - macOS: `/Applications/YesPlayMusic.app/Contents/MacOS/YesPlayMusic`
  - Windows: run `YesPlayMusic.exe` in PowerShell
  - Linux: run `yesplaymusic` in a terminal
- Settings → Plugins → the plugin's menu → Diagnostics shows a session-only log for that plugin. It records `console.*` output, lifecycle events (load, failure, automatic restart, stop reason), and host-to-plugin operation calls with the operation name, duration and success/failure. It reads as a plain-text log: each line carries the time, kind, level or event or operation, duration, ok/failed status and repeat count (`×N`), followed by the full message and, when available, the plugin stack. The text can be selected directly, and Copy copies the whole log.
- Diagnostics are bounded (at most 300 entries or 256 KiB per plugin, with consecutive duplicates collapsed), kept only in memory, cleared when the app exits, and never sent to analytics. Operation arguments and return values are never recorded, so sign-in data, cookies, tokens, track payloads and comments do not appear in call traces. Console output is plugin-controlled and may still contain sensitive values; keep them out of plugin logs.
- After changing plugin code, click Reload in Settings → Plugins.
- Load failures (invalid `plugin.json`, syntax errors in the entry module, an unmet `minAppVersion`, etc.) are shown on the plugin card in Settings and in Diagnostics.

### Independent lyrics providers (Go player)

A plugin may export `lookupLyrics` without being a music source. **Settings → Lyrics → Lyrics source** defaults to **Original lyrics**: installing a provider alone does not send it anything. The dropdown lists running plugins that actually export this operation. Choosing one applies to the current song and future playback. Music sources still implement `lyrics({id})`; no migration is necessary. Available since 3.2.0.

```js
// index.js of a lyrics-only plugin. A real provider should return null when
// its title/artist/duration match is ambiguous. No player permission is needed.
export async function lookupLyrics({ title, artists, album, duration }) {
  if (title !== "Example" || !artists.includes("Sample artist")) return null;
  return { format: "lrc", text: "[00:01.00]<00:01.00>One <00:01.50>two" };
}
```

`title` and `album` are strings (unknown album: empty); `artists` is a string array; `duration` is milliseconds (zero if unknown). No track, source, account or artist ID, file path, URL, cover or credentials are included. Remote lookups require the plugin's usual declared network permissions. Only the selected provider is asked, only for the current song; provider lookups never run during indexing or prefetch. Results are in memory, not written to tags, files or a shared cache.

- **Local songs:** the player checks files with the same base name beside the song in this order — `.lrc`, `.elrc`, `.ttml`, `.yrc`, then plain `.qrc`. It accepts mixed-case extensions and reads `.trans.lrc` translations for LRC and ELRC. The four additional formats use the parsers below and accept files up to 256 KiB. If no file supplies lyrics, the player checks embedded tags before asking the selected plugin.
- **Other songs:** try the selected provider, then the song's own source. Missing/disabled providers, exceptions, timeouts, unrecognised or empty results fall back. No other plugin is tried. Switching songs or changing providers discards superseded results.
- **Return:** `null` for no match; `{format, text}` for one of the formats below; or the existing `{lrc, translation?}` / `{lines: [{start, end?, text?, translation?, words?: [{start, end?, text}]}]}` structure. Structured times are absolute milliseconds, not durations. On LRC results an optional `translation` is a second LRC string. Unknown or malformed payloads are treated as misses.
- **Formats:** `text` (untimed; no automatic highlighting or click-to-seek), `lrc` / `elrc` (including inline word stamps), `ttml` (media-time paragraphs and timed spans with clock times or h/m/s/ms offsets relative to their parent), `yrc` (word timings before text), and `qrc` (plain, unwrapped lyric text with word timings after text). TTML styling, frame/tick clocks, QRC XML wrappers and binary formats are not supported.
- Word start/end times are retained in the normalized model and exposed by existing read-only player APIs. Now Playing highlights the original text word by word when timings match the displayed text. Lines without reliable word timings and translated text keep line-level highlighting. For untimed content the observer payload adds `untimed: true`; zero starts are not synchronization cues.
- Responses are limited to 256 KiB of serialized JSON, 2,048 lines and 1,024 words per structured line. XML depth is bounded; unsupported directives are rejected.
