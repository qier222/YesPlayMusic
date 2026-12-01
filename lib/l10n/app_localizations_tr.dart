// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Turkish (`tr`).
class AppLocalizationsTr extends AppLocalizations {
  AppLocalizationsTr([String locale = 'tr']) : super(locale);

  @override
  String get navHome => 'Ana Sayfa';

  @override
  String get navDiscover => 'Keşfet';

  @override
  String get navLibrary => 'Kitaplık';

  @override
  String get navSearch => 'Ara';

  @override
  String get navSearchPage => 'Ara';

  @override
  String get navSettings => 'Ayarlar';

  @override
  String get navProfile => 'Profil';

  @override
  String get actionPlay => 'Çal';

  @override
  String get actionPause => 'Duraklat';

  @override
  String get actionPlayAll => 'Tümünü Çal';

  @override
  String get actionShuffle => 'Karıştır';

  @override
  String get actionNext => 'Sonraki';

  @override
  String get actionPrev => 'Önceki';

  @override
  String get actionLike => 'Beğen';

  @override
  String get actionUnlike => 'Beğenmekten Vazgeç';

  @override
  String get actionSaveAlbum => 'Albümü Kaydet';

  @override
  String get actionSavePlaylist => 'Çalma Listesini Kaydet';

  @override
  String get actionUnsave => 'Kitaplıktan Kaldır';

  @override
  String get actionFollow => 'Takip Et';

  @override
  String get actionFollowing => 'Takip Ediliyor';

  @override
  String get actionUnfollow => 'Takibi Bırak';

  @override
  String get actionMore => 'Daha Fazla';

  @override
  String get actionBack => 'Geri';

  @override
  String get actionClose => 'Kapat';

  @override
  String get windowMinimize => 'Simge Durumuna Küçült';

  @override
  String get windowMaximize => 'Ekranı Kapla';

  @override
  String get windowRestore => 'Önceki Boyuta Getir';

  @override
  String get actionCancel => 'İptal';

  @override
  String get actionConfirm => 'Tamam';

  @override
  String get actionClear => 'Temizle';

  @override
  String get actionClearShort => 'Temizle';

  @override
  String get actionRetry => 'Tekrar Dene';

  @override
  String get actionOpen => 'Aç';

  @override
  String get actionSave => 'Kaydet';

  @override
  String get actionSaving => 'Kaydediliyor…';

  @override
  String get actionDone => 'Bitti';

  @override
  String get actionApply => 'Uygula';

  @override
  String get actionCopy => 'Kopyala';

  @override
  String get actionReset => 'Sıfırla';

  @override
  String get actionAdd => 'Ekle';

  @override
  String get actionSelect => 'Seç';

  @override
  String get actionAll => 'Tümü';

  @override
  String get actionCollapse => 'Daralt';

  @override
  String get actionExpandAllCategories => 'Tüm Kategoriler';

  @override
  String get actionPrevPage => 'Önceki Sayfa';

  @override
  String get actionNextPage => 'Sonraki Sayfa';

  @override
  String get actionViewFullText => 'Devamını Oku';

  @override
  String get actionShow => 'Göster';

  @override
  String get actionHide => 'Gizle';

  @override
  String get actionReload => 'Yeniden Yükle';

  @override
  String get actionInstall => 'Yükle';

  @override
  String get actionUpdate => 'Güncelle';

  @override
  String get actionUninstall => 'Kaldır';

  @override
  String get actionEnable => 'Etkinleştir';

  @override
  String get actionSignIn => 'Giriş Yap';

  @override
  String get actionSignOut => 'Çıkış Yap';

  @override
  String get actionManageSources => 'Kaynakları Yönet';

  @override
  String get actionManagePlugins => 'Eklentileri Yönet';

  @override
  String get actionGoSearch => 'Aramaya Git';

  @override
  String get actionLoadMore => 'Daha Fazla Yükle';

  @override
  String get stateLoading => 'Yükleniyor…';

  @override
  String get stateLoadingShort => 'Yükleniyor…';

  @override
  String get stateLoadFailed => 'Yüklenemedi';

  @override
  String get stateCouldNotLoad => 'Yüklenemedi';

  @override
  String get stateSigningIn => 'Giriş yapılıyor…';

  @override
  String get stateSigningInShort => 'Giriş yapılıyor…';

  @override
  String get stateSignedIn => 'Giriş yapıldı';

  @override
  String get stateNotSignedIn => 'Giriş yapılmadı';

  @override
  String get stateNone => 'Yok';

  @override
  String get statePleaseSelect => 'Seçin';

  @override
  String get stateCopied => 'Kopyalandı';

  @override
  String get stateSaved => 'Kaydedildi';

  @override
  String stateSaveFailed(String error) {
    return 'Kaydedilemedi: $error';
  }

  @override
  String get miniShuffleOn => 'Karıştır: Açık';

  @override
  String get miniRepeatOn => 'Tümünü Yinele';

  @override
  String get miniRepeatOne => 'Tek Parçayı Yinele';

  @override
  String get miniRepeatOff => 'Yineleme Kapalı';

  @override
  String get miniQueue => 'Sıra';

  @override
  String get miniOpenNowPlaying => 'Şimdi Çalınan\'ı Aç';

  @override
  String get miniMute => 'Sessize Al';

  @override
  String get npTitle => 'Şimdi Çalınan';

  @override
  String get npComments => 'Yorumlar';

  @override
  String get npSimilar => 'Benzer';

  @override
  String npSimilarTo(String title) {
    return '$title benzeri';
  }

  @override
  String get npNoSimilar => 'Benzer parça bulunamadı';

  @override
  String get npUpNext => 'Sıradaki';

  @override
  String get npQueueEmpty => 'Sırada başka parça yok';

  @override
  String get npFromPrefix => 'Kaynak: ';

  @override
  String get npViewAlbum => 'Albüme Git';

  @override
  String get npViewArtist => 'Sanatçıya Git';

  @override
  String get menuPlayNext => 'Sıradaki Olarak Çal';

  @override
  String get menuAddedNext => 'Sırada çalınacak';

  @override
  String get menuAddToQueue => 'Sıraya Ekle';

  @override
  String get menuAddedToQueue => 'Sıraya eklendi';

  @override
  String get menuAddToPlaylist => 'Çalma Listesine Ekle';

  @override
  String get menuCreatePlaylist => 'Yeni Çalma Listesi';

  @override
  String get menuPlaylistNamePlaceholder => 'Çalma listesi adı';

