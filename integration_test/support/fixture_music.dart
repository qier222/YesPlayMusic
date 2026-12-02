// Fixture audio files for UI e2e tests: silent WAVs with RIFF INFO tags,
// so the local scan produces named tracks, artists and albums.
import 'dart:io';

import 'package:path/path.dart' as p;

import '../../test/music/local_source_test.dart' show wav;

/// A fixture song: file name plus the tags the scanner reads.
typedef FixtureSong = ({
  String file,
  String title,
  String artist,
  String album,
  String track,
  String date,
});

/// The shared song set, used by the local-library and playback e2e tests.
const fixtureSongs = <FixtureSong>[
  (
    file: 'morning.wav',
    title: 'Morning Light',
    artist: 'Alpha Band',
    album: 'First Album',
    track: '1',
    date: '2020',
  ),
  (
    file: 'evening.wav',
    title: 'Evening Tide',
    artist: 'Alpha Band',
    album: 'First Album',
    track: '2',
    date: '2020',
  ),
  (
    file: 'midnight.wav',
    title: 'Midnight Run',
    artist: 'Beta Solo',
    album: 'Second Album',
    track: '1',
    date: '2021',
  ),
];

/// Writes the fixture songs into a fresh temp directory and returns its path.
String writeFixtureMusic() {
  final dir = Directory.systemTemp.createTempSync('ypm_e2e_music_');
  for (final s in fixtureSongs) {
    wav(
      p.join(dir.path, s.file),
      ms: 30000,
      info: {
        'INAM': s.title,
        'IART': s.artist,
        'IPRD': s.album,
        'ITRK': s.track,
        'ICRD': s.date,
      },
    );
  }
  return dir.path;
}
