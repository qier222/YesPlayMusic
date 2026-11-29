import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/playlist.dart';

typedef _Row = ({String title, String artist, String album});

String _title(_Row row) => row.title;
String _artist(_Row row) => row.artist;
String _album(_Row row) => row.album;

List<_Row> _rows() => [
  (title: '晴天', artist: '周杰伦', album: '叶惠美'),
  (title: 'Banana', artist: 'Artist', album: 'Bravo'),
  (title: '安静', artist: '周杰伦', album: '范特西'),
  (title: 'Apple', artist: 'Artist', album: '八度空间'),
];

void main() {
  group('PlaylistRowCache', () {
    test('reuses rows for an unchanged input, query, sort, and locale', () {
      final cache = PlaylistRowCache<_Row>();
      final input = _rows();
      List<_Row> prepare({
        int revision = 0,
        bool descending = false,
        String locale = 'en',
      }) => cache.prepare(
        input: input,
        revision: revision,
        query: '',
        sort: 1,
        descending: descending,
        locale: locale,
        title: _title,
        artist: _artist,
        album: _album,
      );

      final first = prepare();
      expect([for (final r in first) r.title], ['安静', 'Apple', 'Banana', '晴天']);
      expect(identical(prepare(), first), isTrue);
      expect(identical(prepare(locale: 'zh'), first), isFalse);
      expect(identical(prepare(descending: true), first), isFalse);
      expect(identical(prepare(revision: 1), first), isFalse);
      expect(
        [for (final r in input) r.title],
        ['晴天', 'Banana', '安静', 'Apple'],
        reason: 'sorting must not mutate the input',
      );
    });

    test('filters case-insensitively across title, artist, and album', () {
      final cache = PlaylistRowCache<_Row>();
      final filtered = cache.prepare(
        input: _rows(),
        revision: 0,
        query: '  周杰伦  ',
        sort: 0,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect([for (final r in filtered) r.title], ['晴天', '安静']);

      final sortedFiltered = cache.prepare(
        input: _rows(),
        revision: 0,
        query: '周杰伦',
        sort: 1,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect([for (final r in sortedFiltered) r.title], ['安静', '晴天']);

      final byAlbum = cache.prepare(
        input: _rows(),
        revision: 0,
        query: 'bravo',
        sort: 0,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect([for (final r in byAlbum) r.title], ['Banana']);
    });

    test('keeps sort stable for identical title keys', () {
      final input = [
        (title: '同名', artist: 'first', album: ''),
        (title: '同名', artist: 'second', album: ''),
      ];
      final sorted = PlaylistRowCache<_Row>().prepare(
        input: input,
        revision: 0,
        query: '',
        sort: 1,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect([for (final r in sorted) r.artist], ['first', 'second']);

      final descending = PlaylistRowCache<_Row>().prepare(
        input: input,
        revision: 0,
        query: '',
        sort: 1,
        descending: true,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect([for (final r in descending) r.artist], ['first', 'second']);
    });

    test('sorts title mode Z-A in descending mode', () {
      final sorted = PlaylistRowCache<_Row>().prepare(
        input: _rows(),
        revision: 0,
        query: '',
        sort: 1,
        descending: true,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect(
        [for (final r in sorted) r.title],
        ['晴天', 'Banana', 'Apple', '安静'],
      );
    });

    test('sorts album mode by Pinyin without disturbing row contents', () {
      final cache = PlaylistRowCache<_Row>();
      final sorted = cache.prepare(
        input: _rows(),
        revision: 0,
        query: '',
        sort: 2,
        locale: 'en',
        title: _title,
        artist: _artist,
        album: _album,
      );
      expect(
        [for (final r in sorted) r.album],
        ['八度空间', 'Bravo', '范特西', '叶惠美'],
      );
      expect(sorted.map((r) => r.title), containsAll(['晴天', '安静']));
    });
  });
}
