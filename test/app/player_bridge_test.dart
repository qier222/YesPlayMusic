import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/plugin/plugin_source.dart';
import 'package:yesplaymusic/state.dart';

class _Music extends Source {
  @override
  final info = const m.SourceInfo(id: 'music', name: 'Music');
  @override
  final ops = {Op.stream, Op.lyrics};

  Completer<m.Lyrics>? lyricsCompleter;
  m.Lyrics lyricsResult = const m.Lyrics();
  var failLyrics = false;

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async =>
      m.AudioStream(url: 'file:///music/$id.flac', type: 'flac');

  @override
  Future<m.Lyrics> lyrics(String id) {
    if (failLyrics) return Future.error(StateError('lyrics failed'));
    return lyricsCompleter?.future ?? Future.value(lyricsResult);
  }
}

class _Engine implements PlaybackEngine {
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
  Duration duration = Duration.zero;

  void at(double seconds) {
    onDuration?.call(const Duration(seconds: 213));
    onPosition?.call(Duration(milliseconds: (seconds * 1000).round()));
  }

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
  Future<Duration> readDuration() async => duration;
  @override
  Future<void> setVolume(double v) async {}
  @override
  Future<void> setFade(double f) async {}
  @override
  Future<void> stop() async {}
  @override
  Future<void> dispose() async {}
}

Track _track(String id) => Track.of(
  m.Track(
    id: id,
    name: 'Song $id',
    source: 'music',
    artists: const [m.Artist(id: 'a', name: 'Artist')],
    album: const m.Album(
      id: 'al',
      name: 'Album',
      imageUrl: 'https://example.com/cover.jpg',
    ),
    duration: 213000,
    url: 'https://example.com/track',
  ),
);

Future<void> _tick([int ms = 360]) =>
    Future<void>.delayed(Duration(milliseconds: ms));

Future<void> _until(bool Function() done, {String? why}) async {
  for (var i = 0; i < 200; i++) {
    if (done()) return;
    await Future<void>.delayed(const Duration(milliseconds: 10));
  }
  fail(why ?? 'condition was not reached');
}

