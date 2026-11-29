import 'dart:async';

import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/menus.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart';
import 'package:yesplaymusic/pages/playlist.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _ManageSource extends Source {
  @override
  final info = const m.SourceInfo(id: 'manage', name: 'Manage');

  var opSet = {
    Op.playlists,
    Op.playlist,
    Op.renamePlaylist,
    Op.deletePlaylist,
    Op.removeFromPlaylist,
    Op.movePlaylistTrack,
    Op.like,
  };

  @override
  Set<String> get ops => opSet;

  var failRename = false;
  var failDelete = false;
  var failMove = false;
  var failRemove = false;
  final renamed = <(String, String)>[];
  final deleted = <String>[];
  final removed = <(String, List<String>)>[];
  final moves = <(String, int, int)>[];
  Completer<void>? moveGate;

  @override
  Future<void> renamePlaylist(String id, String name) async {
    if (failRename) throw const SourceError(SourceErrorKind.failed, 'offline');
    renamed.add((id, name));
  }

  @override
  Future<void> deletePlaylist(String id) async {
    if (failDelete) throw const SourceError(SourceErrorKind.failed, 'offline');
    deleted.add(id);
  }

  @override
  Future<void> removeFromPlaylist(String id, List<String> trackIds) async {
    if (failRemove) throw const SourceError(SourceErrorKind.failed, 'offline');
    removed.add((id, List.of(trackIds)));
  }

  @override
  Future<void> movePlaylistTrack(String id, int from, int to) async {
    moves.add((id, from, to));
    final gate = moveGate;
    if (gate != null) await gate.future;
    if (failMove) throw const SourceError(SourceErrorKind.failed, 'offline');
  }
}

Track _track(String id, String title, [String album = 'Album']) => Track.of(
  m.Track(
    id: id,
    name: title,
    source: 'manage',
    duration: 180000,
    album: m.Album(id: 'al', name: album),
  ),
);

PlaylistData _data(List<Track> tracks) => PlaylistData(
  name: 'Mine',
  owner: 'Tester',
  description: '',
  cover: '',
  editable: 'p1',
  source: 'manage',
  rows: [for (final t in tracks) (track: t, added: '')],
);

List<String> _labels(MenuSpec spec) => [
  for (final group in spec.groups)
    for (final item in group) item.label,
];

Future<BuildContext> _menuContext(WidgetTester tester, AppState app) async {
  late BuildContext ctx;
  await tester.pumpWidget(
    appFor(
      app,
      child: Builder(
        builder: (context) {
          ctx = context;
          return const SizedBox();
        },
      ),
    ),
  );
  return ctx;
}

