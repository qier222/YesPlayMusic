import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/state.dart';

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

void _clearPrefs() {
  final f = _prefsFile();
  if (f.existsSync()) f.deleteSync();
}

void main() {
  setUp(_clearPrefs);
  tearDown(_clearPrefs);

  test('settingsDockArt is localized in all 17 locales', () {
    expect(AppLocalizations.supportedLocales, hasLength(17));
    for (final loc in AppLocalizations.supportedLocales) {
      expect(lookupAppLocalizations(loc).settingsDockArt, isNotEmpty);
    }
  });

  test('dockArt defaults to true when never set and writes no pref', () {
    final app = AppState();
    addTearDown(app.dispose);
    expect(app.dockArt, isTrue);
    expect(
      _prefsFile().existsSync()
          ? (jsonDecode(_prefsFile().readAsStringSync()) as Map)['dockArt']
          : null,
      isNull,
      reason: 'default must not be persisted, so it stays default-preserving',
    );
  });

  test('explicit false survives a restart', () {
    final first = AppState();
    first.setDockArt(false);
    first.dispose();
    expect(
      (jsonDecode(_prefsFile().readAsStringSync()) as Map)['dockArt'],
      isFalse,
    );
    final second = AppState();
    addTearDown(second.dispose);
    expect(second.dockArt, isFalse);
  });

  test('explicit true survives a restart', () {
    final first = AppState();
    first.setDockArt(false);
    first.setDockArt(true);
    first.dispose();
    expect(
      (jsonDecode(_prefsFile().readAsStringSync()) as Map)['dockArt'],
      isTrue,
    );
    final second = AppState();
    addTearDown(second.dispose);
    expect(second.dockArt, isTrue);
  });

  test('setDockArt only notifies and writes on change', () {
    final app = AppState();
    addTearDown(app.dispose);
    var notified = 0;
    app.addListener(() => notified++);

    app.setDockArt(true); // no-op: already the value
    expect(notified, 0);
    expect(
      _prefsFile().existsSync()
          ? (jsonDecode(_prefsFile().readAsStringSync()) as Map)['dockArt']
          : null,
      isNull,
    );

    app.setDockArt(false);
    expect(notified, 1);
    expect(app.dockArt, isFalse);
  });
}
