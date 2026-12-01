// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Vietnamese (`vi`).
class AppLocalizationsVi extends AppLocalizations {
  AppLocalizationsVi([String locale = 'vi']) : super(locale);

  @override
  String get navHome => 'Trang chủ';

  @override
  String get navDiscover => 'Khám phá';

  @override
  String get navLibrary => 'Thư viện';

  @override
  String get navSearch => 'Tìm kiếm';

  @override
  String get navSearchPage => 'Tìm kiếm';

  @override
  String get navSettings => 'Cài đặt';

  @override
  String get navProfile => 'Hồ sơ';

  @override
  String get actionPlay => 'Phát';

  @override
  String get actionPause => 'Tạm dừng';

  @override
  String get actionPlayAll => 'Phát tất cả';

  @override
  String get actionShuffle => 'Phát ngẫu nhiên';

  @override
  String get actionNext => 'Bài tiếp';

  @override
  String get actionPrev => 'Bài trước';

  @override
  String get actionLike => 'Thích';

  @override
  String get actionUnlike => 'Bỏ thích';

  @override
  String get actionSaveAlbum => 'Lưu album';

  @override
  String get actionSavePlaylist => 'Lưu danh sách phát';

  @override
  String get actionUnsave => 'Xóa khỏi thư viện';

  @override
  String get actionFollow => 'Theo dõi';

  @override
  String get actionFollowing => 'Đang theo dõi';

  @override
  String get actionUnfollow => 'Bỏ theo dõi';

  @override
  String get actionMore => 'Thêm';

  @override
  String get actionBack => 'Quay lại';

  @override
  String get actionClose => 'Đóng';

  @override
  String get windowMinimize => 'Thu nhỏ';

  @override
  String get windowMaximize => 'Phóng to';

  @override
  String get windowRestore => 'Khôi phục kích thước';

  @override
  String get actionCancel => 'Hủy';

  @override
  String get actionConfirm => 'OK';

  @override
  String get actionClear => 'Xóa';

  @override
  String get actionClearShort => 'Xóa';

  @override
  String get actionRetry => 'Thử lại';

  @override
  String get actionOpen => 'Mở';

  @override
  String get actionSave => 'Lưu';

  @override
  String get actionSaving => 'Đang lưu…';

  @override
  String get actionDone => 'Xong';

  @override
  String get actionApply => 'Áp dụng';

  @override
  String get actionCopy => 'Sao chép';

  @override
  String get actionReset => 'Đặt lại';

  @override
  String get actionAdd => 'Thêm';

  @override
  String get actionSelect => 'Chọn';

  @override
  String get actionAll => 'Tất cả';

  @override
  String get actionCollapse => 'Thu gọn';

  @override
  String get actionExpandAllCategories => 'Tất cả danh mục';

  @override
  String get actionPrevPage => 'Trang trước';

  @override
  String get actionNextPage => 'Trang sau';

  @override
  String get actionViewFullText => 'Xem thêm';

  @override
  String get actionShow => 'Hiện';

  @override
  String get actionHide => 'Ẩn';

  @override
  String get actionReload => 'Tải lại';

  @override
  String get actionInstall => 'Cài đặt';

  @override
  String get actionUpdate => 'Cập nhật';

  @override
  String get actionUninstall => 'Gỡ cài đặt';

  @override
  String get actionEnable => 'Bật';

  @override
  String get actionSignIn => 'Đăng nhập';

  @override
  String get actionSignOut => 'Đăng xuất';

  @override
  String get actionManageSources => 'Quản lý nguồn nhạc';

  @override
  String get actionManagePlugins => 'Quản lý plugin';

  @override
  String get actionGoSearch => 'Đi tới Tìm kiếm';

  @override
  String get actionLoadMore => 'Tải thêm';

  @override
  String get stateLoading => 'Đang tải…';

  @override
  String get stateLoadingShort => 'Đang tải…';

  @override
  String get stateLoadFailed => 'Tải thất bại';

  @override
  String get stateCouldNotLoad => 'Không thể tải';

  @override
  String get stateSigningIn => 'Đang đăng nhập…';

  @override
  String get stateSigningInShort => 'Đăng nhập…';

  @override
  String get stateSignedIn => 'Đã đăng nhập';

  @override
  String get stateNotSignedIn => 'Chưa đăng nhập';

  @override
  String get stateNone => 'Không có';

  @override
  String get statePleaseSelect => 'Chọn';

  @override
  String get stateCopied => 'Đã sao chép';

  @override
  String get stateSaved => 'Đã lưu';

  @override
  String stateSaveFailed(String error) {
    return 'Lưu thất bại: $error';
  }

  @override
  String get miniShuffleOn => 'Phát ngẫu nhiên: Bật';

  @override
  String get miniRepeatOn => 'Lặp lại tất cả';

  @override
  String get miniRepeatOne => 'Lặp lại một bài';

  @override
  String get miniRepeatOff => 'Không lặp lại';

  @override
  String get miniQueue => 'Danh sách chờ';

  @override
  String get miniOpenNowPlaying => 'Mở Đang phát';

  @override
  String get miniMute => 'Tắt tiếng';

  @override
  String get npTitle => 'Đang phát';

  @override
  String get npComments => 'Bình luận';

  @override
  String get npSimilar => 'Tương tự';

  @override
  String npSimilarTo(String title) {
    return 'Tương tự $title';
  }

  @override
  String get npNoSimilar => 'Không tìm thấy bài hát tương tự';

  @override
  String get npUpNext => 'Tiếp theo';

  @override
  String get npQueueEmpty => 'Không còn bài hát nào trong hàng đợi';

  @override
  String get npFromPrefix => 'Từ ';

  @override
  String get npViewAlbum => 'Xem album';

  @override
  String get npViewArtist => 'Xem nghệ sĩ';

  @override
  String get menuPlayNext => 'Phát tiếp theo';

  @override
  String get menuAddedNext => 'Sẽ phát tiếp theo';

  @override
  String get menuAddToQueue => 'Thêm vào danh sách chờ';

  @override
  String get menuAddedToQueue => 'Đã thêm vào danh sách chờ';

  @override
  String get menuAddToPlaylist => 'Thêm vào danh sách phát';

  @override
  String get menuCreatePlaylist => 'Danh sách phát mới';

  @override
  String get menuPlaylistNamePlaceholder => 'Tên danh sách phát';

  @override
  String get menuCreateAndAdd => 'Tạo và thêm';

  @override
  String get menuPlaySimilar => 'Phát nhạc tương tự';

  @override
  String get menuDislike => 'Không thích';

  @override
  String get menuRemoveFromPlaylist => 'Xóa khỏi danh sách phát';

  @override
  String get menuRenamePlaylist => 'Đổi tên danh sách phát';

  @override
  String get menuDeletePlaylist => 'Xóa danh sách phát';

  @override
  String get shortcutGroupPlayback => 'Phát nhạc';

  @override
  String get shortcutGroupUi => 'Giao diện';