  @override
  String get menuCreateAndAdd => 'Oluştur ve Ekle';

  @override
  String get menuPlaySimilar => 'Benzer Parçaları Çal';

  @override
  String get menuDislike => 'Beğenme';

  @override
  String get menuRemoveFromPlaylist => 'Çalma Listesinden Kaldır';

  @override
  String get menuRenamePlaylist => 'Çalma listesini yeniden adlandır';

  @override
  String get menuDeletePlaylist => 'Çalma listesini sil';

  @override
  String get shortcutGroupPlayback => 'Oynatma';

  @override
  String get shortcutGroupUi => 'Arayüz';

  @override
  String get shortcutGroupMediaKeys => 'Medya Tuşları';

  @override
  String get shortcutPlayPause => 'Çal / Duraklat';

  @override
  String get shortcutSpaceKey => 'Boşluk';

  @override
  String get shortcutSeekForward => '5 sn İleri Sar';

  @override
  String get shortcutSeekBackward => '5 sn Geri Sar';

  @override
  String get shortcutVolumeUp => 'Sesi Aç';

  @override
  String get shortcutVolumeDown => 'Sesi Kıs';

  @override
  String get shortcutMute => 'Sessize Al';

  @override
  String get shortcutRepeat => 'Yineleme Modu';

  @override
  String get shortcutLikeCurrent => 'Geçerli Parçayı Beğen';

  @override
  String get shortcutDismissOverlay => 'Şimdi Çalınan / Pencereyi Kapat';

  @override
  String get shortcutBack => 'Geri';

  @override
  String get shortcutForward => 'İleri';

  @override
  String get shortcutSwitchTab => 'Kenar Çubuğu Sekmesini Değiştir';

  @override
  String get shortcutKeyRangeTo => '-';

  @override
  String get shortcutMediaKeysLabel =>
      'Klavye medya tuşları ve kulaklık düğmeleri';

  @override
  String get shortcutTypingHintMac => 'Yazarken yalnızca ⌘F ve Esc etkindir';

  @override
  String get shortcutTypingHintOther =>
      'Yazarken yalnızca Ctrl+F ve Esc etkindir';

  @override
  String get menuBarSettings => 'Ayarlar…';

  @override
  String get menuBarView => 'Görünüm';

  @override
  String get menuBarWindow => 'Pencere';

  @override
  String get swatchLilac => 'Leylak';

  @override
  String get swatchSky => 'Gökyüzü';

  @override
  String get swatchMint => 'Nane';

  @override
  String get swatchSun => 'Güneş';

  @override
  String get swatchRose => 'Gül';

  @override
  String get swatchFlame => 'Alev';

  @override
  String get settingsGeneral => 'Genel';

  @override
  String get settingsShortcuts => 'Kısayollar';

  @override
  String get settingsPlugins => 'Eklentiler';

  @override
  String get settingsAbout => 'Hakkında';

  @override
  String get settingsAppearance => 'Görünüm';

  @override
  String get settingsLyrics => 'Şarkı Sözleri';

  @override
  String get settingsPlayback => 'Oynatma';

  @override
  String get settingsStorage => 'Depolama';

  @override
  String get settingsAccentColor => 'Vurgu Rengi';

  @override
  String get settingsLanguage => 'Dil';

  @override
  String get settingsLibraryDefaultPage => 'Varsayılan Kitaplık Sayfası';

  @override
  String get langSystem => 'Sistemi İzle';

  @override
  String get settingsMiniLyric =>
      'Mini oynatıcıda şarkı sözlerini her zaman göster';

  @override
  String get settingsKeepRunning =>
      'Pencere kapatıldığında arka planda çalışmaya devam et';

  @override
  String get settingsTrackChangeNotification =>
      'Parça değiştiğinde bildirim gönder';

  @override
  String get trayShowWindow => 'Pencereyi göster';

  @override
  String get trayQuit => 'Çıkış';

  @override
  String get settingsDynamicIsland => 'Dynamic Island';

  @override
  String get settingsDynamicIslandHint =>
      'Üst çentik çevresinde çalan parçayı gösterir; kontrolleri açmak için üzerine gelin';

  @override
  String get settingsDockArt =>
      'Çalarken Dock simgesi olarak albüm kapağını kullan';

  @override
  String aboutDownloadVersion(String version) {
    return '$version İndir';
  }

  @override
  String get aboutChecking => 'Denetleniyor…';

  @override
  String get aboutCheckUpdate => 'Güncellemeleri Denetle';

  @override
  String get aboutAutoCheck => 'Güncellemeleri otomatik denetle';

  @override
  String get aboutAnalytics => 'Anonim kullanım istatistikleri gönder';

  @override
  String get aboutSourceAndFeedback => 'Kaynak Kodu ve Geri Bildirim';

  @override
  String aboutVersion(String version) {
    return 'Sürüm $version';
  }

  @override
  String get aboutLogs => 'Günlük Dosyaları';

  @override
  String get aboutLogsHint => 'Sorun bildirirken ekleyin';

  @override
  String get aboutOpenFolder => 'Klasörü Aç';

  @override
  String get aboutOpen => 'Aç';

  @override
  String updaterNewVersion(String version) {
    return 'Yeni sürüm $version mevcut';
  }

  @override
  String get updaterUpToDate => 'Uygulama güncel';

  @override
  String get updaterCheckFailed => 'Güncellemeler denetlenemedi';

  @override
  String storageClearTitle(String size) {
    return '$size önbellek temizlensin mi?';
  }

  @override
  String get storageClearMessage =>
      'API, ses ve görsel önbellekleri temizlenecek\nve gerektiğinde yeniden indirilecektir.';

  @override
  String storageCleared(String size) {
    return '$size önbellek temizlendi';
  }

  @override
  String storageLimit(String size) {
    return '/ $size sınır';
  }

  @override
  String storageApi(String size) {
    return 'API $size';
  }

  @override
  String storageAudio(String size) {
    return 'Ses $size';
  }

  @override
  String storageImage(String size) {
    return 'Görsel $size';
  }

  @override
  String get storageClearing => 'Temizleniyor…';

  @override
  String get storageClearCache => 'Önbelleği Temizle';

  @override
  String get storageCacheLimit => 'Önbellek Sınırı';

  @override
  String get storageUnlimited => 'Sınırsız';

  @override
  String get storageCategoryImages => 'Görsel Önbelleği';

  @override
  String get storageCategoryAudio => 'Ses Önbelleği';

