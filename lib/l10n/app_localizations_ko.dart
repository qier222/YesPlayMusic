// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Korean (`ko`).
class AppLocalizationsKo extends AppLocalizations {
  AppLocalizationsKo([String locale = 'ko']) : super(locale);

  @override
  String get navHome => '홈';

  @override
  String get navDiscover => '탐색';

  @override
  String get navLibrary => '보관함';

  @override
  String get navSearch => '검색';

  @override
  String get navSearchPage => '검색';

  @override
  String get navSettings => '설정';

  @override
  String get navProfile => '프로필';

  @override
  String get actionPlay => '재생';

  @override
  String get actionPause => '일시정지';

  @override
  String get actionPlayAll => '모두 재생';

  @override
  String get actionShuffle => '셔플';

  @override
  String get actionNext => '다음 곡';

  @override
  String get actionPrev => '이전 곡';

  @override
  String get actionLike => '좋아요';

  @override
  String get actionUnlike => '좋아요 취소';

  @override
  String get actionSaveAlbum => '앨범 저장';

  @override
  String get actionSavePlaylist => '플레이리스트 저장';

  @override
  String get actionUnsave => '저장 취소';

  @override
  String get actionFollow => '팔로우';

  @override
  String get actionFollowing => '팔로잉';

  @override
  String get actionMore => '더 보기';

  @override
  String get actionBack => '뒤로';

  @override
  String get actionClose => '닫기';

  @override
  String get windowMinimize => '최소화';

  @override
  String get windowMaximize => '최대화';

  @override
  String get windowRestore => '이전 크기로 복원';

  @override
  String get actionCancel => '취소';

  @override
  String get actionConfirm => '확인';

  @override
  String get actionClear => '지우기';

  @override
  String get actionClearShort => '비우기';

  @override
  String get actionRetry => '다시 시도';

  @override
  String get actionOpen => '열기';

  @override
  String get actionSave => '저장';

  @override
  String get actionSaving => '저장 중…';

  @override
  String get actionDone => '완료';

  @override
  String get actionApply => '적용';

  @override
  String get actionCopy => '복사';

  @override
  String get actionReset => '초기화';

  @override
  String get actionAdd => '추가';

  @override
  String get actionSelect => '선택';

  @override
  String get actionAll => '전체';

  @override
  String get actionCollapse => '접기';

  @override
  String get actionExpandAllCategories => '모든 카테고리';

  @override
  String get actionPrevPage => '이전 페이지';

  @override
  String get actionNextPage => '다음 페이지';

  @override
  String get actionViewFullText => '전체 보기';

  @override
  String get actionShow => '표시';

  @override
  String get actionHide => '숨기기';

  @override
  String get actionReload => '새로고침';

  @override
  String get actionInstall => '설치';

  @override
  String get actionUpdate => '업데이트';

  @override
  String get actionUninstall => '제거';

  @override
  String get actionEnable => '활성화';

  @override
  String get actionSignIn => '로그인';

  @override
  String get actionSignOut => '로그아웃';

  @override
  String get actionManageSources => '음악 소스 관리';

  @override
  String get actionManagePlugins => '플러그인 관리';

  @override
  String get actionGoSearch => '검색으로 이동';

  @override
  String get actionLoadMore => '더 불러오기';

  @override
  String get stateLoading => '불러오는 중…';

  @override
  String get stateLoadingShort => '로딩 중…';

  @override
  String get stateLoadFailed => '불러오기 실패';

  @override
  String get stateCouldNotLoad => '불러올 수 없습니다';

  @override
  String get stateSigningIn => '로그인 중…';

  @override
  String get stateSigningInShort => '로그인 중…';

  @override
  String get stateSignedIn => '로그인됨';

  @override
  String get stateNotSignedIn => '로그인되지 않음';

  @override
  String get stateNone => '없음';

  @override
  String get statePleaseSelect => '선택하세요';

  @override
  String get stateCopied => '복사됨';

  @override
  String get stateSaved => '저장됨';

  @override
  String stateSaveFailed(String error) {
    return '저장 실패: $error';
  }

  @override
  String get miniShuffleOn => '셔플: 켜짐';

  @override
  String get miniRepeatOn => '전체 반복';

  @override
  String get miniRepeatOne => '한 곡 반복';

  @override
  String get miniRepeatOff => '반복 끄기';

  @override
  String get miniQueue => '재생목록';

  @override
  String get miniOpenNowPlaying => '지금 재생 중 열기';

  @override
  String get miniMute => '음소거';

  @override
  String get npTitle => '지금 재생 중';

  @override
  String get npComments => '댓글';

  @override
  String get npSimilar => '비슷한 곡';

  @override
  String npSimilarTo(String title) {
    return '$title과(와) 비슷한 곡';
  }

  @override
  String get npNoSimilar => '비슷한 곡을 찾지 못했습니다';

  @override
  String get npUpNext => '다음 재생';

  @override
  String get npQueueEmpty => '재생목록에 더 이상 곡이 없습니다';

  @override
  String get npFromPrefix => '출처: ';

  @override
  String get npViewAlbum => '앨범 보기';

  @override
  String get npViewArtist => '아티스트 보기';

  @override
  String get menuPlayNext => '다음에 재생';

  @override
  String get menuAddedNext => '다음 곡으로 추가됨';

  @override
  String get menuAddToQueue => '재생목록에 추가';

  @override
  String get menuAddedToQueue => '재생목록에 추가됨';

  @override
  String get menuAddToPlaylist => '플레이리스트에 추가';

  @override
  String get menuCreatePlaylist => '새 플레이리스트';

  @override
  String get menuPlaylistNamePlaceholder => '플레이리스트 이름';

  @override
  String get menuCreateAndAdd => '만들고 추가';

  @override
  String get menuPlaySimilar => '비슷한 곡 재생';

  @override
  String get menuDislike => '관심 없음';

  @override
  String get menuRemoveFromPlaylist => '플레이리스트에서 삭제';

  @override
  String get shortcutGroupPlayback => '재생';

  @override
  String get shortcutGroupUi => '인터페이스';

  @override
  String get shortcutGroupMediaKeys => '미디어 키';

  @override
  String get shortcutPlayPause => '재생 / 일시정지';

  @override
  String get shortcutSpaceKey => '스페이스';

  @override
  String get shortcutSeekForward => '5초 앞으로';

  @override
  String get shortcutSeekBackward => '5초 뒤로';

  @override
  String get shortcutVolumeUp => '볼륨 높이기';

