// Search results tabs: hide unsupported categories, avoid querying them, and
// fall back to an available tab when switching to a source with fewer kinds.
import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/local/local_source.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart' show LineTabs;
import 'package:yesplaymusic/pages/search_results.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui.dart' show ScrollEdgeFade;

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _SearchSource extends Source {
  _SearchSource({
    required String id,
    required this.ops,
    List<m.SearchKind> declaredSearchKinds = const [],
    this.unsupportedAtRuntime = const {},
    this.moreTracks = false,
    this.trackCount = 1,
    this.albumCount = 1,
    this.playlistCount = 1,
  }) : info = m.SourceInfo(id: id, name: id, searchKinds: declaredSearchKinds);

  @override
  final m.SourceInfo info;

  @override
  final Set<String> ops;

  final Set<m.SearchKind> unsupportedAtRuntime;
  final bool moreTracks;
  final int trackCount;
  final int albumCount;
  final int playlistCount;
  final List<m.SearchKind> requestedKinds = [];

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int offset = 0,
  }) async {
    requestedKinds.add(kind);
    if (unsupportedAtRuntime.contains(kind)) {
      throw const SourceError(SourceErrorKind.unsupported, 'not supported');
    }
    return switch (kind) {
      m.SearchKind.tracks => m.SearchResult(
        tracks: [
          for (var i = 0; i < (offset == 0 ? trackCount : 1); i++)
            m.Track(
              id: 't-${offset + i}',
              name: 'Song ${offset + i} ($id)',
              source: id,
              artists: const [m.Artist(id: 'a1', name: 'Artist 1')],
              album: const m.Album(id: 'al1', name: 'Album 1'),
              duration: 180000,
            ),
        ],
        more: moreTracks && offset == 0,
        total: moreTracks ? trackCount + 1 : trackCount,
      ),
      m.SearchKind.albums => m.SearchResult(
        albums: [
          for (var i = 0; i < albumCount; i++)
            m.Album(id: 'al$i', name: 'Album ${i + 1} ($id)'),
        ],
        total: albumCount,
      ),
      m.SearchKind.artists => m.SearchResult(
        artists: [m.Artist(id: 'ar1', name: 'Artist 1 ($id)')],
        total: 1,
      ),
      m.SearchKind.playlists => m.SearchResult(
        playlists: [
          for (var i = 0; i < playlistCount; i++)
            m.Playlist(id: 'pl$i', name: 'Playlist ${i + 1} ($id)'),
        ],
        total: playlistCount,
      ),
      m.SearchKind.shows => const m.SearchResult(),
    };
  }
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