  @override
  String get shortcutGroupMediaKeys => 'Phím đa phương tiện';

  @override
  String get shortcutPlayPause => 'Phát / Tạm dừng';

  @override
  String get shortcutSpaceKey => 'Phím cách';

  @override
  String get shortcutSeekForward => 'Tua tới 5 giây';

  @override
  String get shortcutSeekBackward => 'Tua lùi 5 giây';

  @override
  String get shortcutVolumeUp => 'Tăng âm lượng';

  @override
  String get shortcutVolumeDown => 'Giảm âm lượng';

  @override
  String get shortcutMute => 'Tắt tiếng';

  @override
  String get shortcutRepeat => 'Chế độ lặp lại';

  @override
  String get shortcutLikeCurrent => 'Thích / Bỏ thích bài hiện tại';

  @override
  String get shortcutDismissOverlay => 'Đóng Đang phát / Hộp thoại';

  @override
  String get shortcutBack => 'Quay lại';

  @override
  String get shortcutForward => 'Tiến tới';

  @override
  String get shortcutSwitchTab => 'Chuyển tab thanh bên';

  @override
  String get shortcutKeyRangeTo => 'đến';

  @override
  String get shortcutMediaKeysLabel =>
      'Phím đa phương tiện bàn phím và nút tai nghe';

  @override
  String get shortcutTypingHintMac =>
      'Khi đang nhập văn bản, chỉ ⌘F và Esc có hiệu lực';

  @override
  String get shortcutTypingHintOther =>
      'Khi đang nhập văn bản, chỉ Ctrl+F và Esc có hiệu lực';

  @override
  String get menuBarSettings => 'Cài đặt…';

  @override
  String get menuBarView => 'Hiển thị';

  @override
  String get menuBarWindow => 'Cửa sổ';

  @override
  String get swatchLilac => 'Tử đinh hương';

  @override
  String get swatchSky => 'Xanh trời';

  @override
  String get swatchMint => 'Bạc hà';

  @override
  String get swatchSun => 'Ánh nắng';

  @override
  String get swatchRose => 'Hoa hồng';

  @override
  String get swatchFlame => 'Ngọn lửa';

  @override
  String get settingsGeneral => 'Chung';

  @override
  String get settingsShortcuts => 'Phím tắt';

  @override
  String get settingsPlugins => 'Plugin';

  @override
  String get settingsAbout => 'Giới thiệu';

  @override
  String get settingsAppearance => 'Giao diện';

  @override
  String get settingsLyrics => 'Lời bài hát';

  @override
  String get settingsPlayback => 'Phát nhạc';

  @override
  String get settingsStorage => 'Lưu trữ';

  @override
  String get settingsAccentColor => 'Màu chủ đạo';

  @override
  String get settingsLanguage => 'Ngôn ngữ';

  @override
  String get settingsLibraryDefaultPage => 'Trang mặc định của Thư viện';

  @override
  String get langSystem => 'Theo hệ thống';

  @override
  String get settingsMiniLyric =>
      'Luôn hiện lời bài hát trên trình phát thu gọn';

  @override
  String get settingsKeepRunning => 'Tiếp tục chạy nền khi đóng cửa sổ';

  @override
  String get settingsTrackChangeNotification => 'Thông báo khi chuyển bài';

  @override
  String get trayShowWindow => 'Hiện cửa sổ';

  @override
  String get trayQuit => 'Thoát';

  @override
  String get settingsDynamicIsland => 'Dynamic Island';

  @override
  String get settingsDynamicIslandHint =>
      'Hiển thị bài đang phát quanh phần tai thỏ trên cùng; di chuột vào để mở điều khiển';

  @override
  String get settingsDockArt =>
      'Dùng ảnh bìa album làm biểu tượng Dock khi phát';

  @override
  String aboutDownloadVersion(String version) {
    return 'Tải $version';
  }

  @override
  String get aboutChecking => 'Đang kiểm tra…';

  @override
  String get aboutCheckUpdate => 'Kiểm tra cập nhật';

  @override
  String get aboutAutoCheck => 'Tự động kiểm tra cập nhật';

  @override
  String get aboutAnalytics => 'Gửi thống kê sử dụng ẩn danh';

  @override
  String get aboutSourceAndFeedback => 'Mã nguồn & Phản hồi';

  @override
  String aboutVersion(String version) {
    return 'Phiên bản $version';
  }

  @override
  String get aboutLogs => 'Tệp nhật ký';

  @override
  String get aboutLogsHint => 'Đính kèm khi báo lỗi';

  @override
  String get aboutOpenFolder => 'Mở thư mục';

  @override
  String get aboutOpen => 'Mở';

  @override
  String updaterNewVersion(String version) {
    return 'Đã có phiên bản mới $version';
  }

  @override
  String get updaterUpToDate => 'Bạn đang dùng phiên bản mới nhất';

  @override
  String get updaterCheckFailed => 'Kiểm tra cập nhật thất bại';

  @override
  String storageClearTitle(String size) {
    return 'Xóa $size bộ nhớ đệm?';
  }

  @override
  String get storageClearMessage =>
      'Bộ nhớ đệm API, âm thanh và hình ảnh sẽ bị xóa\nvà được tải lại khi cần.';

  @override
  String storageCleared(String size) {
    return 'Đã xóa $size bộ nhớ đệm';
  }

  @override
  String storageLimit(String size) {
    return '/ giới hạn $size';
  }

  @override
  String storageApi(String size) {
    return 'API $size';
  }

  @override
  String storageAudio(String size) {
    return 'Âm thanh $size';
  }

  @override
  String storageImage(String size) {
    return 'Hình ảnh $size';
  }

  @override
  String get storageClearing => 'Đang xóa…';

  @override
  String get storageClearCache => 'Xóa bộ nhớ đệm';

  @override
  String get storageCacheLimit => 'Giới hạn bộ nhớ đệm';

  @override
  String get storageUnlimited => 'Không giới hạn';

  @override
  String get storageCategoryImages => 'Bộ nhớ đệm hình ảnh';

  @override
  String get storageCategoryAudio => 'Bộ nhớ đệm âm thanh';

  @override
  String get storageCategoryApi => 'Bộ nhớ đệm API';

  @override
  String get storageCategoryCoverColors => 'Bộ nhớ đệm màu bìa';

  @override
  String get storageCacheFolder => 'Thư mục bộ nhớ đệm';

  @override
  String get storageChangeFolder => 'Thay đổi';

  @override
  String get storageFolderChanged => 'Đã cập nhật thư mục bộ nhớ đệm';

  @override
  String get sourceMusicSource => 'Nguồn nhạc';

  @override
  String get sourceLocal => 'Nhạc trên máy';

  @override
  String get sourceLocalDesc => 'Phát tệp âm thanh lưu trên máy tính của bạn';

  @override
  String get sourceBuiltIn => 'Tích hợp sẵn';

  @override
  String get sourceInUse => 'Đang dùng';

  @override
  String get sourceScanning => 'Đang quét…';

