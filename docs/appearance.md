# Appearance plugin guide

English | [简体中文](appearance.zh-CN.md)

An **Appearance** plugin (`"kind": "appearance"`) is a **data-only** package that customizes YesPlayMusic's look and layout—colors, typography, bundled fonts, icons, images, per-component options, and declarative layout templates for surfaces. Anything an appearance does not declare falls back automatically to the built-in interface.

> Security: Appearance plugins never run JavaScript, never spawn an isolate, and cannot request network, process, IPC, or storage permissions. Security-boundary dialogs (install/update, sign-in, destructive confirmations, and settings for plugins requesting `permissions.process`) and the 15-second confirmation banner always render with the built-in look (**trusted chrome**); **Settings** is never templatable, disables custom `shell` templates, and falls back automatically if contrast is unreadable. See [SECURITY.md](../SECURITY.md#appearance-plugins).

## Quick start

Create a folder with `plugin.json` and `appearance.json`:

`plugin.json`

```json
{
  "id": "yourname.paper",
  "kind": "appearance",
  "name": "Warm Paper",
  "version": "1.0.0",
  "minAppVersion": "3.0.0",
  "description": "Soft paper tones, crisp corners, and a docked player bar.",
  "author": "Your Name",
  "appearance": "appearance.json"
}
```

`appearance.json`

```json
{
  "schema": 1,
  "variants": [
    {
      "id": "light",
      "name": "Paper",
      "base": "light",
      "tokens": {
        "colors": {
          "ground": "#F4EFE6",
          "surface": "#ECE5D8",
          "raised": "#E2D9C8",
          "ink": "#2B2620",
          "muted": "#6B6256",
          "accent": "#B4532A"
        },
        "shape": { "corner": "rounded", "radiusScale": 0.6, "borderWidth": 1 },
        "motion": { "durationScale": 0.8, "bounce": 0.0, "pageTransition": "fade" }
      }
    },
    {
      "id": "dark",
      "name": "Ink",
      "base": "dark",
      "tokens": {
        "colors": { "ground": "#121316", "surface": "#1A1C21", "accent": "#7AA2F7" }
      }
    }
  ],
  "components": {
    "playerBar": { "style": "docked", "height": 68, "progress": "edge" }
  }
}
```

Install via **Settings → Plugins → Install Plugin** (GitHub link, `.zip`, `plugin.json` link, or local folder), then select it under **Settings → General → Appearance**.

## Manifest rules (`plugin.json`)

When `"kind": "appearance"` is set:
- `main`, `permissions`, `settings`, `navigation`, and `playback` **must not be present** (rejected at parse/install time).
- `appearance` defaults to `appearance.json` and must be a safe relative `.json` path inside the plugin folder.
- An update that changes `kind` between `appearance` and `code` is never auto-installed and displays a prominent warning in the install dialog.

## File allowlist and limits

| Category | Allowed files | Limits |
| --- | --- | --- |
| Data | `.json` | ≤ 1 MB each |
| Raster images | `.png`, `.jpg`, `.jpeg`, `.webp` | ≤ 4 MB, ≤ 4096 × 4096 (verified from header before decode) |
| Vector icons | `.svg` | ≤ 512 KB, ≤ 256 elements; strict static geometric tag allowlist (no DTD/ENTITY, `<script>`, `<foreignObject>`, `<use>`, `<style>`, `<filter>`, `on*` handlers, or external `href`/`url()`) |
| Fonts | `.ttf`, `.otf` | ≤ 4 MB each, ≤ 8 files; standalone sfnt structure verified (no embedded `SVG ` or bitmap font tables); decoded only on activation |
| Docs | `.md`, `.txt`, `LICENSE*` | ≤ 256 KB |
| Package total | — | ≤ 20 MB, ≤ 500 files, directory depth ≤ 8, no symlinks |

Any disallowed file (such as `.js`, `.wasm`, or native binaries) rejects the package at both install and load time.

## Tokens

All fields are optional and merge over the variant's `base` (`"dark"` or `"light"`):

- `colors`: `ground`, `surface`, `raised`, `hover`, `line`, `ink`, `muted`, `faint`, `thumb`, `floating`, `tip`, `accent`, `heart` (`#RRGGBB` or `#AARRGGBB`).
- `swatches`: up to 12 `#hex` accent choices.
- `cover`: `{ "enabled": bool, "saturation": 0..1, "strength": 0..1 }` controls album/Now Playing cover-art tinting.
- `type`: `{ "weightDelta": -300..300, "sizeScale": 0.85..1.25, "letterSpacing": -1..2, "cjkWeight": "auto" | "off" }`.
- `shape`: `{ "corner": "squircle" | "rounded" | "sharp", "radiusScale": 0..1.5, "borderWidth": 0..3 }`.
- `motion`: `{ "durationScale": 0..2, "bounce": 0..0.6, "pageTransition": "slide" | "fade" | "none" }`.

## Fonts, icons, and images

- `fonts`: slots `body`, `semi`, `wide` can reference a system family (`{ "system": "Inter" }`), alias another slot (`"body"`), or point to bundled `.ttf`/`.otf` files by weight (`{ "400": "fonts/Regular.ttf", "700": "fonts/Bold.ttf" }`).
- `icons`: `{ "dir": "icons", "tint": true }`. Place `<size>/<name>.png|svg` (`16`, `20`, `24`) or `<name>.svg` to override any built-in icon by name; missing icons fall back to built-in.
- `images`: `{ "key": "images/bg.png" }` declares local images usable by `image` nodes in surface templates.

## Component options (`components`)

- `rail`: `width` (56–220), `style` (`icons` | `compact` | `labeled`), `showLogo`, `divider`.
- `playerBar`: `style` (`floating` | `docked`), `height` (52–96), `progress` (`inline` | `edge` | `hidden`), `coverShape` (`rounded` | `sharp` | `vinyl`), `segmentGap` (0–20).
- `trackRow`: `height` (40–80), `showCover`, `zebra`, `divider`.
- `cards`: `coverRadius` (0–32), `shadow` (`soft` | `none` | `strong`), `titleLines` (1–3).
- `nowPlaying`: `layout` (`split` | `centered` | `lyricsFirst`), `background` (`coverGradient` | `coverBlur` | `solid`), `lyricsAlign` (`start` | `center`), `inactiveLyricOpacity` (0.1–0.8).
- `artistPage`: `discography` (`shelf` | `grid`, default `shelf`).
- `library`: `songs` (`timeline` | `list` | `grid`, default `timeline`), `albums` (`shelf` | `grid`, default `shelf`), `playlists` (`cards` | `grid`, default `cards`), `artists` (`cloud` | `grid`, default `cloud`).
- `density`: `compact` | `default` | `comfortable`.

## User-configurable options (`options`)

An appearance plugin may declare a top-level `options` array in `appearance.json` to let users customize specific `components.*` fields from its Settings dialog in **Settings → Plugins**:

```json
{
  "options": [
    {
      "key": "artistDiscography",
      "target": "components.artistPage.discography",
      "label": "Artist discography layout",
      "help": "Choose between a horizontal shelf or a multi-row grid.",
      "type": "select",
      "default": "grid",
      "choices": [
        { "value": "grid", "label": "Multi-row grid" },
        { "value": "shelf", "label": "Horizontal shelf" }
      ]
    }
  ]
}
```

- Supported `type` values: `"select"` (requires non-empty `choices`) and `"boolean"` (`"true"` / `"false"`).
- `target` must be a dotted path under `components.*` (e.g. `components.artistPage.discography`, `components.library.artists`, `components.trackRow.zebra`).
- `label`, `help`, and choice `label` strings are localized through the plugin's `locales/<lang>.json` files.

## Surface templates (`surfaces`)

Supported surfaces: `shell`, `rail`, `playerBar`, `nowPlaying`, `trackRow`, `albumCard`, `playlistCard`, `artistBubble`, `pageHeader`, `toast`. Settings and security dialogs are never templatable.

- **Primitives**: `row`, `column`, `stack`, `box`, `spacer`, `align`, `scroll`, `text` (≤ 200 chars), `image`, `icon`.
- **Bound elements**: `track.cover`, `track.title`, `track.artists`, `track.album`, `track.source`, `time.elapsed`, `time.total`, `lyric.current`, `queue.name`, `control.playPause`, `control.prev`, `control.next`, `control.shuffle`, `control.repeat`, `control.like`, `control.volume`, `control.queue`, `control.scrubber`, `control.miniLyric`, `nav.home`, `nav.discover`, `nav.library`, `nav.search`, `nav.settings`, `nav.back`, `nav.sourceAvatar`, `window.buttons`, `window.dragArea`.
- **Slots**: `slot.page`, `slot.lyrics`, `slot.queue`, `slot.comments`, `slot.similar`, `slot.art`.
- **Invariants**: `shell` must contain exactly one unconditionally visible `slot.page` and at least one unconditionally visible `nav.settings`; `flex` is only valid inside `row`/`column`; `scroll` cannot nest or contain `slot.page`; max 2,000 nodes, depth 32, and 4 blur nodes per surface (no blur on repeating item surfaces).
- **Interactive box styles**: `box` nodes support optional `hoverBackground`, `hoverOpacity`, and localized `tip` (≤ 120 chars) alongside `onTap`.
- **Animated visibility**: any node with `visible` may set `"animate": true` to smoothly transition size/flex share, gap, and opacity when its condition toggles (respects `tokens.motion.durationScale`).
- **Conditions** (`visible` / `when`): boolean expressions using `&&`, `||`, `!`, `==`, `!=`, `<`, `<=`, `>`, `>=` over allowlisted keys (`player.playing`, `player.hasQueue`, `player.shuffle`, `player.repeat`, `player.liked`, `player.hasLyrics`, `player.lyricsLoading`, `player.muted`, `player.volume`, `track.mv`, `nowPlaying.open`, `nowPlaying.tab`, `nowPlaying.hasComments`, `nowPlaying.hasSimilar`, `nav.route`, `nav.hasHome`, `nav.hasDiscover`, `nav.canBack`, `nav.canForward`, `rail.showLogo`, `window.width`, `window.height`, `platform`, `source.local`, `theme.dark`).
- **Actions** (`onTap` on `box` only): allowlisted playback, Now Playing, navigation, source switcher, and window actions (`window.*` restricted to `shell`, `rail`, and `pageHeader`).

> Note: Installing from a loose `plugin.json` URL downloads referenced `tokens`, `components`, `surfaces`, `fonts`, and `images`, but cannot list directory-based `icons/` or `locales/` folders. Distribute icon/locale packages as a GitHub repository or `.zip`.

## Recovery and safe mode

- Activating a new appearance shows an unspoofable 15-second **Keep this appearance?** banner (defaults to Keep after 15 seconds, with one-click **Revert** during the countdown).
- Press `Cmd/Ctrl + ,` at any time to open **Settings** (never templatable, disables custom `shell`, and automatically falls back to the built-in look if contrast is unreadable).
- Launch with `--safe-mode` to temporarily bypass any custom appearance without clearing your saved preference.
- If a surface template throws during rendering, that surface falls back to built-in; after 3 failures in one session, the custom appearance is disabled automatically.
