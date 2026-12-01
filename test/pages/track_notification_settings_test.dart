import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

void _clearPrefs() {
  final f = _prefsFile();
  if (f.existsSync()) f.deleteSync();
}

Future<void> _pumpFrames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

void main() {
  setUpAll(prepareEnv);
  setUp(_clearPrefs);
  tearDown(_clearPrefs);

  test(
    'settingsTrackChangeNotification is localized in all 17 locales without ·',
    () {
      expect(AppLocalizations.supportedLocales, hasLength(17));
      for (final loc in AppLocalizations.supportedLocales) {
        final l = lookupAppLocalizations(loc);
        expect(l.settingsTrackChangeNotification, isNotEmpty);
        expect(l.settingsTrackChangeNotification, isNot(contains('·')));
      }
    },
  );

  testWidgets(
    'SettingsPage renders and persists track notification toggle (zh)',
    (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = AppState();
      addTearDown(app.dispose);

      await t.pumpWidget(
        appFor(app, child: const SettingsPage(), locale: const Locale('zh')),
      );
      await _pumpFrames(t);

      final label = find.text('切歌时发送系统通知');
      expect(label, findsOneWidget);
      expect(app.trackChangeNotification, isTrue);

      final row = find.ancestor(of: label, matching: find.byType(Row)).first;
      final toggle = find.descendant(of: row, matching: find.byType(Toggle));
      expect(toggle, findsOneWidget);
      expect(t.widget<Toggle>(toggle).value, isTrue);

      await t.tap(toggle);
      await _pumpFrames(t);

      expect(app.trackChangeNotification, isFalse);
      expect(t.widget<Toggle>(toggle).value, isFalse);
      final raw = jsonDecode(_prefsFile().readAsStringSync()) as Map;
      expect(raw['trackChangeNotification'], isFalse);
    },
  );

  testWidgets('SettingsPage renders English track notification toggle', (
    t,
  ) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    await t.pumpWidget(
      appFor(app, child: const SettingsPage(), locale: const Locale('en')),
    );
    await _pumpFrames(t);

    expect(find.text('Notify on track change'), findsOneWidget);
  });
}
