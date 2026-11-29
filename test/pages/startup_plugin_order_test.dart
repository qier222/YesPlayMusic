import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/home_skeleton.dart';
import 'package:yesplaymusic/pages/plugin_ui.dart' show SourceIcon;
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';

import '../music/local_source_test.dart' show wav;
import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _FakePlugin extends Source {
  _FakePlugin({required String id, required this.ops, this.albumName})
    : info = m.SourceInfo(id: id, name: id);

  @override
  final m.SourceInfo info;

  @override
  final Set<String> ops;

  final String? albumName;

  @override
  Future<m.Browse> home() async => const m.Browse(
    sections: [
      m.Section(
        title: '推荐歌曲',
        tracks: [
          m.Track(
            id: 't1',
            name: '插件首页歌曲',
            source: 'homePlugin',
            artists: [m.Artist(id: 'a1', name: '插件歌手')],
            duration: 180000,
          ),
        ],
      ),
    ],
  );

  @override
  Future<m.SearchResult> library(m.SearchKind kind, {int offset = 0}) async {
    if (offset > 0) return const m.SearchResult();
    if (kind == m.SearchKind.albums && albumName != null) {
      return m.SearchResult(
        albums: [
          m.Album(
            id: 'pal1',
            name: albumName!,
            artists: const [m.Artist(id: 'pa1', name: 'Plugin Artist')],
            released: '2024-01-01',
          ),
        ],
      );
    }
    if (kind == m.SearchKind.tracks) {
      return m.SearchResult(
        tracks: [
          m.Track(
            id: 'pt1',
            name: 'Plugin Song',
            source: info.id,
            artists: const [m.Artist(id: 'pa1', name: 'Plugin Artist')],
            album: m.Album(id: 'pal1', name: albumName ?? 'Plugin Album'),
            duration: 180000,
          ),
        ],
      );
    }
    return const m.SearchResult();
  }
}