  @override
  String get sourceNoFolders => 'Chưa thêm thư mục nào';

  @override
  String sourceFolderAlbums(int folders, int albums) {
    return '$folders thư mục, $albums album';
  }

  @override
  String get sourceAddFolderEllipsis => 'Thêm thư mục nhạc…';

  @override
  String get sourceAddFolder => 'Thêm thư mục';

  @override
  String get sourceAddMusicFolder => 'Thêm thư mục nhạc';

  @override
  String get sourceRescan => 'Quét lại';

  @override
  String get sourceMusicFolders => 'Thư mục nhạc';

  @override
  String get sourceNoFoldersAdded => 'Chưa thêm thư mục nhạc nào';

  @override
  String get sourceOpenInFileManager => 'Mở trong trình quản lý tệp';

  @override
  String get sourceShowInFileManager => 'Hiện trong trình quản lý tệp';

  @override
  String get sourceStopScanningFolder => 'Ngừng quét thư mục này';

  @override
  String sourceSwitchedTo(String name) {
    return 'Đã chuyển sang \"$name\"';
  }

  @override
  String get sourceFolderAlreadyScanned =>
      'Thư mục này đã nằm trong danh sách quét';

  @override
  String get sourceNoMusicFound => 'Không tìm thấy nhạc';

  @override
  String sourceScanningCount(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return 'Đang quét… Đã đọc $countString bài';
  }

  @override
  String sourceFoldersUnreadable(int count) {
    final intl.NumberFormat countNumberFormat =
        intl.NumberFormat.decimalPattern(localeName);
    final String countString = countNumberFormat.format(count);

    return 'Không thể đọc $countString thư mục, đã bỏ qua';
  }

  @override
  String get sourceFolderUnreadable => 'Không thể đọc, đã bỏ qua';

  @override
  String get sourceCancelScan => 'Hủy quét';

  @override
  String get sourceNotFound => 'Không tìm thấy nguồn nhạc này';

  @override
  String pluginsLoadedToast(int count) {
    return 'Đã tải $count plugin';
  }

  @override
  String get pluginFind => 'Tìm plugin';

  @override
  String get pluginInstallTitle => 'Cài đặt plugin';

  @override
  String get pluginTabInstalled => 'Đã cài';

  @override
  String get pluginTabOfficial => 'Chính thức';

  @override
  String get pluginOpenDir => 'Mở thư mục plugin';

  @override
  String get pluginThirdPartyHint =>
      'Plugin bên thứ ba do tác giả tương ứng duy trì';

  @override
  String get pluginDevDocs => 'Tài liệu phát triển plugin ›';

  @override
  String get pluginComingSoon => 'Sắp ra mắt';

  @override
  String get pluginInstallFromLink => 'Cài đặt từ liên kết';

  @override
  String get pluginInstallFromLinkHint =>
      'Kho lưu trữ GitHub, Release hoặc .zip';

  @override
  String pluginUninstallTitle(String name) {
    return 'Gỡ cài đặt \"$name\"?';
  }

  @override
  String get pluginUninstallMessage =>
      'Cài đặt và trạng thái đăng nhập của plugin cũng sẽ bị xóa';

  @override
  String pluginUninstalled(String name) {
    return 'Đã gỡ cài đặt \"$name\"';
  }

  @override
  String pluginUpdateAvailable(String version) {
    return 'Có bản cập nhật: $version';
  }

  @override
  String pluginNeedSetting(String field) {
    return 'Cần nhập $field';
  }

  @override
  String pluginSignedInAs(String name) {
    return 'Đã đăng nhập với tên $name';
  }

  @override
  String pluginDisabledToast(String name) {
    return 'Đã tắt \"$name\"';
  }

  @override
  String pluginEnabledToast(String name) {
    return 'Đã bật \"$name\"';
  }

  @override
  String get pluginHasUpdate => 'Có bản cập nhật';

  @override
  String get pluginSignInAccount => 'Đăng nhập';

  @override
  String get pluginSettingsEllipsis => 'Cài đặt plugin…';

  @override
  String get pluginDisable => 'Tắt plugin';

  @override
  String get pluginReload => 'Tải lại plugin';

  @override
  String get pluginUninstallEllipsis => 'Gỡ cài đặt plugin…';

  @override
  String get pluginDeleteEllipsis => 'Xóa plugin…';

  @override
  String get pluginDisabledBadge => 'Đã tắt';

  @override
  String get pluginNotLoadedBadge => 'Chưa tải';

  @override
  String get pluginNotLoadedStatus => 'Không tải được plugin';

  @override
  String get pluginEmptyTitle => 'Chưa cài plugin nào';

  @override
  String get pluginEmptyHint => 'Hỗ trợ liên kết GitHub';

  @override
  String get pluginSettingsTitle => 'Cài đặt plugin';

  @override
  String get pluginTestConnection => 'Kiểm tra kết nối';

  @override
  String get pluginTesting => 'Đang kiểm tra…';

  @override
  String get pluginTestOk => 'Đã kết nối';

  @override
  String get pluginSectionAccount => 'Tài khoản';

  @override
  String get pluginSectionCapabilities => 'Tính năng';

  @override
  String get pluginSectionPermissions => 'Quyền hạn';

  @override
  String get pluginDisabledHint => 'Plugin đang tắt. Hãy bật để sử dụng';

  @override
  String get pluginUninstallBtn => 'Gỡ cài đặt plugin';

  @override
  String get pluginSignInSyncHint =>
      'Đăng nhập để đồng bộ yêu thích và danh sách phát';

  @override
  String get pluginGetIt => 'Nhận ›';

  @override
  String pluginUpdatedToast(String name) {
    return 'Đã cập nhật \"$name\"';
  }

  @override
  String pluginInstalledToast(String name) {
    return 'Đã cài đặt \"$name\"';
  }

  @override
  String pluginInstallFailed(String error) {
    return 'Cài đặt thất bại: $error';
  }

  @override
  String get pluginInstallPrompt =>
      'Dán địa chỉ kho lưu trữ GitHub\nhoặc liên kết tải plugin';

  @override
  String get pluginInstallPlaceholder => 'github.com/tac-gia/kho-luu-tru';

  @override
  String get pluginInstallSupportHint =>
      'Hỗ trợ kho GitHub, Release, plugin.json và liên kết .zip';

  @override
  String get pluginReading => 'Đang đọc…';

  @override
  String get pluginNextStep => 'Tiếp theo';

  @override
  String get pluginInstallFromLocal => 'Cài từ thư mục cục bộ…';

  @override
  String pluginPublishedAgo(String ago) {
    return ', phát hành $ago';
  }

  @override
  String get pluginLocalFolder => 'Thư mục cục bộ';

  @override
  String get pluginLatestCode => 'Mã nguồn mới nhất';

  @override
  String pluginInstalledVersion(String version) {
    return 'Đã cài $version';
  }

  @override
  String get pluginPermissionsNeeded => 'Quyền cần thiết';

