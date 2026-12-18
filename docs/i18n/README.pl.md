<div align="center">

# YesPlayMusic

**Cała Twoja muzyka w jednym dopracowanym odtwarzaczu.**

Otwartoźródłowy odtwarzacz muzyki na komputery dla macOS, Windows i Linux — z obsługą wtyczek.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | Polski | [Nederlands](README.nl.md)

[Pobieranie](#pobieranie) · [Funkcje](#funkcje) · [Zrzuty ekranu](#zrzuty-ekranu) · [Instalowanie wtyczek](#instalowanie-wtyczek) · [Tworzenie wtyczek](#tworzenie-wtyczek) · [Asystenci AI (MCP)](#asystenci-ai-mcp) · [Budowanie ze źródeł](#budowanie-ze-źródeł)

</div>

## Co to jest

YesPlayMusic to wieloplatformowy odtwarzacz muzyki na komputery o otwartym kodzie źródłowym, stworzony dla systemów macOS, Windows i Linux. Zaprojektowany z przejrzystym, starannie dopracowanym interfejsem, łączy lokalną bibliotekę oraz źródła oparte na wtyczkach w jednym miejscu — bez zbędnego chaosu. Niezależnie od tego, czy słuchasz własnych zbiorów, czy rozbudowujesz aplikację za pomocą wtyczek, YesPlayMusic skupia całą uwagę na Twojej muzyce.

Napisany od zera we Flutterze (stara wersja oparta na Electronie znajduje się na [gałęzi `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), **nie zawiera żadnej wbudowanej usługi muzycznej online**: muzykę lokalną odtwarza od razu po instalacji, a katalogi online, playlisty, teksty piosenek, komentarze i tym podobne pochodzą z wtyczek. Wtyczki działają w piaskownicy wbudowanej w aplikację; ich manifesty deklarują, do jakich stron internetowych, lokalnych kanałów aplikacji i programów mają dostęp.

## Pobieranie

Pobierz pakiet dla swojego systemu ze strony [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| System | Plik | Uwagi |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Dla komputerów z układami serii M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Osobna wersja dla Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` lub `-portable.zip` | Instalator nie ma podpisu kodu; jeśli SmartScreen wyświetli ostrzeżenie, kliknij «Więcej informacji → Uruchom mimo to» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` lub `-linux-arm64.tar.gz` | Wymaga libmpv: `sudo apt install libmpv2` (`libmpv1` w starszych dystrybucjach). `host.webSignIn` we wtyczkach wymaga dodatkowo `libwebkit2gtk-4.1-0`; bez niego aplikacja działa, ale logowanie przez przeglądarkę jest niedostępne. |

Oficjalne wersje na macOS i Windows aktualizują się przez Sparkle i WinSparkle. W Linuksie oraz we własnych kompilacjach bez tych mechanizmów nowe wersje są pokazywane w Ustawienia → Informacje.

## Funkcje

- **Biblioteka jak półka z płytami**: albumy stoją na półce jak grzbiety książek, posortowane według tytułu lub daty wydania; utwory są grupowane według miesiąca dodania, a artyści pokazani jako bąbelki.
- **Coverflow 3D**: przeglądaj albumy, playlisty, utwory i artystów, przeciągając, przewijając lub używając strzałek, i kliknij, aby odtworzyć. Otwiera się na prawym końcu paska kart Biblioteki.
- **Kolory z okładek**: strony albumu i odtwarzania przejmują tło z dominującego koloru okładki; do wyboru 6 kolorów akcentowych (Liliowy, Błękitny, Miętowy, Słoneczny, Różany, Płomień).
- **Teraz odtwarzane**: teksty piosenek z tłumaczeniami, kolejka odtwarzania, podobne utwory i komentarze — wszystko na jednej stronie.
- **Odtwarzanie**: odtwarzanie bez przerw, normalizacja głośności ReplayGain, 10-pasmowy korektor z ustawieniami wstępnymi oraz wyłącznik czasowy z wyciszaniem.
- **Muzyka lokalna**: skanuje foldery z muzyką — z postępem i możliwością anulowania — oraz odczytuje tagi, osadzone okładki i teksty `.lrc`; obsługuje FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE i inne formaty.
- **Wiele źródeł muzyki**: muzyka lokalna i wtyczki zapewniające wyszukiwanie lub bibliotekę to odrębne źródła muzyki; kliknij lub kliknij prawym przyciskiem awatar w lewym dolnym rogu, aby przełączyć. Strona główna, Odkrywaj, Szukaj, albumy, artyści i playlisty pochodzą z bieżącego źródła.
- **Integracja z systemem**: sterowanie multimediami i bieżące odtwarzanie w Centrum sterowania macOS, na ekranie blokady i w miniodtwarzaczu Dynamic Island; systemowe sterowanie multimediami w Windows z przyciskami na miniaturze paska zadań i ikoną w zasobniku; MPRIS w Linuksie; korzysta z serwera proxy systemu.
- **Sterowanie klawiaturą**: częste czynności mają skróty, które nie uruchamiają się podczas pisania.

### Zrzuty ekranu

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Biblioteka" width="100%" /><br /><sub>Biblioteka: albumy na półce z płytami, poniżej oś czasu wydań</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: tło podąża za dominującym kolorem okładki</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Teraz odtwarzane" width="100%" /><br /><sub>Teraz odtwarzane: teksty piosenek i tłumaczenia</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Komentarze" width="100%" /><br /><sub>Teraz odtwarzane: komentarze do utworu</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Strona główna" width="100%" /><br /><sub>Strona główna: dostarczana przez bieżące źródło muzyki</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Szukaj" width="100%" /><br /><sub>Szukaj</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlista" width="100%" /><br /><sub>Playlista</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artysta" width="100%" /><br /><sub>Artysta</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Ustawienia" width="100%" /><br /><sub>Ustawienia: 6 kolorów akcentowych</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Wtyczki" width="100%" /><br /><sub>Ustawienia: wtyczki</sub></td>
  </tr>
</table>

### Inne projekty twórcy YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Kolekcjonuj, personalizuj i odtwarzaj ulubioną muzykę na urządzeniach iPhone i iPad">
    </picture>
  </a>
</p>

## Instalowanie wtyczek

**Oficjalne wtyczki**

| Wtyczka | Dla |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Serwerów Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Serwerów Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Serwerów Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache i innych serwerów zgodnych z Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Serwerów WebDAV: NAS, Nextcloud, OpenList / AList i innych |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobblowania do Last.fm z własnym kluczem API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobblowania do ListenBrainz i zgodnych serwerów |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Wyświetlania w profilu Discord tego, czego słuchasz |

**Wtyczki zewnętrzne**: wyszukaj na GitHubie temat [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Publikując wtyczkę, dodaj ten temat do swojego repozytorium.

**Jak zainstalować**: Ustawienia → Wtyczki → Zainstaluj wtyczkę. Oficjalne wtyczki instalują się jednym kliknięciem; w przypadku wtyczek zewnętrznych wklej link do repozytorium GitHub, wydania lub pliku .zip albo zainstaluj z lokalnego folderu. Jeśli wtyczka zapewnia źródło muzyki, kliknij lub kliknij prawym przyciskiem awatar w lewym dolnym rogu, aby się do niego przełączyć.

**Bezpieczeństwo**: instalacja wtyczki oznacza uruchomienie cudzego kodu na Twoim komputerze, więc instaluj tylko wtyczki, którym ufasz. Ograniczenia nakładane przez aplikację na wtyczki opisano w [SECURITY.md](../../SECURITY.md); najważniejsze z nich to:

- każda wtyczka działa we własnej piaskownicy QuickJS, nie może bezpośrednio odczytywać ani zapisywać plików ani uruchamiać procesów, a ponadto ma limity pamięci i czasu;
- może uzyskiwać dostęp tylko do stron zadeklarowanych w `permissions.network`;
- może łączyć się tylko z lokalnymi kanałami aplikacji zadeklarowanymi w `permissions.ipc`;
- uruchamianie programu na Twoim komputerze (np. `yt-dlp`) musi być zadeklarowane w manifeście i osobno dozwolone przez Ciebie w ustawieniach.

## Tworzenie wtyczek

Wtyczka to plik `plugin.json` plus moduł JavaScript; aplikacja pokazuje te funkcje, które zapewniają eksportowane funkcje.

Wtyczki same układają swoje strony główne i Odkrywaj: aplikacja ma kilka wbudowanych komponentów (karty trybu specjalnego, poziome półki kart, stronicowane siatki utworów, listy przebojów, siatki kart), które wtyczki mogą swobodnie łączyć. Jeśli potrzebujesz innego rodzaju komponentu, [otwórz zgłoszenie](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Pełne API opisuje [przewodnik tworzenia wtyczek](../plugins.md).

## Asystenci AI (MCP)

Aplikacja ma wbudowany serwer MCP, który pozwala agentom AI, takim jak Claude i Cursor, wyszukiwać piosenki, odtwarzać muzykę oraz zarządzać kolejką i playlistami za Ciebie. Włącz go w Ustawienia → MCP. Domyślnie nasłuchuje tylko na `127.0.0.1:18888`; możesz włączyć uwierzytelnianie tokenem i tryb tylko do odczytu.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Klienci obsługujący tylko stdio mogą użyć mostu `bin/ypm_mcp_bridge.dart` z tego repozytorium; strona ustawień może skopiować konfigurację za Ciebie.

## Budowanie ze źródeł

Wymaga Fluttera 3.50.1 lub nowszego (Dart 3.14, który używa Build Hooks do kompilacji dołączonego QuickJS).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # lub windows / linux
flutter test
```

Dodatkowe wymagania dla poszczególnych platform:

- **macOS**: Xcode i CocoaPods. Zobacz [Releasing](../releasing.md#build-packages-locally), aby zbudować pakiet dla konkretnej architektury.
- **Windows**: Visual Studio 2022 z obciążeniem «Programowanie aplikacji klasycznych w C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

W Linuksie arm64 zainstaluj Fluttera z jego tagu Git, [jak robi to CI](../../.github/workflows/ci.yml).

## Opinie

- Problemy i sugestie zgłaszaj w [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Problemy z bezpieczeństwem zgłaszaj prywatnie; zobacz [SECURITY.md](../../SECURITY.md).

## Licencja

[GPL-3.0](../../LICENSE). Komponenty zewnętrzne i ich licencje wymieniono w [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); historię wersji znajdziesz w [CHANGELOG.md](../../CHANGELOG.md) (po chińsku).
