import 'package:flutter/foundation.dart';

import 'l10n/l10n.dart';

class Updater extends ChangeNotifier {
  Updater._();
  static final instance = Updater._();

  static const repoPage = 'https://github.com/0xtangerine/YesPlayMusic-Next';
  static const releasesPage =
      'https://github.com/0xtangerine/YesPlayMusic-Next/releases';

  bool get native => false;
  bool get supported => false;
  bool autoCheck = false;
  String? latest;
  String? latestPage;
  bool checking = false;

  String statusText(AppLocalizations l) => '';
  Future<void> start() async {}
  Future<void> setAutoCheck(bool on) async {}
  Future<void> check({bool manual = false}) async {}
  void openDownload() {}
}
