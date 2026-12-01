import 'dart:async';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/cover_color.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/replay_gain.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/state.dart';

/// Records every opened key; playback never advances by itself.
class _Engine implements PlaybackEngine {
  final opened = <String>[];

  @override
  String? queuedKey;

  @override
  Duration duration = Duration.zero;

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
  Future<Duration> readDuration() async => duration;

  @override
  Future<void> open(
    m.AudioStream s, {
    required String key,
    bool play = true,
    Duration? start,
    String rg = 'no',
    double gainDb = 0,
  }) async {
    opened.add(key);
    queuedKey = null;
  }

  @override
  Future<void> queueNext(
    m.AudioStream s, {
    required String key,
    String rg = 'no',
    double gainDb = 0,
  }) async => queuedKey = key;

  @override
  Future<void> dropQueued() async => queuedKey = null;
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
  Future<void> setVolume(double v) async {}
  @override
  Future<void> setFade(double f) async {}
  @override
  Future<void> stop() async => queuedKey = null;
  @override
  Future<void> dispose() async {}
}

/// A fake remote source served by the test's own HTTP server, so real disk
/// downloads can be observed end to end.
class _Remote extends Source {
  _Remote(this.base, {Set<String>? hlsIds}) : hlsIds = hlsIds ?? {};

  final String base;

  /// Ids whose stream is an HLS manifest: never cacheable as a file.
  final Set<String> hlsIds;

  final streamCalls = <String>[];
  final lyricCalls = <String>[];

  @override
  final m.SourceInfo info = const m.SourceInfo(id: 'remote', name: 'remote');

  @override
  final Set<String> ops = {Op.stream, Op.lyrics};

  @override
  Future<m.Lyrics> lyrics(String id) async {
    lyricCalls.add(id);
    return m.Lyrics(lrc: '[00:00.00]Song $id');
  }

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async {
    streamCalls.add(id);
    if (hlsIds.contains(id)) {
      return m.AudioStream(url: '$base/$id/index.m3u8', type: 'm3u8');
    }
    return m.AudioStream(url: '$base/$id', type: 'mp3');
  }
}

class _Local extends Source {
  @override
  final m.SourceInfo info = const m.SourceInfo(id: 'local', name: 'local');

  @override
  final Set<String> ops = {Op.stream};

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async =>
      m.AudioStream(url: 'file:///music/$id.flac', type: 'flac');
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  // flutter_test replaces HttpClient with a 400-always mock; undo that so the
  // audio cache really downloads from the test's own server
  HttpOverrides.global = null;

  late HttpServer server;
  late _Remote remote;
  late _Engine engine;
  late AppState app;

  /// Requests currently being written, per track id.
  final active = <String, int>{};
  final counts = <String, int>{};
  int maxActive = 0;
  final gates = <String, Completer<void>>{};
  final body = List<int>.generate(512, (i) => i % 251);
  // Unique per test: download connections can outlive their test's server,
  // and a reused port would otherwise attribute straggler requests to the
  // next test
  var token = '';

  void gate(String id) => gates[id] = Completer<void>();

  void release(String id) {
    final g = gates[id];
    if (g != null && !g.isCompleted) g.complete();
  }

  Future<void> serve(HttpRequest req) async {
    final parts = req.uri.pathSegments;
    if (parts.isEmpty || parts.first != token) {
      // Not this test's traffic: close it without touching the counters
      req.response.statusCode = 404;
      await req.response.close();
      return;
    }
    final id = parts.length > 1 ? parts[1] : '';
    // HLS manifest requests are never made by the cache; guard anyway
    if (parts.length > 2) {
      req.response.statusCode = 404;
      await req.response.close();
      return;
    }
    counts[id] = (counts[id] ?? 0) + 1;
    active[id] = (active[id] ?? 0) + 1;
    final total = active.values.fold(0, (a, b) => a + b);
    if (total > maxActive) maxActive = total;
    final res = req.response;
    // dart:io otherwise defaults to text/plain, which the cache rightly
    // refuses to store as audio
    res.headers.contentType = ContentType('audio', 'mpeg');
    try {
      final g = gates[id];
      if (g != null) await g.future;
      for (var i = 0; i < 4; i++) {
        res.add(body);
        await res.flush();
        await Future<void>.delayed(const Duration(milliseconds: 20));
      }
      await res.close();
    } catch (_) {
      // Client aborted: the cancellation path working as intended
    } finally {
      // Entries can outlive their test (server force-closed with a handler
      // still writing); never corrupt the next test's counters
      active[id] = (active[id] ?? 1) - 1;
    }
  }

