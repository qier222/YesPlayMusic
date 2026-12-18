<div align="center">

# YesPlayMusic

**ทุกเพลงของคุณ ในเครื่องเล่นที่ประณีตหนึ่งเดียว**

เครื่องเล่นเพลงเดสก์ท็อปแบบโอเพนซอร์สสำหรับ macOS, Windows และ Linux พร้อมรองรับปลั๊กอิน

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | ไทย | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[ดาวน์โหลด](#ดาวน์โหลด) · [คุณสมบัติ](#คุณสมบัติ) · [ภาพหน้าจอ](#ภาพหน้าจอ) · [การติดตั้งปลั๊กอิน](#การติดตั้งปลั๊กอิน) · [การพัฒนาปลั๊กอิน](#การพัฒนาปลั๊กอิน) · [ผู้ช่วย AI (MCP)](#ผู้ช่วย-ai-mcp) · [การสร้างจากซอร์สโค้ด](#การสร้างจากซอร์สโค้ด)

</div>

## นี่คืออะไร

YesPlayMusic คือเครื่องเล่นเพลงเดสก์ท็อปแบบโอเพนซอร์สและข้ามแพลตฟอร์มสำหรับ macOS, Windows และ Linux ออกแบบด้วยอินเทอร์เฟซที่สะอาดตาและพิถีพิถัน รวบรวมคลังเพลงในเครื่องและแหล่งเพลงจากปลั๊กอินไว้ในที่เดียวอย่างไม่รกตา ไม่ว่าคุณจะฟังคอลเลกชันส่วนตัวหรือต่อยอดความสามารถด้วยปลั๊กอิน YesPlayMusic จะช่วยให้คุณโฟกัสอยู่กับเสียงเพลงได้อย่างเต็มที่

แอปนี้เขียนขึ้นใหม่ทั้งหมดด้วย Flutter (เวอร์ชัน Electron เก่าอยู่ที่[สาขา `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)) และ**ไม่ได้มาพร้อมบริการเพลงออนไลน์ใด ๆ** เลย: เพลงในเครื่องเล่นได้ทันทีหลังติดตั้ง ส่วนแค็ตตาล็อกออนไลน์ เพลย์ลิสต์ เนื้อเพลง ความคิดเห็น และอื่น ๆ ล้วนมาจากปลั๊กอิน ปลั๊กอินทำงานในแซนด์บ็อกซ์ที่ฝังอยู่ในแอป และต้องประกาศในรายการ (manifest) ว่าสามารถเข้าถึงเว็บไซต์ ช่องทางแอปภายในเครื่อง และโปรแกรมใดได้บ้าง

## ดาวน์โหลด

ดาวน์โหลดแพ็กเกจสำหรับระบบของคุณจาก [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| ระบบ | ไฟล์ | หมายเหตุ |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | สำหรับชิปซีรีส์ M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | เวอร์ชัน Intel แยกต่างหาก |
| Windows 10/11 x64 | `-windows-x64-setup.exe` หรือ `-portable.zip` | ตัวติดตั้งไม่มีลายเซ็นโค้ด หาก SmartScreen เตือน ให้คลิก «More info → Run anyway» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` หรือ `-linux-arm64.tar.gz` | ต้องมี libmpv: `sudo apt install libmpv2` (`libmpv1` สำหรับดิสทริบิวชันเก่ากว่า) ส่วน `host.webSignIn` ของปลั๊กอินต้องใช้ `libwebkit2gtk-4.1-0` ด้วย หากไม่มี แอปยังทำงานได้แต่จะเข้าสู่ระบบผ่านเว็บไม่ได้ |

เวอร์ชันอย่างเป็นทางการสำหรับ macOS และ Windows อัปเดตผ่าน Sparkle และ WinSparkle ตามลำดับ สำหรับ Linux และการสร้างเองที่ไม่มีตัวอัปเดตเหล่านี้ เวอร์ชันใหม่จะแสดงใน การตั้งค่า → เกี่ยวกับ

## คุณสมบัติ

- **คลังเพลงเหมือนชั้นวางแผ่นเสียง**: อัลบั้มตั้งเรียงบนชั้นเหมือนสันหนังสือ จัดเรียงตามชื่อหรือวันวางจำหน่าย เพลงถูกจัดกลุ่มตามเดือนที่เพิ่มเข้ามา และศิลปินแสดงเป็นฟองกลม ๆ
- **3D Coverflow**: พลิกดูอัลบั้ม เพลย์ลิสต์ เพลง และศิลปินด้วยการลาก เลื่อน หรือใช้ปุ่มลูกศร แล้วคลิกเพื่อเล่น เปิดได้ที่ปลายขวาสุดของแถวแท็บคลังเพลง
- **สีจากภาพปก**: หน้าอัลบั้มและหน้ากำลังเล่นใช้สีพื้นหลังตามสีเด่นของภาพปก เลือกสีเน้นได้ 6 สี (ม่วงไลแลค ฟ้าสกาย เขียวมินต์ เหลืองตะวัน ชมพูกุหลาบ ส้มเปลวไฟ)
- **กำลังเล่น**: เนื้อเพลงพร้อมคำแปล คิวเพลง เพลงที่คล้ายกัน และความคิดเห็นของเพลง ทั้งหมดอยู่ในหน้าเดียว
- **การเล่น**: เล่นแบบไร้ช่องว่าง การปรับระดับเสียง ReplayGain อีควอไลเซอร์ 10 ย่านพร้อมพรีเซ็ต และตัวตั้งเวลาหลับพร้อมเฟดเอาต์
- **เพลงในเครื่อง**: สแกนโฟลเดอร์เพลงของคุณ — แสดงความคืบหน้าและยกเลิกได้ — พร้อมอ่านแท็ก ภาพปกที่ฝัง และเนื้อเพลง `.lrc` รองรับ FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE และอื่น ๆ
- **หลายแหล่งเพลง**: เพลงในเครื่องและปลั๊กอินที่ให้บริการค้นหาหรือคลังเพลงถือเป็นแหล่งเพลงแยกกัน คลิกหรือคลิกขวาที่รูปโปรไฟล์มุมซ้ายล่างเพื่อสลับ หน้าหลัก สำรวจ ค้นหา อัลบั้ม ศิลปิน และเพลย์ลิสต์ล้วนมาจากแหล่งเพลงปัจจุบัน
- **การทำงานร่วมกับระบบ**: ตัวควบคุมสื่อและกำลังเล่นใน Control Center หน้าจอล็อก และมินิเพลเยอร์ Dynamic Island ของ macOS ตัวควบคุมสื่อของระบบ Windows พร้อมปุ่มบนภาพย่อทาสก์บาร์และไอคอนถาดระบบ รวมถึง MPRIS บน Linux และทำตามพร็อกซีของระบบ
- **ควบคุมด้วยแป้นพิมพ์**: การกระทำที่ใช้บ่อยมีแป้นพิมพ์ลัด ซึ่งจะไม่ทำงานขณะคุณกำลังพิมพ์

### ภาพหน้าจอ

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="คลังเพลง" width="100%" /><br /><sub>คลังเพลง: อัลบั้มบนชั้นวางแผ่นเสียง พร้อมไทม์ไลน์วันวางจำหน่ายด้านล่าง</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="อัลบั้ม" width="100%" /><br /><sub>อัลบั้ม: พื้นหลังเปลี่ยนตามสีเด่นของภาพปก</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="กำลังเล่น" width="100%" /><br /><sub>กำลังเล่น: เนื้อเพลงและคำแปล</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="ความคิดเห็น" width="100%" /><br /><sub>กำลังเล่น: ความคิดเห็นของเพลง</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="หน้าหลัก" width="100%" /><br /><sub>หน้าหลัก: มาจากแหล่งเพลงปัจจุบัน</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="ค้นหา" width="100%" /><br /><sub>ค้นหา</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="เพลย์ลิสต์" width="100%" /><br /><sub>เพลย์ลิสต์</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="ศิลปิน" width="100%" /><br /><sub>ศิลปิน</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="การตั้งค่า" width="100%" /><br /><sub>การตั้งค่า: สีเน้น 6 สี</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="ปลั๊กอิน" width="100%" /><br /><sub>การตั้งค่า: ปลั๊กอิน</sub></td>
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

## การติดตั้งปลั๊กอิน

**ปลั๊กอินอย่างเป็นทางการ**

| ปลั๊กอิน | สำหรับ |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | เซิร์ฟเวอร์ Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | เซิร์ฟเวอร์ Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | เซิร์ฟเวอร์ Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache และเซิร์ฟเวอร์อื่นที่เข้ากันได้กับ Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | เซิร์ฟเวอร์ WebDAV: NAS, Nextcloud, OpenList / AList และอื่น ๆ |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | ส่งข้อมูลการฟัง (scrobble) ไปยัง Last.fm ด้วยคีย์ API ของคุณเอง |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | ส่งข้อมูลการฟัง (scrobble) ไปยัง ListenBrainz และเซิร์ฟเวอร์ที่เข้ากันได้ |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | แสดงเพลงที่คุณกำลังฟังบนโปรไฟล์ Discord |

**ปลั๊กอินจากบุคคลที่สาม**: ค้นหาหัวข้อ [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin) บน GitHub และเมื่อเผยแพร่ปลั๊กอิน โปรดเพิ่มหัวข้อนี้ให้ที่เก็บของคุณด้วย

**วิธีติดตั้ง**: การตั้งค่า → ปลั๊กอิน → ติดตั้งปลั๊กอิน ปลั๊กอินอย่างเป็นทางการติดตั้งได้ในคลิกเดียว สำหรับปลั๊กอินจากบุคคลที่สาม ให้วางลิงก์ที่เก็บ GitHub ลิงก์ Release หรือไฟล์ .zip หรือติดตั้งจากโฟลเดอร์ในเครื่อง หากปลั๊กอินมีแหล่งเพลงให้ คลิกหรือคลิกขวาที่รูปโปรไฟล์มุมซ้ายล่างเพื่อสลับไปใช้

**ความปลอดภัย**: การติดตั้งปลั๊กอินเท่ากับการรันโค้ดของผู้อื่นบนคอมพิวเตอร์ของคุณ จึงควรติดตั้งเฉพาะปลั๊กอินที่เชื่อถือได้เท่านั้น ข้อจำกัดที่แอปกำหนดกับปลั๊กอินอธิบายไว้ใน [SECURITY.md](../../SECURITY.md) โดยหลัก ๆ ได้แก่:

- ปลั๊กอินแต่ละตัวทำงานในแซนด์บ็อกซ์ QuickJS ของตนเอง ไม่สามารถอ่านหรือเขียนไฟล์หรือเริ่มกระบวนการได้โดยตรง และมีขีดจำกัดหน่วยความจำและเวลา
- เข้าถึงได้เฉพาะเว็บไซต์ที่ประกาศไว้ใน `permissions.network`
- เชื่อมต่อได้เฉพาะช่องทางแอปภายในเครื่องที่ประกาศไว้ใน `permissions.ipc`
- การเรียกใช้โปรแกรมในคอมพิวเตอร์ของคุณ (เช่น `yt-dlp`) ต้องประกาศไว้ในรายการ (manifest) และต้องได้รับอนุญาตแยกต่างหากจากคุณในการตั้งค่า

## การพัฒนาปลั๊กอิน

ปลั๊กอินหนึ่งตัวคือไฟล์ `plugin.json` บวกกับโมดูล JavaScript แอปจะแสดงคุณสมบัติตามฟังก์ชันที่ส่งออกมา

ปลั๊กอินจัดวางหน้าหลักและหน้าสำรวจของตนเอง: แอปมีคอมโพเนนต์ในตัวหลายแบบ (การ์ดโหมดพิเศษ ชั้นการ์ดแนวนอน ตารางเพลงแบบแบ่งหน้า ชาร์ต ตารางการ์ด) ให้ปลั๊กอินผสมผสานได้อย่างอิสระ หากต้องการคอมโพเนนต์ประเภทอื่น โปรด[เปิดประเด็น (issue)](https://github.com/qier222/YesPlayMusic/issues/new/choose)

ดู[คู่มือการพัฒนาปลั๊กอิน](../plugins.md)สำหรับ API ฉบับสมบูรณ์

## ผู้ช่วย AI (MCP)

แอปมีเซิร์ฟเวอร์ MCP ในตัว ทำให้เอเจนต์ AI เช่น Claude และ Cursor ค้นหาเพลง เล่นเพลง และจัดการคิวเพลงกับเพลย์ลิสต์แทนคุณได้ เปิดใช้งานใน การตั้งค่า → MCP โดยค่าเริ่มต้นรับการเชื่อมต่อเฉพาะที่ `127.0.0.1:18888` และคุณสามารถเปิดการยืนยันตัวตนด้วยโทเคนและโหมดอ่านอย่างเดียวได้

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

ไคลเอนต์ที่รองรับเฉพาะ stdio สามารถใช้สะพานเชื่อม `bin/ypm_mcp_bridge.dart` ในที่เก็บนี้ได้ และหน้าการตั้งค่าสามารถคัดลอกการกำหนดค่าให้คุณได้

## การสร้างจากซอร์สโค้ด

ต้องใช้ Flutter 3.50.1 ขึ้นไป (Dart 3.14 ซึ่งใช้ Build Hooks ในการคอมไพล์ QuickJS ที่รวมมาด้วย)

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # หรือ windows / linux
flutter test
```

ข้อกำหนดเพิ่มเติมตามแพลตฟอร์ม:

- **macOS**: Xcode และ CocoaPods ดู [Releasing](../releasing.md#build-packages-locally) สำหรับการสร้างแพ็กเกจสำหรับสถาปัตยกรรมเฉพาะ
- **Windows**: Visual Studio 2022 พร้อมเวิร์กโหลด «Desktop development with C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

บน Linux arm64 ให้ติดตั้ง Flutter จากแท็ก Git [ตามที่ CI ทำ](../../.github/workflows/ci.yml)

## ข้อเสนอแนะ

- รายงานปัญหาและข้อเสนอแนะได้ที่ [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose)
- รายงานปัญหาด้านความปลอดภัยแบบส่วนตัว ดู [SECURITY.md](../../SECURITY.md)

## สัญญาอนุญาต

[GPL-3.0](../../LICENSE) ส่วนประกอบของบุคคลที่สามและสัญญาอนุญาตของพวกเขาอยู่ใน [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) ดู [CHANGELOG.md](../../CHANGELOG.md) สำหรับประวัติเวอร์ชัน (เป็นภาษาจีน)