void main() {
  setUpAll(prepareEnv);

  testWidgets('library playlist menu exposes rename/delete only when editable '
      'and supported', (tester) async {
    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final ctx = await _menuContext(tester, app);
    const pl = m.Playlist(id: 'p1', name: 'Mine', mine: true);

    final labels = _labels(remotePlaylistMenu(ctx, 'manage', pl));
    expect(labels, contains('重命名歌单'));
    expect(labels, contains('删除歌单'));

    src.opSet = src.opSet.difference({Op.renamePlaylist, Op.deletePlaylist});
    expect(
      _labels(remotePlaylistMenu(ctx, 'manage', pl)),
      isNot(contains('重命名歌单')),
    );
    expect(
      _labels(remotePlaylistMenu(ctx, 'manage', pl)),
      isNot(contains('删除歌单')),
    );

    const fixed = m.Playlist(id: 'p1', name: 'Mine', mine: true, fixed: true);
    expect(
      _labels(remotePlaylistMenu(ctx, 'manage', fixed)),
      isNot(contains('重命名歌单')),
    );
  });

  test('rename and delete report success and failure', () async {
    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);

    expect(await app.renamePlaylist('manage', 'p1', 'New'), isTrue);
    expect(src.renamed, [('p1', 'New')]);

    src.failRename = true;
    expect(await app.renamePlaylist('manage', 'p1', 'Newer'), isFalse);
    expect(src.renamed, hasLength(1));

    final route = AppState.remoteRoute('playlist', 'manage', 'p1');
    app.go(route);
    expect(app.path, route);
    expect(await app.deletePlaylist('manage', 'p1', 'New'), isTrue);
    expect(src.deleted, ['p1']);
    expect(app.path, isNot(route));

    src.failDelete = true;
    expect(await app.deletePlaylist('manage', 'p2', 'Other'), isFalse);
    expect(src.deleted, hasLength(1));
  });

  testWidgets('rename dialog updates the visible playlist title', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [_track('t1', 'Alpha')];
    final page = Navigator(
      onGenerateRoute: (_) => PageRouteBuilder(
        pageBuilder: (_, _, _) => PlaylistPage(data: _data(tracks)),
      ),
    );
    await tester.pumpWidget(appFor(app, child: page));
    await tester.pump(const Duration(milliseconds: 500));

    final more = find.byWidgetPredicate((w) => w is RoundBtn && w.tip == '更多');
    expect(more, findsOneWidget);
    await tester.tap(more);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(find.text('重命名歌单'));
    await tester.pump(const Duration(milliseconds: 300));

    await tester.enterText(find.byType(EditableText).last, 'Renamed');
    await tester.tap(find.text('确定'));
    await tester.pump(const Duration(milliseconds: 500));
    await tester.runAsync(() async {});

    expect(src.renamed, [('p1', 'Renamed')]);
    expect(find.text('Renamed'), findsWidgets);
    await tester.pump(const Duration(seconds: 2));
    expect(tester.takeException(), isNull);
  });

  testWidgets('delete requires confirmation and success/failure are honored', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [_track('t1', 'Alpha')];
    final page = Navigator(
      onGenerateRoute: (_) => PageRouteBuilder(
        pageBuilder: (_, _, _) => PlaylistPage(data: _data(tracks)),
      ),
    );
    await tester.pumpWidget(appFor(app, child: page));
    await tester.pump(const Duration(milliseconds: 500));

    Future<void> openDelete() async {
      await tester.tap(
        find.byWidgetPredicate((w) => w is RoundBtn && w.tip == '更多'),
      );
      await tester.pump(const Duration(milliseconds: 300));
      await tester.tap(find.text('删除歌单'));
      await tester.pump(const Duration(milliseconds: 300));
    }

    await openDelete();
    expect(find.text('删除「Mine」？'), findsOneWidget);
    await tester.tap(find.text('取消'));
    await tester.pump(const Duration(milliseconds: 300));
    expect(src.deleted, isEmpty);

    await openDelete();
    src.failDelete = true;
    await tester.tap(find.text('删除歌单').last);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.runAsync(() async {});
    expect(src.deleted, isEmpty);
    expect(find.text('Mine'), findsWidgets);

    await openDelete();
    src.failDelete = false;
    await tester.tap(find.text('删除歌单').last);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.runAsync(() async {});
    expect(src.deleted, ['p1']);
    await tester.pump(const Duration(seconds: 2));
    expect(tester.takeException(), isNull);
  });

  testWidgets('drag reorder uses final target index and remains stable', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [
      _track('t1', 'Alpha'),
      _track('t2', 'Beta'),
      _track('t3', 'Gamma'),
      _track('t4', 'Delta'),
    ];
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 500));

    double top(String title) => tester.getTopLeft(find.text(title).first).dy;
    final before = [top('Alpha'), top('Beta'), top('Gamma'), top('Delta')];
    expect(before[0], lessThan(before[1]));
    expect(before[1], lessThan(before[2]));

    final handles = find.byType(ReorderableDragStartListener);
    expect(handles, findsNWidgets(4));
    await tester.drag(handles.first, const Offset(0, 170));
    await tester.pump(const Duration(milliseconds: 600));
    await tester.runAsync(() async {});

    expect(src.moves, [('p1', 0, 2)]);
    expect(top('Beta'), lessThan(top('Alpha')));
    expect(top('Alpha'), lessThan(top('Delta')));

    // Simulate a stale detail refresh with the original rows: the local order
    // override must keep the user's reordered list visible.
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 300));
    expect(top('Beta'), lessThan(top('Alpha')));
    expect(tester.takeException(), isNull);
  });

  testWidgets('reorder is disabled while filtered or sorted', (tester) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [_track('t1', 'Alpha'), _track('t2', 'Beta')];
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.byType(ReorderableDragStartListener), findsNWidgets(2));

    await tester.tap(find.text('标题 A-Z'));
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(ReorderableDragStartListener), findsNothing);

    await tester.tap(find.text('默认'));
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(ReorderableDragStartListener), findsNWidgets(2));

    await tester.enterText(find.byType(EditableText).first, 'Alpha');
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(ReorderableDragStartListener), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('failed move rolls back the optimistic row order', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource()
      ..moveGate = Completer<void>()
      ..failMove = true;
    app.sources.add(src);
    final tracks = [
      _track('t1', 'Alpha'),
      _track('t2', 'Beta'),
      _track('t3', 'Gamma'),
    ];
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 500));

    double top(String title) => tester.getTopLeft(find.text(title).first).dy;
    await tester.drag(
      find.byType(ReorderableDragStartListener).first,
      const Offset(0, 112),
    );
    await tester.pump(const Duration(milliseconds: 400));
    expect(src.moves, [('p1', 0, 1)]);
    expect(top('Beta'), lessThan(top('Alpha')));

    src.moveGate!.completeError(
      const SourceError(SourceErrorKind.failed, 'offline'),
    );
    await tester.runAsync(() async {});
    await tester.pump(const Duration(milliseconds: 400));
    expect(top('Alpha'), lessThan(top('Beta')));
    await tester.pump(const Duration(seconds: 2));
    expect(tester.takeException(), isNull);
  });

  testWidgets('playlist does not expose multi-select or batch actions', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [_track('t1', 'Alpha'), _track('t2', 'Beta')];
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 500));

    bool selectionButton(Widget w) =>
        w is IconBtn && (w.tip == '选择' || w.tip == '完成');
    expect(find.byWidgetPredicate(selectionButton), findsNothing);
    expect(find.textContaining('已选'), findsNothing);
    expect(
      find.byWidgetPredicate((w) => w is IconBtn && w.tip == '加入播放队列'),
      findsNothing,
    );

    final queueLength = app.queue.length;
    await tester.tap(find.text('Alpha').first);
    await tester.pump(const Duration(milliseconds: 300));
    expect(app.queue.length, queueLength);
    expect(find.textContaining('已选'), findsNothing);
    expect(src.removed, isEmpty);
    expect(tester.takeException(), isNull);
  });

  testWidgets('single-row context menu removal still removes one track', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final src = _ManageSource();
    app.sources.add(src);
    final tracks = [_track('t1', 'Alpha'), _track('t2', 'Beta')];
    await tester.pumpWidget(
      appFor(app, child: PlaylistPage(data: _data(tracks))),
    );
    await tester.pump(const Duration(milliseconds: 500));

    await tester.tap(find.text('Beta').first, buttons: kSecondaryMouseButton);
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(find.text('从歌单中删除'));
    await tester.pump(const Duration(milliseconds: 300));
    await tester.runAsync(() async {});

    expect(src.removed, hasLength(1));
    expect(src.removed.single.$1, 'p1');
    expect(src.removed.single.$2, ['t2']);
    expect(find.text('Beta'), findsNothing);
    expect(find.text('Alpha'), findsOneWidget);
    await tester.pump(const Duration(seconds: 2));
    expect(tester.takeException(), isNull);
  });
}
