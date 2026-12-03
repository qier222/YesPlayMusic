import type zh from './zh';

const de: typeof zh = {
  htmlLang: 'de',
  title: 'YesPlayMusic — Deine ganze Musik, in einem ausgereiften Player.',
  description: 'YesPlayMusic ist ein plattformübergreifender Open-Source-Desktop-Musikplayer für macOS, Windows und Linux. Mit seiner klaren, sorgfältig gestalteten Oberfläche vereint er deine lokale Mediathek und pluginbasierte Musikquellen an einem Ort — ganz ohne Ballast. Ob du deine eigene Sammlung hörst oder dein Setup mit Plugins erweiterst: Bei YesPlayMusic steht immer deine Musik im Mittelpunkt.',
  nav: { download: 'Herunterladen' },
  hero: {
    title: ['Deine ganze Musik,', 'in einem ausgereiften Player.'],
    titlePunct: '',
    subtitle: ['Ein Open-Source-Desktop-Musikplayer', 'für macOS, Windows und Linux — mit Plugin-Unterstützung.'],
    download: 'Kostenlos herunterladen',
    local: 'Lokale Musik',
    morePlugins: 'Weitere Plugins',
    slides: ['Mediathek', 'Startseite', 'Aktuelle Wiedergabe', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FUNKTIONEN',
    title: 'Sieht gut aus. Funktioniert noch besser.',
    coverflow: { title: 'Coverflow', body: 'Ziehe, scrolle oder blättere mit den Pfeiltasten durch Alben, Playlists und Künstler. Ein Klick genügt zum Abspielen.' },
    native: { title: 'Wirklich nativ', body: 'Mit Flutter von Grund auf neu gebaut und für jede Plattform nativ kompiliert. Keine Webseite im Wrapper.', builtWith: 'Built with' },
    shelf: { title: 'Plattenregal', body: 'Deine Alben, aufgereiht wie Schallplatten im Regal, sortiert nach Erscheinungsdatum.' },
    local: { title: 'Lokale Musik', body: 'Durchsucht deine Ordner und liest Tags und eingebettete Cover.' },
    media: { title: 'Systemsteuerung', body: 'Play, Pause und Titelwechsel, ohne zum Fenster zurückzukehren.', chips: ['Medientasten', 'Kopfhörer', 'Sperrbildschirm'] },
    ai: {
      title: 'Deine KI am Steuer des Players',
      body: 'Ein eingebauter MCP-Server lässt deinen KI-Agenten Songs suchen, abspielen sowie Warteschlange und Playlists verwalten.',
      hint: 'Aktiviere ihn unter Einstellungen → MCP',
      ask: 'Spiel was Ruhiges zum Programmieren',
      reply: '„Pure Focus“ läuft, 11 weitere Songs sind in der Warteschlange.',
      playlist: 'Pure Focus',
      playing: 'Aktuelle Wiedergabe',
    },
    open: { title: 'Kostenlos und Open Source', body: 'GPL-3.0-lizenziert. Jede Zeile liegt auf GitHub.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'Schließ deine eigene Bibliothek an',
    body: 'Der Player kommt ohne eingebauten Streaming-Dienst. Jedes Plugin fügt eine neue Musikquelle hinzu, und diese Quelle versorgt Startseite, Suche, Alben und Playlists.',
    official: 'Offizielle Plugins',
    browse: {
      label: 'FÜR HÖRER',
      title: 'Plugins finden',
      body: 'Offizielle Plugins installierst du mit einem Klick in der App. Community-Plugins findest du auf GitHub unter dem Topic yesplaymusic-plugin.',
      steps: ['Einstellungen → Plugins → Plugin installieren öffnen', 'Link zu einem GitHub-Repo, Release oder .zip einfügen', 'Im selben Bildschirm unter „Musikquelle“ auswählen'],
      cta: 'Auf GitHub stöbern',
    },
    develop: {
      label: 'FÜR ENTWICKLER',
      title: 'Bau dein eigenes',
      body: 'Ein Plugin ist nur eine plugin.json und ein JavaScript-Modul. Exportiere eine Funktion, und die Funktion erscheint in der App.',
      cta: 'Plugin-Anleitung lesen',
    },
    safety: [
      ['Isolierte Ausführung', 'Jedes Plugin läuft für sich. Es kann nicht in deinen Dateien schnüffeln oder Programme starten.'],
      ['Nur die aufgeführten Seiten', 'Ein Plugin erreicht nur die Websites, die in seinem Manifest stehen.'],
      ['Lokale Programme nur mit deiner Zustimmung', 'Will ein Plugin ein Programm auf deinem Rechner starten, muss es das deklarieren – und du musst es in den Einstellungen erlauben.'],
    ],
  },
  more: {
    label: 'MEHR VON MIR',
    title: 'Mehr von mir',
    products: [
      { name: 'Produktname', body: 'Ein Satz dazu, was es tut und für wen es ist', href: '#' },
      { name: 'Produktname', body: 'Ein Satz dazu, was es tut und für wen es ist', href: '#' },
      { name: 'Produktname', body: 'Ein Satz dazu, was es tut und für wen es ist', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'Wähle deine Plattform',
    installVia: 'Oder über {tool} installieren',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 oder neuer', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'Der Installer ist nicht signiert; wenn SmartScreen warnt, klicke auf „Weitere Informationen → Trotzdem ausführen“.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Benötigt libmpv. Installiere es mit dem Paketmanager deiner Distribution, z. B.:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Bei älteren Distributionen heißt das Paket libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open Source unter GPL-3.0', links: ['GitHub', 'Plugin-Anleitung', 'Changelog', 'Feedback'] },
};
export default de;