  @override
  String get pluginPermNoNetwork => 'Không truy cập mạng';

  @override
  String get pluginPermNoNetworkDetail =>
      'Không kết nối tới bất kỳ trang web nào';

  @override
  String get pluginPermAnyWebsite => 'Bất kỳ trang web nào';

  @override
  String get pluginPermAnyWebsiteDetail =>
      'Có thể kết nối tới bất kỳ trang web nào';

  @override
  String get pluginPermAnyWebsiteFull => 'Có thể truy cập bất kỳ trang web nào';

  @override
  String get pluginPermNetwork => 'Truy cập mạng';

  @override
  String get pluginPermPlayerState => 'Đọc trạng thái phát';

  @override
  String get pluginPermPlayerStateDetail =>
      'Có thể xem bài hiện tại, trạng thái phát/tạm dừng và tiến độ';

  @override
  String get pluginPermPlayerLyrics => 'Đọc lời bài hát hiện tại';

  @override
  String get pluginPermPlayerLyricsDetail =>
      'Có thể xem lời và bản dịch của bài hiện tại';

  @override
  String get pluginPermSignInDetail =>
      'Mở trang đăng nhập và đọc cookie sau khi đăng nhập';

  @override
  String get pluginPermProcess => 'Chạy chương trình cục bộ';

  @override
  String get pluginPermProcessBadge => 'Cần cấp phép riêng';

  @override
  String pluginPermProcessDetail(String programs) {
    return '$programs. Mặc định tắt; có thể bật trong cài đặt plugin';
  }

  @override
  String get pluginPermIpc => 'Kết nối ứng dụng cục bộ';

  @override
  String pluginPermIpcDetail(String names) {
    return 'Giao tiếp với ứng dụng khác trên máy này: $names';
  }

  @override
  String get pluginPermStorage => 'Lưu trữ cục bộ';

  @override
  String get pluginPermStorageDetail =>
      'Lưu cài đặt, trạng thái đăng nhập và bộ nhớ đệm';

  @override
  String get pluginCapabilitiesProvided => 'Tính năng cung cấp';

  @override
  String get pluginNavIconHint =>
      'Mục có biểu tượng sẽ được thêm vào thanh bên';

  @override
  String get pluginTrustHint => 'Chỉ cài đặt plugin từ nguồn bạn tin cậy';

  @override
  String get pluginInstalling => 'Đang cài đặt…';

  @override
  String get pluginYourServer => 'máy chủ bạn đã cấu hình';

  @override
  String pluginCanAccessHosts(String hosts) {
    return 'Truy cập $hosts';
  }

  @override
  String pluginCanAccessHostsMore(String hosts, int count) {
    return 'Truy cập $hosts và tổng cộng $count địa chỉ';
  }

  @override
  String get pluginOnlyYourServer =>
      'Chỉ truy cập máy chủ đã cấu hình trong cài đặt';

  @override
  String pluginAndYourServer(String hosts) {
    return '$hosts và máy chủ đã cấu hình trong cài đặt';
  }

  @override
  String get pluginAnyProgram => 'Bất kỳ chương trình cục bộ nào';

  @override
  String get officialJellyfinDesc => 'Kết nối tới máy chủ Jellyfin';

  @override
  String get officialPlexDesc => 'Kết nối tới Plex Media Server';

  @override
  String get officialSubsonicDesc =>
      'Kết nối tới Navidrome và các máy chủ Subsonic khác';

  @override
  String get officialEmbyDesc => 'Kết nối tới máy chủ Emby';

  @override
  String get officialLastfmDesc => 'Ghi nhận lịch sử nghe nhạc lên Last.fm';

  @override
  String get officialListenbrainzDesc =>
      'Scrobble lên ListenBrainz hoặc máy chủ tự lưu trữ';

  @override
  String get officialDiscordDesc => 'Hiển thị bài bạn đang nghe trên Discord';

  @override
  String get officialWebdavDesc =>
      'Phát nhạc từ máy chủ WebDAV như NAS, Nextcloud hoặc OpenList';

  @override
  String get capSuggest => 'Gợi ý tìm kiếm';

  @override
  String get capLyrics => 'Lời bài hát';

  @override
  String get capPlaylist => 'Danh sách phát';

  @override
  String get capEditPlaylist => 'Sửa danh sách phát';

  @override
  String get capFavorites => 'Yêu thích';

  @override
  String get capAlbum => 'Album';

  @override
  String get capArtist => 'Nghệ sĩ';

  @override
  String get capRadio => 'Radio';

  @override
  String get capSimilar => 'Tương tự';

  @override
  String get capHistory => 'Lịch sử';

  @override
  String get capScrobble => 'Scrobbling';

  @override
  String get capPlaybackStatus => 'Trạng thái phát';

  @override
  String get capDislike => 'Không thích';

  @override
  String get capTrackMenu => 'Menu bài hát';

  @override
  String get mcpPortRangeError =>
      'Số cổng phải nằm trong khoảng 1024 đến 65535';

  @override
  String mcpPortUpdated(int port) {
    return 'Đã cập nhật cổng thành $port';
  }

  @override
  String mcpCopiedLabel(String label) {
    return 'Đã sao chép $label';
  }

  @override
  String mcpRunning(String url) {
    return 'Đang chạy · $url';
  }

  @override
  String get mcpStopped => 'Đã dừng';

  @override
  String get mcpEnableLocal => 'Bật máy chủ MCP cục bộ';

  @override
  String get mcpEnableHint =>
      'Chỉ lắng nghe trên 127.0.0.1 để các ứng dụng AI bên ngoài điều khiển phát nhạc và tìm kiếm';

  @override
  String mcpSessions(int count) {
    return '$count phiên';
  }

  @override
  String get mcpListenPort => 'Cổng lắng nghe';

  @override
  String get mcpPortHint => 'Mặc định 18888 (Streamable HTTP)';

  @override
  String get mcpLazyMode => 'Chế độ tải lười MCP';

  @override
  String mcpLazyHintOn(int core, int lazy) {
    return 'Ban đầu chỉ hiển thị $core công cụ cốt lõi + $lazy công cụ mở rộng theo nhu cầu';
  }

  @override
  String mcpLazyHintOff(int total) {
    return 'Hiển thị toàn bộ $total công cụ mà nguồn nhạc hiện tại hỗ trợ';
  }

  @override
  String get mcpReadOnly => 'Chế độ an toàn chỉ đọc';

  @override
  String get mcpReadOnlyHint =>
      'Chặn các thao tác ghi như sửa danh sách phát, bình luận và thích';

  @override
  String get mcpAuthSection => 'Xác thực';

  @override
  String get mcpRequireToken => 'Yêu cầu Bearer Token';

  @override
  String get mcpRequireTokenHint =>
      'Máy khách phải gửi tiêu đề Authorization: Bearer <token>';

  @override
  String get mcpHttpConfigTitle => 'Cấu hình máy khách (Streamable HTTP)';

  @override
  String get mcpHttpConfigDesc =>
      'Dành cho các ứng dụng HTTP MCP như Antigravity, Cursor và Claude:';

