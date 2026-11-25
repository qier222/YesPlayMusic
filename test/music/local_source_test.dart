import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/music/local/local_source.dart';
import 'package:yesplaymusic/music/lrc.dart';
import 'package:yesplaymusic/music/models.dart';
import 'package:yesplaymusic/music/source.dart';

/// Writes a silent WAV [ms] milliseconds long (8kHz mono 16-bit), with [info] as RIFF LIST/INFO
/// tags (INAM title, IART artist, IPRD album, ITRK track number, ICRD date).
/// The tag library can only rewrite existing INFO chunks, not create them, so bytes are written directly here.
File wav(
  String path, {
  int ms = 1000,
  Map<String, String> info = const {},
  List<int> cover = const [],
}) {
  const rate = 8000;
  final b = BytesBuilder();
  void u32(int v) =>
      b.add((ByteData(4)..setUint32(0, v, Endian.little)).buffer.asUint8List());
  void u16(int v) =>
      b.add((ByteData(2)..setUint16(0, v, Endian.little)).buffer.asUint8List());

  final list = BytesBuilder()..add('INFO'.codeUnits);
  for (final e in info.entries) {
    final v = [...e.value.codeUnits, 0];
    list.add(e.key.codeUnits);
    list.add(
      (ByteData(4)..setUint32(0, v.length, Endian.little)).buffer.asUint8List(),
    );
    list.add(v);
    if (v.length.isOdd) list.addByte(0);
  }
  final listBytes = list.takeBytes();
  final id3 = BytesBuilder();
  if (cover.isNotEmpty) {
    final picture = [0, ...'image/jpeg'.codeUnits, 0, 3, 0, ...cover];
    id3.add([
      ...'ID3'.codeUnits,
      3,
      0,
      0,
      0,
      0,
      0,
      10 + picture.length,
      ...'APIC'.codeUnits,
      0,
      0,
      0,
      picture.length,
      0,
      0,
      ...picture,
    ]);
  }
  final id3Bytes = id3.takeBytes();
  final id3Padding = id3Bytes.length.isOdd ? 1 : 0;
  final data = rate * ms ~/ 1000 * 2;

  b.add('RIFF'.codeUnits);
  u32(
    4 +
        (8 + 16) +
        (info.isEmpty ? 0 : 8 + listBytes.length) +
        (cover.isEmpty ? 0 : 8 + id3Bytes.length + id3Padding) +
        8 +
        data,
  );
  b.add('WAVE'.codeUnits);
  b.add('fmt '.codeUnits);
  u32(16);
  u16(1); // PCM
  u16(1); // mono
  u32(rate);
  u32(rate * 2);
  u16(2);
  u16(16);
  if (info.isNotEmpty) {
    b.add('LIST'.codeUnits);
    u32(listBytes.length);
    b.add(listBytes);
  }
  if (cover.isNotEmpty) {
    b.add('ID3 '.codeUnits);
    u32(id3Bytes.length);
    b.add(id3Bytes);
    if (id3Padding != 0) b.addByte(0);
  }
  b.add('data'.codeUnits);
  u32(data);
  b.add(Uint8List(data));
  final f = File(path)..parent.createSync(recursive: true);
  f.writeAsBytesSync(b.takeBytes());
  return f;
}

/// Writes just the FLAC metadata blocks needed to scan Vorbis comments.
void flacWithTags(String path, Map<String, String> tags) {
  final comments = BytesBuilder();
  void u32(int value) => comments.add(
    (ByteData(4)..setUint32(0, value, Endian.little)).buffer.asUint8List(),
  );
  u32(0); // Empty vendor string.
  u32(tags.length);
  for (final MapEntry(:key, :value) in tags.entries) {
    final comment = '$key=$value'.codeUnits;
    u32(comment.length);
    comments.add(comment);
  }
  final header = ByteData(4)..setUint32(0, 0x84000000 | comments.length);
  File(path)
    ..parent.createSync(recursive: true)
    ..writeAsBytesSync([
      ...'fLaC'.codeUnits,
      ...header.buffer.asUint8List(),
      ...comments.takeBytes(),
    ]);
}

void _taggedMp3(String path, Map<String, String> frames) {
  final tag = BytesBuilder();
  for (final MapEntry(:key, :value) in frames.entries) {
    tag.add(key.codeUnits);
    tag.add((ByteData(4)..setUint32(0, value.length + 1)).buffer.asUint8List());
    tag.add([0, 0, 0, ...value.codeUnits]);
  }
  final size = tag.length;
  File(path).writeAsBytesSync([
    ...'ID3'.codeUnits, 3, 0, 0,
    for (final shift in [21, 14, 7, 0]) (size >> shift) & 0x7f,
    ...tag.takeBytes(),
    // MPEG-1 Layer III frame headers with 128 kbps at 44.1 kHz.
    for (var i = 0; i < 3; i++) ...[0xff, 0xfb, 0x90, 0x64, ...Uint8List(413)],
  ]);
}

