// Browser-side Source implementation that forwards all Source ops to the
// desktop WebUI server (/api/source/<id>/<op>) and streams audio via /api/stream.

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../music/models.dart';
import '../music/source.dart';

class WebRemoteSource extends Source {
  WebRemoteSource({required this.info, required this.ops, this.baseUrl = ''});

  @override
  final SourceInfo info;

  @override
  final Set<String> ops;

  /// Base URL prefix (empty on same-origin browser, e.g. http://127.0.0.1:27232 in tests).
  final String baseUrl;

  Future<Object?> _call(
    String op, [
    Map<String, Object?> args = const {},
  ]) async {
    final uri = Uri.parse(
      '$baseUrl/api/source/${Uri.encodeComponent(id)}/${Uri.encodeComponent(op)}',
    );
    final res = await http.post(
      uri,
      headers: const {'content-type': 'application/json'},
      body: jsonEncode(args),
    );
    final decoded = jsonDecode(res.body);
    if (decoded is Map) {
      if (decoded['ok'] == true) {
        return decoded['data'];
      }
      final kindName = decoded['kind'] as String?;
      final reason =
          '${decoded['reason'] ?? decoded['error'] ?? 'Request failed'}';
      final kind = SourceErrorKind.values.firstWhere(
        (k) => k.name == kindName,
        orElse: () => SourceErrorKind.failed,
      );
      throw SourceError(kind, reason);
    }
    throw SourceError(SourceErrorKind.failed, 'HTTP ${res.statusCode}');
  }

