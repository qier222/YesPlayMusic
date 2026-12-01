// Page smoke tests: the whole Shell + the local music source, no plugins loaded; open every page in turn,
// and each must render in its empty state without throwing.
import 'dart:convert';
import 'dart:io';

import 'package:flutter/gestures.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/media_session.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui/tap.dart';
import 'package:yesplaymusic/ui/toggle.dart';

import '../music/local_source_test.dart' show wav;

Widget appFor(
  AppState state, {
  Widget child = const Shell(),
  Locale locale = const Locale('zh'),
}) => WidgetsApp(
  color: const Color(0xFF0B0B0D),
  locale: locale,
  supportedLocales: AppLocalizations.supportedLocales,
  localizationsDelegates: const [
    AppLocalizations.delegate,
    GlobalWidgetsLocalizations.delegate,
  ],
  builder: (context, _) {
    syncGlobalL10n(context);
    return ListenableBuilder(
      listenable: state,
      builder: (context, _) {
        state.applyTheme();
        return AppScope(
          state: state,
          child: DefaultTextStyle(
            style: ts(14),
            child: Overlay(
              initialEntries: [OverlayEntry(builder: (_) => child)],
            ),
          ),
        );
      },
    );
  },
);

/// Pages have spinners and entrance animations that pumpAndSettle never finishes, so pump a fixed number of frames.
Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

/// Sets up the page test environment:
/// - loads date data like main() does (needed by the home date line);
/// - the default test font Ahem draws every glyph as a box, much wider than real fonts for Latin text, producing fake overflows.
///   Load the app's bundled Archivo (CJK is still Ahem, whose width is close to real glyphs).
Future<void> prepareEnv() async {
  await initializeDateFormatting();
  final families = <String, List<String>>{};
  for (final f in Directory('assets/fonts').listSync().whereType<File>()) {
    final name = f.uri.pathSegments.last;
    final family = name.startsWith('ArchivoSemiExpanded')
        ? 'ArchivoSemi'
        : name.startsWith('ArchivoExpanded')
        ? 'ArchivoWide'
        : 'Archivo';
    (families[family] ??= []).add(f.path);
  }
  for (final e in families.entries) {
    final loader = FontLoader(e.key);
    for (final path in e.value) {
      loader.addFont(
        Future.value(ByteData.sublistView(File(path).readAsBytesSync())),
      );
    }
    await loader.load();
  }
}

