// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Dutch Flemish (`nl`).
class AppLocalizationsNl extends AppLocalizations {
  AppLocalizationsNl([String locale = 'nl']) : super(locale);

  @override
  String get navHome => 'Home';

  @override
  String get navDiscover => 'Ontdekken';

  @override
  String get navLibrary => 'Bibliotheek';

  @override
  String get navSearch => 'Zoeken';

  @override
  String get navSearchPage => 'Zoeken';

  @override
  String get navSettings => 'Instellingen';

  @override
  String get navProfile => 'Profiel';

  @override
  String get actionPlay => 'Afspelen';

  @override
  String get actionPause => 'Pauzeren';

  @override
  String get actionPlayAll => 'Alles afspelen';

  @override
  String get actionShuffle => 'Shuffle';

  @override
  String get actionNext => 'Volgende';

  @override
  String get actionPrev => 'Vorige';

  @override
  String get actionLike => 'Leuk vinden';

  @override
  String get actionUnlike => 'Niet meer leuk vinden';

  @override
  String get actionSaveAlbum => 'Album opslaan';

  @override
  String get actionSavePlaylist => 'Afspeellijst opslaan';

  @override
  String get actionUnsave => 'Verwijderen uit bibliotheek';

  @override
  String get actionFollow => 'Volgen';

  @override
  String get actionFollowing => 'Volgend';

  @override
  String get actionUnfollow => 'Ontvolgen';

  @override
  String get actionMore => 'Meer';

  @override
  String get actionBack => 'Terug';

  @override
  String get actionClose => 'Sluiten';

  @override
  String get windowMinimize => 'Minimaliseren';

  @override
  String get windowMaximize => 'Maximaliseren';

  @override
  String get windowRestore => 'Vorig formaat';

  @override
  String get actionCancel => 'Annuleren';

  @override
  String get actionConfirm => 'OK';

  @override
  String get actionClear => 'Wissen';

  @override
  String get actionClearShort => 'Wissen';

  @override
  String get actionRetry => 'Opnieuw';

  @override
  String get actionOpen => 'Openen';

  @override
  String get actionSave => 'Opslaan';

  @override
  String get actionSaving => 'Opslaan…';

  @override
  String get actionDone => 'Gereed';

  @override
  String get actionApply => 'Toepassen';

  @override
  String get actionCopy => 'Kopiëren';

  @override
  String get actionReset => 'Herstellen';

  @override
  String get actionAdd => 'Toevoegen';

  @override
  String get actionSelect => 'Selecteren';

  @override
  String get actionAll => 'Alles';

  @override
  String get actionCollapse => 'Inklappen';

  @override
  String get actionExpandAllCategories => 'Alle categorieën';

  @override
  String get actionPrevPage => 'Vorige pagina';

  @override
  String get actionNextPage => 'Volgende pagina';

  @override
  String get actionViewFullText => 'Meer lezen';

  @override
  String get actionShow => 'Tonen';

  @override
  String get actionHide => 'Verbergen';

  @override
  String get actionReload => 'Herladen';

  @override
  String get actionInstall => 'Installeren';

  @override
  String get actionUpdate => 'Bijwerken';

  @override
  String get actionUninstall => 'Verwijderen';

  @override
  String get actionEnable => 'Inschakelen';

  @override
  String get actionSignIn => 'Inloggen';

  @override
  String get actionSignOut => 'Uitloggen';

  @override
  String get actionManageSources => 'Bronnen beheren';

  @override
  String get actionManagePlugins => 'Plug-ins beheren';

  @override
  String get actionGoSearch => 'Naar Zoeken';

  @override
  String get actionLoadMore => 'Meer laden';

  @override
  String get stateLoading => 'Laden…';

  @override
  String get stateLoadingShort => 'Laden…';

  @override
  String get stateLoadFailed => 'Laden mislukt';

  @override
  String get stateCouldNotLoad => 'Kan niet laden';

  @override
  String get stateSigningIn => 'Inloggen…';

  @override
  String get stateSigningInShort => 'Inloggen…';

  @override
  String get stateSignedIn => 'Ingelogd';

  @override
  String get stateNotSignedIn => 'Niet ingelogd';

  @override
  String get stateNone => 'Geen';

  @override
  String get statePleaseSelect => 'Selecteer';

  @override
  String get stateCopied => 'Gekopieerd';

  @override
  String get stateSaved => 'Opgeslagen';

  @override
  String stateSaveFailed(String error) {
    return 'Opslaan mislukt: $error';
  }

  @override
  String get miniShuffleOn => 'Shuffle: aan';

  @override
  String get miniRepeatOn => 'Alles herhalen';

  @override
  String get miniRepeatOne => 'Nummer herhalen';

  @override
  String get miniRepeatOff => 'Niet herhalen';

  @override
  String get miniQueue => 'Wachtrij';

  @override
  String get miniOpenNowPlaying => 'Nu aan het spelen openen';

  @override
  String get miniMute => 'Dempen';

  @override
  String get npTitle => 'Nu aan het spelen';

  @override
  String get npComments => 'Reacties';

  @override
  String get npSimilar => 'Vergelijkbaar';

  @override
  String npSimilarTo(String title) {
    return 'Vergelijkbaar met $title';
  }

  @override
  String get npNoSimilar => 'Geen vergelijkbare nummers gevonden';

  @override
  String get npUpNext => 'Hierna';

  @override
  String get npQueueEmpty => 'Geen nummers meer in de wachtrij';

  @override
  String get npFromPrefix => 'Van ';

  @override
  String get npViewAlbum => 'Naar album';

  @override
  String get npViewArtist => 'Naar artiest';

  @override
  String get menuPlayNext => 'Volgende afspelen';

  @override
  String get menuAddedNext => 'Speelt hierna af';

  @override
  String get menuAddToQueue => 'Aan wachtrij toevoegen';

  @override
  String get menuAddedToQueue => 'Toegevoegd aan wachtrij';

  @override
  String get menuAddToPlaylist => 'Aan afspeellijst toevoegen';

  @override
  String get menuCreatePlaylist => 'Nieuwe afspeellijst';

  @override
  String get menuPlaylistNamePlaceholder => 'Naam afspeellijst';

