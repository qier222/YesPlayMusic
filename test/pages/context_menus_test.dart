import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/search_results.dart' show resetSearchTab;
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui/menu.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _FakeEngine implements PlaybackEngine {
  @override
  void Function(Duration)? onPosition, onDuration;
  @override
  void Function(bool)? onPlaying;
  @override
  void Function()? onCompleted;
  @override
  void Function(String)? onError;
  @override
  void Function(String key)? onAdvanced;
  @override
  String? queuedKey;
  @override
  Duration get duration => Duration.zero;
  @override
  Future<void> open(
    m.AudioStream s, {
    required String key,
    bool play = true,
    Duration? start,
    String rg = 'no',
    double gainDb = 0,
  }) async {}
  @override
  Future<void> queueNext(
    m.AudioStream s, {
    required String key,
    String rg = 'no',
    double gainDb = 0,
  }) async {}
  @override
  Future<void> dropQueued() async {}
  @override
  Future<void> setReplayGain(String rg, double gainDb) async {}
  @override
  Future<void> setEq(EqSettings s) async {}
  @override
  Future<void> play() async {}
  @override
  Future<void> pause() async {}
  @override
  Future<void> seek(Duration d) async {}
  @override
  Future<Duration> readDuration() async => Duration.zero;
  @override
  Future<void> setVolume(double v) async {}
  @override
  Future<void> setFade(double f) async {}
  @override
  Future<void> stop() async {}
  @override
  Future<void> dispose() async {}
}

class _MenuTestSource extends Source {
  _MenuTestSource({this.homeSections = const []});

  final List<m.Section> homeSections;

  @override
  m.SourceInfo get info => const m.SourceInfo(id: 'demo', name: 'Demo');

  @override
  Set<String> get ops => const {
    Op.home,
    Op.search,
    Op.library,
    Op.album,
    Op.artist,
    Op.playlist,
    Op.playlists,
    Op.savedAlbums,
    Op.saveAlbum,
    Op.savePlaylist,
    Op.followArtist,
    Op.profile,
  };

  final List<(String, bool)> saveAlbumCalls = [];
  final List<(String, bool)> savePlaylistCalls = [];
  final List<(String, bool)> followArtistCalls = [];

  static const _track = m.Track(
    id: 't1',
    name: 'Track One',
    source: 'demo',
    artists: [m.Artist(id: 'ar1', name: 'Artist One')],
    album: m.Album(id: 'al1', name: 'Album One'),
    duration: 200000,
  );

  static const _album = m.Album(
    id: 'al1',
    name: 'Album One',
    artists: [m.Artist(id: 'ar1', name: 'Artist One')],
    released: '2024-01-01',
    trackCount: 1,
  );

  static const _artist = m.Artist(id: 'ar1', name: 'Artist One');
  static const _similarArtist = m.Artist(id: 'ar2', name: 'Similar Artist');

  static const _playlist = m.Playlist(
    id: 'pl1',
    name: 'Chill Mix',
    owner: 'Curator',
    trackCount: 1,
    saved: true,
    tracks: [_track],
  );

  @override
  Future<m.Browse> home() async => m.Browse(sections: homeSections);

  @override
  Future<m.SearchResult> library(m.SearchKind kind, {int offset = 0}) async =>
      switch (kind) {
        m.SearchKind.tracks => const m.SearchResult(tracks: [_track]),
        m.SearchKind.albums => const m.SearchResult(albums: [_album]),
        m.SearchKind.artists => const m.SearchResult(artists: [_artist]),
        _ => const m.SearchResult(),
      };

  @override
  Future<List<m.Album>> savedAlbums({int offset = 0}) async =>
      offset == 0 ? const [_album] : const [];

  @override
  Future<List<m.Playlist>> playlists() async => const [_playlist];

  @override
  Future<m.AlbumPage> album(String id) async =>
      const m.AlbumPage(album: _album, tracks: [_track]);

  @override
  Future<m.ArtistPage> artist(String id) async => m.ArtistPage(
    artist: id == 'ar2' ? _similarArtist : _artist,
    tracks: const [_track],
    albums: const [_album],
    related: const [_similarArtist],
  );

  @override
  Future<m.Playlist> playlist(String id) async => _playlist;

  @override
  Future<m.Profile> profile() async => const m.Profile(
    name: 'Listener',
    topArtists: [(artist: _artist, plays: 42)],
    playlists: [_playlist],
  );

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int offset = 0,
  }) async => switch (kind) {
    m.SearchKind.tracks => const m.SearchResult(tracks: [_track], total: 1),
    m.SearchKind.albums => const m.SearchResult(albums: [_album], total: 1),
    m.SearchKind.artists => const m.SearchResult(artists: [_artist], total: 1),
    m.SearchKind.playlists => const m.SearchResult(
      playlists: [
        m.Playlist(
          id: 'pl-search',
          name: 'Search Mix',
          owner: 'DJ',
          trackCount: 5,
        ),
      ],
      total: 1,
    ),
    m.SearchKind.shows => const m.SearchResult(),
  };

  @override
  Future<void> saveAlbum(String id, bool on) async =>
      saveAlbumCalls.add((id, on));

  @override
  Future<void> savePlaylist(String id, bool on) async =>
      savePlaylistCalls.add((id, on));

  @override
  Future<void> followArtist(String id, bool on) async =>
      followArtistCalls.add((id, on));
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 12; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