void _expectJsonSafe(Object? value) {
  expect(() => jsonEncode(value), returnsNormally);
  if (value is Map) {
    for (final e in value.entries) {
      expect(
        '${e.key}'.toLowerCase(),
        isNot(
          anyOf(
            'cookie',
            'cookies',
            'credentials',
            'settings',
            'storage',
            'queue',
          ),
        ),
      );
      _expectJsonSafe(e.value);
    }
  } else if (value is List) {
    for (final x in value) {
      _expectJsonSafe(x);
    }
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late AppState app;
  late _Music music;
  late _Engine engine;

  setUp(() {
    engine = _Engine();
    AppState.engineFactory = () => engine;
    app = AppState();
    app.clearQueue();
    music = _Music();
    app.sources.add(music);
  });

  tearDown(() async {
    await _tick(30);
    app.dispose();
    AppState.engineFactory = AudioEngine.new;
  });

  test(
    'playerStateSnapshot reports playing, paused and stopped state in ms',
    () {
      app.playList([_track('1')]);
      app.position = 62.34;
      final before = DateTime.now().millisecondsSinceEpoch;
      final playing = app.playerStateSnapshot();
      final after = DateTime.now().millisecondsSinceEpoch;

      expect(playing['playing'], true);
      expect(playing['position'], 62340);
      expect(playing['duration'], 213000);
      expect(playing['updatedAt'], inInclusiveRange(before, after));
      final track = playing['track'] as Map;
      expect(track['source'], 'music');
      expect(track['id'], '1');
      expect(track['duration'], 213000);
      expect((track['artists'] as List).single['name'], 'Artist');
      expect((track['album'] as Map)['name'], 'Album');
      _expectJsonSafe(playing);

      app.pause();
      final paused = app.playerStateSnapshot();
      expect(paused['playing'], false);
      expect(paused['position'], 62340);

      app.clearQueue();
      final stopped = app.playerStateSnapshot();
      expect(stopped['track'], isNull);
      expect(stopped['playing'], false);
      expect(stopped['position'], 0);
      expect(stopped.containsKey('duration'), isFalse);
      _expectJsonSafe(stopped);
    },
  );

  test(
    'playerLyricsSnapshot exposes loading, raw and structured lyrics',
    () async {
      final loading = Completer<m.Lyrics>();
      music.lyricsCompleter = loading;
      app.playList([_track('1')]);
      await _tick();
      await _until(
        () => app.playerLyricsSnapshot()['loading'] == true,
        why: 'lyrics fetch did not start',
      );

      var snapshot = app.playerLyricsSnapshot();
      expect((snapshot['track'] as Map)['id'], '1');
      expect(snapshot['loading'], true);
      expect(snapshot['lyrics'], isNull);

      loading.complete(
        const m.Lyrics(
          lrc: '[00:12.00]第一句\n[00:15.50]第二句',
          translation: '[00:12.00]translation',
          lines: [
            m.LyricLine(
              start: 12000,
              end: 15500,
              text: '第一句',
              translation: 'translation',
              words: [m.LyricWord(start: 12000, end: 12400, text: '第')],
            ),
          ],
        ),
      );
      await _until(
        () => app.playerLyricsSnapshot()['loading'] == false,
        why: 'lyrics fetch did not settle',
      );

      snapshot = app.playerLyricsSnapshot();
      expect(snapshot.keys.toSet(), {'track', 'loading', 'lyrics'});
      final lyrics = snapshot['lyrics'] as Map;
      expect(lyrics['lrc'], contains('[00:12.00]第一句'));
      expect(lyrics['translation'], contains('translation'));
      final line = (lyrics['lines'] as List).single as Map;
      expect(line['start'], 12000);
      expect(line['end'], 15500);
      expect(line['text'], '第一句');
      expect(line['translation'], 'translation');
      expect((line['words'] as List).single, {
        'start': 12000,
        'end': 12400,
        'text': '第',
      });
      _expectJsonSafe(snapshot);
    },
  );

  test('lyrics failure is a null snapshot rather than a hanging API', () async {
    music.failLyrics = true;
    app.playList([_track('1')]);
    await _tick();
    await _until(
      () =>
          app.playerLyricsSnapshot()['loading'] == false &&
          app.track.ref != null,
      why: 'failed lyrics did not settle',
    );
    final snapshot = app.playerLyricsSnapshot();
    expect(snapshot['lyrics'], isNull);
    expect(snapshot['loading'], false);
    expect(app.playing, isTrue);
    _expectJsonSafe(snapshot);
  });

  group('lyricsChanged broadcast', () {
    late Directory tmp;
    late String pluginsRoot, dataRoot;

    setUp(() {
      tmp = Directory.systemTemp.createTempSync('ypm_bridge_event_');
      pluginsRoot = p.join(tmp.path, 'plugins');
      dataRoot = p.join(tmp.path, 'data');
    });
    tearDown(() => tmp.delete(recursive: true));

    String writePlugin(String id, {required bool permission}) {
      final dir = p.join(pluginsRoot, id);
      Directory(dir).createSync(recursive: true);
      File(p.join(dir, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': id,
          'name': id,
          'permissions': {
            if (permission) 'player': ['lyrics'],
          },
        }),
      );
      File(p.join(dir, 'index.js')).writeAsStringSync('''
export function lyricsChanged(payload) {
  const n = (host.storage.get("n") ?? 0) + 1;
  host.storage.set("n", n);
  host.storage.set("payload", payload);
  throw new Error("bridge receiver failed");
}
export function playback(args) {
  host.storage.set("playbackN", (host.storage.get("playbackN") ?? 0) + 1);
}
export function read() {
  return {
    n: host.storage.get("n") ?? 0,
    playbackN: host.storage.get("playbackN") ?? 0,
    payload: host.storage.get("payload") ?? null,
  };
}
''');
      return dir;
    }

    Future<Map<String, Object?>> read(PluginSource s) async =>
        ((await s.invoke('read')) as Map).cast<String, Object?>();

    Future<Map<String, Object?>> readWhen(
      PluginSource s,
      bool Function(Map<String, Object?>) done, {
      required String why,
    }) async {
      for (var i = 0; i < 200; i++) {
        final got = await read(s);
        if (done(got)) return got;
        await Future<void>.delayed(const Duration(milliseconds: 10));
      }
      fail(why);
    }

    test('is permission-gated, low-frequency, and failures do not affect playback', () async {
      music.lyricsResult = const m.Lyrics(
        lines: [m.LyricLine(start: 12000, text: '第一句')],
      );
      final permitted = await PluginSource.start(
        writePlugin('bridge.permitted', permission: true),
        dataRoot: dataRoot,
      );
      final denied = await PluginSource.start(
        writePlugin('bridge.denied', permission: false),
        dataRoot: dataRoot,
      );
      app.sources.add(permitted);
      app.sources.add(denied);

      app.playList([_track('1')]);
      await _tick();
      await _until(
        () => app.playerLyricsSnapshot()['loading'] == false,
        why: 'lyrics did not settle',
      );
      Map<String, Object?> got = const {};
      for (var i = 0; i < 200; i++) {
        got = await read(permitted);
        if (got['n'] == 1) break;
        await Future<void>.delayed(const Duration(milliseconds: 10));
      }
      expect(got['n'], 1);
      final payload = got['payload'] as Map;
      expect((payload['track'] as Map)['id'], '1');
      expect(payload['loading'], false);
      expect((payload['lyrics'] as Map)['lines'], hasLength(1));
      _expectJsonSafe(payload);

      final deniedGot = await read(denied);
      expect(deniedGot['n'], 0);
      expect(deniedGot['payload'], isNull);

      // Position frames do not produce lyric events. The receiver throws every
      // time; playback continues because broadcast errors are ignored.
      engine.at(3);
      engine.at(8);
      app.pause();
      await _tick(450);
      expect((await read(permitted))['n'], 1);
      expect(app.playing, isFalse);
      expect((await read(denied))['playbackN'], greaterThanOrEqualTo(1));
    }, timeout: const Timeout(Duration(seconds: 20)));

    test(
      'stop then restarting the same track emits current lyrics again',
      () async {
        music.lyricsResult = const m.Lyrics(
          lines: [m.LyricLine(start: 12000, text: 'Restarted line')],
        );
        final permitted = await PluginSource.start(
          writePlugin('bridge.restart', permission: true),
          dataRoot: dataRoot,
        );
        app.sources.add(permitted);

        app.playList([_track('restart')]);
        await _tick();
        await _until(
          () => app.playerLyricsSnapshot()['loading'] == false,
          why: 'initial lyrics did not settle',
        );
        final first = await readWhen(
          permitted,
          (got) => got['n'] == 1,
          why: 'initial lyricsChanged was not received',
        );
        expect(
          ((first['payload'] as Map)['lyrics'] as Map)['lines'],
          hasLength(1),
        );

        app.clearQueue();
        final stopped = await readWhen(
          permitted,
          (got) => got['n'] == 2,
          why: 'stop lyricsChanged was not received',
        );
        expect((stopped['payload'] as Map)['track'], isNull);
        expect((stopped['payload'] as Map)['lyrics'], isNull);

        app.playList([_track('restart')]);
        await _until(
          () => app.playerLyricsSnapshot()['loading'] == false,
          why: 'restarted lyrics did not settle',
        );
        final restarted = await readWhen(
          permitted,
          (got) => got['n'] == 3,
          why: 'restart lyricsChanged was not received',
        );
        final payload = restarted['payload'] as Map;
        expect((payload['track'] as Map)['id'], 'restart');
        expect(payload['loading'], false);
        final lines = (payload['lyrics'] as Map)['lines'] as List;
        expect((lines.single as Map)['text'], 'Restarted line');

        final snapshot = app.playerLyricsSnapshot();
        expect((snapshot['track'] as Map)['id'], 'restart');
        expect(
          (((snapshot['lyrics'] as Map)['lines'] as List).single
              as Map)['text'],
          'Restarted line',
        );
      },
      timeout: const Timeout(Duration(seconds: 20)),
    );
  });
}
