<div align="center">

# YesPlayMusic

**Tutta la tua musica, in un player raffinato.**

Un player musicale desktop open source per macOS, Windows e Linux — con supporto ai plugin.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | Italiano | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Download](#download) · [Funzionalità](#funzionalità) · [Schermate](#schermate) · [Installare i plugin](#installare-i-plugin) · [Sviluppare plugin](#sviluppare-plugin) · [Assistenti IA (MCP)](#assistenti-ia-mcp) · [Compilare dai sorgenti](#compilare-dai-sorgenti)

</div>

## Che cos'è

YesPlayMusic è un player musicale desktop open source e multipiattaforma per macOS, Windows e Linux. Progettato con un'interfaccia pulita e curata nei minimi dettagli, riunisce la tua libreria locale e le sorgenti basate su plugin in un unico posto, senza distrazioni. Che tu stia ascoltando la tua collezione personale o estendendo l'app con i plugin, YesPlayMusic lascia tutta la scena alla tua musica.

Riscritto da zero in Flutter (la vecchia versione Electron si trova nel [branch `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), **non include alcun servizio musicale online**: riproduce la musica locale appena installato, mentre cataloghi online, playlist, testi, commenti e quant'altro provengono tutti dai plugin. I plugin vengono eseguiti in una sandbox integrata nell'app; i loro manifest dichiarano a quali siti web, canali locali delle app e programmi possono accedere.

## Download

Scarica il pacchetto per il tuo sistema da [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Sistema | File | Note |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Per i chip della serie M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Versione dedicata per Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` o `-portable.zip` | Il programma di installazione non è firmato digitalmente; se SmartScreen mostra un avviso, fai clic su «Ulteriori informazioni → Esegui comunque» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` o `-linux-arm64.tar.gz` | Richiede libmpv: `sudo apt install libmpv2` (`libmpv1` sulle distribuzioni più vecchie). Il `host.webSignIn` dei plugin richiede anche `libwebkit2gtk-4.1-0`; l'app funziona anche senza, ma l'accesso via web non è disponibile. |

Le versioni ufficiali per macOS e Windows si aggiornano tramite Sparkle e WinSparkle. Su Linux e nelle compilazioni proprie senza questi meccanismi, le nuove versioni vengono segnalate in Impostazioni → Informazioni.

## Funzionalità

- **Una libreria come uno scaffale di dischi**: gli album stanno sullo scaffale come dorsi di libri, ordinati per titolo o data di uscita; i brani sono raggruppati per il mese in cui sono stati aggiunti e gli artisti sono mostrati come bolle.
- **Coverflow 3D**: sfoglia album, playlist, brani e artisti trascinando, scorrendo o con i tasti freccia, e fai clic per riprodurre. Aprilo all'estremità destra della barra delle schede della libreria.
- **Colori tratti dalle copertine**: le pagine degli album e di riproduzione prendono lo sfondo dal colore dominante della copertina; scegli tra 6 colori di accento (Lilla, Cielo, Menta, Sole, Rosa, Fiamma).
- **In riproduzione**: testi con traduzioni, la coda di riproduzione, brani simili e commenti sui brani, tutto in un'unica pagina.
- **Riproduzione**: riproduzione senza interruzioni, normalizzazione del volume ReplayGain, equalizzatore a 10 bande con preset e timer di spegnimento con dissolvenza in uscita.
- **Musica locale**: analizza le tue cartelle musicali — con avanzamento e possibilità di annullare — e legge tag, copertine incorporate e testi `.lrc`; supporta FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE e altro.
- **Più sorgenti musicali**: la musica locale e i plugin che forniscono ricerca o libreria sono sorgenti musicali distinte; fai clic o clic destro sull'avatar in basso a sinistra per cambiare. Home, Esplora, Cerca, album, artisti e playlist provengono dalla sorgente corrente.
- **Integrazione con il sistema**: controlli multimediali e riproduzione corrente nel Centro di Controllo di macOS, nella schermata di blocco e nel mini player della Dynamic Island; controlli multimediali di sistema in Windows con pulsanti nell'anteprima della barra delle applicazioni e icona nella tray; MPRIS su Linux; segue il proxy di sistema.
- **Controllo da tastiera**: le azioni più comuni hanno scorciatoie, che non si attivano mentre stai scrivendo.

### Schermate

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Libreria" width="100%" /><br /><sub>Libreria: album su uno scaffale di dischi, con una linea temporale delle uscite sotto</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: lo sfondo segue il colore dominante della copertina</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="In riproduzione" width="100%" /><br /><sub>In riproduzione: testi e traduzioni</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Commenti" width="100%" /><br /><sub>In riproduzione: commenti sul brano</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Home" width="100%" /><br /><sub>Home: fornita dalla sorgente musicale corrente</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Cerca" width="100%" /><br /><sub>Cerca</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artista" width="100%" /><br /><sub>Artista</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Impostazioni" width="100%" /><br /><sub>Impostazioni: 6 colori di accento</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugin" width="100%" /><br /><sub>Impostazioni: plugin</sub></td>
  </tr>
</table>

### Altri progetti del creatore di YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Colleziona, personalizza e riproduci la tua musica preferita su iPhone e iPad">
    </picture>
  </a>
</p>

## Installare i plugin

**Plugin ufficiali**

| Plugin | Per |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Server Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Server Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Server Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache e altri server compatibili con Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Server WebDAV: un NAS, Nextcloud, OpenList / AList e altro |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling su Last.fm con la tua chiave API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling su ListenBrainz e server compatibili |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Mostrare sul tuo profilo Discord ciò che stai ascoltando |

**Plugin di terze parti**: cerca su GitHub l'argomento [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Aggiungi questo argomento al tuo repository quando pubblichi un plugin.

**Come installare**: Impostazioni → Plugin → Installa plugin. I plugin ufficiali si installano con un clic; per quelli di terze parti, incolla il link di un repository GitHub, di una Release o di un file .zip, oppure installa da una cartella locale. Se il plugin fornisce una sorgente musicale, fai clic o clic destro sull'avatar in basso a sinistra per passare a essa.

**Sicurezza**: installare un plugin significa eseguire codice scritto da altri sul tuo computer, quindi installa solo plugin di cui ti fidi. Le restrizioni che l'app impone ai plugin sono descritte in [SECURITY.md](../../SECURITY.md); le principali sono:

- ogni plugin viene eseguito nella propria sandbox QuickJS, non può leggere né scrivere file né avviare processi direttamente, e ha limiti di memoria e tempo;
- può accedere solo ai siti web dichiarati in `permissions.network`;
- può connettersi solo ai canali locali delle app dichiarati in `permissions.ipc`;
- l'avvio di un programma sul tuo computer (come `yt-dlp`) deve essere dichiarato nel manifest e autorizzato separatamente da te nelle impostazioni.

## Sviluppare plugin

Un plugin è un `plugin.json` più un modulo JavaScript; l'app mostra le funzionalità fornite dalle funzioni esportate.

I plugin organizzano da sé le proprie pagine Home ed Esplora: l'app dispone di diversi componenti integrati (schede in modalità speciale, scaffali orizzontali di schede, griglie di brani paginate, classifiche, griglie di schede) che i plugin possono combinare liberamente. Se ti serve un tipo diverso di componente, [apri una issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Consulta la [guida allo sviluppo dei plugin](../plugins.md) per l'API completa.

## Assistenti IA (MCP)

L'app include un server MCP integrato che consente ad agenti IA come Claude e Cursor di cercare brani, riprodurre musica e gestire la coda e le playlist al posto tuo. Attivalo in Impostazioni → MCP. Per impostazione predefinita ascolta solo su `127.0.0.1:18888`, e puoi attivare l'autenticazione con token e la modalità di sola lettura.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

I client che supportano solo stdio possono usare il bridge `bin/ypm_mcp_bridge.dart` di questo repository; la pagina delle impostazioni può copiare la configurazione per te.

## Compilare dai sorgenti

Richiede Flutter 3.50.1 o successivo (Dart 3.14, che usa Build Hooks per compilare il QuickJS integrato).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # oppure windows / linux
flutter test
```

Requisiti aggiuntivi per piattaforma:

- **macOS**: Xcode e CocoaPods. Vedi [Releasing](../releasing.md#build-packages-locally) per compilare un pacchetto per un'architettura specifica.
- **Windows**: Visual Studio 2022 con il carico di lavoro «Sviluppo di applicazioni desktop con C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Su Linux arm64, installa Flutter dal suo tag Git [come fa la CI](../../.github/workflows/ci.yml).

## Feedback

- Segnala problemi e suggerimenti nelle [issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Segnala i problemi di sicurezza in privato; vedi [SECURITY.md](../../SECURITY.md).

## Licenza

[GPL-3.0](../../LICENSE). I componenti di terze parti e le relative licenze sono elencati in [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); vedi [CHANGELOG.md](../../CHANGELOG.md) per la cronologia delle versioni (in cinese).
