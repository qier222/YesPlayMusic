import type zh from './zh';

const fr: typeof zh = {
  htmlLang: 'fr',
  title: 'YesPlayMusic — Toute votre musique, dans un lecteur raffiné.',
  description: 'YesPlayMusic est un lecteur de musique de bureau open source et multiplateforme pour macOS, Windows et Linux. Pensé avec une interface épurée et soignée, il réunit votre bibliothèque locale et vos sources alimentées par des plugins au même endroit, sans superflu. Que vous écoutiez votre collection personnelle ou étendiez votre installation avec des plugins, YesPlayMusic laisse toute la place à votre musique.',
  nav: { download: 'Télécharger' },
  hero: {
    title: ['Toute votre musique,', 'dans un lecteur raffiné.'],
    titlePunct: '',
    subtitle: ['Un lecteur de musique de bureau open source', 'pour macOS, Windows et Linux — avec prise en charge des plugins.'],
    download: 'Télécharger gratuitement',
    local: 'Musique locale',
    morePlugins: 'Plus de plugins',
    slides: ['Bibliothèque', 'Accueil', 'Lecture en cours', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FONCTIONNALITÉS',
    title: 'Beau à regarder. Encore mieux à utiliser.',
    coverflow: { title: 'Coverflow', body: 'Faites défiler vos albums, playlists et artistes à la souris ou au clavier. Cliquez pour écouter.' },
    native: { title: 'Une vraie application native', body: 'Réécrite de zéro avec Flutter et compilée nativement pour chaque plateforme. Pas un site web emballé.', builtWith: 'Built with' },
    shelf: { title: 'Étagère à vinyles', body: 'Vos albums alignés comme des disques sur une étagère, triés par date de sortie.' },
    local: { title: 'Musique locale', body: 'Analyse vos dossiers et lit les tags et pochettes intégrées.' },
    media: { title: 'Contrôles système', body: 'Lecture, pause et morceau suivant sans revenir à la fenêtre.', chips: ['Touches multimédias', 'Écouteurs', 'Écran de verrouillage'] },
    ai: {
      title: 'Votre IA aux commandes du lecteur',
      body: 'Un serveur MCP intégré permet à votre agent IA de chercher des titres, lancer la lecture et gérer la file d’attente et les playlists.',
      hint: 'Activez-le dans Paramètres → MCP',
      ask: 'Mets quelque chose de calme pour coder',
      reply: 'Lecture de « Pure Focus », avec 11 autres titres en file d’attente.',
      playlist: 'Pure Focus',
      playing: 'Lecture en cours',
    },
    open: { title: 'Gratuit et open source', body: 'Licence GPL-3.0. Tout le code est sur GitHub.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'Branchez votre propre bibliothèque',
    body: 'Le lecteur n’intègre aucun service de streaming. Chaque plugin ajoute une nouvelle source de musique, qui alimente l’Accueil, la Recherche, les albums et les playlists.',
    official: 'Plugins officiels',
    browse: {
      label: 'POUR LES AUDITEURS',
      title: 'Trouver des plugins',
      body: 'Les plugins officiels s’installent en un clic dans l’application. Les plugins de la communauté sont publiés sur GitHub avec le topic yesplaymusic-plugin.',
      steps: ['Ouvrez Paramètres → Plugins → Installer un plugin', 'Collez un lien de dépôt GitHub, de release ou de fichier .zip', 'Sélectionnez-le sous « Source de musique » dans le même écran'],
      cta: 'Parcourir sur GitHub',
    },
    develop: {
      label: 'POUR LES DÉVELOPPEURS',
      title: 'Créez le vôtre',
      body: 'Un plugin, c’est simplement un plugin.json et un module JavaScript. Les fonctions exportées deviennent des fonctionnalités de l’application.',
      cta: 'Lire le guide des plugins',
    },
    safety: [
      ['Plugins isolés', 'Chaque plugin s’exécute séparément. Il ne peut ni toucher à vos fichiers ni lancer de programmes à l’insu de votre plein gré.'],
      ['Uniquement les sites déclarés', 'Un plugin ne peut contacter que les sites web nommés dans son manifeste.'],
      ['Vous validez les programmes locaux', 'Pour lancer un programme sur votre ordinateur, un plugin doit le déclarer, et vous devez l’autoriser dans les paramètres.'],
    ],
  },
  more: {
    label: 'MES AUTRES PROJETS',
    title: 'Mes autres créations',
    products: [
      { name: 'Nom du produit', body: 'Une ligne sur ce qu’il fait et à qui il s’adresse', href: '#' },
      { name: 'Nom du produit', body: 'Une ligne sur ce qu’il fait et à qui il s’adresse', href: '#' },
      { name: 'Nom du produit', body: 'Une ligne sur ce qu’il fait et à qui il s’adresse', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'Choisissez votre plateforme',
    installVia: 'Ou installez via {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 et plus', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'L’installeur n’est pas signé ; si SmartScreen vous avertit, cliquez sur « Informations complémentaires → Exécuter quand même ».', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Nécessite libmpv. Installez-le avec le gestionnaire de paquets de votre distribution, par exemple :', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Sur les distributions plus anciennes, le paquet s’appelle libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open source sous licence GPL-3.0', links: ['GitHub', 'Guide des plugins', 'Journal des modifications', 'Retour d’expérience'] },
};
export default fr;