Future<void> _rightClick(WidgetTester t, Finder finder) async {
  await t.tap(finder, buttons: kSecondaryMouseButton);
  await _settle(t);
}

void main() {
  setUpAll(prepareEnv);
  setUp(resetSearchTab);
  tearDown(closeMenu);

  Future<AppState> boot(WidgetTester t, _MenuTestSource src) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final prevFactory = AppState.engineFactory;
    AppState.engineFactory = _FakeEngine.new;
    addTearDown(() => AppState.engineFactory = prevFactory);
    final app = AppState()..clearQueue();
    addTearDown(app.dispose);
    app.sources.add(src);
    app.setSource(src.id);
    await t.pumpWidget(appFor(app));
    await _settle(t);
    return app;
  }

  testWidgets(
    'library playlists, albums, and artists support right-click menus',
    (t) async {
      final src = _MenuTestSource();
      final app = await boot(t, src);

      // 1. Library -> Playlists
      app.open('/library/playlists');
      await _settle(t);
      expect(find.text('Chill Mix'), findsOneWidget);

      await _rightClick(t, find.text('Chill Mix'));
      expect(menuOwner.value, isNotNull);
      expect(find.text('播放'), findsOneWidget);
      expect(find.text('随机播放'), findsOneWidget);
      expect(find.text('取消收藏'), findsOneWidget);

      await t.tap(find.text('播放'));
      await _settle(t);
      expect(menuOwner.value, isNull);
      expect(app.queueFrom, 'playlist:demo/pl1');

      // Unsave from playlist context menu
      await _rightClick(t, find.text('Chill Mix'));
      await t.tap(find.text('取消收藏'));
      await _settle(t);
      expect(src.savePlaylistCalls, [('pl1', false)]);

      // 2. Library -> Albums
      app.open('/library/albums');
      await _settle(t);
      expect(find.text('Album One'), findsOneWidget);

      await _rightClick(t, find.text('Album One'));
      expect(menuOwner.value, isNotNull);
      expect(find.text('播放'), findsOneWidget);
      expect(find.text('查看艺人'), findsOneWidget);
      await t.tap(find.text('播放'));
      await _settle(t);
      expect(app.queueFrom, 'album:@demo/al1');

      // 3. Library -> Artists
      app.open('/library/artists');
      await _settle(t);
      expect(find.text('Artist One'), findsWidgets);

      await _rightClick(t, find.text('Artist One').first);
      expect(menuOwner.value, isNotNull);
      expect(find.text('播放'), findsWidgets);
      expect(find.text('随机播放'), findsWidgets);
      expect(find.text('查看艺人'), findsOneWidget);

      await t.tap(find.text('播放').last);
      await _settle(t);
      expect(app.queueFrom, 'artist:demo/ar1');

      // Navigate via artist context menu
      await _rightClick(t, find.text('Artist One').first);
      await t.tap(find.text('查看艺人').last);
      await _settle(t);
      expect(app.path, '/artist/@demo/ar1');
    },
  );

  testWidgets(
    'search results albums, artists, and playlists support right-click menus',
    (t) async {
      final src = _MenuTestSource();
      final app = await boot(t, src);

      app.open('/search');
      await _settle(t);
      await t.enterText(find.byType(EditableText), 'one');
      await t.testTextInput.receiveAction(TextInputAction.done);
      await _settle(t);

      // Album card right-click -> save album
      await _rightClick(t, find.text('Album One').last);
      expect(find.text('收藏专辑'), findsOneWidget);
      await t.tap(find.text('收藏专辑'));
      await _settle(t);
      expect(src.saveAlbumCalls, [('al1', true)]);

      // Artist row right-click -> follow then unfollow
      await _rightClick(t, find.text('Artist One').last);
      expect(find.text('关注'), findsWidgets);
      await t.tap(find.text('关注').last);
      await _settle(t);
      expect(src.followArtistCalls, [('ar1', true)]);

      await _rightClick(t, find.text('Artist One').last);
      expect(find.text('取消关注'), findsOneWidget);
      await t.tap(find.text('取消关注').last);
      await _settle(t);
      expect(src.followArtistCalls, [('ar1', true), ('ar1', false)]);

      // Playlist row right-click -> save playlist
      await _rightClick(t, find.text('Search Mix'));
      expect(find.text('收藏歌单'), findsOneWidget);
      await t.tap(find.text('收藏歌单'));
      await _settle(t);
      expect(src.savePlaylistCalls, [('pl-search', true)]);
      await t.pump(const Duration(seconds: 2));
    },
  );

  testWidgets(
    'artist page albums and similar artists support right-click menus',
    (t) async {
      final src = _MenuTestSource();
      final app = await boot(t, src);

      app.open('/artist/@demo/ar1');
      await _settle(t);

      // Latest release card (first Album One)
      await _rightClick(t, find.text('Album One').first);
      expect(find.text('播放'), findsWidgets);
      await t.tap(find.text('播放').last);
      await _settle(t);
      expect(app.queueFrom, 'album:@demo/al1');

      // Discography album card (last Album One)
      await t.ensureVisible(find.text('Album One').last);
      await _settle(t);
      await _rightClick(t, find.text('Album One').last);
      expect(find.text('收藏专辑'), findsOneWidget);
      await t.tap(find.text('收藏专辑').last);
      await _settle(t);
      expect(src.saveAlbumCalls, [('al1', true)]);

      // Similar artist card
      await t.ensureVisible(find.text('Similar Artist'));
      await _settle(t);
      await _rightClick(t, find.text('Similar Artist'));
      expect(find.text('查看艺人'), findsOneWidget);
      await t.tap(find.text('查看艺人'));
      await _settle(t);
      expect(app.path, '/artist/@demo/ar2');
    },
  );

  testWidgets(
    'home shelf, grid, charts, and fallback cards support right-click menus',
    (t) async {
      final src = _MenuTestSource(
        homeSections: const [
          m.Section(
            title: 'Featured Shelf',
            style: 'shelf',
            playlists: [
              m.Playlist(id: 'pl-shelf', name: 'Shelf Mix', owner: 'Editor'),
            ],
            albums: [
              m.Album(
                id: 'al-shelf',
                name: 'Shelf Album',
                artists: [m.Artist(id: 'ar1', name: 'Artist One')],
              ),
            ],
            artists: [m.Artist(id: 'ar-shelf', name: 'Shelf Artist')],
          ),
          m.Section(
            title: 'Top Charts',
            style: 'charts',
            playlists: [
              m.Playlist(id: 'pl-chart', name: 'Hot Chart', subtitle: 'Daily'),
            ],
          ),
          m.Section(
            title: 'Discover Grid',
            style: 'grid',
            playlists: [m.Playlist(id: 'pl-grid', name: 'Grid Mix')],
            albums: [m.Album(id: 'al-grid', name: 'Grid Album')],
            artists: [m.Artist(id: 'ar-grid', name: 'Grid Artist')],
          ),
          m.Section(
            title: 'Fallback Section',
            playlists: [m.Playlist(id: 'pl-fb', name: 'Fallback Mix')],
            albums: [m.Album(id: 'al-fb', name: 'Fallback Album')],
            artists: [m.Artist(id: 'ar-fb', name: 'Fallback Artist')],
          ),
        ],
      );
      final app = await boot(t, src);

      app.open('/home');
      await _settle(t);

      // Shelf playlist, album, artist
      await _rightClick(t, find.text('Shelf Mix'));
      expect(find.text('收藏歌单'), findsOneWidget);
      await t.tap(find.text('播放').last);
      await _settle(t);
      expect(app.queueFrom, 'playlist:demo/pl-shelf');

      await _rightClick(t, find.text('Shelf Album'));
      expect(find.text('收藏专辑'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Shelf Artist'));
      expect(find.text('查看艺人'), findsOneWidget);
      closeMenu();
      await _settle(t);

      // Chart card
      await t.ensureVisible(find.text('Hot Chart'));
      await _settle(t);
      await _rightClick(t, find.text('Hot Chart'));
      expect(find.text('收藏歌单'), findsOneWidget);
      await t.tap(find.text('播放').last);
      await _settle(t);
      expect(app.queueFrom, 'playlist:demo/pl-chart');

      // Grid cards
      await t.ensureVisible(find.text('Grid Mix'));
      await _settle(t);
      await _rightClick(t, find.text('Grid Mix'));
      expect(find.text('收藏歌单'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Grid Album'));
      expect(find.text('收藏专辑'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Grid Artist'));
      expect(find.text('查看艺人'), findsOneWidget);
      closeMenu();
      await _settle(t);

      // Fallback remote cards
      await t.ensureVisible(find.text('Fallback Album'));
      await _settle(t);
      await _rightClick(t, find.text('Fallback Album'));
      expect(find.text('收藏专辑'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Fallback Mix'));
      expect(find.text('收藏歌单'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Fallback Artist'));
      expect(find.text('查看艺人'), findsOneWidget);
      closeMenu();
      await _settle(t);
    },
  );

  testWidgets(
    'profile page top artist and playlists support right-click menus',
    (t) async {
      final src = _MenuTestSource();
      final app = await boot(t, src);

      app.open('/profile');
      await _settle(t);

      await _rightClick(t, find.text('Artist One'));
      expect(find.text('查看艺人'), findsOneWidget);
      closeMenu();
      await _settle(t);

      await _rightClick(t, find.text('Chill Mix'));
      expect(find.text('播放'), findsOneWidget);
      expect(find.text('随机播放'), findsOneWidget);
      closeMenu();
      await _settle(t);
    },
  );
}