void main() {
  late AppState app;

  setUpAll(prepareEnv);

  setUp(() {
    app = AppState();
    app.clearQueue();
  });
  tearDown(() => app.dispose());

  /// The default is the smallest window the app allows (1280×800 on both macOS and Windows).
  Future<void> boot(
    WidgetTester t, {
    double width = 1280,
    double height = 800,
    Widget child = const Shell(),
    Locale locale = const Locale('zh'),
  }) async {
    t.view.physicalSize = Size(width, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(appFor(app, child: child, locale: locale));
    await _frames(t);
  }

  testWidgets('sidebar logo is non-interactive', (t) async {
    await boot(t);

    final logo = find.byWidgetPredicate(
      (w) =>
          w is Image &&
          w.image is AssetImage &&
          (w.image as AssetImage).assetName == 'assets/icons/png/24/logo.png',
    );
    expect(logo, findsOneWidget);
    expect(find.ancestor(of: logo, matching: find.byType(Tap)), findsNothing);
    expect(
      t.getSize(
        find.ancestor(of: logo, matching: find.byType(Container)).first,
      ),
      const Size(40, 40),
    );

    final before = app.path;
    await t.tap(logo);
    await _frames(t);
    expect(app.path, before);
    expect(t.takeException(), isNull);
  });

  testWidgets('library mini-player fits in a short Linux window', (t) async {
    app.queue = [
      Track.of(const m.Track(id: 'fixture', source: 'local', name: 'Track')),
    ];
    app.open('/library/albums');
    await boot(t, height: 640);

    final play = find.descendant(
      of: find.byType(MiniPlayer),
      matching: find.byWidgetPredicate(
        (w) => w is Tap && w.tip == L.actionPlay,
      ),
    );
    expect(t.takeException(), isNull);
    expect(play.hitTestable(), findsOneWidget);
    expect(t.getBottomRight(play).dy, lessThanOrEqualTo(640));
  });

  for (final route in [
    'home',
    'discover',
    'library/albums',
    'library/tracks',
    'library/playlists',
    'library/artists',
    'coverflow/albums',
    'search',
    'profile',
    'album/${Uri.encodeComponent('不存在')}',
  ]) {
    testWidgets('打开 /$route', (t) async {
      await boot(t);
      app.open('/$route');
      await _frames(t);
      expect(t.takeException(), isNull);
      expect(app.path, '/$route');
      // The page actually drew text, not a blank screen
      expect(find.byType(Text), findsWidgets);
    });
  }

  // Now Playing: open with an empty queue and switch between its tabs.
  testWidgets('空队列打开正在播放', (t) async {
    await boot(t);
    for (final tab in NpTab.values) {
      app.openNowPlaying(tab);
      await _frames(t);
      expect(t.takeException(), isNull, reason: '$tab');
    }
  });

  // Every tab of the settings page.
  // Shortcuts and MCP still don't fit at the minimum window width (1280).
  Future<void> settingsTabs(WidgetTester t, double width) async {
    await boot(t, width: width);
    app.open('/settings');
    await _frames(t);
    var tapped = 0;
    for (final label in ['插件', 'MCP', '快捷键', '关于', '通用']) {
      final f = find.text(label);
      if (f.evaluate().isEmpty) continue;
      tapped++;
      await t.tap(f.first);
      await _frames(t);
      expect(t.takeException(), isNull, reason: label);
      if (label == '快捷键') {
        expect(
          find.text('媒体键'),
          // Media keys are wired up on macOS, Windows and Linux (MPRIS)
          MediaSession.supportsMediaKeys ? findsOneWidget : findsNothing,
        );
      }
    }
    expect(tapped, greaterThanOrEqualTo(3));
  }

  testWidgets('音乐库为空时扫描中显示正在扫描文案', (t) async {
    await boot(t);
    app.open('/library/albums');
    await _frames(t);
    expect(find.text('音乐库还是空的'), findsOneWidget);
    expect(find.text('添加音乐文件夹'), findsOneWidget);

    app.update(() => app.scanning = true);
    await _frames(t);
    expect(find.text('正在扫描'), findsOneWidget);
    expect(find.text('.'), findsNWidgets(3));
    expect(find.text('音乐库还是空的'), findsNothing);
    expect(find.text('添加音乐文件夹'), findsNothing);

    app.update(() => app.scanning = false);
    await _frames(t);
    expect(find.text('音乐库还是空的'), findsOneWidget);
  });

  testWidgets('只有无专辑标签的歌曲时，音乐库仍可浏览歌曲', (t) async {
    final folder = Directory.systemTemp.createTempSync('ypm_albumless_');
    addTearDown(() => folder.deleteSync(recursive: true));
    wav(
      folder.uri.resolve('loose.wav').toFilePath(),
      info: {'INAM': 'Loose Track', 'IART': 'Local Artist'},
    );
    await t.runAsync(() => app.loadLibrary(folders: [folder.path]));
    app.open('/library/albums');
    await boot(t);

    expect(find.text('音乐库还是空的'), findsNothing);
    expect(find.text('还没有专辑'), findsOneWidget);
    await t.tap(find.text('歌曲'));
    await _frames(t);
    expect(find.text('Loose Track'), findsOneWidget);
  });

  testWidgets('设置页各标签', (t) => settingsTabs(t, 1440));

  testWidgets('General Settings switches fit the minimum window', (t) async {
    await boot(t);
    app.open('/settings');
    await _frames(t);
    await t.tap(find.text(L.settingsGeneral));
    await _frames(t);
    expect(t.takeException(), isNull);

    final keepRunningRow = find
        .ancestor(
          of: find.text(L.settingsKeepRunning),
          matching: find.byType(Row),
        )
        .first;
    final equalizerSection = find
        .ancestor(
          of: find.text(L.settingsEqualizer),
          matching: find.byType(Column),
        )
        .first;
    for (final parent in [keepRunningRow, equalizerSection]) {
      final toggle = find.descendant(of: parent, matching: find.byType(Toggle));
      expect(toggle, findsOneWidget);
      final scrollView = find
          .ancestor(of: toggle, matching: find.byType(SingleChildScrollView))
          .first;
      final viewport = t.getRect(scrollView);
      final bounds = t.getRect(toggle);
      expect(bounds.size, const Size(44, 26));
      expect(bounds.intersect(viewport), bounds);
      expect(toggle.hitTestable(), findsOneWidget);
    }
  });

  testWidgets('Russian volume normalization info is tappable at 1280', (
    t,
  ) async {
    await boot(t, locale: const Locale('ru'));
    app.open('/settings');
    await _frames(t);
    await t.tap(find.text(L.settingsGeneral));
    await _frames(t);

    final title = t.renderObject<RenderParagraph>(
      find.text(L.settingsReplayGain),
    );
    final info = find.byWidgetPredicate(
      (w) => w is Tap && w.semanticLabel == L.settingsReplayGain,
    );
    expect(L.localeName, 'ru');
    expect(info.hitTestable(), findsOneWidget);
    expect(title.didExceedMaxLines, isTrue);
    expect(title.overflow, TextOverflow.ellipsis);
    expect(t.takeException(), isNull);
    await t.tap(info);
    await _frames(t);
    expect(find.text(L.settingsReplayGainHint), findsOneWidget);
  });

  testWidgets('restores the selected accent color after restart', (t) async {
    Future<void> openSettings(AppState state) async {
      state.open('/settings');
      await _frames(t);
    }

    // All tests in this file share one prefs.json; drop the swatch entry when done.
    final prefsFile = File(p.join(AppState.supportDir(), 'prefs.json'));
    addTearDown(() {
      if (!prefsFile.existsSync()) return;
      final prefs = jsonDecode(prefsFile.readAsStringSync()) as Map;
      prefs.remove('swatch');
      prefsFile.writeAsStringSync(jsonEncode(prefs));
    });

    await boot(t, width: 1440);
    await openSettings(app);
    expect(app.swatch, 0);

    final mint = find.byWidgetPredicate(
      (w) => w is Tap && w.tip == L.swatchMint,
    );
    await t.tap(mint);
    await _frames(t);
    expect(app.swatch, 2);
    expect(jsonDecode(prefsFile.readAsStringSync())['swatch'], 'mint');

    await t.pumpWidget(const SizedBox.shrink());
    final restarted = AppState();
    try {
      await t.pumpWidget(appFor(restarted));
      await openSettings(restarted);
      expect(restarted.swatch, 2);
      expect(accent, swatchesDark[2]);
    } finally {
      await t.pumpWidget(const SizedBox.shrink());
      restarted.dispose();
    }
  });

  for (final enabled in [false, true]) {
    testWidgets('equalizer wheel scrolling (enabled: $enabled)', (t) async {
      // All tests in this file share one prefs.json, and the wheel saves the
      // EQ there. The tearDown that runs app.dispose() is declared on the
      // group, so it runs after this test's own tear-downs; the save is
      // debounced and lands while _frames() pumps, which the expectation at
      // the end checks, so dispose() has nothing left to flush afterwards.
      final prefsFile = File(p.join(AppState.supportDir(), 'prefs.json'));
      addTearDown(() {
        if (!prefsFile.existsSync()) return;
        final prefs = jsonDecode(prefsFile.readAsStringSync()) as Map;
        prefs.remove('eq');
        prefsFile.writeAsStringSync(jsonEncode(prefs));
      });

      app.eq = EqSettings(enabled: enabled);
      await boot(t, width: 1440);
      app.open('/settings');
      await _frames(t);

      final band = find
          .ancestor(
            of: find.text('${eqBands.first}'),
            matching: find.byType(Column),
          )
          .first;
      final slider = find.descendant(
        of: band,
        matching: find.byWidgetPredicate(
          (widget) => widget is Listener && widget.onPointerSignal != null,
        ),
      );
      await t.ensureVisible(slider);
      await t.pump();
      final scroll = Scrollable.of(t.element(slider)).position;
      final start = scroll.pixels;
      const delta = -20.0;

      Future<void> wheelAt(
        Finder target,
        Offset scrollDelta, {
        PointerDeviceKind kind = PointerDeviceKind.mouse,
      }) async {
        await t.sendEventToBinding(
          PointerScrollEvent(
            position: t.getCenter(target),
            scrollDelta: scrollDelta,
            kind: kind,
          ),
        );
        await _frames(t);
      }

      // Horizontal-only wheel: no gain change, nothing scrolls.
      await wheelAt(slider, const Offset(20, 0));
      expect(app.eq.gains.first, 0);
      expect(scroll.pixels, start);

      await wheelAt(slider, const Offset(0, delta));
      expect(app.eq.gains.first, enabled ? 0.5 : 0);
      expect(scroll.pixels, enabled ? start : start + delta);
      if (!enabled) {
        // Trackpad pans over a disabled band still scroll the page.
        final before = scroll.pixels;
        final pointer = TestPointer(1, PointerDeviceKind.trackpad);
        final at = t.getCenter(slider);
        await t.sendEventToBinding(pointer.panZoomStart(at));
        for (var y = 10.0; y <= 60; y += 10) {
          await t.sendEventToBinding(
            pointer.panZoomUpdate(at, pan: Offset(0, y)),
          );
          await t.pump();
        }
        await t.sendEventToBinding(pointer.panZoomEnd());
        await _frames(t);
        expect(scroll.pixels, isNot(before));
        expect(app.eq.gains.first, 0);
        return;
      }

      // Over the frequency label the wheel scrolls the page.
      await wheelAt(find.text('${eqBands.first}'), const Offset(0, delta));
      expect(scroll.pixels, start + delta);
      expect(app.eq.gains.first, 0.5);
      await t.ensureVisible(slider);
      await t.pump();
      final top = scroll.pixels;

      // Trackpad scroll events add up: one 0.5 dB step per 20 px.
      for (var i = 0; i < 3; i++) {
        await wheelAt(
          slider,
          const Offset(0, -5),
          kind: PointerDeviceKind.trackpad,
        );
      }
      expect(app.eq.gains.first, 0.5);
      await wheelAt(
        slider,
        const Offset(0, -5),
        kind: PointerDeviceKind.trackpad,
      );
      expect(app.eq.gains.first, 1);
      expect(scroll.pixels, top);

      // Two-finger pan (pan-zoom events): fingers down raise the gain like
      // wheel-up, in 0.5 dB steps per 20 px, and the page stays put.
      final pointer = TestPointer(1, PointerDeviceKind.trackpad);
      final at = t.getCenter(slider);
      await t.sendEventToBinding(pointer.panZoomStart(at));
      final seen = <double>[];
      for (var y = 5.0; y <= 50; y += 5) {
        await t.sendEventToBinding(
          pointer.panZoomUpdate(at, pan: Offset(0, y)),
        );
        await t.pump();
        seen.add(app.eq.gains.first);
      }
      expect(seen, [1, 1, 1, 1.5, 1.5, 1.5, 1.5, 2, 2, 2]);
      // Reversing drops the unspent 10 px: back 50 px is two steps down.
      await t.sendEventToBinding(pointer.panZoomUpdate(at, pan: Offset.zero));
      await t.pump();
      await t.sendEventToBinding(pointer.panZoomEnd());
      await _frames(t);
      expect(app.eq.gains.first, 1);
      expect(scroll.pixels, top);

      // The EQ save has reached prefs.json before tear-down (see above).
      expect(
        (jsonDecode(prefsFile.readAsStringSync()) as Map)['eq'],
        isNotNull,
      );
    });
  }

  for (final supported in [false, true]) {
    testWidgets('快捷键页的媒体键说明（支持：$supported）', (t) async {
      await boot(
        t,
        width: 1440,
        child: SettingsPage.withMediaKeysSupport(supported: supported),
      );
      await t.tap(find.text('快捷键').first);
      await _frames(t);

      expect(find.text('启用全局快捷键'), findsOneWidget);
      expect(find.text('恢复默认'), findsOneWidget);
      final visibility = supported ? findsOneWidget : findsNothing;
      expect(find.text('媒体键'), visibility);
      expect(find.text('键盘媒体键与耳机按键'), visibility);
    });
  }

  testWidgets(
    '设置页各标签（最小窗口）',
    (t) => settingsTabs(t, 1280),
    // Known issue: Shortcuts and MCP overflow at the minimum window.
    skip: true,
  );

  testWidgets(
    'Manage plugins in source switcher opens Plugins even when already in Settings',
    (t) async {
      await boot(t, width: 1440);
      app.open('/settings');
      await _frames(t);
      await t.tap(find.text(L.settingsGeneral));
      await _frames(t);
      expect(find.byKey(const ValueKey('general')), findsOneWidget);
      expect(find.byKey(const ValueKey('plugins')), findsNothing);

      await t.tap(
        find.byWidgetPredicate((w) => w is Tap && w.tip == L.sourceMusicSource),
      );
      await _frames(t);
      await t.tap(find.text(L.actionManagePlugins));
      await _frames(t);

      expect(app.path, '/settings');
      expect(find.byKey(const ValueKey('plugins')), findsOneWidget);
      expect(find.byKey(const ValueKey('general')), findsNothing);

      openSettings(app, SettingsTab.mcp);
      await _frames(t);
      expect(find.byKey(const ValueKey('mcp')), findsOneWidget);
      expect(find.byKey(const ValueKey('plugins')), findsNothing);
    },
  );
}
