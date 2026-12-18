<div align="center">

# YesPlayMusic

**Al je muziek, in één verfijnde speler.**

Een open-source desktop-muziekspeler voor macOS, Windows en Linux — met ondersteuning voor plug-ins.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | Nederlands

[Downloaden](#downloaden) · [Functies](#functies) · [Schermafbeeldingen](#schermafbeeldingen) · [Plug-ins installeren](#plug-ins-installeren) · [Plug-ins ontwikkelen](#plug-ins-ontwikkelen) · [AI-assistenten (MCP)](#ai-assistenten-mcp) · [Bouwen vanuit broncode](#bouwen-vanuit-broncode)

</div>

## Wat is dit

YesPlayMusic is een open-source, platformonafhankelijke desktop-muziekspeler voor macOS, Windows en Linux. Ontworpen met een rustige, zorgvuldig afgewerkte interface brengt de app je lokale bibliotheek en bronnen via plug-ins samen op één plek — zonder overbodige drukte. Of je nu je eigen collectie afspeelt of je set-up uitbreidt met plug-ins, YesPlayMusic houdt de aandacht bij je muziek.

De speler is vanaf nul herschreven in Flutter (de oude Electron-versie staat op de [`1.x`-branch](https://github.com/qier222/YesPlayMusic/tree/1.x)) en wordt **zonder enige online muziekdienst geleverd**: lokale muziek speelt direct af, en online catalogi, afspeellijsten, songteksten, reacties enzovoort komen allemaal van plug-ins. Plug-ins draaien in een in de app ingebouwde sandbox; hun manifesten verklaren tot welke websites, lokale app-kanalen en programma's ze toegang hebben.

## Downloaden

Download het pakket voor jouw systeem van [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Systeem | Bestand | Opmerkingen |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Voor Macs met een chip uit de M-serie |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Afzonderlijke Intel-versie |
| Windows 10/11 x64 | `-windows-x64-setup.exe` of `-portable.zip` | Het installatieprogramma is niet van een codehandtekening voorzien; als SmartScreen waarschuwt, klik dan op «Meer informatie → Toch uitvoeren» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` of `-linux-arm64.tar.gz` | Vereist libmpv: `sudo apt install libmpv2` (`libmpv1` op oudere distributies). `host.webSignIn` van plug-ins vereist ook `libwebkit2gtk-4.1-0`; de app werkt zonder, maar inloggen via het web is dan niet beschikbaar. |

De officiële macOS- en Windows-versies worden bijgewerkt met respectievelijk Sparkle en WinSparkle. Op Linux en bij eigen builds zonder deze updaters worden nieuwe versies getoond in Instellingen → Info.

## Functies

- **Een bibliotheek als een platenkast**: albums staan als boekenruggen op een plank, gesorteerd op titel of releasedatum; nummers worden gegroepeerd op de maand waarin ze zijn toegevoegd en artiesten worden als bubbels weergegeven.
- **3D Coverflow**: blader door albums, afspeellijsten, nummers en artiesten door te slepen, scrollen of de pijltjestoetsen te gebruiken, en klik om af te spelen. Open hem aan het rechteruiteinde van de tabbalk van de bibliotheek.
- **Kleuren uit albumhoezen**: de album- en afspeelpagina nemen hun achtergrond over van de dominante kleur van de hoes; kies uit 6 accentkleuren (Lila, Hemel, Munt, Zon, Roos, Vlam).
- **Nu aan het spelen**: songteksten met vertalingen, de wachtrij, vergelijkbare nummers en reacties op nummers, allemaal op één pagina.
- **Afspelen**: gapless afspelen, volumenormalisatie met ReplayGain, een equalizer met 10 banden en presets, en een slaaptimer met fade-out.
- **Lokale muziek**: scant je muziekmappen — met voortgang en een annuleeroptie — en leest tags, ingebedde hoezen en `.lrc`-songteksten; ondersteunt FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE en meer.
- **Meerdere muziekbronnen**: lokale muziek en plug-ins die zoeken of een bibliotheek aanbieden zijn aparte muziekbronnen; klik of rechtsklik op de avatar linksonder om te wisselen. Home, Ontdekken, Zoeken, albums, artiesten en afspeellijsten komen uit de huidige bron.
- **Systeemintegratie**: mediabediening en huidige weergave in het macOS-bedieningspaneel, op het toegangsscherm en in de Dynamic Island-minispeler; systeembediening voor media in Windows met knoppen op de taakbalkminiatuur en een systeemvakpictogram; MPRIS op Linux; volgt de systeemproxy.
- **Toetsenbordbediening**: veelgebruikte acties hebben sneltoetsen, die niet afgaan terwijl je typt.

### Schermafbeeldingen

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Bibliotheek" width="100%" /><br /><sub>Bibliotheek: albums in een platenkast, met daaronder een tijdlijn van releases</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: de achtergrond volgt de dominante kleur van de hoes</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Nu aan het spelen" width="100%" /><br /><sub>Nu aan het spelen: songteksten en vertalingen</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Reacties" width="100%" /><br /><sub>Nu aan het spelen: reacties op het nummer</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Home" width="100%" /><br /><sub>Home: geleverd door de huidige muziekbron</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Zoeken" width="100%" /><br /><sub>Zoeken</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Afspeellijst" width="100%" /><br /><sub>Afspeellijst</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artiest" width="100%" /><br /><sub>Artiest</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Instellingen" width="100%" /><br /><sub>Instellingen: 6 accentkleuren</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plug-ins" width="100%" /><br /><sub>Instellingen: plug-ins</sub></td>
  </tr>
</table>

### Andere projecten van de maker van YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Verzamel en personaliseer je favoriete muziek en speel die af op iPhone en iPad">
    </picture>
  </a>
</p>

## Plug-ins installeren

**Officiële plug-ins**

| Plug-in | Voor |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby-servers |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin-servers |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex-servers |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache en andere Subsonic-compatibele servers |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | WebDAV-servers: een NAS, Nextcloud, OpenList / AList en meer |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbelen naar Last.fm met je eigen API-sleutel |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbelen naar ListenBrainz en compatibele servers |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Laten zien wat je luistert op je Discord-profiel |

**Plug-ins van derden**: zoek op GitHub naar het onderwerp [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Voeg dit onderwerp toe aan je repository wanneer je een plug-in publiceert.

**Installeren**: Instellingen → Plug-ins → Plug-in installeren. Officiële plug-ins installeren met één klik; voor plug-ins van derden plak je een link naar een GitHub-repository, Release of .zip-bestand, of installeer je vanuit een lokale map. Als de plug-in een muziekbron levert, klik of rechtsklik dan op de avatar linksonder om ernaartoe te wisselen.

**Beveiliging**: een plug-in installeren betekent dat je andermans code op je computer uitvoert; installeer dus alleen plug-ins die je vertrouwt. De beperkingen die de app aan plug-ins oplegt, staan beschreven in [SECURITY.md](../../SECURITY.md); de belangrijkste zijn:

- elke plug-in draait in een eigen QuickJS-sandbox, kan geen bestanden lezen of schrijven en geen processen rechtstreeks starten, en heeft geheugen- en tijdslimieten;
- hij heeft alleen toegang tot websites die in `permissions.network` zijn gedeclareerd;
- hij kan alleen verbinding maken met lokale app-kanalen die in `permissions.ipc` zijn gedeclareerd;
- het starten van een programma op je computer (zoals `yt-dlp`) moet in het manifest zijn gedeclareerd en door jou apart in de instellingen worden toegestaan.

## Plug-ins ontwikkelen

Een plug-in is een `plugin.json` plus een JavaScript-module; de app toont de functies die de geëxporteerde functies bieden.

Plug-ins stellen hun eigen Home- en Ontdekken-pagina's samen: de app heeft diverse ingebouwde componenten (kaarten in speciale modus, horizontale kaartplanken, gepagineerde nummerroosters, hitlijsten, kaartroosters) die plug-ins vrij kunnen combineren. Heb je een ander soort component nodig, [open dan een issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Zie de [ontwikkelgids voor plug-ins](../plugins.md) voor de volledige API.

## AI-assistenten (MCP)

De app heeft een ingebouwde MCP-server waarmee AI-agenten zoals Claude en Cursor voor jou nummers kunnen zoeken, muziek kunnen afspelen en de wachtrij en afspeellijsten kunnen beheren. Zet hem aan in Instellingen → MCP. Standaard luistert hij alleen op `127.0.0.1:18888`, en je kunt tokenauthenticatie en de alleen-lezenmodus inschakelen.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Clients die alleen stdio ondersteunen, kunnen de bridge `bin/ypm_mcp_bridge.dart` uit deze repository gebruiken; de instellingenpagina kan de configuratie voor je kopiëren.

## Bouwen vanuit broncode

Vereist Flutter 3.50.1 of nieuwer (Dart 3.14, dat Build Hooks gebruikt om de meegeleverde QuickJS te compileren).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # of windows / linux
flutter test
```

Aanvullende vereisten per platform:

- **macOS**: Xcode en CocoaPods. Zie [Releasing](../releasing.md#build-packages-locally) om een pakket voor een specifieke architectuur te bouwen.
- **Windows**: Visual Studio 2022 met de workload «Desktop development with C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Installeer Flutter op Linux arm64 vanuit zijn Git-tag, [zoals de CI dat doet](../../.github/workflows/ci.yml).

## Feedback

- Meld problemen en suggesties in de [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Meld beveiligingsproblemen privé; zie [SECURITY.md](../../SECURITY.md).

## Licentie

[GPL-3.0](../../LICENSE). Componenten van derden en hun licenties staan in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); zie [CHANGELOG.md](../../CHANGELOG.md) voor de versiegeschiedenis (in het Chinees).
