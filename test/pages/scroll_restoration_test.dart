import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart' show LineTabs;
import 'package:yesplaymusic/pages/search_results.dart' show resetSearchTab;
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

m.Track _remoteTrack(int i) => m.Track(
  id: 't$i',
  name: 'Track $i',
  source: 'demo',
  artists: const [m.Artist(id: 'a1', name: 'Artist')],
  album: const m.Album(id: 'al1', name: 'Album'),
  duration: 180000,
);

class _RestoreSource extends Source {
  @override
  final info = const m.SourceInfo(id: 'demo', name: 'Demo');

  @override
  Set<String> get ops => const {
    Op.home,
    Op.browse,
    Op.search,
    Op.playlist,
    Op.album,
    Op.artist,
  };

  @override
  Future<m.Browse> home() async => m.Browse(
    sections: [
      m.Section(
        title: 'Shelf',
        style: 'shelf',
        playlists: [
          for (var i = 0; i < 22; i++) m.Playlist(id: 'pl$i', name: 'List $i'),
        ],
      ),
      m.Section(
        title: 'Songs',
        tracks: [for (var i = 0; i < 60; i++) _remoteTrack(i)],
      ),
    ],
  );

  @override
  Future<m.Browse> browse(String page) async => m.Browse(
    tabs: [
      m.Choice(
        title: 'Featured',
        page: 'featured',
        selected: page.isEmpty || page == 'featured',
      ),
      m.Choice(title: 'Genres', page: 'genres', selected: page == 'genres'),
    ],
    sections: [
      m.Section(
        title: page == 'genres' ? 'Genres Content' : 'Featured Content',
        tracks: [for (var i = 0; i < 60; i++) _remoteTrack(i)],
      ),
    ],
  );

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int offset = 0,
  }) async => switch (kind) {
    m.SearchKind.tracks => m.SearchResult(
      tracks: [for (var i = 0; i < 42; i++) _remoteTrack(i)],
      total: 42,
    ),
    m.SearchKind.albums => m.SearchResult(
      albums: [
        for (var i = 0; i < 18; i++) m.Album(id: 'al$i', name: 'Album $i'),
      ],
      total: 18,
    ),
    m.SearchKind.artists => const m.SearchResult(
      artists: [m.Artist(id: 'a1', name: 'Artist')],
      total: 1,
    ),
    m.SearchKind.playlists => m.SearchResult(
      playlists: [
        for (var i = 0; i < 8; i++) m.Playlist(id: 'pl$i', name: 'List $i'),
      ],
      total: 8,
    ),
    m.SearchKind.shows => const m.SearchResult(),
  };

  @override
  Future<m.Playlist> playlist(String id) async => m.Playlist(
    id: id,
    name: 'Playlist $id',
    owner: 'Demo',
    tracks: [for (var i = 0; i < 64; i++) _remoteTrack(i)],
    trackCount: 64,
  );

  @override
  Future<m.AlbumPage> album(String id) async => m.AlbumPage(
    album: m.Album(id: id, name: 'Album $id'),
    tracks: [for (var i = 0; i < 30; i++) _remoteTrack(i)],
  );
}

class _LibraryApp extends AppState {
  void fill() {
    library.tracks = [
      for (var i = 0; i < 120; i++)
        Track(
          title: 'Song ${'$i'.padLeft(3, '0')}',
          artist: 'Artist',
          cover: '',
          seconds: 180,
          added: DateTime(2026, 1, 1).add(Duration(minutes: i)),
        ),
    ];
    library.playlists = [
      for (var i = 0; i < 32; i++) m.Playlist(id: 'pl$i', name: 'Playlist $i'),
    ];
    library.albums = [
      for (var i = 0; i < 12; i++)
        Album(
          id: 'local-album-$i',
          title: 'Local Album $i',
          artist: 'Artist',
          cover: '',
          year: 2020 + i,
          spine: 48,
        ),
    ];
  }

