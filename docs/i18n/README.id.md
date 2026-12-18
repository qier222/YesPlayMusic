<div align="center">

# YesPlayMusic

**Semua musik Anda, dalam satu pemutar yang apik.**

Pemutar musik desktop sumber terbuka untuk macOS, Windows, dan Linux — dengan dukungan plugin.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | Bahasa Indonesia | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Unduh](#unduh) · [Fitur](#fitur) · [Tangkapan layar](#tangkapan-layar) · [Memasang plugin](#memasang-plugin) · [Mengembangkan plugin](#mengembangkan-plugin) · [Asisten AI (MCP)](#asisten-ai-mcp) · [Membangun dari sumber](#membangun-dari-sumber)

</div>

## Apa ini

YesPlayMusic adalah pemutar musik desktop lintas platform yang bersumber terbuka untuk macOS, Windows, dan Linux. Dirancang dengan antarmuka yang bersih dan digarap dengan cermat, aplikasi ini menyatukan pustaka lokal dan sumber musik berbasis plugin di satu tempat — tanpa kerumitan yang mengganggu. Baik saat memutar koleksi pribadi maupun memperluas kemampuan dengan plugin, YesPlayMusic menjaga fokus tetap pada musik Anda.

Ditulis ulang dari awal dengan Flutter (versi Electron yang lama ada di [cabang `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), aplikasi ini **tidak dilengkapi layanan musik online apa pun**: musik lokal langsung bisa diputar, sedangkan katalog online, playlist, lirik, komentar, dan sebagainya semuanya berasal dari plugin. Plugin berjalan di dalam sandbox bawaan aplikasi; manifesnya mendeklarasikan situs web, saluran aplikasi lokal, dan program apa saja yang boleh diaksesnya.

## Unduh

Unduh paket untuk sistem Anda dari [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Sistem | Berkas | Catatan |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Untuk chip seri M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Versi Intel terpisah |
| Windows 10/11 x64 | `-windows-x64-setup.exe` atau `-portable.zip` | Pemasang tidak memiliki tanda tangan kode; jika SmartScreen memperingatkan, klik «More info → Run anyway» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` atau `-linux-arm64.tar.gz` | Memerlukan libmpv: `sudo apt install libmpv2` (`libmpv1` pada distribusi yang lebih lama). `host.webSignIn` pada plugin juga memerlukan `libwebkit2gtk-4.1-0`; aplikasi tetap berjalan tanpanya, tetapi login web tidak tersedia. |

Versi resmi macOS dan Windows diperbarui menggunakan Sparkle dan WinSparkle. Di Linux dan pada build sendiri tanpa pembaru tersebut, versi baru ditampilkan di Pengaturan → Tentang.

## Fitur

- **Pustaka seperti rak piringan hitam**: album berdiri di rak seperti punggung buku, diurutkan menurut judul atau tanggal rilis; lagu dikelompokkan berdasarkan bulan ditambahkan, dan artis ditampilkan sebagai gelembung.
- **Coverflow 3D**: telusuri album, playlist, lagu, dan artis dengan menyeret, menggulir, atau tombol panah, lalu klik untuk memutar. Buka di ujung kanan baris tab Pustaka.
- **Warna dari sampul album**: halaman album dan Sedang Diputar mengambil latar dari warna dominan sampul; tersedia 6 warna aksen (Lilac, Langit, Mint, Mentari, Mawar, Api).
- **Sedang Diputar**: lirik beserta terjemahannya, antrean pemutaran, lagu serupa, dan komentar lagu, semuanya dalam satu halaman.
- **Pemutaran**: pemutaran tanpa jeda, normalisasi volume ReplayGain, equalizer 10 band dengan preset, dan timer tidur dengan fade-out.
- **Musik lokal**: memindai folder musik Anda — dengan progres dan opsi pembatalan — serta membaca tag, sampul tertanam, dan lirik `.lrc`; mendukung FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE, dan lainnya.
- **Beragam sumber musik**: musik lokal dan plugin yang menyediakan pencarian atau pustaka adalah sumber musik yang terpisah; klik atau klik kanan avatar di sudut kiri bawah untuk berganti. Beranda, Jelajahi, Cari, album, artis, dan playlist semuanya berasal dari sumber yang aktif.
- **Integrasi sistem**: kontrol media dan Sedang Diputar di Control Center macOS, layar kunci, dan mini player Dynamic Island; kontrol media sistem Windows dengan tombol thumbnail taskbar dan ikon tray; MPRIS di Linux; mengikuti proksi sistem.
- **Kontrol keyboard**: aksi umum memiliki pintasan, yang tidak aktif saat Anda sedang mengetik.

### Tangkapan layar

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Pustaka" width="100%" /><br /><sub>Pustaka: album di rak piringan hitam, dengan linimasa tanggal rilis di bawahnya</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Album" width="100%" /><br /><sub>Album: latar mengikuti warna dominan sampul</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Sedang Diputar" width="100%" /><br /><sub>Sedang Diputar: lirik dan terjemahan</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Komentar" width="100%" /><br /><sub>Sedang Diputar: komentar lagu</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Beranda" width="100%" /><br /><sub>Beranda: disediakan oleh sumber musik aktif</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Cari" width="100%" /><br /><sub>Cari</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artis" width="100%" /><br /><sub>Artis</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Pengaturan" width="100%" /><br /><sub>Pengaturan: 6 warna aksen</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugin" width="100%" /><br /><sub>Pengaturan: plugin</sub></td>
  </tr>
</table>

### Karya lain dari kreator YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Kumpulkan, sesuaikan, dan putar musik favorit Anda di iPhone dan iPad">
    </picture>
  </a>
</p>

## Memasang plugin

**Plugin resmi**

| Plugin | Untuk |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Server Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Server Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Server Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache, dan server lain yang kompatibel dengan Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Server WebDAV: NAS, Nextcloud, OpenList / AList, dan lainnya |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling ke Last.fm dengan kunci API Anda sendiri |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling ke ListenBrainz dan server yang kompatibel |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Menampilkan apa yang sedang Anda dengarkan di profil Discord |

**Plugin pihak ketiga**: cari topik [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) di GitHub. Tambahkan topik ini ke repositori Anda saat menerbitkan plugin.

**Cara memasang**: Pengaturan → Plugin → Pasang Plugin. Plugin resmi terpasang dengan satu klik; untuk plugin pihak ketiga, tempelkan tautan repositori GitHub, Release, atau .zip, atau pasang dari folder lokal. Jika plugin menyediakan sumber musik, klik atau klik kanan avatar di sudut kiri bawah untuk beralih ke sumber itu.

**Keamanan**: memasang plugin berarti menjalankan kode orang lain di komputer Anda, jadi pasang hanya plugin yang Anda percaya. Pembatasan yang diterapkan aplikasi pada plugin dijelaskan di [SECURITY.md](../../SECURITY.md); yang utama adalah:

- setiap plugin berjalan di sandbox QuickJS-nya sendiri, tidak dapat membaca atau menulis berkas maupun memulai proses secara langsung, serta memiliki batas memori dan waktu;
- hanya dapat mengakses situs web yang dideklarasikan di `permissions.network`;
- hanya dapat terhubung ke saluran aplikasi lokal yang dideklarasikan di `permissions.ipc`;
- menjalankan program di komputer Anda (seperti `yt-dlp`) harus dideklarasikan dalam manifes dan diizinkan secara terpisah oleh Anda di Pengaturan.

## Mengembangkan plugin

Sebuah plugin adalah satu berkas `plugin.json` ditambah modul JavaScript; aplikasi menampilkan fitur apa pun yang disediakan fungsi-fungsi yang diekspor.

Plugin menyusun halaman Beranda dan Jelajahi mereka sendiri: aplikasi memiliki beberapa komponen bawaan (kartu mode khusus, rak kartu horizontal, kisi lagu berhalaman, tangga lagu, kisi kartu) yang dapat dikombinasikan dengan bebas. Jika Anda memerlukan jenis komponen lain, silakan [buka issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Lihat [panduan pengembangan plugin](../plugins.md) untuk API lengkapnya.

## Asisten AI (MCP)

Aplikasi ini memiliki server MCP bawaan yang memungkinkan agen AI seperti Claude dan Cursor mencari lagu, memutar musik, serta mengelola antrean dan playlist untuk Anda. Aktifkan di Pengaturan → MCP. Secara bawaan hanya mendengarkan di `127.0.0.1:18888`, dan Anda dapat mengaktifkan autentikasi token serta mode hanya-baca.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Klien yang hanya mendukung stdio dapat menggunakan jembatan `bin/ypm_mcp_bridge.dart` di repositori ini; halaman pengaturan dapat menyalin konfigurasinya untuk Anda.

## Membangun dari sumber

Memerlukan Flutter 3.50.1 atau lebih baru (Dart 3.14, yang menggunakan Build Hooks untuk mengompilasi QuickJS bawaan).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # atau windows / linux
flutter test
```

Persyaratan tambahan per platform:

- **macOS**: Xcode dan CocoaPods. Lihat [Releasing](../releasing.md#build-packages-locally) untuk membangun paket untuk arsitektur tertentu.
- **Windows**: Visual Studio 2022 dengan workload «Desktop development with C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Di Linux arm64, pasang Flutter dari tag Git-nya [seperti yang dilakukan CI](../../.github/workflows/ci.yml).

## Masukan

- Laporkan masalah dan saran di [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Laporkan masalah keamanan secara privat; lihat [SECURITY.md](../../SECURITY.md).

## Lisensi

[GPL-3.0](../../LICENSE). Komponen pihak ketiga dan lisensinya tercantum di [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); lihat [CHANGELOG.md](../../CHANGELOG.md) untuk riwayat versi (dalam bahasa Tionghoa).
