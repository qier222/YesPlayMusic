<div align="center">

# YesPlayMusic

**Tüm müziğiniz, özenle işlenmiş tek bir oynatıcıda.**

macOS, Windows ve Linux için eklenti destekli, açık kaynaklı bir masaüstü müzik oynatıcısı.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | Türkçe | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[İndir](#i̇ndir) · [Özellikler](#özellikler) · [Ekran görüntüleri](#ekran-görüntüleri) · [Eklenti kurma](#eklenti-kurma) · [Eklenti geliştirme](#eklenti-geliştirme) · [Yapay zekâ asistanları (MCP)](#yapay-zekâ-asistanları-mcp) · [Kaynaktan derleme](#kaynaktan-derleme)

</div>

## Bu nedir

YesPlayMusic; macOS, Windows ve Linux için geliştirilmiş, açık kaynaklı ve platformlar arası bir masaüstü müzik oynatıcısıdır. Sade ve özenle tasarlanmış arayüzüyle yerel arşivinizi ve eklenti destekli kaynakları karmaşadan uzak, tek bir yerde buluşturur. İster kişisel koleksiyonunuzu dinleyin ister kurulumunuzu eklentilerle genişletin, YesPlayMusic odağı her zaman müziğinizde tutar.

Flutter ile sıfırdan yeniden yazılmış olup (eski Electron sürümü [`1.x` dalında](https://github.com/qier222/YesPlayMusic/tree/1.x) bulunur) **hiçbir çevrimiçi müzik hizmetiyle birlikte gelmez**: yerel müziği kutusundan çıktığı gibi çalar; çevrimiçi kataloglar, çalma listeleri, şarkı sözleri, yorumlar ve benzeri her şey eklentilerden gelir. Eklentiler uygulamanın yerleşik kum havuzunda çalışır; hangi web sitelerine, yerel uygulama kanallarına ve programlara erişebilecekleri bildirim dosyalarında belirtilir.

## İndir

[Releases](https://github.com/qier222/YesPlayMusic/releases/latest) sayfasından sisteminize uygun paketi indirin:

| Sistem | Dosya | Notlar |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | M serisi çipli cihazlar için |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Ayrı Intel sürümü |
| Windows 10/11 x64 | `-windows-x64-setup.exe` veya `-portable.zip` | Kurulum programı kod imzalı değildir; SmartScreen uyarı verirse «Ek bilgi → Yine de çalıştır» seçeneğine tıklayın |
| Linux x64 / arm64 | `-linux-x64.tar.gz` veya `-linux-arm64.tar.gz` | libmpv gerektirir: `sudo apt install libmpv2` (daha eski dağıtımlarda `libmpv1`). Eklentilerin `host.webSignIn` özelliği ayrıca `libwebkit2gtk-4.1-0` gerektirir; o olmadan da uygulama çalışır ancak web oturum açma kullanılamaz. |

Resmî macOS ve Windows sürümleri güncellemeler için Sparkle ve WinSparkle kullanır. Linux'ta ve bu güncelleyiciler olmadan derlenen sürümlerde yeni sürümler Ayarlar → Hakkında bölümünde gösterilir.

## Özellikler

- **Plak rafı gibi bir kitaplık**: albümler kitap sırtları gibi rafta dizilir, ada veya çıkış tarihine göre sıralanır; parçalar eklendikleri aya göre gruplanır, sanatçılar ise baloncuklar hâlinde gösterilir.
- **3D Coverflow**: sürükleyerek, kaydırarak veya ok tuşlarıyla albüm, çalma listesi, parça ve sanatçılar arasında gezinin ve çalmak için tıklayın. Kitaplık sekmeleri satırının sağ ucundan açılır.
- **Kapaktan gelen renkler**: albüm ve Şimdi Çalınan sayfaları arka planını kapağın baskın renginden alır; 6 vurgu renginden birini seçin (Leylak, Gökyüzü, Nane, Güneş, Gül, Alev).
- **Şimdi Çalınan**: çevirileriyle birlikte şarkı sözleri, çalma sırası, benzer parçalar ve parça yorumları, hepsi tek sayfada.
- **Çalma**: kesintisiz çalma, ReplayGain ses normalleştirmesi, hazır ayarlı 10 bant ekolayzır ve kademeli kapanmalı uyku zamanlayıcısı.
- **Yerel müzik**: müzik klasörlerinizi tarar — ilerleme gösterimi ve iptal seçeneğiyle — ve etiketleri, gömülü kapakları ve `.lrc` sözlerini okur; FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE ve daha fazlasını destekler.
- **Birden çok müzik kaynağı**: yerel müzik ve arama ya da kitaplık sağlayan eklentiler ayrı birer müzik kaynağıdır; sol alt köşedeki avatarı tıklayarak veya sağ tıklayarak geçiş yapın. Ana Sayfa, Keşfet, Ara, albümler, sanatçılar ve çalma listeleri geçerli kaynaktan gelir.
- **Sistem entegrasyonu**: macOS Denetim Merkezi'nde, kilit ekranında ve Dynamic Island mini çalarında medya denetimleri ve Şimdi Çalınan; Windows'ta görev çubuğu küçük resim düğmeleri ve tepsi simgesiyle sistem medya denetimleri; Linux'ta MPRIS; sistem proxy'sini izler.
- **Klavye kontrolü**: sık kullanılan eylemlerin, yazı yazarken tetiklenmeyen kısayolları vardır.

### Ekran görüntüleri

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Kitaplık" width="100%" /><br /><sub>Kitaplık: plak rafındaki albümler, altında çıkış tarihi zaman çizelgesi</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Albüm" width="100%" /><br /><sub>Albüm: arka plan kapağın baskın rengini izler</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Şimdi Çalınan" width="100%" /><br /><sub>Şimdi Çalınan: şarkı sözleri ve çevirileri</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Yorumlar" width="100%" /><br /><sub>Şimdi Çalınan: parça yorumları</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Ana Sayfa" width="100%" /><br /><sub>Ana Sayfa: geçerli müzik kaynağı tarafından sağlanır</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Ara" width="100%" /><br /><sub>Ara</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Çalma listesi" width="100%" /><br /><sub>Çalma listesi</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Sanatçı" width="100%" /><br /><sub>Sanatçı</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Ayarlar" width="100%" /><br /><sub>Ayarlar: 6 vurgu rengi</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Eklentiler" width="100%" /><br /><sub>Ayarlar: eklentiler</sub></td>
  </tr>
</table>

### YesPlayMusic’in yaratıcısının diğer projeleri

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Sevdiğiniz müzikleri iPhone ve iPad’de biriktirin, kişiselleştirin ve çalın">
    </picture>
  </a>
</p>

## Eklenti kurma

**Resmî eklentiler**

| Eklenti | Şunun için |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Emby sunucuları |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Jellyfin sunucuları |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Plex sunucuları |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache ve diğer Subsonic uyumlu sunucular |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | WebDAV sunucuları: NAS, Nextcloud, OpenList / AList ve daha fazlası |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Kendi API anahtarınızla Last.fm'e scrobble etme |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | ListenBrainz ve uyumlu sunuculara scrobble etme |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Discord profilinizde ne dinlediğinizi gösterme |

**Üçüncü taraf eklentiler**: GitHub'da [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) konusunu arayın. Bir eklenti yayımladığınızda lütfen bu konuyu deponuza ekleyin.

**Kurulum**: Ayarlar → Eklentiler → Eklenti Kur. Resmî eklentiler tek tıklamayla kurulur; üçüncü taraf eklentiler için bir GitHub deposu, Release veya .zip bağlantısı yapıştırın ya da yerel bir klasörden kurun. Eklenti bir müzik kaynağı sağlıyorsa sol alt köşedeki avatarı tıklayarak veya sağ tıklayarak ona geçin.

**Güvenlik**: eklenti kurmak, başkasının kodunu bilgisayarınızda çalıştırmak demektir; bu yüzden yalnızca güvendiğiniz eklentileri kurun. Uygulamanın eklentilere uyguladığı kısıtlamalar [SECURITY.md](../../SECURITY.md) dosyasında açıklanmıştır; başlıcaları şunlardır:

- her eklenti kendi QuickJS kum havuzunda çalışır, dosya okuyamaz veya yazamaz, süreç başlatamaz; bellek ve süre sınırları vardır;
- yalnızca `permissions.network` içinde bildirilen web sitelerine erişebilir;
- yalnızca `permissions.ipc` içinde bildirilen yerel uygulama kanallarına bağlanabilir;
- bilgisayarınızda bir program çalıştırmak (`yt-dlp` gibi) bildirim dosyasında belirtilmeli ve Ayarlar'da sizin tarafınızdan ayrıca izin verilmelidir.

## Eklenti geliştirme

Bir eklenti, bir `plugin.json` artı bir JavaScript modülüdür; dışa aktarılan işlevler hangi özellikleri sağlıyorsa uygulama onları gösterir.

Eklentiler kendi Ana Sayfa ve Keşfet sayfalarını düzenler: uygulama, eklentilerin serbestçe birleştirebileceği çeşitli yerleşik bileşenlere (özel mod kartları, yatay kart rafları, sayfalı parça ızgaraları, listeler, kart ızgaraları) sahiptir. Farklı türde bir bileşene ihtiyacınız varsa lütfen [bir sorun açın](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Tam API için [eklenti geliştirme kılavuzuna](../plugins.md) bakın.

## Yapay zekâ asistanları (MCP)

Uygulama, Claude ve Cursor gibi yapay zekâ aracılarının sizin için şarkı aramasına, müzik çalmasına, sırayı ve çalma listelerini yönetmesine olanak tanıyan yerleşik bir MCP sunucusuna sahiptir. Ayarlar → MCP bölümünden açın. Varsayılan olarak yalnızca `127.0.0.1:18888` adresini dinler; belirteç kimlik doğrulamasını ve salt okunur modu etkinleştirebilirsiniz.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Yalnızca stdio destekleyen istemciler bu depodaki `bin/ypm_mcp_bridge.dart` köprüsünü kullanabilir; ayarlar sayfası yapılandırmayı sizin için kopyalayabilir.

## Kaynaktan derleme

Flutter 3.50.1 veya üzeri gereklidir (Dart 3.14; paketlenmiş QuickJS'i derlemek için Build Hooks kullanır).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # veya windows / linux
flutter test
```

Platform başına ek gereksinimler:

- **macOS**: Xcode ve CocoaPods. Belirli bir mimari için paket derlemek üzere [Releasing](../releasing.md#build-packages-locally) bölümüne bakın.
- **Windows**: «C++ ile masaüstü geliştirme» iş yüküyle Visual Studio 2022
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

Linux arm64'te Flutter'ı [CI'ın yaptığı gibi](../../.github/workflows/ci.yml) Git etiketinden kurun.

## Geri bildirim

- Sorunları ve önerileri [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose) bölümünde bildirin.
- Güvenlik sorunlarını gizli olarak bildirin; bkz. [SECURITY.md](../../SECURITY.md).

## Lisans

[GPL-3.0](../../LICENSE). Üçüncü taraf bileşenler ve lisansları [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) dosyasında listelenir; sürüm geçmişi için [CHANGELOG.md](../../CHANGELOG.md) dosyasına bakın (Çince).
