import type zh from './zh';

const nl: typeof zh = {
  htmlLang: 'nl',
  title: 'YesPlayMusic — Al je muziek, in één verfijnde speler.',
  description: 'YesPlayMusic is een open-source, platformonafhankelijke desktop-muziekspeler voor macOS, Windows en Linux. Ontworpen met een rustige, zorgvuldig afgewerkte interface brengt de app je lokale bibliotheek en bronnen via plug-ins samen op één plek — zonder overbodige drukte. Of je nu je eigen collectie afspeelt of je set-up uitbreidt met plug-ins, YesPlayMusic houdt de aandacht bij je muziek.',
  nav: { download: 'Downloaden' },
  hero: {
    title: ['Al je muziek,', 'in één verfijnde speler.'],
    titlePunct: '',
    subtitle: ['Een open-source desktop-muziekspeler', 'voor macOS, Windows en Linux — met ondersteuning voor plug-ins.'],
    download: 'Gratis downloaden',
    local: 'Lokale muziek',
    morePlugins: 'Meer plug-ins',
    slides: ['Bibliotheek', 'Home', 'Nu aan het spelen', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FUNCTIES',
    title: 'Ziet er geweldig uit. Werkt nog beter.',
    coverflow: { title: 'Coverflow', body: 'Sleep, scroll of gebruik de pijltjestoetsen om door albums, afspeellijsten, nummers en artiesten te bladeren. Klik om af te spelen.' },
    native: { title: 'Echt native', body: 'Vanaf nul herbouwd met Flutter en native gecompileerd voor elk platform, geen webpagina in een omhulsel.', builtWith: 'Built with' },
    shelf: { title: 'Platenkast-bibliotheek', body: 'Je albums netjes op een rij zoals platenruggen in een kast, gesorteerd op uitgavedatum.' },
    local: { title: 'Lokale muziek', body: 'Scant mappen en leest tags en ingesloten albumhoezen direct uit.' },
    media: { title: 'Mediatoetsen en bediening', body: 'Pauzeer en skip vanaf elke plek zonder terug te schakelen naar het venster.', chips: ['Mediatoetsen', 'Koptelefoon', 'Vergrendelscherm'] },
    ai: {
      title: 'Laat je AI-assistent de speler bedienen',
      body: 'Een ingebouwde MCP-server laat je AI-agent nummers zoeken, muziek afspelen en je wachtrij en afspeellijsten beheren.',
      hint: 'Schakel in via Instellingen → MCP',
      ask: 'Zet iets rustigs op om bij te programmeren',
      reply: 'Speelt "Pure Focus" af, met nog 11 nummers in de wachtrij.',
      playlist: 'Pure Focus',
      playing: 'Nu aan het spelen',
    },
    open: { title: 'Gratis en open source', body: 'GPL-3.0-licentie. Alle broncode staat op GitHub.' },
  },
  plugins: {
    label: 'PLUG-INS',
    title: 'Koppel je eigen bibliotheek',
    body: 'De speler bevat geen ingebouwde streamingdienst. Elke plug-in voegt een nieuwe muziekbron toe voor Home, Zoeken, albums en afspeellijsten.',
    official: 'Officiële plug-ins',
    browse: {
      label: 'VOOR LUISTERAARS',
      title: 'Plug-ins ontdekken',
      body: 'Officiële plug-ins installeer je met één klik in de app. Community-plug-ins staan op GitHub onder het onderwerp yesplaymusic-plugin.',
      steps: ['Open Instellingen → Plug-ins → Plug-in installeren', 'Plak een GitHub-repository-, Release- of .zip-link', 'Kies de plug-in onder Muziekbron op hetzelfde scherm'],
      cta: 'Bladeren op GitHub',
    },
    develop: {
      label: 'VOOR ONTWIKKELAARS',
      title: 'Bouw je eigen plug-in',
      body: 'Een plug-in bestaat alleen uit een plugin.json en een JavaScript-module. Exporteer een functie en de mogelijkheid verschijnt direct in de app.',
      cta: 'Lees de plug-ingids',
    },
    safety: [
      ['Geïsoleerd uitgevoerd', 'Elke plug-in draait in zijn eigen sandbox: geen toegang tot je bestanden en kan geen programma’s starten.'],
      ['Alleen opgegeven sites', 'Een plug-in mag alleen verbinding maken met websites die in het manifest staan vermeld.'],
      ['Toestemming voor lokale apps', 'Wil een plug-in een lokaal programma starten, dan moet dat in het manifest staan en moet jij het toestaan in Instellingen.'],
    ],
  },
  more: {
    label: 'MEER VAN MIJ',
    title: 'Meer projecten van mij',
    products: [
      { name: 'Productnaam', body: 'Eén zin over wat het doet en voor wie het is', href: '#' },
      { name: 'Productnaam', body: 'Eén zin over wat het doet en voor wie het is', href: '#' },
      { name: 'Productnaam', body: 'Eén zin over wat het doet en voor wie het is', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOADEN',
    title: 'Kies je platform',
    installVia: 'Of installeer via {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'De installer is niet digitaal ondertekend; als SmartScreen waarschuwt, klik dan op “Meer informatie → Toch uitvoeren”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Vereist libmpv2. Installeer het met de pakketbeheerder van je distributie, bijv.:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Op oudere distributies heet het pakket libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open source onder GPL-3.0', links: ['GitHub', 'Plug-ingids', 'Changelog', 'Feedback'] },
};
export default nl;
