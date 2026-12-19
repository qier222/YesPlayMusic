# macOS audio engine

The app loads its own **libmpv 0.42.0** at `Contents/Frameworks/libmpv.2.dylib`.
It is built from pinned upstream sources with CoreAudio, Apple TLS and an
audio-oriented FFmpeg configuration. It does not bundle a standalone mpv
executable, media_kit or a contributor's test binary. Windows and Linux
packaging are independent.

Run `brew install meson ninja pkgconf` on a Mac with Xcode command line tools
and the app's Go toolchain. From `mygo/`, run `scripts/package.sh macos-arm64`
or `scripts/package.sh macos-x64`. Both build for macOS 13.0. All target
libraries are built for the requested architecture, including when cross-building.
The script checks the source digests, external load commands, deployment floor
and app signature. On native runners CI loads the bundled library, reads back
its actual version, decodes a left/right WAV to PCM, and exercises the player's
HTTP and equalizer paths. These tests do not exercise hardware channel mapping.

## Source and redistribution

`sources.lock` lists the source URL and SHA-256 for each archive. libmpv is
built with GPL features off; FFmpeg uses neither GPL nor nonfree features.
The app links to neither at Go link time. Library notices accompany the app
in `Contents/Resources/libmpv`; this build uses the FreeType License.
In mpv 0.42.0, CoreAudio needs two existing helpers that its Meson recipe
only compiles with the Cocoa GUI. The accompanying build-list patch enables
that source file for audio-only builds; it does not change playback code.
When distributing the macOS app, publish the matching
`YesPlayMusic-<version>-macos-libmpv-source.tar` beside it (the release
workflow does this). It contains these instructions, the exact build script,
source lock, build-list patch and **all** input source archives, including the dependencies.
Portions of this software are copyright © 1996–2025 The FreeType Project
(https://freetype.org). All rights reserved.
No private keys are needed to build or replace the engine.

To rebuild offline from that tar, unpack it, set `MPV_SOURCES` to the absolute
path of its `source-bundle/archives`, then rerun packaging. To build just the
replaceable dylib, create an empty work directory and a staging app with
`Contents/Frameworks` and `Contents/Resources`. Run the source bundle's
`build.sh <arm64|x86_64> <absolute-work-dir> <absolute-staging-app> <absolute-output-source-tar>`.
After changing a dylib, sign the modified development app ad hoc with
`mygo/scripts/macos-sign.sh /path/to/YesPlayMusic.app -`.

For [#2541](https://github.com/qier222/YesPlayMusic/issues/2541), test on the
reported Apollo / multi-output configuration with the left and right speakers
mapped to channels 3 and 4. A left-only/right-only file should play from only
the matching speaker, in both the new bundle and a known-good reference player.
Do not infer this from a successful CI decode or from perceived soundstage width.