Future<void> _frames(WidgetTester t, [int count = 10]) async {
  for (var i = 0; i < count; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

void _writePrefs(Map<String, Object?> patch) {
  final f = File(p.join(AppState.supportDir(), 'prefs.json'));
  f.parent.createSync(recursive: true);
  final existing = f.existsSync()
      ? (jsonDecode(f.readAsStringSync()) as Map).cast<String, Object?>()
      : <String, Object?>{};
  f.writeAsStringSync(jsonEncode({...existing, ...patch}));
}

void _clearStartupPrefs() {
  final f = File(p.join(AppState.supportDir(), 'prefs.json'));
  if (!f.existsSync()) return;
  final prefs = (jsonDecode(f.readAsStringSync()) as Map)
      .cast<String, Object?>();
  prefs.remove('source');
  prefs.remove('start');
  f.writeAsStringSync(jsonEncode(prefs));
}

PageTransitionSwitcher _pageHostSwitcher(WidgetTester t) =>
    t.widget<PageTransitionSwitcher>(
      find
          .descendant(
            of: find.byType(PageHost),
            matching: find.byType(PageTransitionSwitcher),
          )
          .first,
    );

/// Number of page subtrees currently stacked inside [PageHost]'s [PageTransitionSwitcher]
/// (> 1 means a source/page transition animation is actively running).
int _pageHostActivePages(WidgetTester t) {
  final switcher = find
      .descendant(
        of: find.byType(PageHost),
        matching: find.byType(PageTransitionSwitcher),
      )
      .first;
  final stack = t.widget<Stack>(
    find.descendant(of: switcher, matching: find.byType(Stack)).first,
  );
  return stack.children.length;
}

void main() {
  setUpAll(prepareEnv);
  tearDown(_clearStartupPrefs);

  Future<AppState> bootWithPrefs(
    WidgetTester t, {
    required String source,
    required String start,
  }) async {
    _writePrefs({'source': source, 'start': start});
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final app = AppState()..clearQueue();
    addTearDown(app.dispose);
    await t.pumpWidget(appFor(app));
    await _frames(t, 4);
    return app;
  }

  testWidgets('有首页插件启动：加载期间不闪本地图标，就绪后不重播 320ms 切源动画，主动切源保留动画', (t) async {
    final app = await bootWithPrefs(t, source: 'homePlugin', start: '/home');

    // Pending plugin load: avatar is a placeholder (no local SourceIcon),
    // PageHost is already keyed to the chosen plugin, and HomeSkeleton is shown.
    expect(app.pendingPluginSource, isTrue);
    expect(find.byType(SourceIcon), findsNothing);
    expect(find.byKey(const ValueKey('pending')), findsOneWidget);
    expect(find.byType(HomeSkeleton), findsOneWidget);
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/home#homePlugin'));

    // Plugin finishes loading: PageHost key stays stable, no 320ms transition plays.
    app.update(() {
      app.sources.add(_FakePlugin(id: 'homePlugin', ops: {Op.home}));
      app.pluginsLoaded = true;
    });
    await t.pump(const Duration(milliseconds: 100));
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/home#homePlugin'));
    expect(_pageHostActivePages(t), 1);

    await _frames(t);
    expect(find.byKey(const ValueKey('pending')), findsNothing);
    final avatarIcon = t.widget<SourceIcon>(find.byType(SourceIcon));
    expect(avatarIcon.id, 'homePlugin');
    expect(find.text('插件首页歌曲'), findsOneWidget);

    // User manually switches to local source: PageHost plays the 320ms transition.
    app.setSource('local');
    await t.pump(const Duration(milliseconds: 100));
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#local'));
    expect(_pageHostActivePages(t), 2);
  });

  testWidgets('纯音乐库插件启动：加载期间不闪本地音乐库或扫描状态，就绪后直接展示插件音乐库', (t) async {
    final folder = Directory.systemTemp.createTempSync('ypm_startup_local_');
    addTearDown(() => folder.deleteSync(recursive: true));
    wav(
      folder.uri.resolve('local.wav').toFilePath(),
      info: {
        'INAM': 'Local Song',
        'IART': 'Local Artist',
        'IPRD': 'Local Album',
      },
    );

    final app = await bootWithPrefs(
      t,
      source: 'libOnly',
      start: '/library/albums',
    );

    // Simulate local scanning running before plugins load: must not show local scanning text.
    app.update(() => app.scanning = true);
    await _frames(t, 2);
    expect(find.text('正在加载…'), findsOneWidget);
    expect(find.text('正在扫描'), findsNothing);
    expect(find.text('音乐库还是空的'), findsNothing);
    expect(find.byType(SourceIcon), findsNothing);
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#libOnly'));

    // Local library finishes before plugins load: must still not show local album!
    await t.runAsync(() => app.loadLibrary(folders: [folder.path]));
    await _frames(t, 2);
    expect(app.hasLibrary, isTrue);
    expect(app.library, isNull);
    expect(find.text('Local Album'), findsNothing);
    expect(find.text('正在加载…'), findsOneWidget);

    // Library-only plugin finishes loading: key stays stable (no 320ms transition)
    // and plugin album is displayed directly.
    app.update(() {
      app.sources.add(
        _FakePlugin(
          id: 'libOnly',
          ops: {Op.library},
          albumName: 'Plugin Album',
        ),
      );
      app.pluginsLoaded = true;
    });
    await t.pump(const Duration(milliseconds: 100));
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#libOnly'));
    expect(_pageHostActivePages(t), 1);

    await _frames(t);
    expect(find.text('Plugin Album'), findsOneWidget);
    expect(find.text('Local Album'), findsNothing);
    expect(t.widget<SourceIcon>(find.byType(SourceIcon)).id, 'libOnly');
  });

  testWidgets('插件缺失回退本地：加载结束后干净回退到本地音乐库与本地图标', (t) async {
    final folder = Directory.systemTemp.createTempSync('ypm_startup_fallback_');
    addTearDown(() => folder.deleteSync(recursive: true));
    wav(
      folder.uri.resolve('local.wav').toFilePath(),
      info: {
        'INAM': 'Fallback Song',
        'IART': 'Fallback Artist',
        'IPRD': 'Fallback Local Album',
      },
    );

    final app = await bootWithPrefs(
      t,
      source: 'uninstalled',
      start: '/library/albums',
    );
    await t.runAsync(() => app.loadLibrary(folders: [folder.path]));
    await _frames(t, 2);

    // Still waiting for plugins: placeholder avatar and loading library.
    expect(find.byType(SourceIcon), findsNothing);
    expect(find.text('正在加载…'), findsOneWidget);
    expect(find.text('Fallback Local Album'), findsNothing);

    // Plugin load finishes without the saved plugin: falls back cleanly to local.
    app.update(() => app.pluginsLoaded = true);
    await _frames(t);
    expect(app.pendingPluginSource, isFalse);
    expect(app.localMode, isTrue);
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#local'));
    expect(t.widget<SourceIcon>(find.byType(SourceIcon)).id, 'local');
    expect(find.text('Fallback Local Album'), findsOneWidget);
  });

  testWidgets('纯本地模式启动：立即显示本地图标与本地扫描/音乐库，不阻塞等待插件', (t) async {
    final app = await bootWithPrefs(
      t,
      source: 'local',
      start: '/library/albums',
    );

    expect(app.pluginsLoaded, isFalse);
    expect(app.pendingPluginSource, isFalse);
    expect(find.byKey(const ValueKey('pending')), findsNothing);
    expect(t.widget<SourceIcon>(find.byType(SourceIcon)).id, 'local');
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#local'));
    expect(find.text('音乐库还是空的'), findsOneWidget);

    app.update(() => app.scanning = true);
    await _frames(t, 2);
    expect(find.text('正在扫描'), findsOneWidget);

    // When plugins finish loading, local mode does not replay a source-switch transition.
    app.update(() => app.pluginsLoaded = true);
    await t.pump(const Duration(milliseconds: 100));
    expect(_pageHostSwitcher(t).child.key, const ValueKey('/library#local'));
    expect(_pageHostActivePages(t), 1);
  });
}
