<div align="center">

# YesPlayMusic

**Toda tu música, en un reproductor refinado.**

Un reproductor de música de escritorio de código abierto para macOS, Windows y Linux, con soporte para plugins.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | Español | [Русский](README.ru.md) | [Português](README.pt.md) | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Descargar](#descargar) · [Funciones](#funciones) · [Capturas de pantalla](#capturas-de-pantalla) · [Instalar plugins](#instalar-plugins) · [Desarrollar plugins](#desarrollar-plugins) · [Asistentes de IA (MCP)](#asistentes-de-ia-mcp) · [Compilar desde el código fuente](#compilar-desde-el-código-fuente)

</div>

## Qué es esto

YesPlayMusic es un reproductor de música de escritorio multiplataforma y de código abierto para macOS, Windows y Linux. Diseñado con una interfaz limpia y cuidada, reúne tu biblioteca local y fuentes impulsadas por plugins en un solo lugar, sin distracciones. Tanto si escuchas tu colección personal como si amplías tu configuración con plugins, YesPlayMusic mantiene el protagonismo en tu música.

Reescrito desde cero en Flutter (la antigua versión de Electron está en la [rama `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), **no incluye ningún servicio de música en línea**: reproduce música local nada más instalarlo, y los catálogos en línea, listas de reproducción, letras, comentarios y demás provienen de plugins. Los plugins se ejecutan en un entorno aislado integrado en la aplicación; sus manifiestos declaran a qué sitios web, canales locales de aplicaciones y programas pueden acceder.

## Descargar

Descarga el paquete para tu sistema desde [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Sistema | Archivo | Notas |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Para chips de la serie M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Versión independiente para Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` o `-portable.zip` | El instalador no está firmado digitalmente; si SmartScreen avisa, haz clic en «Más información → Ejecutar de todas formas» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` o `-linux-arm64.tar.gz` | Requiere libmpv: `sudo apt install libmpv2` (`libmpv1` en distribuciones más antiguas). El `host.webSignIn` de los plugins también necesita `libwebkit2gtk-4.1-0`; la aplicación funciona sin él, pero el inicio de sesión web no está disponible. |

Las versiones oficiales de macOS y Windows se actualizan con Sparkle y WinSparkle respectivamente. En Linux y en las compilaciones propias sin estos actualizadores, las nuevas versiones se muestran en Ajustes → Acerca de.

## Funciones

- **Una biblioteca como estantería de discos**: los álbumes se alinean en una estantería como lomos de libros, ordenados por título o fecha de lanzamiento; las canciones se agrupan por el mes en que se añadieron y los artistas se muestran como burbujas.
- **Coverflow 3D**: hojea álbumes, listas de reproducción, canciones y artistas arrastrando, desplazándote o con las flechas del teclado, y haz clic para reproducir. Ábrelo en el extremo derecho de la fila de pestañas de la biblioteca.
- **Colores tomados de las carátulas**: las páginas de álbum y de reproducción toman su fondo del color dominante de la carátula; elige entre 6 colores de acento (Lila, Cielo, Menta, Sol, Rosa, Llama).
- **Reproduciendo ahora**: letras con traducciones, la cola de reproducción, canciones similares y comentarios de las canciones, todo en una sola página.
- **Reproducción**: reproducción sin pausas, normalización de volumen ReplayGain, ecualizador de 10 bandas con preajustes y temporizador de apagado con fundido.
- **Música local**: analiza tus carpetas de música —con progreso y opción de cancelar— y lee etiquetas, carátulas incrustadas y letras `.lrc`; admite FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE y más.
- **Múltiples fuentes de música**: la música local y los plugins que ofrecen búsqueda o biblioteca son fuentes de música independientes; haz clic o clic derecho en el avatar de la esquina inferior izquierda para cambiar. Inicio, Explorar, Buscar, los álbumes, los artistas y las listas provienen de la fuente actual.
- **Integración con el sistema**: controles multimedia y reproducción actual en el Centro de control de macOS, la pantalla de bloqueo y el minirreproductor de Dynamic Island; controles multimedia del sistema en Windows con botones en la miniatura de la barra de tareas e icono en la bandeja; MPRIS en Linux; sigue el proxy del sistema.
- **Control por teclado**: las acciones habituales tienen atajos, que no se activan mientras escribes.

### Capturas de pantalla

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Biblioteca" width="100%" /><br /><sub>Biblioteca: álbumes en una estantería de discos, con una cronología de lanzamientos debajo</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Álbum" width="100%" /><br /><sub>Álbum: el fondo sigue el color dominante de la carátula</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Reproduciendo ahora" width="100%" /><br /><sub>Reproduciendo ahora: letras y traducciones</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Comentarios" width="100%" /><br /><sub>Reproduciendo ahora: comentarios de la canción</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Inicio" width="100%" /><br /><sub>Inicio: proporcionado por la fuente de música actual</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Buscar" width="100%" /><br /><sub>Buscar</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Lista de reproducción" width="100%" /><br /><sub>Lista de reproducción</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artista" width="100%" /><br /><sub>Artista</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Ajustes" width="100%" /><br /><sub>Ajustes: 6 colores de acento</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugins" width="100%" /><br /><sub>Ajustes: plugins</sub></td>
  </tr>
</table>

### Otros proyectos del creador de YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Colecciona, personaliza y reproduce tu música favorita en el iPhone y el iPad">
    </picture>
  </a>
</p>

## Instalar plugins

**Plugins oficiales**

| Plugin | Para |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Servidores Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Servidores Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Servidores Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache y otros servidores compatibles con Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Servidores WebDAV: un NAS, Nextcloud, OpenList / AList y más |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling a Last.fm con tu propia clave de API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling a ListenBrainz y servidores compatibles |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Mostrar lo que estás escuchando en tu perfil de Discord |

**Plugins de terceros**: busca en GitHub el tema [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Añade este tema a tu repositorio cuando publiques un plugin.

**Cómo instalar**: Ajustes → Plugins → Instalar plugin. Los plugins oficiales se instalan con un clic; para los de terceros, pega un enlace de repositorio de GitHub, de Release o de archivo .zip, o instala desde una carpeta local. Si el plugin proporciona una fuente de música, haz clic o clic derecho en el avatar de la esquina inferior izquierda para cambiar a ella.

**Seguridad**: instalar un plugin significa ejecutar código de otra persona en tu ordenador, así que instala solo plugins en los que confíes. Las restricciones que la aplicación impone a los plugins se describen en [SECURITY.md](../../SECURITY.md); las principales son:

- cada plugin se ejecuta en su propio entorno aislado de QuickJS, no puede leer ni escribir archivos ni iniciar procesos directamente, y tiene límites de memoria y tiempo;
- solo puede acceder a los sitios web declarados en `permissions.network`;
- solo puede conectarse a los canales locales de aplicaciones declarados en `permissions.ipc`;
- ejecutar un programa en tu ordenador (como `yt-dlp`) debe declararse en el manifiesto y ser autorizado por ti por separado en los ajustes.

## Desarrollar plugins

Un plugin es un `plugin.json` más un módulo de JavaScript; la aplicación muestra las funciones que proporcionan las funciones exportadas.

Los plugins organizan sus propias páginas de Inicio y Explorar: la aplicación tiene varios componentes integrados (tarjetas de modo especial, estanterías horizontales de tarjetas, cuadrículas de canciones paginadas, listas de éxitos, cuadrículas de tarjetas) que los plugins pueden combinar libremente. Si necesitas otro tipo de componente, [abre una incidencia](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Consulta la [guía de desarrollo de plugins](../plugins.md) para ver la API completa.

## Asistentes de IA (MCP)

La aplicación incluye un servidor MCP que permite a agentes de IA como Claude y Cursor buscar canciones, reproducir música y gestionar la cola y las listas de reproducción por ti. Actívalo en Ajustes → MCP. Por defecto solo escucha en `127.0.0.1:18888`, y puedes activar la autenticación por token y el modo de solo lectura.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Los clientes que solo admiten stdio pueden usar el puente `bin/ypm_mcp_bridge.dart` de este repositorio; la página de ajustes puede copiar la configuración por ti.

## Compilar desde el código fuente

Requiere Flutter 3.50.1 o posterior (Dart 3.14, que usa Build Hooks para compilar el QuickJS integrado).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # o windows / linux
flutter test
```

Requisitos adicionales por plataforma:

- **macOS**: Xcode y CocoaPods. Consulta [Releasing](../releasing.md#build-packages-locally) para compilar un paquete para una arquitectura concreta.
- **Windows**: Visual Studio 2022 con la carga de trabajo «Desarrollo para el escritorio con C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

En Linux arm64, instala Flutter desde su etiqueta de Git [como hace la CI](../../.github/workflows/ci.yml).

## Comentarios

- Informa de problemas y sugerencias en [Issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Informa de los problemas de seguridad de forma privada; consulta [SECURITY.md](../../SECURITY.md).

## Licencia

[GPL-3.0](../../LICENSE). Los componentes de terceros y sus licencias se enumeran en [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); consulta [CHANGELOG.md](../../CHANGELOG.md) para el historial de versiones (en chino).
