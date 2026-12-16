import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/cache/image_cache.dart';
import 'package:yesplaymusic/cache/requests.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui/icons.dart';
import 'package:yesplaymusic/ui/tap.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

List<LibraryArtist> artists(int count) => [
  for (var i = 0; i < count; i++)
    LibraryArtist(
      id: 'artist-$i',
      name: 'Listed Artist $i',
      cover: 'artist-avatar-$i',
      route: '/artist/@local/artist-$i',
      weight: count - i,
    ),
];

/// Liked songs only (no library op), so the artist list is pieced together from
/// track credits.
class _DemoSource extends Source {
  _DemoSource();

  @override
  final info = const m.SourceInfo(id: 'demo', name: 'Demo');

  int artistCalls = 0;
  final artistIds = <String>[];

  @override
  Set<String> get ops => {Op.liked, Op.artist};

  @override
  Future<m.TrackPage> liked({int offset = 0}) async => offset > 0
      ? const m.TrackPage(tracks: [], more: false)
      : const m.TrackPage(
          tracks: [
            m.Track(
              id: 't1',
              name: '歌 1',
              source: 'demo',
              artists: [m.Artist(id: 'z1', name: '知澜')],
              album: m.Album(
                id: 'c1',
                name: '专 1',
                imageUrl: 'https://example.com/c1.jpg',
              ),
              duration: 180000,
            ),
            m.Track(
              id: 't2',
              name: '歌 2',
              source: 'demo',
              artists: [m.Artist(id: 'w1', name: '王菀之')],
              album: m.Album(
                id: 'c2',
                name: '专 2',
                imageUrl: 'https://example.com/c2.jpg',
              ),
              duration: 180000,
            ),
            m.Track(
              id: 't3',
              name: '歌 3',
              source: 'demo',
              artists: [m.Artist(id: 'a1', name: '周杰倫')],
              album: m.Album(
                id: 'c3',
                name: '专 3',
                imageUrl: 'https://example.com/c3.jpg',
              ),
              duration: 180000,
            ),
            m.Track(
              id: 't4',
              name: '歌 4',
              source: 'demo',
              artists: [m.Artist(id: 'a2', name: 'Avatar Artist')],
              album: m.Album(
                id: 'c4',
                name: '专 4',
                imageUrl: 'https://example.com/c4.jpg',
              ),
              duration: 180000,
            ),
            m.Track(
              id: 't5',
              name: '歌 5',
              source: 'demo',
              artists: [
                m.Artist(
                  id: 'a2',
                  name: 'Avatar Artist',
                  imageUrl: 'https://example.com/track-avatar.jpg',
                ),
              ],
              album: m.Album(
                id: 'c5',
                name: '专 5',
                imageUrl: 'https://example.com/c5.jpg',
              ),
              duration: 180000,
            ),
          ],
          more: false,
        );

  @override
  Future<m.ArtistPage> artist(String id) {
    artistCalls++;
    artistIds.add(id);
    return Future.value(
      m.ArtistPage(
        artist: m.Artist(
          id: id,
          name: '周杰倫',
          imageUrl: 'https://example.com/avatar-$id.jpg',
        ),
        tracks: const [],
        albums: const [],
      ),
    );
  }
}

class _LibrarySource extends Source {
  _LibrarySource(String id, this.artists)
    : info = m.SourceInfo(id: id, name: id);

  @override
  final m.SourceInfo info;

  final List<m.Artist> artists;

  @override
  Set<String> get ops => {Op.library};

  @override
  Future<m.SearchResult> library(m.SearchKind kind, {int offset = 0}) async =>
      kind == m.SearchKind.artists
      ? m.SearchResult(artists: artists)
      : const m.SearchResult();
}

