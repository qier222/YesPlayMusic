import type zh from './zh';

const zhHant: typeof zh = {
  htmlLang: 'zh-Hant',
  title: 'YesPlayMusic — 裝下你的全部音樂，一款精心打磨的播放器',
  description: 'YesPlayMusic 是一款開源、跨平台的桌面音樂播放器，支援 macOS、Windows 與 Linux。它擁有克制而精心打磨的介面，告別臃腫與干擾，把注意力重新放回音樂本身。透過本機曲庫管理與開放的外掛系統，你可以自由擴充更多音樂來源與功能，將所有喜愛的音樂匯聚於一處。',
  nav: { download: '下載' },
  hero: {
    title: ['裝下你的全部音樂', '一款精心打磨的播放器'],
    titlePunct: '，',
    subtitle: ['開源桌面應用程式，適用於 macOS、Windows 與 Linux，', '支援外掛擴充。'],
    download: '免費下載',
    local: '本機音樂',
    morePlugins: '更多外掛',
    slides: ['音樂庫', '首頁', '正在播放', '專輯', 'Coverflow'],
  },
  features: {
    label: 'FEATURES',
    title: '不只是好看，也好用',
    coverflow: { title: 'Coverflow', body: '拖曳、滾輪或方向鍵翻閱專輯、歌單、歌曲和藝人，點一下就播放' },
    native: { title: '原生應用', body: '用 Flutter 從頭重寫，編譯成各平台的原生程式，不是網頁套殼', builtWith: 'Built with' },
    shelf: { title: '唱片架音樂庫', body: '專輯像書背一樣排在架上，依發行時間排列' },
    local: { title: '本機音樂', body: '掃描資料夾，讀取標籤和內嵌封面' },
    media: { title: '媒體鍵和控制中心', body: '不用切回視窗，也能暫停、切歌', chips: ['媒體鍵', '耳機按鍵', '鎖定螢幕'] },
    ai: {
      title: '讓 AI 助手操作播放器',
      body: '內建 MCP Server，讓你的 AI Agent 可以搜歌、播放、管理佇列和歌單',
      hint: '設定 → MCP 裡開啟',
      ask: '放點適合寫程式的歌，別太吵',
      reply: '開始放「純粹專注」，後面 11 首在播放佇列裡',
      playlist: '純粹專注',
      playing: '正在播放',
    },
    open: { title: '免費開源', body: 'GPL-3.0 授權，程式碼都在 GitHub' },
  },
  plugins: {
    label: 'PLUGINS',
    title: '接上你自己的曲庫',
    body: '播放器本身不內建任何線上音樂服務。裝一個外掛就多一個音樂來源，首頁、搜尋、專輯和歌單都由它提供。',
    official: '官方外掛',
    browse: {
      label: 'FOR LISTENERS',
      title: '瀏覽外掛',
      body: '官方外掛在應用裡點一下就能裝；第三方外掛發佈在 GitHub，帶 yesplaymusic-plugin 標籤。',
      steps: ['設定 → 外掛 → 安裝外掛', '貼上 GitHub 倉庫、Release 或 .zip 連結', '在 設定 → 外掛 的「音樂來源」裡選中它'],
      cta: '在 GitHub 瀏覽外掛',
    },
    develop: {
      label: 'FOR DEVELOPERS',
      title: '開發外掛',
      body: '一個外掛就是一份 plugin.json 加一個 JavaScript 模組。匯出哪些函式，應用就顯示哪些功能。',
      cta: '閱讀外掛開發指南',
    },
    safety: [
      ['外掛隔離執行', '每個外掛單獨執行，碰不到你電腦上的檔案，也不能隨便啟動程式。'],
      ['只存取指定網站', '外掛能連哪些網站，都寫在它的清單裡，沒寫的連不上。'],
      ['啟動本機程式需授權', '外掛要啟動本機程式，必須在清單裡宣告，並在設定裡單獨開啟。'],
    ],
  },
  more: {
    label: 'MORE FROM ME',
    title: '我還做了這些',
    products: [
      { name: '產品名稱', body: '一句話介紹這個產品做什麼、給誰用', href: '#' },
      { name: '產品名稱', body: '一句話介紹這個產品做什麼、給誰用', href: '#' },
      { name: '產品名稱', body: '一句話介紹這個產品做什麼、給誰用', href: '#' },
    ],
  },
  download: {
    label: 'DOWNLOAD',
    title: '選擇你的平台',
    installVia: '或透過 {tool} 安裝',
    platforms: [
      { os: 'macOS', detail: 'macOS 12 及以上', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: '安裝程式沒有程式碼簽章，SmartScreen 提示時點「其他資訊 → 仍要執行」。', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: '需要系統裝有 libmpv。用發行版的套件管理器安裝，例如：', noteCmd: 'sudo apt install libmpv2', noteAfter: '較舊的發行版套件名為 libmpv1。', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: '以 GPL-3.0 授權開源', links: ['GitHub', '外掛開發指南', '更新日誌', '回報問題'] },
};
export default zhHant;
