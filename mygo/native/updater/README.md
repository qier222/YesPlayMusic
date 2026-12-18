# Updater (macOS)

`Updater.swift` is the C interface of [Sparkle](https://sparkle-project.org),
which `internal/platform/updater_darwin.go` loads with purego, without cgo, as
the Dynamic Island's. It does what the Flutter app's `auto_updater` did: the
feed is `releases/latest/download/appcast-macos.xml` (Apple silicon) or
`appcast-macos-x64.xml` (Intel), and the EdDSA key is `SUPublicEDKey` in
`Info.plist`, so the apps of 3.1 and later update to each other.

- `scripts/updater.sh` downloads Sparkle (pinned by SHA-256) and builds
  `libypmupdater.dylib` beside `Sparkle.framework` in `native/updater/build/`.
- `scripts/package.sh macos-*` puts both in the app, with `SUPublicEDKey`, when
  `SPARKLE_PUBLIC_KEY` is set; the binary then has `main.updates=sparkle`.
  Without it the app checks GitHub's latest release and links to it, as
  development builds and Linux do.

On Windows, `internal/platform/updater_windows.go` calls WinSparkle.dll, which
`package.sh windows-*` puts beside the exe.
