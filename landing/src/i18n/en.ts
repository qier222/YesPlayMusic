import type zh from './zh';

const en: typeof zh = {
  htmlLang: 'en',
  title: 'YesPlayMusic — All your music, in one refined player.',
  description: 'YesPlayMusic is an open-source, cross-platform desktop music player for macOS, Windows, and Linux. Designed with a clean, carefully crafted interface, it brings your local library and plugin-powered sources together in one place — without the clutter. Whether you\'re playing personal collections or extending your setup with plugins, YesPlayMusic keeps the focus on your music.',
  nav: { download: 'Download' },
  hero: {
    title: ['All your music,', 'in one refined player.'],
    titlePunct: '',
    subtitle: ['An open-source desktop music player', 'for macOS, Windows, and Linux — with plugin support.'],
    download: 'Download for free',
    local: 'Local files',
    morePlugins: 'More plugins',
    slides: ['Library', 'Home', 'Now Playing', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FEATURES',
    title: 'Looks great. Works even better.',
    coverflow: { title: 'Coverflow', body: 'Drag, scroll or arrow-key through your albums, playlists and artists. Click one to play.' },
    native: { title: 'Truly native', body: 'Built from the ground up with Flutter. A real desktop app, not a website in a wrapper.', builtWith: 'Built with' },
    shelf: { title: 'Record shelf', body: 'Your albums, lined up like records on a shelf.' },
    local: { title: 'Local files', body: 'Reads tags and cover art straight from your folders.' },
    media: { title: 'System controls', body: 'Play, pause and skip from anywhere.', chips: ['Media keys', 'Headphones', 'Lock screen'] },
    ai: {
      title: 'Your AI, your DJ',
      body: 'A built-in MCP server lets your AI agent search, play, and manage your queue and playlists.',
      hint: 'Turn it on in Settings → MCP',
      ask: 'Put on something chill for coding',
      reply: 'Playing “Pure Focus”, with 11 more songs queued up.',
      playlist: 'Pure Focus',
      playing: 'Now playing',
    },
    open: { title: 'Free and open source', body: 'GPL-3.0 licensed. Every line is on GitHub.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'Bring your own library',
    body: 'YesPlayMusic doesn’t come with a streaming service. Each plugin adds a new source, and that source powers Home, Search, albums and playlists.',
    official: 'Official plugins',
    browse: {
      label: 'FOR LISTENERS',
      title: 'Find plugins',
      body: 'Official plugins are one click away in the app. Community plugins live on GitHub under the yesplaymusic-plugin topic.',
      steps: ['Open Settings → Plugins → Install Plugin', 'Paste a GitHub repo, release or .zip link', 'Pick it under Music Source in the same screen'],
      cta: 'Browse on GitHub',
    },
    develop: {
      label: 'FOR DEVELOPERS',
      title: 'Build your own',
      body: 'A plugin is just a plugin.json and a JavaScript module. Export a function, and the feature shows up in the app.',
      cta: 'Read the plugin guide',
    },
    safety: [
      ['Sandboxed', 'Each plugin runs on its own. It can’t poke around your files or launch programs.'],
      ['Only the sites it lists', 'A plugin can only reach the websites named in its manifest.'],
      ['You approve local apps', 'If a plugin wants to run a program on your computer, it has to say so, and you have to allow it in Settings.'],
    ],
  },
  more: {
    label: 'MORE FROM ME',
    title: 'More from me',
    products: [
      { name: 'Product name', body: 'One line about what it does and who it’s for', href: '#' },
      { name: 'Product name', body: 'One line about what it does and who it’s for', href: '#' },
      { name: 'Product name', body: 'One line about what it does and who it’s for', href: '#' },
    ],
  },

  download: {
    label: 'DOWNLOAD',
    title: 'Pick your platform',
    installVia: 'Or install via {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'The installer isn’t code-signed; if SmartScreen warns, click “More info → Run anyway”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Requires libmpv2. Install it with your package manager, e.g.:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'On older distributions the package is named libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open source under GPL-3.0', links: ['GitHub', 'Plugin guide', 'Changelog', 'Feedback'] },
};
export default en;
