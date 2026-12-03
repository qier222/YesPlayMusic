import type zh from './zh';

const tr: typeof zh = {
  htmlLang: 'tr',
  title: 'YesPlayMusic — Tüm müziğiniz, özenle işlenmiş tek bir oynatıcıda.',
  description: 'YesPlayMusic; macOS, Windows ve Linux için geliştirilmiş, açık kaynaklı ve platformlar arası bir masaüstü müzik oynatıcısıdır. Sade ve özenle tasarlanmış arayüzüyle yerel arşivinizi ve eklenti destekli kaynakları karmaşadan uzak, tek bir yerde buluşturur. İster kişisel koleksiyonunuzu dinleyin ister kurulumunuzu eklentilerle genişletin, YesPlayMusic odağı her zaman müziğinizde tutar.',
  nav: { download: 'İndir' },
  hero: {
    title: ['Tüm müziğiniz,', 'özenle işlenmiş tek bir oynatıcıda.'],
    titlePunct: '',
    subtitle: ['macOS, Windows ve Linux için eklenti destekli,', 'açık kaynaklı bir masaüstü müzik oynatıcısı.'],
    download: 'Ücretsiz indir',
    local: 'Yerel Müzik',
    morePlugins: 'Daha fazla eklenti',
    slides: ['Kitaplık', 'Ana Sayfa', 'Şimdi Çalınan', 'Albüm', 'Coverflow'],
  },
  features: {
    label: 'ÖZELLİKLER',
    title: 'Sadece şık değil, kullanımı da keyifli.',
    coverflow: { title: 'Coverflow', body: 'Albümler, çalma listeleri, şarkılar ve sanatçılar arasında sürükleyerek, kaydırarak veya yön tuşlarıyla gezinin. Çalmak için tıklayın.' },
    native: { title: 'Yerel uygulama', body: 'Flutter ile sıfırdan yazıldı. Web sarmalayıcısı değil, her platform için derlenmiş gerçek bir masaüstü uygulaması.', builtWith: 'Built with' },
    shelf: { title: 'Plak rafı kitaplığı', body: 'Albümleriniz tıpkı raftaki plak sırtları gibi, çıkış tarihine göre dizilir.' },
    local: { title: 'Yerel Müzik', body: 'Klasörleri tarar, etiketleri ve gömülü albüm kapaklarını okur.' },
    media: { title: 'Medya tuşları ve denetim merkezi', body: 'Pencereye dönmeden duraklatın ve şarkı değiştirin.', chips: ['Medya tuşları', 'Kulaklık düğmeleri', 'Kilit ekranı'] },
    ai: {
      title: 'Oynatıcıyı yapay zeka asistanınız yönetsin',
      body: 'Yerleşik MCP Server sayesinde yapay zeka ajanınız şarkı arayabilir, çalabilir, sırayı ve çalma listelerini yönetebilir.',
      hint: 'Ayarlar → MCP bölümünden açın',
      ask: 'Kod yazarken dinlenecek sakin bir şeyler aç',
      reply: '"Saf Odak" çalınıyor, sırada 11 parça daha var.',
      playlist: 'Saf Odak',
      playing: 'Şimdi çalınıyor',
    },
    open: { title: 'Ücretsiz ve açık kaynak', body: 'GPL-3.0 lisanslı. Tüm kodlar GitHub üzerinde.' },
  },
  plugins: {
    label: 'EKLENTİLER',
    title: 'Kendi kitaplığınızı bağlayın',
    body: 'Oynatıcıda yerleşik çevrimiçi müzik servisi bulunmaz. Yüklediğiniz her eklenti yeni bir kaynak ekler; Ana Sayfa, Arama, albümler ve çalma listeleri buradan beslenir.',
    official: 'Resmi eklentiler',
    browse: {
      label: 'DİNLEYİCİLER İÇİN',
      title: 'Eklentileri keşfedin',
      body: 'Resmi eklentiler uygulama içinden tek tıkla yüklenir. Topluluk eklentileri GitHub’da yesplaymusic-plugin etiketiyle yayınlanır.',
      steps: ['Ayarlar → Eklentiler → Eklenti Yükle yolunu açın', 'GitHub deposu, Release veya .zip bağlantısı yapıştırın', 'Aynı ekrandaki Müzik Kaynağı bölümünden seçin'],
      cta: 'GitHub’da göz atın',
    },
    develop: {
      label: 'GELİŞTİRİCİLER İÇİN',
      title: 'Kendi eklentinizi yazın',
      body: 'Bir eklenti yalnızca bir plugin.json ve bir JavaScript modülünden oluşur. Dışa aktardığınız işlevler uygulamada otomatik olarak görünür.',
      cta: 'Eklenti rehberini okuyun',
    },
    safety: [
      ['İzole çalışma', 'Her eklenti ayrı bir korumalı alanda çalışır; dosyalarınıza dokunamaz veya izinsiz program başlatamaz.'],
      ['Yalnızca belirtilen siteler', 'Bir eklenti yalnızca manifest dosyasında listelenen web sitelerine bağlanabilir.'],
      ['Yerel programlar için onay', 'Bir eklenti bilgisayarınızda program çalıştırmak istiyorsa bunu bildirmeli ve Ayarlar’dan onayınızı almalıdır.'],
    ],
  },
  more: {
    label: 'DİĞER PROJELER',
    title: 'Yaptığım diğer işler',
    products: [
      { name: 'Ürün adı', body: 'Ne yaptığı ve kimin için olduğuna dair tek satırlık özet', href: '#' },
      { name: 'Ürün adı', body: 'Ne yaptığı ve kimin için olduğuna dair tek satırlık özet', href: '#' },
      { name: 'Ürün adı', body: 'Ne yaptığı ve kimin için olduğuna dair tek satırlık özet', href: '#' },
    ],
  },
  download: {
    label: 'İNDİR',
    title: 'Platformunu seç',
    installVia: 'Ya da {tool} ile kur',
    platforms: [
      { os: 'macOS', detail: 'macOS 12+', assets: [{ label: 'Apple Silicon', url: '/download/macos.dmg' }, { label: 'Intel', url: '/download/macos-x64.dmg' }], installCmd: 'brew install --cask yesplaymusic' },
      { os: 'Windows', detail: 'Windows 10 / 11', assets: [{ label: 'x64', url: '/download/windows-x64-setup.exe' }, { label: 'ARM64', url: '/download/windows-arm64-setup.exe' }], note: 'Kurulum dosyasında kod imzası yok; SmartScreen uyarırsa “Ek bilgi → Yine de çalıştır”a tıklayın.', installCmd: 'winget install qier222.YesPlayMusic' },
      { os: 'Linux', detail: 'x64 / arm64', assets: [{ label: 'x64', url: '/download/linux-x64.tar.gz' }, { label: 'ARM64', url: '/download/linux-arm64.tar.gz' }], noteBefore: 'libmpv2 gerektirir. Dağıtımınızın paket yöneticisiyle kurun, örneğin:', noteCmd: 'sudo apt install libmpv2', noteAfter: 'Eski dağıtımlarda paket adı libmpv1’dir.', installCmd: 'flatpak install flathub io.github.qier222.YesPlayMusic' },
    ],
  },
  footer: { license: 'GPL-3.0 lisansı ile açık kaynak', links: ['GitHub', 'Eklenti rehberi', 'Değişiklik günlüğü', 'Geri bildirim'] },
};
export default tr;
