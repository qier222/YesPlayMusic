<div align="center">

# YesPlayMusic

**Toute votre musique, dans un lecteur raffiné.**

Un lecteur de musique de bureau open source pour macOS, Windows et Linux — avec prise en charge des plugins.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | Français | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Téléchargement](#téléchargement) · [Fonctionnalités](#fonctionnalités) · [Captures d'écran](#captures-décran) · [Installer des plugins](#installer-des-plugins) · [Développer des plugins](#développer-des-plugins) · [Assistants IA (MCP)](#assistants-ia-mcp) · [Compiler depuis les sources](#compiler-depuis-les-sources)

</div>

## Qu'est-ce que c'est

YesPlayMusic est un lecteur de musique de bureau open source et multiplateforme pour macOS, Windows et Linux. Pensé avec une interface épurée et soignée, il réunit votre bibliothèque locale et vos sources alimentées par des plugins au même endroit, sans superflu. Que vous écoutiez votre collection personnelle ou étendiez votre installation avec des plugins, YesPlayMusic laisse toute la place à votre musique.

Réécrit de zéro en Flutter (l'ancienne version Electron se trouve sur la [branche `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), il **n'intègre aucun service de musique en ligne** : il lit la musique locale dès l'installation, et les catalogues en ligne, playlists, paroles, commentaires, etc. proviennent tous de plugins. Les plugins s'exécutent dans un bac à sable intégré à l'application ; leurs manifestes déclarent quels sites web, quels canaux applicatifs locaux et quels programmes ils peuvent utiliser.

## Téléchargement

Téléchargez le paquet adapté à votre système depuis la page [Releases](https://github.com/qier222/YesPlayMusic/releases/latest) :

| Système | Fichier | Remarques |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Pour les puces de série M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Version Intel dédiée |
| Windows 10/11 x64 | `-windows-x64-setup.exe` ou `-portable.zip` | L'installateur n'est pas signé numériquement ; si SmartScreen affiche un avertissement, cliquez sur « Informations complémentaires → Exécuter quand même » |
| Linux x64 / arm64 | `-linux-x64.tar.gz` ou `-linux-arm64.tar.gz` | Nécessite libmpv : `sudo apt install libmpv2` (`libmpv1` sur les distributions plus anciennes). Le `host.webSignIn` des plugins requiert aussi `libwebkit2gtk-4.1-0` ; l'application fonctionne sans lui, mais la connexion web est indisponible. |

Les versions officielles macOS et Windows se mettent à jour via Sparkle et WinSparkle. Sous Linux et dans les compilations sans ces mécanismes, les nouvelles versions sont signalées dans Paramètres → À propos.

## Fonctionnalités

- **Une bibliothèque en étagère de vinyles** : les albums se tiennent sur une étagère comme des dos de livres, triés par titre ou date de sortie ; les titres sont regroupés par mois d'ajout et les artistes s'affichent en bulles.
- **Coverflow 3D** : feuilletez albums, playlists, titres et artistes par glisser-déposer, à la molette ou aux flèches, puis cliquez pour écouter. Ouverture à l'extrémité droite de la barre d'onglets de la bibliothèque.
- **Couleurs tirées des pochettes** : les pages d'album et de lecture en cours adoptent la couleur dominante de la pochette ; 6 couleurs d'accent au choix (Lilas, Ciel, Menthe, Soleil, Rose, Flamme).
- **Lecture en cours** : paroles avec traductions, file d'attente, titres similaires et commentaires, le tout sur une seule page.
- **Lecture** : lecture sans blanc, normalisation du volume ReplayGain, égaliseur 10 bandes avec préréglages et minuteur de veille avec fondu en sortie.
- **Musique locale** : analyse vos dossiers de musique — avec progression et possibilité d'annuler — et lit les tags, pochettes intégrées et paroles `.lrc` ; prend en charge FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE et plus encore.
- **Plusieurs sources musicales** : la musique locale et les plugins fournissant une recherche ou une bibliothèque constituent des sources musicales distinctes ; cliquez ou faites un clic droit sur l'avatar en bas à gauche pour basculer. Accueil, Explorer, Rechercher, les albums, les artistes et les playlists proviennent tous de la source active.
- **Intégration système** : contrôles multimédias et lecture en cours dans le Centre de contrôle macOS, l'écran de verrouillage et le mini-lecteur Dynamic Island ; contrôles multimédias système Windows avec boutons de miniature dans la barre des tâches et icône de notification ; MPRIS sous Linux ; suit le proxy système.
- **Contrôle au clavier** : les actions courantes ont des raccourcis, qui ne se déclenchent pas pendant la saisie de texte.

### Captures d'écran

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Bibliothèque" width="100%" /><br /><sub>Bibliothèque : albums sur une étagère de vinyles, avec une chronologie des sorties en dessous</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album : l'arrière-plan suit la couleur dominante de la pochette</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Lecture en cours" width="100%" /><br /><sub>Lecture en cours : paroles et traductions</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Commentaires" width="100%" /><br /><sub>Lecture en cours : commentaires sur le titre</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Accueil" width="100%" /><br /><sub>Accueil : fourni par la source musicale active</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Rechercher" width="100%" /><br /><sub>Rechercher</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artiste" width="100%" /><br /><sub>Artiste</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Paramètres" width="100%" /><br /><sub>Paramètres : 6 couleurs d'accent</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugins" width="100%" /><br /><sub>Paramètres : plugins</sub></td>
  </tr>
</table>

### Autres projets du créateur de YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Collectionnez, personnalisez et écoutez votre musique préférée sur iPhone et iPad">
    </picture>
  </a>
</p>

## Installer des plugins

**Plugins officiels**

| Plugin | Pour |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Serveurs Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Serveurs Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Serveurs Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache et autres serveurs compatibles Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Serveurs WebDAV : un NAS, Nextcloud, OpenList / AList et plus encore |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling vers Last.fm avec votre propre clé API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling vers ListenBrainz et les serveurs compatibles |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Afficher ce que vous écoutez sur votre profil Discord |

**Plugins tiers** : cherchez le sujet [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) sur GitHub. Pensez à ajouter ce sujet à votre dépôt quand vous publiez un plugin.

**Installation** : Paramètres → Plugins → Installer un plugin. Les plugins officiels s'installent en un clic ; pour les plugins tiers, collez un lien de dépôt GitHub, de Release ou de fichier .zip, ou installez depuis un dossier local. Si le plugin fournit une source musicale, cliquez ou faites un clic droit sur l'avatar en bas à gauche pour basculer dessus.

**Sécurité** : installer un plugin, c'est exécuter le code de quelqu'un d'autre sur votre ordinateur ; n'installez que des plugins de confiance. Les restrictions imposées aux plugins par l'application sont décrites dans [SECURITY.md](../../SECURITY.md) ; les principales sont :

- chaque plugin s'exécute dans son propre bac à sable QuickJS, ne peut ni lire ni écrire de fichiers ni lancer de processus directement, et est limité en mémoire et en temps ;
- il ne peut accéder qu'aux sites web déclarés dans `permissions.network` ;
- il ne peut se connecter qu'aux canaux applicatifs locaux déclarés dans `permissions.ipc` ;
- le lancement d'un programme sur votre ordinateur (comme `yt-dlp`) doit être déclaré dans le manifeste et autorisé séparément par vous dans les paramètres.

## Développer des plugins

Un plugin est un `plugin.json` plus un module JavaScript ; l'application affiche les fonctionnalités fournies par les fonctions exportées.

Les plugins agencent eux-mêmes leurs pages Accueil et Explorer : l'application propose plusieurs composants intégrés (cartes de mode spécial, étagères horizontales de cartes, grilles de titres paginées, classements, grilles de cartes) que les plugins peuvent combiner librement. Si vous avez besoin d'un autre type de composant, merci d'[ouvrir un ticket](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Consultez le [guide de développement des plugins](../plugins.md) pour l'API complète.

## Assistants IA (MCP)

L'application intègre un serveur MCP qui permet à des agents IA comme Claude et Cursor de rechercher des titres, lire de la musique et gérer la file d'attente et les playlists pour vous. Activez-le dans Paramètres → MCP. Par défaut, il n'écoute que sur `127.0.0.1:18888`, et vous pouvez activer l'authentification par jeton et le mode lecture seule.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Les clients qui ne prennent en charge que stdio peuvent utiliser le pont `bin/ypm_mcp_bridge.dart` de ce dépôt ; la page des paramètres peut copier la configuration pour vous.

## Compiler depuis les sources

Nécessite Flutter 3.50.1 ou plus récent (Dart 3.14, qui utilise les Build Hooks pour compiler le QuickJS intégré).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # ou windows / linux
flutter test
```

Prérequis supplémentaires selon la plateforme :

- **macOS** : Xcode et CocoaPods. Voir [Releasing](../releasing.md#build-packages-locally) pour compiler un paquet pour une architecture donnée.
- **Windows** : Visual Studio 2022 avec la charge de travail « Développement Desktop en C++ »
- **Linux** : `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Sous Linux arm64, installez Flutter depuis son tag Git comme [le fait la CI](../../.github/workflows/ci.yml).

## Retours

- Signalez les problèmes et suggestions dans les [tickets](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Signalez les problèmes de sécurité en privé ; voir [SECURITY.md](../../SECURITY.md).

## Licence

[GPL-3.0](../../LICENSE). Les composants tiers et leurs licences sont listés dans [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) ; consultez [CHANGELOG.md](../../CHANGELOG.md) pour l'historique des versions (en chinois).
