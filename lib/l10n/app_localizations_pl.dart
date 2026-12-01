// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Polish (`pl`).
class AppLocalizationsPl extends AppLocalizations {
  AppLocalizationsPl([String locale = 'pl']) : super(locale);

  @override
  String get navHome => 'Główna';

  @override
  String get navDiscover => 'Odkrywaj';

  @override
  String get navLibrary => 'Biblioteka';

  @override
  String get navSearch => 'Szukaj';

  @override
  String get navSearchPage => 'Szukaj';

  @override
  String get navSettings => 'Ustawienia';

  @override
  String get navProfile => 'Profil';

  @override
  String get actionPlay => 'Odtwórz';

  @override
  String get actionPause => 'Wstrzymaj';

  @override
  String get actionPlayAll => 'Odtwórz wszystko';

  @override
  String get actionShuffle => 'Losowo';

  @override
  String get actionNext => 'Następny';

  @override
  String get actionPrev => 'Poprzedni';

  @override
  String get actionLike => 'Polub';

  @override
  String get actionUnlike => 'Usuń z polubionych';

  @override
  String get actionSaveAlbum => 'Zapisz album';

  @override
  String get actionSavePlaylist => 'Zapisz playlistę';

  @override
  String get actionUnsave => 'Usuń z biblioteki';

  @override
  String get actionFollow => 'Obserwuj';

  @override
  String get actionFollowing => 'Obserwujesz';

  @override
  String get actionUnfollow => 'Przestań obserwować';

  @override
  String get actionMore => 'Więcej';

  @override
  String get actionBack => 'Wstecz';

  @override
  String get actionClose => 'Zamknij';

  @override
  String get windowMinimize => 'Minimalizuj';

  @override
  String get windowMaximize => 'Maksymalizuj';

  @override
  String get windowRestore => 'Przywróć rozmiar';

  @override
  String get actionCancel => 'Anuluj';

  @override
  String get actionConfirm => 'OK';

  @override
  String get actionClear => 'Wyczyść';

  @override
  String get actionClearShort => 'Wyczyść';

  @override
  String get actionRetry => 'Ponów';

  @override
  String get actionOpen => 'Otwórz';

  @override
  String get actionSave => 'Zapisz';

  @override
  String get actionSaving => 'Zapisywanie…';

  @override
  String get actionDone => 'Gotowe';

  @override
  String get actionApply => 'Zastosuj';

  @override
  String get actionCopy => 'Kopiuj';

  @override
  String get actionReset => 'Resetuj';

  @override
  String get actionAdd => 'Dodaj';

  @override
  String get actionSelect => 'Wybierz';

  @override
  String get actionAll => 'Wszystko';

  @override
  String get actionCollapse => 'Zwiń';

  @override
  String get actionExpandAllCategories => 'Wszystkie kategorie';

  @override
  String get actionPrevPage => 'Poprzednia strona';

  @override
  String get actionNextPage => 'Następna strona';

  @override
  String get actionViewFullText => 'Czytaj więcej';

  @override
  String get actionShow => 'Pokaż';

  @override
  String get actionHide => 'Ukryj';

  @override
  String get actionReload => 'Przeładuj';

  @override
  String get actionInstall => 'Zainstaluj';

  @override
  String get actionUpdate => 'Aktualizuj';

  @override
  String get actionUninstall => 'Odinstaluj';

  @override
  String get actionEnable => 'Włącz';

  @override
  String get actionSignIn => 'Zaloguj się';

  @override
  String get actionSignOut => 'Wyloguj się';

  @override
  String get actionManageSources => 'Zarządzaj źródłami';

  @override
  String get actionManagePlugins => 'Zarządzaj wtyczkami';

  @override
  String get actionGoSearch => 'Przejdź do szukania';

  @override
  String get actionLoadMore => 'Wczytaj więcej';

  @override
  String get stateLoading => 'Ładowanie…';

  @override
  String get stateLoadingShort => 'Ładowanie…';

  @override
  String get stateLoadFailed => 'Nie udało się wczytać';

  @override
  String get stateCouldNotLoad => 'Nie udało się wczytać';

  @override
  String get stateSigningIn => 'Logowanie…';

  @override
  String get stateSigningInShort => 'Logowanie…';

  @override
  String get stateSignedIn => 'Zalogowano';

  @override
  String get stateNotSignedIn => 'Nie zalogowano';

  @override
  String get stateNone => 'Brak';

  @override
  String get statePleaseSelect => 'Wybierz';

  @override
  String get stateCopied => 'Skopiowano';

  @override
  String get stateSaved => 'Zapisano';

  @override
  String stateSaveFailed(String error) {
    return 'Nie udało się zapisać: $error';
  }

  @override
  String get miniShuffleOn => 'Odtwarzanie losowe: wł.';

  @override
  String get miniRepeatOn => 'Powtarzaj wszystko';

  @override
  String get miniRepeatOne => 'Powtarzaj utwór';

  @override
  String get miniRepeatOff => 'Nie powtarzaj';

  @override
  String get miniQueue => 'Kolejka';

  @override
  String get miniOpenNowPlaying => 'Otwórz Teraz odtwarzane';

  @override
  String get miniMute => 'Wycisz';

  @override
  String get npTitle => 'Teraz odtwarzane';

  @override
  String get npComments => 'Komentarze';

  @override
  String get npSimilar => 'Podobne';

  @override
  String npSimilarTo(String title) {
    return 'Podobne do $title';
  }

  @override
  String get npNoSimilar => 'Nie znaleziono podobnych utworów';

  @override
  String get npUpNext => 'Następne';

  @override
  String get npQueueEmpty => 'Brak kolejnych utworów w kolejce';

  @override
  String get npFromPrefix => 'Z ';

  @override
  String get npViewAlbum => 'Przejdź do albumu';

  @override
  String get npViewArtist => 'Przejdź do wykonawcy';

  @override
  String get menuPlayNext => 'Odtwórz jako następny';

  @override
  String get menuAddedNext => 'Odtworzy się jako następny';

  @override
  String get menuAddToQueue => 'Dodaj do kolejki';

  @override
  String get menuAddedToQueue => 'Dodano do kolejki';

  @override
  String get menuAddToPlaylist => 'Dodaj do playlisty';

  @override
  String get menuCreatePlaylist => 'Nowa playlista';

  @override
  String get menuPlaylistNamePlaceholder => 'Nazwa playlisty';