  @override
  String get shortcutVolumeDown => '볼륨 낮추기';

  @override
  String get shortcutMute => '음소거';

  @override
  String get shortcutRepeat => '반복 모드';

  @override
  String get shortcutLikeCurrent => '현재 곡 좋아요';

  @override
  String get shortcutDismissOverlay => '재생 화면 / 팝업 닫기';

  @override
  String get shortcutBack => '뒤로';

  @override
  String get shortcutForward => '앞으로';

  @override
  String get shortcutSwitchTab => '사이드바 탭 전환';

  @override
  String get shortcutKeyRangeTo => '~';

  @override
  String get shortcutMediaKeysLabel => '키보드 미디어 키 및 이어폰 버튼';

  @override
  String get shortcutTypingHintMac => '텍스트 입력 중에는 ⌘F와 Esc만 작동합니다';

  @override
  String get shortcutTypingHintOther => '텍스트 입력 중에는 Ctrl+F와 Esc만 작동합니다';

  @override
  String get menuBarSettings => '설정…';

  @override
  String get menuBarView => '보기';

  @override
  String get menuBarWindow => '윈도우';

  @override
  String get swatchLilac => '라일락';

  @override
  String get swatchSky => '스카이';

  @override
  String get swatchMint => '민트';

  @override
  String get swatchSun => '선';

  @override
  String get swatchRose => '로즈';

  @override
  String get swatchFlame => '플레임';

  @override
  String get settingsGeneral => '일반';

  @override
  String get settingsShortcuts => '단축키';

  @override
  String get settingsPlugins => '플러그인';

  @override
  String get settingsAbout => '정보';

  @override
  String get settingsAppearance => '외관';

  @override
  String get settingsLyrics => '가사';

  @override
  String get settingsPlayback => '재생';

  @override
  String get settingsStorage => '저장 공간';

  @override
  String get settingsAccentColor => '강조 색상';

  @override
  String get settingsLanguage => '언어';

  @override
  String get settingsLibraryDefaultPage => '보관함 기본 페이지';

  @override
  String get langSystem => '시스템 설정 따르기';

  @override
  String get settingsMiniLyric => '미니 플레이어에 항상 가사 표시';

  @override
  String get settingsKeepRunning => '창을 닫아도 백그라운드에서 계속 실행';

  @override
  String get settingsTrackChangeNotification => '곡 변경 시 시스템 알림 표시';

  @override
  String get trayShowWindow => '창 표시';

  @override
  String get trayQuit => '종료';

  @override
  String get settingsDynamicIsland => '다이내믹 아일랜드';

  @override
  String get settingsDynamicIslandHint =>
      '화면 상단 노치 주변에 재생 중인 곡을 표시하고, 마우스를 올리면 컨트롤이 펼쳐집니다';

  @override
  String aboutDownloadVersion(String version) {
    return '$version 다운로드';
  }

  @override
  String get aboutChecking => '확인 중…';

  @override
  String get aboutCheckUpdate => '업데이트 확인';

  @override
  String get aboutAutoCheck => '자동으로 업데이트 확인';

  @override
  String get aboutAnalytics => '익명 사용 통계 보내기';

  @override
  String get aboutSourceAndFeedback => '소스 코드 및 피드백';

  @override
  String aboutVersion(String version) {
    return '버전 $version';
  }

  @override
  String get aboutLogs => '로그 파일';

  @override
  String get aboutLogsHint => '문제 신고 시 첨부';

  @override
  String get aboutOpenFolder => '폴더 열기';

  @override
  String get aboutOpen => '열기';

  @override
  String updaterNewVersion(String version) {
    return '새 버전 $version 사용 가능';
  }

  @override
  String get updaterUpToDate => '최신 버전입니다';

  @override
  String get updaterCheckFailed => '업데이트 확인 실패';

  @override
  String storageClearTitle(String size) {
    return '캐시 $size를 지울까요?';
  }

  @override
  String get storageClearMessage =>
      'API, 오디오 및 이미지 캐시가 모두 삭제되며\n필요할 때 다시 가져옵니다.';

  @override
  String storageCleared(String size) {
    return '캐시 $size를 지웠습니다';
  }

  @override
  String storageLimit(String size) {
    return '/ $size 한도';
  }

  @override
  String storageApi(String size) {
    return 'API $size';
  }

  @override
  String storageAudio(String size) {
    return '오디오 $size';
  }

  @override
  String storageImage(String size) {
    return '이미지 $size';
  }

  @override
  String get storageClearing => '지우는 중…';

  @override
  String get storageClearCache => '캐시 지우기';

  @override
  String get sourceMusicSource => '음악 소스';

  @override
  String get sourceLocal => '로컬 음악';

  @override
  String get sourceLocalDesc => '컴퓨터에 저장된 음악 파일 재생';

  @override
  String get sourceBuiltIn => '내장';

  @override
  String get sourceInUse => '사용 중';

  @override
  String get sourceScanning => '스캔 중…';