  @override
  String get mcpCopyHttpConfig => 'Sao chép cấu hình HTTP';

  @override
  String get mcpHttpConfigLabel => 'Cấu hình Streamable HTTP';

  @override
  String get mcpStdioConfigTitle =>
      'Cấu hình cầu nối Stdio (Tự động đánh thức)';

  @override
  String get mcpStdioConfigDesc =>
      'Dành cho máy khách chỉ hỗ trợ stdio; tự động khởi chạy nền nếu ứng dụng chưa mở:';

  @override
  String get mcpCopyStdioConfig => 'Sao chép cấu hình Stdio';

  @override
  String get mcpStdioConfigLabel => 'Cấu hình cầu nối Stdio';

  @override
  String mcpPortStartFailed(int port, String error) {
    return 'Không thể khởi động trên cổng $port: $error';
  }

  @override
  String get tabSongs => 'Bài hát';

  @override
  String get tabAlbums => 'Album';

  @override
  String get tabPlaylists => 'Danh sách phát';

  @override
  String get tabArtists => 'Nghệ sĩ';

  @override
  String get tabArtistSearch => 'Nghệ sĩ';

  @override
  String get sortTitleAZ => 'Tiêu đề A-Z';

  @override
  String get sortTitleZA => 'Tiêu đề Z-A';

  @override
  String get sortReleaseDate => 'Ngày phát hành';

  @override
  String get sortDefault => 'Mặc định';

  @override
  String get sortAddedTime => 'Ngày thêm';

  @override
  String get sortArtistAZ => 'Nghệ sĩ A-Z';

  @override
  String get sortArtistZA => 'Nghệ sĩ Z-A';

  @override
  String get sortAlbumAZ => 'Album A-Z';

  @override
  String get sortAlbumZA => 'Album Z-A';

  @override
  String get libraryEmptyTitle => 'Thư viện của bạn đang trống';

  @override
  String get libraryAddSource => 'Thêm nguồn nhạc';

  @override
  String get libraryNoAlbums => 'Chưa có album nào';

  @override
  String get libraryNoSongs => 'Chưa có bài hát nào';

  @override
  String get libraryNoPlaylists => 'Chưa có danh sách phát nào';

  @override
  String get libraryNoArtists => 'Chưa có nghệ sĩ nào';

  @override
  String get libraryEarlier => 'Trước đó';

  @override
  String get libraryCreatedByMe => 'Do tôi tạo';

  @override
  String get libraryCollected => 'Đã lưu';

  @override
  String countTracks(int count) {
    return '$count bài';
  }

  @override
  String countSongs(int count) {
    return '$count bài hát';
  }

  @override
  String countAlbums(int count) {
    return '$count album';
  }

  @override
  String countPlays(String count) {
    return '$count lượt nghe';
  }

  @override
  String countComments(String count) {
    return '$count bình luận';
  }

  @override
  String durationHours(int count) {
    return '$count giờ';
  }

  @override
  String durationMinutes(int count) {
    return '$count phút';
  }

  @override
  String albumTracksDuration(int tracks, int minutes) {
    return '$tracks bài · $minutes phút';
  }

  @override
  String get albumNotFound => 'Không tìm thấy album này';

  @override
  String get albumKindAlbum => 'Album';

  @override
  String get albumKindSingle => 'Đĩa đơn';

  @override
  String get albumKindCompilation => 'Tuyển tập';

  @override
  String get albumTracksTitle => 'Danh sách bài';

  @override
  String albumReleasedIn(int year) {
    return 'Phát hành năm $year';
  }

  @override
  String albumReleasedOn(String date) {
    return 'Phát hành ngày $date';
  }

  @override
  String artistFollowed(String name) {
    return 'Đã theo dõi $name';
  }

  @override
  String get artistUnfollowed => 'Đã bỏ theo dõi';

  @override
  String get artistFollowFailed => 'Không thể theo dõi, hãy thử lại sau';

  @override
  String get artistUnfollowFailed => 'Không thể bỏ theo dõi, hãy thử lại sau';

  @override
  String get artistSimilar => 'Nghệ sĩ tương tự';

  @override
  String artistHotTracksOf(String name) {
    return 'Bài hát nổi bật của $name';
  }

  @override
  String get artistLatestRelease => 'Phát hành mới nhất';

  @override
  String get artistHotTracks => 'Bài hát nổi bật';

  @override
  String get artistSinglesAndEps => 'Đĩa đơn & EP';

  @override
  String get playlistSearchPlaceholder => 'Tìm trong danh sách phát';

  @override
  String playlistDeleteConfirmTitle(String name) {
    return 'Xóa \"$name\"?';
  }

  @override
  String get playlistDeleteConfirmMessage =>
      'Danh sách phát này sẽ bị xóa vĩnh viễn.';

  @override
  String get playlistColTitle => 'Tiêu đề';

  @override
  String get playlistColAlbum => 'Album';

  @override
  String get playlistColAdded => 'Ngày thêm';

  @override
  String get playlistEmpty => 'Chưa có bài hát nào trong danh sách phát này';

  @override
  String playlistNoMatch(String query) {
    return 'Không tìm thấy \"$query\"';
  }

  @override
  String playlistTagCount(String tag, int count) {
    return '\"$tag\" có $count bài';
  }

  @override
  String get searchPlaceholder =>
      'Tìm bài hát, album, nghệ sĩ và danh sách phát';

  @override
  String get searchSuggestions => 'Gợi ý tìm kiếm';

  @override
  String get searchUnsupported => 'Plugin này không hỗ trợ tìm kiếm.';

  @override
  String get searchRecent => 'Tìm kiếm gần đây';

  @override
  String get searchRecentResults => 'Kết quả gần đây';

  @override
  String get searchHot => 'Thịnh hành';

  @override
  String get searchRemoveHistory => 'Xóa khỏi lịch sử';

  @override
  String get searchNoSongs => 'Không tìm thấy bài hát';

  @override
  String get searchNoAlbums => 'Không tìm thấy album';

  @override
  String get searchNoArtists => 'Không tìm thấy nghệ sĩ';

  @override
  String get searchNoPlaylists => 'Không tìm thấy danh sách phát';

  @override
  String searchNoResults(String query) {
    return 'Không có kết quả cho \"$query\"';
  }

  @override
  String searchViewAllSongs(int count) {
    return 'Xem tất cả $count bài hát';
  }

  @override
  String searchViewAllAlbums(int count) {
    return 'Xem tất cả $count album';
  }

  @override
  String searchAllCount(int count) {
    return 'Tất cả ($count)';
  }

  @override
  String searchQueueName(String query) {
    return 'Tìm \"$query\"';
  }

  @override
  String searchMcpQueueName(String query) {
    return 'Tìm kiếm: $query';
  }

  @override
  String get commentSortHot => 'Nổi bật';

  @override
  String get commentSortLatest => 'Mới nhất';

  @override
  String get commentWrite => 'Viết bình luận';

