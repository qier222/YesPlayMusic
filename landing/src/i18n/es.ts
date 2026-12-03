import type zh from './zh';

const es: typeof zh = {
  htmlLang: 'es',
  title: 'YesPlayMusic — Toda tu música, en un reproductor refinado.',
  description: 'YesPlayMusic es un reproductor de música de escritorio multiplataforma y de código abierto para macOS, Windows y Linux. Diseñado con una interfaz limpia y cuidada, reúne tu biblioteca local y fuentes impulsadas por plugins en un solo lugar, sin distracciones. Tanto si escuchas tu colección personal como si amplías tu configuración con plugins, YesPlayMusic mantiene el protagonismo en tu música.',
  nav: { download: 'Descargar' },
  hero: {
    title: ['Toda tu música,', 'en un reproductor refinado.'],
    titlePunct: '',
    subtitle: ['Un reproductor de música de escritorio de código abierto', 'para macOS, Windows y Linux, con soporte para plugins.'],
    download: 'Descargar gratis',
    local: 'Música local',
    morePlugins: 'Más plugins',
    slides: ['Biblioteca', 'Inicio', 'Reproduciendo', 'Álbum', 'Coverflow'],
  },
  features: {
    label: 'CARACTERÍSTICAS',
    title: 'Bonito por fuera. Mejor por dentro.',
    coverflow: { title: 'Coverflow', body: 'Arrastra, desplázate o usa las flechas para recorrer tus álbumes, playlists y artistas. Haz clic para reproducir.' },
    native: { title: 'Nativo de verdad', body: 'Reescrito desde cero con Flutter y compilado de forma nativa para cada plataforma. No es una web empaquetada.', builtWith: 'Built with' },
    shelf: { title: 'Estantería de discos', body: 'Tus álbumes, alineados como vinilos en un estante, ordenados por fecha de publicación.' },
    local: { title: 'Música local', body: 'Analiza tus carpetas y lee etiquetas y carátulas incrustadas.' },
    media: { title: 'Controles del sistema', body: 'Reproduce, pausa y cambia de canción sin volver a la ventana.', chips: ['Teclas multimedia', 'Auriculares', 'Pantalla de bloqueo'] },
    ai: {
      title: 'Tu IA al mando del reproductor',
      body: 'Un servidor MCP integrado permite a tu agente de IA buscar canciones, reproducirlas y gestionar la cola y las playlists.',
      hint: 'Actívalo en Ajustes → MCP',
      ask: 'Pon algo tranquilo para programar',
      reply: 'Reproduciendo «Pure Focus», con 11 canciones más en cola.',
      playlist: 'Pure Focus',
      playing: 'Reproduciendo',
    },
    open: { title: 'Gratis y de código abierto', body: 'Licencia GPL-3.0. Todo el código está en GitHub.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'Conecta tu propia biblioteca',
    body: 'El reproductor no incluye ningún servicio de streaming. Cada plugin añade una nueva fuente de música que alimenta el Inicio, la búsqueda, los álbumes y las playlists.',
    official: 'Plugins oficiales',
    browse: {
      label: 'PARA OYENTES',
      title: 'Encuentra plugins',
      body: 'Los plugins oficiales se instalan con un clic dentro de la app. Los de la comunidad se publican en GitHub bajo el topic yesplaymusic-plugin.',
      steps: ['Abre Ajustes → Plugins → Instalar plugin', 'Pega el enlace de un repositorio de GitHub, un release o un archivo .zip', 'Selecciónalo en «Fuente de música» en la misma pantalla'],
      cta: 'Explorar en GitHub',
    },
    develop: {
      label: 'PARA DESARROLLADORES',
      title: 'Crea el tuyo',
      body: 'Un plugin es solo un plugin.json y un módulo de JavaScript. Exporta una función y la función aparece en la app.',
      cta: 'Leer la guía de plugins',
    },
    safety: [
      ['Ejecución aislada', 'Cada plugin funciona por su cuenta. No puede curiosear en tus archivos ni lanzar programas.'],
      ['Solo los sitios que declara', 'Un plugin solo puede conectarse a los sitios web nombrados en su manifiesto.'],
      ['Tú apruebas los programas locales', 'Si un plugin quiere ejecutar un programa en tu ordenador, debe declararlo, y tú tienes que permitirlo en Ajustes.'],
    ],
  },
  more: {
    label: 'MÁS COSAS MÍAS',
    title: 'Más cosas que he hecho',
    products: [
      { name: 'Nombre del producto', body: 'Una línea sobre lo que hace y para quién es', href: '#' },
      { name: 'Nombre del producto', body: 'Una línea sobre lo que hace y para quién es', href: '#' },
      { name: 'Nombre del producto', body: 'Una línea sobre lo que hace y para quién es', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'Elige tu plataforma',
    installVia: 'O instala con {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 o superior', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'El instalador no tiene firma de código; si SmartScreen te avisa, haz clic en «Más información → Ejecutar de todas formas».', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Necesita libmpv. Instálalo con el gestor de paquetes de tu distribución, por ejemplo:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'En distribuciones más antiguas el paquete se llama libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Código abierto bajo licencia GPL-3.0', links: ['GitHub', 'Guía de plugins', 'Registro de cambios', 'Comentarios'] },
};
export default es;
