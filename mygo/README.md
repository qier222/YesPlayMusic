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
    `/usr/local/lib`). A packaged app loads its own libmpv 0.42.0 from
    `Contents/Frameworks`. See the [macOS audio build](packaging/macos/mpv/README.md) for tools, sources and verification.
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
| `macos-arm64`, `macos-x64` (`macos`: this Mac's) | `YesPlayMusic.app`, the .zip Sparkle installs and the .dmg (macOS 13+) |
| `windows-x64`, `windows-arm64` | a folder and the portable .zip with the exe and `libmpv-2.dll`; with `ISCC` set, the installer |
| `linux-x64`, `linux-arm64` | a .tar.gz with the binary, the .desktop entry, the icon and a README |

The names are the 3.1 releases'. The version comes from `appVersion` in
`system.go`, the only place it is written. Without keys the packages are
signed ad hoc and don't update themselves; `.github/workflows/release.yml`
sets the Developer ID, the notarization key and the update keys, as
[docs/releasing.md](../docs/releasing.md) describes. Nothing is uploaded.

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
| `native/island`, `native/tap`, `native/updater` | the macOS Swift and C helpers, loaded with purego (the updater calls Sparkle) |
| `scripts` | packaging, the native helpers, Windows resources (`winres`) |
| `packaging` | the icons, the Linux .desktop entry, the macOS entitlements, the Windows installer and the Flathub manifest |

`architecture_test.go` checks the layering: `internal/app` and below never
import UI.
