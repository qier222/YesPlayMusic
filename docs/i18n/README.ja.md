<div align="center">

# YesPlayMusic

**すべての音楽を、洗練されたひとつのプレーヤーに。**

プラグイン対応のオープンソース・デスクトップ音楽プレーヤー。macOS、Windows、Linux に対応。

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | 日本語 | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[ダウンロード](#ダウンロード) · [機能](#機能) · [スクリーンショット](#スクリーンショット) · [プラグインのインストール](#プラグインのインストール) · [プラグインの開発](#プラグインの開発) · [AI アシスタント（MCP）](#ai-アシスタントmcp) · [ソースからビルド](#ソースからビルド)

</div>

## これは何ですか

YesPlayMusic は、macOS、Windows、Linux に対応したオープンソースのクロスプラットフォーム音楽プレーヤーです。余計な装飾を排した洗練されたインターフェースに、ローカルライブラリとプラグインで拡張できる音楽ソースをひとつにまとめました。個人のコレクションを楽しむときも、プラグインで環境を広げるときも、常に音楽そのものに集中できます。

Flutter で一から書き直されており（旧 Electron 版のコードは [`1.x` ブランチ](https://github.com/qier222/YesPlayMusic/tree/1.x)にあります）、**オンライン音楽サービスは一切内蔵していません**：ローカルの音楽はすぐに再生でき、オンラインの楽曲カタログ、プレイリスト、歌詞、コメントなどはすべてプラグインから提供されます。プラグインはアプリ内蔵のサンドボックス内で実行され、アクセスできるウェブサイト、接続できるローカルアプリのチャンネル、起動できるプログラムはすべてマニフェストで宣言する必要があります。

## ダウンロード

[Releases](https://github.com/qier222/YesPlayMusic/releases/latest) からお使いのシステム向けのパッケージをダウンロードしてください：

| システム | ファイル | 備考 |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | M シリーズチップ搭載機向け |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Intel 専用ビルド |
| Windows 10/11 x64 | `-windows-x64-setup.exe` または `-portable.zip` | インストーラーはコード署名されていません。SmartScreen の警告が表示されたら「詳細情報 → 実行」をクリックしてください |
| Linux x64 / arm64 | `-linux-x64.tar.gz` または `-linux-arm64.tar.gz` | libmpv が必要です：`sudo apt install libmpv2`（古いディストリビューションでは `libmpv1`）。プラグインの `host.webSignIn` には `libwebkit2gtk-4.1-0` も必要です。なくてもアプリは動作しますが、ウェブでのサインインは利用できません。 |

macOS 版と Windows 版の公式ビルドは、それぞれ Sparkle と WinSparkle で更新されます。Linux 版やこれらの更新機能のないソースビルドでは、新しいバージョンは 設定 → このアプリについて に表示されます。

## 機能

- **レコード棚のようなライブラリ**：アルバムは本の背表紙のように棚に並び、タイトルやリリース日で並べ替えられます。曲は追加した月ごとにグループ化され、アーティストはバブルで表示されます。
- **3D Coverflow**：ドラッグ、スクロール、矢印キーでアルバム、プレイリスト、曲、アーティストをめくり、クリックで再生できます。ライブラリのタブバーの右端から開けます。
- **カバーアートからの配色**：アルバムページと再生中ページの背景はカバーの dominant color に合わせて変わります。アクセントカラーは 6 色（ライラック、スカイ、ミント、サン、ローズ、フレイム）から選べます。
- **再生中**：歌詞と対訳、再生キュー、似ている曲、曲へのコメントをすべて 1 ページにまとめて表示します。
- **再生**：ギャップレス再生、ReplayGain による音量正規化、プリセット付き 10 バンドイコライザー、フェードアウト付きスリープタイマー。
- **ローカル音楽**：音楽フォルダーをスキャンし（進行状況の表示とキャンセルが可能）、タグ、埋め込みカバーアート、`.lrc` 歌詞を読み込みます。FLAC、MP3、M4A、WAV、AIFF、OGG、OPUS、APE などに対応しています。
- **複数の音楽ソース**：ローカル音楽と、検索やライブラリを提供するプラグインはそれぞれ独立した音楽ソースです。左下のアバターをクリックまたは右クリックして切り替えられます。ホーム、見つける、検索、アルバム、アーティスト、プレイリストはすべて現在のソースから提供されます。
- **システム連携**：macOS のコントロールセンター、ロック画面、Dynamic Island のミニプレーヤーでのメディアコントロールと再生中表示、Windows のシステムメディアコントロール（タスクバーのサムネイルボタンとトレイアイコン付き）、Linux の MPRIS に対応。システムプロキシに従います。
- **キーボード操作**：よく使う操作にはショートカットが用意されており、文字入力中には誤って発動しません。

### スクリーンショット

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="ライブラリ" width="100%" /><br /><sub>ライブラリ：レコード棚に並ぶアルバム。下にはリリース日のタイムライン</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="アルバム" width="100%" /><br /><sub>アルバム：背景はカバーの dominant color に追従</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="再生中" width="100%" /><br /><sub>再生中：歌詞と対訳</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="コメント" width="100%" /><br /><sub>再生中：曲へのコメント</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="ホーム" width="100%" /><br /><sub>ホーム：現在の音楽ソースが提供</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="検索" width="100%" /><br /><sub>検索</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="プレイリスト" width="100%" /><br /><sub>プレイリスト</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="アーティスト" width="100%" /><br /><sub>アーティスト</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="設定" width="100%" /><br /><sub>設定：6 色のアクセントカラー</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="プラグイン" width="100%" /><br /><sub>設定：プラグイン</sub></td>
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

## プラグインのインストール

**公式プラグイン**

| プラグイン | 対応サービス |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby サーバー |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin サーバー |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex サーバー |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome、Gonic、Airsonic、Ampache などの Subsonic 互換サーバー |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | NAS、Nextcloud、OpenList / AList などの WebDAV サーバー |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | 自分の API キーで Last.fm へスクロブル |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | ListenBrainz や互換サーバーへスクロブル |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Discord プロフィールに再生中の曲を表示 |

**サードパーティ製プラグイン**：GitHub で [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) トピックを検索してください。プラグインを公開するときは、このトピックをリポジトリに追加してください。

**インストール方法**：設定 → プラグイン → プラグインをインストール。公式プラグインはワンクリックでインストールできます。サードパーティ製プラグインは GitHub リポジトリ、Release、.zip のリンクを貼り付けるか、ローカルフォルダーからインストールできます。プラグインが音楽ソースを提供している場合は、左下のアバターをクリックまたは右クリックして切り替えてください。

**セキュリティ**：プラグインをインストールするということは、他人の書いたコードを自分のコンピューターで実行するということです。信頼できるプラグインだけをインストールしてください。アプリがプラグインに課す制限は [SECURITY.md](../../SECURITY.md) に記載されています。主なものは次のとおりです：

- 各プラグインは独立した QuickJS サンドボックス内で実行され、ファイルの読み書きやプロセスの起動は直接できず、メモリと実行時間に制限があります；
- `permissions.network` で宣言されたウェブサイトにのみアクセスできます；
- `permissions.ipc` で宣言されたローカルアプリのチャンネルにのみ接続できます；
- コンピューター上のプログラム（`yt-dlp` など）の起動は、マニフェストで宣言し、設定で個別に許可する必要があります。

## プラグインの開発

プラグインは `plugin.json` と JavaScript モジュールで構成され、エクスポートされた関数が提供する機能がそのままアプリに表示されます。

ホームページと見つけるページはプラグイン自身がレイアウトします。アプリにはいくつかの内蔵コンポーネント（スペシャルモードカード、横スクロールのカード棚、ページング付き楽曲グリッド、チャート、カードグリッド）があり、プラグインは自由に組み合わせられます。別の種類のコンポーネントが必要な場合は [Issue を作成](https://github.com/qier222/YesPlayMusic/issues/new/choose)してください。

完全な API については[プラグイン開発ガイド](../plugins.md)を参照してください。

## AI アシスタント（MCP）

アプリには MCP サーバーが内蔵されており、Claude や Cursor などの AI エージェントに曲の検索、音楽の再生、キューやプレイリストの管理を任せられます。設定 → MCP で有効にします。デフォルトでは `127.0.0.1:18888` のみでリッスンし、トークン認証と読み取り専用モードを有効にできます。

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

stdio のみに対応したクライアントは、このリポジトリの `bin/ypm_mcp_bridge.dart` ブリッジを利用できます。設定ページから設定をコピーできます。

## ソースからビルド

Flutter 3.50.1 以降が必要です（Dart 3.14。バンドルされた QuickJS のコンパイルに Build Hooks を使用）。

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # windows / linux も可
flutter test
```

プラットフォームごとの追加要件：

- **macOS**：Xcode と CocoaPods。特定のアーキテクチャ向けのパッケージをビルドするには [Releasing](../releasing.md#build-packages-locally) を参照してください。
- **Windows**：「C++ によるデスクトップ開発」ワークロードを含む Visual Studio 2022
- **Linux**：`sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Linux arm64 では、[CI の手順](../../.github/workflows/ci.yml)に従って Git タグから Flutter をインストールしてください。

## フィードバック

- 問題や提案は [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose) で報告してください。
- セキュリティの問題は非公開で報告してください。詳しくは [SECURITY.md](../../SECURITY.md) を参照してください。

## ライセンス

[GPL-3.0](../../LICENSE)。サードパーティコンポーネントとそのライセンスは [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) に一覧されています。バージョン履歴は [CHANGELOG.md](../../CHANGELOG.md)（中国語）を参照してください。
