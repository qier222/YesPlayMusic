import type zh from './zh';

const it: typeof zh = {
  htmlLang: 'it',
  title: 'YesPlayMusic — Tutta la tua musica, in un player raffinato.',
  description: 'YesPlayMusic è un player musicale desktop open source e multipiattaforma per macOS, Windows e Linux. Progettato con un\'interfaccia pulita e curata nei minimi dettagli, riunisce la tua libreria locale e le sorgenti basate su plugin in un unico posto, senza distrazioni. Che tu stia ascoltando la tua collezione personale o estendendo l\'app con i plugin, YesPlayMusic lascia tutta la scena alla tua musica.',
  nav: { download: 'Scarica' },
  hero: {
    title: ['Tutta la tua musica,', 'in un player raffinato.'],
    titlePunct: '',
    subtitle: ['Un player musicale desktop open source', 'per macOS, Windows e Linux — con supporto ai plugin.'],
    download: 'Scarica gratis',
    local: 'Musica locale',
    morePlugins: 'Altri plugin',
    slides: ['Libreria', 'Home', 'In riproduzione', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FUNZIONALITÀ',
    title: 'Bello da vedere. Piacevole da usare.',
    coverflow: { title: 'Coverflow', body: 'Trascina, scorri o usa i tasti freccia per sfogliare album, playlist, brani e artisti. Un clic per riprodurre.' },
    native: { title: 'App nativa', body: 'Riscritta da zero in Flutter e compilata nativamente per ogni piattaforma, non una pagina web impacchettata.', builtWith: 'Built with' },
    shelf: { title: 'Scaffale dei dischi', body: 'I tuoi album allineati come coste su uno scaffale, ordinati per data di uscita.' },
    local: { title: 'Musica locale', body: 'Scansiona le cartelle, legge tag e copertine incorporate.' },
    media: { title: 'Tasti multimediali e controlli', body: 'Metti in pausa o cambia brano da qualsiasi schermata senza tornare alla finestra.', chips: ['Tasti multimediali', 'Cuffie', 'Schermata di blocco'] },
    ai: {
      title: 'Fai controllare il player al tuo assistente AI',
      body: 'Un server MCP integrato permette al tuo agente AI di cercare brani, riprodurre musica e gestire coda e playlist.',
      hint: 'Attivalo in Impostazioni → MCP',
      ask: 'Metti qualcosa di rilassante per programmare',
      reply: 'Riproduco "Focus Puro", con altri 11 brani in coda.',
      playlist: 'Focus Puro',
      playing: 'In riproduzione',
    },
    open: { title: 'Gratuito e open source', body: 'Licenza GPL-3.0. Tutto il codice è su GitHub.' },
  },
  plugins: {
    label: 'PLUGIN',
    title: 'Collega la tua libreria',
    body: 'Il player non include alcun servizio di streaming. Ogni plugin aggiunge una sorgente musicale che alimenta Home, Ricerca, album e playlist.',
    official: 'Plugin ufficiali',
    browse: {
      label: 'PER CHI ASCOLTA',
      title: 'Scopri i plugin',
      body: 'I plugin ufficiali si installano con un clic nell’app. I plugin della community sono su GitHub con il topic yesplaymusic-plugin.',
      steps: ['Apri Impostazioni → Plugin → Installa plugin', 'Incolla un link a un repository GitHub, Release o .zip', 'Selezionalo sotto Sorgente musicale nella stessa schermata'],
      cta: 'Esplora su GitHub',
    },
    develop: {
      label: 'PER CHI SVILUPPA',
      title: 'Crea il tuo plugin',
      body: 'Un plugin è solo un plugin.json e un modulo JavaScript. Esporta le funzioni e le funzionalità compaiono nell’app.',
      cta: 'Leggi la guida ai plugin',
    },
    safety: [
      ['Esecuzione isolata', 'Ogni plugin gira in una sandbox: non può accedere ai tuoi file né avviare programmi liberamente.'],
      ['Solo i siti dichiarati', 'Un plugin può contattare solo i siti indicati nel proprio manifest.'],
      ['Programmi locali su tua autorizzazione', 'Se un plugin deve avviare un programma locale, deve dichiararlo e tu devi autorizzarlo nelle Impostazioni.'],
    ],
  },
  more: {
    label: 'ALTRI PROGETTI',
    title: 'Ho realizzato anche questi',
    products: [
      { name: 'Nome prodotto', body: 'Una riga su cosa fa e a chi è rivolto', href: '#' },
      { name: 'Nome prodotto', body: 'Una riga su cosa fa e a chi è rivolto', href: '#' },
      { name: 'Nome prodotto', body: 'Una riga su cosa fa e a chi è rivolto', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'Scegli la tua piattaforma',
    installVia: 'Oppure installa con {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'L’installer non è firmato digitalmente; se SmartScreen mostra un avviso, clicca su “Ulteriori informazioni → Esegui comunque”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Richiede libmpv2. Installalo con il gestore di pacchetti della tua distribuzione, ad esempio:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Nelle distribuzioni più vecchie il pacchetto si chiama libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open source con licenza GPL-3.0', links: ['GitHub', 'Guida ai plugin', 'Changelog', 'Feedback'] },
};
export default it;
