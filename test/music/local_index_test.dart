import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/music/local/local_index.dart';
import 'package:yesplaymusic/music/local/local_source.dart';

LocalEntry _sample({
  String path = '/music/a.flac',
  String title = 'Track A',
  List<String> artists = const ['Artist 1', 'Artist 2'],
  String album = 'Album X',
  String albumArtist = 'Derived Artist',
  String tagAlbumArtist = '',
  int year = 2024,
  int disc = 1,
  int number = 2,
  int durationMs = 180000,
  String cover = '/music/cover.jpg',
  int mtimeMs = 1700000000000,
  int size = 123456,
}) => LocalEntry(
  path: path,
  title: title,
  artists: artists,
  album: album,
  albumArtist: albumArtist,
  tagAlbumArtist: tagAlbumArtist,
  year: year,
  disc: disc,
  number: number,
  durationMs: durationMs,
  cover: cover,
  modified: DateTime.fromMillisecondsSinceEpoch(mtimeMs),
  size: size,
);

void main() {
  late Directory tmp;

  setUp(() {
    tmp = Directory.systemTemp.createTempSync('ypm_local_index_');
  });

  tearDown(() => tmp.deleteSync(recursive: true));

  test('saves and loads entries atomically with raw tagAlbumArtist', () {
    final indexPath = p.join(tmp.path, 'nested', 'local_index.json');
    final entry = _sample(albumArtist: 'Derived', tagAlbumArtist: '');
    saveLocalIndex(indexPath, [entry]);

    expect(File(indexPath).existsSync(), isTrue);
    expect(File('$indexPath.tmp').existsSync(), isFalse);

    final loaded = loadLocalIndex(indexPath);
    expect(loaded.length, 1);
    final e = loaded.single;
    expect(e.path, entry.path);
    expect(e.title, entry.title);
    expect(e.artists, entry.artists);
    expect(e.album, entry.album);
    // Persisted albumArtist stores the raw tag value, not the derived fallback.
    expect(e.tagAlbumArtist, '');
    expect(e.albumArtist, '');
    expect(e.year, entry.year);
    expect(e.disc, entry.disc);
    expect(e.number, entry.number);
    expect(e.durationMs, entry.durationMs);
    expect(e.cover, entry.cover);
    expect(
      e.modified.millisecondsSinceEpoch,
      entry.modified.millisecondsSinceEpoch,
    );
    expect(e.size, entry.size);
  });

  test('returns empty list when file is missing', () {
    expect(loadLocalIndex(p.join(tmp.path, 'missing.json')), isEmpty);
  });

  test(
    'falls back to empty list on corrupted JSON, wrong version, or bad entries',
    () {
      final indexPath = p.join(tmp.path, 'local_index.json');

      File(indexPath).writeAsStringSync('{not valid json');
      expect(loadLocalIndex(indexPath), isEmpty);

      File(indexPath).writeAsStringSync(jsonEncode(['not a map']));
      expect(loadLocalIndex(indexPath), isEmpty);

      File(indexPath).writeAsStringSync(
        jsonEncode({'version': localIndexVersion + 1, 'entries': []}),
      );
      expect(loadLocalIndex(indexPath), isEmpty);

      File(indexPath).writeAsStringSync(
        jsonEncode({
          'version': localIndexVersion,
          'entries': [
            {'path': '/a.mp3', 'mtimeMs': 'wrong-type'},
          ],
        }),
      );
      expect(loadLocalIndex(indexPath), isEmpty);

      File(indexPath).writeAsStringSync(
        jsonEncode({
          'version': localIndexVersion,
          'entries': [
            {
              'path': '/a.mp3',
              'mtimeMs': 1,
              'size': -5,
              'title': 't',
              'artists': ['a'],
              'album': '',
              'albumArtist': '',
              'year': 0,
              'disc': 0,
              'number': 0,
              'durationMs': 0,
              'cover': '',
            },
          ],
        }),
      );
      expect(loadLocalIndex(indexPath), isEmpty);
    },
  );

  test('sameLocalEntries compares stats and metadata', () {
    final a = [_sample(tagAlbumArtist: 'A', albumArtist: 'A')];
    final b = [_sample(tagAlbumArtist: 'A', albumArtist: 'A')];
    final changedSize = [
      _sample(tagAlbumArtist: 'A', albumArtist: 'A', size: 999),
    ];
    final changedCover = [
      _sample(tagAlbumArtist: 'A', albumArtist: 'A', cover: '/other.jpg'),
    ];
    expect(sameLocalEntries(a, b), isTrue);
    expect(sameLocalEntries(a, changedSize), isFalse);
    expect(sameLocalEntries(a, changedCover), isFalse);
    expect(sameLocalEntries(a, const []), isFalse);
  });
}