  @override
  final SourceLibrary library = SourceLibrary();
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Finder _restoredVertical() => find.byWidgetPredicate((w) {
  if (w is SingleChildScrollView) {
    return w.scrollDirection == Axis.vertical &&
        w.controller is RestoredScrollController;
  }
  if (w is ListView) {
    return w.scrollDirection == Axis.vertical &&
        w.controller is RestoredScrollController;
  }
  return false;
});

Finder _restoredHorizontal() => find.byWidgetPredicate(
  (w) =>
      w is SingleChildScrollView &&
      w.scrollDirection == Axis.horizontal &&
      w.controller is RestoredScrollController,
);

ScrollController _controller(WidgetTester t, Finder finder) {
  expect(finder, findsOneWidget);
  final w = t.widget(finder);
  return switch (w) {
    SingleChildScrollView() => w.controller!,
    ListView() => w.controller!,
    _ => throw StateError('unexpected scrollable type: ${w.runtimeType}'),
  };
}

Future<void> _jump(
  WidgetTester t,
  ScrollController controller,
  double offset,
) async {
  controller.jumpTo(offset);
  await t.pump();
}

Future<AppState> _bootRemote(WidgetTester t) async {
  t.view.physicalSize = const Size(1280, 800);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final app = AppState()..clearQueue();
  addTearDown(app.dispose);
  app.sources.add(_RestoreSource());
  app.setSource('demo');
  await t.pumpWidget(appFor(app));
  await _frames(t);
  return app;
}

Future<void> _search(WidgetTester t, String query) async {
  await t.enterText(find.byType(EditableText), query);
  await t.testTextInput.receiveAction(TextInputAction.done);
  await _frames(t);
}

Future<void> _searchTab(WidgetTester t, String label) async {
  await t.tap(
    find.descendant(of: find.byType(LineTabs), matching: find.text(label)),
  );
  await _frames(t);
}

void main() {
  setUpAll(prepareEnv);
  setUp(resetSearchTab);

  testWidgets(
    'home vertical and horizontal shelf positions survive away and back',
    (t) async {
      final app = await _bootRemote(t);
      expect(app.path, '/home');

      final vertical = _controller(t, _restoredVertical());
      final horizontal = _controller(t, _restoredHorizontal());
      expect(vertical.position.maxScrollExtent, greaterThan(300));
      expect(horizontal.position.maxScrollExtent, greaterThan(240));
      await _jump(t, vertical, 300);
      await _jump(t, horizontal, 240);

      app.open('/library/songs');
      await _frames(t);
      app.back();
      await _frames(t);

      expect(_controller(t, _restoredVertical()).offset, closeTo(300, 0.5));
      expect(_controller(t, _restoredHorizontal()).offset, closeTo(240, 0.5));
      expect(t.takeException(), isNull);
    },
  );

  testWidgets('discover restores its selected tab and vertical position', (
    t,
  ) async {
    final app = await _bootRemote(t);
    app.open('/discover');
    await _frames(t);
    expect(find.text('Featured Content'), findsOneWidget);

    await t.tap(find.text('Genres'));
    await _frames(t);
    expect(find.text('Genres Content'), findsOneWidget);
    await _jump(t, _controller(t, _restoredVertical()), 260);

    app.open('/settings');
    await _frames(t);
    app.back();
    await _frames(t);

    expect(find.text('Genres Content'), findsOneWidget);
    expect(_controller(t, _restoredVertical()).offset, closeTo(260, 0.5));
    expect(t.takeException(), isNull);
  });

  testWidgets('search positions are isolated by query and result tab', (
    t,
  ) async {
    final app = await _bootRemote(t);
    app.open('/search');
    await _frames(t);
    await _search(t, 'alpha');

    await _searchTab(t, '歌曲');
    await _jump(t, _controller(t, _restoredVertical()), 320);

    await _searchTab(t, '专辑');
    expect(_controller(t, _restoredVertical()).offset, 0);
    await _jump(t, _controller(t, _restoredVertical()), 80);

    await _searchTab(t, '歌曲');
    expect(_controller(t, _restoredVertical()).offset, closeTo(320, 0.5));

    await _search(t, 'beta');
    expect(_controller(t, _restoredVertical()).offset, 0);
    await _jump(t, _controller(t, _restoredVertical()), 75);

    await _search(t, 'alpha');
    expect(t.widget<LineTabs>(find.byType(LineTabs)).selected, 1);
    expect(_controller(t, _restoredVertical()).offset, closeTo(320, 0.5));

    await _searchTab(t, '专辑');
    expect(_controller(t, _restoredVertical()).offset, closeTo(80, 0.5));
    expect(t.takeException(), isNull);
  });

  testWidgets('library song and playlist positions are keyed by tab and sort', (
    t,
  ) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final app = _LibraryApp()
      ..clearQueue()
      ..fill()
      ..setSource('local');
    addTearDown(app.dispose);
    await t.pumpWidget(appFor(app));
    await _frames(t);

    app.open('/library/songs');
    await _frames(t);
    final songs = t.widget<ListView>(find.byType(ListView)).controller!;
    expect(songs.position.maxScrollExtent, greaterThan(500));
    await _jump(t, songs, 500);

    app.update(() => app.songSort = LibrarySongSort.title);
    await _frames(t);
    expect(songs.offset, 0);
    await _jump(t, songs, 160);

    app.update(() => app.songSortDescending = true);
    await _frames(t);
    expect(songs.offset, 0);
    await _jump(t, songs, 260);

    app.update(() => app.songSortDescending = false);
    await _frames(t);
    expect(songs.offset, closeTo(160, 0.5));

    app.update(() => app.songSortDescending = true);
    await _frames(t);
    expect(songs.offset, closeTo(260, 0.5));

    app.update(() {
      app.songSort = LibrarySongSort.added;
      app.songSortDescending = false;
    });
    await _frames(t);
    expect(songs.offset, closeTo(500, 0.5));

    app.replace('/library/playlists');
    await _frames(t);
    final playlists = t.widget<GridView>(find.byType(GridView)).controller!;
    expect(playlists.offset, 0);
    await _jump(t, playlists, 240);

    app.replace('/library/songs');
    await _frames(t);
    expect(
      t.widget<ListView>(find.byType(ListView)).controller!.offset,
      closeTo(500, 0.5),
    );

    app.replace('/library/playlists');
    await _frames(t);
    expect(
      t.widget<GridView>(find.byType(GridView)).controller!.offset,
      closeTo(240, 0.5),
    );

    app.open('/settings');
    await _frames(t);
    app.open('/library/playlists');
    await _frames(t);
    final reentered = t.widget<GridView>(find.byType(GridView)).controller!;
    expect(reentered.offset, closeTo(240, 0.5));
    expect(t.takeException(), isNull);
  });

