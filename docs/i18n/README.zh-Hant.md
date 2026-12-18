<div align="center">

# YesPlayMusic

**裝下你的全部音樂，一款精心打磨的播放器**

開源桌面應用程式，適用於 macOS、Windows 與 Linux，支援外掛擴充。

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | 繁體中文 | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[下載](#下載) · [功能](#功能) · [截圖](#截圖) · [安裝外掛](#安裝外掛) · [開發外掛](#開發外掛) · [AI 助理（MCP）](#ai-助理mcp) · [從原始碼建置](#從原始碼建置)

</div>

## 這是什麼

YesPlayMusic 是一款開源、跨平台的桌面音樂播放器，支援 macOS、Windows 與 Linux。它擁有克制而精心打磨的介面，告別臃腫與干擾，把注意力重新放回音樂本身。透過本機曲庫管理與開放的外掛系統，你可以自由擴充更多音樂來源與功能，將所有喜愛的音樂匯聚於一處。

應用程式基於 Flutter 從頭重寫（舊版 Electron 的程式碼在 [`1.x` 分支](https://github.com/qier222/YesPlayMusic/tree/1.x)），本身**不內建任何線上音樂服務**：開箱即可播放本機音樂，線上曲庫、歌單、歌詞、評論等都由外掛提供。外掛跑在應用程式內建的沙箱裡，能存取哪些網站、連接哪些本機應用程式通道、啟動哪些程式，都要在外掛清單裡宣告。

## 下載

在 [Releases](https://github.com/qier222/YesPlayMusic/releases/latest) 頁面下載對應系統的安裝包：

| 系統 | 檔案 | 說明 |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | M 系列晶片 |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Intel 專用安裝包 |
| Windows 10/11 x64 | `-windows-x64-setup.exe` 或 `-portable.zip` | 安裝程式沒有程式碼簽章，SmartScreen 提示時點「其他資訊 → 仍要執行」 |
| Linux x64 / arm64 | `-linux-x64.tar.gz` 或 `-linux-arm64.tar.gz` | 需要系統裝有 libmpv：`sudo apt install libmpv2`（較舊的發行版是 `libmpv1`）。外掛 `host.webSignIn` 還需要 `libwebkit2gtk-4.1-0`；沒有它應用程式仍能執行，但網頁登入不可用。 |

macOS 和 Windows 正式版分別用 Sparkle 和 WinSparkle 更新；Linux 和未啟用這兩種更新器的自行建置版本會在 設定 → 關於 裡提示新版本。

## 功能

- **唱片架式的音樂庫**：專輯像書脊一樣排在架上，按標題或發行時間排列；歌曲按加入時間分月顯示，藝人以氣泡呈現。
- **3D Coverflow**：拖曳、滾輪或方向鍵翻閱專輯、歌單、歌曲和藝人，點一下就播放。入口在音樂庫標籤列的最右側。
- **封面取色**：專輯頁、正在播放頁的背景跟隨封面主色；6 種主題色可選（丁香紫、天藍、薄荷、日光、玫瑰、橙焰）。
- **正在播放**：歌詞和翻譯、播放佇列、相似歌曲、歌曲評論，同一頁裡切換。
- **播放**：無縫播放、ReplayGain 音量均衡、帶預設的 10 段等化器、帶淡出效果的睡眠定時。
- **本機音樂**：掃描本機音樂資料夾（顯示進度、可取消），讀取標籤、內嵌封面和 `.lrc` 歌詞，支援 FLAC、MP3、M4A、WAV、AIFF、OGG、OPUS、APE 等格式。
- **多個音樂來源**：本機音樂和提供搜尋或曲庫的外掛都是獨立的音樂來源，點擊或右鍵左下角頭像即可切換；首頁、探索、搜尋、專輯、藝人、歌單都由當前音樂來源提供。
- **系統整合**：macOS 控制中心、鎖定畫面和動態島迷你播放器，Windows 系統媒體控制（工作列縮圖按鈕、系統匣圖示），Linux MPRIS；跟隨系統代理。
- **鍵盤操作**：常用操作都有快速鍵，打字時不會誤觸。

### 截圖

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="音樂庫" width="100%" /><br /><sub>音樂庫：專輯排在唱片架上，下方按發行時間定位</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="專輯" width="100%" /><br /><sub>專輯：背景跟隨封面主色</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="正在播放" width="100%" /><br /><sub>正在播放：歌詞和翻譯</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="評論" width="100%" /><br /><sub>正在播放：歌曲評論</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="首頁" width="100%" /><br /><sub>首頁：由當前音樂來源提供</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="搜尋" width="100%" /><br /><sub>搜尋</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="歌單" width="100%" /><br /><sub>歌單</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="藝人" width="100%" /><br /><sub>藝人</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="設定" width="100%" /><br /><sub>設定：6 種主題色</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="外掛" width="100%" /><br /><sub>設定：外掛</sub></td>
  </tr>
</table>

### YesPlayMusic 作者的其他作品

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-zh-Hant-dark.png">
      <img src="../images/profile-rewind-zh-Hant-light.png" width="100%" alt="Rewind — 在 iPhone 和 iPad 上收藏、妝點與播放你喜愛的音樂">
    </picture>
  </a>
</p>

## 安裝外掛

**官方外掛**

| 外掛 | 適用於 |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby 伺服器 |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin 伺服器 |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex 伺服器 |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome、Gonic、Airsonic、Ampache 等相容 Subsonic 的伺服器 |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | NAS、Nextcloud、OpenList / AList 等 WebDAV 伺服器 |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | 用自己的 API key 把聽歌記錄上報到 Last.fm |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | 把聽歌記錄上報到 ListenBrainz 或相容的自建服務 |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | 在 Discord 個人資料上顯示正在聽的歌 |

**第三方外掛**：在 GitHub 上搜尋 [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) topic。發佈外掛時也請給儲存庫加上這個 topic。

**安裝方法**：設定 → 外掛 → 安裝外掛。官方外掛點一下就能裝；第三方外掛貼上 GitHub 儲存庫、Release 或 .zip 連結，也可以從本機資料夾安裝。如果外掛提供音樂來源，裝好後點擊或右鍵左下角頭像即可切換。

**安全性**：安裝外掛等於在本機執行別人寫的程式碼，請只安裝信任的外掛。應用程式對外掛做的限制見 [SECURITY.md](../../SECURITY.md)，主要有：

- 每個外掛跑在獨立的 QuickJS 沙箱裡，不能直接讀寫檔案或啟動行程，有記憶體和逾時限制；
- 只能存取 `permissions.network` 裡宣告的網站；
- 只能連接 `permissions.ipc` 裡宣告的本機應用程式通道；
- 啟動本機程式（比如 `yt-dlp`）要在清單裡宣告，並由你在設定裡單獨允許。

## 開發外掛

一個外掛就是一份 `plugin.json` 加一個 JavaScript 模組，匯出哪些函式，應用程式就顯示哪些功能。

首頁和探索頁由外掛自己組織：應用程式內建了多種元件（特殊模式卡片、橫向卡片架、歌曲翻頁網格、排行榜、卡片網格），外掛可以自由組合。需要其他形態的元件，請[提 Issue](https://github.com/qier222/YesPlayMusic/issues/new/choose)。

完整介面見[外掛開發指南](../plugins.md)。

## AI 助理（MCP）

應用程式內建一個 MCP Server，可以讓 Claude、Cursor 等 AI Agent 幫你搜歌、播放、管理佇列和歌單。在 設定 → MCP 裡開啟，預設只監聽 `127.0.0.1:18888`，可以開啟 Token 鑒權和唯讀模式。

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

只支援 stdio 的用戶端可以用儲存庫裡的 `bin/ypm_mcp_bridge.dart` 橋接，設定頁裡能一鍵複製設定。

## 從原始碼建置

需要 Flutter 3.50.1 或更新的版本（Dart 3.14，用 Build Hooks 編譯內建的 QuickJS）。

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # 或 windows / linux
flutter test
```

各平台額外需要：

- **macOS**：Xcode 和 CocoaPods。按架構出包請參照[發佈流程](../releasing.md#build-packages-locally)。
- **Windows**：Visual Studio 2022，勾選「使用 C++ 的桌面開發」工作負載
- **Linux**：`sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Linux arm64 上請參照 [CI](../../.github/workflows/ci.yml) 從 Git 標籤安裝 Flutter。

## 回饋

- 問題和建議請提 [Issue](https://github.com/qier222/YesPlayMusic/issues/new/choose)。
- 安全問題請私下回報，見 [SECURITY.md](../../SECURITY.md)。

## 授權條款

[GPL-3.0](../../LICENSE)。使用的第三方元件及其授權條款見 [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md)，版本變化見 [CHANGELOG.md](../../CHANGELOG.md)（中文）。