  @override
  String get menuCreateAndAdd => 'Utwórz i dodaj';

  @override
  String get menuPlaySimilar => 'Odtwórz podobne';

  @override
  String get menuDislike => 'Nie lubię';

  @override
  String get menuRemoveFromPlaylist => 'Usuń z playlisty';

  @override
  String get menuRenamePlaylist => 'Zmień nazwę playlisty';

  @override
  String get menuDeletePlaylist => 'Usuń playlistę';

  @override
  String get shortcutGroupPlayback => 'Odtwarzanie';

  @override
  String get shortcutGroupUi => 'Interfejs';

  @override
  String get shortcutGroupMediaKeys => 'Klawisze multimedialne';

  @override
  String get shortcutPlayPause => 'Odtwórz / Wstrzymaj';

  @override
  String get shortcutSpaceKey => 'Spacja';

  @override
  String get shortcutSeekForward => 'Przewiń do przodu o 5 s';

  @override
  String get shortcutSeekBackward => 'Przewiń do tyłu o 5 s';

  @override
  String get shortcutVolumeUp => 'Głośniej';

  @override
  String get shortcutVolumeDown => 'Ciszej';

  @override
  String get shortcutMute => 'Wycisz';

  @override
  String get shortcutRepeat => 'Tryb powtarzania';

  @override
  String get shortcutLikeCurrent => 'Polub bieżący utwór';

  @override
  String get shortcutDismissOverlay => 'Zamknij Teraz odtwarzane / okno';

  @override
  String get shortcutBack => 'Wstecz';

  @override
  String get shortcutForward => 'Dalej';

  @override
  String get shortcutSwitchTab => 'Przełącz kartę paska bocznego';

  @override
  String get shortcutKeyRangeTo => 'do';

  @override
  String get shortcutMediaKeysLabel =>
      'Klawisze multimedialne i przyciski słuchawek';

  @override
  String get shortcutTypingHintMac => 'Podczas pisania działają tylko ⌘F i Esc';

  @override
  String get shortcutTypingHintOther =>
      'Podczas pisania działają tylko Ctrl+F i Esc';

  @override
  String get menuBarSettings => 'Ustawienia…';

  @override
  String get menuBarView => 'Widok';

  @override
  String get menuBarWindow => 'Okno';

  @override
  String get swatchLilac => 'Liliowy';

  @override
  String get swatchSky => 'Błękitny';

  @override
  String get swatchMint => 'Miętowy';

  @override
  String get swatchSun => 'Słoneczny';

  @override
  String get swatchRose => 'Różany';

  @override
  String get swatchFlame => 'Płomień';

  @override
  String get settingsGeneral => 'Ogólne';

  @override
  String get settingsShortcuts => 'Skróty';

  @override
  String get settingsPlugins => 'Wtyczki';

  @override
  String get settingsAbout => 'O aplikacji';

  @override
  String get settingsAppearance => 'Wygląd';

  @override
  String get settingsLyrics => 'Teksty';

  @override
  String get settingsPlayback => 'Odtwarzanie';

  @override
  String get settingsStorage => 'Pamięć';

  @override
  String get settingsAccentColor => 'Kolor wiodący';

  @override
  String get settingsLanguage => 'Język';

  @override
  String get settingsLibraryDefaultPage => 'Domyślna karta Biblioteki';

  @override
  String get langSystem => 'Język systemu';

  @override
  String get settingsMiniLyric => 'Zawsze pokazuj tekst w miniodtwarzaczu';

  @override
  String get settingsKeepRunning => 'Działaj w tle po zamknięciu okna';

  @override
  String get settingsTrackChangeNotification => 'Powiadamiaj o zmianie utworu';

  @override
  String get trayShowWindow => 'Pokaż okno';

  @override
  String get trayQuit => 'Zakończ';

  @override
  String get settingsDynamicIsland => 'Dynamic Island';

  @override
  String get settingsDynamicIslandHint =>
      'Wyświetla bieżący utwór przy górnym wycięciu; najedź kursorem, aby rozwinąć sterowanie';

  @override
  String get settingsDockArt => 'Używaj okładki albumu jako ikony w Docku';

  @override
  String aboutDownloadVersion(String version) {
    return 'Pobierz $version';
  }

  @override
  String get aboutChecking => 'Sprawdzanie…';

  @override
  String get aboutCheckUpdate => 'Sprawdź aktualizacje';

  @override
  String get aboutAutoCheck => 'Automatycznie sprawdzaj aktualizacje';

  @override
  String get aboutAnalytics => 'Wysyłaj anonimowe statystyki użycia';

  @override
  String get aboutSourceAndFeedback => 'Kod źródłowy i opinie';

  @override
  String aboutVersion(String version) {
    return 'Wersja $version';
  }

  @override
  String get aboutLogs => 'Pliki dziennika';

  @override
  String get aboutLogsHint => 'Dołącz przy zgłaszaniu problemu';

  @override
  String get aboutOpenFolder => 'Otwórz folder';

  @override
  String get aboutOpen => 'Otwórz';

  @override
  String updaterNewVersion(String version) {
    return 'Dostępna nowa wersja $version';
  }

  @override
  String get updaterUpToDate => 'Masz najnowszą wersję';

  @override
  String get updaterCheckFailed => 'Nie udało się sprawdzić aktualizacji';

  @override
  String storageClearTitle(String size) {
    return 'Wyczyścić $size pamięci podręcznej?';
  }

  @override
  String get storageClearMessage =>
      'Pamięć podręczna API, audio i obrazów zostanie usunięta\ni pobrana ponownie w razie potrzeby.';

  @override
  String storageCleared(String size) {
    return 'Wyczyszczono $size pamięci podręcznej';
  }

  @override
  String storageLimit(String size) {
    return '/ limit $size';
  }

  @override
  String storageApi(String size) {
    return 'API $size';
  }

  @override
  String storageAudio(String size) {
    return 'Audio $size';
  }

  @override
  String storageImage(String size) {
    return 'Obrazy $size';
  }

  @override
  String get storageClearing => 'Czyszczenie…';

  @override
  String get storageClearCache => 'Wyczyść pamięć podręczną';

  @override
  String get storageCacheLimit => 'Limit pamięci podręcznej';

  @override
  String get storageUnlimited => 'Bez limitu';

  @override
  String get storageCategoryImages => 'Pamięć podręczna obrazów';

  @override
  String get storageCategoryAudio => 'Pamięć podręczna audio';

