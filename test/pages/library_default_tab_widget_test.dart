import 'dart:io';

import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _PopulatedLibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary()
    ..tracks = [
      Track(title: 'First Song', artist: 'Artist A', cover: '', seconds: 180),
    ]
    ..albums = [
      const Album(
        id: 'a1',
        title: 'First Album',
        artist: 'Artist A',
        year: 2024,
        cover: '',
        spine: 24,
      ),
    ]
    ..playlists = [const m.Playlist(id: 'p1', name: 'First Playlist')];
}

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

  test('settingsLibraryDefaultPage is localized in all locales without ·', () {
    for (final loc in AppLocalizations.supportedLocales) {
      final l = lookupAppLocalizations(loc);
      expect(l.settingsLibraryDefaultPage, isNotEmpty);
      expect(l.settingsLibraryDefaultPage, isNot(contains('·')));
    }
  });

  testWidgets('SettingsPage shows and updates default library page', (t) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    await t.pumpWidget(
      appFor(app, child: const SettingsPage(), locale: const Locale('zh')),
    );
    await _pumpFrames(t);

    expect(find.text('音乐库默认页面'), findsOneWidget);
    expect(find.text('专辑'), findsOneWidget);

    // Open dropdown and select "歌曲".
    await t.tap(find.text('专辑'));
    await _pumpFrames(t);

    expect(find.text('歌曲'), findsOneWidget);
    expect(find.text('歌单'), findsOneWidget);

    await t.tap(find.text('歌曲'));
    await _pumpFrames(t);

    expect(app.libraryDefaultTab, LibraryDefaultTab.songs);
    expect(find.text('歌曲'), findsOneWidget);
  });

  testWidgets('SettingsPage renders English label and options cleanly', (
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

    expect(find.text('Default Library Page'), findsOneWidget);
    expect(find.text('Albums'), findsOneWidget);

    await t.tap(find.text('Albums'));
    await _pumpFrames(t);

    await t.tap(find.text('Playlists'));
    await _pumpFrames(t);

    expect(app.libraryDefaultTab, LibraryDefaultTab.playlists);
    expect(find.text('Playlists'), findsOneWidget);
  });

  testWidgets('Settings dropdown selects with realistic mouse click timing', (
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

    expect(find.text('Default Library Page'), findsOneWidget);

    final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: Offset.zero);
    addTearDown(mouse.removePointer);

    // Real mouse input pumps frames between button down and up; regression
    // test for the menu backdrop closing the dropdown before the row's tap.
    Future<void> click(String text) async {
      final at = t.getCenter(find.text(text));
      await mouse.moveTo(at);
      await t.pump();
      await mouse.down(at);
      await t.pump(const Duration(milliseconds: 120));
      await mouse.up();
      await t.pump();
      await _pumpFrames(t);
    }

    await click('Albums');
    expect(find.text('Playlists'), findsOneWidget);

    await click('Playlists');
    expect(app.libraryDefaultTab, LibraryDefaultTab.playlists);
  });

  testWidgets(
    'Shell opens configured default library tab and allows manual switching',
    (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = _PopulatedLibraryApp();
      addTearDown(app.dispose);
      app.setLibraryDefaultTab(LibraryDefaultTab.songs);
      app.goTab(2);

      await t.pumpWidget(
        appFor(app, child: const Shell(), locale: const Locale('zh')),
      );
      await _pumpFrames(t);

      expect(app.path, '/library/songs');
      final initialLibrary = t.widget<LibraryPage>(find.byType(LibraryPage));
      expect(initialLibrary.tab, 'songs');

      // Manually switch to Playlists tab via the header tab bar.
      await t.tap(find.text('歌单'));
      await _pumpFrames(t);

      expect(app.path, '/library/playlists');
      final switchedLibrary = t.widget<LibraryPage>(find.byType(LibraryPage));
      expect(switchedLibrary.tab, 'playlists');

      // Bare /library route also falls back to configured default tab.
      app.open('/library');
      await _pumpFrames(t);
      final bareLibrary = t.widget<LibraryPage>(find.byType(LibraryPage));
      expect(bareLibrary.tab, 'songs');
    },
  );
}