  @override
  String get commentEmpty => 'Chưa có bình luận nào';

  @override
  String get commentLoadFailed => 'Tải bình luận thất bại';

  @override
  String get commentLikeFailed => 'Thích thất bại';

  @override
  String get commentAnonymous => 'Ẩn danh';

  @override
  String get commentReply => 'Trả lời';

  @override
  String get commentPosted => 'Đã đăng bình luận';

  @override
  String get commentReplyPosted => 'Đã đăng phản hồi';

  @override
  String get commentPostFailed => 'Đăng thất bại';

  @override
  String get commentWriteTo => 'Bình luận về';

  @override
  String get commentPosting => 'Đang đăng…';

  @override
  String get commentPost => 'Đăng';

  @override
  String get commentPlaceholder => 'Viết bình luận…';

  @override
  String commentReplyPlaceholder(String name) {
    return 'Trả lời $name…';
  }

  @override
  String get profileLocalUnsupported => 'Nhạc trên máy không có trang hồ sơ.';

  @override
  String profileSourceUnsupported(String name) {
    return '\"$name\" không có trang hồ sơ.';
  }

  @override
  String profileSignInHint(String name) {
    return 'Đăng nhập \"$name\" để xem hồ sơ của bạn.';
  }

  @override
  String get profileTopArtists => 'Nghệ sĩ nghe nhiều nhất';

  @override
  String get profileMostPlayed => 'Nghe nhiều nhất';

  @override
  String get profileMyPlaylists => 'Danh sách phát của tôi';

  @override
  String signOutConfirmTitle(String name) {
    return 'Đăng xuất khỏi \"$name\"?';
  }

  @override
  String get signOutConfirmMessage =>
      'Thư viện, danh sách phát và gợi ý từ nguồn này sẽ bị ẩn\ncho đến khi bạn đăng nhập lại.';

  @override
  String signInDialogTitle(String name) {
    return 'Đăng nhập $name';
  }

  @override
  String pluginUiFrom(String name) {
    return 'Từ $name';
  }

  @override
  String get signInQrFailed => 'Tạo mã QR thất bại';

  @override
  String get remoteNeedSignIn => 'Cần đăng nhập';

  @override
  String remoteErrorKind(String kind) {
    return 'Đã xảy ra lỗi ($kind)';
  }

  @override
  String remotePluginMissing(String id) {
    return 'Plugin $id chưa được tải. Bạn có thể tải lại plugin trong Cài đặt.';
  }

  @override
  String get remoteSwitchToLocalHint =>
      'Bạn có thể chuyển lại về Nhạc trên máy trong Cài đặt';

  @override
  String get remoteNoDiscover =>
      'Plugin này không có trang Khám phá. Hãy thử Tìm kiếm.';

  @override
  String get remoteNoHome => 'Plugin này không có Trang chủ. Hãy thử Tìm kiếm.';

  @override
  String get remoteNoContent => 'Chưa có nội dung nào ở đây.';

  @override
  String get remotePlayAlbumFailed =>
      'Không thể phát album này, hãy thử lại sau';

  @override
  String get greetingLateNight => 'Đêm muộn rồi';

  @override
  String get greetingMorning => 'Chào buổi sáng';

  @override
  String get greetingNoon => 'Chào buổi trưa';

  @override
  String get greetingAfternoon => 'Chào buổi chiều';

  @override
  String get greetingEvening => 'Chào buổi tối';

  @override
  String get localRecentlyAdded => 'Mới thêm gần đây';

  @override
  String get localEmptyHint =>
      'Chưa có bài hát nào. Hãy thêm thư mục nhạc trong Cài đặt';

  @override
  String get localArtistNotFound => 'Không tìm thấy nghệ sĩ này';

  @override
  String get localFileMovedOrDeleted => 'Tệp đã bị di chuyển hoặc xóa';

  @override
  String get timeJustNow => 'Vừa xong';

  @override
  String timeMinutesAgo(int count) {
    return '$count phút trước';
  }

  @override
  String timeHoursAgo(int count) {
    return '$count giờ trước';
  }

  @override
  String timeDaysAgo(int count) {
    return '$count ngày trước';
  }

  @override
  String timeMonthsAgo(int count) {
    return '$count tháng trước';
  }

  @override
  String timeYearsAgo(int count) {
    return '$count năm trước';
  }

  @override
  String get timeToday => 'Hôm nay';

  @override
  String get timeYesterday => 'Hôm qua';

  @override
  String dateYear(int year) {
    return 'Năm $year';
  }

  @override
  String dateYearMonth(int year, int month) {
    return '$month/$year';
  }

  @override
  String dateMonthDay(int month, int day) {
    return '$day/$month';
  }

  @override
  String dateYearMonthDay(int year, int month, int day) {
    return '$day/$month/$year';
  }

  @override
  String toastSignedInAs(String name) {
    return 'Đã đăng nhập: $name';
  }

  @override
  String get toastNotSignedIn => 'Chưa đăng nhập';

  @override
  String get toastSignOutFailed => 'Đăng xuất thất bại';

  @override
  String get toastPlayAlbumFailed => 'Không thể phát album này';

  @override
  String get toastPlayPlaylistFailed => 'Không thể phát danh sách phát này';

  @override
  String toastPlaybackError(String error) {
    return 'Lỗi phát nhạc: $error';
  }

  @override
  String toastCannotPlayTrack(String title) {
    return 'Không thể phát \"$title\"';
  }

  @override
  String toastStationEmpty(String name) {
    return '$name chưa có bài hát nào';
  }

  @override
  String toastStationOpenFailed(String name) {
    return 'Không thể mở $name';
  }

  @override
  String toastAddedToPlaylist(String name) {
    return 'Đã thêm vào \"$name\"';
  }

  @override
  String toastAddToPlaylistFailed(String name) {
    return 'Không thể thêm vào \"$name\"';
  }

  @override
  String toastPlaylistCreated(String name) {
    return 'Đã tạo danh sách phát \"$name\"';
  }

  @override
  String get toastCreatePlaylistFailed => 'Không thể tạo danh sách phát';

  @override
  String get toastRemovedFromPlaylist => 'Đã xóa khỏi danh sách phát';

  @override
  String get toastRemoveFromPlaylistFailed =>
      'Không thể xóa khỏi danh sách phát';

  @override
  String toastPlaylistRenamed(String name) {
    return 'Đã đổi tên thành \"$name\"';
  }

  @override
  String get toastRenamePlaylistFailed => 'Không thể đổi tên danh sách phát';

  @override
  String toastPlaylistDeleted(String name) {
    return 'Đã xóa \"$name\"';
  }

  @override
  String get toastDeletePlaylistFailed => 'Không thể xóa danh sách phát';

  @override
  String get toastMovePlaylistTrackFailed =>
      'Không thể thay đổi thứ tự bài hát';

  @override
  String get toastNoSimilarFound => 'Không tìm thấy bài hát tương tự';