  @override
  String get sourceNoFolders => '추가된 폴더 없음';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return '폴더 $folders개, 앨범 $albums개';
  }

  @override
  String get sourceAddFolderEllipsis => '음악 폴더 추가…';

  @override
  String get sourceAddFolder => '폴더 추가';

  @override
  String get sourceAddMusicFolder => '음악 폴더 추가';

  @override
  String get sourceRescan => '다시 스캔';

  @override
  String get sourceMusicFolders => '음악 폴더';

  @override
  String get sourceNoFoldersAdded => '아직 추가된 음악 폴더가 없습니다';

  @override
  String get sourceOpenInFileManager => '파일 관리자에서 열기';

  @override
  String get sourceShowInFileManager => '파일 관리자에서 보기';

  @override
  String get sourceStopScanningFolder => '이 폴더 스캔 중지';

  @override
  String sourceSwitchedTo(String name) {
    return '\"$name\"(으)로 전환됨';
  }

  @override
  String get sourceFolderAlreadyScanned => '이 폴더는 이미 스캔 대상에 포함되어 있습니다';

  @override
  String get sourceNoMusicFound => '음악을 찾지 못했습니다';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '스캔 중… $countString곡';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return '폴더 $countString개를 읽을 수 없어 건너뛰었습니다';
  }

  @override
  String get sourceFolderUnreadable => '읽을 수 없어 건너뜀';

  @override
  String get sourceCancelScan => '스캔 취소';

  @override
  String get sourceNotFound => '음악 소스를 찾을 수 없습니다';

  @override
  String pluginsLoadedToast(int count) {
    return '플러그인 $count개 불러옴';
  }

  @override
  String get pluginFind => '플러그인 찾기';

  @override
  String get pluginInstallTitle => '플러그인 설치';

  @override
  String get pluginTabInstalled => '설치됨';

  @override
  String get pluginTabOfficial => '공식 플러그인';

  @override
  String get pluginOpenDir => '플러그인 폴더 열기';

  @override
  String get pluginThirdPartyHint => '비공식 플러그인은 각 개발자가 관리합니다';

  @override
  String get pluginDevDocs => '플러그인 개발 문서 ›';

  @override
  String get pluginComingSoon => '출시 예정';

  @override
  String get pluginInstallFromLink => '링크로 설치';

  @override
  String get pluginInstallFromLinkHint => 'GitHub 저장소, Release 또는 .zip';

  @override
  String pluginUninstallTitle(String name) {
    return '\"$name\"을(를) 제거할까요?';
  }

  @override
  String get pluginUninstallMessage => '플러그인 설정과 로그인 정보도 함께 삭제됩니다';

  @override
  String pluginUninstalled(String name) {
    return '\"$name\" 제거됨';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return '$version(으)로 업데이트 가능';
  }

  @override
  String pluginNeedSetting(String field) {
    return '$field 입력 필요';
  }

  @override
  String pluginSignedInAs(String name) {
    return '$name(으)로 로그인됨';
  }

  @override
  String pluginDisabledToast(String name) {
    return '\"$name\" 비활성화됨';
  }

  @override
  String pluginEnabledToast(String name) {
    return '\"$name\" 활성화됨';
  }

  @override
  String get pluginHasUpdate => '업데이트';

  @override
  String get pluginSignInAccount => '계정 로그인';

  @override
  String get pluginSettingsEllipsis => '플러그인 설정…';

  @override
  String get pluginDisable => '플러그인 비활성화';

  @override
  String get pluginReload => '플러그인 새로고침';

  @override
  String get pluginUninstallEllipsis => '플러그인 제거…';

  @override
  String get pluginDeleteEllipsis => '플러그인 삭제…';

  @override
  String get pluginDisabledBadge => '비활성';

  @override
  String get pluginNotLoadedBadge => '로드 안 됨';

  @override
  String get pluginNotLoadedStatus => '플러그인을 불러오지 못했습니다';

  @override
  String get pluginEmptyTitle => '설치된 플러그인이 없습니다';

  @override
  String get pluginEmptyHint => 'GitHub 링크 지원';

  @override
  String get pluginSettingsTitle => '플러그인 설정';

  @override
  String get pluginTestConnection => '연결 테스트';

  @override
  String get pluginTesting => '테스트 중…';

  @override
  String get pluginTestOk => '연결되었습니다';

  @override
  String get pluginSectionAccount => '계정';

  @override
  String get pluginSectionCapabilities => '기능';

  @override
  String get pluginSectionPermissions => '권한';

  @override
  String get pluginDisabledHint => '플러그인이 비활성화되어 있습니다. 활성화하면 적용됩니다';

  @override
  String get pluginUninstallBtn => '플러그인 제거';

  @override
  String get pluginSignInSyncHint => '로그인하여 즐겨찾기와 플레이리스트 동기화';

  @override
  String get pluginGetIt => '받기 ›';

  @override
  String pluginUpdatedToast(String name) {
    return '\"$name\" 업데이트됨';
  }

  @override
  String pluginInstalledToast(String name) {
    return '\"$name\" 설치됨';
  }

  @override
  String pluginInstallFailed(String error) {
    return '설치 실패: $error';
  }

  @override
  String get pluginInstallPrompt => 'GitHub 저장소 주소 또는\n플러그인 다운로드 링크를 붙여넣으세요';

  @override
  String get pluginInstallPlaceholder => 'github.com/owner/repo';

  @override
  String get pluginInstallSupportHint =>
      'GitHub 저장소, Release, plugin.json 및 .zip 링크 지원';

  @override
  String get pluginReading => '읽는 중…';

  @override
  String get pluginNextStep => '다음';

  @override
  String get pluginInstallFromLocal => '로컬 폴더에서 설치…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', $ago 게시됨';
  }

  @override
  String get pluginLocalFolder => '로컬 폴더';

  @override
  String get pluginLatestCode => '최신 코드';

  @override
  String pluginInstalledVersion(String version) {
    return '설치됨 $version';
  }

  @override
  String get pluginPermissionsNeeded => '필요한 권한';

  @override
  String get pluginPermNoNetwork => '네트워크 접근 없음';

  @override
  String get pluginPermNoNetworkDetail => '어떤 웹사이트에도 연결하지 않음';

  @override
  String get pluginPermAnyWebsite => '모든 웹사이트 접근';

  @override
  String get pluginPermAnyWebsiteDetail => '모든 웹사이트에 연결 가능';

  @override
  String get pluginPermAnyWebsiteFull => '모든 웹사이트에 접근 가능';

  @override
  String get pluginPermNetwork => '네트워크 접근';

  @override
  String get pluginPermSignInDetail => '로그인 페이지를 열고 로그인 후 쿠키를 읽습니다';

  @override
  String get pluginPermProcess => '로컬 프로그램 실행';

  @override
  String get pluginPermProcessBadge => '별도 허용 필요';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. 기본 꺼짐, 플러그인 설정에서 켤 수 있음';
  }

  @override
  String get pluginPermIpc => '로컬 앱에 연결';

  @override
  String pluginPermIpcDetail(String names) {
    return '이 컴퓨터의 다른 앱과 통신: $names';
  }

  @override
  String get pluginPermStorage => '데이터 저장';

  @override
  String get pluginPermStorageDetail => '설정, 로그인 상태 및 캐시 저장';

  @override
  String get pluginCapabilitiesProvided => '제공하는 기능';

  @override
  String get pluginNavIconHint => '아이콘이 있는 항목은 사이드바에 추가됩니다';

  @override
  String get pluginTrustHint => '신뢰할 수 있는 출처의 플러그인만 설치하세요';

  @override
  String get pluginInstalling => '설치 중…';

  @override
  String get pluginYourServer => '설정한 서버';

  @override
  String pluginCanAccessHosts(String hosts) {
    return '$hosts 접근 가능';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return '$hosts 외 총 $count개 접근 가능';
  }

  @override
  String get pluginOnlyYourServer => '설정에서 지정한 서버에만 접근';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts 및 설정에서 지정한 서버';
  }

  @override
  String get pluginAnyProgram => '임의의 로컬 프로그램';

  @override
  String get officialJellyfinDesc => 'Jellyfin 서버에 연결';

  @override
  String get officialPlexDesc => 'Plex Media Server에 연결';

  @override
  String get officialSubsonicDesc => 'Navidrome 등 Subsonic 서버에 연결';

  @override
  String get officialEmbyDesc => 'Emby 서버에 연결';

  @override
  String get officialLastfmDesc => '들은 곡을 Last.fm에 기록';

  @override
  String get officialListenbrainzDesc => '들은 곡을 ListenBrainz나 자체 호스팅 서버에 기록';

  @override
  String get officialDiscordDesc => '듣고 있는 곡을 Discord에 표시';

  @override
  String get officialWebdavDesc =>
      'NAS, Nextcloud, OpenList 등 WebDAV 서버의 음악 재생';

  @override
  String get officialClassicYpmDesc =>
      '클래식 YesPlayMusic 그레이 테마, Barlow 서체 및 하단 플레이어 바 복원';

  @override
  String get capSuggest => '검색 제안';

  @override
  String get capLyrics => '가사';

  @override
  String get capPlaylist => '플레이리스트';

  @override
  String get capEditPlaylist => '플레이리스트 편집';

  @override
  String get capFavorites => '즐겨찾기';

  @override
  String get capAlbum => '앨범';

  @override
  String get capArtist => '아티스트';

  @override
  String get capRadio => '라디오';

  @override
  String get capSimilar => '비슷한 곡 추천';

  @override
  String get capHistory => '재생 기록';

  @override
  String get capScrobble => '스크로블';

  @override
  String get capPlaybackStatus => '재생 상태';

  @override
  String get capDislike => '관심 없음';

  @override
  String get capTrackMenu => '곡 메뉴';

  @override
  String get mcpPortRangeError => '포트 번호는 1024 ~ 65535 사이여야 합니다';

  @override
  String mcpPortUpdated(int port) {
    return '포트가 $port(으)로 업데이트되었습니다';
  }

  @override
  String mcpCopiedLabel(String label) {
    return '$label 복사됨';
  }

  @override
  String mcpRunning(String url) {
    return '실행 중 · $url';
  }

  @override
  String get mcpStopped => '중지됨';

  @override
  String get mcpEnableLocal => '로컬 MCP 서버 활성화';

  @override
  String get mcpEnableHint => '127.0.0.1에서만 수신하며 외부 AI 클라이언트가 재생과 검색을 제어합니다';

  @override
  String mcpSessions(int count) {
    return '$count개 세션';
  }

  @override
  String get mcpListenPort => '수신 포트';

  @override
  String get mcpPortHint => '기본값 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'MCP 지연 로딩 모드';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return '초기에 핵심 도구 $core개만 노출 + 필요 시 확장 도구 $lazy개 탐색';
  }

  @override
  String mcpLazyHintOff(int total) {
    return '현재 음악 소스가 지원하는 전체 $total개 도구를 모두 노출';
  }

  @override
  String get mcpReadOnly => '읽기 전용 안전 모드';

  @override
  String get mcpReadOnlyHint => '플레이리스트 수정, 댓글 작성, 좋아요 등 쓰기 작업 차단';

  @override
  String get mcpAuthSection => '보안 인증';

  @override
  String get mcpRequireToken => 'Bearer Token 요구';

  @override
  String get mcpRequireTokenHint =>
      '활성화 시 클라이언트는 Authorization: Bearer <token> 헤더를 포함해야 합니다';

  @override
  String get mcpHttpConfigTitle => '클라이언트 설정 (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Antigravity, Cursor, Claude 등 HTTP MCP 지원 클라이언트용:';

  @override
  String get mcpCopyHttpConfig => 'HTTP 설정 복사';

  @override
  String get mcpHttpConfigLabel => 'Streamable HTTP 설정';

  @override
  String get mcpStdioConfigTitle => 'Stdio 브리지 설정 (자동 실행 지원)';

  @override
  String get mcpStdioConfigDesc =>
      'stdio 전용 클라이언트용. 앱이 꺼져 있을 때 요청이 오면 자동으로 백그라운드에서 실행됩니다:';

  @override
  String get mcpCopyStdioConfig => 'Stdio 브리지 설정 복사';

  @override
  String get mcpStdioConfigLabel => 'Stdio 브리지 설정';

  @override
  String mcpPortStartFailed(int port, String error) {
    return '포트 $port 시작 실패: $error';
  }

  @override
  String get tabSongs => '노래';

  @override
  String get tabAlbums => '앨범';

  @override
  String get tabPlaylists => '플레이리스트';

  @override
  String get tabArtists => '아티스트';

  @override
  String get tabArtistSearch => '아티스트';

  @override
  String get sortTitleAZ => '제목 A-Z';

  @override
  String get sortReleaseDate => '발매일';

  @override
  String get sortDefault => '기본';

  @override
  String get sortAlbumAZ => '앨범 A-Z';

  @override
  String get libraryEmptyTitle => '보관함이 비어 있습니다';

  @override
  String get libraryAddSource => '음악 소스 추가';

  @override
  String get libraryNoAlbums => '아직 앨범이 없습니다';

  @override
  String get libraryNoSongs => '아직 노래가 없습니다';

  @override
  String get libraryNoPlaylists => '아직 플레이리스트가 없습니다';

  @override
  String get libraryNoArtists => '아직 아티스트가 없습니다';

  @override
  String get libraryEarlier => '이전';

  @override
  String get libraryCreatedByMe => '내가 만든 항목';

  @override
  String get libraryCollected => '저장한 항목';

  @override
  String countTracks(int count) {
    return '$count곡';
  }

  @override
  String countSongs(int count) {
    return '$count곡';
  }

  @override
  String countAlbums(int count) {
    return '앨범 $count개';
  }

  @override
  String countPlays(String count) {
    return '$count회';
  }

  @override
  String countComments(String count) {
    return '댓글 $count개';
  }

  @override
  String durationHours(int count) {
    return '$count시간';
  }

  @override
  String durationMinutes(int count) {
    return '$count분';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks곡 · $minutes분';
  }

  @override
  String get albumNotFound => '앨범을 찾을 수 없습니다';

  @override
  String get albumKindAlbum => '앨범';

  @override
  String get albumKindSingle => '싱글';

  @override
  String get albumKindCompilation => '컴필레이션';

  @override
  String get albumTracksTitle => '트랙';

  @override
  String albumReleasedIn(int year) {
    return '$year년 발매';
  }

  @override
  String albumReleasedOn(String date) {
    return '$date 발매';
  }

  @override
  String artistFollowed(String name) {
    return '$name을(를) 팔로우했습니다';
  }

  @override
  String get artistUnfollowed => '팔로우를 취소했습니다';

  @override
  String get artistFollowFailed => '팔로우할 수 없습니다. 나중에 다시 시도하세요';

  @override
  String get artistUnfollowFailed => '팔로우 취소할 수 없습니다. 나중에 다시 시도하세요';

  @override
  String get artistSimilar => '비슷한 아티스트';

  @override
  String artistHotTracksOf(String name) {
    return '$name의 인기곡';
  }

  @override
  String get artistLatestRelease => '최신 발매';

  @override
  String get artistHotTracks => '인기곡';

  @override
  String get artistSinglesAndEps => '싱글 및 EP';

  @override
  String get playlistSearchPlaceholder => '플레이리스트 내 검색';

  @override
  String get playlistColTitle => '제목';

  @override
  String get playlistColAlbum => '앨범';

  @override
  String get playlistColAdded => '추가된 날짜';

  @override
  String get playlistEmpty => '플레이리스트에 노래가 없습니다';

  @override
  String playlistNoMatch(String query) {
    return '\"$query\"에 대한 결과가 없습니다';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\"에 $count곡이 있습니다';
  }

  @override
  String get searchPlaceholder => '노래, 앨범, 아티스트, 플레이리스트 검색';

  @override
  String get searchUnsupported => '이 플러그인은 검색을 지원하지 않습니다.';

  @override
  String get searchRecent => '최근 검색';

  @override
  String get searchRecentResults => '최근 검색 결과';

  @override
  String get searchHot => '인기 검색어';

  @override
  String get searchRemoveHistory => '기록에서 삭제';

  @override
  String get searchNoSongs => '곡을 찾을 수 없습니다';

  @override
  String get searchNoAlbums => '앨범을 찾을 수 없습니다';

  @override
  String get searchNoArtists => '아티스트를 찾을 수 없습니다';

  @override
  String get searchNoPlaylists => '플레이리스트를 찾을 수 없습니다';

  @override
  String searchNoResults(String query) {
    return '\"$query\"에 대한 검색 결과가 없습니다';
  }

  @override
  String searchViewAllSongs(int count) {
    return '노래 $count곡 모두 보기';
  }

  @override
  String searchViewAllAlbums(int count) {
    return '앨범 $count개 모두 보기';
  }

  @override
  String searchAllCount(int count) {
    return '전체 $count';
  }

  @override
  String searchQueueName(String query) {
    return '검색 \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return '검색: $query';
  }

  @override
  String get commentSortHot => '인기순';

  @override
  String get commentSortLatest => '최신순';

  @override
  String get commentWrite => '댓글 작성';

  @override
  String get commentEmpty => '아직 댓글이 없습니다';

  @override
  String get commentLoadFailed => '댓글을 불러오지 못했습니다';

  @override
  String get commentLikeFailed => '좋아요 실패';

  @override
  String get commentAnonymous => '익명';

  @override
  String get commentReply => '답글';

  @override
  String get commentPosted => '댓글이 등록되었습니다';

  @override
  String get commentReplyPosted => '답글이 등록되었습니다';

  @override
  String get commentPostFailed => '등록 실패';

  @override
  String get commentWriteTo => '작성 대상:';

  @override
  String get commentPosting => '등록 중…';

  @override
  String get commentPost => '등록';

  @override
  String get commentPlaceholder => '댓글을 입력하세요…';

  @override
  String commentReplyPlaceholder(String name) {
    return '$name님에게 답글…';
  }

  @override
  String get profileLocalUnsupported => '로컬 음악에는 프로필 페이지가 없습니다.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\"에는 프로필 페이지가 없습니다.';
  }

  @override
  String profileSignInHint(String name) {
    return '\"$name\"에 로그인하면 프로필을 볼 수 있습니다.';
  }

  @override
  String get profileTopArtists => '자주 듣는 아티스트';

  @override
  String get profileMostPlayed => '자주 듣는 노래';

  @override
  String get profileMyPlaylists => '내가 만든 플레이리스트';

  @override
  String signOutConfirmTitle(String name) {
    return '\"$name\"에서 로그아웃할까요?';
  }

  @override
  String get signOutConfirmMessage =>
      '로그아웃하면 이 소스의 보관함, 플레이리스트 및 추천 항목이 숨겨집니다.\n다시 로그인하면 복원됩니다.';

  @override
  String signInDialogTitle(String name) {
    return '$name 로그인';
  }

  @override
  String get signInQrFailed => 'QR 코드 생성 실패';

  @override
  String get remoteNeedSignIn => '로그인이 필요합니다';

  @override
  String remoteErrorKind(String kind) {
    return '오류 ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return '플러그인 $id이(가) 로드되지 않았습니다. 설정에서 다시 불러올 수 있습니다.';
  }

  @override
  String get remoteSwitchToLocalHint => '설정에서 로컬 음악으로 전환할 수 있습니다';

  @override
  String get remoteNoDiscover => '이 플러그인에는 탐색 페이지가 없습니다. 검색을 이용해 보세요.';

  @override
  String get remoteNoHome => '이 플러그인에는 홈 페이지가 없습니다. 검색을 이용해 보세요.';

  @override
  String get remoteNoContent => '표시할 콘텐츠가 없습니다.';

  @override
  String get remotePlayAlbumFailed => '이 앨범을 재생할 수 없습니다. 나중에 다시 시도하세요';

  @override
  String get greetingLateNight => '늦은 밤이에요';

  @override
  String get greetingMorning => '좋은 아침입니다';

  @override
  String get greetingNoon => '좋은 점심입니다';

  @override
  String get greetingAfternoon => '좋은 오후입니다';

  @override
  String get greetingEvening => '좋은 저녁입니다';

  @override
  String get localRecentlyAdded => '최근 추가됨';

  @override
  String get localEmptyHint => '아직 노래가 없습니다. 설정에서 음악 폴더를 추가하세요';

  @override
  String get localArtistNotFound => '아티스트를 찾을 수 없습니다';

  @override
  String get localFileMovedOrDeleted => '파일이 이동되었거나 삭제되었습니다';

  @override
  String get timeJustNow => '방금 전';

  @override
  String timeMinutesAgo(int count) {
    return '$count분 전';
  }

  @override
  String timeHoursAgo(int count) {
    return '$count시간 전';
  }

  @override
  String timeDaysAgo(int count) {
    return '$count일 전';
  }

  @override
  String timeMonthsAgo(int count) {
    return '$count개월 전';
  }

  @override
  String timeYearsAgo(int count) {
    return '$count년 전';
  }

  @override
  String get timeToday => '오늘';

  @override
  String get timeYesterday => '어제';

  @override
  String dateYear(int year) {
    return '$year년';
  }

  @override
  String dateYearMonth(int year, int month) {
    return '$year년 $month월';
  }

  @override
  String dateMonthDay(int month, int day) {
    return '$month월 $day일';
  }

  @override
  String dateYearMonthDay(int year, int month, int day) {
    return '$year년 $month월 $day일';
  }

  @override
  String toastSignedInAs(String name) {
    return '로그인됨: $name';
  }

  @override
  String get toastNotSignedIn => '로그인되지 않음';

  @override
  String get toastSignOutFailed => '로그아웃 실패';

  @override
  String get toastPlayAlbumFailed => '이 앨범을 재생할 수 없습니다';

  @override
  String get toastPlayPlaylistFailed => '이 플레이리스트를 재생할 수 없습니다';

  @override
  String toastPlaybackError(String error) {
    return '재생 오류: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return '\"$title\"을(를) 재생할 수 없습니다';
  }

  @override
  String toastStationEmpty(String name) {
    return '$name에 노래가 없습니다';
  }

  @override
  String toastStationOpenFailed(String name) {
    return '$name을(를) 열 수 없습니다';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return '\"$name\"에 추가됨';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return '\"$name\"에 추가할 수 없습니다';
  }

  @override
  String toastPlaylistCreated(String name) {
    return '플레이리스트 \"$name\" 생성됨';
  }

  @override
  String get toastCreatePlaylistFailed => '플레이리스트를 만들 수 없습니다';

  @override
  String get toastRemovedFromPlaylist => '플레이리스트에서 삭제됨';

  @override
  String get toastRemoveFromPlaylistFailed => '플레이리스트에서 삭제할 수 없습니다';

  @override
  String get toastNoSimilarFound => '비슷한 곡을 찾지 못했습니다';

  @override
  String toastSimilarQueueName(String title) {
    return '\"$title\"과(와) 비슷한 곡';
  }

  @override
  String get toastFindSimilarFailed => '비슷한 곡을 찾을 수 없습니다';

  @override
  String toastActionFailed(String title) {
    return '\"$title\" 실패';
  }

  @override
  String get toastDisliked => '앞으로 이런 곡을 덜 추천합니다';

  @override
  String toastDislikeFailed(String name) {
    return '$name에 알릴 수 없습니다';
  }

  @override
  String get toastLikeFailed => '좋아요할 수 없습니다';

  @override
  String get toastUnlikeFailed => '좋아요 취소할 수 없습니다';

  @override
  String get toastSaveAlbumFailed => '앨범을 저장할 수 없습니다';

  @override
  String get toastUnsaveAlbumFailed => '저장을 취소할 수 없습니다';

  @override
  String toastAlbumSaved(String title) {
    return '\"$title\" 저장됨';
  }

  @override
  String get toastAlbumUnsaved => '저장 취소됨';

  @override
  String get toastSavePlaylistFailed => '플레이리스트를 저장할 수 없습니다';

  @override
  String get toastUnsavePlaylistFailed => '저장을 취소할 수 없습니다';

  @override
  String toastPlaylistSaved(String title) {
    return '\"$title\" 저장됨';
  }

  @override
  String get toastPlaylistUnsaved => '저장 취소됨';

  @override
  String pluginErrIdTaken(String id) {
    return 'id $id이(가) 이미 사용 중입니다';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'YesPlayMusic $required 이상이 필요합니다 (현재: $current)';
  }

  @override
  String get pluginErrEmptyLink => '링크를 입력하세요';

  @override
  String get pluginErrInvalidLink => '인식할 수 없는 링크입니다';

  @override
  String pluginErrDownloadNetwork(String error) {
    return '다운로드 실패, 네트워크를 확인하세요: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return 'GitHub 저장소 $slug을(를) 찾을 수 없습니다';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return '$path에 plugin.json이 없습니다';
  }

  @override
  String get pluginErrNoManifestInLink => '이 링크에서 plugin.json을 찾을 수 없습니다';

  @override
  String pluginErrMissingEntry(String file) {
    return '진입 파일 $file이(가) 없습니다';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return '$url을(를) 찾을 수 없습니다';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'GitHub가 요청을 일시 거부했습니다(요청 한도 초과). 나중에 다시 시도하세요';

  @override
  String pluginErrDownloadHttp(int code) {
    return '다운로드 실패: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => '플러그인이 너무 큽니다 (50 MB 초과)';

  @override
  String get pluginErrInvalidZip => '다운로드한 파일이 유효한 .zip이 아닙니다';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json이 유효한 JSON이 아닙니다: $error';
  }

  @override
  String get pluginErrManifestObject => 'plugin.json은 객체여야 합니다';

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\"에는 소문자, 숫자 및 . _ -만 사용할 수 있습니다';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\"은 예약어입니다';

  @override
  String get pluginErrManifestNoName => 'name이 없습니다';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\"은(는) 플러그인 폴더 내의 .js 파일이어야 합니다';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\"은(는) 플러그인 폴더 내의 png, jpg 또는 webp 파일이어야 합니다';
  }

  @override
  String pluginErrStopped(String name) {
    return '$name이(가) 중지되었습니다';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: plugin.json이 없습니다';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name에는 YesPlayMusic $version 이상이 필요합니다';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: 플러그인 프로세스가 예기치 않게 종료되었습니다';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op이(가) 객체를 반환하지 않았습니다';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op이(가) 배열을 반환하지 않았습니다';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name이(가) 잘못된 재생 URL을 반환했습니다';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return '다른 플러그인과 id가 중복됩니다: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return '플러그인이 $seconds초 이상 응답하지 않아 비활성화되었습니다';
  }

  @override
  String get pluginErrOomDisabled => '플러그인 메모리가 부족하여 비활성화되었습니다';

  @override
  String get pluginErrLoadTimeout => '불러오기 시간 초과';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return '$op 시간 초과 ($seconds초)';
  }

  @override
  String get pluginErrClosed => '플러그인이 종료되었습니다';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name에서 $op을(를) 지원하지 않습니다';
  }

  @override
  String sourceErrNotFound(String source) {
    return '소스를 찾을 수 없습니다: $source';
  }

  @override
  String get actionReplace => '교체';

  @override
  String pluginIdConflict(String name, String source) {
    return '「$name」이(가) $source에서 이미 설치되어 있습니다. id는 같지만 출처가 다릅니다. 교체하면 해당 플러그인의 설정, 로그인 상태, 허용한 권한이 삭제됩니다.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return '「$name」이(가) 같은 id로 이미 설치되어 있지만 같은 출처인지 확인할 수 없습니다. 교체하면 해당 플러그인의 설정, 로그인 상태, 허용한 권한이 삭제됩니다.';
  }

  @override
  String get pluginCheckUpdate => '업데이트 확인';

  @override
  String pluginUpToDate(String name) {
    return '「$name」은(는) 최신 버전입니다';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '「$name」을(를) $version(으)로 업데이트할 수 있습니다';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return '업데이트를 확인하지 못했습니다: $error';
  }

  @override
  String get pluginSectionUpdates => '업데이트';

  @override
  String get pluginAutoUpdate => '자동 업데이트';

  @override
  String get pluginAutoUpdateDetail =>
      '새 버전을 백그라운드에서 설치합니다. 새 권한을 요청하는 버전은 직접 확인해야 합니다.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'GitHub에서 설치했거나 plugin.json에 GitHub 저장소가 지정된 플러그인만 지원합니다.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return '「$name」을(를) $version(으)로 업데이트했습니다';
  }

  @override
  String get settingsReplayGain => '음량 평준화';

  @override
  String get settingsReplayGainHint => '곡마다 비슷한 크기로 들리게 합니다';

  @override
  String get gainModeOff => '끔';

  @override
  String get gainModeTrack => '곡별';

  @override
  String get gainModeAlbum => '앨범별';

  @override
  String get gainModeSmart => '스마트';

  @override
  String get gainModeOffInfo => '곡을 원래 음량 그대로 재생합니다.';

  @override
  String get gainModeTrackInfo =>
      '곡마다 비슷한 크기로 맞춥니다. 셔플 재생이나 여러 앨범의 곡이 섞인 플레이리스트에 알맞습니다.';

  @override
  String get gainModeAlbumInfo =>
      '앨범 전체를 함께 조정해 곡 사이의 음량 차이가 그대로 유지됩니다. 앨범을 처음부터 끝까지 들을 때 알맞습니다.';

  @override
  String get gainModeSmartInfo =>
      '앨범을 순서대로 재생할 때는 \'앨범별\', 그 밖에는(셔플, 플레이리스트, 라디오) \'곡별\'을 사용합니다.';

  @override
  String get gainModeNote =>
      '파일에 ReplayGain 태그가 있거나 플러그인이 음량 정보를 제공해야 합니다. 둘 다 없는 곡은 조정하지 않습니다.';

  @override
  String get settingsEqualizer => '이퀄라이저';

  @override
  String get eqPresetFlat => '플랫';

  @override
  String get eqPresetPop => '팝';

  @override
  String get eqPresetRock => '록';

  @override
  String get eqPresetVocal => '보컬';

  @override
  String get eqPresetBassBoost => '저음 강화';

  @override
  String get eqPresetTrebleBoost => '고음 강화';

  @override
  String get eqPresetClassical => '클래식';

  @override
  String get eqPresetJazz => '재즈';

  @override
  String get eqPresetElectronic => '일렉트로닉';

  @override
  String get eqPresetCustom => '사용자 지정';

  @override
  String get sleepTimer => '취침 타이머';

  @override
  String sleepMinutes(int n) {
    return '$n분';
  }

  @override
  String get sleepCustom => '사용자 지정…';

  @override
  String get sleepAfterTrack => '이 곡이 끝나면';

  @override
  String get sleepOff => '타이머 끄기';

  @override
  String sleepLeft(String time) {
    return '$time 남음';
  }

  @override
  String get sleepCustomTitle => '재생 중지까지';

  @override
  String get sleepCustomPlaceholder => '분';

  @override
  String get sleepCustomAction => '시작';

  @override
  String toastSleepIn(int n) {
    return '$n분 후 재생을 멈춥니다';
  }

  @override
  String get toastSleepAfterTrack => '이 곡이 끝나면 재생을 멈춥니다';

  @override
  String get toastSleepOff => '취침 타이머를 껐습니다';

  @override
  String get shortcutEnableGlobal => '전역 단축키 사용';

  @override
  String get shortcutResetDefaults => '기본값 복원';

  @override
  String get shortcutColumnAction => '동작';

  @override
  String get shortcutScopeApp => '앱 내';

  @override
  String get shortcutScopeGlobal => '전역';

  @override
  String get shortcutUnset => '미설정';

  @override
  String get shortcutOpenSearch => '검색 열기';

  @override
  String get shortcutModifiers => '보조 키';

  @override
  String get shortcutMainKey => '기본 키';

  @override
  String get shortcutMoreKeys => '더 많은 키';

  @override
  String get shortcutCommonKeys => '자주 쓰는 키';

  @override
  String get shortcutClear => '지우기';

  @override
  String get shortcutReplace => '교체';

  @override
  String shortcutConflictUsedBy(String action) {
    return '「$action」에서 사용 중';
  }

  @override
  String pluginErrManifestKind(String kind) {
    return '지원하지 않는 플러그인 종류 \"$kind\"';
  }

  @override
  String appearanceErrField(String field) {
    return '외관 플러그인은 $field 필드를 선언할 수 없습니다';
  }

  @override
  String get appearanceErrPermissions => '외관 플러그인은 권한을 요청할 수 없습니다';

  @override
  String appearanceErrManifestPath(String file) {
    return 'appearance \"$file\"은(는) 플러그인 폴더 안의 .json 파일이어야 합니다';
  }

  @override
  String appearanceErrFile(String file) {
    return '외관 패키지에 허용되지 않거나 누락된 파일이 있습니다: $file';
  }

  @override
  String appearanceErrSymlink(String file) {
    return '외관 패키지에는 심볼릭 링크를 포함할 수 없습니다: $file';
  }

  @override
  String get appearanceErrTooLarge => '외관 패키지가 크기, 파일 수 또는 깊이 제한을 초과했습니다';

  @override
  String appearanceErrSvg(String file) {
    return 'SVG $file에 허용되지 않은 요소(스크립트, 엔티티 또는 외부 링크)가 포함되어 있습니다';
  }

  @override
  String appearanceErrFont(String file) {
    return '글꼴 $file이(가) 잘못되었거나 제한을 초과했습니다';
  }

  @override
  String appearanceErrImage(String file) {
    return '이미지 $file이(가) 잘못되었거나 4096×4096을 초과합니다';
  }

  @override
  String appearanceErrSurface(String surface, String reason) {
    return '레이아웃 템플릿 $surface이(가) 잘못되었습니다: $reason';
  }

  @override
  String appearanceErrJson(String file, String error) {
    return '$file은(는) 유효한 JSON이 아닙니다: $error';
  }

  @override
  String get appearanceKind => '외관';

  @override
  String get appearanceCodeKind => '코드 플러그인';

  @override
  String get appearanceNoCodeNoNetwork => '외관 전용 · 코드 없음 · 네트워크 없음';

  @override
  String get appearanceNoCodeDetail =>
      '색상, 글꼴, 아이콘 및 레이아웃만 변경합니다. 코드를 실행하거나 네트워크에 접속하거나 데이터를 읽지 않습니다.';

  @override
  String appearanceKindChangeWarning(String from, String to) {
    return '주의: 이 업데이트는 플러그인 유형을 \"$from\"에서 \"$to\"(으)로 변경합니다. 신뢰할 수 있는 출처인지 확인하세요.';
  }

  @override
  String appearanceFontsWarning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '번들 글꼴 $count개가 포함되어 있으며, 이 외관을 활성화할 때만 시스템에서 로드됩니다.',
    );
    return '$_temp0';
  }

  @override
  String appearanceSummaryVariants(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '테마 $count종',
    );
    return '$_temp0';
  }

  @override
  String appearanceSummaryFonts(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '글꼴 $count개',
    );
    return '$_temp0';
  }

  @override
  String appearanceSummaryIcons(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '아이콘 $count개',
    );
    return '$_temp0';
  }

  @override
  String appearanceSummaryImages(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '이미지 $count개',
    );
    return '$_temp0';
  }

  @override
  String appearanceSummarySurfaces(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '레이아웃 $count개',
    );
    return '$_temp0';
  }

  @override
  String get appearanceSectionTitle => '테마 목록';

  @override
  String get appearanceInstall => '외관 설치';

  @override
  String get appearanceDefault => '기본값';

  @override
  String get appearanceVariant => '변형';

  @override
  String get appearanceFollowSystem => '시스템 설정 따르기';

  @override
  String get appearanceManage => '적용';

  @override
  String get appearanceInUse => '사용 중';

  @override
  String get appearanceNoCustomHint =>
      '외관 패키지를 설치하여 색상, 글꼴, 아이콘 및 레이아웃을 맞춤 설정하세요.';

  @override
  String get appearanceSafeModeBanner => '안전 모드: 이번 세션에서는 사용자 지정 외관이 비활성화됩니다.';

  @override
  String get appearanceKeepTitle => '이 외관을 유지할까요?';

  @override
  String appearanceKeepMessage(int seconds) {
    return '$seconds초 후 이 테마가 유지됩니다. 되돌리려면 되돌리기를 누르세요.';
  }

  @override
  String get appearanceKeepAction => '유지';

  @override
  String get appearanceRevertAction => '되돌리기';

  @override
  String get appearanceRevertedToast => '이전 외관으로 되돌렸습니다';

  @override
  String get appearanceDisabledFallbackToast => '반복된 레이아웃 오류로 사용자 지정 외관이 꺼졌습니다';

  @override
  String appearanceSurfaceFallback(String surfaces) {
    return '기본 UI로 폴백됨: $surfaces';
  }

  @override
  String get settingsShowSidebarLogo => '사이드바에 로고 표시';

  @override
  String get pluginFilterAll => '전체';

  @override
  String get pluginFilterMusicProvider => '음악 소스';

  @override
  String get pluginFilterAppearance => '테마';

  @override
  String get pluginFilterIntegration => '확장 도구';

  @override
  String get pluginFilterActive => '활성';

  @override
  String get pluginFilterDisabled => '비활성화됨';

  @override
  String get pluginFilterFailed => '오류';

  @override
  String get pluginFilterEmpty => '이 필터와 일치하는 플러그인이 없습니다.';

  @override
  String get pluginFindMoreGithub => 'GitHub에서 더 찾기';

  @override
  String get settingsWebUi => 'WebUI';

  @override
  String get webUiEnable => 'WebUI 서버 활성화';

  @override
  String get webUiEnableHint => '브라우저에서 플레이어를 열어 직접 재생하거나 데스크톱 재생을 원격 제어합니다';

  @override
  String webUiRunning(String url) {
    return '실행 중 · $url';
  }

  @override
  String get webUiStopped => '중지됨';

  @override
  String webUiClients(int count) {
    return '$count개 연결됨';
  }

  @override
  String get webUiOpenBrowser => '브라우저에서 열기';

  @override
  String get webUiCopyUrl => 'URL 복사';

  @override
  String get webUiListenPort => '수신 포트';

  @override
  String get webUiPortHint => '기본값 27232 (1024–65535)';

  @override
  String get webUiAllowLan => 'LAN 접속 허용';

  @override
  String get webUiAllowLanHint =>
      '0.0.0.0에 바인딩하여 같은 Wi-Fi의 기기가 토큰으로 접속할 수 있게 합니다';

  @override
  String get webUiToken => '접속 토큰';

  @override
  String get webUiTokenHint => 'LAN 기기 인증에 필요하며 QR 코드에 자동으로 포함됩니다';

  @override
  String get webUiRegenerate => '재생성';

  @override
  String get webUiLanAccess => 'LAN 접속 및 QR 코드';

  @override
  String get webUiLanDisabledHint =>
      'LAN 접속 허용을 켜면 같은 네트워크의 휴대폰/태블릿용 QR 코드가 생성됩니다';

  @override
  String get webUiBundleMissing =>
      'WebUI 번들을 찾을 수 없습니다. flutter build web -t lib/main_web.dart를 실행하세요';

  @override
  String get webUiOutputBrowser => '브라우저에서 재생 중 (클릭하여 데스크톱 제어로 전환)';

  @override
  String get webUiOutputDesktop => '데스크톱 제어 중 (클릭하여 브라우저 재생으로 전환)';
}
