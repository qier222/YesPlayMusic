// A deterministic Dart-only music source for UI e2e tests: home/Discover/
// search from in-memory data, no plugin runtime and no network.
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';

class FakeRemoteSource extends Source {
  FakeRemoteSource({
    this.id = 'fixture',
    List<m.Track>? tracks,
    this.searchResult,
  }) : tracks = tracks ?? [];

  @override
  final String id;
  final List<m.Track> tracks;

  /// Returned verbatim for every search; default: as many of [tracks] as
  /// the query matches (or all when it matches the title/artist).
  final m.SearchResult Function(String query)? searchResult;

  @override
  m.SourceInfo get info => m.SourceInfo(id: id, name: 'Fixture Source');

  @override
  final Set<String> ops = {Op.home, Op.browse, Op.search, Op.stream, Op.lyrics};

  m.Track track(String id, String title, {String artist = 'Fixture Artist'}) =>
      m.Track(
        id: id,
        name: title,
        source: this.id,
        duration: 180000,
        artists: [m.Artist(id: 'a1', name: artist)],
      );

  @override
  Future<m.Browse> home() async => const m.Browse(
    title: 'Fixture Home',
    sections: [m.Section(title: 'Daily Mix', style: 'row')],
  );

  @override
  Future<m.Browse> browse(String page) async =>
      const m.Browse(title: 'Discover');

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int offset = 0,
  }) async {
    if (searchResult != null) return searchResult!(query);
    final q = query.toLowerCase();
    return m.SearchResult(
      tracks: [
        for (final t in tracks)
          if (t.name.toLowerCase().contains(q) ||
              t.artists.any((a) => a.name.toLowerCase().contains(q)))
            t,
      ],
    );
  }

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async =>
      m.AudioStream(url: 'file:///nonexistent/$id.flac', type: 'flac');

  @override
  Future<m.Lyrics> lyrics(String id) async => const m.Lyrics();
}
