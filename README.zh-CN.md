<div align="center">

# YesPlayMusic

**装下你的全部音乐，一款精心打磨的播放器**

开源桌面应用，适用于 macOS、Windows 与 Linux，支持插件扩展。

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](./LICENSE)

[English](README.md) | 简体中文 | [繁體中文](docs/i18n/README.zh-Hant.md) | [日本語](docs/i18n/README.ja.md) | [한국어](docs/i18n/README.ko.md) | [Français](docs/i18n/README.fr.md) | [Deutsch](docs/i18n/README.de.md) | [Español](docs/i18n/README.es.md) | [Русский](docs/i18n/README.ru.md) | [Português](docs/i18n/README.pt.md) | [Bahasa Indonesia](docs/i18n/README.id.md) | [Italiano](docs/i18n/README.it.md) | [Türkçe](docs/i18n/README.tr.md) | [Tiếng Việt](docs/i18n/README.vi.md) | [ไทย](docs/i18n/README.th.md) | [Polski](docs/i18n/README.pl.md) | [Nederlands](docs/i18n/README.nl.md)

[下载](#下载) · [功能](#功能) · [截图](#截图) · [安装插件](#安装插件) · [开发插件](#开发插件) · [AI 助手（MCP）](#ai-助手mcp) · [从源码构建](#从源码构建)

</div>

## 这是什么

YesPlayMusic 是一款开源、跨平台的桌面音乐播放器，支持 macOS、Windows 与 Linux。它拥有克制而精心打磨的界面，告别臃肿与干扰，把注意力重新放回音乐本身。依托本地曲库管理与开放的插件系统，你可以自由扩展更多音源与能力，将所有喜爱的音乐汇聚于一处。

应用从头重写，现在基于 Go 和 [MyGo](https://github.com/egoist/mygo)（3.0 和 3.1 是 Flutter 版；旧版 Electron 的代码在 [`1.x` 分支](https://github.com/qier222/YesPlayMusic/tree/1.x)），本身**不内置任何在线音乐服务**：开箱即可播放本地音乐，在线曲库、歌单、歌词、评论等都由插件提供。插件跑在应用内置的沙箱里，能访问哪些网站、连接哪些本机应用通道、启动哪些程序，都要在插件清单里声明。

## 下载

在 [Releases](https://github.com/qier222/YesPlayMusic/releases/latest) 页面下载对应系统的安装包：

| 系统              | 文件                                        | 说明                                                                        |
| ----------------- | ------------------------------------------- | --------------------------------------------------------------------------- |
| macOS 13+（Apple Silicon） | `YesPlayMusic-<版本>-macos.dmg` | M 系列芯片 |
| macOS 13+（Intel） | `YesPlayMusic-<版本>-macos-x64.dmg` | Intel 专用安装包 |
| Windows 10/11 x64 | `-windows-x64-setup.exe` 或 `-portable.zip` | 安装包没有代码签名，SmartScreen 提示时点「更多信息 → 仍要运行」             |
| Windows 10/11 arm64 | `-windows-arm64-setup.exe` 或 `-portable.zip` | Windows on ARM；安装包同样没有代码签名 |
| Linux x64 / arm64 | `-linux-x64.tar.gz` 或 `-linux-arm64.tar.gz` | 需要 libmpv（`sudo apt install libmpv2`）和 GTK 4.14 或更新（Ubuntu 24.04 起）。插件 `host.webSignIn` 还需要 WebKitGTK 6.0（`libwebkitgtk-6.0-4`）；没有它应用仍能运行，但网页登录不可用。安装方法见压缩包里的 README。 |

macOS 和 Windows 正式版分别用 Sparkle 和 WinSparkle 更新，3.0 和 3.1 也这样更新到 3.2（macOS 需要 13 或更新）；Linux 和未启用这两种更新器的自行构建版本会在 设置 → 关于 里提示新版本。

## 功能

- **唱片架式的音乐库**：专辑像书脊一样排在架上，按标题或发行时间排列；歌曲按加入时间分月显示，艺人以气泡呈现。
- **3D Coverflow**：拖拽、滚轮或方向键翻阅专辑、歌单、歌曲和艺人，点一下就播放。入口在音乐库标签栏的最右侧。
- **封面取色**：专辑页、正在播放页的背景跟随封面主色；6 种主题色可选（丁香紫、天蓝、薄荷、日光、玫瑰、橙焰）。
- **正在播放**：歌词和翻译、播放队列、相似歌曲、歌曲评论，同一页里切换。
- **播放**：无缝播放、ReplayGain 音量均衡、带预设的 10 段均衡器、带淡出效果的睡眠定时。
- **本地音乐**：扫描本地音乐文件夹（显示进度、可取消），读取标签、内嵌封面和 `.lrc` 歌词，支持 FLAC、MP3、M4A、WAV、AIFF、OGG、OPUS、APE 等格式。
- **多个音乐源**：本地音乐和提供搜索或曲库的插件都是独立的音乐源，点击或右键左下角头像即可切换；首页、发现、搜索、专辑、歌手、歌单都由当前音乐源提供。
- **系统集成**：macOS 控制中心、锁屏和灵动岛迷你播放器，Windows 系统媒体控制（任务栏缩略图按钮、托盘图标），Linux MPRIS；跟随系统代理。
- **键盘操作**：常用操作都有快捷键，打字时不会误触。

### 截图

<table>
  <tr>
    <td colspan="2" align="center"><img src="docs/screenshots/library_ad704.webp" alt="音乐库" width="100%" /><br /><sub>音乐库：专辑排在唱片架上，下方按发行时间定位</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/coverflow_030e9.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/album_8f721.webp" alt="专辑" width="100%" /><br /><sub>专辑：背景跟随封面主色</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/now-playing_f8359.webp" alt="正在播放" width="100%" /><br /><sub>正在播放：歌词和翻译</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/comments_5814b.webp" alt="评论" width="100%" /><br /><sub>正在播放：歌曲评论</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/home_73ccc.webp" alt="首页" width="100%" /><br /><sub>首页：由当前音乐源提供</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/search_c66d2.webp" alt="搜索" width="100%" /><br /><sub>搜索</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/playlist_0cce6.webp" alt="歌单" width="100%" /><br /><sub>歌单</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/artist_cff1f.webp" alt="歌手" width="100%" /><br /><sub>歌手</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="docs/screenshots/settings-general_7ac6d.webp" alt="设置" width="100%" /><br /><sub>设置：6 种主题色</sub></td>
    <td width="50%" align="center"><img src="docs/screenshots/settings-plugins_3829d.webp" alt="插件" width="100%" /><br /><sub>设置：插件</sub></td>
  </tr>
</table>

### YesPlayMusic 作者的其他作品

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="./docs/images/profile-rewind-zh-CN-dark.png">
      <img src="./docs/images/profile-rewind-zh-CN-light.png" width="100%" alt="Rewind — 在 iPhone 和 iPad 上收藏、定制和播放你喜爱的音乐">
    </picture>
  </a>
</p>

## 安装插件

**官方插件**

| 插件     | 适用于                                                       |
| -------- | ------------------------------------------------------------ |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby 服务器                                                  |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin 服务器                                              |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex 服务器                                                  |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome、Gonic、Airsonic、Ampache 等兼容 Subsonic 的服务器 |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav)   | NAS、Nextcloud、OpenList / AList 等 WebDAV 服务器 |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | 用自己的 API key 把听歌记录上报到 Last.fm |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | 把听歌记录上报到 ListenBrainz 或兼容的自建服务 |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | 在 Discord 个人资料上显示正在听的歌 |

**第三方插件**：在 GitHub 上搜索 [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) topic。发布插件时也请给仓库加上这个 topic。

**安装方法**：设置 → 插件 → 安装插件。官方插件点一下就能装；第三方插件粘贴 GitHub 仓库、Release 或 .zip 链接，也可以从本地文件夹安装。如果插件提供音乐源，装好后点击或右键左下角头像即可切换。

**安全**：安装插件等于在本机运行别人写的代码，请只安装信任的插件。应用对插件做的限制见 [SECURITY.zh-CN.md](SECURITY.zh-CN.md)，主要有：

- 每个插件跑在独立的 QuickJS 沙箱里，不能直接读写文件或启动进程，有内存和超时限制；
- 只能访问 `permissions.network` 里声明的网站；
- 只能连接 `permissions.ipc` 里声明的本机应用通道；
- 启动本机程序（比如 `yt-dlp`）要在清单里声明，并由你在设置里单独允许。

## 开发插件

一个插件就是一份 `plugin.json` 加一个 JavaScript 模块，导出哪些函数，应用就显示哪些功能。

首页和发现页由插件自己组织：应用内置了多种组件（特殊模式卡片、横向卡片架、歌曲翻页网格、排行榜、卡片网格），插件可以自由组合。需要其他形态的组件，请[提 Issue](https://github.com/qier222/YesPlayMusic/issues/new/choose)。

完整接口见 [插件开发指南](docs/plugins.zh-CN.md)。

## AI 助手（MCP）

应用内置一个 MCP Server，可以让 Claude、Cursor 等 AI Agent 帮你搜歌、播放、管理队列和歌单。在 设置 → MCP 里开启，默认只监听 `127.0.0.1:18888`，可以开启 Token 鉴权和只读模式。

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

只支持 stdio 的客户端可以把应用本身当作桥接运行（`YesPlayMusic --mcp-stdio`），设置页里能一键复制配置。

## 从源码构建

从 3.2 起，应用改用 Go 和 [MyGo](https://github.com/egoist/mygo) 编写，代码在 [`mygo/`](mygo/)。需要 Go 1.27.3 或更新版本，运行时需要 libmpv（macOS 上 `brew install mpv`，Linux 上 `libmpv2`，Windows 上把 `libmpv-2.dll` 放在 exe 旁边）。

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic/mygo
go run .
go test -race ./...
```

打包、交叉编译和代码结构见 [mygo/README.md](mygo/README.md)。

## 反馈

- 问题和建议请提 [Issue](https://github.com/qier222/YesPlayMusic/issues/new/choose)。
- 安全问题请私下报告，见 [SECURITY.zh-CN.md](SECURITY.zh-CN.md)。

## 协议

[GPL-3.0](LICENSE)。使用的第三方组件及其协议见 [THIRD_PARTY_NOTICES.zh-CN.md](THIRD_PARTY_NOTICES.zh-CN.md)，版本变化见 [CHANGELOG.md](CHANGELOG.md)。