  @override
  String toastSimilarQueueName(String title) {
    return 'Tương tự \"$title\"';
  }

  @override
  String get toastFindSimilarFailed => 'Không thể tìm bài hát tương tự';

  @override
  String toastActionFailed(String title) {
    return '\"$title\" thất bại';
  }

  @override
  String get toastDisliked => 'Sẽ giảm gợi ý những bài hát tương tự';

  @override
  String toastDislikeFailed(String name) {
    return 'Không thể thông báo cho $name';
  }

  @override
  String get toastLikeFailed => 'Không thể thích bài hát này';

  @override
  String get toastUnlikeFailed => 'Không thể bỏ thích';

  @override
  String get toastSaveAlbumFailed => 'Không thể lưu album này';

  @override
  String get toastUnsaveAlbumFailed => 'Không thể xóa album này';

  @override
  String toastAlbumSaved(String title) {
    return 'Đã lưu \"$title\"';
  }

  @override
  String get toastAlbumUnsaved => 'Đã xóa khỏi thư viện';

  @override
  String get toastSavePlaylistFailed => 'Không thể lưu danh sách phát này';

  @override
  String get toastUnsavePlaylistFailed => 'Không thể xóa danh sách phát này';

  @override
  String toastPlaylistSaved(String title) {
    return 'Đã lưu \"$title\"';
  }

  @override
  String get toastPlaylistUnsaved => 'Đã xóa khỏi thư viện';

  @override
  String pluginErrIdTaken(String id) {
    return 'id $id đã được sử dụng';
  }

  @override
  String pluginErrMinAppVersion(String required, String current) {
    return 'Yêu cầu YesPlayMusic $required trở lên (hiện tại: $current)';
  }

  @override
  String get pluginErrEmptyLink => 'Vui lòng nhập liên kết';

  @override
  String get pluginErrInvalidLink => 'Không nhận diện được liên kết này';

  @override
  String pluginErrDownloadNetwork(String error) {
    return 'Tải xuống thất bại, hãy kiểm tra mạng: $error';
  }

  @override
  String pluginErrRepoNotFound(String slug) {
    return 'Không tìm thấy kho lưu trữ GitHub $slug';
  }

  @override
  String pluginErrNoManifestInPath(String path) {
    return 'Không tìm thấy plugin.json trong $path';
  }

  @override
  String get pluginErrNoManifestInLink =>
      'Không tìm thấy plugin.json ở liên kết này';

  @override
  String pluginErrMissingEntry(String file) {
    return 'Plugin thiếu tệp khởi chạy $file';
  }

  @override
  String pluginErrNotFoundUrl(String url) {
    return 'Không tìm thấy: $url';
  }

  @override
  String get pluginErrGithubRateLimit =>
      'GitHub tạm thời từ chối yêu cầu (giới hạn tần suất). Vui lòng thử lại sau';

  @override
  String pluginErrDownloadHttp(int code) {
    return 'Tải xuống thất bại: HTTP $code';
  }

  @override
  String get pluginErrTooLarge => 'Plugin quá lớn (vượt quá 50 MB)';

  @override
  String get pluginErrInvalidZip => 'Tệp đã tải không phải tệp .zip hợp lệ';

  @override
  String pluginErrManifestJson(String error) {
    return 'plugin.json không phải JSON hợp lệ: $error';
  }

  @override
  String get pluginErrManifestObject =>
      'plugin.json phải là một đối tượng JSON';

  @override
  String pluginErrManifestPlayer(String value) {
    return 'permissions.player chứa giá trị không hỗ trợ \"$value\"; chỉ hỗ trợ \"state\" và \"lyrics\"';
  }

  @override
  String pluginErrManifestIdChars(String id) {
    return 'id \"$id\" chỉ được chứa chữ thường, chữ số và . _ -';
  }

  @override
  String get pluginErrManifestIdLocal => 'id \"local\" được dành riêng';

  @override
  String get pluginErrManifestNoName => 'Thiếu trường name';

  @override
  String pluginErrManifestMain(String file) {
    return 'main \"$file\" phải là tệp .js nằm trong thư mục plugin';
  }

  @override
  String pluginErrManifestIcon(String file) {
    return 'icon \"$file\" phải là tệp png, jpg hoặc webp nằm trong thư mục plugin';
  }

  @override
  String pluginErrStopped(String name) {
    return '$name đã dừng';
  }

  @override
  String pluginErrNoManifestDir(String dir) {
    return '$dir: thiếu plugin.json';
  }

  @override
  String pluginErrMinVersionSimple(String name, String version) {
    return '$name yêu cầu YesPlayMusic $version trở lên';
  }

  @override
  String pluginErrProcessExited(String name) {
    return '$name: tiến trình plugin đã thoát bất ngờ';
  }

  @override
  String pluginErrNotObject(String name, String op) {
    return '$name.$op không trả về một đối tượng';
  }

  @override
  String pluginErrNotArray(String name, String op) {
    return '$name.$op không trả về một mảng';
  }

  @override
  String pluginErrInvalidStreamUrl(String name) {
    return '$name trả về địa chỉ phát không hợp lệ';
  }

  @override
  String pluginErrDuplicateId(String id) {
    return 'Trùng id với plugin khác: $id';
  }

  @override
  String pluginErrTimeoutDisabled(int seconds) {
    return 'Plugin không phản hồi sau $seconds giây và đã bị tắt';
  }

  @override
  String get pluginErrOomDisabled => 'Plugin hết bộ nhớ và đã bị tắt';

  @override
  String get pluginErrLoadTimeout => 'Hết thời gian tải';

  @override
  String pluginErrOpTimeout(String op, int seconds) {
    return '$op quá thời gian chờ ($seconds giây)';
  }

  @override
  String get pluginErrClosed => 'Plugin đã đóng';

  @override
  String sourceErrUnsupported(String name, String op) {
    return '$name không hỗ trợ $op';
  }

  @override
  String sourceErrNotFound(String source) {
    return 'Không tìm thấy nguồn: $source';
  }

  @override
  String get actionReplace => 'Thay thế';

  @override
  String pluginIdConflict(String name, String source) {
    return '\"$name\" đã được cài từ $source, một nguồn khác có cùng id. Thay thế sẽ xóa cài đặt, trạng thái đăng nhập và các quyền đã cấp.';
  }

  @override
  String pluginIdConflictUnknown(String name) {
    return '\"$name\" đã được cài với cùng id nhưng không thể xác nhận cùng nguồn. Thay thế sẽ xóa cài đặt, trạng thái đăng nhập và các quyền đã cấp.';
  }

  @override
  String get pluginCheckUpdate => 'Kiểm tra cập nhật';

  @override
  String pluginUpToDate(String name) {
    return '\"$name\" đã là phiên bản mới nhất';
  }

  @override
  String pluginUpdateFoundToast(String name, String version) {
    return '\"$name\" có thể cập nhật lên $version';
  }

  @override
  String pluginUpdateCheckFailed(String error) {
    return 'Không thể kiểm tra cập nhật: $error';
  }

