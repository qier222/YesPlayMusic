import type zh from './zh';

const ko: typeof zh = {
  htmlLang: 'ko',
  title: 'YesPlayMusic — 모든 음악을, 정제된 하나의 플레이어에.',
  description: 'YesPlayMusic은 macOS, Windows, Linux를 지원하는 오픈소스 크로스 플랫폼 데스크톱 음악 플레이어입니다. 군더더기 없이 정제된 인터페이스 안에 로컬 라이브러리와 플러그인 기반 음악 소스를 하나로 모았습니다. 개인 음악 컬렉션을 감상할 때도, 플러그인으로 기능을 확장할 때도 온전히 음악에만 집중할 수 있습니다.',
  nav: { download: '다운로드' },
  hero: {
    title: ['모든 음악을,', '정제된 하나의 플레이어에.'],
    titlePunct: '',
    subtitle: ['플러그인을 지원하는 macOS, Windows, Linux용', '오픈소스 데스크톱 음악 플레이어.'],
    download: '무료 다운로드',
    local: '로컬 음악',
    morePlugins: '플러그인 더 보기',
    slides: ['보관함', '홈', '지금 재생 중', '앨범', 'Coverflow'],
  },
  features: {
    label: 'FEATURES',
    title: '보기에도 좋고, 쓰기에도 좋습니다',
    coverflow: { title: 'Coverflow', body: '드래그, 스크롤, 방향 키로 앨범과 재생목록, 아티스트를 넘겨 보고 클릭 한 번으로 재생하세요.' },
    native: { title: '진정한 네이티브', body: 'Flutter로 처음부터 다시 만들어 각 플랫폼의 네이티브 프로그램으로 컴파일됩니다. 웹을 포장한 앱이 아닙니다.', builtWith: 'Built with' },
    shelf: { title: '레코드 선반 보관함', body: '앨범이 선반 위 레코드처럼 나란히, 발매 순서대로 정리됩니다.' },
    local: { title: '로컬 음악', body: '폴더를 스캔해 태그와 내장 커버 아트를 읽어 옵니다.' },
    media: { title: '미디어 키와 시스템 제어', body: '창으로 돌아가지 않아도 일시 정지와 곡 넘김이 가능합니다.', chips: ['미디어 키', '이어폰 버튼', '잠금 화면'] },
    ai: {
      title: 'AI 어시스턴트가 플레이어를 조작합니다',
      body: 'MCP Server가 내장되어 있어 AI 에이전트가 노래를 검색하고 재생하며, 재생목록을 관리할 수 있습니다.',
      hint: '설정 → MCP에서 켜기',
      ask: '코딩하기 좋은, 시끄럽지 않은 노래 틀어줘',
      reply: '"Pure Focus"를 재생합니다. 이어서 11곡이 재생목록에 있습니다.',
      playlist: 'Pure Focus',
      playing: '지금 재생 중',
    },
    open: { title: '무료 오픈 소스', body: 'GPL-3.0 라이선스. 코드는 모두 GitHub에 있습니다.' },
  },
  plugins: {
    label: 'PLUGINS',
    title: '내 라이브러리를 연결하세요',
    body: '플레이어 자체에는 온라인 음악 서비스가 내장되어 있지 않습니다. 플러그인 하나를 설치할 때마다 음악 소스가 늘어나고, 홈과 검색, 앨범, 재생목록은 그 소스가 제공합니다.',
    official: '공식 플러그인',
    browse: {
      label: 'FOR LISTENERS',
      title: '플러그인 찾기',
      body: '공식 플러그인은 앱 안에서 클릭 한 번으로 설치할 수 있습니다. 서드파티 플러그인은 GitHub에서 yesplaymusic-plugin 토픽으로 공개됩니다.',
      steps: ['설정 → 플러그인 → 플러그인 설치 열기', 'GitHub 저장소, Release 또는 .zip 링크 붙여넣기', '설정 → 플러그인의 "음악 소스"에서 선택하기'],
      cta: 'GitHub에서 플러그인 찾기',
    },
    develop: {
      label: 'FOR DEVELOPERS',
      title: '플러그인 만들기',
      body: '플러그인은 plugin.json 하나와 JavaScript 모듈 하나면 충분합니다. 내보낸 함수가 그대로 앱의 기능이 됩니다.',
      cta: '플러그인 개발 가이드 읽기',
    },
    safety: [
      ['플러그인 격리 실행', '플러그인은 각각 독립적으로 실행되어 내 컴퓨터의 파일에 접근하거나 프로그램을 함부로 실행할 수 없습니다.'],
      ['지정된 사이트에만 접속', '플러그인이 접속할 수 있는 사이트는 매니페스트에 명시되며, 명시되지 않은 곳에는 연결되지 않습니다.'],
      ['로컬 프로그램 실행에는 허용 필요', '플러그인이 로컬 프로그램을 실행하려면 매니페스트에 선언하고, 설정에서 따로 허용해야 합니다.'],
    ],
  },
  more: {
    label: 'MORE FROM ME',
    title: '이런 것도 만들었습니다',
    products: [
      { name: '제품 이름', body: '이 제품이 무엇을 하고 누구를 위한 것인지 한 줄 소개', href: '#' },
      { name: '제품 이름', body: '이 제품이 무엇을 하고 누구를 위한 것인지 한 줄 소개', href: '#' },
      { name: '제품 이름', body: '이 제품이 무엇을 하고 누구를 위한 것인지 한 줄 소개', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: '플랫폼을 선택하세요',
    installVia: '또는 {tool}(으)로 설치',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 이상', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: '설치 프로그램에 코드 서명이 없습니다. SmartScreen 경고가 뜨면 "추가 정보 → 실행"을 차례로 클릭하세요.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'libmpv가 필요합니다. 배포판의 패키지 관리자로 설치하세요. 예:', noteCmd: 'sudo apt install libmpv2', noteAfter: '오래된 배포판에서는 패키지 이름이 libmpv1입니다.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'GPL-3.0 라이선스 오픈 소스', links: ['GitHub', '플러그인 개발 가이드', '변경 내역', '피드백'] },
};
export default ko;
