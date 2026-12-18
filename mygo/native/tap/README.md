# Audio tap

What the playing bars and the Dynamic Island follow on macOS: the samples that
libmpv hands to the sound card. `tap.c` builds the tap of the Flutter version,
`audio_tap.c` (with `spectrum.c`), into a library that `internal/player/tap_darwin.go` loads
with purego, without cgo. The analysis itself is in Go, `spectrum.go`.

- `scripts/package.sh macos` builds the library and puts it in the app.
- For `go run .` (in `mygo/`), run `scripts/tap.sh` once. It needs the Xcode
  command line tools and writes `native/tap/build/libypmtap.dylib`. Without it
  the bars follow what a filter of libmpv measures, as on Linux, which is
  coarser.
