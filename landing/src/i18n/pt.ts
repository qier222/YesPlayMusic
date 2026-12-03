import type zh from './zh';

const pt: typeof zh = {
  htmlLang: 'pt-BR',
  title: 'YesPlayMusic — Toda a sua música, em um player refinado.',
  description: 'YesPlayMusic é um player de música para desktop multiplataforma e de código aberto para macOS, Windows e Linux. Projetado com uma interface limpa e cuidadosamente lapidada, ele reúne sua biblioteca local e fontes baseadas em plugins em um só lugar — sem excessos. Seja ouvindo suas coleções pessoais ou expandindo sua experiência com plugins, o YesPlayMusic mantém o foco na sua música.',
  nav: { download: 'Baixar' },
  hero: {
    title: ['Toda a sua música,', 'em um player refinado.'],
    titlePunct: '',
    subtitle: ['Um player de música para desktop de código aberto', 'para macOS, Windows e Linux — com suporte a plugins.'],
    download: 'Baixar grátis',
    local: 'Músicas locais',
    morePlugins: 'Mais plugins',
    slides: ['Biblioteca', 'Início', 'Tocando agora', 'Álbum', 'Coverflow'],
  },
  features: {
    label: 'RECURSOS',
    title: 'Bonito por fora. Completo por dentro.',
    coverflow: { title: 'Coverflow', body: 'Arraste, role ou use as setas para navegar por álbuns, playlists, músicas e artistas. Clique para tocar.' },
    native: { title: 'App nativo', body: 'Reescrito do zero em Flutter. Um aplicativo nativo para cada sistema, não uma página web embalada.', builtWith: 'Built with' },
    shelf: { title: 'Estante de discos', body: 'Seus álbuns alinhados como lombadas em uma estante, ordenados por lançamento.' },
    local: { title: 'Músicas locais', body: 'Escaneia suas pastas, lê tags e capas incorporadas automaticamente.' },
    media: { title: 'Teclas de mídia e controles', body: 'Pause, avance e controle a reprodução sem precisar voltar à janela.', chips: ['Teclas de mídia', 'Fones de ouvido', 'Tela de bloqueio'] },
    ai: {
      title: 'Deixe seu assistente de IA comandar o player',
      body: 'Com MCP Server integrado, seu agente de IA pode buscar músicas, tocar faixas e gerenciar sua fila e playlists.',
      hint: 'Ative em Configurações → MCP',
      ask: 'Coloca algo tranquilo para programar',
      reply: 'Tocando "Foco Puro", com mais 11 faixas na fila.',
      playlist: 'Foco Puro',
      playing: 'Tocando agora',
    },
    open: { title: 'Grátis e código aberto', body: 'Licença GPL-3.0. Todo o código está no GitHub.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'Conecte sua própria biblioteca',
    body: 'O player não vem com nenhum serviço de streaming embutido. Cada plugin adiciona uma nova fonte de música que alimenta Início, Busca, álbuns e playlists.',
    official: 'Plugins oficiais',
    browse: {
      label: 'PARA OUVINTES',
      title: 'Explorar plugins',
      body: 'Plugins oficiais podem ser instalados com um clique no app. Plugins da comunidade estão no GitHub com o tópico yesplaymusic-plugin.',
      steps: ['Abra Configurações → Plugins → Instalar plugin', 'Cole o link de um repositório GitHub, Release ou .zip', 'Selecione-o em Fonte de música na mesma tela'],
      cta: 'Explorar no GitHub',
    },
    develop: {
      label: 'PARA DESENVOLVEDORES',
      title: 'Crie o seu plugin',
      body: 'Um plugin é apenas um plugin.json e um módulo JavaScript. Exporte as funções desejadas e os recursos aparecem no app.',
      cta: 'Ler guia de plugins',
    },
    safety: [
      ['Execução isolada', 'Cada plugin roda em sandbox: não acessa seus arquivos nem executa programas por conta própria.'],
      ['Apenas sites declarados', 'Um plugin só pode se conectar aos endereços listados no seu manifesto.'],
      ['Programas locais com sua autorização', 'Se um plugin precisar executar um programa local, ele deve declarar isso e você precisa autorizar nas Configurações.'],
    ],
  },
  more: {
    label: 'MAIS PROJETOS',
    title: 'Outros projetos meus',
    products: [
      { name: 'Nome do produto', body: 'Uma frase explicando o que ele faz e para quem é', href: '#' },
      { name: 'Nome do produto', body: 'Uma frase explicando o que ele faz e para quem é', href: '#' },
      { name: 'Nome do produto', body: 'Uma frase explicando o que ele faz e para quem é', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'Escolha sua plataforma',
    installVia: 'Ou instale via {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'O instalador não possui assinatura digital; se o SmartScreen avisar, clique em “Mais informações → Executar mesmo assim”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Requer libmpv2. Instale com o gerenciador de pacotes da sua distribuição, por exemplo:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Em distribuições mais antigas, o pacote se chama libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Código aberto sob licença GPL-3.0', links: ['GitHub', 'Guia de plugins', 'Changelog', 'Feedback'] },
};
export default pt;
