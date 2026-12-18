<div align="center">

# YesPlayMusic

**Toda a sua música, em um player refinado.**

Um player de música para desktop de código aberto para macOS, Windows e Linux — com suporte a plugins.

[![Release](https://img.shields.io/github/v/release/qier222/YesPlayMusic?style=flat-square&color=D6B0FA)](https://github.com/qier222/YesPlayMusic/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/qier222/YesPlayMusic/ci.yml?branch=main&style=flat-square&label=CI)](https://github.com/qier222/YesPlayMusic/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0-8FE3C0?style=flat-square)](../../LICENSE)

[English](../../README.md) | [简体中文](../../README.zh-CN.md) | [繁體中文](README.zh-Hant.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Français](README.fr.md) | [Deutsch](README.de.md) | [Español](README.es.md) | [Русский](README.ru.md) | Português | [Bahasa Indonesia](README.id.md) | [Italiano](README.it.md) | [Türkçe](README.tr.md) | [Tiếng Việt](README.vi.md) | [ไทย](README.th.md) | [Polski](README.pl.md) | [Nederlands](README.nl.md)

[Baixar](#baixar) · [Recursos](#recursos) · [Capturas de tela](#capturas-de-tela) · [Instalando plugins](#instalando-plugins) · [Desenvolvendo plugins](#desenvolvendo-plugins) · [Assistentes de IA (MCP)](#assistentes-de-ia-mcp) · [Compilando a partir do código-fonte](#compilando-a-partir-do-código-fonte)

</div>

## O que é isto

YesPlayMusic é um player de música para desktop multiplataforma e de código aberto para macOS, Windows e Linux. Projetado com uma interface limpa e cuidadosamente lapidada, ele reúne sua biblioteca local e fontes baseadas em plugins em um só lugar — sem excessos. Seja ouvindo suas coleções pessoais ou expandindo sua experiência com plugins, o YesPlayMusic mantém o foco na sua música.

Reescrito do zero em Flutter (a versão antiga em Electron está no [branch `1.x`](https://github.com/qier222/YesPlayMusic/tree/1.x)), ele **não traz nenhum serviço de música online embutido**: reproduz música local logo de início, e catálogos online, playlists, letras, comentários e afins vêm todos de plugins. Os plugins rodam em uma sandbox integrada ao aplicativo; seus manifestos declaram a quais sites, canais locais de aplicativos e programas eles podem acessar.

## Baixar

Baixe o pacote para o seu sistema na página de [Releases](https://github.com/qier222/YesPlayMusic/releases/latest):

| Sistema | Arquivo | Observações |
| --- | --- | --- |
| macOS 12+ (Apple Silicon) | `YesPlayMusic-<version>-macos.dmg` | Para chips da série M |
| macOS 12+ (Intel) | `YesPlayMusic-<version>-macos-x64.dmg` | Versão separada para Intel |
| Windows 10/11 x64 | `-windows-x64-setup.exe` ou `-portable.zip` | O instalador não é assinado digitalmente; se o SmartScreen alertar, clique em «Mais informações → Executar mesmo assim» |
| Linux x64 / arm64 | `-linux-x64.tar.gz` ou `-linux-arm64.tar.gz` | Requer libmpv: `sudo apt install libmpv2` (`libmpv1` em distribuições mais antigas). O `host.webSignIn` dos plugins também precisa de `libwebkit2gtk-4.1-0`; o aplicativo funciona sem ele, mas o login pela web fica indisponível. |

As versões oficiais para macOS e Windows são atualizadas com Sparkle e WinSparkle respectivamente. No Linux e em compilações próprias sem esses mecanismos, novas versões são exibidas em Configurações → Sobre.

## Recursos

- **Uma biblioteca como uma estante de discos**: os álbuns ficam na estante como lombadas de livros, ordenados por título ou data de lançamento; as músicas são agrupadas pelo mês em que foram adicionadas e os artistas aparecem como bolhas.
- **Coverflow 3D**: folheie álbuns, playlists, músicas e artistas arrastando, rolando ou usando as setas do teclado, e clique para reproduzir. Abra-o na extremidade direita da barra de abas da biblioteca.
- **Cores extraídas das capas**: as páginas de álbum e de reprodução tomam o fundo da cor dominante da capa; escolha entre 6 cores de destaque (Lilás, Céu, Menta, Sol, Rosa, Chama).
- **Tocando agora**: letras com traduções, a fila de reprodução, músicas parecidas e comentários sobre as músicas, tudo em uma única página.
- **Reprodução**: reprodução sem intervalos, normalização de volume ReplayGain, equalizador de 10 bandas com predefinições e temporizador de sono com fade-out.
- **Música local**: analisa suas pastas de música — com progresso e opção de cancelar — e lê tags, capas incorporadas e letras `.lrc`; suporta FLAC, MP3, M4A, WAV, AIFF, OGG, OPUS, APE e mais.
- **Várias fontes de música**: a música local e os plugins que oferecem busca ou biblioteca são fontes de música independentes; clique ou clique com o botão direito no avatar no canto inferior esquerdo para alternar. Início, Explorar, Buscar, álbuns, artistas e playlists vêm da fonte atual.
- **Integração com o sistema**: controles de mídia e reprodução atual na Central de Controle do macOS, na tela de bloqueio e no minirreprodutor da Dynamic Island; controles de mídia do sistema no Windows com botões na miniatura da barra de tarefas e ícone na bandeja; MPRIS no Linux; segue o proxy do sistema.
- **Controle por teclado**: as ações comuns têm atalhos, que não são acionados enquanto você digita.

### Capturas de tela

<table>
  <tr>
    <td colspan="2" align="center"><img src="../screenshots/en/library_bcb62.webp" alt="Biblioteca" width="100%" /><br /><sub>Biblioteca: álbuns em uma estante de discos, com uma linha do tempo de lançamentos abaixo</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/coverflow_1d44c.webp" alt="Coverflow" width="100%" /><br /><sub>Coverflow 3D</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/album_e416f.webp" alt="Álbum" width="100%" /><br /><sub>Álbum: o fundo acompanha a cor dominante da capa</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/now-playing_5f60c.webp" alt="Tocando agora" width="100%" /><br /><sub>Tocando agora: letras e traduções</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/comments_d4007.webp" alt="Comentários" width="100%" /><br /><sub>Tocando agora: comentários sobre a música</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/home_1ae93.webp" alt="Início" width="100%" /><br /><sub>Início: fornecido pela fonte de música atual</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/search_85da5.webp" alt="Buscar" width="100%" /><br /><sub>Buscar</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/playlist_9b24c.webp" alt="Playlist" width="100%" /><br /><sub>Playlist</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/artist_b34af.webp" alt="Artista" width="100%" /><br /><sub>Artista</sub></td>
  </tr>
  <tr>
    <td width="50%" align="center"><img src="../screenshots/en/settings-general_93a1e.webp" alt="Configurações" width="100%" /><br /><sub>Configurações: 6 cores de destaque</sub></td>
    <td width="50%" align="center"><img src="../screenshots/en/settings-plugins_db41c.webp" alt="Plugins" width="100%" /><br /><sub>Configurações: plugins</sub></td>
  </tr>
</table>

### Outros projetos do criador do YesPlayMusic

<p>
  <a href="https://apps.apple.com/app/id6826772133">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="../images/profile-rewind-dark.png">
      <img src="../images/profile-rewind-light.png" width="100%" alt="Rewind — Colecione, personalize e reproduza suas músicas favoritas no iPhone e no iPad">
    </picture>
  </a>
</p>

## Instalando plugins

**Plugins oficiais**

| Plugin | Para |
| --- | --- |
| [Emby](https://github.com/qier222/ypm-plugin-emby) | Servidores Emby |
| [Jellyfin](https://github.com/qier222/ypm-plugin-jellyfin) | Servidores Jellyfin |
| [Plex](https://github.com/qier222/ypm-plugin-plex) | Servidores Plex |
| [Subsonic](https://github.com/qier222/ypm-plugin-subsonic) | Navidrome, Gonic, Airsonic, Ampache e outros servidores compatíveis com Subsonic |
| [WebDAV](https://github.com/qier222/ypm-plugin-webdav) | Servidores WebDAV: um NAS, Nextcloud, OpenList / AList e mais |
| [Last.fm](https://github.com/qier222/ypm-plugin-lastfm) | Scrobbling para o Last.fm com sua própria chave de API |
| [ListenBrainz](https://github.com/qier222/ypm-plugin-listenbrainz) | Scrobbling para o ListenBrainz e servidores compatíveis |
| [Discord](https://github.com/qier222/ypm-plugin-discord) | Mostrar no seu perfil do Discord o que você está ouvindo |

**Plugins de terceiros**: pesquise no GitHub o tópico [`yesplaymusic-plugin`](https://github.com/topics/yesplaymusic-plugin). Adicione este tópico ao seu repositório ao publicar um plugin.

**Como instalar**: Configurações → Plugins → Instalar plugin. Os plugins oficiais instalam com um clique; para os de terceiros, cole um link de repositório do GitHub, de Release ou de arquivo .zip, ou instale a partir de uma pasta local. Se o plugin fornecer uma fonte de música, clique ou clique com o botão direito no avatar no canto inferior esquerdo para alternar para ela.

**Segurança**: instalar um plugin significa executar o código de outra pessoa no seu computador, portanto instale apenas plugins em que confie. As restrições que o aplicativo impõe aos plugins estão descritas em [SECURITY.md](../../SECURITY.md); as principais são:

- cada plugin roda em sua própria sandbox QuickJS, não pode ler nem gravar arquivos nem iniciar processos diretamente, e tem limites de memória e tempo;
- só pode acessar os sites declarados em `permissions.network`;
- só pode se conectar aos canais locais de aplicativos declarados em `permissions.ipc`;
- executar um programa no seu computador (como o `yt-dlp`) precisa ser declarado no manifesto e autorizado separadamente por você nas configurações.

## Desenvolvendo plugins

Um plugin é um `plugin.json` mais um módulo JavaScript; o aplicativo exibe os recursos que as funções exportadas fornecem.

Os plugins organizam suas próprias páginas de Início e Explorar: o aplicativo tem vários componentes integrados (cartões de modo especial, estantes horizontais de cartões, grades de músicas paginadas, paradas, grades de cartões) que os plugins podem combinar livremente. Se você precisar de outro tipo de componente, [abra uma issue](https://github.com/qier222/YesPlayMusic/issues/new/choose).

Consulte o [guia de desenvolvimento de plugins](../plugins.md) para a API completa.

## Assistentes de IA (MCP)

O aplicativo tem um servidor MCP integrado que permite a agentes de IA como Claude e Cursor buscar músicas, reproduzir música e gerenciar a fila e as playlists para você. Ative-o em Configurações → MCP. Por padrão, ele escuta apenas em `127.0.0.1:18888`, e você pode ativar a autenticação por token e o modo somente leitura.

```json
{
  "mcpServers": {
    "yesplaymusic": { "url": "http://127.0.0.1:18888/mcp" }
  }
}
```

Clientes que só suportam stdio podem usar a ponte `bin/ypm_mcp_bridge.dart` deste repositório; a página de configurações pode copiar a configuração para você.

## Compilando a partir do código-fonte

Requer Flutter 3.50.1 ou superior (Dart 3.14, que usa Build Hooks para compilar o QuickJS embutido).

```sh
git clone https://github.com/qier222/YesPlayMusic.git
cd YesPlayMusic
flutter pub get
flutter run -d macos      # ou windows / linux
flutter test
```

Requisitos adicionais por plataforma:

- **macOS**: Xcode e CocoaPods. Consulte [Releasing](../releasing.md#build-packages-locally) para compilar um pacote para uma arquitetura específica.
- **Windows**: Visual Studio 2022 com a carga de trabalho «Desenvolvimento para desktop com C++»
- **Linux**: `sudo apt install clang cmake ninja-build pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev liblzma-dev libmpv-dev`

No Linux arm64, instale o Flutter a partir de sua tag no Git, [como faz a CI](../../.github/workflows/ci.yml).

## Comentários

- Relate problemas e sugestões nas [issues](https://github.com/qier222/YesPlayMusic/issues/new/choose).
- Relate problemas de segurança de forma privada; consulte [SECURITY.md](../../SECURITY.md).

## Licença

[GPL-3.0](../../LICENSE). Os componentes de terceiros e suas licenças estão listados em [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md); consulte [CHANGELOG.md](../../CHANGELOG.md) para o histórico de versões (em chinês).