  @override
  String get menuCreateAndAdd => 'Maken en toevoegen';

  @override
  String get menuPlaySimilar => 'Vergelijkbare nummers afspelen';

  @override
  String get menuDislike => 'Niet leuk';

  @override
  String get menuRemoveFromPlaylist => 'Uit afspeellijst verwijderen';

  @override
  String get menuRenamePlaylist => 'Afspeellijst hernoemen';

  @override
  String get menuDeletePlaylist => 'Afspeellijst verwijderen';

  @override
  String get shortcutGroupPlayback => 'Afspelen';

  @override
  String get shortcutGroupUi => 'Interface';

  @override
  String get shortcutGroupMediaKeys => 'Mediatoetsen';

  @override
  String get shortcutPlayPause => 'Afspelen / Pauzeren';

  @override
  String get shortcutSpaceKey => 'Spatiebalk';

  @override
  String get shortcutSeekForward => '5 sec vooruit';

  @override
  String get shortcutSeekBackward => '5 sec terug';

  @override
  String get shortcutVolumeUp => 'Volume omhoog';

  @override
  String get shortcutVolumeDown => 'Volume omlaag';

  @override
  String get shortcutMute => 'Dempen';

  @override
  String get shortcutRepeat => 'Herhaalmodus';

  @override
  String get shortcutLikeCurrent => 'Huidig nummer leuk vinden';

  @override
  String get shortcutDismissOverlay => 'Nu aan het spelen / dialoog sluiten';

  @override
  String get shortcutBack => 'Terug';

  @override
  String get shortcutForward => 'Vooruit';

  @override
  String get shortcutSwitchTab => 'Zijbalktab wisselen';

  @override
  String get shortcutKeyRangeTo => 't/m';

  @override
  String get shortcutMediaKeysLabel =>
      'Toetsenbord-mediatoetsen en koptelefoonknoppen';

  @override
  String get shortcutTypingHintMac =>
      'Tijdens het typen zijn alleen ⌘F en Esc actief';

  @override
  String get shortcutTypingHintOther =>
      'Tijdens het typen zijn alleen Ctrl+F en Esc actief';

  @override
  String get menuBarSettings => 'Instellingen…';

  @override
  String get menuBarView => 'Weergave';

  @override
  String get menuBarWindow => 'Venster';

  @override
  String get swatchLilac => 'Lila';

  @override
  String get swatchSky => 'Hemel';

  @override
  String get swatchMint => 'Munt';

  @override
  String get swatchSun => 'Zon';

  @override
  String get swatchRose => 'Roos';

  @override
  String get swatchFlame => 'Vlam';

  @override
  String get settingsGeneral => 'Algemeen';

  @override
  String get settingsShortcuts => 'Sneltoetsen';

  @override
  String get settingsPlugins => 'Plug-ins';

  @override
  String get settingsAbout => 'Over';

  @override
  String get settingsAppearance => 'Weergave';

  @override
  String get settingsLyrics => 'Songteksten';

  @override
  String get settingsPlayback => 'Afspelen';

  @override
  String get settingsStorage => 'Opslag';

  @override
  String get settingsAccentColor => 'Accentkleur';

  @override
  String get settingsLanguage => 'Taal';

  @override
  String get settingsLibraryDefaultPage => 'Standaardpagina Bibliotheek';

  @override
  String get langSystem => 'Systeemtaal';

  @override
  String get settingsMiniLyric => 'Songtekst altijd tonen in minispeler';

  @override
  String get settingsKeepRunning =>
      'Op de achtergrond blijven draaien na sluiten';

  @override
  String get settingsTrackChangeNotification =>
      'Melding bij wisselen van nummer';

  @override
  String get trayShowWindow => 'Venster tonen';

  @override
  String get trayQuit => 'Afsluiten';

  @override
  String get settingsDynamicIsland => 'Dynamic Island';

  @override
  String get settingsDynamicIslandHint =>
      'Toont wat er speelt rond de inkeping bovenaan; beweeg de muis erover voor bediening';

  @override
  String get settingsDockArt =>
      'Albumhoes als Dock-icoon tonen tijdens afspelen';

  @override
  String aboutDownloadVersion(String version) {
    return '$version downloaden';
  }

  @override
  String get aboutChecking => 'Controleren…';

  @override
  String get aboutCheckUpdate => 'Controleren op updates';

  @override
  String get aboutAutoCheck => 'Automatisch controleren op updates';

  @override
  String get aboutAnalytics => 'Anonieme gebruiksstatistieken verzenden';

  @override
  String get aboutSourceAndFeedback => 'Broncode en feedback';

  @override
  String aboutVersion(String version) {
    return 'Versie $version';
  }

  @override
  String get aboutLogs => 'Logbestanden';

  @override
  String get aboutLogsHint => 'Bijvoegen bij het melden van een probleem';

  @override
  String get aboutOpenFolder => 'Map openen';

  @override
  String get aboutOpen => 'Openen';

  @override
  String updaterNewVersion(String version) {
    return 'Nieuwe versie $version beschikbaar';
  }

  @override
  String get updaterUpToDate => 'Je gebruikt de nieuwste versie';

  @override
  String get updaterCheckFailed => 'Controleren op updates mislukt';

  @override
  String storageClearTitle(String size) {
    return '$size cache wissen?';
  }

  @override
  String get storageClearMessage =>
      'API-, audio- en afbeeldingscaches worden gewist\nen opnieuw opgehaald wanneer nodig.';

  @override
  String storageCleared(String size) {
    return '$size cache gewist';
  }

  @override
  String storageLimit(String size) {
    return '/ limiet $size';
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
    return 'Afbeeldingen $size';
  }

  @override
  String get storageClearing => 'Wissen…';

  @override
  String get storageClearCache => 'Cache wissen';

  @override
  String get storageCacheLimit => 'Cachelimiet';

  @override
  String get storageUnlimited => 'Onbeperkt';

  @override
  String get storageCategoryImages => 'Afbeeldingscache';

  @override
  String get storageCategoryAudio => 'Audiocache';

  @override
  String get storageCategoryApi => 'API-cache';

  @override
  String get storageCategoryCoverColors => 'Hoeskleurencache';

  @override
  String get storageCacheFolder => 'Cachemap';