void main() {
  setUpAll(prepareEnv);

  Future<(WidgetTester, _LibraryApp)> pumpArtists(
    WidgetTester tester,
    List<LibraryArtist> list,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.artists = list;
    await tester.pumpWidget(
      appFor(
        app,
        locale: const Locale('en'),
        child: const LibraryPage(tab: 'artists'),
      ),
    );
    await tester.pump();
    return (tester, app);
  }

  testWidgets(
    'large artist list builds rows lazily and keeps decoding covers at display size',
    (tester) async {
      final (_, _) = await pumpArtists(tester, artists(1000));

      expect(find.text('Listed Artist 0'), findsOneWidget);
      expect(find.text('Listed Artist 999'), findsNothing);
      final mounted = find.textContaining('Listed Artist').evaluate().length;
      expect(mounted, greaterThan(0));
      expect(
        mounted,
        lessThan(100),
        reason: 'a 1000-artist list must not instantiate every row',
      );

      final images = tester.widgetList<Image>(find.byType(Image)).toList();
      expect(images, isNotEmpty);
      expect(images.where((image) => image.image is ResizeImage), isNotEmpty);
      expect(
        images.where((image) => image.image is FileImage),
        isEmpty,
        reason: 'library artwork should be decoded at its display size',
      );
      expect(tester.takeException(), isNull);

      final scrollable = tester.state<ScrollableState>(
        find.byType(Scrollable).first,
      );
      scrollable.position.jumpTo(scrollable.position.maxScrollExtent);
      await tester.pump();

      expect(find.text('Listed Artist 999'), findsOneWidget);
      expect(find.text('Listed Artist 0'), findsNothing);
      expect(
        find.textContaining('Listed Artist').evaluate().length,
        lessThan(100),
        reason: 'scrolling must replace rows instead of accumulating them',
      );
      expect(tester.takeException(), isNull);

      // Return to the top: keyed rows must find their original index rather than
      // reusing a recycled row for another artist.
      scrollable.position.jumpTo(0);
      await tester.pump();
      expect(find.text('Listed Artist 0'), findsOneWidget);
      expect(find.text('Listed Artist 999'), findsNothing);
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets('tapping an artist row opens its artist page', (tester) async {
    final (_, app) = await pumpArtists(tester, artists(20));
    final before = app.path;

    await tester.tap(find.text('Listed Artist 1'));
    await tester.pump();

    expect(app.path, '/artist/@local/artist-1');
    expect(app.path, isNot(before));
    expect(tester.takeException(), isNull);
  });

  testWidgets('empty artist list keeps the empty state', (tester) async {
    await pumpArtists(tester, const []);

    expect(find.text('No artists yet'), findsOneWidget);
    expect(find.text('Go to Search'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('artists still loading keeps the loading notice', (tester) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.loading.add('artists');

    await tester.pumpWidget(
      appFor(
        app,
        locale: const Locale('en'),
        child: const LibraryPage(tab: 'artists'),
      ),
    );
    await tester.pump();

    expect(find.text('Loading…'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  group('artwork', () {
    late AppState app;
    late _DemoSource source;
    var appDisposed = false;

    void disposeApp() {
      if (appDisposed) return;
      app.dispose();
      appDisposed = true;
    }

    setUp(() {
      appDisposed = false;
      app = AppState();
      app.clearQueue();
      source = _DemoSource();
      app.sources.add(source);
      app.setSource('demo');
      addTearDown(disposeApp);
    });

    Future<void> pumpArtistsTab(WidgetTester tester) async {
      tester.view.physicalSize = const Size(1440, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(appFor(app));
      app.open('/library/artists');
      for (var i = 0; i < 10; i++) {
        await tester.pump(const Duration(milliseconds: 100));
      }
    }

    Finder row(String name) =>
        find.ancestor(of: find.text(name), matching: find.byType(Tap)).first;

    /// The network cover provider of an artist row; null when it has none.
    DiskCachedImage? coverOf(WidgetTester tester, String name) {
      for (final img in tester.widgetList<Image>(
        find.descendant(of: row(name), matching: find.byType(Image)),
      )) {
        ImageProvider p = img.image;
        if (p is ResizeImage) p = p.imageProvider;
        if (p is DiskCachedImage) return p;
      }
      return null;
    }

    testWidgets('封面加载失败或未完成时显示占位图标，不沿用别行的图', (tester) async {
      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      for (final name in ['知澜', '王菀之']) {
        final covers = tester
            .widgetList<Image>(
              find.descendant(of: row(name), matching: find.byType(Image)),
            )
            .where((i) {
              ImageProvider p = i.image;
              if (p is ResizeImage) p = p.imageProvider;
              return p is DiskCachedImage;
            })
            .toList();
        expect(covers, hasLength(1));
        expect(covers.single.gaplessPlayback, isFalse);
        // example.com is unreachable in tests: the cover ends on the placeholder,
        // never on another row's artwork.
        expect(
          find.descendant(
            of: row(name),
            matching: find.byWidgetPredicate(
              (w) => w is Ico && w.name == 'music' && w.size == 18,
            ),
          ),
          findsOneWidget,
        );
      }
    });

    testWidgets('可见行按需加载真实艺人头像', (tester) async {
      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      expect(source.artistCalls, greaterThan(0));
      expect(coverOf(tester, '周杰倫')?.url, 'https://example.com/avatar-a1.jpg');
    });

    testWidgets('已缓存的艺人头像优先于专辑封面', (tester) async {
      await app.getData(DataReq.artist('demo', 'a1'));
      expect(source.artistCalls, 1);

      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      expect(source.artistIds.where((id) => id == 'a1'), hasLength(1));
      expect(coverOf(tester, '周杰倫')?.url, 'https://example.com/avatar-a1.jpg');
    });

    testWidgets('从歌曲派生艺人时保留后续出现的头像', (tester) async {
      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      expect(
        coverOf(tester, 'Avatar Artist')?.url,
        'https://example.com/track-avatar.jpg',
      );
    });

    testWidgets('id 0 按普通 id 处理', (tester) async {
      app.sources.add(
        _LibrarySource('library', const [
          m.Artist(id: '0', name: 'Zero Artist'),
        ]),
      );
      app.setSource('library');

      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      expect(app.library!.artists.single.id, '0');
      expect(tester.widget<Tap>(row('Zero Artist')).onTap, isNotNull);
      disposeApp();
    });

    testWidgets('重复艺人合并时保留首个名字和后续头像', (tester) async {
      app.sources.add(
        _LibrarySource('library', const [
          m.Artist(id: 'a1', name: 'First Name'),
          m.Artist(
            id: 'a1',
            name: 'Later Name',
            imageUrl: 'https://example.com/later-avatar.jpg',
          ),
        ]),
      );
      app.setSource('library');

      await pumpArtistsTab(tester);
      expect(tester.takeException(), isNull);
      expect(app.library!.artists, hasLength(1));
      expect(app.library!.artists.single.name, 'First Name');
      expect(
        coverOf(tester, 'First Name')?.url,
        'https://example.com/later-avatar.jpg',
      );
      disposeApp();
    });
  });
}