  Future<void> until(FutureOr<bool> Function() ready, {int ms = 8000}) async {
    final end = DateTime.now().add(Duration(milliseconds: ms));
    while (!await ready()) {
      if (DateTime.now().isAfter(end)) {
        fail('timed out waiting; counts=$counts stream=${remote.streamCalls}');
      }
      await Future<void>.delayed(const Duration(milliseconds: 20));
    }
  }

  Track t(String id, {String source = 'remote', String cover = ''}) => Track.of(
    m.Track(
      id: id,
      name: 'Song $id',
      source: source,
      duration: 180000,
      album: m.Album(id: 'al', name: 'Album', imageUrl: cover),
    ),
  );

  String key(String id) => 'remote:$id';

  Future<bool> cached(String id) =>
      app.audioCache.get('remote@guest/$id').then((s) => s != null);

  setUp(() async {
    AppState.prefetchDelay = const Duration(milliseconds: 80);
    maxActive = 0;
    counts.clear();
    active.clear();
    gates.clear();
    token = 't${DateTime.now().microsecondsSinceEpoch}';
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen(serve);
    remote = _Remote('http://127.0.0.1:${server.port}/$token');
    engine = _Engine();
    AppState.engineFactory = () => engine;
    app = AppState();
    app.clearQueue();
    if (app.shuffle) app.toggleShuffle();
    app.setLoopMode(LoopMode.off);
    app.setGainMode(GainMode.off);
    app.setSleepTimer(null);
    await app.audioCache.clear();
    app.sources.add(remote);
    app.sources.add(_Local());
    // After the app constructor so its disk cache init is undone: no cover
    // colors leak between tests
    CoverColors.instance.resetForTest();
    CoverColors.instance.debugExtractor = (id) async => null;
  });

  tearDown(() async {
    // Unblock every gated response, then give in-flight downloads time to
    // settle before the cache object is torn down, so no straggler writes
    // leak into the next test's shared cache directory
    for (final id in gates.keys.toList()) {
      release(id);
    }
    await Future<void>.delayed(const Duration(milliseconds: 300));
    app.dispose();
    AppState.engineFactory = AudioEngine.new;
    AppState.prefetchDelay = const Duration(milliseconds: 1200);
    CoverColors.instance.resetForTest();
    await server.close(force: true);
  });

  Future<void> start(List<Track> tracks, {int at = 0}) async {
    app.playList(tracks, start: at);
    await until(() => engine.opened.isNotEmpty);
  }

  test('audio lookahead downloads the next 3 remote tracks serially', () async {
    await start([
      for (final id in ['a', 'b', 'c', 'd', 'e']) t(id),
    ]);
    for (final id in ['b', 'c', 'd']) {
      await until(() => counts[id] != null);
    }
    // The 4th upcoming track is outside the audio lookahead
    expect(counts['e'], isNull);
    for (final id in ['b', 'c', 'd']) {
      await until(() => cached(id));
      expect(await cached(id), isTrue, reason: '$id should be cached');
    }
    // The playing track's own download, then one prefetch at a time: never
    // two downloads at once
    expect(maxActive, 1);
  });

  test('lyrics are prefetched for the next 5 tracks', () async {
    await start([
      for (final id in ['a', 'b', 'c', 'd', 'e', 'f', 'g']) t(id),
    ]);
    await until(() => remote.lyricCalls.contains('f'));
    for (final id in ['b', 'c', 'd', 'e', 'f']) {
      expect(remote.lyricCalls, contains(id));
    }
    await Future<void>.delayed(const Duration(milliseconds: 200));
    expect(remote.lyricCalls, isNot(contains('g')));
  });

  test('covers are prefetched for the next 5 tracks', () async {
    final extracted = <String>[];
    CoverColors.instance.debugExtractor = (id) async {
      extracted.add(id);
      return null;
    };
    await start([
      for (final id in ['a', 'b', 'c', 'd', 'e', 'f', 'g'])
        t(id, cover: 'cover-$id'),
    ]);
    await until(() => extracted.contains('cover-f'));
    for (final id in ['b', 'c', 'd', 'e', 'f']) {
      expect(extracted, contains('cover-$id'));
    }
    await Future<void>.delayed(const Duration(milliseconds: 200));
    expect(extracted, isNot(contains('cover-g')));
  });

  test('switching to a track being preloaded promotes its download', () async {
    gate('b');
    await start([
      for (final id in ['a', 'b', 'c']) t(id),
    ]);
    await until(() => (counts['b'] ?? 0) > 0);
    expect((active['b'] ?? 0), 1, reason: 'prefetch of b in progress');

    app.next();
    release('b');
    await until(() => engine.opened.contains(key('b')));

    // The prefetch became the playing track's download: one request total,
    // no cancellation, no restart
    await until(() => cached('b'));
    expect(counts['b'], 1);
    expect(await cached('b'), isTrue);
    expect(app.track.key, key('b'));
    expect(app.playing, isTrue);
  });

