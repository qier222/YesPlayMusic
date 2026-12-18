<div align="center">

# YesPlayMusic

**Вся ваша музыка в одном выверенном плеере.**

Настольный музыкальный плеер с открытым исходным кодом для macOS, Windows и Linux — с поддержкой плагинов.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | Русский | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Скачать](#скачать) · [Возможности](#возможности) · [Скриншоты](#скриншоты) · [Установка плагинов](#установка-плагинов) · [Разработка плагинов](#разработка-плагинов) · [ИИ-ассистенты (MCP)](#ии-ассистенты-mcp) · [Сборка из исходного кода](#сборка-из-исходного-кода)

</div>

## Что это такое

YesPlayMusic — кроссплатформенный настольный музыкальный плеер с открытым исходным кодом для macOS, Windows и Linux. Благодаря лаконичному и тщательно проработанному интерфейсу он объединяет вашу локальную медиатеку и источники на базе плагинов в одном месте — без лишнего шума. Слушаете ли вы личную коллекцию или расширяете возможности плеера плагинами, в центре внимания остаётся только музыка.

Приложение полностью переписано на Flutter (старая версия на Electron находится в [ветке `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), и в нём **нет встроенных онлайн-музыкальных сервисов**: локальная музыка играет сразу после установки, а онлайн-каталоги, плейлисты, тексты песен, комментарии и прочее поступают от плагинов. Плагины работают в изолированной песочнице, встроенной в приложение; в их манифестах объявлено, к каким сайтам, локальным каналам приложений и программам у них есть доступ.

## Скачать

Скачайте пакет для вашей системы со страницы [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Система | Файл | Примечания |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Для компьютеров с чипами серии M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Отдельная сборка для Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` или `-portable.zip` | Установщик не имеет цифровой подписи; при предупреждении SmartScreen нажмите «Подробнее → Выполнить в любом случае» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` или `-linux-arm64.tar.gz` | Требуется libmpv: `sudo apt install libmpv2` (`libmpv1` в более старых дистрибутивах). Для `host.webSignIn` в плагинах также нужен `libwebkit2gtk-4.1-0`; без него приложение работает, но веб-вход недоступен. |

Официальные сборки для macOS и Windows обновляются через Sparkle и WinSparkle соответственно. В Linux и в собственных сборках без этих механизмов обновления о новых версиях сообщается в разделе Настройки → О программе.

## Возможности

- **Медиатека как полка с пластинками**: альбомы стоят на полке, словно книжные корешки, — по названию или дате выхода; треки группируются по месяцу добавления, а исполнители показаны пузырьками.
- **3D Coverflow**: листайте альбомы, плейлисты, треки и исполнителей перетаскиванием, прокруткой или стрелками на клавиатуре и нажмите, чтобы включить воспроизведение. Открывается в правом конце панели вкладок медиатеки.
- **Цвета из обложек**: фон страниц альбома и текущего воспроизведения подстраивается под доминирующий цвет обложки; на выбор 6 акцентных цветов (Сирень, Небо, Мята, Солнце, Роза, Пламя).
- **Сейчас играет**: тексты песен с переводами, очередь воспроизведения, похожие треки и комментарии — всё на одной странице.
- **Воспроизведение**: воспроизведение без пауз, нормализация громкости ReplayGain, 10-полосный эквалайзер с пресетами и таймер сна с плавным затуханием.
- **Локальная музыка**: сканирует ваши музыкальные папки — с показом прогресса и возможностью отмены — и читает теги, встроенные обложки и тексты `.lrc`; поддерживает FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE и другие форматы.
- **Несколько источников музыки**: локальная музыка и плагины, предоставляющие поиск или медиатеку, — это отдельные источники музыки; нажмите на аватар в левом нижнем углу или щёлкните по нему правой кнопкой, чтобы переключиться. Главная, Обзор, Поиск, альбомы, исполнители и плейлисты поступают из текущего источника.
- **Интеграция с системой**: элементы управления воспроизведением и «Сейчас играет» в Пункте управления macOS, на экране блокировки и в мини-плеере Dynamic Island; системные элементы управления Windows с кнопками на миниатюре панели задач и значком в трее; MPRIS в Linux; следует системному прокси.
- **Управление с клавиатуры**: у частых действий есть горячие клавиши, которые не срабатывают во время ввода текста.

### Скриншоты

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Медиатека" width="100%" /><br /><sub>Медиатека: альбомы на полке для пластинок, ниже — шкала дат выхода</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>3D Coverflow</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Альбом" width="100%" /><br /><sub>Альбом: фон подстраивается под доминирующий цвет обложки</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Сейчас играет" width="100%" /><br /><sub>Сейчас играет: тексты песен и переводы</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Комментарии" width="100%" /><br /><sub>Сейчас играет: комментарии к треку</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Главная" width="100%" /><br /><sub>Главная: контент из текущего источника музыки</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Поиск" width="100%" /><br /><sub>Поиск</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Плейлист" width="100%" /><br /><sub>Плейлист</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Исполнитель" width="100%" /><br /><sub>Исполнитель</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Настройки" width="100%" /><br /><sub>Настройки: 6 акцентных цветов</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Плагины" width="100%" /><br /><sub>Настройки: плагины</sub></td>
  </tr>
</table>

### Другие проекты автора YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Собирайте, оформляйте по своему вкусу и слушайте любимую музыку на iPhone и iPad">
    </picture>
  </a>
</p>

## Установка плагинов

**Официальные плагины**

| Плагин | Для |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Серверов Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Серверов Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Серверов Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache и других серверов, совместимых с Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Серверов WebDAV: NAS, Nextcloud, OpenList / AList и других |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Скробблинга в Last.fm с вашим собственным ключом API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Скробблинга в ListenBrainz и совместимые серверы |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Показа в профиле Discord того, что вы слушаете |

**Сторонние плагины**: поищите на GitHub тему [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Публикуя плагин, добавьте эту тему в свой репозиторий.

**Как установить**: Настройки → Плагины → Установить плагин. Официальные плагины устанавливаются в один клик; для сторонних вставьте ссылку на репозиторий GitHub, релиз или архив .zip либо установите из локальной папки. Если плагин предоставляет источник музыки, нажмите на аватар в левом нижнем углу или щёлкните правой кнопкой, чтобы переключиться на него.

**Безопасность**: установка плагина означает запуск чужого кода на вашем компьютере, поэтому устанавливайте только те плагины, которым доверяете. Ограничения, которые приложение накладывает на плагины, описаны в [SECURITY.md](../../SECURITY.md); основные из них:

- каждый плагин работает в собственной песочнице QuickJS, не может напрямую читать или записывать файлы и запускать процессы и ограничен по памяти и времени;
- он может обращаться только к сайтам, объявленным в `permissions.network`;
- он может подключаться только к локальным каналам приложений, объявленным в `permissions.ipc`;
- запуск программ на вашем компьютере (например, `yt-dlp`) должен быть объявлен в манифесте и отдельно разрешён вами в настройках.

## Разработка плагинов

Плагин — это `plugin.json` плюс модуль JavaScript; приложение показывает те возможности, которые предоставляют экспортируемые функции.

Страницы «Главная» и «Обзор» плагины компонуют сами: в приложение встроено несколько компонентов (карточки специальных режимов, горизонтальные полки карточек, постраничные сетки треков, чарты, сетки карточек), которые можно свободно сочетать. Если вам нужен компонент другого вида, [создайте задачу](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Полный API описан в [руководстве по разработке плагинов](../plugins.md).

## ИИ-ассистенты (MCP)

В приложение встроен MCP-сервер, который позволяет ИИ-агентам вроде Claude и Cursor искать песни, включать музыку и управлять очередью и плейлистами за вас. Включите его в Настройки → MCP. По умолчанию он принимает подключения только на `127.0.0.1:18888`; можно включить аутентификацию по токену и режим «только чтение».

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Клиенты, поддерживающие только stdio, могут использовать мост `bin/ypm_mcp_bridge.dart` из этого репозитория; на странице настроек конфигурацию можно скопировать одним нажатием.

## Сборка из исходного кода

Требуется Flutter 3.50.1 или новее (Dart 3.14, который использует Build Hooks для компиляции встроенного QuickJS).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # или windows / linux
flutter test
```

Дополнительные требования для каждой платформы:

- **macOS**: Xcode и CocoaPods. Сборка пакета под конкретную архитектуру описана в [Releasing](../releasing.md#build-packages-locally).
- **Windows**: Visual Studio 2022 с рабочей нагрузкой «Разработка классических приложений на C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

В Linux arm64 устанавливайте Flutter из его тега в Git, [как это делает CI](../../.github/workflows/ci.yml).

## Обратная связь

- О проблемах и предложениях сообщайте в [задачах](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- О проблемах безопасности сообщайте конфиденциально; см. [SECURITY.md](../../SECURITY.md).

## Лицензия

[GPL-3.0](../../LICENSE). Сторонние компоненты и их лицензии перечислены в [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); история версий — в [CHANGELOG.md](../../CHANGELOG.md) (на китайском языке).
