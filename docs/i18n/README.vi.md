<div align="center">

# YesPlayMusic

**Toàn bộ âm nhạc của bạn, trong một trình phát tinh tế.**

Trình phát nhạc máy tính mã nguồn mở cho macOS, Windows và Linux — hỗ trợ plugin.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | Tiếng Việt | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Tải xuống](#tải-xuống) · [Tính năng](#tính-năng) · [Ảnh chụp màn hình](#ảnh-chụp-màn-hình) · [Cài đặt plugin](#cài-đặt-plugin) · [Phát triển plugin](#phát-triển-plugin) · [Trợ lý AI (MCP)](#trợ-lý-ai-mcp) · [Xây dựng từ mã nguồn](#xây-dựng-từ-mã-nguồn)

</div>

## Đây là gì

YesPlayMusic là trình phát nhạc máy tính mã nguồn mở, đa nền tảng dành cho macOS, Windows và Linux. Được thiết kế với giao diện gọn gàng và chăm chút tỉ mỉ, ứng dụng đưa thư viện nhạc cục bộ cùng các nguồn nhạc từ plugin về chung một nơi — không rườm rà, rối mắt. Dù đang thưởng thức bộ sưu tập cá nhân hay mở rộng trải nghiệm với plugin, YesPlayMusic luôn giữ trọn sự tập trung vào âm nhạc của bạn.

Được viết lại từ đầu bằng Flutter (phiên bản Electron cũ nằm ở [nhánh `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), ứng dụng **không tích hợp sẵn bất kỳ dịch vụ nhạc trực tuyến nào**: nhạc nội bộ phát được ngay sau khi cài, còn danh mục trực tuyến, playlist, lời bài hát, bình luận, v.v. đều do plugin cung cấp. Plugin chạy trong sandbox tích hợp của ứng dụng; manifest của chúng khai báo những trang web, kênh ứng dụng cục bộ và chương trình nào mà chúng được phép truy cập.

## Tải xuống

Tải gói phù hợp với hệ thống của bạn từ trang [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Hệ thống | Tệp | Ghi chú |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Dành cho chip dòng M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Bản riêng cho Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` hoặc `-portable.zip` | Trình cài đặt không có chữ ký mã; nếu SmartScreen cảnh báo, hãy nhấn «More info → Run anyway» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` hoặc `-linux-arm64.tar.gz` | Yêu cầu libmpv: `sudo apt install libmpv2` (`libmpv1` trên các bản phân phối cũ hơn). `host.webSignIn` của plugin còn cần `libwebkit2gtk-4.1-0`; thiếu nó ứng dụng vẫn chạy nhưng không đăng nhập qua web được. |

Bản chính thức cho macOS và Windows cập nhật qua Sparkle và WinSparkle. Trên Linux và các bản tự biên dịch không có bộ cập nhật này, phiên bản mới được hiển thị trong Cài đặt → Giới thiệu.

## Tính năng

- **Thư viện như giá đĩa than**: album xếp trên giá như gáy sách, sắp xếp theo tên hoặc ngày phát hành; bài hát được nhóm theo tháng thêm vào, còn nghệ sĩ hiển thị dạng bong bóng.
- **Coverflow 3D**: lật xem album, playlist, bài hát và nghệ sĩ bằng cách kéo, cuộn hoặc dùng phím mũi tên, rồi nhấp để phát. Mở ở đầu bên phải của hàng tab Thư viện.
- **Màu sắc lấy từ ảnh bìa**: trang album và trang Đang phát lấy màu nền theo màu chủ đạo của ảnh bìa; chọn một trong 6 màu nhấn (Tử đinh hương, Xanh trời, Bạc hà, Ánh nắng, Hoa hồng, Ngọn lửa).
- **Đang phát**: lời bài hát kèm bản dịch, danh sách chờ phát, bài hát tương tự và bình luận, tất cả trên một trang.
- **Phát nhạc**: phát liền mạch không ngắt quãng, chuẩn hóa âm lượng ReplayGain, bộ cân bằng 10 dải có sẵn preset và hẹn giờ ngủ với hiệu ứng nhỏ dần.
- **Nhạc nội bộ**: quét các thư mục nhạc của bạn — có hiển thị tiến trình và tùy chọn hủy — đồng thời đọc thẻ tag, ảnh bìa nhúng và lời `.lrc`; hỗ trợ FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE và nhiều định dạng khác.
- **Nhiều nguồn nhạc**: nhạc nội bộ và các plugin cung cấp tìm kiếm hoặc thư viện là những nguồn nhạc riêng biệt; nhấp hoặc nhấp chuột phải vào avatar ở góc dưới bên trái để chuyển đổi. Trang chủ, Khám phá, Tìm kiếm, album, nghệ sĩ và playlist đều đến từ nguồn hiện tại.
- **Tích hợp hệ thống**: điều khiển đa phương tiện và Đang phát trong Control Center, màn hình khóa và mini player Dynamic Island của macOS; điều khiển đa phương tiện hệ thống của Windows với nút trên ảnh thu nhỏ taskbar và biểu tượng khay; MPRIS trên Linux; theo proxy hệ thống.
- **Điều khiển bằng bàn phím**: các thao tác thường dùng đều có phím tắt, và chúng không kích hoạt khi bạn đang gõ phím.

### Ảnh chụp màn hình

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Thư viện" width="100%" /><br /><sub>Thư viện: album trên giá đĩa than, bên dưới là dòng thời gian phát hành</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: nền theo màu chủ đạo của ảnh bìa</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Đang phát" width="100%" /><br /><sub>Đang phát: lời bài hát và bản dịch</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Bình luận" width="100%" /><br /><sub>Đang phát: bình luận bài hát</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Trang chủ" width="100%" /><br /><sub>Trang chủ: do nguồn nhạc hiện tại cung cấp</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Tìm kiếm" width="100%" /><br /><sub>Tìm kiếm</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Nghệ sĩ" width="100%" /><br /><sub>Nghệ sĩ</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Cài đặt" width="100%" /><br /><sub>Cài đặt: 6 màu nhấn</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugin" width="100%" /><br /><sub>Cài đặt: plugin</sub></td>
  </tr>
</table>

### Các dự án khác của tác giả YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Sưu tầm, tùy chỉnh và phát nhạc bạn yêu thích trên iPhone và iPad">
    </picture>
  </a>
</p>

## Cài đặt plugin

**Plugin chính thức**

| Plugin | Dành cho |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Máy chủ Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Máy chủ Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Máy chủ Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache và các máy chủ tương thích Subsonic khác |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Máy chủ WebDAV: NAS, Nextcloud, OpenList / AList và nhiều hơn nữa |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobble lên Last.fm bằng khóa API của riêng bạn |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobble lên ListenBrainz và các máy chủ tương thích |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Hiển thị bài bạn đang nghe trên hồ sơ Discord |

**Plugin bên thứ ba**: tìm chủ đề [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) trên GitHub. Khi phát hành plugin, vui lòng thêm chủ đề này vào kho của bạn.

**Cách cài đặt**: Cài đặt → Plugin → Cài đặt plugin. Plugin chính thức cài chỉ bằng một cú nhấp; với plugin bên thứ ba, dán liên kết kho GitHub, Release hoặc .zip, hoặc cài từ thư mục cục bộ. Nếu plugin cung cấp nguồn nhạc, nhấp hoặc nhấp chuột phải vào avatar ở góc dưới bên trái để chuyển sang nguồn đó.

**Bảo mật**: cài plugin đồng nghĩa với việc chạy mã của người khác trên máy tính của bạn, vì vậy chỉ nên cài những plugin bạn tin tưởng. Các hạn chế mà ứng dụng áp đặt lên plugin được mô tả trong [SECURITY.md](../../SECURITY.md); chính gồm:

- mỗi plugin chạy trong sandbox QuickJS riêng, không thể đọc/ghi tệp hoặc khởi động tiến trình trực tiếp, đồng thời bị giới hạn bộ nhớ và thời gian;
- chỉ có thể truy cập các trang web được khai báo trong `permissions.network`;
- chỉ có thể kết nối tới các kênh ứng dụng cục bộ được khai báo trong `permissions.ipc`;
- việc chạy một chương trình trên máy tính của bạn (chẳng hạn `yt-dlp`) phải được khai báo trong manifest và được bạn cho phép riêng trong Cài đặt.

## Phát triển plugin

Một plugin gồm một tệp `plugin.json` cộng với một module JavaScript; ứng dụng hiển thị những tính năng mà các hàm xuất ra cung cấp.

Plugin tự bố trí trang Trang chủ và Khám phá của mình: ứng dụng có sẵn nhiều thành phần (thẻ chế độ đặc biệt, giá thẻ ngang, lưới bài hát phân trang, bảng xếp hạng, lưới thẻ) để plugin tự do kết hợp. Nếu bạn cần loại thành phần khác, hãy [mở issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Xem [hướng dẫn phát triển plugin](../plugins.md) để biết API đầy đủ.

## Trợ lý AI (MCP)

Ứng dụng tích hợp sẵn một máy chủ MCP cho phép các tác tử AI như Claude và Cursor tìm bài hát, phát nhạc và quản lý danh sách chờ cùng playlist giúp bạn. Bật trong Cài đặt → MCP. Mặc định chỉ lắng nghe trên `127.0.0.1:18888`, và bạn có thể bật xác thực bằng token cùng chế độ chỉ đọc.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Các client chỉ hỗ trợ stdio có thể dùng cầu nối `bin/ypm_mcp_bridge.dart` trong kho này; trang cài đặt có thể sao chép cấu hình giúp bạn.

## Xây dựng từ mã nguồn

Yêu cầu Flutter 3.50.1 trở lên (Dart 3.14, sử dụng Build Hooks để biên dịch QuickJS đi kèm).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # hoặc windows / linux
flutter test
```

Yêu cầu bổ sung theo nền tảng:

- **macOS**: Xcode và CocoaPods. Xem [Releasing](../releasing.md#build-packages-locally) để xây dựng gói cho một kiến trúc cụ thể.
- **Windows**: Visual Studio 2022 với workload «Desktop development with C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Trên Linux arm64, hãy cài Flutter từ tag Git của nó [như CI đang làm](../../.github/workflows/ci.yml).

## Phản hồi

- Báo cáo vấn đề và đề xuất tại [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Báo cáo vấn đề bảo mật một cách riêng tư; xem [SECURITY.md](../../SECURITY.md).

## Giấy phép

[GPL-3.0](../../LICENSE). Các thành phần bên thứ ba và giấy phép của chúng được liệt kê trong [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); xem [CHANGELOG.md](../../CHANGELOG.md) để biết lịch sử phiên bản (bằng tiếng Trung).
