import type zh from './zh';

const id: typeof zh = {
  htmlLang: 'id',
  title: 'YesPlayMusic — Semua musik Anda, dalam satu pemutar yang apik.',
  description: 'YesPlayMusic adalah pemutar musik desktop lintas platform yang bersumber terbuka untuk macOS, Windows, dan Linux. Dirancang dengan antarmuka yang bersih dan digarap dengan cermat, aplikasi ini menyatukan pustaka lokal dan sumber musik berbasis plugin di satu tempat — tanpa kerumitan yang mengganggu. Baik saat memutar koleksi pribadi maupun memperluas kemampuan dengan plugin, YesPlayMusic menjaga fokus tetap pada musik Anda.',
  nav: { download: 'Unduh' },
  hero: {
    title: ['Semua musik Anda,', 'dalam satu pemutar yang apik.'],
    titlePunct: '',
    subtitle: ['Pemutar musik desktop sumber terbuka', 'untuk macOS, Windows, dan Linux — dengan dukungan plugin.'],
    download: 'Unduh gratis',
    local: 'Musik lokal',
    morePlugins: 'Plugin lainnya',
    slides: ['Pustaka', 'Beranda', 'Sedang Diputar', 'Album', 'Coverflow'],
  },
  features: {
    label: 'FITUR',
    title: 'Bukan hanya cantik, tapi juga nyaman dipakai',
    coverflow: { title: 'Coverflow', body: 'Seret, gulir, atau pakai tombol panah untuk menjelajahi album, playlist, lagu, dan artis. Klik sekali untuk memutar.' },
    native: { title: 'Aplikasi native', body: 'Dibangun ulang dari nol dengan Flutter dan dikompilasi menjadi aplikasi native di setiap platform, bukan web wrapper.', builtWith: 'Built with' },
    shelf: { title: 'Pustaka rak piringan', body: 'Album tersusun rapi seperti punggung piringan di rak, diurutkan menurut tanggal rilis.' },
    local: { title: 'Musik lokal', body: 'Memindai folder, membaca tag metadata dan sampul yang tertanam.' },
    media: { title: 'Tombol media & pusat kontrol', body: 'Jeda atau ganti lagu dari mana saja tanpa perlu kembali ke jendela aplikasi.', chips: ['Tombol media', 'Tombol headphone', 'Layar kunci'] },
    ai: {
      title: 'Biarkan asisten AI mengontrol pemutar',
      body: 'MCP Server bawaan memungkinkan AI Agent Anda mencari lagu, memutar musik, serta mengelola antrean dan playlist.',
      hint: 'Aktifkan di Pengaturan → MCP',
      ask: 'Putar lagu santai buat ngoding, jangan terlalu berisik',
      reply: 'Memutar "Fokus Murni", dengan 11 lagu lainnya di antrean.',
      playlist: 'Fokus Murni',
      playing: 'Sedang diputar',
    },
    open: { title: 'Gratis & sumber terbuka', body: 'Lisensi GPL-3.0. Seluruh kode sumber tersedia di GitHub.' },
  },
  plugins: {
    label: 'PLUGIN',
    title: 'Hubungkan pustaka musik Anda sendiri',
    body: 'Pemutar ini tidak menyertakan layanan streaming bawaan. Setiap plugin menambahkan sumber musik baru yang mengisi Beranda, Pencarian, album, dan playlist.',
    official: 'Plugin resmi',
    browse: {
      label: 'UNTUK PENDENGAR',
      title: 'Jelajahi plugin',
      body: 'Plugin resmi bisa dipasang dengan satu klik di dalam aplikasi. Plugin komunitas tersedia di GitHub dengan topik yesplaymusic-plugin.',
      steps: ['Buka Pengaturan → Plugin → Pasang plugin', 'Tempel tautan repositori GitHub, Release, atau .zip', 'Pilih di bagian Sumber musik pada layar yang sama'],
      cta: 'Jelajahi di GitHub',
    },
    develop: {
      label: 'UNTUK PENGEMBANG',
      title: 'Bangun plugin sendiri',
      body: 'Sebuah plugin cukup terdiri dari plugin.json dan satu modul JavaScript. Ekspor fungsinya, dan fiturnya langsung muncul di aplikasi.',
      cta: 'Baca panduan plugin',
    },
    safety: [
      ['Berjalan terisolasi', 'Setiap plugin berjalan terpisah, tidak bisa menyentuh file di komputer Anda atau menjalankan program sembarangan.'],
      ['Hanya situs terdaftar', 'Plugin hanya dapat mengakses situs web yang tercantum dalam manifesnya.'],
      ['Izin khusus untuk program lokal', 'Jika plugin ingin menjalankan program lokal, ia harus mendeklarasikannya dan Anda harus mengizinkannya di Pengaturan.'],
    ],
  },
  more: {
    label: 'KARYA LAINNYA',
    title: 'Karya saya lainnya',
    products: [
      { name: 'Nama produk', body: 'Satu kalimat tentang fungsi produk ini dan untuk siapa', href: '#' },
      { name: 'Nama produk', body: 'Satu kalimat tentang fungsi produk ini dan untuk siapa', href: '#' },
      { name: 'Nama produk', body: 'Satu kalimat tentang fungsi produk ini dan untuk siapa', href: '#' },
    ],
  },
  download: {
    label: 'UNDUH',
    title: 'Pilih platform Anda',
    installVia: 'Atau instal lewat {tool}',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'Installer belum memiliki code signing; jika SmartScreen memperingatkan, klik “More info → Run anyway”.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'Memerlukan libmpv2. Pasang dengan manajer paket distribusi Anda, misalnya:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Di distribusi lama, nama paketnya libmpv1.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'Sumber terbuka di bawah lisensi GPL-3.0', links: ['GitHub', 'Panduan plugin', 'Catatan rilis', 'Masukan'] },
};
export default id;
