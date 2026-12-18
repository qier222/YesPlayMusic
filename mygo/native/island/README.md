# Dynamic Island

The player around the notch, in Swift: `DynamicIsland.swift` and `Spectrum.swift`
are copies of the Flutter app's, from `macos/Runner/`. `Bridge.swift` is the C
interface that `internal/platform/island_darwin.go` loads with purego, without
cgo. `Testing.swift` is for the tests alone and is not shipped.

- `scripts/package.sh macos` builds the library and puts it in the app.
- For `go run .` (in `mygo/`), run `scripts/island.sh` once, and again after a
  change here. It needs the Xcode command line tools and writes
  `native/island/build/libypmisland.dylib`. Without it the app runs, logs that
  the library is missing and shows no island.
- A development build has the island off until it is turned on in Settings ›
  General. With `YPM_MUTE` set, as for tests, it never shows.
- `go test ./internal/platform` builds it with `Testing.swift` and draws it
  without showing it on a screen. Add `-artifacts -outputdir DIR` to keep the
  pictures.

What differs from the originals, marked `Go:` in the code:

| Change | Why |
| --- | --- |
| `openApp` only sends `openNowPlaying`; `mainWindow` is gone | The window belongs to Go, which shows it |
| `LiveSpectrumTap` gets its function from `Bridge.swift`, not from `dlsym` | Go measures the sound |
| `offscreen`, and `panel` and `watching` can be read | Tests make the panel without showing it or watching the mouse |
