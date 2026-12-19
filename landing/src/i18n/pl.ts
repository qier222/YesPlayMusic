import type zh from './zh';

const pl: typeof zh = {
  htmlLang: 'pl',
  title: 'YesPlayMusic — Cała Twoja muzyka w jednym dopracowanym odtwarzaczu.',
  description: 'YesPlayMusic to wieloplatformowy odtwarzacz muzyki na komputery o otwartym kodzie źródłowym, stworzony dla systemów macOS, Windows i Linux. Zaprojektowany z przejrzystym, starannie dopracowanym interfejsem, łączy lokalną bibliotekę oraz źródła oparte na wtyczkach w jednym miejscu — bez zbędnego chaosu. Niezależnie od tego, czy słuchasz własnych zbiorów, czy rozbudowujesz aplikację za pomocą wtyczek, YesPlayMusic skupia całą uwagę na Twojej muzyce.',
  nav: { download: 'Pobierz' },
  hero: {
    title: ['Cała Twoja muzyka', 'w jednym dopracowanym odtwarzaczu.'],
    titlePunct: '',
    subtitle: ['Otwartoźródłowy odtwarzacz muzyki na komputery', 'dla macOS, Windows i Linux — z obsługą wtyczek.'],
    download: 'Pobierz za darmo',
    local: 'Muzyka lokalna',
    morePlugins: 'Więcej wtyczek',
    slides: ['Biblioteka', 'Główna', 'Teraz odtwarzane', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FUNKCJE',
    title: 'Świetnie wygląda. Jeszcze lepiej działa.',
    coverflow: { title: 'Coverflow', body: 'Przeciągaj, przewijaj lub używaj strzałek, aby przeglądać albumy, playlisty, utwory i wykonawców. Kliknij, aby odtworzyć.' },
    native: { title: 'Natywna aplikacja', body: 'Napisana od zera z użyciem MyGo i kompilowana natywnie dla każdego systemu — żadnej przeglądarki w opakowaniu.', builtWith: 'Built with' },
    shelf: { title: 'Półka z płytami', body: 'Twoje albumy ustawione jak grzbiety płyt na półce, ułożone według daty wydania.' },
    local: { title: 'Muzyka lokalna', body: 'Skanuje foldery, odczytuje tagi i osadzone okładki.' },
    media: { title: 'Klawisze multimedialne i centrum sterowania', body: 'Wstrzymuj i przełączaj utwory bez wracania do okna aplikacji.', chips: ['Klawisze multimedialne', 'Słuchawki', 'Ekran blokady'] },
    ai: {
      title: 'Pozwól asystentowi AI sterować odtwarzaczem',
      body: 'Wbudowany serwer MCP pozwala Twojemu agentowi AI wyszukiwać utwory, odtwarzać muzykę oraz zarządzać kolejką i playlistami.',
      hint: 'Włącz w Ustawienia → MCP',
      ask: 'Włącz coś spokojnego do kodowania',
      reply: 'Odtwarzam „Czyste Skupienie”, w kolejce czeka jeszcze 11 utworów.',
      playlist: 'Czyste Skupienie',
      playing: 'Teraz odtwarzane',
    },
    open: { title: 'Darmowy i open source', body: 'Licencja GPL-3.0. Cały kod źródłowy jest na GitHub.' },
  },
  plugins: {
    label: 'WTYCZKI',
    title: 'Podłącz własną bibliotekę',
    body: 'Odtwarzacz nie ma wbudowanej żadnej usługi streamingowej. Każda wtyczka dodaje nowe źródło muzyki, które zasila stronę główną, wyszukiwanie, albumy i playlisty.',
    official: 'Oficjalne wtyczki',
    browse: {
      label: 'DLA SŁUCHACZY',
      title: 'Przeglądaj wtyczki',
      body: 'Oficjalne wtyczki zainstalujesz jednym kliknięciem w aplikacji. Wtyczki społeczności znajdziesz na GitHub pod tagiem yesplaymusic-plugin.',
      steps: ['Otwórz Ustawienia → Wtyczki → Zainstaluj wtyczkę', 'Wklej link do repozytorium GitHub, Release lub pliku .zip', 'Wybierz ją w sekcji Źródło muzyki na tym samym ekranie'],
      cta: 'Przeglądaj na GitHub',
    },
    develop: {
      label: 'DLA PROGRAMISTÓW',
      title: 'Stwórz własną wtyczkę',
      body: 'Wtyczka to tylko plik plugin.json i moduł JavaScript. Funkcje, które wyeksportujesz, od razu pojawią się w aplikacji.',
      cta: 'Przeczytaj przewodnik po wtyczkach',
    },
    safety: [
      ['Izolowane działanie', 'Każda wtyczka działa w osobnej piaskownicy — nie ma dostępu do Twoich plików ani nie uruchamia programów bez zgody.'],
      ['Tylko wskazane strony', 'Wtyczka może łączyć się wyłącznie z witrynami wymienionymi w swoim manifeście.'],
      ['Zgoda na lokalne programy', 'Jeśli wtyczka chce uruchomić program na komputerze, musi to zadeklarować, a Ty musisz ją zatwierdzić w Ustawieniach.'],
    ],
  },
  more: {
    label: 'WIĘCEJ PROJEKTÓW',
    title: 'Moje inne projekty',
    products: [
      { name: 'Nazwa produktu', body: 'Jedno zdanie o tym, co robi i dla kogo jest', href: '#' },
      { name: 'Nazwa produktu', body: 'Jedno zdanie o tym, co robi i dla kogo jest', href: '#' },
      { name: 'Nazwa produktu', body: 'Jedno zdanie o tym, co robi i dla kogo jest', href: '#' },
    ],
  },
  download: {
    label: 'POBIERZ',
    title: 'Wybierz swoją platformę',
    installVia: 'Lub zainstaluj przez {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 13+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'Instalator nie ma podpisu kodu; gdy SmartScreen wyświetli ostrzeżenie, kliknij „Więcej informacji → Uruchom mimo to”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Wymaga libmpv2. Zainstaluj menedżerem pakietów swojej dystrybucji, np.:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'W starszych dystrybucjach pakiet nazywa się libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Open source na licencji GPL-3.0', links: ['GitHub', 'Przewodnik po wtyczkach', 'Lista zmian', 'Zgłoś problem'] },
};
export default pl;