  @override
  String get storageCategoryApi => 'API Önbelleği';

  @override
  String get storageCategoryCoverColors => 'Kapak Rengi Önbelleği';

  @override
  String get storageCacheFolder => 'Önbellek Klasörü';

  @override
  String get storageChangeFolder => 'Değiştir';

  @override
  String get storageFolderChanged => 'Önbellek klasörü güncellendi';

  @override
  String get sourceMusicSource => 'Müzik Kaynağı';

  @override
  String get sourceLocal => 'Yerel Müzik';

  @override
  String get sourceLocalDesc => 'Bilgisayarınızdaki ses dosyalarını çalın';

  @override
  String get sourceBuiltIn => 'Yerleşik';

  @override
  String get sourceInUse => 'Etkin';

  @override
  String get sourceScanning => 'Taranıyor…';

  @override
  String get sourceNoFolders => 'Klasör eklenmedi';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return '$folders klasör, $albums albüm';
  }

  @override
  String get sourceAddFolderEllipsis => 'Müzik Klasörü Ekle…';

  @override
  String get sourceAddFolder => 'Klasör Ekle';

  @override
  String get sourceAddMusicFolder => 'Müzik Klasörü Ekle';

  @override
  String get sourceRescan => 'Yeniden Tara';

  @override
  String get sourceMusicFolders => 'Müzik Klasörleri';

  @override
  String get sourceNoFoldersAdded => 'Henüz müzik klasörü eklenmedi';

  @override
  String get sourceOpenInFileManager => 'Dosya Yöneticisinde Aç';

  @override
  String get sourceShowInFileManager => 'Dosya Yöneticisinde Göster';

  @override
  String get sourceStopScanningFolder => 'Bu klasörü taramayı durdur';

  @override
  String sourceSwitchedTo(String name) {
    return '\"$name\" kaynağına geçildi';
  }

  @override
  String get sourceFolderAlreadyScanned => 'Bu klasör zaten taranıyor';

  @override
  String get sourceNoMusicFound => 'Müzik bulunamadı';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return 'Taranıyor… $countString şarkı okundu';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '$countString klasör okunamadı ve atlandı';
  }

  @override
  String get sourceFolderUnreadable => 'Okunamadı, atlandı';

  @override
  String get sourceCancelScan => 'Taramayı İptal Et';

  @override
  String get sourceNotFound => 'Müzik kaynağı bulunamadı';

  @override
  String pluginsLoadedToast(int count) {
    return '$count eklenti yüklendi';
  }

  @override
  String get pluginFind => 'Eklenti Bul';

  @override
  String get pluginInstallTitle => 'Eklenti Yükle';

  @override
  String get pluginTabInstalled => 'Yüklü';

  @override
  String get pluginTabOfficial => 'Resmi';

  @override
  String get pluginOpenDir => 'Eklenti Klasörünü Aç';

  @override
  String get pluginThirdPartyHint =>
      'Üçüncü taraf eklentiler kendi geliştiricileri tarafından sürdürülür';

  @override
  String get pluginDevDocs => 'Eklenti Geliştirme Belgeleri ›';

  @override
  String get pluginComingSoon => 'Yakında';

  @override
  String get pluginInstallFromLink => 'Bağlantıdan Yükle';

  @override
  String get pluginInstallFromLinkHint => 'GitHub deposu, Release veya .zip';

  @override
  String pluginUninstallTitle(String name) {
    return '\"$name\" kaldırılsın mı?';
  }

  @override
  String get pluginUninstallMessage =>
      'Eklenti ayarları ve giriş verileri de silinecektir';

  @override
  String pluginUninstalled(String name) {
    return '\"$name\" kaldırıldı';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return 'Güncelleme mevcut: $version';
  }

  @override
  String pluginNeedSetting(String field) {
    return '$field gerekli';
  }

  @override
  String pluginSignedInAs(String name) {
    return '$name olarak giriş yapıldı';
  }

  @override
  String pluginDisabledToast(String name) {
    return '\"$name\" devre dışı bırakıldı';
  }

  @override
  String pluginEnabledToast(String name) {
    return '\"$name\" etkinleştirildi';
  }

  @override
  String get pluginHasUpdate => 'Güncelleme';

  @override
  String get pluginSignInAccount => 'Giriş Yap';

  @override
  String get pluginSettingsEllipsis => 'Eklenti Ayarları…';

  @override
  String get pluginDisable => 'Eklentiyi Devre Dışı Bırak';

  @override
  String get pluginReload => 'Eklentileri Yeniden Yükle';

  @override
  String get pluginUninstallEllipsis => 'Eklentiyi Kaldır…';

  @override
  String get pluginDeleteEllipsis => 'Eklentiyi Sil…';

  @override
  String get pluginDisabledBadge => 'Devre Dışı';

  @override
  String get pluginNotLoadedBadge => 'Yüklenmedi';

  @override
  String get pluginNotLoadedStatus => 'Eklenti yüklenemedi';

  @override
  String get pluginEmptyTitle => 'Henüz eklenti yüklenmedi';

  @override
  String get pluginEmptyHint => 'GitHub bağlantısıyla yükleyin';

  @override
  String get pluginSettingsTitle => 'Eklenti Ayarları';

  @override
  String get pluginTestConnection => 'Bağlantıyı Test Et';

  @override
  String get pluginTesting => 'Test ediliyor…';

  @override
  String get pluginTestOk => 'Bağlandı';

  @override
  String get pluginSectionAccount => 'Hesap';

  @override
  String get pluginSectionCapabilities => 'Özellikler';

  @override
  String get pluginSectionPermissions => 'İzinler';

  @override
  String get pluginDisabledHint =>
      'Eklenti devre dışı. Kullanmak için etkinleştirin';

  @override
  String get pluginUninstallBtn => 'Eklentiyi Kaldır';

  @override
  String get pluginSignInSyncHint =>
      'Favorileri ve çalma listelerini eşitlemek için giriş yapın';

  @override
  String get pluginGetIt => 'Al ›';

  @override
  String pluginUpdatedToast(String name) {
    return '\"$name\" güncellendi';
  }

  @override
  String pluginInstalledToast(String name) {
    return '\"$name\" yüklendi';
  }

  @override
  String pluginInstallFailed(String error) {
    return 'Yükleme başarısız: $error';
  }

  @override
  String get pluginInstallPrompt =>
      'Bir GitHub deposu adresi\nveya eklenti indirme bağlantısı yapıştırın';

  @override
  String get pluginInstallPlaceholder => 'github.com/sahip/depo';

  @override
  String get pluginInstallSupportHint =>
      'GitHub depoları, Release, plugin.json ve .zip bağlantıları desteklenir';

  @override
  String get pluginReading => 'Okunuyor…';

  @override
  String get pluginNextStep => 'İleri';

  @override
  String get pluginInstallFromLocal => 'Yerel klasörden yükle…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', $ago yayımlandı';
  }

  @override
  String get pluginLocalFolder => 'Yerel klasör';

  @override
  String get pluginLatestCode => 'En son kod';

  @override
  String pluginInstalledVersion(String version) {
    return 'Yüklü $version';
  }

  @override
  String get pluginPermissionsNeeded => 'Gerekli İzinler';

  @override
  String get pluginPermNoNetwork => 'Ağ erişimi yok';

  @override
  String get pluginPermNoNetworkDetail => 'Hiçbir web sitesine bağlanmaz';

  @override
  String get pluginPermAnyWebsite => 'Herhangi bir web sitesi';

  @override
  String get pluginPermAnyWebsiteDetail =>
      'Herhangi bir web sitesine bağlanabilir';

  @override
  String get pluginPermAnyWebsiteFull => 'Herhangi bir web sitesine erişebilir';

  @override
  String get pluginPermNetwork => 'Ağ erişimi';

  @override
  String get pluginPermPlayerState => 'Oynatma durumunu oku';

  @override
  String get pluginPermPlayerStateDetail =>
      'Geçerli parçayı, çal/duraklat durumunu ve konumu görebilir';

  @override
  String get pluginPermPlayerLyrics => 'Geçerli şarkı sözlerini oku';

  @override
  String get pluginPermPlayerLyricsDetail =>
      'Geçerli parçanın sözlerini ve çevirisini görebilir';

  @override
  String get pluginPermSignInDetail =>
      'Giriş sayfası açar ve giriş sonrası çerezleri okur';

  @override
  String get pluginPermProcess => 'Yerel programları çalıştır';

  @override
  String get pluginPermProcessBadge => 'Ayrı izin gerekir';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. Varsayılan olarak kapalıdır; eklenti ayarlarından açılabilir';
  }

  @override
  String get pluginPermIpc => 'Yerel uygulamalara bağlan';

  @override
  String pluginPermIpcDetail(String names) {
    return 'Bu bilgisayardaki diğer uygulamalarla iletişim kurar: $names';
  }

  @override
  String get pluginPermStorage => 'Yerel depolama';

  @override
  String get pluginPermStorageDetail =>
      'Ayarları, giriş durumunu ve önbelleği saklar';

  @override
  String get pluginCapabilitiesProvided => 'Sağlanan Özellikler';

  @override
  String get pluginNavIconHint => 'Simgeli öğeler kenar çubuğuna eklenir';

  @override
  String get pluginTrustHint =>
      'Yalnızca güvendiğiniz kaynaklardan eklenti yükleyin';

  @override
  String get pluginInstalling => 'Yükleniyor…';

  @override
  String get pluginYourServer => 'yapılandırdığınız sunucu';

  @override
  String pluginCanAccessHosts(String hosts) {
    return '$hosts erişimi';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return '$hosts ve toplam $count adrese erişim';
  }

  @override
  String get pluginOnlyYourServer =>
      'Yalnızca ayarlarda belirtilen sunucuya erişir';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts ve ayarlarda belirtilen sunucu';
  }

  @override
  String get pluginAnyProgram => 'Herhangi bir yerel program';

  @override
  String get officialJellyfinDesc => 'Bir Jellyfin sunucusuna bağlanın';

  @override
  String get officialPlexDesc => 'Plex Media Server\'a bağlanın';

  @override
  String get officialSubsonicDesc =>
      'Navidrome ve diğer Subsonic sunucularına bağlanın';

  @override
  String get officialEmbyDesc => 'Bir Emby sunucusuna bağlanın';

  @override
  String get officialLastfmDesc => 'Dinlediklerinizi Last.fm\'e kaydedin';

  @override
  String get officialListenbrainzDesc =>
      'ListenBrainz veya kendi sunucunuza scrobble gönderin';

  @override
  String get officialDiscordDesc => 'Dinlediğiniz şarkıyı Discord\'da gösterin';

  @override
  String get officialWebdavDesc =>
      'NAS, Nextcloud veya OpenList gibi WebDAV sunucularından müzik çalın';

  @override
  String get capSuggest => 'Öneriler';

  @override
  String get capLyrics => 'Şarkı Sözleri';

  @override
  String get capPlaylist => 'Çalma Listeleri';

  @override
  String get capEditPlaylist => 'Liste Düzenleme';

  @override
  String get capFavorites => 'Favoriler';

  @override
  String get capAlbum => 'Albümler';

  @override
  String get capArtist => 'Sanatçılar';

  @override
  String get capRadio => 'Radyo';

  @override
  String get capSimilar => 'Benzer';

  @override
  String get capHistory => 'Geçmiş';

  @override
  String get capScrobble => 'Scrobbling';

  @override
  String get capPlaybackStatus => 'Oynatma Durumu';

  @override
  String get capDislike => 'Beğenmeme';

  @override
  String get capTrackMenu => 'Parça Menüsü';

  @override
  String get mcpPortRangeError =>
      'Bağlantı noktası 1024 ile 65535 arasında olmalıdır';

  @override
  String mcpPortUpdated(int port) {
    return 'Bağlantı noktası $port olarak güncellendi';
  }

  @override
  String mcpCopiedLabel(String label) {
    return '$label kopyalandı';
  }

  @override
  String mcpRunning(String url) {
    return 'Çalışıyor · $url';
  }

  @override
  String get mcpStopped => 'Durduruldu';

  @override
  String get mcpEnableLocal => 'Yerel MCP Sunucusunu Etkinleştir';

  @override
  String get mcpEnableHint =>
      'Harici yapay zeka istemcilerinin oynatma ve arama yapması için yalnızca 127.0.0.1 adresini dinler';

  @override
  String mcpSessions(int count) {
    return '$count oturum';
  }

  @override
  String get mcpListenPort => 'Bağlantı Noktası';

  @override
  String get mcpPortHint => 'Varsayılan 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'MCP Gecikmeli Yükleme Modu';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return 'Başlangıçta $core temel araç + istek üzerine $lazy genişletilmiş araç sunar';
  }

  @override
  String mcpLazyHintOff(int total) {
    return 'Geçerli kaynağın desteklediği tüm $total aracı sunar';
  }

  @override
  String get mcpReadOnly => 'Salt Okunur Güvenli Mod';

  @override
  String get mcpReadOnlyHint =>
      'Çalma listesi düzenleme, yorum yapma ve beğenme gibi yazma işlemlerini engeller';

  @override
  String get mcpAuthSection => 'Kimlik Doğrulama';

  @override
  String get mcpRequireToken => 'Bearer Token Gerektir';

  @override
  String get mcpRequireTokenHint =>
      'İstemciler Authorization: Bearer <token> üstbilgisini göndermelidir';

  @override
  String get mcpHttpConfigTitle => 'İstemci Yapılandırması (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Antigravity, Cursor ve Claude gibi HTTP MCP istemcileri için:';

  @override
  String get mcpCopyHttpConfig => 'HTTP Yapılandırmasını Kopyala';

  @override
  String get mcpHttpConfigLabel => 'Streamable HTTP yapılandırması';

  @override
  String get mcpStdioConfigTitle =>
      'Stdio Köprü Yapılandırması (Otomatik Uyandırma)';

  @override
  String get mcpStdioConfigDesc =>
      'Yalnızca stdio destekleyen istemciler için; uygulama kapalıysa arka planda otomatik başlatır:';

  @override
  String get mcpCopyStdioConfig => 'Stdio Yapılandırmasını Kopyala';

  @override
  String get mcpStdioConfigLabel => 'Stdio köprü yapılandırması';

  @override
  String mcpPortStartFailed(int port, String error) {
    return '$port bağlantı noktasında başlatılamadı: $error';
  }

  @override
  String get tabSongs => 'Şarkılar';

  @override
  String get tabAlbums => 'Albümler';

  @override
  String get tabPlaylists => 'Çalma Listeleri';

  @override
  String get tabArtists => 'Sanatçılar';

  @override
  String get tabArtistSearch => 'Sanatçılar';

  @override
  String get sortTitleAZ => 'Başlık A-Z';

  @override
  String get sortTitleZA => 'Başlık Z-A';

  @override
  String get sortReleaseDate => 'Yayın Tarihi';

  @override
  String get sortDefault => 'Varsayılan';

  @override
  String get sortAddedTime => 'Eklenme Tarihi';

  @override
  String get sortArtistAZ => 'Sanatçı A-Z';

  @override
  String get sortArtistZA => 'Sanatçı Z-A';

  @override
  String get sortAlbumAZ => 'Albüm A-Z';

  @override
  String get sortAlbumZA => 'Albüm Z-A';

  @override
  String get libraryEmptyTitle => 'Kitaplığınız boş';

  @override
  String get libraryAddSource => 'Müzik Kaynağı Ekle';

  @override
  String get libraryNoAlbums => 'Henüz albüm yok';

  @override
  String get libraryNoSongs => 'Henüz şarkı yok';

  @override
  String get libraryNoPlaylists => 'Henüz çalma listesi yok';

  @override
  String get libraryNoArtists => 'Henüz sanatçı yok';

  @override
  String get libraryEarlier => 'Daha Eski';

  @override
  String get libraryCreatedByMe => 'Oluşturduklarım';

  @override
  String get libraryCollected => 'Kaydedilenler';

  @override
  String countTracks(int count) {
    return '$count parça';
  }

  @override
  String countSongs(int count) {
    return '$count şarkı';
  }

  @override
  String countAlbums(int count) {
    return '$count albüm';
  }

  @override
  String countPlays(String count) {
    return '$count çalma';
  }

  @override
  String countComments(String count) {
    return '$count yorum';
  }

  @override
  String durationHours(int count) {
    return '$count sa';
  }

  @override
  String durationMinutes(int count) {
    return '$count dk';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks parça · $minutes dk';
  }

  @override
  String get albumNotFound => 'Albüm bulunamadı';

  @override
  String get albumKindAlbum => 'Albüm';

  @override
  String get albumKindSingle => 'Single';

  @override
  String get albumKindCompilation => 'Derleme';

  @override
  String get albumTracksTitle => 'Parçalar';

  @override
  String albumReleasedIn(int year) {
    return '$year yılında yayınlandı';
  }

  @override
  String albumReleasedOn(String date) {
    return 'Yayın tarihi: $date';
  }

  @override
  String artistFollowed(String name) {
    return '$name takip edildi';
  }

  @override
  String get artistUnfollowed => 'Takip bırakıldı';

  @override
  String get artistFollowFailed => 'Takip edilemedi, daha sonra tekrar deneyin';

  @override
  String get artistUnfollowFailed =>
      'Takip bırakılamadı, daha sonra tekrar deneyin';

  @override
  String get artistSimilar => 'Benzer Sanatçılar';

  @override
  String artistHotTracksOf(String name) {
    return '$name Popüler Parçaları';
  }

  @override
  String get artistLatestRelease => 'Son Yayın';

  @override
  String get artistHotTracks => 'Popüler Parçalar';

  @override
  String get artistSinglesAndEps => 'Single ve EP\'ler';

  @override
  String get playlistSearchPlaceholder => 'Çalma listesinde ara';

  @override
  String playlistDeleteConfirmTitle(String name) {
    return '\"$name\" silinsin mi?';
  }

  @override
  String get playlistDeleteConfirmMessage =>
      'Bu çalma listesi kalıcı olarak silinecek.';

  @override
  String get playlistColTitle => 'Başlık';

  @override
  String get playlistColAlbum => 'Albüm';

  @override
  String get playlistColAdded => 'Eklenme';

  @override
  String get playlistEmpty => 'Bu çalma listesinde henüz parça yok';

  @override
  String playlistNoMatch(String query) {
    return '\"$query\" için sonuç bulunamadı';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\" etiketinde $count parça var';
  }

  @override
  String get searchPlaceholder => 'Şarkı, albüm, sanatçı ve çalma listesi ara';

  @override
  String get searchSuggestions => 'Arama önerileri';

  @override
  String get searchUnsupported => 'Bu eklenti aramayı desteklemiyor.';

  @override
  String get searchRecent => 'Son Aramalar';

  @override
  String get searchRecentResults => 'Son Sonuçlar';

  @override
  String get searchHot => 'Popüler';

  @override
  String get searchRemoveHistory => 'Geçmişten kaldır';

  @override
  String get searchNoSongs => 'Şarkı bulunamadı';

  @override
  String get searchNoAlbums => 'Albüm bulunamadı';

  @override
  String get searchNoArtists => 'Sanatçı bulunamadı';

  @override
  String get searchNoPlaylists => 'Çalma listesi bulunamadı';

  @override
  String searchNoResults(String query) {
    return '\"$query\" için sonuç bulunamadı';
  }

  @override
  String searchViewAllSongs(int count) {
    return 'Tüm $count şarkıyı gör';
  }

  @override
  String searchViewAllAlbums(int count) {
    return 'Tüm $count albümü gör';
  }

  @override
  String searchAllCount(int count) {
    return 'Tümü ($count)';
  }

  @override
  String searchQueueName(String query) {
    return 'Ara \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return 'Arama: $query';
  }

  @override
  String get commentSortHot => 'Popüler';

  @override
  String get commentSortLatest => 'En Yeni';

  @override
  String get commentWrite => 'Yorum Yaz';

  @override
  String get commentEmpty => 'Henüz yorum yok';

  @override
  String get commentLoadFailed => 'Yorumlar yüklenemedi';

  @override
  String get commentLikeFailed => 'Beğenilemedi';

  @override
  String get commentAnonymous => 'Anonim';

  @override
  String get commentReply => 'Yanıtla';

  @override
  String get commentPosted => 'Yorum gönderildi';

  @override
  String get commentReplyPosted => 'Yanıt gönderildi';

  @override
  String get commentPostFailed => 'Gönderilemedi';

  @override
  String get commentWriteTo => 'Yorum yap:';

  @override
  String get commentPosting => 'Gönderiliyor…';

  @override
  String get commentPost => 'Gönder';

  @override
  String get commentPlaceholder => 'Bir yorum yazın…';

  @override
  String commentReplyPlaceholder(String name) {
    return '$name kişisine yanıt ver…';
  }

  @override
  String get profileLocalUnsupported =>
      'Yerel Müzik için profil sayfası yoktur.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\" için profil sayfası yoktur.';
  }

  @override
  String profileSignInHint(String name) {
    return 'Profilinizi görmek için \"$name\" hesabınıza giriş yapın.';
  }

  @override
  String get profileTopArtists => 'En Çok Dinlenen Sanatçılar';

  @override
  String get profileMostPlayed => 'En Çok Çalınanlar';

  @override
  String get profileMyPlaylists => 'Çalma Listelerim';

  @override
  String signOutConfirmTitle(String name) {
    return '\"$name\" hesabından çıkılsın mı?';
  }

  @override
  String get signOutConfirmMessage =>
      'Bu kaynağa ait kitaplık, çalma listeleri ve öneriler\ntekrar giriş yapana kadar gizlenecektir.';

  @override
  String signInDialogTitle(String name) {
    return '$name Giriş';
  }

  @override
  String pluginUiFrom(String name) {
    return 'Kaynak: $name';
  }

  @override
  String get signInQrFailed => 'QR kod oluşturulamadı';

  @override
  String get remoteNeedSignIn => 'Giriş yapmanız gerekiyor';

  @override
  String remoteErrorKind(String kind) {
    return 'Hata ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return '$id eklentisi yüklü değil. Ayarlar\'dan eklentileri yeniden yükleyebilirsiniz.';
  }

  @override
  String get remoteSwitchToLocalHint =>
      'Ayarlar\'dan Yerel Müzik\'e dönebilirsiniz';

  @override
  String get remoteNoDiscover =>
      'Bu eklentinin Keşfet sayfası yok. Arama\'yı deneyin.';

  @override
  String get remoteNoHome =>
      'Bu eklentinin Ana Sayfası yok. Arama\'yı deneyin.';

  @override
  String get remoteNoContent => 'Burada henüz içerik yok.';

  @override
  String get remotePlayAlbumFailed =>
      'Bu albüm çalınamadı, daha sonra tekrar deneyin';

  @override
  String get greetingLateNight => 'İyi geceler';

  @override
  String get greetingMorning => 'Günaydın';

  @override
  String get greetingNoon => 'İyi günler';

  @override
  String get greetingAfternoon => 'İyi günler';

  @override
  String get greetingEvening => 'İyi akşamlar';

  @override
  String get localRecentlyAdded => 'Son Eklenenler';

  @override
  String get localEmptyHint =>
      'Henüz şarkı yok. Ayarlar\'dan müzik klasörü ekleyin';

  @override
  String get localArtistNotFound => 'Sanatçı bulunamadı';

  @override
  String get localFileMovedOrDeleted => 'Dosya taşındı veya silindi';

  @override
  String get timeJustNow => 'Az önce';

  @override
  String timeMinutesAgo(int count) {
    return '$count dk önce';
  }

  @override
  String timeHoursAgo(int count) {
    return '$count sa önce';
  }

  @override
  String timeDaysAgo(int count) {
    return '$count gün önce';
  }

  @override
  String timeMonthsAgo(int count) {
    return '$count ay önce';
  }

  @override
  String timeYearsAgo(int count) {
    return '$count yıl önce';
  }

  @override
  String get timeToday => 'Bugün';

  @override
  String get timeYesterday => 'Dün';

  @override
  String dateYear(int year) {
    return '$year';
  }

  @override
  String dateYearMonth(int year, int month) {
    return '$month.$year';
  }

  @override
  String dateMonthDay(int month, int day) {
    return '$day.$month';
  }

  @override
  String dateYearMonthDay(int year, int month, int day) {
    return '$day.$month.$year';
  }

  @override
  String toastSignedInAs(String name) {
    return 'Giriş yapıldı: $name';
  }

  @override
  String get toastNotSignedIn => 'Giriş yapılmadı';

  @override
  String get toastSignOutFailed => 'Çıkış yapılamadı';

  @override
  String get toastPlayAlbumFailed => 'Bu albüm çalınamadı';

  @override
  String get toastPlayPlaylistFailed => 'Bu çalma listesi çalınamadı';

  @override
  String toastPlaybackError(String error) {
    return 'Oynatma hatası: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return '\"$title\" çalınamıyor';
  }

  @override
  String toastStationEmpty(String name) {
    return '$name içinde parça yok';
  }

  @override
  String toastStationOpenFailed(String name) {
    return '$name açılamadı';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return '\"$name\" listesine eklendi';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return '\"$name\" listesine eklenemedi';
  }

  @override
  String toastPlaylistCreated(String name) {
    return '\"$name\" çalma listesi oluşturuldu';
  }

  @override
  String get toastCreatePlaylistFailed => 'Çalma listesi oluşturulamadı';

  @override
  String get toastRemovedFromPlaylist => 'Çalma listesinden kaldırıldı';

  @override
  String get toastRemoveFromPlaylistFailed => 'Çalma listesinden kaldırılamadı';

  @override
  String toastPlaylistRenamed(String name) {
    return '\"$name\" olarak yeniden adlandırıldı';
  }

  @override
  String get toastRenamePlaylistFailed =>
      'Çalma listesi yeniden adlandırılamadı';

  @override
  String toastPlaylistDeleted(String name) {
    return '\"$name\" silindi';
  }

  @override
  String get toastDeletePlaylistFailed => 'Çalma listesi silinemedi';

  @override
  String get toastMovePlaylistTrackFailed => 'Parça sırası değiştirilemedi';

  @override
  String get toastNoSimilarFound => 'Benzer parça bulunamadı';

  @override
  String toastSimilarQueueName(String title) {
    return '\"$title\" benzeri parçalar';
  }

  @override
  String get toastFindSimilarFailed => 'Benzer parçalar bulunamadı';

  @override
  String toastActionFailed(String title) {
    return '\"$title\" başarısız oldu';
  }

  @override
  String get toastDisliked => 'Buna benzer daha az parça önereceğiz';

  @override
  String toastDislikeFailed(String name) {
    return '$name bilgilendirilemedi';
  }

  @override
  String get toastLikeFailed => 'Bu parça beğenilemedi';

  @override
  String get toastUnlikeFailed => 'Beğeni kaldırılamadı';

  @override
  String get toastSaveAlbumFailed => 'Bu albüm kaydedilemedi';

  @override
  String get toastUnsaveAlbumFailed => 'Bu albüm kaldırılamadı';

  @override
  String toastAlbumSaved(String title) {
    return '\"$title\" kaydedildi';
  }

  @override
  String get toastAlbumUnsaved => 'Kitaplıktan kaldırıldı';

  @override
  String get toastSavePlaylistFailed => 'Bu çalma listesi kaydedilemedi';

  @override
  String get toastUnsavePlaylistFailed => 'Bu çalma listesi kaldırılamadı';

  @override
  String toastPlaylistSaved(String title) {
    return '\"$title\" kaydedildi';
  }

  @override
  String get toastPlaylistUnsaved => 'Kitaplıktan kaldırıldı';

  @override
  String pluginErrIdTaken(String id) {
    return '$id kimliği zaten kullanımda';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'YesPlayMusic $required veya üzeri gerekir (mevcut: $current)';
  }

  @override
  String get pluginErrEmptyLink => 'Lütfen bir bağlantı girin';

  @override
  String get pluginErrInvalidLink => 'Geçersiz bağlantı';

  @override
  String pluginErrDownloadNetwork(String error) {
    return 'İndirme başarısız, ağınızı kontrol edin: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return '$slug GitHub deposu bulunamadı';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return '$path içinde plugin.json bulunamadı';
  }

  @override
  String get pluginErrNoManifestInLink =>
      'Bu bağlantıda plugin.json bulunamadı';

  @override
  String pluginErrMissingEntry(String file) {
    return 'Eklentide $file giriş dosyası eksik';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return 'Bulunamadı: $url';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'GitHub isteği geçici olarak reddetti (hız sınırı). Lütfen daha sonra tekrar deneyin';

  @override
  String pluginErrDownloadHttp(int code) {
    return 'İndirme başarısız: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => 'Eklenti çok büyük (50 MB sınırını aşıyor)';

  @override
  String get pluginErrInvalidZip =>
      'İndirilen dosya geçerli bir .zip arşivi değil';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json geçerli bir JSON değil: $error';
  }

  @override
  String get pluginErrManifestObject =>
      'plugin.json bir JSON nesnesi olmalıdır';

  @override
  String pluginErrManifestPlayer(String value) {
    return 'permissions.player desteklenmeyen \"$value\" değerini içeriyor; yalnızca \"state\" ve \"lyrics\" desteklenir';
  }

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\" yalnızca küçük harf, rakam ve . _ - içerebilir';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\" ayrılmıştır';

  @override
  String get pluginErrManifestNoName => 'name alanı eksik';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\" eklenti klasörü içinde bir .js dosyası olmalıdır';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\" eklenti klasörü içinde png, jpg veya webp dosyası olmalıdır';
  }

  @override
  String pluginErrStopped(String name) {
    return '$name durduruldu';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: plugin.json eksik';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name, YesPlayMusic $version veya üzerini gerektirir';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: eklenti işlemi beklenmedik şekilde sonlandı';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op bir nesne döndürmedi';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op bir dizi döndürmedi';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name geçersiz bir akış URL\'si döndürdü';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return 'Yinelenen eklenti kimliği: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return 'Eklenti $seconds sn içinde yanıt vermedi ve devre dışı bırakıldı';
  }

  @override
  String get pluginErrOomDisabled =>
      'Eklenti belleği tükendi ve devre dışı bırakıldı';

  @override
  String get pluginErrLoadTimeout => 'Yükleme zaman aşımına uğradı';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return '$op zaman aşımına uğradı ($seconds sn)';
  }

  @override
  String get pluginErrClosed => 'Eklenti kapatıldı';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name, $op işlemini desteklemiyor';
  }

  @override
  String sourceErrNotFound(String source) {
    return 'Kaynak bulunamadı: $source';
  }

  @override
  String get actionReplace => 'Değiştir';

  @override
  String pluginIdConflict(String name, String source) {
    return '\"$name\" aynı kimlikle farklı bir kaynaktan ($source) zaten yüklü. Değiştirmek ayarlarını, giriş durumunu ve verilen izinleri temizler.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return '\"$name\" aynı kimlikle zaten yüklü ancak aynı kaynaktan geldiği doğrulanamıyor. Değiştirmek ayarlarını, giriş durumunu ve verilen izinleri temizler.';
  }

  @override
  String get pluginCheckUpdate => 'Güncellemeleri Denetle';

  @override
  String pluginUpToDate(String name) {
    return '\"$name\" güncel';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '\"$name\", $version sürümüne güncellenebilir';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return 'Güncellemeler denetlenemedi: $error';
  }

  @override
  String get pluginSectionUpdates => 'Güncellemeler';

  @override
  String get pluginAutoUpdate => 'Otomatik Güncelle';

  @override
  String get pluginAutoUpdateDetail =>
      'Yeni sürümleri arka planda yükler. Yeni izin isteyen sürümler yine onayınızı gerektirir.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'Yalnızca GitHub\'dan yüklenen veya plugin.json içinde GitHub deposu belirtilen eklentiler için geçerlidir.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return '\"$name\", $version sürümüne güncellendi';
  }

  @override
  String get settingsReplayGain => 'Ses Düzeyi Normalleştirme';

  @override
  String get settingsReplayGainHint =>
      'Tüm parçaları benzer ses yüksekliğinde çalar';

  @override
  String get gainModeOff => 'Kapalı';

  @override
  String get gainModeTrack => 'Parça Bazlı';

  @override
  String get gainModeAlbum => 'Albüm Bazlı';

  @override
  String get gainModeSmart => 'Akıllı';

  @override
  String get gainModeOffInfo => 'Parçalar orijinal ses düzeyinde çalınır.';

  @override
  String get gainModeTrackInfo =>
      'Her parça benzer ses yüksekliğine ayarlanır. Karışık çalma veya farklı albümlerden oluşan listeler için uygundur.';

  @override
  String get gainModeAlbumInfo =>
      'Tüm albüm birlikte ayarlanır, parçalar arasındaki dinamik farklar korunur. Albümleri baştan sona dinlemek için idealdir.';

  @override
  String get gainModeSmartInfo =>
      'Bir albümü sırayla çalarken Albüm Bazlı, diğer durumlarda (karışık, çalma listesi, radyo) Parça Bazlı kullanılır.';

  @override
  String get gainModeNote =>
      'Dosyada ReplayGain etiketleri veya eklentiden ses yüksekliği bilgisi gerekir. İkisi de olmayan parçalar ayarlanmaz.';

  @override
  String get settingsEqualizer => 'Ekolayzer';

  @override
  String get eqPresetFlat => 'Düz';

  @override
  String get eqPresetPop => 'Pop';

  @override
  String get eqPresetRock => 'Rock';

  @override
  String get eqPresetVocal => 'Vokal';

  @override
  String get eqPresetBassBoost => 'Bas Artırma';

  @override
  String get eqPresetTrebleBoost => 'Tiz Artırma';

  @override
  String get eqPresetClassical => 'Klasik';

  @override
  String get eqPresetJazz => 'Caz';

  @override
  String get eqPresetElectronic => 'Elektronik';

  @override
  String get eqPresetCustom => 'Özel';

  @override
  String get sleepTimer => 'Uyku Zamanlayıcısı';

  @override
  String sleepMinutes(int n) {
    return '$n dk';
  }

  @override
  String get sleepCustom => 'Özel…';

  @override
  String get sleepAfterTrack => 'Bu Parça Bitince';

  @override
  String get sleepOff => 'Zamanlayıcıyı Kapat';

  @override
  String sleepLeft(String time) {
    return '$time kaldı';
  }

  @override
  String get sleepCustomTitle => 'Oynatmayı Durdurma Süresi';

  @override
  String get sleepCustomPlaceholder => 'Dakika';

  @override
  String get sleepCustomAction => 'Başlat';

  @override
  String toastSleepIn(int n) {
    return 'Oynatma $n dk sonra duracak';
  }

  @override
  String get toastSleepAfterTrack => 'Oynatma bu parçadan sonra duracak';

  @override
  String get toastSleepOff => 'Uyku zamanlayıcısı kapatıldı';

  @override
  String get shortcutEnableGlobal => 'Genel kısayolları etkinleştir';

  @override
  String get shortcutResetDefaults => 'Varsayılanları Sıfırla';

  @override
  String get shortcutColumnAction => 'İşlem';

  @override
  String get shortcutScopeApp => 'Uygulama İçi';

  @override
  String get shortcutScopeGlobal => 'Genel';

  @override
  String get shortcutUnset => 'Atanmadı';

  @override
  String get shortcutOpenSearch => 'Aramayı Aç';

  @override
  String get shortcutModifiers => 'Değiştiriciler';

  @override
  String get shortcutMainKey => 'Tuş';

  @override
  String get shortcutMoreKeys => 'Diğer Tuşlar';

  @override
  String get shortcutCommonKeys => 'Yaygın Tuşlar';

  @override
  String get shortcutClear => 'Temizle';

  @override
  String get shortcutReplace => 'Değiştir';

  @override
  String shortcutConflictUsedBy(String action) {
    return '\"$action\" tarafından kullanılıyor';
  }

  @override
  String get pluginInstallFromZip => '.zip dosyasından yükle…';

  @override
  String get pluginLocalZip => 'Yerel .zip';

  @override
  String get pluginSyncLocal => 'Yerelden Eşitle';

  @override
  String get actionSync => 'Eşitle';

  @override
  String get pluginSyncing => 'Eşitleniyor…';

  @override
  String pluginSyncedToast(String name) {
    return '\"$name\" eşitlendi';
  }

  @override
  String get pluginLocalSourceMissingTitle => 'Yerel klasör bulunamadı';

  @override
  String get pluginLocalSourceMissingMessage =>
      'Orijinal klasör taşınmış veya okunamıyor. Eşitlemek için yeni bir klasör seçin.';

  @override
  String get pluginChooseFolder => 'Klasör Seç';

  @override
  String get pluginErrSyncSymlink =>
      'Sembolik bağlantılı eklentilerin üzerine yazılamaz; eklentileri yeniden yükleyin';

  @override
  String get pluginErrSyncOverlap =>
      'Kaynak klasör yüklü eklenti diziniyle çakışıyor';

  @override
  String pluginErrSyncIdMismatch(String expected, String actual) {
    return 'Klasör \"$actual\" eklentisini içeriyor, beklenen \"$expected\"';
  }

  @override
  String get pluginDiagnostics => 'Tanılama';

  @override
  String get pluginDiagnosticsEmpty => 'Henüz tanılama kaydı yok';

  @override
  String get pluginDiagnosticsEmptySub =>
      'Bu oturumdaki konsol çıktıları, yaşam döngüsü olayları ve çağrı sonuçları burada görünür';

  @override
  String get pluginDiagnosticsKindConsole => 'Konsol';

  @override
  String get pluginDiagnosticsKindLifecycle => 'Yaşam Döngüsü';

  @override
  String get pluginDiagnosticsKindCall => 'İşlem Çağrısı';

  @override
  String get pluginDiagnosticsOk => 'Başarılı';

  @override
  String get pluginDiagnosticsFailed => 'Başarısız';
}
