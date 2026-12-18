<div align="center">

# YesPlayMusic

**모든 음악을, 정제된 하나의 플레이어에.**

플러그인을 지원하는 macOS, Windows, Linux용 오픈소스 데스크톱 음악 플레이어.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | 한국어 | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[다운로드](#다운로드) · [기능](#기능) · [스크린샷](#스크린샷) · [플러그인 설치](#플러그인-설치) · [플러그인 개발](#플러그인-개발) · [AI 어시스턴트 (MCP)](#ai-어시스턴트-mcp) · [소스에서 빌드](#소스에서-빌드)

</div>

## 무엇인가요

YesPlayMusic은 macOS, Windows, Linux를 지원하는 오픈소스 크로스 플랫폼 데스크톱 음악 플레이어입니다. 군더더기 없이 정제된 인터페이스 안에 로컬 라이브러리와 플러그인 기반 음악 소스를 하나로 모았습니다. 개인 음악 컬렉션을 감상할 때도, 플러그인으로 기능을 확장할 때도 온전히 음악에만 집중할 수 있습니다.

Flutter로 처음부터 다시 작성되었으며(구 Electron 버전의 코드는 [`1.x` 브랜치](https://github.com/qier222/YesPlayMusic/tree/1.x)에 있습니다), **온라인 음악 서비스를 전혀 내장하지 않습니다**. 로컬 음악은 바로 재생할 수 있고, 온라인 카탈로그, 재생목록, 가사, 댓글 등은 모두 플러그인이 제공합니다. 플러그인은 앱에 내장된 샌드박스에서 실행되며, 어떤 웹사이트에 접근하고 어떤 로컬 앱 채널에 연결하며 어떤 프로그램을 실행할 수 있는지는 모두 매니페스트에 선언해야 합니다.

## 다운로드

[Releases](https://github.com/qier222/YesPlayMusic/releases/latest) 페이지에서 사용 중인 시스템에 맞는 패키지를 다운로드하세요:

| 시스템 | 파일 | 참고 |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | M 시리즈 칩 탑재 기기용 |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Intel 전용 빌드 |
| Windows 10/11 x64 | `-windows-x64-setup.exe` 또는 `-portable.zip` | 설치 프로그램은 코드 서명되어 있지 않습니다. SmartScreen 경고가 표시되면 '추가 정보 → 실행'을 클릭하세요 |
| Linux x64 / arm64 | `-linux-x64.tar.gz` 또는 `-linux-arm64.tar.gz` | libmpv가 필요합니다: `sudo apt install libmpv2` (구형 배포판에서는 `libmpv1`). 플러그인의 `host.webSignIn`에는 `libwebkit2gtk-4.1-0`도 필요합니다. 없어도 앱은 실행되지만 웹 로그인은 사용할 수 없습니다. |

macOS 및 Windows 공식 빌드는 각각 Sparkle과 WinSparkle로 업데이트됩니다. Linux와 이러한 업데이터가 없는 소스 빌드에서는 새 버전이 설정 → 정보에 표시됩니다.

## 기능

- **레코드 선반 같은 보관함**: 앨범이 책등처럼 선반에 나란히 서 있으며 제목이나 발매일로 정렬됩니다. 곡은 추가한 월별로 묶여 표시되고, 아티스트는 버블로 표시됩니다.
- **3D Coverflow**: 드래그, 스크롤, 방향키로 앨범, 재생목록, 곡, 아티스트를 넘겨 보고 클릭하면 재생됩니다. 보관함 탭 행의 오른쪽 끝에서 열 수 있습니다.
- **커버 아트에서 가져온 색상**: 앨범 페이지와 지금 재생 중 페이지의 배경은 커버의 주조색을 따릅니다. 6가지 강조 색상(라일락, 스카이, 민트, 선, 로즈, 플레임) 중에서 고를 수 있습니다.
- **지금 재생 중**: 번역이 포함된 가사, 재생목록, 비슷한 곡, 곡 댓글을 한 페이지에서 모두 볼 수 있습니다.
- **재생**: 갭리스 재생, ReplayGain 볼륨 정규화, 프리셋이 있는 10밴드 이퀄라이저, 페이드아웃이 있는 슬립 타이머를 지원합니다.
- **로컬 음악**: 음악 폴더를 스캔하고(진행 상황 표시 및 취소 가능) 태그, 내장 커버 아트, `.lrc` 가사를 읽습니다. FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE 등을 지원합니다.
- **여러 음악 소스**: 로컬 음악과 검색이나 보관함을 제공하는 플러그인은 각각 독립적인 음악 소스입니다. 왼쪽 하단의 아바타를 클릭하거나 우클릭하여 전환할 수 있습니다. 홈, 탐색, 검색, 앨범, 아티스트, 재생목록은 모두 현재 소스에서 제공됩니다.
- **시스템 통합**: macOS 제어 센터, 잠금 화면, Dynamic Island 미니 플레이어의 미디어 컨트롤과 지금 재생 중 표시, Windows 시스템 미디어 컨트롤(작업 표시줄 썸네일 버튼과 트레이 아이콘 포함), Linux MPRIS를 지원하며 시스템 프록시를 따릅니다.
- **키보드 제어**: 자주 쓰는 동작에는 단축키가 있으며, 입력 중에는 동작하지 않습니다.

### 스크린샷

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="보관함" width="100%" /><br /><sub>보관함: 레코드 선반에 놓인 앨범, 아래에는 발매일 타임라인</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="앨범" width="100%" /><br /><sub>앨범: 배경은 커버의 주조색을 따름</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="지금 재생 중" width="100%" /><br /><sub>지금 재생 중: 가사와 번역</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="댓글" width="100%" /><br /><sub>지금 재생 중: 곡 댓글</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="홈" width="100%" /><br /><sub>홈: 현재 음악 소스에서 제공</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="검색" width="100%" /><br /><sub>검색</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="재생목록" width="100%" /><br /><sub>재생목록</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="아티스트" width="100%" /><br /><sub>아티스트</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="설정" width="100%" /><br /><sub>설정: 6가지 강조 색상</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="플러그인" width="100%" /><br /><sub>설정: 플러그인</sub></td>
  </tr>
</table>

### Also by the creator of YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Collect, style and play the music you love on iPhone and iPad">
    </picture>
  </a>
</p>

## 플러그인 설치

**공식 플러그인**

| 플러그인 | 지원 대상 |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby 서버 |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin 서버 |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex 서버 |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache 등 Subsonic 호환 서버 |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | NAS, Nextcloud, OpenList / AList 등 WebDAV 서버 |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | 자신의 API 키로 Last.fm에 스크로블링 |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | ListenBrainz 및 호환 서버에 스크로블링 |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Discord 프로필에 지금 듣는 곡 표시 |

**서드파티 플러그인**: GitHub에서 [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) 토픽을 검색해 보세요. 플러그인을 공개할 때는 이 토픽을 저장소에 추가해 주세요.

**설치 방법**: 설정 → 플러그인 → 플러그인 설치. 공식 플러그인은 한 번의 클릭으로 설치됩니다. 서드파티 플러그인은 GitHub 저장소, Release 또는 .zip 링크를 붙여넣거나 로컬 폴더에서 설치할 수 있습니다. 플러그인이 음악 소스를 제공하면 왼쪽 하단의 아바타를 클릭하거나 우클릭하여 전환하세요.

**보안**: 플러그인을 설치한다는 것은 다른 사람이 작성한 코드를 내 컴퓨터에서 실행한다는 뜻이므로, 신뢰할 수 있는 플러그인만 설치하세요. 앱이 플러그인에 적용하는 제한은 [SECURITY.md](../../SECURITY.md)에 설명되어 있으며, 주요 내용은 다음과 같습니다:

- 각 플러그인은 독립된 QuickJS 샌드박스에서 실행되며 파일을 직접 읽거나 쓰거나 프로세스를 시작할 수 없고, 메모리와 시간 제한이 있습니다;
- `permissions.network`에 선언된 웹사이트에만 접근할 수 있습니다;
- `permissions.ipc`에 선언된 로컬 앱 채널에만 연결할 수 있습니다;
- 컴퓨터의 프로그램(예: `yt-dlp`)을 실행하려면 매니페스트에 선언하고 설정에서 별도로 허용해야 합니다.

## 플러그인 개발

플러그인은 `plugin.json` 하나와 JavaScript 모듈로 이루어지며, 내보낸 함수가 제공하는 기능이 그대로 앱에 표시됩니다.

홈 페이지와 탐색 페이지는 플러그인이 직접 구성합니다. 앱에는 여러 내장 컴포넌트(스페셜 모드 카드, 가로 카드 선반, 페이지네이션 곡 그리드, 차트, 카드 그리드)가 있어 플러그인이 자유롭게 조합할 수 있습니다. 다른 형태의 컴포넌트가 필요하면 [이슈를 열어](https://github.com/qier222/YesPlayMusic/issues/new/choose) 주세요.

전체 API는 [플러그인 개발 가이드](../plugins.md)를 참조하세요.

## AI 어시스턴트 (MCP)

앱에는 MCP 서버가 내장되어 있어 Claude, Cursor 같은 AI 에이전트가 곡을 검색하고 음악을 재생하며 재생목록과 큐를 관리해 줄 수 있습니다. 설정 → MCP에서 켤 수 있습니다. 기본적으로 `127.0.0.1:18888`에서만 수신하며, 토큰 인증과 읽기 전용 모드를 활성화할 수 있습니다.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

stdio만 지원하는 클라이언트는 이 저장소의 `bin/ypm_mcp_bridge.dart` 브리지를 사용할 수 있으며, 설정 페이지에서 구성을 복사할 수 있습니다.

## 소스에서 빌드

Flutter 3.50.1 이상이 필요합니다(Dart 3.14, 번들된 QuickJS를 컴파일하기 위해 Build Hooks 사용).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # windows / linux 도 가능
flutter test
```

플랫폼별 추가 요구 사항:

- **macOS**: Xcode와 CocoaPods. 특정 아키텍처용 패키지를 빌드하려면 [Releasing](../releasing.md#build-packages-locally)을 참조하세요.
- **Windows**: 'C++를 사용한 데스크톱 개발' 워크로드가 포함된 Visual Studio 2022
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Linux arm64에서는 [CI에서처럼](../../.github/workflows/ci.yml) Git 태그에서 Flutter를 설치하세요.

## 피드백

- 문제와 제안은 [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose)에 보고해 주세요.
- 보안 문제는 비공개로 보고해 주세요. [SECURITY.md](../../SECURITY.md)를 참조하세요.

## 라이선스

[GPL-3.0](../../LICENSE). 서드파티 구성 요소와 그 라이선스는 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)에 나열되어 있습니다. 버전 기록은 [CHANGELOG.md](../../CHANGELOG.md)(중국어)를 참조하세요.