  @override
  String get pluginSectionUpdates => 'Cập nhật';

  @override
  String get pluginAutoUpdate => 'Tự động cập nhật';

  @override
  String get pluginAutoUpdateDetail =>
      'Cài đặt phiên bản mới ở chế độ nền. Phiên bản yêu cầu quyền mới vẫn cần bạn xác nhận.';

  @override
  String get pluginAutoUpdateUnsupported =>
      'Chỉ hỗ trợ plugin cài từ GitHub hoặc khai báo kho GitHub trong plugin.json.';

  @override
  String pluginAutoUpdatedToast(String name, String version) {
    return 'Đã cập nhật \"$name\" lên $version';
  }

  @override
  String get settingsReplayGain => 'Cân bằng âm lượng';

  @override
  String get settingsReplayGainHint => 'Giữ âm lượng đồng đều giữa các bài hát';

  @override
  String get gainModeOff => 'Tắt';

  @override
  String get gainModeTrack => 'Theo bài hát';

  @override
  String get gainModeAlbum => 'Theo album';

  @override
  String get gainModeSmart => 'Thông minh';

  @override
  String get gainModeOffInfo =>
      'Phát bài hát theo âm lượng gốc, không điều chỉnh.';

  @override
  String get gainModeTrackInfo =>
      'Mỗi bài hát được điều chỉnh về mức âm lượng tương đương. Phù hợp khi phát ngẫu nhiên hoặc nghe danh sách phát từ nhiều album.';

  @override
  String get gainModeAlbumInfo =>
      'Điều chỉnh cả album cùng nhau để giữ nguyên sắc thái to nhỏ giữa các bài. Phù hợp khi nghe trọn album.';

  @override
  String get gainModeSmartInfo =>
      'Dùng Theo album khi phát album theo thứ tự, và Theo bài hát trong các trường hợp khác (ngẫu nhiên, danh sách phát, radio).';

  @override
  String get gainModeNote =>
      'Cần thẻ ReplayGain trong tệp nhạc hoặc thông tin âm lượng từ plugin. Bài hát không có cả hai sẽ không được điều chỉnh.';

  @override
  String get settingsEqualizer => 'Bộ cân bằng âm thanh';

  @override
  String get eqPresetFlat => 'Phẳng';

  @override
  String get eqPresetPop => 'Pop';

  @override
  String get eqPresetRock => 'Rock';

  @override
  String get eqPresetVocal => 'Giọng hát';

  @override
  String get eqPresetBassBoost => 'Tăng âm trầm';

  @override
  String get eqPresetTrebleBoost => 'Tăng âm bổng';

  @override
  String get eqPresetClassical => 'Cổ điển';

  @override
  String get eqPresetJazz => 'Jazz';

  @override
  String get eqPresetElectronic => 'Điện tử';

  @override
  String get eqPresetCustom => 'Tùy chỉnh';

  @override
  String get sleepTimer => 'Hẹn giờ tắt';

  @override
  String sleepMinutes(int n) {
    return '$n phút';
  }

  @override
  String get sleepCustom => 'Tùy chỉnh…';

  @override
  String get sleepAfterTrack => 'Hết bài này';

  @override
  String get sleepOff => 'Tắt hẹn giờ';

  @override
  String sleepLeft(String time) {
    return 'Còn $time';
  }

  @override
  String get sleepCustomTitle => 'Dừng phát nhạc sau';

  @override
  String get sleepCustomPlaceholder => 'Số phút';

  @override
  String get sleepCustomAction => 'Bắt đầu';

  @override
  String toastSleepIn(int n) {
    return 'Sẽ dừng phát nhạc sau $n phút';
  }

  @override
  String get toastSleepAfterTrack => 'Sẽ dừng phát nhạc sau khi hết bài này';

  @override
  String get toastSleepOff => 'Đã tắt hẹn giờ';

  @override
  String get shortcutEnableGlobal => 'Bật phím tắt toàn cục';

  @override
  String get shortcutResetDefaults => 'Khôi phục mặc định';

  @override
  String get shortcutColumnAction => 'Thao tác';

  @override
  String get shortcutScopeApp => 'Trong ứng dụng';

  @override
  String get shortcutScopeGlobal => 'Toàn cục';

  @override
  String get shortcutUnset => 'Chưa đặt';

  @override
  String get shortcutOpenSearch => 'Mở tìm kiếm';

  @override
  String get shortcutModifiers => 'Phím bổ trợ';

  @override
  String get shortcutMainKey => 'Phím chính';

  @override
  String get shortcutMoreKeys => 'Thêm phím';

  @override
  String get shortcutCommonKeys => 'Phím phổ biến';

  @override
  String get shortcutClear => 'Xóa';

  @override
  String get shortcutReplace => 'Thay thế';

  @override
  String shortcutConflictUsedBy(String action) {
    return 'Đang dùng cho \"$action\"';
  }

  @override
  String get pluginInstallFromZip => 'Cài từ tệp .zip…';

  @override
  String get pluginLocalZip => '.zip cục bộ';

  @override
  String get pluginSyncLocal => 'Đồng bộ từ máy';

  @override
  String get actionSync => 'Đồng bộ';

  @override
  String get pluginSyncing => 'Đang đồng bộ…';

  @override
  String pluginSyncedToast(String name) {
    return 'Đã đồng bộ \"$name\"';
  }

  @override
  String get pluginLocalSourceMissingTitle =>
      'Không tìm thấy thư mục nguồn cục bộ';

  @override
  String get pluginLocalSourceMissingMessage =>
      'Thư mục gốc đã bị di chuyển hoặc không thể truy cập. Hãy chọn thư mục mới để đồng bộ.';

  @override
  String get pluginChooseFolder => 'Chọn thư mục';

  @override
  String get pluginErrSyncSymlink =>
      'Plugin liên kết tượng trưng không cần ghi đè; chỉ cần tải lại plugin';

  @override
  String get pluginErrSyncOverlap =>
      'Thư mục nguồn trùng với thư mục plugin đã cài';

  @override
  String pluginErrSyncIdMismatch(String expected, String actual) {
    return 'Thư mục chứa plugin \"$actual\", nhưng cần \"$expected\"';
  }

  @override
  String get pluginDiagnostics => 'Chẩn đoán';

  @override
  String get pluginDiagnosticsEmpty => 'Chưa có bản ghi chẩn đoán';

  @override
  String get pluginDiagnosticsEmptySub =>
      'Đầu ra bảng điều khiển, sự kiện vòng đời và kết quả gọi hàm trong phiên này sẽ hiển thị tại đây';

  @override
  String get pluginDiagnosticsKindConsole => 'Bảng điều khiển';

  @override
  String get pluginDiagnosticsKindLifecycle => 'Vòng đời';

  @override
  String get pluginDiagnosticsKindCall => 'Lệnh gọi';

  @override
  String get pluginDiagnosticsOk => 'Thành công';

  @override
  String get pluginDiagnosticsFailed => 'Thất bại';
}