  testWidgets(
    'library album shelf position survives opening an album and back',
    (t) async {
      t.view.physicalSize = const Size(1280, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final app = _LibraryApp()
        ..clearQueue()
        ..fill()
        ..setSource('local');
      addTearDown(app.dispose);
      await t.pumpWidget(appFor(app));
      await _frames(t);

      app.open('/library/albums');
      await _frames(t);
      for (var i = 0; i < 4; i++) {
        await t.sendKeyEvent(LogicalKeyboardKey.arrowRight);
        await t.pump(const Duration(milliseconds: 650));
      }
      final selected = app.shelfId;
      expect(selected, isNotEmpty);

      app.open(AppState.albumRoute(selected));
      await _frames(t);
      expect(app.path, startsWith('/album/'));
      app.back();
      await _frames(t);

      expect(app.path, '/library/albums');
      expect(app.shelfId, selected);
      expect(
        find.text('Local Album ${selected.split('-').last}'),
        findsWidgets,
      );
      expect(t.takeException(), isNull);
    },
  );

  testWidgets('playlist track positions are keyed by playlist id', (t) async {
    final app = await _bootRemote(t);
    app.open('/playlist/@demo/pl1');
    await _frames(t);
    final first = t.widget<ListView>(find.byType(ListView)).controller!;
    expect(first.position.maxScrollExtent, greaterThan(500));
    await _jump(t, first, 500);

    app.open('/playlist/@demo/pl2');
    await _frames(t);
    final second = t.widget<ListView>(find.byType(ListView)).controller!;
    expect(second.offset, 0);
    await _jump(t, second, 140);

    app.back();
    await _frames(t);
    expect(
      t.widget<ListView>(find.byType(ListView)).controller!.offset,
      closeTo(500, 0.5),
    );

    app.forward();
    await _frames(t);
    expect(
      t.widget<ListView>(find.byType(ListView)).controller!.offset,
      closeTo(140, 0.5),
    );
    expect(t.takeException(), isNull);
  });

  testWidgets('stale offsets clamp safely when content is shorter', (t) async {
    final store = ScrollRestorationStore();
    const key = 'short-page';
    store.writeOffset(key, 1000);
    await t.pumpWidget(
      WidgetsApp(
        color: const Color(0xFF000000),
        builder: (_, _) => Center(
          child: SizedBox(
            width: 300,
            height: 300,
            child: RestoredSingleChildScrollView(
              store: store,
              restorationKey: key,
              child: const SizedBox(height: 100),
            ),
          ),
        ),
      ),
    );
    await _frames(t);

    final scroll = t.widget<SingleChildScrollView>(
      find.byType(SingleChildScrollView),
    );
    expect(scroll.controller!.offset, 0);
    expect(t.takeException(), isNull);
  });

  test('restoration store evicts least recently used entries', () {
    final store = ScrollRestorationStore(maxEntries: 2);
    store.writeOffset('a', 1);
    store.writeOffset('b', 2);
    store.writeOffset('c', 3);
    expect(store.offset('a'), isNull);
    expect(store.offset('b'), 2);
    expect(store.offset('c'), 3);

    store.writeValue('va', 1);
    store.writeValue('vb', 2);
    store.writeValue('vc', 3);
    expect(store.value('va'), isNull);
    expect(store.value('vb'), 2);
    expect(store.value('vc'), 3);
  });
}