  @override
  String get storageChangeFolder => 'Wijzigen';

  @override
  String get storageFolderChanged => 'Cachemap bijgewerkt';

  @override
  String get sourceMusicSource => 'Muziekbron';

  @override
  String get sourceLocal => 'Lokale muziek';

  @override
  String get sourceLocalDesc => 'Speel audiobestanden op je computer af';

  @override
  String get sourceBuiltIn => 'Ingebouwd';

  @override
  String get sourceInUse => 'Actief';

  @override
  String get sourceScanning => 'Scannen…';

  @override
  String get sourceNoFolders => 'Geen mappen toegevoegd';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return '$folders mappen, $albums albums';
  }

  @override
  String get sourceAddFolderEllipsis => 'Muziekmap toevoegen…';

  @override
  String get sourceAddFolder => 'Map toevoegen';

  @override
  String get sourceAddMusicFolder => 'Muziekmap toevoegen';

  @override
  String get sourceRescan => 'Opnieuw scannen';

  @override
  String get sourceMusicFolders => 'Muziekmappen';

  @override
  String get sourceNoFoldersAdded => 'Nog geen muziekmappen toegevoegd';

  @override
  String get sourceOpenInFileManager => 'Openen in bestandsbeheer';

  @override
  String get sourceShowInFileManager => 'Tonen in bestandsbeheer';

  @override
  String get sourceStopScanningFolder => 'Stoppen met scannen van deze map';

  @override
  String sourceSwitchedTo(String name) {
    return 'Overgeschakeld naar \"$name\"';
  }

  @override
  String get sourceFolderAlreadyScanned => 'Deze map wordt al gescand';

  @override
  String get sourceNoMusicFound => 'Geen muziek gevonden';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$countString nummers',
      one: '1 nummer',
    );
    return 'Scannen… $_temp0';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          '$countString mappen konden niet worden gelezen en zijn overgeslagen',
      one: '1 map kon niet worden gelezen en is overgeslagen',
    );
    return '$_temp0';
  }

  @override
  String get sourceFolderUnreadable => 'Onleesbaar, overgeslagen';

  @override
  String get sourceCancelScan => 'Scannen annuleren';

  @override
  String get sourceNotFound => 'Muziekbron niet gevonden';

  @override
  String pluginsLoadedToast(int count) {
    return '$count plug-ins geladen';
  }

  @override
  String get pluginFind => 'Plug-ins zoeken';

  @override
  String get pluginInstallTitle => 'Plug-in installeren';

  @override
  String get pluginTabInstalled => 'Geïnstalleerd';

  @override
  String get pluginTabOfficial => 'Officieel';

  @override
  String get pluginOpenDir => 'Plug-inmap openen';

  @override
  String get pluginThirdPartyHint =>
      'Plug-ins van derden worden onderhouden door hun eigen makers';

  @override
  String get pluginDevDocs => 'Plug-indocumentatie ›';

  @override
  String get pluginComingSoon => 'Binnenkort';

  @override
  String get pluginInstallFromLink => 'Installeren via link';

  @override
  String get pluginInstallFromLinkHint => 'GitHub-repository, Release of .zip';

  @override
  String pluginUninstallTitle(String name) {
    return '\"$name\" verwijderen?';
  }

  @override
  String get pluginUninstallMessage =>
      'Instellingen en inloggegevens van de plug-in worden ook verwijderd';

  @override
  String pluginUninstalled(String name) {
    return '\"$name\" verwijderd';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return 'Update beschikbaar: $version';
  }

  @override
  String pluginNeedSetting(String field) {
    return 'Vereist $field';
  }

  @override
  String pluginSignedInAs(String name) {
    return 'Ingelogd als $name';
  }

  @override
  String pluginDisabledToast(String name) {
    return '\"$name\" uitgeschakeld';
  }

  @override
  String pluginEnabledToast(String name) {
    return '\"$name\" ingeschakeld';
  }

  @override
  String get pluginHasUpdate => 'Update';

  @override
  String get pluginSignInAccount => 'Inloggen';

  @override
  String get pluginSettingsEllipsis => 'Plug-ininstellingen…';

  @override
  String get pluginDisable => 'Plug-in uitschakelen';

  @override
  String get pluginReload => 'Plug-ins herladen';

  @override
  String get pluginUninstallEllipsis => 'Plug-in verwijderen…';

  @override
  String get pluginDeleteEllipsis => 'Plug-in wissen…';

  @override
  String get pluginDisabledBadge => 'Uitgeschakeld';

  @override
  String get pluginNotLoadedBadge => 'Niet geladen';

  @override
  String get pluginNotLoadedStatus => 'Laden van plug-in mislukt';

  @override
  String get pluginEmptyTitle => 'Geen plug-ins geïnstalleerd';

  @override
  String get pluginEmptyHint => 'Installeren via GitHub-link';

  @override
  String get pluginSettingsTitle => 'Plug-ininstellingen';

  @override
  String get pluginTestConnection => 'Verbinding testen';

  @override
  String get pluginTesting => 'Testen…';

  @override
  String get pluginTestOk => 'Verbonden';

  @override
  String get pluginSectionAccount => 'Account';

  @override
  String get pluginSectionCapabilities => 'Mogelijkheden';

  @override
  String get pluginSectionPermissions => 'Machtigingen';

  @override
  String get pluginDisabledHint =>
      'Plug-in is uitgeschakeld. Schakel in om te gebruiken';

  @override
  String get pluginUninstallBtn => 'Plug-in verwijderen';

  @override
  String get pluginSignInSyncHint =>
      'Log in om favorieten en afspeellijsten te synchroniseren';

  @override
  String get pluginGetIt => 'Ophalen ›';

  @override
  String pluginUpdatedToast(String name) {
    return '\"$name\" bijgewerkt';
  }

  @override
  String pluginInstalledToast(String name) {
    return '\"$name\" geïnstalleerd';
  }

  @override
  String pluginInstallFailed(String error) {
    return 'Installatie mislukt: $error';
  }

  @override
  String get pluginInstallPrompt =>
      'Plak een GitHub-repository-URL\nof een downloadlink van een plug-in';

  @override
  String get pluginInstallPlaceholder => 'github.com/eigenaar/repo';

  @override
  String get pluginInstallSupportHint =>
      'Ondersteunt GitHub-repositories, Releases, plugin.json en .zip-links';

  @override
  String get pluginReading => 'Lezen…';

  @override
  String get pluginNextStep => 'Volgende';

  @override
  String get pluginInstallFromLocal => 'Installeren uit lokale map…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', uitgebracht $ago';
  }

  @override
  String get pluginLocalFolder => 'Lokale map';

  @override
  String get pluginLatestCode => 'Nieuwste code';

  @override
  String pluginInstalledVersion(String version) {
    return 'Geïnstalleerd $version';
  }

  @override
  String get pluginPermissionsNeeded => 'Vereiste machtigingen';

  @override
  String get pluginPermNoNetwork => 'Geen netwerktoegang';

  @override
  String get pluginPermNoNetworkDetail => 'Maakt geen verbinding met websites';

  @override
  String get pluginPermAnyWebsite => 'Elke website';

  @override
  String get pluginPermAnyWebsiteDetail =>
      'Kan verbinding maken met elke website';

  @override
  String get pluginPermAnyWebsiteFull => 'Heeft toegang tot elke website';

  @override
  String get pluginPermNetwork => 'Netwerktoegang';

  @override
  String get pluginPermPlayerState => 'Afspeelstatus lezen';

  @override
  String get pluginPermPlayerStateDetail =>
      'Kan huidig nummer, afspeel-/pauzestatus en positie zien';

  @override
  String get pluginPermPlayerLyrics => 'Huidige songtekst lezen';

  @override
  String get pluginPermPlayerLyricsDetail =>
      'Kan songtekst en vertaling van het huidige nummer zien';

  @override
  String get pluginPermSignInDetail =>
      'Opent een inlogpagina en leest cookies na het inloggen';

  @override
  String get pluginPermProcess => 'Lokale programma\'s starten';

  @override
  String get pluginPermProcessBadge => 'Toestemming vereist';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. Standaard uit; in te schakelen in de plug-ininstellingen';
  }

  @override
  String get pluginPermIpc => 'Verbinden met lokale apps';

  @override
  String pluginPermIpcDetail(String names) {
    return 'Communiceert met andere apps op deze computer: $names';
  }

  @override
  String get pluginPermStorage => 'Lokale opslag';

  @override
  String get pluginPermStorageDetail =>
      'Slaat instellingen, inlogstatus en cache op';

  @override
  String get pluginCapabilitiesProvided => 'Geboden mogelijkheden';

  @override
  String get pluginNavIconHint =>
      'Items met een icoon worden aan de zijbalk toegevoegd';

  @override
  String get pluginTrustHint =>
      'Installeer alleen plug-ins uit vertrouwde bronnen';

  @override
  String get pluginInstalling => 'Installeren…';

  @override
  String get pluginYourServer => 'je ingestelde server';

  @override
  String pluginCanAccessHosts(String hosts) {
    return 'Toegang tot $hosts';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return 'Toegang tot $hosts en $count in totaal';
  }

  @override
  String get pluginOnlyYourServer =>
      'Alleen toegang tot de server uit de instellingen';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts en de server uit de instellingen';
  }

  @override
  String get pluginAnyProgram => 'Elk lokaal programma';

  @override
  String get officialJellyfinDesc => 'Verbind met een Jellyfin-server';

  @override
  String get officialPlexDesc => 'Verbind met Plex Media Server';

  @override
  String get officialSubsonicDesc =>
      'Verbind met Navidrome en andere Subsonic-servers';

  @override
  String get officialEmbyDesc => 'Verbind met een Emby-server';

  @override
  String get officialLastfmDesc => 'Scrobble wat je luistert naar Last.fm';

  @override
  String get officialListenbrainzDesc =>
      'Scrobble naar ListenBrainz of een eigen server';

  @override
  String get officialDiscordDesc => 'Laat op Discord zien wat je luistert';

  @override
  String get officialWebdavDesc =>
      'Speel muziek af van WebDAV-servers zoals een NAS, Nextcloud of OpenList';

  @override
  String get capSuggest => 'Suggesties';

  @override
  String get capLyrics => 'Songteksten';

  @override
  String get capPlaylist => 'Afspeellijsten';

  @override
  String get capEditPlaylist => 'Lijsten bewerken';

  @override
  String get capFavorites => 'Favorieten';

  @override
  String get capAlbum => 'Albums';

  @override
  String get capArtist => 'Artiesten';

  @override
  String get capRadio => 'Radio';

  @override
  String get capSimilar => 'Vergelijkbaar';

  @override
  String get capHistory => 'Geschiedenis';

  @override
  String get capScrobble => 'Scrobbling';

  @override
  String get capPlaybackStatus => 'Afspeelstatus';

  @override
  String get capDislike => 'Niet leuk';

  @override
  String get capTrackMenu => 'Nummermenu';

  @override
  String get mcpPortRangeError => 'Poort moet tussen 1024 en 65535 liggen';

  @override
  String mcpPortUpdated(int port) {
    return 'Poort bijgewerkt naar $port';
  }

  @override
  String mcpCopiedLabel(String label) {
    return '$label gekopieerd';
  }

  @override
  String mcpRunning(String url) {
    return 'Actief · $url';
  }

  @override
  String get mcpStopped => 'Gestopt';

  @override
  String get mcpEnableLocal => 'Lokale MCP-server inschakelen';

  @override
  String get mcpEnableHint =>
      'Luistert alleen op 127.0.0.1 zodat externe AI-clients afspelen en zoeken kunnen bedienen';

  @override
  String mcpSessions(int count) {
    return '$count sessies';
  }

  @override
  String get mcpListenPort => 'Poort';

  @override
  String get mcpPortHint => 'Standaard 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'MCP-modus voor laden op aanvraag';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return 'Stelt eerst $core kerntools beschikbaar + $lazy extra tools op aanvraag';
  }

  @override
  String mcpLazyHintOff(int total) {
    return 'Stelt alle $total tools beschikbaar die door de huidige bron worden ondersteund';
  }

  @override
  String get mcpReadOnly => 'Veilige alleen-lezenmodus';

  @override
  String get mcpReadOnlyHint =>
      'Blokkeert schrijfacties zoals afspeellijsten bewerken, reageren en liken';

  @override
  String get mcpAuthSection => 'Authenticatie';

  @override
  String get mcpRequireToken => 'Bearer Token vereisen';

  @override
  String get mcpRequireTokenHint =>
      'Clients moeten de header Authorization: Bearer <token> meesturen';

  @override
  String get mcpHttpConfigTitle => 'Clientconfiguratie (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Voor HTTP MCP-clients zoals Antigravity, Cursor en Claude:';

  @override
  String get mcpCopyHttpConfig => 'HTTP-configuratie kopiëren';

  @override
  String get mcpHttpConfigLabel => 'Streamable HTTP-configuratie';

  @override
  String get mcpStdioConfigTitle =>
      'Stdio-bridgeconfiguratie (automatisch wekken)';

  @override
  String get mcpStdioConfigDesc =>
      'Voor clients die alleen stdio ondersteunen; start de app automatisch op de achtergrond als deze niet draait:';

  @override
  String get mcpCopyStdioConfig => 'Stdio-configuratie kopiëren';

  @override
  String get mcpStdioConfigLabel => 'Stdio-bridgeconfiguratie';

  @override
  String mcpPortStartFailed(int port, String error) {
    return 'Starten op poort $port mislukt: $error';
  }

  @override
  String get tabSongs => 'Nummers';

  @override
  String get tabAlbums => 'Albums';

  @override
  String get tabPlaylists => 'Afspeellijsten';

  @override
  String get tabArtists => 'Artiesten';

  @override
  String get tabArtistSearch => 'Artiesten';

  @override
  String get sortTitleAZ => 'Titel A-Z';

  @override
  String get sortTitleZA => 'Titel Z-A';

  @override
  String get sortReleaseDate => 'Uitgavedatum';

  @override
  String get sortDefault => 'Standaard';

  @override
  String get sortAddedTime => 'Datum toegevoegd';

  @override
  String get sortArtistAZ => 'Artiest A-Z';

  @override
  String get sortArtistZA => 'Artiest Z-A';

  @override
  String get sortAlbumAZ => 'Album A-Z';

  @override
  String get sortAlbumZA => 'Album Z-A';

  @override
  String get libraryEmptyTitle => 'Je bibliotheek is leeg';

  @override
  String get libraryAddSource => 'Muziekbron toevoegen';

  @override
  String get libraryNoAlbums => 'Nog geen albums';

  @override
  String get libraryNoSongs => 'Nog geen nummers';

  @override
  String get libraryNoPlaylists => 'Nog geen afspeellijsten';

  @override
  String get libraryNoArtists => 'Nog geen artiesten';

  @override
  String get libraryEarlier => 'Eerder';

  @override
  String get libraryCreatedByMe => 'Door mij gemaakt';

  @override
  String get libraryCollected => 'Opgeslagen';

  @override
  String countTracks(int count) {
    return '$count nummers';
  }

  @override
  String countSongs(int count) {
    return '$count nummers';
  }

  @override
  String countAlbums(int count) {
    return '$count albums';
  }

  @override
  String countPlays(String count) {
    return '$count keer afgespeeld';
  }

  @override
  String countComments(String count) {
    return '$count reacties';
  }

  @override
  String durationHours(int count) {
    return '$count uur';
  }

  @override
  String durationMinutes(int count) {
    return '$count min';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks nummers · $minutes min';
  }

  @override
  String get albumNotFound => 'Album niet gevonden';

  @override
  String get albumKindAlbum => 'Album';

  @override
  String get albumKindSingle => 'Single';

  @override
  String get albumKindCompilation => 'Verzamelalbum';

  @override
  String get albumTracksTitle => 'Nummers';

  @override
  String albumReleasedIn(int year) {
    return 'Uitgebracht in $year';
  }

  @override
  String albumReleasedOn(String date) {
    return 'Uitgebracht op $date';
  }

  @override
  String artistFollowed(String name) {
    return '$name gevolgd';
  }

  @override
  String get artistUnfollowed => 'Ontvolgd';

  @override
  String get artistFollowFailed => 'Kon niet volgen, probeer het later opnieuw';

  @override
  String get artistUnfollowFailed =>
      'Kon niet ontvolgen, probeer het later opnieuw';

  @override
  String get artistSimilar => 'Vergelijkbare artiesten';

  @override
  String artistHotTracksOf(String name) {
    return 'Populaire nummers van $name';
  }

  @override
  String get artistLatestRelease => 'Nieuwste uitgave';

  @override
  String get artistHotTracks => 'Populaire nummers';

  @override
  String get artistSinglesAndEps => 'Singles en EP\'s';

  @override
  String get playlistSearchPlaceholder => 'Zoeken in afspeellijst';

  @override
  String playlistDeleteConfirmTitle(String name) {
    return '\"$name\" verwijderen?';
  }

  @override
  String get playlistDeleteConfirmMessage =>
      'Deze afspeellijst wordt definitief verwijderd.';

  @override
  String get playlistColTitle => 'Titel';

  @override
  String get playlistColAlbum => 'Album';

  @override
  String get playlistColAdded => 'Toegevoegd';

  @override
  String get playlistEmpty => 'Nog geen nummers in deze afspeellijst';

  @override
  String playlistNoMatch(String query) {
    return 'Geen resultaten voor \"$query\"';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\" bevat $count nummers';
  }

  @override
  String get searchPlaceholder =>
      'Zoek nummers, albums, artiesten en afspeellijsten';

  @override
  String get searchSuggestions => 'Zoeksuggesties';

  @override
  String get searchUnsupported => 'Deze plug-in ondersteunt geen zoeken.';

  @override
  String get searchRecent => 'Recente zoekopdrachten';

  @override
  String get searchRecentResults => 'Recente resultaten';

  @override
  String get searchHot => 'Populair';

  @override
  String get searchRemoveHistory => 'Uit geschiedenis verwijderen';

  @override
  String get searchNoSongs => 'Geen nummers gevonden';

  @override
  String get searchNoAlbums => 'Geen albums gevonden';

  @override
  String get searchNoArtists => 'Geen artiesten gevonden';

  @override
  String get searchNoPlaylists => 'Geen afspeellijsten gevonden';

  @override
  String searchNoResults(String query) {
    return 'Geen resultaten voor \"$query\"';
  }

  @override
  String searchViewAllSongs(int count) {
    return 'Alle $count nummers bekijken';
  }

  @override
  String searchViewAllAlbums(int count) {
    return 'Alle $count albums bekijken';
  }

  @override
  String searchAllCount(int count) {
    return 'Alles ($count)';
  }

  @override
  String searchQueueName(String query) {
    return 'Zoeken \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return 'Zoeken: $query';
  }

  @override
  String get commentSortHot => 'Populair';

  @override
  String get commentSortLatest => 'Nieuwste';

  @override
  String get commentWrite => 'Reactie schrijven';

  @override
  String get commentEmpty => 'Nog geen reacties';

  @override
  String get commentLoadFailed => 'Laden van reacties mislukt';

  @override
  String get commentLikeFailed => 'Liken mislukt';

  @override
  String get commentAnonymous => 'Anoniem';

  @override
  String get commentReply => 'Reageren';

  @override
  String get commentPosted => 'Reactie geplaatst';

  @override
  String get commentReplyPosted => 'Antwoord geplaatst';

  @override
  String get commentPostFailed => 'Plaatsen mislukt';

  @override
  String get commentWriteTo => 'Reageren op';

  @override
  String get commentPosting => 'Plaatsen…';

  @override
  String get commentPost => 'Plaatsen';

  @override
  String get commentPlaceholder => 'Schrijf een reactie…';

  @override
  String commentReplyPlaceholder(String name) {
    return 'Antwoorden op $name…';
  }

  @override
  String get profileLocalUnsupported =>
      'Lokale muziek heeft geen profielpagina.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\" heeft geen profielpagina.';
  }

  @override
  String profileSignInHint(String name) {
    return 'Log in bij \"$name\" om je profiel te bekijken.';
  }

  @override
  String get profileTopArtists => 'Meest beluisterde artiesten';

  @override
  String get profileMostPlayed => 'Meest afgespeeld';

  @override
  String get profileMyPlaylists => 'Mijn afspeellijsten';

  @override
  String signOutConfirmTitle(String name) {
    return 'Uitloggen bij \"$name\"?';
  }

  @override
  String get signOutConfirmMessage =>
      'Je bibliotheek, afspeellijsten en aanbevelingen van deze bron worden verborgen\ntotdat je opnieuw inlogt.';

  @override
  String signInDialogTitle(String name) {
    return 'Inloggen bij $name';
  }

  @override
  String pluginUiFrom(String name) {
    return 'Van $name';
  }

  @override
  String get signInQrFailed => 'QR-code genereren mislukt';

  @override
  String get remoteNeedSignIn => 'Inloggen vereist';

  @override
  String remoteErrorKind(String kind) {
    return 'Fout ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return 'Plug-in $id is niet geladen. Je kunt plug-ins herladen in Instellingen.';
  }

  @override
  String get remoteSwitchToLocalHint =>
      'Je kunt terugschakelen naar Lokale muziek in Instellingen';

  @override
  String get remoteNoDiscover =>
      'Deze plug-in heeft geen Ontdekken-pagina. Probeer Zoeken.';

  @override
  String get remoteNoHome =>
      'Deze plug-in heeft geen Home-pagina. Probeer Zoeken.';

  @override
  String get remoteNoContent => 'Hier staat nog niets.';

  @override
  String get remotePlayAlbumFailed =>
      'Kon dit album niet afspelen, probeer het later opnieuw';

  @override
  String get greetingLateNight => 'Goedenacht';

  @override
  String get greetingMorning => 'Goedemorgen';

  @override
  String get greetingNoon => 'Goedemiddag';

  @override
  String get greetingAfternoon => 'Goedemiddag';

  @override
  String get greetingEvening => 'Goedenavond';

  @override
  String get localRecentlyAdded => 'Recent toegevoegd';

  @override
  String get localEmptyHint =>
      'Nog geen nummers. Voeg een muziekmap toe in Instellingen';

  @override
  String get localArtistNotFound => 'Artiest niet gevonden';

  @override
  String get localFileMovedOrDeleted => 'Bestand is verplaatst of verwijderd';

  @override
  String get timeJustNow => 'Zojuist';

  @override
  String timeMinutesAgo(int count) {
    return '$count min geleden';
  }

  @override
  String timeHoursAgo(int count) {
    return '$count uur geleden';
  }

  @override
  String timeDaysAgo(int count) {
    return '$count d geleden';
  }

  @override
  String timeMonthsAgo(int count) {
    return '$count mnd geleden';
  }

  @override
  String timeYearsAgo(int count) {
    return '$count jr geleden';
  }

  @override
  String get timeToday => 'Vandaag';

  @override
  String get timeYesterday => 'Gisteren';

  @override
  String dateYear(int year) {
    return '$year';
  }

  @override
  String dateYearMonth(int year, int month) {
    return '$month-$year';
  }

  @override
  String dateMonthDay(int month, int day) {
    return '$day-$month';
  }

  @override
  String dateYearMonthDay(int year, int month, int day) {
    return '$day-$month-$year';
  }

  @override
  String toastSignedInAs(String name) {
    return 'Ingelogd: $name';
  }

  @override
  String get toastNotSignedIn => 'Niet ingelogd';

  @override
  String get toastSignOutFailed => 'Uitloggen mislukt';

  @override
  String get toastPlayAlbumFailed => 'Kan dit album niet afspelen';

  @override
  String get toastPlayPlaylistFailed => 'Kan deze afspeellijst niet afspelen';

  @override
  String toastPlaybackError(String error) {
    return 'Afspeelfout: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return 'Kan \"$title\" niet afspelen';
  }

  @override
  String toastStationEmpty(String name) {
    return 'Geen nummers in $name';
  }

  @override
  String toastStationOpenFailed(String name) {
    return 'Kan $name niet openen';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return 'Toegevoegd aan \"$name\"';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return 'Kon niet toevoegen aan \"$name\"';
  }

  @override
  String toastPlaylistCreated(String name) {
    return 'Afspeellijst \"$name\" gemaakt';
  }

  @override
  String get toastCreatePlaylistFailed => 'Kon afspeellijst niet maken';

  @override
  String get toastRemovedFromPlaylist => 'Verwijderd uit afspeellijst';

  @override
  String get toastRemoveFromPlaylistFailed =>
      'Kon niet uit afspeellijst verwijderen';

  @override
  String toastPlaylistRenamed(String name) {
    return 'Hernoemd naar \"$name\"';
  }

  @override
  String get toastRenamePlaylistFailed => 'Kon afspeellijst niet hernoemen';

  @override
  String toastPlaylistDeleted(String name) {
    return '\"$name\" verwijderd';
  }

  @override
  String get toastDeletePlaylistFailed => 'Kon afspeellijst niet verwijderen';

  @override
  String get toastMovePlaylistTrackFailed =>
      'Kon volgorde van nummers niet wijzigen';

  @override
  String get toastNoSimilarFound => 'Geen vergelijkbare nummers gevonden';

  @override
  String toastSimilarQueueName(String title) {
    return 'Vergelijkbaar met \"$title\"';
  }

  @override
  String get toastFindSimilarFailed => 'Kon geen vergelijkbare nummers vinden';

  @override
  String toastActionFailed(String title) {
    return '\"$title\" mislukt';
  }

  @override
  String get toastDisliked => 'We bevelen minder van dit soort nummers aan';

  @override
  String toastDislikeFailed(String name) {
    return 'Kon $name niet op de hoogte stellen';
  }

  @override
  String get toastLikeFailed => 'Kon nummer niet leuk vinden';

  @override
  String get toastUnlikeFailed => 'Kon like niet verwijderen';

  @override
  String get toastSaveAlbumFailed => 'Kon dit album niet opslaan';

  @override
  String get toastUnsaveAlbumFailed => 'Kon dit album niet verwijderen';

  @override
  String toastAlbumSaved(String title) {
    return '\"$title\" opgeslagen';
  }

  @override
  String get toastAlbumUnsaved => 'Verwijderd uit bibliotheek';

  @override
  String get toastSavePlaylistFailed => 'Kon deze afspeellijst niet opslaan';

  @override
  String get toastUnsavePlaylistFailed =>
      'Kon deze afspeellijst niet verwijderen';

  @override
  String toastPlaylistSaved(String title) {
    return '\"$title\" opgeslagen';
  }

  @override
  String get toastPlaylistUnsaved => 'Verwijderd uit bibliotheek';

  @override
  String pluginErrIdTaken(String id) {
    return 'id $id is al in gebruik';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'Vereist YesPlayMusic $required of nieuwer (huidig: $current)';
  }

  @override
  String get pluginErrEmptyLink => 'Voer een link in';

  @override
  String get pluginErrInvalidLink => 'Niet-herkende link';

  @override
  String pluginErrDownloadNetwork(String error) {
    return 'Download mislukt, controleer je netwerk: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return 'GitHub-repository $slug niet gevonden';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return 'Geen plugin.json gevonden in $path';
  }

  @override
  String get pluginErrNoManifestInLink =>
      'Geen plugin.json gevonden op deze link';

  @override
  String pluginErrMissingEntry(String file) {
    return 'Plug-in mist startbestand $file';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return 'Niet gevonden: $url';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'GitHub heeft het verzoek tijdelijk geweigerd (limiet bereikt). Probeer het later opnieuw';

  @override
  String pluginErrDownloadHttp(int code) {
    return 'Download mislukt: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => 'Plug-in is te groot (meer dan 50 MB)';

  @override
  String get pluginErrInvalidZip =>
      'Het gedownloade bestand is geen geldig .zip-archief';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json is geen geldige JSON: $error';
  }

  @override
  String get pluginErrManifestObject => 'plugin.json moet een JSON-object zijn';

  @override
  String pluginErrManifestPlayer(String value) {
    return 'permissions.player bevat niet-ondersteunde waarde \"$value\"; alleen \"state\" en \"lyrics\" worden ondersteund';
  }

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\" mag alleen kleine letters, cijfers en . _ - bevatten';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\" is gereserveerd';

  @override
  String get pluginErrManifestNoName => 'Veld name ontbreekt';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\" moet een .js-bestand in de plug-inmap zijn';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\" moet een png-, jpg- of webp-bestand in de plug-inmap zijn';
  }

  @override
  String pluginErrStopped(String name) {
    return '$name is gestopt';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: plugin.json ontbreekt';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name vereist YesPlayMusic $version of nieuwer';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: plug-inproces onverwacht gestopt';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op gaf geen object terug';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op gaf geen array terug';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name gaf een ongeldige stream-URL terug';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return 'Dubbele plug-in-id: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return 'Plug-in reageerde niet binnen $seconds sec en is uitgeschakeld';
  }

  @override
  String get pluginErrOomDisabled =>
      'Plug-in had te weinig geheugen en is uitgeschakeld';

  @override
  String get pluginErrLoadTimeout => 'Time-out bij laden';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return 'Time-out voor $op ($seconds sec)';
  }

  @override
  String get pluginErrClosed => 'Plug-in is gesloten';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name ondersteunt $op niet';
  }

  @override
  String sourceErrNotFound(String source) {
    return 'Bron niet gevonden: $source';
  }

  @override
  String get actionReplace => 'Vervangen';

  @override
  String pluginIdConflict(String name, String source) {
    return '\"$name\" is al geïnstalleerd vanaf $source, een andere bron met dezelfde id. Vervangen wist de instellingen, inloggegevens en toegekende machtigingen.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return '\"$name\" is al geïnstalleerd met dezelfde id, maar dezelfde bron kan niet worden bevestigd. Vervangen wist de instellingen, inloggegevens en toegekende machtigingen.';
  }

  @override
  String get pluginCheckUpdate => 'Controleren op updates';

  @override
  String pluginUpToDate(String name) {
    return '\"$name\" is up-to-date';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '\"$name\" kan worden bijgewerkt naar $version';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return 'Controleren op updates mislukt: $error';
  }

  @override
  String get pluginSectionUpdates => 'Updates';

  @override
  String get pluginAutoUpdate => 'Automatisch bijwerken';

  @override
  String get pluginAutoUpdateDetail =>
      'Installeert nieuwe versies op de achtergrond. Versies die nieuwe machtigingen vragen vereisen nog steeds jouw bevestiging.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'Alleen beschikbaar voor plug-ins geïnstalleerd via GitHub of met een GitHub-repository in plugin.json.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return '\"$name\" bijgewerkt naar $version';
  }

  @override
  String get settingsReplayGain => 'Volumenormalisatie';

  @override
  String get settingsReplayGainHint =>
      'Speelt alle nummers op hetzelfde volume af';

  @override
  String get gainModeOff => 'Uit';

  @override
  String get gainModeTrack => 'Per nummer';

  @override
  String get gainModeAlbum => 'Per album';

  @override
  String get gainModeSmart => 'Slim';

  @override
  String get gainModeOffInfo =>
      'Nummers worden op hun oorspronkelijke volume afgespeeld.';

  @override
  String get gainModeTrackInfo =>
      'Elk nummer wordt op vergelijkbare luidheid ingesteld. Ideaal voor shuffle of afspeellijsten met verschillende albums.';

  @override
  String get gainModeAlbumInfo =>
      'Het hele album wordt samen aangepast, zodat volumeverschillen tussen nummers behouden blijven. Ideaal voor volledige albums.';

  @override
  String get gainModeSmartInfo =>
      'Gebruikt Per album wanneer je een album op volgorde afspeelt, en Per nummer in andere gevallen (shuffle, afspeellijsten, radio).';

  @override
  String get gainModeNote =>
      'Vereist ReplayGain-tags in het bestand of luidheidsgegevens van de plug-in. Nummers zonder beide worden niet aangepast.';

  @override
  String get settingsEqualizer => 'Equalizer';

  @override
  String get eqPresetFlat => 'Vlak';

  @override
  String get eqPresetPop => 'Pop';

  @override
  String get eqPresetRock => 'Rock';

  @override
  String get eqPresetVocal => 'Zang';

  @override
  String get eqPresetBassBoost => 'Basversterking';

  @override
  String get eqPresetTrebleBoost => 'Hoge tonen';

  @override
  String get eqPresetClassical => 'Klassiek';

  @override
  String get eqPresetJazz => 'Jazz';

  @override
  String get eqPresetElectronic => 'Elektronisch';

  @override
  String get eqPresetCustom => 'Aangepast';

  @override
  String get sleepTimer => 'Slaaptimer';

  @override
  String sleepMinutes(int n) {
    return '$n min';
  }

  @override
  String get sleepCustom => 'Aangepast…';

  @override
  String get sleepAfterTrack => 'Einde van dit nummer';

  @override
  String get sleepOff => 'Timer uitschakelen';

  @override
  String sleepLeft(String time) {
    return 'Nog $time';
  }

  @override
  String get sleepCustomTitle => 'Afspelen stoppen na';

  @override
  String get sleepCustomPlaceholder => 'Minuten';

  @override
  String get sleepCustomAction => 'Starten';

  @override
  String toastSleepIn(int n) {
    return 'Afspelen stopt over $n min';
  }

  @override
  String get toastSleepAfterTrack => 'Afspelen stopt na dit nummer';

  @override
  String get toastSleepOff => 'Slaaptimer uitgeschakeld';

  @override
  String get shortcutEnableGlobal => 'Globale sneltoetsen inschakelen';

  @override
  String get shortcutResetDefaults => 'Standaardwaarden herstellen';

  @override
  String get shortcutColumnAction => 'Actie';

  @override
  String get shortcutScopeApp => 'In app';

  @override
  String get shortcutScopeGlobal => 'Globaal';

  @override
  String get shortcutUnset => 'Niet ingesteld';

  @override
  String get shortcutOpenSearch => 'Zoeken openen';

  @override
  String get shortcutModifiers => 'Modificatietoetsen';

  @override
  String get shortcutMainKey => 'Toets';

  @override
  String get shortcutMoreKeys => 'Meer toetsen';

  @override
  String get shortcutCommonKeys => 'Veelgebruikte toetsen';

  @override
  String get shortcutClear => 'Wissen';

  @override
  String get shortcutReplace => 'Vervangen';

  @override
  String shortcutConflictUsedBy(String action) {
    return 'Gebruikt door \"$action\"';
  }

  @override
  String get pluginInstallFromZip => 'Installeren uit .zip…';

  @override
  String get pluginLocalZip => 'Lokale .zip';

  @override
  String get pluginSyncLocal => 'Synchroniseren vanuit lokaal';

  @override
  String get actionSync => 'Synchroniseren';

  @override
  String get pluginSyncing => 'Synchroniseren…';

  @override
  String pluginSyncedToast(String name) {
    return '\"$name\" gesynchroniseerd';
  }

  @override
  String get pluginLocalSourceMissingTitle => 'Lokale map niet gevonden';

  @override
  String get pluginLocalSourceMissingMessage =>
      'De oorspronkelijke map is verplaatst of onleesbaar. Kies een nieuwe map om te synchroniseren.';

  @override
  String get pluginChooseFolder => 'Map kiezen';

  @override
  String get pluginErrSyncSymlink =>
      'Symlink-plug-ins hoeven niet overschreven te worden; herlaad plug-ins';

  @override
  String get pluginErrSyncOverlap =>
      'Bronmap overlapt met de map van de geïnstalleerde plug-in';

  @override
  String pluginErrSyncIdMismatch(String expected, String actual) {
    return 'Map bevat plug-in \"$actual\", verwacht \"$expected\"';
  }

  @override
  String get pluginDiagnostics => 'Diagnostiek';

  @override
  String get pluginDiagnosticsEmpty => 'Nog geen diagnostische gegevens';

  @override
  String get pluginDiagnosticsEmptySub =>
      'Console-uitvoer, levenscyclusgebeurtenissen en aanroepresultaten van deze sessie verschijnen hier';

  @override
  String get pluginDiagnosticsKindConsole => 'Console';

  @override
  String get pluginDiagnosticsKindLifecycle => 'Levenscyclus';

  @override
  String get pluginDiagnosticsKindCall => 'Aanroep';

  @override
  String get pluginDiagnosticsOk => 'Geslaagd';

  @override
  String get pluginDiagnosticsFailed => 'Mislukt';
}