  test('removing an upcoming track cancels its prefetch download', () async {
    gate('b');
    await start([
      for (final id in ['a', 'b', 'c', 'd']) t(id),
    ]);
    await until(() => (counts['b'] ?? 0) > 0);

    app.removeQueueAt(1);
    release('b');

    // c moves up in the lookahead and finishes downloading
    await until(() => cached('c'));
    expect(await cached('c'), isTrue);
    // b's download was cancelled mid-flight and never completed nor restarted
    expect(await cached('b'), isFalse);
    expect(counts['b'], 1);
  });

  test('queue edits cancel stale prefetch work before it starts', () async {
    gate('b');
    await start([
      for (final id in ['a', 'b', 'c']) t(id),
    ]);
    await until(() => (counts['b'] ?? 0) > 0);

    // b leaves the queue while its download is in flight, x enters in its
    // place: b stops right away, only live queue entries are fetched
    app.removeQueueAt(1);
    app.addNext(t('x'));
    release('b');
    remote.streamCalls.clear();

    await until(() => cached('x'));
    expect(await cached('x'), isTrue);
    await until(() => cached('c'));
    expect(await cached('c'), isTrue);
    expect(await cached('b'), isFalse);
    expect(counts['b'], 1);
    expect(remote.streamCalls, isNot(contains('b')));
    expect(remote.streamCalls.where((id) => id == 'x').length, 1);
  });

  test(
    'repeat-one prefetches nothing; end of queue has no lookahead',
    () async {
      app.setLoopMode(LoopMode.one);
      await start([
        for (final id in ['a', 'b', 'c']) t(id),
      ]);
      remote.streamCalls.clear();
      await Future<void>.delayed(const Duration(milliseconds: 500));
      expect(remote.streamCalls, isEmpty);

      app.setLoopMode(LoopMode.off);
      app.playList([
        for (final id in ['p', 'q']) t(id),
      ], start: 1);
      await until(() => engine.opened.contains(key('q')));
      remote.streamCalls.clear();
      await Future<void>.delayed(const Duration(milliseconds: 500));
      expect(remote.streamCalls, isEmpty);
    },
  );

  test('repeat-all wraps the lookahead around the end of the queue', () async {
    app.setLoopMode(LoopMode.all);
    await start([
      for (final id in ['a', 'b', 'c']) t(id),
    ]);
    // b and c ahead are downloaded; a wraps into the lookahead but the
    // playing track's own download already cached it
    for (final id in ['b', 'c']) {
      await until(() => cached(id));
      expect(await cached(id), isTrue);
    }
    expect(await cached('a'), isTrue);
    // Every song fetched exactly once, downloads strictly serial
    expect(counts['a'], 1);
    expect(counts['b'], 1);
    expect(counts['c'], 1);
    expect(maxActive, 1);
  });

  test(
    'hls streams are never downloaded but cacheable ones after them are',
    () async {
      remote.hlsIds.add('h');
      await start([
        for (final id in ['a', 'h', 'y']) t(id),
      ]);
      await until(() => cached('y'));
      expect(await cached('y'), isTrue);
      await Future<void>.delayed(const Duration(milliseconds: 300));
      expect(counts['h'], isNull);
      // The URL was still prefetched so skipping to it is fast
      expect(remote.streamCalls, contains('h'));
    },
  );

  test(
    'local files are not audio-prefetched but still get cover lookahead',
    () async {
      final extracted = <String>[];
      CoverColors.instance.debugExtractor = (id) async {
        extracted.add(id);
        return null;
      };
      await start([
        t('a'),
        t('l1', source: 'local', cover: 'cover-l1'),
        t('b'),
        t('c'),
        t('d'),
        t('e'),
      ]);
      // l1 needs no remote audio caching, so b, c, d all fit in the lookahead
      for (final id in ['b', 'c', 'd']) {
        await until(() => cached(id));
        expect(await cached(id), isTrue);
      }
      expect(await cached('e'), isFalse);
      await until(() => extracted.contains('cover-l1'));
      expect(maxActive, 1);
    },
  );

  test(
    'prefetch failure does not affect playback and retries on arrival',
    () async {
      gate('b');
      await start([
        for (final id in ['a', 'b', 'c']) t(id),
      ]);
      await until(() => (counts['b'] ?? 0) > 0);

      // A failed/cancelled prefetch download: playback carries on unaffected
      app.audioCache.cancel('remote@guest/b');
      release('b');
      expect(app.playing, isTrue);
      expect(app.track.key, key('a'));

      app.next();
      await until(() => engine.opened.contains(key('b')));
      // The normal path downloaded b again after the failed prefetch
      await until(() async => (counts['b'] ?? 0) >= 2 && await cached('b'));
      expect(await cached('b'), isTrue);
      expect(app.playing, isTrue);
    },
  );
}
