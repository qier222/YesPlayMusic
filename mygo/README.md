# YesPlayMusic (Go)

From version 3.2, YesPlayMusic is written in Go with
[MyGo](https://github.com/egoist/mygo), a native UI toolkit that needs no cgo.
This folder is the whole app: the window and its pages, the player (libmpv,
loaded at run time), the local library, the JavaScript plugin host, the MCP
server and the system integration of macOS, Windows and Linux. Plugins and
their API are unchanged; see [docs/plugins.md](../docs/plugins.md).

## Requirements

- [Go](https://go.dev/dl/) 1.27.3 or later (see `go.mod`). No C toolchain:
  every platform cross-compiles from any machine with `CGO_ENABLED=0`.
- libmpv at run time:
  - **macOS**: `brew install mpv` (the app looks in `/opt/homebrew/lib` and
    `/usr/local/lib`; a packaged app carries its own in `Contents/Frameworks`).
  - **Linux**: `libmpv.so.2` (Debian/Ubuntu `libmpv2`, Fedora `mpv-libs`),
    GTK 4.14 or later and, for web sign-in, WebKitGTK 6.0
    (`libwebkitgtk-6.0-4`).
  - **Windows**: `libmpv-2.dll` beside the exe; `scripts/package.sh` fetches
    media_kit's build and checks its SHA-256 pin.
- macOS only, optional: the Xcode command line tools, to build the Dynamic
  Island (`scripts/island.sh`) and the audio tap (`scripts/tap.sh`).

## Run and test

```sh
cd mygo
go run .                       # a development build
YPM_MUTE=1 go run .            # the same, silent
go vet ./...
go test -race ./...
```

Cross-compile check, as CI does:

```sh
for os in darwin linux windows; do for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -o /dev/null . || echo "$os/$arch failed"
done; done
```

## Package

`scripts/package.sh <target> [out-dir]` builds a release package into
`out-dir` (default `/tmp/ypm-dist`):

| Target | Output |
|---|---|
| `macos` | `YesPlayMusic.app` and a .zip, for this Mac's architecture, signed ad hoc |
| `windows-x64`, `windows-arm64` | a folder and a .zip with the exe and `libmpv-2.dll` |
| `linux-amd64`, `linux-arm64` | a .tar.gz with the binary, the .desktop entry and the icon |

The version comes from `appVersion` in `system.go`, the only place it is
written. Nothing is uploaded, notarized or signed with a real certificate.

## Layout

| Path | What it holds |
|---|---|
| `main.go`, `system.go` | start-up, the window and the wiring of every part |
| `menubar.go`, `tray.go`, `dock.go`, `island.go`, `thumbbar.go`, `titlebar.go`, `mpris_linux.go`, `notify_linux.go`, `appid_*.go` | system integration per platform |
| `migrate.go` | adopts the data of the Flutter version (3.1 and before) |
| `internal/model` | the music types every layer shares |
| `internal/player` | playback with libmpv, loudness, the spectrum |
| `internal/library` | finds and reads the user's music files |
| `internal/plugin` | the JavaScript runtime and `host.*` API of plugins |
| `internal/cache` | what is kept on disk: artwork, thumbnails, colours, requests |
| `internal/platform` | data folders, proxy, releases, per-OS services |
| `internal/app/*` | app logic without UI: playback, library, playlists, settings, plugins, shortcuts… |
| `internal/ui/*` | pages, shell, widgets, theme, translations (`l10n/arb`) |
| `internal/mcp` | the MCP server for AI assistants |
| `internal/analytics` | anonymous usage stats, only in release builds |
| `native/island`, `native/tap` | the macOS Swift and C helpers, loaded with purego |
| `scripts` | packaging, the native helpers, Windows resources (`winres`) |
| `packaging` | the icons and the Linux .desktop entry the packages carry |

`architecture_test.go` checks the layering: `internal/app` and below never
import UI.