  @override
  String get storageCategoryApi => 'Pamięć podręczna API';

  @override
  String get storageCategoryCoverColors => 'Pamięć podręczna kolorów okładek';

  @override
  String get storageCacheFolder => 'Folder pamięci podręcznej';

  @override
  String get storageChangeFolder => 'Zmień';

  @override
  String get storageFolderChanged => 'Zaktualizowano folder pamięci podręcznej';

  @override
  String get sourceMusicSource => 'Źródło muzyki';

  @override
  String get sourceLocal => 'Muzyka lokalna';

  @override
  String get sourceLocalDesc => 'Odtwarzaj pliki audio zapisane na komputerze';

  @override
  String get sourceBuiltIn => 'Wbudowane';

  @override
  String get sourceInUse => 'Aktywne';

  @override
  String get sourceScanning => 'Skanowanie…';

  @override
  String get sourceNoFolders => 'Nie dodano folderów';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return 'Folderów: $folders, albumów: $albums';
  }

  @override
  String get sourceAddFolderEllipsis => 'Dodaj folder z muzyką…';

  @override
  String get sourceAddFolder => 'Dodaj folder';

  @override
  String get sourceAddMusicFolder => 'Dodaj folder z muzyką';

  @override
  String get sourceRescan => 'Skanuj ponownie';

  @override
  String get sourceMusicFolders => 'Foldery z muzyką';

  @override
  String get sourceNoFoldersAdded => 'Nie dodano jeszcze folderów z muzyką';

  @override
  String get sourceOpenInFileManager => 'Otwórz w menedżerze plików';

  @override
  String get sourceShowInFileManager => 'Pokaż w menedżerze plików';

  @override
  String get sourceStopScanningFolder => 'Przestań skanować ten folder';

  @override
  String sourceSwitchedTo(String name) {
    return 'Przełączono na \"$name\"';
  }

  @override
  String get sourceFolderAlreadyScanned => 'Ten folder jest już skanowany';

  @override
  String get sourceNoMusicFound => 'Nie znaleziono muzyki';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString utworu',
      many: '$countString utworów',
      few: '$countString utwory',
      one: '1 utwór',
    );
    return 'Skanowanie… $_temp0';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Nie udało się odczytać $countString folderu, pominięto',
      many: 'Nie udało się odczytać $countString folderów, pominięto',
      few: 'Nie udało się odczytać $countString folderów, pominięto',
      one: 'Nie udało się odczytać 1 folderu, pominięto',
    );
    return '$_temp0';
  }

  @override
  String get sourceFolderUnreadable => 'Nie udało się odczytać, pominięto';

  @override
  String get sourceCancelScan => 'Anuluj skanowanie';

  @override
  String get sourceNotFound => 'Nie znaleziono źródła muzyki';

  @override
  String pluginsLoadedToast(int count) {
    return 'Wczytano wtyczek: $count';
  }

  @override
  String get pluginFind => 'Znajdź wtyczki';

  @override
  String get pluginInstallTitle => 'Zainstaluj wtyczkę';

  @override
  String get pluginTabInstalled => 'Zainstalowane';

  @override
  String get pluginTabOfficial => 'Oficjalne';

  @override
  String get pluginOpenDir => 'Otwórz folder wtyczek';

  @override
  String get pluginThirdPartyHint =>
      'Wtyczki firm trzecich są utrzymywane przez ich autorów';

  @override
  String get pluginDevDocs => 'Dokumentacja wtyczek ›';

  @override
  String get pluginComingSoon => 'Wkrótce';

  @override
  String get pluginInstallFromLink => 'Zainstaluj z linku';

  @override
  String get pluginInstallFromLinkHint =>
      'Repozytorium GitHub, Release lub .zip';

  @override
  String pluginUninstallTitle(String name) {
    return 'Odinstalować \"$name\"?';
  }

  @override
  String get pluginUninstallMessage =>
      'Ustawienia i dane logowania wtyczki zostaną usunięte';

  @override
  String pluginUninstalled(String name) {
    return 'Odinstalowano \"$name\"';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return 'Dostępna aktualizacja: $version';
  }

  @override
  String pluginNeedSetting(String field) {
    return 'Wymaga: $field';
  }

  @override
  String pluginSignedInAs(String name) {
    return 'Zalogowano jako $name';
  }

  @override
  String pluginDisabledToast(String name) {
    return 'Wyłączono \"$name\"';
  }

  @override
  String pluginEnabledToast(String name) {
    return 'Włączono \"$name\"';
  }

  @override
  String get pluginHasUpdate => 'Aktualizacja';

  @override
  String get pluginSignInAccount => 'Zaloguj się';

  @override
  String get pluginSettingsEllipsis => 'Ustawienia wtyczki…';

  @override
  String get pluginDisable => 'Wyłącz wtyczkę';

  @override
  String get pluginReload => 'Przeładuj wtyczki';

  @override
  String get pluginUninstallEllipsis => 'Odinstaluj wtyczkę…';

  @override
  String get pluginDeleteEllipsis => 'Usuń wtyczkę…';

  @override
  String get pluginDisabledBadge => 'Wyłączona';

  @override
  String get pluginNotLoadedBadge => 'Niewczytana';

  @override
  String get pluginNotLoadedStatus => 'Nie udało się wczytać wtyczki';

  @override
  String get pluginEmptyTitle => 'Brak zainstalowanych wtyczek';

  @override
  String get pluginEmptyHint => 'Zainstaluj przez link z GitHub';

  @override
  String get pluginSettingsTitle => 'Ustawienia wtyczki';

  @override
  String get pluginTestConnection => 'Testuj połączenie';

  @override
  String get pluginTesting => 'Testowanie…';

  @override
  String get pluginTestOk => 'Połączono';

  @override
  String get pluginSectionAccount => 'Konto';

  @override
  String get pluginSectionCapabilities => 'Możliwości';

  @override
  String get pluginSectionPermissions => 'Uprawnienia';

  @override
  String get pluginDisabledHint =>
      'Wtyczka jest wyłączona. Włącz ją, aby jej używać';

  @override
  String get pluginUninstallBtn => 'Odinstaluj wtyczkę';

  @override
  String get pluginSignInSyncHint =>
      'Zaloguj się, aby synchronizować ulubione i playlisty';

  @override
  String get pluginGetIt => 'Pobierz ›';

  @override
  String pluginUpdatedToast(String name) {
    return 'Zaktualizowano \"$name\"';
  }

  @override
  String pluginInstalledToast(String name) {
    return 'Zainstalowano \"$name\"';
  }

  @override
  String pluginInstallFailed(String error) {
    return 'Instalacja nie powiodła się: $error';
  }

  @override
  String get pluginInstallPrompt =>
      'Wklej adres repozytorium GitHub\nlub link do pobrania wtyczki';

  @override
  String get pluginInstallPlaceholder => 'github.com/autor/repozytorium';

  @override
  String get pluginInstallSupportHint =>
      'Obsługuje repozytoria GitHub, Releases, plugin.json oraz linki .zip';

  @override
  String get pluginReading => 'Odczytywanie…';

  @override
  String get pluginNextStep => 'Dalej';

  @override
  String get pluginInstallFromLocal => 'Zainstaluj z folderu lokalnego…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', opublikowano $ago';
  }

  @override
  String get pluginLocalFolder => 'Folder lokalny';

  @override
  String get pluginLatestCode => 'Najnowszy kod';

  @override
  String pluginInstalledVersion(String version) {
    return 'Zainstalowano $version';
  }

  @override
  String get pluginPermissionsNeeded => 'Wymagane uprawnienia';

  @override
  String get pluginPermNoNetwork => 'Brak dostępu do sieci';

  @override
  String get pluginPermNoNetworkDetail =>
      'Nie łączy się z żadną stroną internetową';

  @override
  String get pluginPermAnyWebsite => 'Dowolna strona';

  @override
  String get pluginPermAnyWebsiteDetail =>
      'Może łączyć się z dowolną stroną internetową';

  @override
  String get pluginPermAnyWebsiteFull =>
      'Może uzyskiwać dostęp do dowolnej strony';

  @override
  String get pluginPermNetwork => 'Dostęp do sieci';

  @override
  String get pluginPermPlayerState => 'Odczyt stanu odtwarzania';

  @override
  String get pluginPermPlayerStateDetail =>
      'Może odczytywać bieżący utwór, stan odtwarzania/pauzy i postęp';

  @override
  String get pluginPermPlayerLyrics => 'Odczyt bieżącego tekstu';

  @override
  String get pluginPermPlayerLyricsDetail =>
      'Może odczytywać tekst i tłumaczenie bieżącego utworu';

  @override
  String get pluginPermSignInDetail =>
      'Otwiera stronę logowania i odczytuje pliki cookie po zalogowaniu';

  @override
  String get pluginPermProcess => 'Uruchamianie lokalnych programów';

  @override
  String get pluginPermProcessBadge => 'Wymaga zgody';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. Domyślnie wyłączone; można włączyć w ustawieniach wtyczki';
  }

  @override
  String get pluginPermIpc => 'Łączenie z lokalnymi aplikacjami';

  @override
  String pluginPermIpcDetail(String names) {
    return 'Komunikuje się z innymi aplikacjami na tym komputerze: $names';
  }

  @override
  String get pluginPermStorage => 'Pamięć lokalna';

  @override
  String get pluginPermStorageDetail =>
      'Zapisuje ustawienia, stan logowania i pamięć podręczną';

  @override
  String get pluginCapabilitiesProvided => 'Udostępniane możliwości';

  @override
  String get pluginNavIconHint =>
      'Elementy z ikoną są dodawane do paska bocznego';

  @override
  String get pluginTrustHint => 'Instaluj wtyczki wyłącznie z zaufanych źródeł';

  @override
  String get pluginInstalling => 'Instalowanie…';

  @override
  String get pluginYourServer => 'Twój skonfigurowany serwer';

  @override
  String pluginCanAccessHosts(String hosts) {
    return 'Dostęp do: $hosts';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return 'Dostęp do: $hosts (łącznie $count)';
  }

  @override
  String get pluginOnlyYourServer =>
      'Łączy się tylko z serwerem skonfigurowanym w ustawieniach';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts oraz serwer skonfigurowany w ustawieniach';
  }

  @override
  String get pluginAnyProgram => 'Dowolny program lokalny';

  @override
  String get officialJellyfinDesc => 'Połącz z serwerem Jellyfin';

  @override
  String get officialPlexDesc => 'Połącz z Plex Media Server';

  @override
  String get officialSubsonicDesc =>
      'Połącz z Navidrome i innymi serwerami Subsonic';

  @override
  String get officialEmbyDesc => 'Połącz z serwerem Emby';

  @override
  String get officialLastfmDesc => 'Zapisuj przesłuchane utwory w Last.fm';

  @override
  String get officialListenbrainzDesc =>
      'Wysyłaj scrobble do ListenBrainz lub własnego serwera';

  @override
  String get officialDiscordDesc => 'Pokazuj słuchany utwór na Discord';

  @override
  String get officialWebdavDesc =>
      'Odtwarzaj muzykę z serwerów WebDAV takich jak NAS, Nextcloud czy OpenList';

  @override
  String get capSuggest => 'Podpowiedzi';

  @override
  String get capLyrics => 'Teksty';

  @override
  String get capPlaylist => 'Playlisty';

  @override
  String get capEditPlaylist => 'Edycja playlist';

  @override
  String get capFavorites => 'Ulubione';

  @override
  String get capAlbum => 'Albumy';

  @override
  String get capArtist => 'Wykonawcy';

  @override
  String get capRadio => 'Radio';

  @override
  String get capSimilar => 'Podobne';

  @override
  String get capHistory => 'Historia';

  @override
  String get capScrobble => 'Scrobbling';

  @override
  String get capPlaybackStatus => 'Stan odtwarzania';

  @override
  String get capDislike => 'Nie lubię';

  @override
  String get capTrackMenu => 'Menu utworu';

  @override
  String get mcpPortRangeError =>
      'Numer portu musi mieścić się w zakresie 1024–65535';

  @override
  String mcpPortUpdated(int port) {
    return 'Zaktualizowano port na $port';
  }

  @override
  String mcpCopiedLabel(String label) {
    return 'Skopiowano: $label';
  }

  @override
  String mcpRunning(String url) {
    return 'Działa · $url';
  }

  @override
  String get mcpStopped => 'Zatrzymany';

  @override
  String get mcpEnableLocal => 'Włącz lokalny serwer MCP';

  @override
  String get mcpEnableHint =>
      'Nasłuchuje tylko na 127.0.0.1, aby zewnętrzni klienci AI mogli sterować odtwarzaniem i wyszukiwaniem';

  @override
  String mcpSessions(int count) {
    return 'Sesje: $count';
  }

  @override
  String get mcpListenPort => 'Port';

  @override
  String get mcpPortHint => 'Domyślnie 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'Tryb leniwego ładowania MCP';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return 'Początkowo udostępnia $core głównych narzędzi + $lazy rozszerzonych na żądanie';
  }

  @override
  String mcpLazyHintOff(int total) {
    return 'Udostępnia wszystkie $total narzędzi obsługiwanych przez bieżące źródło';
  }

  @override
  String get mcpReadOnly => 'Bezpieczny tryb tylko do odczytu';

  @override
  String get mcpReadOnlyHint =>
      'Blokuje operacje zapisu, takie jak edycja playlist, komentowanie i polubienia';

  @override
  String get mcpAuthSection => 'Uwierzytelnianie';

  @override
  String get mcpRequireToken => 'Wymagaj Bearer Token';

  @override
  String get mcpRequireTokenHint =>
      'Klienci muszą wysyłać nagłówek Authorization: Bearer <token>';

  @override
  String get mcpHttpConfigTitle => 'Konfiguracja klienta (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Dla klientów HTTP MCP, takich jak Antigravity, Cursor i Claude:';

  @override
  String get mcpCopyHttpConfig => 'Kopiuj konfigurację HTTP';

  @override
  String get mcpHttpConfigLabel => 'Konfiguracja Streamable HTTP';

  @override
  String get mcpStdioConfigTitle =>
      'Konfiguracja mostka Stdio (auto-wybudzanie)';

  @override
  String get mcpStdioConfigDesc =>
      'Dla klientów obsługujących tylko stdio; automatycznie uruchamia aplikację w tle, jeśli nie działa:';

  @override
  String get mcpCopyStdioConfig => 'Kopiuj konfigurację Stdio';

  @override
  String get mcpStdioConfigLabel => 'Konfiguracja mostka Stdio';

  @override
  String mcpPortStartFailed(int port, String error) {
    return 'Nie udało się uruchomić na porcie $port: $error';
  }

  @override
  String get tabSongs => 'Utwory';

  @override
  String get tabAlbums => 'Albumy';

  @override
  String get tabPlaylists => 'Playlisty';

  @override
  String get tabArtists => 'Wykonawcy';

  @override
  String get tabArtistSearch => 'Wykonawcy';

  @override
  String get sortTitleAZ => 'Tytuł A-Z';

  @override
  String get sortTitleZA => 'Tytuł Z-A';

  @override
  String get sortReleaseDate => 'Data wydania';

  @override
  String get sortDefault => 'Domyślne';

  @override
  String get sortAddedTime => 'Data dodania';

  @override
  String get sortArtistAZ => 'Wykonawca A-Z';

  @override
  String get sortArtistZA => 'Wykonawca Z-A';

  @override
  String get sortAlbumAZ => 'Album A-Z';

  @override
  String get sortAlbumZA => 'Album Z-A';

  @override
  String get libraryEmptyTitle => 'Twoja biblioteka jest pusta';

  @override
  String get libraryAddSource => 'Dodaj źródło muzyki';

  @override
  String get libraryNoAlbums => 'Brak albumów';

  @override
  String get libraryNoSongs => 'Brak utworów';

  @override
  String get libraryNoPlaylists => 'Brak playlist';

  @override
  String get libraryNoArtists => 'Brak wykonawców';

  @override
  String get libraryEarlier => 'Wcześniej';

  @override
  String get libraryCreatedByMe => 'Utworzone przeze mnie';

  @override
  String get libraryCollected => 'Zapisane';

  @override
  String countTracks(int count) {
    return 'Utworów: $count';
  }

  @override
  String countSongs(int count) {
    return 'Utworów: $count';
  }

  @override
  String countAlbums(int count) {
    return 'Albumów: $count';
  }

  @override
  String countPlays(String count) {
    return 'Odtworzeń: $count';
  }

  @override
  String countComments(String count) {
    return 'Komentarzy: $count';
  }

  @override
  String durationHours(int count) {
    return '$count godz.';
  }

  @override
  String durationMinutes(int count) {
    return '$count min';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks utw. · $minutes min';
  }

  @override
  String get albumNotFound => 'Nie znaleziono albumu';

  @override
  String get albumKindAlbum => 'Album';

  @override
  String get albumKindSingle => 'Singiel';

  @override
  String get albumKindCompilation => 'Kompilacja';

  @override
  String get albumTracksTitle => 'Utwory';

  @override
  String albumReleasedIn(int year) {
    return 'Wydano w $year';
  }

  @override
  String albumReleasedOn(String date) {
    return 'Wydano $date';
  }

  @override
  String artistFollowed(String name) {
    return 'Obserwujesz $name';
  }

  @override
  String get artistUnfollowed => 'Przestano obserwować';

  @override
  String get artistFollowFailed =>
      'Nie udało się zaobserwować, spróbuj ponownie później';

  @override
  String get artistUnfollowFailed =>
      'Nie udało się przestać obserwować, spróbuj ponownie później';

  @override
  String get artistSimilar => 'Podobni wykonawcy';

  @override
  String artistHotTracksOf(String name) {
    return 'Popularne utwory: $name';
  }

  @override
  String get artistLatestRelease => 'Najnowsze wydanie';

  @override
  String get artistHotTracks => 'Popularne utwory';

  @override
  String get artistSinglesAndEps => 'Single i EP-ki';

  @override
  String get playlistSearchPlaceholder => 'Szukaj na playliście';

  @override
  String playlistDeleteConfirmTitle(String name) {
    return 'Usunąć \"$name\"?';
  }

  @override
  String get playlistDeleteConfirmMessage =>
      'Ta playlista zostanie trwale usunięta.';

  @override
  String get playlistColTitle => 'Tytuł';

  @override
  String get playlistColAlbum => 'Album';

  @override
  String get playlistColAdded => 'Dodano';

  @override
  String get playlistEmpty => 'Brak utworów na tej playliście';

  @override
  String playlistNoMatch(String query) {
    return 'Brak wyników dla \"$query\"';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\": $count utw.';
  }

  @override
  String get searchPlaceholder =>
      'Szukaj utworów, albumów, wykonawców i playlist';

  @override
  String get searchSuggestions => 'Podpowiedzi wyszukiwania';

  @override
  String get searchUnsupported => 'Ta wtyczka nie obsługuje wyszukiwania.';

  @override
  String get searchRecent => 'Ostatnie wyszukiwania';

  @override
  String get searchRecentResults => 'Ostatnie wyniki';

  @override
  String get searchHot => 'Popularne';

  @override
  String get searchRemoveHistory => 'Usuń z historii';

  @override
  String get searchNoSongs => 'Nie znaleziono utworów';

  @override
  String get searchNoAlbums => 'Nie znaleziono albumów';

  @override
  String get searchNoArtists => 'Nie znaleziono wykonawców';

  @override
  String get searchNoPlaylists => 'Nie znaleziono playlist';

  @override
  String searchNoResults(String query) {
    return 'Brak wyników dla \"$query\"';
  }

  @override
  String searchViewAllSongs(int count) {
    return 'Zobacz wszystkie utwory ($count)';
  }

  @override
  String searchViewAllAlbums(int count) {
    return 'Zobacz wszystkie albumy ($count)';
  }

  @override
  String searchAllCount(int count) {
    return 'Wszystkie ($count)';
  }

  @override
  String searchQueueName(String query) {
    return 'Szukaj \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return 'Szukaj: $query';
  }

  @override
  String get commentSortHot => 'Popularne';

  @override
  String get commentSortLatest => 'Najnowsze';

  @override
  String get commentWrite => 'Napisz komentarz';

  @override
  String get commentEmpty => 'Brak komentarzy';

  @override
  String get commentLoadFailed => 'Nie udało się wczytać komentarzy';

  @override
  String get commentLikeFailed => 'Nie udało się polubić';

  @override
  String get commentAnonymous => 'Anonimowy';

  @override
  String get commentReply => 'Odpowiedz';

  @override
  String get commentPosted => 'Opublikowano komentarz';

  @override
  String get commentReplyPosted => 'Opublikowano odpowiedź';

  @override
  String get commentPostFailed => 'Nie udało się opublikować';

  @override
  String get commentWriteTo => 'Skomentuj';

  @override
  String get commentPosting => 'Publikowanie…';

  @override
  String get commentPost => 'Opublikuj';

  @override
  String get commentPlaceholder => 'Napisz komentarz…';

  @override
  String commentReplyPlaceholder(String name) {
    return 'Odpowiedz użytkownikowi $name…';
  }

  @override
  String get profileLocalUnsupported => 'Muzyka lokalna nie ma strony profilu.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\" nie ma strony profilu.';
  }

  @override
  String profileSignInHint(String name) {
    return 'Zaloguj się do \"$name\", aby zobaczyć swój profil.';
  }

  @override
  String get profileTopArtists => 'Najczęściej słuchani wykonawcy';

  @override
  String get profileMostPlayed => 'Najczęściej odtwarzane';

  @override
  String get profileMyPlaylists => 'Moje playlisty';

  @override
  String signOutConfirmTitle(String name) {
    return 'Wylogować się z \"$name\"?';
  }

  @override
  String get signOutConfirmMessage =>
      'Twoja biblioteka, playlisty i rekomendacje z tego źródła zostaną ukryte,\ndopóki nie zalogujesz się ponownie.';

  @override
  String signInDialogTitle(String name) {
    return 'Zaloguj się do $name';
  }

  @override
  String pluginUiFrom(String name) {
    return 'Od $name';
  }

  @override
  String get signInQrFailed => 'Nie udało się wygenerować kodu QR';

  @override
  String get remoteNeedSignIn => 'Wymagane logowanie';

  @override
  String remoteErrorKind(String kind) {
    return 'Błąd ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return 'Wtyczka $id nie jest wczytana. Możesz przeładować wtyczki w Ustawieniach.';
  }

  @override
  String get remoteSwitchToLocalHint =>
      'Możesz wrócić do Muzyki lokalnej w Ustawieniach';

  @override
  String get remoteNoDiscover =>
      'Ta wtyczka nie ma strony Odkrywaj. Spróbuj wyszukiwania.';

  @override
  String get remoteNoHome =>
      'Ta wtyczka nie ma strony głównej. Spróbuj wyszukiwania.';

  @override
  String get remoteNoContent => 'Brak zawartości.';

  @override
  String get remotePlayAlbumFailed =>
      'Nie udało się odtworzyć tego albumu, spróbuj ponownie później';

  @override
  String get greetingLateNight => 'Późna noc';

  @override
  String get greetingMorning => 'Dzień dobry';

  @override
  String get greetingNoon => 'Dzień dobry';

  @override
  String get greetingAfternoon => 'Miłego popołudnia';

  @override
  String get greetingEvening => 'Dobry wieczór';

  @override
  String get localRecentlyAdded => 'Ostatnio dodane';

  @override
  String get localEmptyHint =>
      'Brak utworów. Dodaj folder z muzyką w Ustawieniach';

  @override
  String get localArtistNotFound => 'Nie znaleziono wykonawcy';

  @override
  String get localFileMovedOrDeleted => 'Plik został przeniesiony lub usunięty';

  @override
  String get timeJustNow => 'Przed chwilą';

  @override
  String timeMinutesAgo(int count) {
    return '$count min temu';
  }

  @override
  String timeHoursAgo(int count) {
    return '$count godz. temu';
  }

  @override
  String timeDaysAgo(int count) {
    return '$count dn. temu';
  }

  @override
  String timeMonthsAgo(int count) {
    return '$count mies. temu';
  }

  @override
  String timeYearsAgo(int count) {
    return '$count r. temu';
  }

  @override
  String get timeToday => 'Dzisiaj';

  @override
  String get timeYesterday => 'Wczoraj';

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
    return 'Zalogowano: $name';
  }

  @override
  String get toastNotSignedIn => 'Nie zalogowano';

  @override
  String get toastSignOutFailed => 'Nie udało się wylogować';

  @override
  String get toastPlayAlbumFailed => 'Nie udało się odtworzyć tego albumu';

  @override
  String get toastPlayPlaylistFailed => 'Nie udało się odtworzyć tej playlisty';

  @override
  String toastPlaybackError(String error) {
    return 'Błąd odtwarzania: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return 'Nie można odtworzyć \"$title\"';
  }

  @override
  String toastStationEmpty(String name) {
    return 'Brak utworów w $name';
  }

  @override
  String toastStationOpenFailed(String name) {
    return 'Nie udało się otworzyć $name';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return 'Dodano do \"$name\"';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return 'Nie udało się dodać do \"$name\"';
  }

  @override
  String toastPlaylistCreated(String name) {
    return 'Utworzono playlistę \"$name\"';
  }

  @override
  String get toastCreatePlaylistFailed => 'Nie udało się utworzyć playlisty';

  @override
  String get toastRemovedFromPlaylist => 'Usunięto z playlisty';

  @override
  String get toastRemoveFromPlaylistFailed =>
      'Nie udało się usunąć z playlisty';

  @override
  String toastPlaylistRenamed(String name) {
    return 'Zmieniono nazwę na \"$name\"';
  }

  @override
  String get toastRenamePlaylistFailed =>
      'Nie udało się zmienić nazwy playlisty';

  @override
  String toastPlaylistDeleted(String name) {
    return 'Usunięto \"$name\"';
  }

  @override
  String get toastDeletePlaylistFailed => 'Nie udało się usunąć playlisty';

  @override
  String get toastMovePlaylistTrackFailed =>
      'Nie udało się zmienić kolejności utworów';

  @override
  String get toastNoSimilarFound => 'Nie znaleziono podobnych utworów';

  @override
  String toastSimilarQueueName(String title) {
    return 'Podobne do \"$title\"';
  }

  @override
  String get toastFindSimilarFailed =>
      'Nie udało się znaleźć podobnych utworów';

  @override
  String toastActionFailed(String title) {
    return 'Działanie \"$title\" nie powiodło się';
  }

  @override
  String get toastDisliked => 'Będziemy polecać mniej takich utworów';

  @override
  String toastDislikeFailed(String name) {
    return 'Nie udało się powiadomić $name';
  }

  @override
  String get toastLikeFailed => 'Nie udało się polubić tego utworu';

  @override
  String get toastUnlikeFailed => 'Nie udało się usunąć z polubionych';

  @override
  String get toastSaveAlbumFailed => 'Nie udało się zapisać tego albumu';

  @override
  String get toastUnsaveAlbumFailed => 'Nie udało się usunąć tego albumu';

  @override
  String toastAlbumSaved(String title) {
    return 'Zapisano \"$title\"';
  }

  @override
  String get toastAlbumUnsaved => 'Usunięto z biblioteki';

  @override
  String get toastSavePlaylistFailed => 'Nie udało się zapisać tej playlisty';

  @override
  String get toastUnsavePlaylistFailed => 'Nie udało się usunąć tej playlisty';

  @override
  String toastPlaylistSaved(String title) {
    return 'Zapisano \"$title\"';
  }

  @override
  String get toastPlaylistUnsaved => 'Usunięto z biblioteki';

  @override
  String pluginErrIdTaken(String id) {
    return 'id $id jest już zajęte';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'Wymaga YesPlayMusic $required lub nowszej (obecna: $current)';
  }

  @override
  String get pluginErrEmptyLink => 'Wpisz link';

  @override
  String get pluginErrInvalidLink => 'Nierozpoznany link';

  @override
  String pluginErrDownloadNetwork(String error) {
    return 'Pobieranie nie powiodło się, sprawdź sieć: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return 'Nie znaleziono repozytorium GitHub $slug';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return 'Brak pliku plugin.json w $path';
  }

  @override
  String get pluginErrNoManifestInLink =>
      'Nie znaleziono plugin.json pod tym linkiem';

  @override
  String pluginErrMissingEntry(String file) {
    return 'Brak pliku wejściowego $file we wtyczce';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return 'Nie znaleziono: $url';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'GitHub tymczasowo odrzucił żądanie (limit zapytań). Spróbuj ponownie później';

  @override
  String pluginErrDownloadHttp(int code) {
    return 'Pobieranie nie powiodło się: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => 'Wtyczka jest zbyt duża (przekracza 50 MB)';

  @override
  String get pluginErrInvalidZip =>
      'Pobrany plik nie jest prawidłowym archiwum .zip';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json nie jest prawidłowym plikiem JSON: $error';
  }

  @override
  String get pluginErrManifestObject => 'plugin.json musi być obiektem JSON';

  @override
  String pluginErrManifestPlayer(String value) {
    return 'permissions.player zawiera nieobsługiwaną wartość \"$value\"; obsługiwane są tylko \"state\" i \"lyrics\"';
  }

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\" może zawierać tylko małe litery, cyfry oraz . _ -';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\" jest zastrzeżone';

  @override
  String get pluginErrManifestNoName => 'Brak pola name';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\" musi być plikiem .js w folderze wtyczki';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\" musi być plikiem png, jpg lub webp w folderze wtyczki';
  }

  @override
  String pluginErrStopped(String name) {
    return 'Wtyczka $name została zatrzymana';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: brak plugin.json';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name wymaga YesPlayMusic $version lub nowszej';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: proces wtyczki zakończył się nieoczekiwanie';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op nie zwróciło obiektu';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op nie zwróciło tablicy';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name zwróciło nieprawidłowy adres strumienia';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return 'Zduplikowane id wtyczki: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return 'Wtyczka nie odpowiedziała w ciągu $seconds s i została wyłączona';
  }

  @override
  String get pluginErrOomDisabled =>
      'Wtyczce skończyła się pamięć i została wyłączona';

  @override
  String get pluginErrLoadTimeout => 'Przekroczono czas ładowania';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return 'Przekroczono czas operacji $op ($seconds s)';
  }

  @override
  String get pluginErrClosed => 'Wtyczka jest zamknięta';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name nie obsługuje operacji $op';
  }

  @override
  String sourceErrNotFound(String source) {
    return 'Nie znaleziono źródła: $source';
  }

  @override
  String get actionReplace => 'Zastąp';

  @override
  String pluginIdConflict(String name, String source) {
    return 'Wtyczka \"$name\" jest już zainstalowana ze źródła $source o tym samym id. Zastąpienie usunie jej ustawienia, dane logowania i przyznane uprawnienia.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return 'Wtyczka \"$name\" jest już zainstalowana z tym samym id, ale nie można potwierdzić jej źródła. Zastąpienie usunie jej ustawienia, dane logowania i przyznane uprawnienia.';
  }

  @override
  String get pluginCheckUpdate => 'Sprawdź aktualizacje';

  @override
  String pluginUpToDate(String name) {
    return '\"$name\" ma najnowszą wersję';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '\"$name\" można zaktualizować do $version';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return 'Nie udało się sprawdzić aktualizacji: $error';
  }

  @override
  String get pluginSectionUpdates => 'Aktualizacje';

  @override
  String get pluginAutoUpdate => 'Automatyczne aktualizacje';

  @override
  String get pluginAutoUpdateDetail =>
      'Instaluje nowe wersje w tle. Wersje wymagające nowych uprawnień nadal wymagają Twojego potwierdzenia.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'Dostępne tylko dla wtyczek zainstalowanych z GitHub lub z repozytorium GitHub podanym w plugin.json.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return 'Zaktualizowano \"$name\" do $version';
  }

  @override
  String get settingsReplayGain => 'Normalizacja głośności';

  @override
  String get settingsReplayGainHint =>
      'Odtwarza wszystkie utwory z podobną głośnością';

  @override
  String get gainModeOff => 'Wyłączona';

  @override
  String get gainModeTrack => 'Na utwór';

  @override
  String get gainModeAlbum => 'Na album';

  @override
  String get gainModeSmart => 'Inteligentna';

  @override
  String get gainModeOffInfo => 'Utwory odtwarzane są z oryginalną głośnością.';

  @override
  String get gainModeTrackInfo =>
      'Każdy utwór jest wyrównywany do podobnej głośności. Najlepsze do odtwarzania losowego lub playlist z różnych albumów.';

  @override
  String get gainModeAlbumInfo =>
      'Cały album jest regulowany wspólnie, zachowując naturalną dynamikę między utworami. Najlepsze do słuchania całych albumów.';

  @override
  String get gainModeSmartInfo =>
      'Używa trybu Na album przy odtwarzaniu albumu po kolei, a Na utwór w pozostałych przypadkach (losowo, playlisty, radio).';

  @override
  String get gainModeNote =>
      'Wymaga tagów ReplayGain w pliku lub danych o głośności z wtyczki. Utwory bez tych informacji nie są korygowane.';

  @override
  String get settingsEqualizer => 'Korektor';

  @override
  String get eqPresetFlat => 'Płaski';

  @override
  String get eqPresetPop => 'Pop';

  @override
  String get eqPresetRock => 'Rock';

  @override
  String get eqPresetVocal => 'Wokal';

  @override
  String get eqPresetBassBoost => 'Podbicie basu';

  @override
  String get eqPresetTrebleBoost => 'Podbicie wysokich tonów';

  @override
  String get eqPresetClassical => 'Klasyczna';

  @override
  String get eqPresetJazz => 'Jazz';

  @override
  String get eqPresetElectronic => 'Elektroniczna';

  @override
  String get eqPresetCustom => 'Własny';

  @override
  String get sleepTimer => 'Wyłącznik czasowy';

  @override
  String sleepMinutes(int n) {
    return '$n min';
  }

  @override
  String get sleepCustom => 'Własny…';

  @override
  String get sleepAfterTrack => 'Po tym utworze';

  @override
  String get sleepOff => 'Wyłącz timer';

  @override
  String sleepLeft(String time) {
    return 'Pozostało $time';
  }

  @override
  String get sleepCustomTitle => 'Zatrzymaj odtwarzanie po';

  @override
  String get sleepCustomPlaceholder => 'Minuty';

  @override
  String get sleepCustomAction => 'Start';

  @override
  String toastSleepIn(int n) {
    return 'Odtwarzanie zatrzyma się za $n min';
  }

  @override
  String get toastSleepAfterTrack => 'Odtwarzanie zatrzyma się po tym utworze';

  @override
  String get toastSleepOff => 'Wyłącznik czasowy wyłączony';

  @override
  String get shortcutEnableGlobal => 'Włącz skróty globalne';

  @override
  String get shortcutResetDefaults => 'Przywróć domyślne';

  @override
  String get shortcutColumnAction => 'Akcja';

  @override
  String get shortcutScopeApp => 'W aplikacji';

  @override
  String get shortcutScopeGlobal => 'Globalne';

  @override
  String get shortcutUnset => 'Nie ustawiono';

  @override
  String get shortcutOpenSearch => 'Otwórz szukanie';

  @override
  String get shortcutModifiers => 'Modyfikatory';

  @override
  String get shortcutMainKey => 'Klawisz';

  @override
  String get shortcutMoreKeys => 'Więcej klawiszy';

  @override
  String get shortcutCommonKeys => 'Popularne klawisze';

  @override
  String get shortcutClear => 'Wyczyść';

  @override
  String get shortcutReplace => 'Zastąp';

  @override
  String shortcutConflictUsedBy(String action) {
    return 'Używane przez \"$action\"';
  }

  @override
  String get pluginInstallFromZip => 'Zainstaluj z pliku .zip…';

  @override
  String get pluginLocalZip => 'Lokalny .zip';

  @override
  String get pluginSyncLocal => 'Synchronizuj lokalnie';

  @override
  String get actionSync => 'Synchronizuj';

  @override
  String get pluginSyncing => 'Synchronizowanie…';

  @override
  String pluginSyncedToast(String name) {
    return 'Zsynchronizowano \"$name\"';
  }

  @override
  String get pluginLocalSourceMissingTitle =>
      'Nie znaleziono folderu lokalnego';

  @override
  String get pluginLocalSourceMissingMessage =>
      'Oryginalny folder został przeniesiony lub jest niedostępny. Wybierz nowy folder do synchronizacji.';

  @override
  String get pluginChooseFolder => 'Wybierz folder';

  @override
  String get pluginErrSyncSymlink =>
      'Wtyczek z dowiązaniem symbolicznym nie trzeba nadpisywać; po prostu przeładuj wtyczki';

  @override
  String get pluginErrSyncOverlap =>
      'Folder źródłowy nakłada się na katalog zainstalowanej wtyczki';

  @override
  String pluginErrSyncIdMismatch(String expected, String actual) {
    return 'Folder zawiera wtyczkę \"$actual\", oczekiwano \"$expected\"';
  }

  @override
  String get pluginDiagnostics => 'Diagnostyka';

  @override
  String get pluginDiagnosticsEmpty => 'Brak wpisów diagnostycznych';

  @override
  String get pluginDiagnosticsEmptySub =>
      'Wyjście konsoli, zdarzenia cyklu życia i wyniki wywołań z tej sesji pojawią się tutaj';

  @override
  String get pluginDiagnosticsKindConsole => 'Konsola';

  @override
  String get pluginDiagnosticsKindLifecycle => 'Cykl życia';

  @override
  String get pluginDiagnosticsKindCall => 'Wywołanie';

  @override
  String get pluginDiagnosticsOk => 'Sukces';

  @override
  String get pluginDiagnosticsFailed => 'Błąd';
}