void main() {
  setUpAll(prepareEnv);
  setUp(resetSearchTab);

  group('Source.searchKinds', () {
    test('LocalSource supports tracks, albums and artists only', () {
      final local = LocalSource(folders: const [], cacheDir: '');
      expect(local.searchKinds, {
        m.SearchKind.tracks,
        m.SearchKind.albums,
        m.SearchKind.artists,
      });
    });

    test('infers from ops and respects explicit SourceInfo.searchKinds', () {
      final noSearch = _SearchSource(id: 'none', ops: const {Op.stream});
      expect(noSearch.searchKinds, isEmpty);

      final tracksOnly = _SearchSource(
        id: 'tracks',
        ops: const {Op.search, Op.stream},
      );
      expect(tracksOnly.searchKinds, {m.SearchKind.tracks});

      final inferred = _SearchSource(
        id: 'inferred',
        ops: const {Op.search, Op.album, Op.artist},
      );
      expect(inferred.searchKinds, {
        m.SearchKind.tracks,
        m.SearchKind.albums,
        m.SearchKind.artists,
      });

      final declared = _SearchSource(
        id: 'declared',
        ops: const {Op.search, Op.album, Op.artist, Op.playlist},
        declaredSearchKinds: const [m.SearchKind.tracks, m.SearchKind.albums],
      );
      expect(declared.searchKinds, {m.SearchKind.tracks, m.SearchKind.albums});

      final parsed = m.SourceInfo.fromJson({
        'id': 'p',
        'name': 'P',
        'searchKinds': ['tracks', 'unknown', 'albums', 'tracks'],
      });
      expect(parsed.searchKinds, [m.SearchKind.tracks, m.SearchKind.albums]);
    });
  });

  group('SearchResults tabs', () {
    Future<AppState> boot(WidgetTester t, List<Source> sources) async {
      t.view.physicalSize = const Size(1280, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final app = AppState()..clearQueue();
      addTearDown(app.dispose);
      for (final s in sources) {
        app.sources.add(s);
      }
      app.setSource(sources.first.id);
      await t.pumpWidget(appFor(app));
      await _frames(t);
      return app;
    }

    Future<void> searchFor(WidgetTester t, AppState app, String query) async {
      app.open('/search');
      await _frames(t);
      await t.enterText(find.byType(EditableText), query);
      await t.testTextInput.receiveAction(TextInputAction.done);
      await _frames(t);
    }

    testWidgets('hides unsupported playlist tab and skips querying it', (
      t,
    ) async {
      final localLike = _SearchSource(
        id: 'local_like',
        ops: const {Op.search, Op.album, Op.artist, Op.stream},
      );
      final app = await boot(t, [localLike]);
      await searchFor(t, app, 'hello');

      expect(t.takeException(), isNull);
      final tabs = t.widget<LineTabs>(find.byType(LineTabs));
      expect(tabs.items.map((e) => e.$1).toList(), ['全部', '歌曲', '专辑', '歌手']);
      expect(tabs.selected, 0);
      expect(localLike.requestedKinds, [
        m.SearchKind.tracks,
        m.SearchKind.albums,
        m.SearchKind.artists,
      ]);
      expect(localLike.requestedKinds, isNot(contains(m.SearchKind.playlists)));
    });

    testWidgets(
      'falls back to default tab when switching from playlist tab to source without playlists',
      (t) async {
        final full = _SearchSource(
          id: 'full',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
        );
        final noPlaylist = _SearchSource(
          id: 'no_playlist',
          ops: const {Op.search, Op.album, Op.artist, Op.stream},
        );
        final app = await boot(t, [full, noPlaylist]);
        await searchFor(t, app, 'test');

        // Select the Playlists tab on the full source.
        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('歌单')),
        );
        await _frames(t);
        expect(t.widget<LineTabs>(find.byType(LineTabs)).selected, 4);
        expect(find.text('Playlist 1 (full)'), findsOneWidget);

        // Switch to a source that doesn't support playlist search and return to search.
        app.setSource('no_playlist');
        app.open('/search');
        await _frames(t);

        expect(t.takeException(), isNull);
        final tabs = t.widget<LineTabs>(find.byType(LineTabs));
        expect(tabs.items.map((e) => e.$1).toList(), ['全部', '歌曲', '专辑', '歌手']);
        expect(tabs.selected, 0);
        expect(find.text('Song 0 (no_playlist)'), findsOneWidget);
        expect(
          noPlaylist.requestedKinds,
          isNot(contains(m.SearchKind.playlists)),
        );
      },
    );

    testWidgets('keeps active tab when new source also supports it', (t) async {
      final full = _SearchSource(
        id: 'full',
        ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
      );
      final noPlaylist = _SearchSource(
        id: 'no_playlist',
        ops: const {Op.search, Op.album, Op.artist, Op.stream},
      );
      final app = await boot(t, [full, noPlaylist]);
      await searchFor(t, app, 'album_test');

      await t.tap(
        find.descendant(of: find.byType(LineTabs), matching: find.text('专辑')),
      );
      await _frames(t);
      expect(t.widget<LineTabs>(find.byType(LineTabs)).selected, 2);

      app.setSource('no_playlist');
      app.open('/search');
      await _frames(t);

      final tabs = t.widget<LineTabs>(find.byType(LineTabs));
      expect(tabs.items.map((e) => e.$1).toList(), ['全部', '歌曲', '专辑', '歌手']);
      expect(tabs.selected, 2);
      expect(find.text('Album 1 (no_playlist)'), findsOneWidget);
    });

    testWidgets(
      'single-kind source shows only that tab, falls back cleanly, and paginates',
      (t) async {
        final full = _SearchSource(
          id: 'full',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
        );
        final tracksOnly = _SearchSource(
          id: 'tracks_only',
          ops: const {Op.search, Op.stream},
          moreTracks: true,
        );
        final app = await boot(t, [full, tracksOnly]);
        await searchFor(t, app, 'solo');

        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('歌单')),
        );
        await _frames(t);

        app.setSource('tracks_only');
        app.open('/search');
        await _frames(t);

        expect(t.takeException(), isNull);
        final tabs = t.widget<LineTabs>(find.byType(LineTabs));
        expect(tabs.items.map((e) => e.$1).toList(), ['歌曲']);
        expect(tabs.selected, 0);
        expect(tracksOnly.requestedKinds, [m.SearchKind.tracks]);
        expect(find.text('Song 0 (tracks_only)'), findsOneWidget);

        // Pagination still works on the single-kind tab.
        await t.tap(find.text('加载更多'));
        await _frames(t);
        expect(find.text('Song 1 (tracks_only)'), findsOneWidget);
      },
    );

    testWidgets('builds only the visible slice of a long song category', (
      t,
    ) async {
      final source = _SearchSource(
        id: 'lazy_songs',
        ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
        trackCount: 120,
      );
      final app = await boot(t, [source]);
      await searchFor(t, app, 'lazy');

      await t.tap(
        find.descendant(of: find.byType(LineTabs), matching: find.text('歌曲')),
      );
      await _frames(t);

      expect(t.takeException(), isNull);
      expect(find.text('Song 0 (lazy_songs)'), findsOneWidget);
      expect(find.text('Song 119 (lazy_songs)'), findsNothing);
      expect(t.widgetList(find.textContaining('Song ')).length, lessThan(40));
    });

    testWidgets(
      'album category lays out responsively without building all cards',
      (t) async {
        final source = _SearchSource(
          id: 'lazy_albums',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
          albumCount: 160,
        );
        final app = await boot(t, [source]);
        await searchFor(t, app, 'lazy');

        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('专辑')),
        );
        await _frames(t);

        expect(t.takeException(), isNull);
        expect(find.text('Album 1 (lazy_albums)'), findsOneWidget);
        expect(find.text('Album 160 (lazy_albums)'), findsNothing);
        expect(
          t.widgetList(find.textContaining('Album ')).length,
          lessThan(100),
        );

        t.view.physicalSize = const Size(900, 800);
        await _frames(t);
        expect(t.takeException(), isNull);
        expect(find.text('Album 1 (lazy_albums)'), findsOneWidget);
      },
    );

    testWidgets(
      'hides tab when source throws SourceErrorKind.unsupported at runtime',
      (t) async {
        final full = _SearchSource(
          id: 'full',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
        );
        final runtimeNoPlaylist = _SearchSource(
          id: 'runtime_no_pl',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
          unsupportedAtRuntime: const {m.SearchKind.playlists},
        );
        final app = await boot(t, [full, runtimeNoPlaylist]);
        await searchFor(t, app, 'subsonic');

        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('歌单')),
        );
        await _frames(t);

        app.setSource('runtime_no_pl');
        app.open('/search');
        await _frames(t);

        expect(t.takeException(), isNull);
        final tabs = t.widget<LineTabs>(find.byType(LineTabs));
        expect(tabs.items.map((e) => e.$1).toList(), ['全部', '歌曲', '专辑', '歌手']);
        expect(tabs.selected, 0);
      },
    );

    testWidgets(
      'row hover highlight stays inside scroll viewport without left clipping',
      (t) async {
        final source = _SearchSource(
          id: 'hover_bounds',
          ops: const {Op.search, Op.album, Op.artist, Op.playlist, Op.stream},
          trackCount: 8,
          albumCount: 10,
          playlistCount: 6,
        );
        final app = await boot(t, [source]);
        await searchFor(t, app, 'oriens');

        final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
        addTearDown(mouse.removePointer);
        await mouse.addPointer(location: Offset.zero);

        Future<void> expectGutterHover(Finder rowFinder, Offset target) async {
          await mouse.moveTo(target);
          await t.pump();
          await t.pump(const Duration(milliseconds: 250));
          final color =
              (t.widget<AnimatedContainer>(rowFinder).decoration!
                      as ShapeDecoration)
                  .color;
          expect(color, P.surface);
        }

        final tabsRect = t.getRect(find.byType(LineTabs));
        final fadeAllRect = t.getRect(find.byType(ScrollEdgeFade));
        final scrollAllRect = t.getRect(
          find.byWidgetPredicate((w) => w is SingleChildScrollView),
        );

        final allSongFinder = find
            .ancestor(
              of: find.text('Song 0 (hover_bounds)'),
              matching: find.byType(AnimatedContainer),
            )
            .first;
        final allSongRect = t.getRect(allSongFinder);
        expect(allSongRect.left, closeTo(tabsRect.left - 8, 0.5));
        expect(allSongRect.left, greaterThanOrEqualTo(scrollAllRect.left));
        expect(allSongRect.left, greaterThanOrEqualTo(fadeAllRect.left));
        await expectGutterHover(
          allSongFinder,
          Offset(allSongRect.left + 3, allSongRect.center.dy),
        );

        final allPlFinder = find
            .ancestor(
              of: find.text('Playlist 1 (hover_bounds)'),
              matching: find.byType(AnimatedContainer),
            )
            .first;
        final allPlRect = t.getRect(allPlFinder);
        expect(allPlRect.right, closeTo(tabsRect.right + 8, 0.5));
        expect(allPlRect.right, lessThanOrEqualTo(scrollAllRect.right));
        expect(allPlRect.right, lessThanOrEqualTo(fadeAllRect.right));
        await expectGutterHover(
          allPlFinder,
          Offset(allPlRect.right - 3, allPlRect.center.dy),
        );

        // Single-category tracks tab.
        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('歌曲')),
        );
        await _frames(t);
        final listSongsRect = t.getRect(find.byType(ListView));
        final catSongFinder = find
            .ancestor(
              of: find.text('Song 0 (hover_bounds)'),
              matching: find.byType(AnimatedContainer),
            )
            .first;
        final catSongRect = t.getRect(catSongFinder);
        expect(catSongRect.left, closeTo(tabsRect.left - 8, 0.5));
        expect(catSongRect.right, closeTo(tabsRect.right + 8, 0.5));
        expect(catSongRect.left, greaterThanOrEqualTo(listSongsRect.left));
        expect(catSongRect.right, lessThanOrEqualTo(listSongsRect.right));
        await expectGutterHover(
          catSongFinder,
          Offset(catSongRect.left + 3, catSongRect.center.dy),
        );

        // Single-category playlists tab.
        await t.tap(
          find.descendant(of: find.byType(LineTabs), matching: find.text('歌单')),
        );
        await _frames(t);
        final listPlRect = t.getRect(find.byType(ListView));
        final catPlFinder = find
            .ancestor(
              of: find.text('Playlist 1 (hover_bounds)'),
              matching: find.byType(AnimatedContainer),
            )
            .first;
        final catPlRect = t.getRect(catPlFinder);
        expect(catPlRect.left, closeTo(tabsRect.left - 8, 0.5));
        expect(catPlRect.left, greaterThanOrEqualTo(listPlRect.left));
        await expectGutterHover(
          catPlFinder,
          Offset(catPlRect.left + 3, catPlRect.center.dy),
        );
      },
    );
  });
}