  Map<String, dynamic> _asMap(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : const <String, dynamic>{};

  List<dynamic> _asList(Object? v) => v is List ? v : const [];

  @override
  Future<Account?> account() async {
    final v = await _call(Op.account);
    return v is Map ? Account.fromJson(v.cast<String, dynamic>()) : null;
  }

  @override
  Future<Profile> profile() async =>
      Profile.fromJson(_asMap(await _call(Op.profile)));

  @override
  Future<Browse> home() async => Browse.fromJson(_asMap(await _call(Op.home)));

  @override
  Future<Browse> browse(String page) async =>
      Browse.fromJson(_asMap(await _call(Op.browse, {'page': page})));

  @override
  Future<SearchResult> search(
    String query,
    SearchKind kind, {
    int offset = 0,
  }) async => SearchResult.fromJson(
    _asMap(
      await _call(Op.search, {
        'query': query,
        'kind': kind.name,
        'offset': offset,
      }),
    ),
  );

  @override
  Future<List<String>> suggest(String query) async => [
    for (final x in _asList(await _call(Op.suggest, {'query': query}))) '$x',
  ];

  @override
  Future<List<HotSearch>> hotSearches() async =>
      HotSearch.listFrom(await _call(Op.hotSearches));

  @override
  Future<SearchResult> library(SearchKind kind, {int offset = 0}) async =>
      SearchResult.fromJson(
        _asMap(await _call(Op.library, {'kind': kind.name, 'offset': offset})),
      );

  @override
  Future<List<Track>> recent() async => [
    for (final x in _asList(await _call(Op.recent)))
      if (x is Map) Track.fromJson(x.cast<String, dynamic>()),
  ];

  @override
  Future<void> played(Track track) async {
    await _call(Op.played, {'track': track.toJson()});
  }

  @override
  Future<TrackPage> liked({int offset = 0}) async =>
      TrackPage.fromJson(_asMap(await _call(Op.liked, {'offset': offset})));

  @override
  Future<Map<String, bool>> isLiked(List<String> ids) async {
    final m = _asMap(await _call(Op.isLiked, {'ids': ids}));
    return {for (final e in m.entries) e.key: e.value == true};
  }

  @override
  Future<void> like(String id, bool on) async {
    await _call(Op.like, {'id': id, 'on': on});
  }

  @override
  Future<AlbumPage> album(String id) async =>
      AlbumPage.fromJson(_asMap(await _call(Op.album, {'id': id})));

  @override
  Future<ArtistPage> artist(String id) async =>
      ArtistPage.fromJson(_asMap(await _call(Op.artist, {'id': id})));

  @override
  Future<void> saveAlbum(String id, bool on) async {
    await _call(Op.saveAlbum, {'id': id, 'on': on});
  }

  @override
  Future<void> followArtist(String id, bool on) async {
    await _call(Op.followArtist, {'id': id, 'on': on});
  }

  @override
  Future<List<Album>> savedAlbums({int offset = 0}) async => [
    for (final x in _asList(await _call(Op.savedAlbums, {'offset': offset})))
      if (x is Map) Album.fromJson(x.cast<String, dynamic>()),
  ];

  @override
  Future<List<Playlist>> playlists() async => [
    for (final x in _asList(await _call(Op.playlists)))
      if (x is Map) Playlist.fromJson(x.cast<String, dynamic>()),
  ];

  @override
  Future<Playlist> playlist(String id) async =>
      Playlist.fromJson(_asMap(await _call(Op.playlist, {'id': id})));

  @override
  Future<void> savePlaylist(String id, bool on) async {
    await _call(Op.savePlaylist, {'id': id, 'on': on});
  }

  @override
  Future<Playlist> createPlaylist(String name) async =>
      Playlist.fromJson(_asMap(await _call(Op.createPlaylist, {'name': name})));

  @override
  Future<void> renamePlaylist(String id, String name) async {
    await _call(Op.renamePlaylist, {'id': id, 'name': name});
  }

  @override
  Future<void> deletePlaylist(String id) async {
    await _call(Op.deletePlaylist, {'id': id});
  }

  @override
  Future<void> addToPlaylist(String id, List<String> trackIds) async {
    await _call(Op.addToPlaylist, {'id': id, 'trackIds': trackIds});
  }

  @override
  Future<void> removeFromPlaylist(String id, List<String> trackIds) async {
    await _call(Op.removeFromPlaylist, {'id': id, 'trackIds': trackIds});
  }

  @override
  Future<void> movePlaylistTrack(String id, int from, int to) async {
    await _call(Op.movePlaylistTrack, {'id': id, 'from': from, 'to': to});
  }

  @override
  Future<Lyrics> lyrics(String id) async =>
      Lyrics.fromJson(_asMap(await _call(Op.lyrics, {'id': id})));

  @override
  Future<List<Track>> similar(String id) async => [
    for (final x in _asList(await _call(Op.similar, {'id': id})))
      if (x is Map) Track.fromJson(x.cast<String, dynamic>()),
  ];

  @override
  Future<TrackPage> station(String id, {String seed = ''}) async =>
      TrackPage.fromJson(
        _asMap(await _call(Op.station, {'id': id, 'seed': seed})),
      );

  @override
  Future<void> dislike(String id, {String station = ''}) async {
    await _call(Op.dislike, {'id': id, 'station': station});
  }

  @override
  Future<CommentPage> comments(
    String id, {
    String sort = 'hot',
    int offset = 0,
  }) async => CommentPage.fromJson(
    _asMap(
      await _call(Op.comments, {'id': id, 'sort': sort, 'offset': offset}),
    ),
  );

  @override
  Future<Comment?> postComment(
    String id,
    String text, {
    String replyTo = '',
  }) async {
    final v = await _call(Op.postComment, {
      'id': id,
      'text': text,
      'replyTo': replyTo,
    });
    return v is Map ? Comment.fromJson(v.cast<String, dynamic>()) : null;
  }

  @override
  Future<void> likeComment(String id, String commentId, bool on) async {
    await _call(Op.likeComment, {'id': id, 'commentId': commentId, 'on': on});
  }

  @override
  Future<TrackMenu> trackMenu(Track track, {String playlist = ''}) async =>
      TrackMenu.fromJson(
        await _call(Op.trackMenu, {
          'track': track.toJson(),
          'playlist': playlist,
        }),
      );

  @override
  Future<MenuResult> menuAction(
    String id,
    Track track, {
    String playlist = '',
  }) async => MenuResult.fromJson(
    _asMap(
      await _call(Op.menuAction, {
        'id': id,
        'track': track.toJson(),
        'playlist': playlist,
      }),
    ),
  );

  @override
  Future<AudioStream> stream(String id, {String quality = 'high'}) async {
    final url =
        '$baseUrl/api/stream?source=${Uri.encodeQueryComponent(this.id)}'
        '&id=${Uri.encodeQueryComponent(id)}'
        '&quality=${Uri.encodeQueryComponent(quality)}';
    return AudioStream(url: url, type: 'audio', quality: quality);
  }
}
