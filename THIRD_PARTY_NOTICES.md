# Third-Party Notices

English | [简体中文](THIRD_PARTY_NOTICES.zh-CN.md)

YesPlayMusic is licensed under the GNU General Public License v3.0 (see
[LICENSE](LICENSE)). It includes or links against the third-party components
listed below, which remain under their own licenses.

## Bundled in this repository

| Component | Location | License |
| --- | --- | --- |
| [QuickJS-ng](https://github.com/quickjs-ng/quickjs) v0.18.0 | `native/quickjs/` | MIT — see [native/quickjs/LICENSE](native/quickjs/LICENSE) |
| [Archivo](https://github.com/Omnibus-Type/Archivo) font family | `assets/fonts/` | SIL Open Font License 1.1 — see [assets/fonts/OFL.txt](assets/fonts/OFL.txt) |
| [apple-like-waves](https://github.com/kmgcc/apple-like-waves) (Dart/Swift port & golden vector fixture) | `lib/music/spectrum.dart`, `macos/Runner/Spectrum.swift`, `test/music/fixtures/alwave_short_pulse_6bands.json` | MIT — see [below](#apple-like-waves-mit-license) |

## Linked at build time

| Component | Used for | License |
| --- | --- | --- |
| [Flutter](https://flutter.dev) engine and framework | UI | BSD 3-Clause |
| [media_kit](https://github.com/media-kit/media-kit) | Audio playback | MIT |
| [libmpv](https://mpv.io) (shipped by `media_kit_libs_*` on macOS and Windows; system library on Linux) | Audio decoding and output | LGPL-2.1-or-later |
| [FFmpeg](https://ffmpeg.org) (used by libmpv) | Audio decoding | LGPL-2.1-or-later |
| [pointycastle](https://pub.dev/packages/pointycastle) | Cryptography for plugins | MIT |
| [flutter_svg](https://pub.dev/packages/flutter_svg) | Icons | MIT |
| [qr_flutter](https://pub.dev/packages/qr_flutter) | Sign-in QR codes | BSD 3-Clause |
| [audio_metadata_reader](https://pub.dev/packages/audio_metadata_reader) | Reading tags of local music | MIT |
| [auto_updater](https://pub.dev/packages/auto_updater) | Automatic updates | MIT |
| [Sparkle](https://sparkle-project.org) (macOS) | Automatic updates | MIT |
| [WinSparkle](https://winsparkle.org) (Windows) | Automatic updates | MIT |

The full dependency list with exact versions is in [pubspec.lock](pubspec.lock).

## Trademarks

YesPlayMusic does not include any music service. Names of third-party music
services mentioned in this repository or in plugins are trademarks of their
respective owners and are used only to describe compatibility.

## License texts

### apple-like-waves (MIT License)

```text
MIT License

Copyright (c) 2026 apple-like-waves contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
