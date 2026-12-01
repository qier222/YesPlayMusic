import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/cache/image_cache.dart';
import 'package:yesplaymusic/cache/swr.dart';
import 'package:yesplaymusic/cover_color.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

Future<void> _resetEnv() async {
  final f = _prefsFile();
  if (f.existsSync()) f.deleteSync();
  await AppState.clearManagedCacheDir(AppState.defaultCacheRoot());
  CoverColors.instance.resetForTest();
  ImageDiskCache.instance.setDir(null);
  ImageDiskCache.instance.maxBytes = AppState.defaultCacheLimitBytes;
}

Future<void> _pumpFrames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

/// Alternates real event-loop turns with FakeAsync pumps so multi-step async
/// dart:io operations triggered by widget callbacks can complete cleanly.
Future<void> _flushIo(WidgetTester t, {int rounds = 30}) async {
  for (var i = 0; i < rounds; i++) {
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 5)),
    );
    await t.pump(const Duration(milliseconds: 10));
  }
}

File _writeFile(String path, List<int> bytes) {
  final f = File(path);
  f.parent.createSync(recursive: true);
  f.writeAsBytesSync(bytes, flush: true);
  return f;
}

void main() {
  setUpAll(prepareEnv);
  setUp(_resetEnv);
  tearDown(_resetEnv);

  test('new storage l10n keys exist in all 17 locales and contain no ·', () {
    expect(AppLocalizations.supportedLocales, hasLength(17));
    for (final loc in AppLocalizations.supportedLocales) {
      final l = lookupAppLocalizations(loc);
      final values = [
        l.storageCacheLimit,
        l.storageUnlimited,
        l.storageCategoryImages,
        l.storageCategoryAudio,
        l.storageCategoryApi,
        l.storageCategoryCoverColors,
        l.storageCacheFolder,
        l.storageChangeFolder,
        l.storageFolderChanged,
      ];
      for (final v in values) {
        expect(v, isNotEmpty, reason: 'locale=${loc.toLanguageTag()}');
        expect(
          v,
          isNot(contains('·')),
          reason: 'locale=${loc.toLanguageTag()}',
        );
      }
    }
  });

  testWidgets('Storage card shows 5 GB default limit and updates via picker', (
    t,
  ) async {
    t.view.physicalSize = const Size(1440, 1100);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    await t.pumpWidget(
      appFor(
        app,
        child: const SettingsPage(isWindows: false),
        locale: const Locale('zh'),
      ),
    );
    await _pumpFrames(t);

    expect(find.text('缓存上限'), findsOneWidget);
    expect(find.text('5 GB'), findsOneWidget);
    // Non-Windows hides cache folder setting
    expect(find.text('缓存文件夹'), findsNothing);

    await t.ensureVisible(find.text('5 GB'));
    await t.tap(find.text('5 GB'));
    await _pumpFrames(t);

    expect(find.text('10 GB'), findsOneWidget);
    expect(find.text('不限'), findsOneWidget);

    await t.tap(find.text('10 GB'));
    await _pumpFrames(t);

    expect(app.cacheLimitBytes, 10 << 30);
    expect(find.text('10 GB'), findsOneWidget);
    final raw = jsonDecode(_prefsFile().readAsStringSync()) as Map;
    expect(raw['cacheLimitBytes'], 10 << 30);
  });

  testWidgets(
    'Clear cache dialog defaults to images & audio, disables confirm when none selected, and clears selectively',
    (t) async {
      t.view.physicalSize = const Size(1440, 1100);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = AppState();
      addTearDown(app.dispose);

      // Seed all 4 caches (use runAsync for real dart:io async writes under FakeAsync)
      const pol = CachePolicy(
        fresh: Duration(minutes: 5),
        maxAge: Duration(days: 1),
      );
      final imgFile = _writeFile(
        p.join(app.cacheRoot, 'images', '12', 'a.img'),
        List.filled(2048, 1),
      );
      final audioFile = _writeFile(
        p.join(app.cacheRoot, 'audio', 'src@u1', 'track.mp3'),
        List.filled(4096, 2),
      );
      await t.runAsync(() async {
        app.cache.put('src@u1/home', pol, {'a': 1});
        await app.cache.flush();
        CoverColors.instance.initDiskCache(
          p.join(app.cacheRoot, 'cover_colors.json'),
        );
        CoverColors.instance.debugPut(
          'c1',
          CoverPalette.fromColor(const Color(0xFF4477EE)),
        );
        await CoverColors.instance.flush();
      });

      await t.pumpWidget(
        appFor(
          app,
          child: const SettingsPage(isWindows: false),
          locale: const Locale('zh'),
        ),
      );
      await _flushIo(t);
      await _pumpFrames(t);

      // Open clear cache dialog
      final clearBtn = find.text('清除缓存');
      await t.ensureVisible(clearBtn);
      await t.pump();
      await t.tap(clearBtn);
      await _pumpFrames(t);

      // All 4 categories are listed
      final imgRow = find.byKey(const ValueKey('cache-category-images'));
      final audioRow = find.byKey(const ValueKey('cache-category-audio'));
      final apiRow = find.byKey(const ValueKey('cache-category-api'));
      final colorRow = find.byKey(const ValueKey('cache-category-coverColors'));
      expect(imgRow, findsOneWidget);
      expect(audioRow, findsOneWidget);
      expect(apiRow, findsOneWidget);
      expect(colorRow, findsOneWidget);

      // Default checked: images & audio have check icon; api & coverColors do not
      expect(
        find.descendant(of: imgRow, matching: find.byType(Ico)),
        findsOneWidget,
      );
      expect(
        find.descendant(of: audioRow, matching: find.byType(Ico)),
        findsOneWidget,
      );
      expect(
        find.descendant(of: apiRow, matching: find.byType(Ico)),
        findsNothing,
      );
      expect(
        find.descendant(of: colorRow, matching: find.byType(Ico)),
        findsNothing,
      );

      // Uncheck images and audio -> confirm button becomes disabled
      await t.tap(imgRow);
      await t.tap(audioRow);
      await _pumpFrames(t);

      final confirmBtnFinder = find.ancestor(
        of: find.text('清除'),
        matching: find.byType(Btn),
      );
      expect(t.widget<Btn>(confirmBtnFinder).enabled, isFalse);

      // Re-check images and audio -> confirm button enabled
      await t.tap(imgRow);
      await t.tap(audioRow);
      await _pumpFrames(t);
      expect(t.widget<Btn>(confirmBtnFinder).enabled, isTrue);

      // Confirm clear
      await t.tap(confirmBtnFinder);
      await _flushIo(t);
      await _pumpFrames(t);

      // Images & audio cleared; API & cover colors remain
      expect(imgFile.existsSync(), isFalse);
      expect(audioFile.existsSync(), isFalse);
      expect(app.cache.peek('src@u1/home', pol), isNotNull);
      expect(CoverColors.instance.peek('c1'), isNotNull);

      // Drain the 1.8s toast timer before test teardown
      await t.pump(const Duration(seconds: 2));
    },
  );

  testWidgets(
    'Windows shows cache folder setting, switches folder, clears old managed cache, and supports reset',
    (t) async {
      t.view.physicalSize = const Size(1440, 1200);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final customDir = Directory.systemTemp.createTempSync('ypm_win_cache_');
      addTearDown(() {
        if (customDir.existsSync()) customDir.deleteSync(recursive: true);
      });

      final app = AppState();
      addTearDown(app.dispose);

      // Seed managed cache + an unrelated file in default cache dir
      final oldImg = _writeFile(
        p.join(app.cacheRoot, 'images', 'aa', 'old.img'),
        List.filled(1024, 3),
      );
      final unrelated = _writeFile(
        p.join(app.cacheRoot, 'user_note.txt'),
        utf8.encode('keep me'),
      );
      addTearDown(() {
        if (unrelated.existsSync()) unrelated.deleteSync();
      });

      await t.pumpWidget(
        appFor(
          app,
          child: SettingsPage(
            isWindows: true,
            pickCacheDirectory: () async => customDir.path,
          ),
          locale: const Locale('zh'),
        ),
      );
      await _pumpFrames(t);

      expect(find.text('缓存文件夹'), findsOneWidget);
      expect(find.text(app.cacheRoot), findsOneWidget);
      expect(find.text('更改'), findsOneWidget);

      await t.ensureVisible(find.text('更改'));
      await t.pump();
      await t.tap(find.text('更改'));
      await _flushIo(t, rounds: 35);
      await _pumpFrames(t);

      expect(app.cacheRoot, p.normalize(customDir.path));
      expect(find.text(p.normalize(customDir.path)), findsOneWidget);
      expect(oldImg.existsSync(), isFalse);
      expect(unrelated.existsSync(), isTrue);

      // Reset button appears after setting a custom folder
      expect(find.text('重置'), findsOneWidget);
      await t.tap(find.text('重置'));
      await _flushIo(t, rounds: 35);
      await _pumpFrames(t);

      expect(app.cacheRoot, AppState.defaultCacheRoot());
      expect(app.hasCustomCacheDir, isFalse);

      // Drain the 1.8s toast timer before test teardown
      await t.pump(const Duration(seconds: 2));
    },
  );
}
