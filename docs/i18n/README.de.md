<div align="center">

# YesPlayMusic

**Deine ganze Musik, in einem ausgereiften Player.**

Ein Open-Source-Desktop-Musikplayer für macOS, Windows und Linux — mit Plugin-Unterstützung.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | Deutsch | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Download](#download) · [Funktionen](#funktionen) · [Screenshots](#screenshots) · [Plugins installieren](#plugins-installieren) · [Plugins entwickeln](#plugins-entwickeln) · [KI-Assistenten (MCP)](#ki-assistenten-mcp) · [Aus dem Quellcode bauen](#aus-dem-quellcode-bauen)

</div>

## Was ist das

YesPlayMusic ist ein plattformübergreifender Open-Source-Desktop-Musikplayer für macOS, Windows und Linux. Mit seiner klaren, sorgfältig gestalteten Oberfläche vereint er deine lokale Mediathek und pluginbasierte Musikquellen an einem Ort — ganz ohne Ballast. Ob du deine eigene Sammlung hörst oder dein Setup mit Plugins erweiterst: Bei YesPlayMusic steht immer deine Musik im Mittelpunkt.

Die App wurde in Flutter von Grund auf neu geschrieben (die alte Electron-Version liegt auf dem [`1.x`-Branch](https://github.com/qier222/YesPlayMusic/tree/1.x)) und wird **ohne jeden Online-Musikdienst ausgeliefert**: Lokale Musik spielt sie direkt ab, Online-Kataloge, Playlists, Liedtexte, Kommentare und mehr kommen allesamt von Plugins. Plugins laufen in einer in die App eingebauten Sandbox; in ihren Manifesten ist deklariert, auf welche Websites, lokale App-Kanäle und Programme sie zugreifen dürfen.

## Download

Laden Sie das Paket für Ihr System von der [Releases-Seite](https://github.com/qier222/YesPlayMusic/releases/latest) herunter:

| System | Datei | Hinweise |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Für M-Serie-Chips |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Separater Intel-Build |
| Windows 10/11 x64 | `-windows-x64-setup.exe` oder `-portable.zip` | Das Installationsprogramm ist nicht signiert; bei einer SmartScreen-Warnung auf „Weitere Informationen → Trotzdem ausführen“ klicken |
| Linux x64 / arm64 | `-linux-x64.tar.gz` oder `-linux-arm64.tar.gz` | Erfordert libmpv: `sudo apt install libmpv2` (`libmpv1` auf älteren Distributionen). Das Plugin-Feature `host.webSignIn` benötigt außerdem `libwebkit2gtk-4.1-0`; die App läuft ohne es, aber die Web-Anmeldung ist nicht verfügbar. |

Die offiziellen macOS- und Windows-Builds nutzen Sparkle bzw. WinSparkle für Updates. Unter Linux und in eigenen Builds ohne diese Updater werden neue Versionen unter Einstellungen → Über angezeigt.

## Funktionen

- **Eine Mediathek wie ein Plattenregal**: Alben stehen wie Buchrücken im Regal, sortiert nach Titel oder Veröffentlichungsdatum; Titel werden nach dem Monat gruppiert, in dem sie hinzugefügt wurden, und Künstler erscheinen als Blasen.
- **3D-Coverflow**: Blättern Sie per Ziehen, Scrollen oder Pfeiltasten durch Alben, Playlists, Titel und Künstler – ein Klick startet die Wiedergabe. Zu öffnen am rechten Ende der Tab-Leiste der Mediathek.
- **Farben aus dem Cover**: Die Album- und Wiedergabeseite übernehmen ihren Hintergrund aus der dominierenden Farbe des Covers; 6 Akzentfarben zur Auswahl (Flieder, Himmel, Minze, Sonne, Rose, Flamme).
- **Aktuelle Wiedergabe**: Liedtexte mit Übersetzungen, die Warteschlange, ähnliche Titel und Kommentare zu Titeln – alles auf einer Seite.
- **Wiedergabe**: Gapless-Wiedergabe, Lautstärkenormalisierung per ReplayGain, ein 10-Band-Equalizer mit Presets und ein Sleep-Timer mit Fade-out.
- **Lokale Musik**: Durchsucht Ihre Musikordner – mit Fortschrittsanzeige und Abbruchmöglichkeit – und liest Tags, eingebettete Cover und `.lrc`-Liedtexte; unterstützt FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE und mehr.
- **Mehrere Musikquellen**: Lokale Musik und Plugins mit Suche oder Mediathek sind eigenständige Musikquellen; Klick oder Rechtsklick auf den Avatar unten links wechselt die Quelle. Startseite, Entdecken, Suche, Alben, Künstler und Playlists kommen jeweils aus der aktuellen Quelle.
- **Systemintegration**: Mediensteuerung und aktuelle Wiedergabe im macOS-Kontrollzentrum, auf dem Sperrbildschirm und im Dynamic-Island-Miniplayer, Windows-Mediensteuerung mit Taskleisten-Miniaturansichten und Tray-Symbol sowie Linux-MPRIS; folgt dem Systemproxy.
- **Tastatursteuerung**: Häufige Aktionen haben Tastenkürzel, die beim Tippen nicht ausgelöst werden.

### Screenshots

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Mediathek" width="100%" /><br /><sub>Mediathek: Alben in einem Plattenregal, darunter eine Zeitleiste der Veröffentlichungen</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D-Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: Der Hintergrund folgt der dominierenden Farbe des Covers</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Aktuelle Wiedergabe" width="100%" /><br /><sub>Aktuelle Wiedergabe: Liedtexte und Übersetzungen</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Kommentare" width="100%" /><br /><sub>Aktuelle Wiedergabe: Kommentare zu Titeln</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Startseite" width="100%" /><br /><sub>Startseite: bereitgestellt von der aktuellen Musikquelle</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Suche" width="100%" /><br /><sub>Suche</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Künstler" width="100%" /><br /><sub>Künstler</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Einstellungen" width="100%" /><br /><sub>Einstellungen: 6 Akzentfarben</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugins" width="100%" /><br /><sub>Einstellungen: Plugins</sub></td>
  </tr>
</table>

### Weitere Projekte vom Entwickler von YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind – Lieblingsmusik auf dem iPhone und iPad sammeln, nach eigenem Geschmack gestalten und abspielen">
    </picture>
  </a>
</p>

## Plugins installieren

**Offizielle Plugins**

| Plugin | Für |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby-Server |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin-Server |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex-Server |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache und andere Subsonic-kompatible Server |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | WebDAV-Server: ein NAS, Nextcloud, OpenList / AList und mehr |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling zu Last.fm mit Ihrem eigenen API-Schlüssel |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling zu ListenBrainz und kompatiblen Servern |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Zeigen Sie in Ihrem Discord-Profil, was Sie gerade hören |

**Plugins von Drittanbietern**: Suchen Sie auf GitHub nach dem Thema [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Bitte fügen Sie dieses Thema Ihrem Repository hinzu, wenn Sie ein Plugin veröffentlichen.

**Installation**: Einstellungen → Plugins → Plugin installieren. Offizielle Plugins installieren sich mit einem Klick; für Plugins von Drittanbietern fügen Sie einen GitHub-Repository-, Release- oder .zip-Link ein oder installieren aus einem lokalen Ordner. Stellt das Plugin eine Musikquelle bereit, wechseln Sie per Klick oder Rechtsklick auf den Avatar unten links zu ihr.

**Sicherheit**: Ein Plugin zu installieren bedeutet, fremden Code auf Ihrem Computer auszuführen – installieren Sie daher nur Plugins, denen Sie vertrauen. Die Einschränkungen, die die App für Plugins vorsieht, sind in [SECURITY.md](../../SECURITY.md) beschrieben; die wichtigsten sind:

- jedes Plugin läuft in einer eigenen QuickJS-Sandbox, kann weder Dateien lesen oder schreiben noch Prozesse direkt starten und unterliegt Speicher- und Zeitlimits;
- es kann nur auf Websites zugreifen, die in `permissions.network` deklariert sind;
- es kann nur lokale App-Kanäle nutzen, die in `permissions.ipc` deklariert sind;
- das Starten eines Programms auf Ihrem Computer (etwa `yt-dlp`) muss im Manifest deklariert und von Ihnen in den Einstellungen gesondert erlaubt werden.

## Plugins entwickeln

Ein Plugin besteht aus einer `plugin.json` plus einem JavaScript-Modul; die App zeigt die Funktionen an, die die exportierten Funktionen bereitstellen.

Startseite und Entdecken-Seite gestalten die Plugins selbst: Die App bietet mehrere eingebaute Komponenten (Spezialmodus-Karten, horizontale Kartenregale, seitenweise Titelraster, Charts, Kartenraster), die Plugins frei kombinieren können. Brauchen Sie eine andere Art von Komponente, [öffnen Sie bitte ein Issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Die vollständige API beschreibt der [Plugin-Entwicklungsleitfaden](../plugins.md).

## KI-Assistenten (MCP)

Die App enthält einen eingebauten MCP-Server, mit dem KI-Agenten wie Claude und Cursor für Sie nach Titeln suchen, Musik abspielen und die Warteschlange sowie Playlists verwalten können. Aktivierung unter Einstellungen → MCP. Standardmäßig lauscht er nur auf `127.0.0.1:18888`; Token-Authentifizierung und ein Nur-Lesen-Modus lassen sich aktivieren.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Clients, die nur stdio unterstützen, können die Bridge `bin/ypm_mcp_bridge.dart` aus diesem Repository nutzen; die Einstellungsseite kann die Konfiguration für Sie kopieren.

## Aus dem Quellcode bauen

Erfordert Flutter 3.50.1 oder neuer (Dart 3.14, das Build Hooks nutzt, um das mitgelieferte QuickJS zu kompilieren).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # oder windows / linux
flutter test
```

Zusätzliche Anforderungen je Plattform:

- **macOS**: Xcode und CocoaPods. Siehe [Releasing](../releasing.md#build-packages-locally), um ein Paket für eine bestimmte Architektur zu bauen.
- **Windows**: Visual Studio 2022 mit der Workload „Desktopentwicklung mit C++“
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Unter Linux arm64 installieren Sie Flutter aus seinem Git-Tag, [wie es die CI tut](../../.github/workflows/ci.yml).

## Feedback

- Probleme und Vorschläge bitte in den [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose) melden.
- Sicherheitsprobleme bitte vertraulich melden; siehe [SECURITY.md](../../SECURITY.md).

## Lizenz

[GPL-3.0](../../LICENSE). Komponenten von Drittanbietern und deren Lizenzen sind in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) aufgeführt; den Versionsverlauf finden Sie in [CHANGELOG.md](../../CHANGELOG.md) (auf Chinesisch).