void main() {
  late Directory tmp;
  late LocalSource src;
  late String music;

  setUp(() async {
    tmp = Directory.systemTemp.createTempSync('ypm_local_');
    music = p.join(tmp.path, 'Music');
    // Album: file name order is the reverse of track number order; after scanning it must be sorted by track number.
    wav(
      p.join(music, 'SZA', 'SOS', 'a.wav'),
      ms: 1500,
      info: {
        'INAM': 'Snooze',
        'IART': 'SZA',
        'IPRD': 'SOS',
        'ITRK': '2',
        'ICRD': '2022-12-09',
      },
    );
    wav(
      p.join(music, 'SZA', 'SOS', 'b.wav'),
      info: {
        'INAM': 'Kill Bill',
        'IART': 'SZA',
        'IPRD': 'SOS',
        'ITRK': '1',
        'ICRD': '2022-12-09',
      },
    );
    File(p.join(music, 'SZA', 'SOS', 'Cover.JPG'))
        .writeAsBytesSync([0xFF, 0xD8]);
    // No tags: guess artist and title from the file name; with a .lrc of the same name.
    wav(p.join(music, 'loose', '03. 陳婧霏 - 晚風.wav'));
    File(p.join(music, 'loose', '03. 陳婧霏 - 晚風.lrc'))
        .writeAsStringSync('[00:00.50]晚风吹过\n[00:00.50]The evening wind');
    // Shouldn't be included: macOS resource fork files and non-audio files.
    File(p.join(music, 'loose', '._junk.wav')).writeAsBytesSync([0]);
    File(p.join(music, 'loose', 'notes.txt')).writeAsStringSync('x');

    src = LocalSource(
      folders: [music, music],
      cacheDir: p.join(tmp.path, 'cache'),
    );
    await src.scan();
  });

  tearDown(() => tmp.deleteSync(recursive: true));

  // Only audio files are included; listing the same folder twice doesn't duplicate.
  test('scans audio files once', () {
    expect(src.trackCount, 3);
  });

  // Albums are sorted by track number, with the folder cover, year and duration.
  test('album groups tagged tracks in track order', () async {
    final home = await src.home();
    final album = home.sections
        .firstWhere((s) => s.title == '专辑')
        .albums
        .single;
    expect((album.name, album.year), ('SOS', 2022));
    expect(album.imageUrl, endsWith('Cover.JPG'));

    final page = await src.album(album.id);
    expect(page.tracks.map((t) => t.name), ['Kill Bill', 'Snooze']);
    expect(page.tracks.last.duration, inInclusiveRange(1450, 1550));
    expect(page.tracks.every((t) => t.source == 'local'), isTrue);
  });

  test(
    'album artist tags also group untagged tracks in the same album',
    () async {
      final root = p.join(tmp.path, 'Compilation');
      flacWithTags(p.join(root, '01.flac'), {
        'ALBUM': 'Compilation',
        'ARTIST': 'Queen',
        'TITLE': 'Opening',
      });
      flacWithTags(p.join(root, '02.flac'), {
        'ALBUM': 'Compilation',
        'ALBUMARTIST': 'Various Artists',
        'ARTIST': 'Queen',
        'TITLE': 'Finale',
      });
      final source = LocalSource(
        folders: [root],
        cacheDir: p.join(tmp.path, 'c2'),
      );
      await source.scan();

      final albums = (await source.home()).sections
          .firstWhere((s) => s.title == '专辑')
          .albums;
      expect(albums.map((a) => a.artists.single.name), ['Various Artists']);
      final page = await source.album(albums.single.id);
      expect(page.tracks.map((t) => t.name), ['Opening', 'Finale']);
      expect(page.tracks.map((t) => t.artistNames), ['Queen', 'Queen']);
    },
  );

  test(
    'same-title albums with different album artists stay separate',
    () async {
      final root = p.join(tmp.path, 'Shared folder');
      for (final artist in ['Queen', 'Smile']) {
        flacWithTags(p.join(root, '$artist.flac'), {
          'ALBUM': 'Greatest Hits',
          'ALBUMARTIST': artist,
          'ARTIST': artist,
          'TITLE': artist,
        });
      }
      flacWithTags(p.join(root, 'Encore.flac'), {
        'ALBUM': 'Greatest Hits',
        'ARTIST': 'Queen',
        'TITLE': 'Encore',
      });
      final source = LocalSource(
        folders: [root],
        cacheDir: p.join(tmp.path, 'c2'),
      );
      await source.scan();

      final albums = (await source.home()).sections
          .firstWhere((s) => s.title == '专辑')
          .albums;
      expect(
        albums.map((a) => a.artists.single.name),
        unorderedEquals(['Queen', 'Smile']),
      );
      for (final album in albums) {
        final artist = album.artists.single.name;
        final page = await source.album(album.id);
        expect(
          page.tracks.map((t) => t.name),
          unorderedEquals([artist, if (artist == 'Queen') 'Encore']),
        );
      }
    },
  );

  test('disc tracks use their own cover or the album folder cover', () async {
    final albumFolder = p.join(music, 'Multi-disc');
    for (final folder in ['CD1', 'CD2', 'Disc 3', 'dIsK 4']) {
      wav(
        p.join(albumFolder, folder, 'track.wav'),
        info: {'INAM': folder, 'IPRD': 'Multi-disc'},
      );
    }
    final albumCover = File(p.join(albumFolder, 'cover.png'))
      ..writeAsBytesSync([0]);
    final discCover = File(p.join(albumFolder, 'CD1', 'folder.jpg'))
      ..writeAsBytesSync([0]);
    await src.scan();

    final album = (await src.search(
      'Multi-disc',
      SearchKind.albums,
    )).albums.single;
    final tracks = (await src.album(album.id)).tracks;
    expect(
      {for (final t in tracks) t.name: t.album.imageUrl},
      {
        'CD1': discCover.uri.toString(),
        'CD2': albumCover.uri.toString(),
        'Disc 3': albumCover.uri.toString(),
        'dIsK 4': albumCover.uri.toString(),
      },
    );
  });

  test(
    'covers do not fall back from non-disc folders or past the parent',
    () async {
      final artist = p.join(music, 'Artist');
      wav(p.join(artist, 'Bonus', 'track.wav'));
      wav(p.join(artist, 'Album', 'CD1', 'track.wav'));
      File(p.join(artist, 'cover.png')).writeAsBytesSync([0]);
      await src.scan();

      final covers = {
        for (final e in src.entries)
          if (p.isWithin(artist, e.path))
            p.basename(p.dirname(e.path)): e.cover,
      };
      expect(covers, {'Bonus': '', 'CD1': ''});
    },
  );

  test('albums use embedded art from a later track', () async {
    final albumFolder = p.join(music, 'Embedded');
    const embedded = [0xFF, 0xD8, 0xFF, 0xD9];
    wav(
      p.join(albumFolder, '01.wav'),
      info: {'INAM': 'Opening', 'IPRD': 'Embedded', 'ITRK': '1'},
    );
    wav(
      p.join(albumFolder, '02.wav'),
      info: {'INAM': 'Finale', 'IPRD': 'Embedded', 'ITRK': '2'},
      cover: embedded,
    );
    await src.scan();

    final albums = await src.search('Embedded', SearchKind.albums);
    final album = albums.albums.single;
    final page = await src.album(album.id);
    expect(page.tracks.map((t) => t.name), ['Opening', 'Finale']);
    expect(page.tracks.first.album.imageUrl, isEmpty);
    final image = page.tracks.last.album.imageUrl;
    expect(image, isNotEmpty);
    expect(File.fromUri(Uri.parse(image)).readAsBytesSync(), embedded);
    expect(
      [album.imageUrl, page.album.imageUrl],
      [image, image],
      reason: 'The album summary and detail should use the later track’s art',
    );
  });

  test('folder covers take precedence over embedded art', () async {
    final albumFolder = p.join(music, 'Embedded');
    const embedded = [0xFF, 0xD8, 0xFF, 0xD9];
    final track = wav(
      p.join(albumFolder, 'CD1', 'track.wav'),
      info: {'INAM': 'Embedded Track', 'IPRD': 'Embedded'},
      cover: embedded,
    );

    Future<String> cover() async {
      await src.scan();
      return src.entries.singleWhere((e) => e.path == track.path).cover;
    }

    expect(File(await cover()).readAsBytesSync(), embedded);
    final albumCover = File(p.join(albumFolder, 'cover.png'))
      ..writeAsBytesSync([0]);
    expect(await cover(), albumCover.path);
    final discCover = File(p.join(albumFolder, 'CD1', 'cover.png'))
      ..writeAsBytesSync([0]);
    expect(await cover(), discCover.path);
  });

  for (final restart in [true, false]) {
    test(
      'refreshes same-size embedded art on ${restart ? 'restart' : 'rescan'}',
      () async {
        final path = p.join(music, 'Embedded', 'track.wav');
        const before = [0xFF, 0xD8, 1, 0xFF, 0xD9];
        const after = [0xFF, 0xD8, 2, 0xFF, 0xD9];
        File writeTrack(List<int> cover) =>
            wav(path, info: {'IPRD': 'Embedded'}, cover: cover);

        Future<String> scanCover(LocalSource source) async {
          await source.scan();
          return (await source.search(
            'Embedded',
            SearchKind.albums,
          )).albums.single.imageUrl;
        }

        final track = writeTrack(before);
        final size = track.lengthSync();
        final modified = track.lastModifiedSync();
        final oldCover = await scanCover(src);
        expect(File.fromUri(Uri.parse(oldCover)).readAsBytesSync(), before);

        writeTrack(after).setLastModifiedSync(modified);
        expect(track.lengthSync(), size);
        final source = restart
            ? LocalSource(folders: src.folders, cacheDir: src.cacheDir)
            : src;
        final newCover = await scanCover(source);
        expect(File.fromUri(Uri.parse(newCover)).readAsBytesSync(), after);
        expect(newCover, isNot(oldCover));
        expect(await scanCover(source), newCover);
      },
    );
  }

  // Files without tags: strip the track number prefix, split "Artist - Title", and don't assign to any album.
  test('untagged file falls back to filename', () async {
    final r = await src.search('晚風', SearchKind.tracks);
    final t = r.tracks.single;
    expect((t.name, t.artistNames, t.album.id), ('晚風', '陳婧霏', ''));
  });

  // The artist page collects that artist's songs and albums; search is case-insensitive.
  test('artist page and case-insensitive search', () async {
    final found = await src.search('sza', SearchKind.artists);
    final page = await src.artist(found.artists.single.id);
    expect(page.tracks.length, 2);
    expect(page.albums.single.name, 'SOS');
    expect(
      (await src.search('KILL', SearchKind.tracks)).tracks.single.name,
      'Kill Bill',
    );
  });

  for (final (label, tpe1, tpe2, trackArtists, albumArtist) in [
    (
      'different TPE1 and TPE2',
      'Track Artist / Guest',
      'Album Artist',
      ['Track Artist', 'Guest'],
      'Album Artist',
    ),
    ('TPE1 only', 'Track Artist', null, ['Track Artist'], 'Track Artist'),
    ('TPE2 only', null, 'Album Artist', <String>[], 'Album Artist'),
  ]) {
    test('MP3 credits with $label', () async {
      _taggedMp3(p.join(music, 'Credit Sample.MP3'), {
        'TIT2': 'Credit Sample',
        'TALB': 'Credit Compilation',
        'TPE1': ?tpe1,
        'TPE2': ?tpe2,
      });
      await src.scan();

      final libraryTrack = (await src.home()).sections.first.tracks.firstWhere(
        (track) => track.name == 'Credit Sample',
      );
      expect(libraryTrack.artists.map((a) => a.name), trackArtists);
      expect(libraryTrack.album.artists.single.name, albumArtist);

      final found = await src.search('Credit Sample', SearchKind.tracks);
      expect(found.tracks.single.artists.map((a) => a.name), trackArtists);
      expect(
        (await src.search('Track Artist', SearchKind.tracks)).total,
        tpe1 == null ? 0 : 1,
      );
      expect((await src.search('Album Artist', SearchKind.tracks)).total, 0);
    });
  }

  // A .lrc with the same name is used as lyrics; a second line with the same timestamp is the translation.
  test('sidecar lrc lyrics', () async {
    final t = (await src.search('晚風', SearchKind.tracks)).tracks.single;
    final l = await src.lyrics(t.id);
    expect(l.lrc, contains('晚风吹过'));
    expect(
      (await src.lyrics(
        (await src.search('Snooze', SearchKind.tracks)).tracks.single.id,
      )).isEmpty,
      isTrue,
    );
  });

  for (final (label, encoding) in [
    ('UTF-8 BOM', null),
    ('UTF-16 LE BOM', Endian.little),
    ('UTF-16 BE BOM', Endian.big),
  ]) {
    test('reads sidecar lyrics and translation with a $label', () async {
      final track = (await src.search(
        'Snooze',
        SearchKind.tracks,
      )).tracks.single;
      final base = p.withoutExtension(track.id);
      List<int> encode(String text) {
        if (encoding == null) return utf8.encode('\uFEFF$text');
        final units = '\uFEFF$text'.codeUnits;
        final bytes = ByteData(2 * units.length);
        for (var i = 0; i < units.length; i++) {
          bytes.setUint16(2 * i, units[i], encoding);
        }
        return bytes.buffer.asUint8List();
      }

      const lrc = '[00:00.50]晚风 🎵';
      const translation = '[00:00.50]Evening wind';
      File('$base.lrc').writeAsBytesSync(encode(lrc));
      File('$base.trans.lrc').writeAsBytesSync(encode(translation));

      final lyrics = await src.lyrics(track.id);
      expect((lyrics.lrc, lyrics.translation), (lrc, translation));
    });
  }

  test(
    'replaces malformed BOM-marked sidecar bytes without dropping valid text',
    () async {
      final track = (await src.search(
        'Snooze',
        SearchKind.tracks,
      )).tracks.single;
      final base = p.withoutExtension(track.id);
      File('$base.lrc')
          .writeAsBytesSync([...utf8.encode('\uFEFF[00:00.50]Hi'), 0xff]);
      File('$base.trans.lrc').writeAsBytesSync([
        0xff, 0xfe, // UTF-16 LE BOM
        0x00, 0xd8, // Unpaired high surrogate
        0x41, 0x00, // A
        0x00, 0xdc, // Unpaired low surrogate
        0x42, // Incomplete code unit
      ]);

      final lyrics = await src.lyrics(track.id);
      expect(lyrics.lrc, '[00:00.50]Hi\uFFFD');
      expect(lyrics.translation, '\uFFFDA\uFFFD\uFFFD');
    },
  );

  test('ignores an unmarked non-UTF-8 sidecar', () async {
    final t = (await src.search('Snooze', SearchKind.tracks)).tracks.single;
    final base = p.withoutExtension(t.id);
    File('$base.lrc').writeAsBytesSync([
      ...utf8.encode('[00:00.50]'),
      0xcd, 0xed, 0xb7, 0xe7, // 晚风 in GBK
    ]);

    expect((await src.lyrics(t.id)).isEmpty, isTrue);
  });

  test('enhanced sidecar lyrics and translation keep their prefixes', () async {
    final t = (await src.search('晚風', SearchKind.tracks)).tracks.single;
    final base = p.withoutExtension(t.id);
    File('$base.lrc').writeAsStringSync('[00:00.10]晚风<00:00.50>吹过');
    File('$base.trans.lrc')
        .writeAsStringSync('[00:00.10]The <00:00.50>evening wind');
    final line = lyricLines(await src.lyrics(t.id)).single;
    expect((line.text, line.translation), ('晚风吹过', 'The evening wind'));
    expect(line.words.first.start, 100);
  });

  test('embedded enhanced LRC keeps the prefix', () async {
    final comment = 'LYRICS=[00:02.00]Open <00:02.80>the door'.codeUnits;
    final block = ByteData(12)
      ..setUint32(4, 1, Endian.little)
      ..setUint32(8, comment.length, Endian.little);
    final file = File(p.join(music, 'embedded.flac'))
      ..writeAsBytesSync([
        ...'fLaC'.codeUnits,
        0x84,
        0,
        0,
        block.lengthInBytes + comment.length,
        ...block.buffer.asUint8List(),
        ...comment,
      ]);
    final line = lyricLines(await src.lyrics(file.path)).single;
    expect((line.text, line.words.first.start), ('Open the door', 2000));
  });

  test('reads sidecar lyrics with an uppercase extension', () async {
    final t = (await src.search('Snooze', SearchKind.tracks)).tracks.single;
    final base = p.withoutExtension(t.id);
    const lrc = '[00:00.50]Uppercase sidecar';
    File('$base.LRC').writeAsStringSync(lrc);

    expect((await src.lyrics(t.id)).lrc, lrc);

    const lowercase = '[00:00.50]Lowercase sidecar';
    File('$base.lrc').writeAsStringSync(lowercase);

    expect((await src.lyrics(t.id)).lrc, lowercase);
  });

  test('reads sidecar translation with a mixed-case extension', () async {
    final t = (await src.search('Snooze', SearchKind.tracks)).tracks.single;
    final base = p.withoutExtension(t.id);
    const translation = '[00:00.50]Mixed-case translation';
    File('$base.lrc').writeAsStringSync('[00:00.50]Original');
    File('$base.TrAnS.LRC').writeAsStringSync(translation);

    expect((await src.lyrics(t.id)).translation, translation);
  });

  // Sources routes by the song's source to the local source and gets a file:// URL; after the file is deleted it reports unavailable.
  test('stream routes through Sources and reports missing files', () async {
    final sources = Sources()..add(src);
    final t = (await src.search('Kill Bill', SearchKind.tracks)).tracks.single;
    final s = await sources.stream(t);
    expect((Uri.parse(s.url).scheme, s.type), ('file', 'wav'));

    File(t.id).deleteSync();
    await expectLater(
      sources.stream(t),
      throwsA(
        isA<SourceError>().having(
          (e) => e.kind,
          'kind',
          SourceErrorKind.unavailable,
        ),
      ),
    );
  });

  // Ops the source doesn't implement: can() is false and calling throws unsupported.
  test('unsupported ops say so', () async {
    expect(src.can(Op.playlists), isFalse);
    await expectLater(
      src.playlists(),
      throwsA(
        isA<SourceError>().having(
          (e) => e.kind,
          'kind',
          SourceErrorKind.unsupported,
        ),
      ),
    );
  });

  // Multiple artists are split on unambiguous separators, not "&".
  test('splitArtists', () {
    expect(splitArtists('A; B / C、D'), ['A', 'B', 'C', 'D']);
    expect(splitArtists('Simon & Garfunkel'), ['Simon & Garfunkel']);
  });

  test('indexes and finds slash artist names without splitting them', () async {
    final root = p.join(tmp.path, 'slash-artists');
    wav(
      p.join(root, 'single.wav'),
      info: {'INAM': 'Thunderstruck', 'IART': 'AC/DC'},
    );
    wav(
      p.join(root, 'multiple.wav'),
      info: {'INAM': 'Collaboration', 'IART': 'A / B'},
    );
    final local = LocalSource(
      folders: [root],
      cacheDir: p.join(tmp.path, 'slash-cache'),
    );
    await local.scan();

    final library = await local.library(SearchKind.artists);
    expect(
      library.artists.map((a) => a.name),
      unorderedEquals(['AC/DC', 'A', 'B']),
    );
    final artists = await local.search('AC/DC', SearchKind.artists);
    expect(artists.artists.single.name, 'AC/DC');
    final tracks = await local.search('AC/DC', SearchKind.tracks);
    expect(
      (tracks.tracks.single.name, tracks.tracks.single.artistNames),
      ('Thunderstruck', 'AC/DC'),
    );
    final collaboration = await local.search(
      'Collaboration',
      SearchKind.tracks,
    );
    expect(collaboration.tracks.single.artists.map((a) => a.name), ['A', 'B']);
  });

  // Regression: a soundtrack with one song by another artist and no album artist tag used to split into two albums with the same name.
  // Songs in per-disc subfolders (CD1/CD2) count as the same album too.
  test(
    'album without album artist stays whole across artists and discs',
    () async {
      final root = p.join(tmp.path, 'OST');
      wav(
        p.join(root, 'CD1', '01.wav'),
        info: {'INAM': 'a', 'IART': 'Queen', 'IPRD': 'OST'},
      );
      wav(
        p.join(root, 'CD1', '02.wav'),
        info: {'INAM': 'b', 'IART': 'Smile', 'IPRD': 'OST'},
      );
      wav(
        p.join(root, 'CD2', '01.wav'),
        info: {'INAM': 'c', 'IART': 'Queen', 'IPRD': 'OST'},
      );
      final ost = LocalSource(
        folders: [root],
        cacheDir: p.join(tmp.path, 'c2'),
      );
      await ost.scan();
      final album = (await ost.home()).sections
          .firstWhere((s) => s.title == '专辑')
          .albums
          .single;
      expect(album.artists.single.name, 'Queen');
      expect((await ost.album(album.id)).tracks.map((t) => t.artistNames), [
        'Queen',
        'Smile',
        'Queen',
      ]);
    },
  );

  test('sorts album tracks by disc folder unless a disc is tagged', () async {
    const albumName = 'Two Disc Set';
    for (final (folder, title, track, disc) in [
      ('CD1', 'D1T1', 1, null),
      ('CD1', 'D1T2', 2, null),
      ('CD2', 'D2T1', 1, null),
      ('CD2', 'D2T2', 2, null),
      ('CD1', 'Tagged disc 3', 1, 3),
      ('dIsK 10', 'D10T1', 1, null),
    ]) {
      flacWithTags(p.join(music, albumName, folder, '$title.flac'), {
        'TITLE': title,
        'ARTIST': 'Artist',
        'ALBUM': albumName,
        'TRACKNUMBER': '$track',
        if (disc != null) 'DISCNUMBER': '$disc',
      });
    }
    await src.scan();
    final album = (await src.home()).sections
        .firstWhere((s) => s.title == '专辑')
        .albums
        .singleWhere((a) => a.name == albumName);
    expect((await src.album(album.id)).tracks.map((t) => t.name), [
      'D1T1',
      'D1T2',
      'D2T1',
      'D2T2',
      'Tagged disc 3',
      'D10T1',
    ]);
  });

  // Progress counts every file read; a missing folder is just empty, not unreadable.
  test('reports progress and treats missing folders as empty', () async {
    final seen = <int>[];
    final s = LocalSource(
      folders: [music, p.join(tmp.path, 'nope')],
      cacheDir: p.join(tmp.path, 'c3'),
    );
    await s.scan(onProgress: seen.add);
    expect(seen, [1, 2, 3]);
    expect(s.trackCount, 3);
    expect(s.unreadable, isEmpty);
  });

  // A folder that can't be listed is skipped and reported; the other folders still load.
  test('skips unreadable folders', () async {
    final locked = Directory(p.join(tmp.path, 'locked'))..createSync();
    wav(p.join(locked.path, 'x.wav'));
    Process.runSync('chmod', ['000', locked.path]);
    addTearDown(() => Process.runSync('chmod', ['755', locked.path]));
    final s = LocalSource(
      folders: [music, locked.path],
      cacheDir: p.join(tmp.path, 'c4'),
    );
    await s.scan();
    expect(s.trackCount, 3);
    expect(s.unreadable, [locked.path]);
  }, skip: Platform.isWindows ? 'needs POSIX permissions' : null);

  // A read that never returns (here a FIFO, like a stuck network drive) trips the watchdog.
  test(
    'skips folders that stop making progress',
    () async {
      final stuck = Directory(p.join(tmp.path, 'stuck'))..createSync();
      Process.runSync('mkfifo', [p.join(stuck.path, 'hang.wav')]);
      final s = LocalSource(
        folders: [music, stuck.path],
        cacheDir: p.join(tmp.path, 'c5'),
      );
      await s.scan(stall: const Duration(seconds: 1));
      expect(s.trackCount, 3);
      expect(s.unreadable, [stuck.path]);
    },
    skip: Platform.isWindows ? 'needs mkfifo' : null,
    timeout: const Timeout(Duration(seconds: 20)),
  );

  // Cancelling throws and leaves the previous index alone.
  test('cancel stops the scan and keeps the old index', () async {
    final f = src.scan();
    src.cancelScan();
    await expectLater(f, throwsA(isA<ScanCancelled>()));
    expect(src.trackCount, 3);
  });

  // Regression: search used to report the first page size (50) as the total.
  test('search reports the full match count across pages', () async {
    final root = p.join(tmp.path, 'Many');
    const n = LocalSource.pageSize + 10;
    for (var i = 0; i < n; i++) {
      wav(
        p.join(root, '$i.wav'),
        ms: 10,
        info: {'INAM': 'Song $i', 'IART': 'Band', 'IPRD': 'Album $i'},
      );
    }
    final many = LocalSource(folders: [root], cacheDir: p.join(tmp.path, 'c6'));
    await many.scan();

    final first = await many.search('song', SearchKind.tracks);
    expect((first.tracks.length, first.more, first.total), (50, true, n));
    final rest = await many.search('song', SearchKind.tracks, offset: 50);
    expect((rest.tracks.length, rest.more, rest.total), (10, false, n));

    final albums = await many.search('album', SearchKind.albums);
    expect((albums.albums.length, albums.total), (50, n));
    final artists = await many.search('band', SearchKind.artists);
    expect((artists.artists.length, artists.total), (1, 1));
  });

  // Regression: when the hash's high bit was 1, cache file names used to contain a minus sign.
  test('fnv1a is unsigned fixed-width hex', () {
    for (final k in ['', 'a', 'Bohemian Rhapsody', '晚風']) {
      expect(fnv1a(k), matches(RegExp(r'^[0-9a-f]{16}$')));
    }
  });

  test(
    'skips hidden subdirectories but scans root folders with dots',
    () async {
      final dotRoot = p.join(tmp.path, '.dot-music-root');
      wav(p.join(dotRoot, 'visible.wav'), info: {'INAM': 'Visible'});
      wav(p.join(dotRoot, '.git', 'hidden.wav'), info: {'INAM': 'HiddenGit'});
      wav(
        p.join(dotRoot, 'Album', '.Spotlight-V100', 'ignored.wav'),
        info: {'INAM': 'HiddenNested'},
      );

      final s = LocalSource(
        folders: [dotRoot],
        cacheDir: p.join(tmp.path, 'c7'),
      );
      await s.scan();
      expect(s.entries.map((e) => e.title), ['Visible']);
    },
  );

  test(
    'incremental scan reuses unchanged entries and detects add/modify/delete',
    () async {
      final dir = p.join(tmp.path, 'inc');
      final a = wav(p.join(dir, 'a.wav'), info: {'INAM': 'A', 'IART': 'Art'});
      final b = wav(p.join(dir, 'b.wav'), info: {'INAM': 'B', 'IART': 'Art'});
      final cache = p.join(tmp.path, 'c8');

      final first = LocalSource(folders: [dir], cacheDir: cache);
      await first.scan();
      expect(first.trackCount, 2);
      expect(first.lastScanParsedCount, 2);

      // Unchanged: zero files re-parsed.
      final second = LocalSource(folders: [dir], cacheDir: cache);
      await second.scan(cached: first.entries);
      expect(second.trackCount, 2);
      expect(second.lastScanParsedCount, 0);

      // Force full rescan: all files re-parsed even when unchanged.
      final forced = LocalSource(folders: [dir], cacheDir: cache);
      await forced.scan(cached: second.entries, forceFull: true);
      expect(forced.trackCount, 2);
      expect(forced.lastScanParsedCount, 2);

      // Modify b (different size/duration), add c, delete a.
      a.deleteSync();
      wav(b.path, ms: 2000, info: {'INAM': 'B2', 'IART': 'Art'});
      wav(p.join(dir, 'c.wav'), info: {'INAM': 'C', 'IART': 'Art'});

      final third = LocalSource(folders: [dir], cacheDir: cache);
      await third.scan(cached: second.entries);
      expect(third.entries.map((e) => e.title), ['B2', 'C']);
      expect(third.lastScanParsedCount, 2);
    },
  );

  test(
    'incremental scan handles folder cover changes and missing cached covers',
    () async {
      final dir = p.join(tmp.path, 'inc_cover');
      const embedded = [0xFF, 0xD8, 0xFF, 0xD9];
      final track = wav(
        p.join(dir, 'track.wav'),
        info: {'INAM': 'T', 'IPRD': 'Alb'},
        cover: embedded,
      );
      final cache = p.join(tmp.path, 'c9');

      final s1 = LocalSource(folders: [dir], cacheDir: cache);
      await s1.scan();
      final extractedCover = s1.entries.single.cover;
      expect(File(extractedCover).existsSync(), isTrue);

      // Delete extracted cover from cacheDir → incremental scan detects missing cover and re-parses.
      File(extractedCover).deleteSync();
      final s2 = LocalSource(folders: [dir], cacheDir: cache);
      await s2.scan(cached: s1.entries);
      expect(s2.lastScanParsedCount, 1);
      expect(File(s2.entries.single.cover).existsSync(), isTrue);

      // Add folder cover.jpg while audio file is untouched → updates cover without re-parsing tags.
      final folderCover = File(p.join(dir, 'cover.jpg'))
        ..writeAsBytesSync([1, 2]);
      final s3 = LocalSource(folders: [dir], cacheDir: cache);
      await s3.scan(cached: s2.entries);
      expect(s3.lastScanParsedCount, 0);
      expect(s3.entries.single.cover, folderCover.path);

      // Delete folder cover.jpg → re-parses to fall back to embedded art.
      folderCover.deleteSync();
      final s4 = LocalSource(folders: [dir], cacheDir: cache);
      await s4.scan(cached: s3.entries);
      expect(s4.lastScanParsedCount, 1);
      expect(s4.entries.single.path, track.path);
      expect(File(s4.entries.single.cover).readAsBytesSync(), embedded);
    },
  );

  test('unreadable folder retains cached entries', () async {
    final locked = Directory(p.join(tmp.path, 'locked_cached'))..createSync();
    wav(p.join(locked.path, 'x.wav'), info: {'INAM': 'KeepMe', 'IART': 'A'});
    final cache = p.join(tmp.path, 'c10');

    final initial = LocalSource(folders: [music, locked.path], cacheDir: cache);
    await initial.scan();
    expect(initial.trackCount, 4);

    Process.runSync('chmod', ['000', locked.path]);
    addTearDown(() => Process.runSync('chmod', ['755', locked.path]));

    final rescan = LocalSource(folders: [music, locked.path], cacheDir: cache);
    await rescan.scan(cached: initial.entries);
    expect(rescan.unreadable, [locked.path]);
    expect(rescan.trackCount, 4);
    expect(rescan.entries.any((e) => e.title == 'KeepMe'), isTrue);
  }, skip: Platform.isWindows ? 'needs POSIX permissions' : null);

  test('incremental scan recomputes derived albumArtist when compilation tracks change', () async {
    final root = p.join(tmp.path, 'OST_inc');
    wav(
      p.join(root, '01.wav'),
      info: {'INAM': 'a', 'IART': 'Queen', 'IPRD': 'OST'},
    );
    wav(
      p.join(root, '02.wav'),
      info: {'INAM': 'b', 'IART': 'Smile', 'IPRD': 'OST'},
    );
    wav(
      p.join(root, '03.wav'),
      info: {'INAM': 'c', 'IART': 'Queen', 'IPRD': 'OST'},
    );
    final cache = p.join(tmp.path, 'c11');
    final s1 = LocalSource(folders: [root], cacheDir: cache);
    await s1.scan();
    expect(s1.entries.every((e) => e.albumArtist == 'Queen'), isTrue);
    expect(s1.entries.every((e) => e.tagAlbumArtist.isEmpty), isTrue);

    // Add two more Smile tracks: Smile now outnumbers Queen (3 vs 2).
    wav(
      p.join(root, '04.wav'),
      info: {'INAM': 'd', 'IART': 'Smile', 'IPRD': 'OST'},
    );
    wav(
      p.join(root, '05.wav'),
      info: {'INAM': 'e', 'IART': 'Smile', 'IPRD': 'OST'},
    );
    final s2 = LocalSource(folders: [root], cacheDir: cache);
    await s2.scan(cached: s1.entries);
    expect(s2.lastScanParsedCount, 2);
    expect(s2.entries.every((e) => e.albumArtist == 'Smile'), isTrue);
  });

  // Regression: clicking a local album's credited artist who has no tracks of their own used to throw Artist not found.
  test(
    'album-credit-only artist resolves with credited albums and no tracks',
    () async {
      final root = p.join(tmp.path, 'AlbumCredit');
      flacWithTags(p.join(root, '04-tribute.flac'), {
        'TITLE': 'Scout Guest Feature',
        'ARTIST': 'Scout Guest',
        'ALBUM': 'Scout Tribute',
        'ALBUMARTIST': 'Scout Director',
        'DATE': '2024',
        'TRACKNUMBER': '1',
      });
      final s = LocalSource(folders: [root], cacheDir: p.join(tmp.path, 'c12'));
      await s.scan();

      final album = (await s.library(SearchKind.albums)).albums.single;
      expect(album.artists.single.name, 'Scout Director');

      final director = await s.artist(album.artists.single.id);
      expect(director.artist.name, 'Scout Director');
      expect(director.tracks, isEmpty);
      expect(director.albums.map((a) => a.name), ['Scout Tribute']);

      final guest = await s.artist(LocalSource.artistId('Scout Guest'));
      expect(guest.artist.name, 'Scout Guest');
      expect(guest.tracks.map((t) => t.name), ['Scout Guest Feature']);
      expect(guest.albums.map((a) => a.name), ['Scout Tribute']);

      await expectLater(
        s.artist(LocalSource.artistId('Nobody')),
        throwsA(
          isA<SourceError>().having(
            (e) => e.kind,
            'kind',
            SourceErrorKind.failed,
          ),
        ),
      );
    },
  );

  // An artist with both performed tracks and album-only credits keeps only their own tracks and lists all albums once, newest first.
  test('artist with performed tracks and album-only credits merges albums without attributing guest tracks', () async {
    final root = p.join(tmp.path, 'MixedCredit');
    flacWithTags(p.join(root, 'solo.flac'), {
      'TITLE': 'Solo Track',
      'ARTIST': 'Curator',
      'ALBUM': 'Solo LP',
      'ALBUMARTIST': 'Curator',
      'DATE': '2021',
    });
    flacWithTags(p.join(root, 'tribute.flac'), {
      'TITLE': 'Guest Song',
      'ARTIST': 'Guest Singer',
      'ALBUM': 'Tribute Compilation',
      'ALBUMARTIST': 'Curator',
      'DATE': '2024',
    });
    final s = LocalSource(folders: [root], cacheDir: p.join(tmp.path, 'c13'));
    await s.scan();

    final curator = await s.artist(LocalSource.artistId('Curator'));
    expect(curator.artist.name, 'Curator');
    expect(curator.tracks.map((t) => t.name), ['Solo Track']);
    expect(curator.albums.map((a) => a.name), [
      'Tribute Compilation',
      'Solo LP',
    ]);
  });

  test('sorts local artists and home albums by Chinese Pinyin A–Z', () async {
    void flacUtf8(String path, Map<String, String> tags) {
      final comments = BytesBuilder();
      void u32(int value) => comments.add(
        (ByteData(4)..setUint32(0, value, Endian.little)).buffer.asUint8List(),
      );
      u32(0);
      u32(tags.length);
      for (final MapEntry(:key, :value) in tags.entries) {
        final comment = utf8.encode('$key=$value');
        u32(comment.length);
        comments.add(comment);
      }
      final header = ByteData(4)..setUint32(0, 0x84000000 | comments.length);
      File(path)
        ..parent.createSync(recursive: true)
        ..writeAsBytesSync([
          ...'fLaC'.codeUnits,
          ...header.buffer.asUint8List(),
          ...comments.takeBytes(),
        ]);
    }

    final root = p.join(tmp.path, 'PinyinSort');
    flacUtf8(p.join(root, '1.flac'), {
      'TITLE': '晴天',
      'ARTIST': '周杰伦',
      'ALBUM': '叶惠美',
      'DATE': '2003',
    });
    flacUtf8(p.join(root, '2.flac'), {
      'TITLE': '十年',
      'ARTIST': '陈奕迅',
      'ALBUM': '黑白灰',
      'DATE': '2003',
    });
    flacUtf8(p.join(root, '3.flac'), {
      'TITLE': '温柔',
      'ARTIST': '阿信',
      'ALBUM': '爱情万岁',
      'DATE': '2000',
    });
    flacUtf8(p.join(root, '4.flac'), {
      'TITLE': 'Hello',
      'ARTIST': 'Bruno',
      'ALBUM': 'Bravo',
      'DATE': '2020',
    });

    final s = LocalSource(folders: [root], cacheDir: p.join(tmp.path, 'c9'));
    await s.scan();

    final artists = (await s.library(SearchKind.artists)).artists;
    // 阿信 (a xin) < Bruno (bruno) < 陈奕迅 (chen yi xun) < 周杰伦 (zhou jie lun)
    expect(artists.map((a) => a.name).toList(), ['阿信', 'Bruno', '陈奕迅', '周杰伦']);

    final home = await s.home();
    final albums = home.sections
        .firstWhere((sec) => sec.albums.isNotEmpty)
        .albums;
    // 爱情万岁 (ai...) < Bravo (bravo) < 黑白灰 (hei...) < 叶惠美 (ye...)
    expect(albums.map((a) => a.name).toList(), ['爱情万岁', 'Bravo', '黑白灰', '叶惠美']);
  });
}
