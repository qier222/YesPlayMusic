import type zh from './zh';

const ja: typeof zh = {
  htmlLang: 'ja',
  title: 'YesPlayMusic — すべての音楽を、洗練されたひとつのプレイヤーに。',
  description: 'YesPlayMusic は、macOS、Windows、Linux に対応したオープンソースのクロスプラットフォーム音楽プレイヤーです。余計な装飾を排した洗練されたインターフェースに、ローカルライブラリとプラグインで拡張できる音楽ソースをひとつにまとめました。個人のコレクションを楽しむときも、プラグインで環境を広げるときも、常に音楽そのものに集中できます。',
  nav: { download: 'ダウンロード' },
  hero: {
    title: ['すべての音楽を、', '洗練されたひとつのプレイヤーに。'],
    titlePunct: '',
    subtitle: ['プラグイン対応のオープンソース・デスクトップ音楽プレイヤー。', 'macOS、Windows、Linux に対応。'],
    download: '無料ダウンロード',
    local: 'ローカル音楽',
    morePlugins: 'その他のプラグイン',
    slides: ['ライブラリ', 'ホーム', '再生中', 'アルバム', 'Coverflow'],
  },
  features: {
    label: 'FEATURES',
    title: '見た目は美しく、使いやすさも本格派',
    coverflow: { title: 'Coverflow', body: 'ドラッグ、スクロール、矢印キーでアルバム、プレイリスト、アーティストをめくり、クリックで再生。' },
    native: { title: '真のネイティブアプリ', body: 'Flutter でゼロから作り直した、各プラットフォーム向けのネイティブアプリ。Web サイトのラッパーではありません。', builtWith: 'Built with' },
    shelf: { title: 'レコード棚のライブラリ', body: 'アルバムがレコードの背表紙のように棚に並び、リリース順に整理されます。' },
    local: { title: 'ローカル音楽', body: 'フォルダーをスキャンして、タグや埋め込みのカバーアートを読み込みます。' },
    media: { title: 'メディアキーとシステムコントロール', body: 'ウィンドウに戻らなくても、一時停止や曲送りができます。', chips: ['メディアキー', 'ヘッドホンのボタン', 'ロック画面'] },
    ai: {
      title: 'AI アシスタントにプレイヤーを任せる',
      body: '内蔵の MCP Server で、AI エージェントが曲の検索、再生、キューやプレイリストの管理を代行します。',
      hint: '設定 → MCP で有効化',
      ask: 'コーディングに合う、うるさくない曲をかけて',
      reply: '「Pure Focus」を再生中。キューにはあと 11 曲入っています。',
      playlist: 'Pure Focus',
      playing: '再生中',
    },
    open: { title: '無料のオープンソース', body: 'GPL-3.0 ライセンス。コードはすべて GitHub にあります。' },
  },
  plugins: {
    label: 'PLUGINS',
    title: 'あなたのライブラリにつなげる',
    body: 'プレイヤー自体にはオンライン音楽サービスが内蔵されていません。プラグインをひとつ入れるたびに音楽ソースが増え、ホーム、検索、アルバム、プレイリストはそれが提供します。',
    official: '公式プラグイン',
    browse: {
      label: 'FOR LISTENERS',
      title: 'プラグインを探す',
      body: '公式プラグインはアプリ内でワンクリックでインストールできます。サードパーティ製は GitHub で yesplaymusic-plugin トピック付きで公開されています。',
      steps: ['設定 → プラグイン → プラグインをインストール を開く', 'GitHub リポジトリ、Release、または .zip のリンクを貼る', '設定 → プラグイン の「音楽ソース」で選択する'],
      cta: 'GitHub でプラグインを探す',
    },
    develop: {
      label: 'FOR DEVELOPERS',
      title: 'プラグインを作る',
      body: 'プラグインは plugin.json と JavaScript モジュールひとつずつ。エクスポートした関数が、そのままアプリの機能になります。',
      cta: 'プラグイン開発ガイドを読む',
    },
    safety: [
      ['プラグインは隔離実行', 'プラグインはそれぞれ独立して動作し、PC 上のファイルに触れたり、勝手にプログラムを起動したりできません。'],
      ['指定したサイトにのみアクセス', '接続できるのはマニフェストに記載されたサイトだけ。書かれていないサイトにはつながりません。'],
      ['ローカルプログラムの起動には許可が必要', 'プラグインがローカルプログラムを起動するには、マニフェストでの宣言と、設定での個別の許可が必要です。'],
    ],
  },
  more: {
    label: 'MORE FROM ME',
    title: 'ほかにも作っています',
    products: [
      { name: 'プロダクト名', body: '何ができて、誰のためのプロダクトかをひとことで', href: '#' },
      { name: 'プロダクト名', body: '何ができて、誰のためのプロダクトかをひとことで', href: '#' },
      { name: 'プロダクト名', body: '何ができて、誰のためのプロダクトかをひとことで', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: 'プラットフォームを選択',
    installVia: 'または {tool} でインストール',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 以降', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'インストーラーはコード署名されていません。SmartScreen の警告が出たら「詳細情報」→「実行」の順にクリックしてください。', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'libmpv が必要です。ディストリビューションのパッケージマネージャーでインストールしてください。例:', noteCmd: 'sudo apt install libmpv2', noteAfter: '古いディストリビューションではパッケージ名は libmpv1 です。', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'GPL-3.0 ライセンスのオープンソース', links: ['GitHub', 'プラグイン開発ガイド', '変更履歴', 'フィードバック'] },
};
export default ja;
