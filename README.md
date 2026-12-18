<div align="center">

# YesPlayMusic

**All your music, in one refined player.**

An open-source desktop music player for macOS, Windows, and Linux — with plugin support.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](./LICENSE)

English | [简体中文](README.zh-CN.md) | [繁體中文](docs/i18n/README.zh-Hant.md) | [日本語](docs/i18n/README.ja.md) | [한국어](docs/i18n/README.ko.md) | [Français](docs/i18n/README.fr.md) | [Deutsch](docs/i18n/README.de.md) | [Español](docs/i18n/README.es.md) | [Русский](docs/i18n/README.ru.md) | [Português](docs/i18n/README.pt.md) | [Bahasa Indonesia](docs/i18n/README.id.md) | [Italiano](docs/i18n/README.it.md) | [Türkçe](docs/i18n/README.tr.md) | [Tiếng Việt](docs/i18n/README.vi.md) | [ไทย](docs/i18n/README.th.md) | [Polski](docs/i18n/README.pl.md) | [Nederlands](docs/i18n/README.nl.md)

[Download](#download) · [Features](#features) · [Screenshots](#screenshots) · [Installing plugins](#installing-plugins) · [Writing plugins](#writing-plugins) · [AI assistants (MCP)](#ai-assistants-mcp) · [Building from source](#building-from-source)

</div>

## What is this

YesPlayMusic is an open-source, cross-platform desktop music player for macOS, Windows, and Linux. Designed with a clean, carefully crafted interface, it brings your local library and plugin-powered sources together in one place — without the clutter. Whether you're playing personal collections or extending your setup with plugins, YesPlayMusic keeps the focus on your music.

Rewritten from scratch, now in Go with [MyGo](https://github.com/egoist/mygo) (3.0 and 3.1 were Flutter; the old Electron version is on the [`1.x` branch](https://github.com/qier222/YesPlayMusic/tree/1.x)), it **ships with no online music service**: it plays local music out of the box, and online catalogs, playlists, lyrics, comments and so on all come from plugins. Plugins run in a sandbox built into the app; their manifests declare which websites, local app channels and programs they can access.

## Download

Download the package for your system from [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| System            | File                                          | Notes                                                                                      |
| ----------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------ |
| macOS 13+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | M-series chips |
| macOS 13+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Separate Intel build |
| Windows 10/11 x64 | `-windows-x64-setup.exe` or `-portable.zip`   | The installer is not code-signed; if SmartScreen warns, click "More info → Run anyway"     |
| Windows 10/11 arm64 | `-windows-arm64-setup.exe` or `-portable.zip` | Windows on ARM; the installer is also not code-signed |
| Linux x64 / arm64 | `-linux-x64.tar.gz` or `-linux-arm64.tar.gz`  | Requires libmpv (`sudo apt install libmpv2`) and GTK 4.14 or later (Ubuntu 24.04 or later). Plugin `host.webSignIn` also needs WebKitGTK 6.0 (`libwebkitgtk-6.0-4`); the app runs without it, but web sign-in is unavailable. The README in the archive says how to install it. |

The official macOS and Windows builds use Sparkle and WinSparkle for updates; 3.0 and 3.1 update to 3.2 the same way (on macOS 13 or later). On Linux and in source builds without these updaters, new versions are shown in Settings → About.

## Features

- **A record-shelf library**: albums stand on a shelf like book spines, sorted by title or release date; songs are grouped by the month they were added, and artists are shown as bubbles.
- **3D Coverflow**: flip through albums, playlists, songs and artists by dragging, scrolling or using the arrow keys, and click to play. Open it at the right end of the Library tab row.
- **Colors from cover art**: the album and Now Playing pages take their background from the cover's dominant color; choose from 6 accent colors (Lilac, Sky, Mint, Sun, Rose, Flame).
- **Now Playing**: lyrics with translations, the play queue, similar songs and song comments, all on one page.
- **Playback**: gapless playback, ReplayGain volume normalization, a 10-band equalizer with presets, and a sleep timer with fade-out.
- **Local music**: scans your music folders — with progress and a cancel option — and reads tags, embedded cover art and `.lrc` lyrics; supports FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE and more.
- **Multiple music sources**: local music and plugins that provide search or a library are separate music sources; click or right-click the avatar in the bottom-left corner to switch. Home, Explore, Search, albums, artists and playlists all come from the current source.
- **System integration**: media controls and Now Playing in the macOS Control Center, lock screen and Dynamic Island mini player, Windows system media controls with taskbar thumbnail buttons and a tray icon, and Linux MPRIS; follows the system proxy.
- **Keyboard control**: common actions have shortcuts, which won't fire while you're typing.

### Screenshots

<table>
  <tr>
    <td colspan="2" align="center"><img src="docs/screenshots/en/library_bcb62.webp" alt="Library" width="100%" /><br /><sub>Library: albums on a record shelf, with a release-date timeline below</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: background follows the cover's dominant color</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/en/now-playing_5f60c.webp" alt="Now Playing" width="100%" /><br /><sub>Now Playing: lyrics and translations</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/en/comments_d4007.webp" alt="Comments" width="100%" /><br /><sub>Now Playing: song comments</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/en/home_1ae93.webp" alt="Home" width="100%" /><br /><sub>Home: provided by the current music source</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/en/search_85da5.webp" alt="Search" width="100%" /><br /><sub>Search</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/en/artist_b34af.webp" alt="Artist" width="100%" /><br /><sub>Artist</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/en/settings-general_93a1e.webp" alt="Settings" width="100%" /><br /><sub>Settings: 6 accent colors</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/en/settings-plugins_db41c.webp" alt="Plugins" width="100%" /><br /><sub>Settings: plugins</sub></td>
  </tr>
</table>

### Also by the creator of YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./docs/images/profile-rewind-dark.png">
      <img src="./docs/images/profile-rewind-light.png" width="100%" alt="Rewind — Collect, style and play the music you love on iPhone and iPad">
    </picture>
  </a>
</p>

## Installing plugins

**Official plugins**

| Plugin   | For                                                                  |
| -------- | -------------------------------------------------------------------- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby servers                                                         |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin servers                                                     |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex servers                                                         |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache and other Subsonic-compatible servers |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav)   | WebDAV servers: a NAS, Nextcloud, OpenList / AList and more |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling to Last.fm with your own API key |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling to ListenBrainz and compatible servers |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Show what you're listening to on your Discord profile |

**Third-party plugins**: search GitHub for the [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) topic. Please add this topic to your repository when you publish a plugin.

**How to install**: Settings → Plugins → Install Plugin. Official plugins install with one click; for third-party plugins, paste a GitHub repository, Release or .zip link, or install from a local folder. If the plugin provides a music source, click or right-click the avatar in the bottom-left corner to switch to it.

**Security**: installing a plugin means running someone else's code on your computer, so only install plugins you trust. The restrictions the app places on plugins are described in [SECURITY.md](SECURITY.md); the main ones are:

- each plugin runs in its own QuickJS sandbox, cannot read or write files or start processes directly, and has memory and time limits;
- it can only access the websites declared in `permissions.network`;
- it can only connect to local app channels declared in `permissions.ipc`;
- launching a program on your computer (such as `yt-dlp`) must be declared in the manifest and separately allowed by you in Settings.

## Writing plugins

A plugin is a `plugin.json` plus a JavaScript module; the app shows whatever features the exported functions provide.

Plugins lay out their own Home and Explore pages: the app has several built-in components (special-mode cards, horizontal card shelves, paged song grids, charts, card grids) that plugins can combine freely. If you need a different kind of component, please [open an issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

See the [plugin development guide](docs/plugins.md) for the full API.

## AI assistants (MCP)

The app has a built-in MCP server that lets AI agents such as Claude and Cursor search for songs, play music, and manage the queue and playlists for you. Turn it on in Settings → MCP. By default it only listens on `127.0.0.1:18888`, and you can enable token authentication and read-only mode.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Clients that only support stdio can run the app itself as a bridge (`YesPlayMusic --mcp-stdio`); the settings page can copy the configuration for you.

## Building from source

From 3.2 the app is written in Go with [MyGo](https://github.com/egoist/mygo), in [`mygo/`](mygo/). It needs Go 1.27.3 or later and, at run time, libmpv (`brew install mpv` on macOS, `libmpv2` on Linux, `libmpv-2.dll` beside the exe on Windows).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic/mygo
go run .
go test -race ./...
```

Packaging, cross-compiling and the layout of the code are described in [mygo/README.md](mygo/README.md).

## Feedback

- Report problems and suggestions in [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Report security issues privately; see [SECURITY.md](SECURITY.md).

## License

[GPL-3.0](LICENSE). Third-party components and their licenses are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md); see [CHANGELOG.md](CHANGELOG.md) for version history (in Chinese).
