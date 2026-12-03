import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart' show listEquals;
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/state.dart';

/// Fake local source so engine-backed playback tests never touch the network.
class _FakeLocal extends Source {
  @override
  final m.SourceInfo info = const m.SourceInfo(id: 'local', name: 'local');

  @override
  final Set<String> ops = {Op.stream};

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async =>
      m.AudioStream(url: 'file:///music/$id.flac', type: 'flac');
}

class _UnavailableSource extends Source {
  @override
  final m.SourceInfo info = const m.SourceInfo(id: 'flaky', name: 'flaky');

  @override
  final Set<String> ops = {Op.stream};

  final calls = <String>[];
  final playable = <String>{};

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async {
    calls.add(id);
    if (!playable.contains(id)) {
      throw const SourceError(SourceErrorKind.unavailable, 'gone');
    }
    return m.AudioStream(url: 'file:///music/$id.flac', type: 'flac');
  }
}

/// Fake playback engine recording open/play/pause/seek calls.
class _FakeEngine implements PlaybackEngine {
  final opens = <({String key, bool play})>[];
  final seeks = <Duration>[];
  int playCalls = 0;
  int pauseCalls = 0;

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
  }) async {
    opens.add((key: key, play: play));
  }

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
  Future<void> play() async => playCalls++;
  @override
  Future<void> pause() async => pauseCalls++;
  @override
  Future<void> seek(Duration d) async => seeks.add(d);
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

/// Songs with no matching source: _sync fails right away when fetching the URL, without creating a playback engine.
Track _t(String id) => Track.of(
  m.Track(id: id, name: 'Song $id', source: 'nosrc', duration: 180000),
);

Track _flakyTrack(String id) => Track.of(
  m.Track(id: id, name: 'Song $id', source: 'flaky', duration: 180000),
);

List<String> _ids(AppState a) => [for (final t in a.queue) t.ref!.id];

/// Waits for _sync to fail fetching the URL and drop the song (otherwise selecting the same song again would touch the real playback engine).
Future<void> _settle() =>
    Future<void>.delayed(const Duration(milliseconds: 350));

class _DislikeSource extends Source {
  @override
  final info = const m.SourceInfo(id: 'nosrc', name: 'Station source');

  @override
  final ops = {Op.dislike};

  final disliked = <(String, String)>[];

  @override
  Future<void> dislike(String id, {String station = ''}) async {
    disliked.add((id, station));
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late AppState app;
  setUp(() {
    app = AppState();
    app.clearQueue();
    if (app.shuffle) app.toggleShuffle();
  });
  tearDown(() async {
    await _settle(); // wait for the pending _sync to finish, then dispose
    app.dispose();
  });

  final ids = [for (var i = 0; i < 8; i++) '$i'];

  test('playList 从指定位置开始，越界时夹紧', () {
    app.playList([for (final i in ids) _t(i)], start: 3);
    expect(app.index, 3);
    expect(app.track.ref!.id, '3');
    app.playList([for (final i in ids) _t(i)], start: 99);
    expect(app.index, 7);
  });

  test('随机播放整张：打开随机，从第一个位置放，每首都在；关掉回到原顺序', () {
    app.playList([for (final i in ids) _t(i)], shuffled: true);
    expect(app.shuffle, isTrue);
    expect(app.index, 0);
    expect(_ids(app).toSet(), ids.toSet());
    final first = app.track.ref!.id;
    app.toggleShuffle();
    expect(_ids(app), ids);
    expect(app.track.ref!.id, first);
  });

  test('按顺序播放：关掉随机模式', () {
    app.toggleShuffle();
    app.playList([for (final i in ids) _t(i)], shuffled: false);
    expect(app.shuffle, isFalse);
    expect(_ids(app), ids);
  });

  test('next / prev / repeat', () async {
    app.playList([for (final i in ids.take(3)) _t(i)]);
    await _settle();
    app.setLoopMode(LoopMode.all);
    app.next();
    app.next();
    expect(app.index, 2);
    app.next(); // repeat wraps back to the first song
    expect(app.index, 0);
    await _settle();
    app.setLoopMode(LoopMode.off); // turn repeat off
    app.playQueueAt(2);
    await _settle();
    app.next();
    expect(app.index, 2);
    expect(app.playing, isFalse);
    app.prev();
    expect(app.index, 1);
    await _settle();
    app.position = 10;
    // Played over 3 seconds: back to the start, not the previous song
    app.prev();
    expect(app.index, 1);
    expect(app.position, 0);
  });

  test('repeat mode cycles off -> all -> one -> off', () {
    app.setLoopMode(LoopMode.off);
    expect(app.repeatMode, LoopMode.off);
    expect(app.repeat, isFalse);

    app.toggleRepeat();
    expect(app.repeatMode, LoopMode.all);
    expect(app.repeat, isTrue);

    app.toggleRepeat();
    expect(app.repeatMode, LoopMode.one);
    expect(app.repeat, isTrue);

    app.toggleRepeat();
    expect(app.repeatMode, LoopMode.off);
    expect(app.repeat, isFalse);
  });

  test(
    'flushPlayerState persists recovery data through the async writer',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);
      app.sources.add(_FakeLocal());

      Track localTrack(String id) => Track.of(
        m.Track(id: id, name: 'Song $id', source: 'local', duration: 180000),
      );
      final original = [for (final id in ids.take(4)) localTrack(id)];
      app.playList(original, start: 1, from: 'library');
      app.setLoopMode(LoopMode.one);
      app.toggleShuffle();
      final shuffled = _ids(app);
      app.position = 12.8;

      await app.flushPlayerState();
      final saved = File('${AppState.supportDir()}/player.json');
      final j = (jsonDecode(saved.readAsStringSync()) as Map)
          .cast<String, Object?>();
      expect(j['position'], 12);
      expect(j['from'], 'library');
      expect(j['repeat'], 'one');

      app.dispose();
      app = AppState();
      expect(_ids(app), shuffled);
      expect(app.index, 1);
      expect(app.position, 12);
      expect(app.queueFrom, 'library');
      expect(app.repeatMode, LoopMode.one);
      app.toggleShuffle();
      expect(_ids(app), ids.take(4));
    },
  );

  test('player.json restores legacy bool and string repeat values', () {
    final saved = File('${AppState.supportDir()}/player.json');
    saved.parent.createSync(recursive: true);
    final cases = <(Object?, LoopMode)>[
      (true, LoopMode.all),
      (false, LoopMode.off),
      ('all', LoopMode.all),
      ('one', LoopMode.one),
      ('off', LoopMode.off),
      (null, LoopMode.all),
      ('unexpected', LoopMode.all),
    ];
    for (final (raw, expected) in cases) {
      app.dispose();
      saved.writeAsStringSync(
        jsonEncode({
          'tracks': [_t('0').ref!.toJson()],
          'index': 0,
          'repeat': ?raw,
        }),
      );
      app = AppState();
      expect(app.repeatMode, expected, reason: 'raw=$raw');
    }
  });

  test('removeQueueAt 维持当前歌曲', () {
    app.playList([for (final i in ids.take(5)) _t(i)], start: 2);
    app.removeQueueAt(0);
    expect(app.track.ref!.id, '2');
    app.removeQueueAt(3); // remove one after the current
    expect(app.track.ref!.id, '2');
    expect(_ids(app), ['1', '2', '3']);
    app.removeQueueAt(1); // remove the current one: continue with the next
    expect(app.track.ref!.id, '3');
    app.removeQueueAt(-1);
    app.removeQueueAt(99);
    expect(app.queue, hasLength(2));
  });

  test('删掉最后一首当前歌：落到新的最后一首', () {
    app.playList([for (final i in ids.take(3)) _t(i)], start: 2);
    app.removeQueueAt(2);
    expect(app.index, 1);
    expect(app.track.ref!.id, '1');
  });

  test('只剩一首时删除等于清空', () {
    app.playList([_t('a')]);
    app.removeQueueAt(0);
    expect(app.queue, isEmpty);
    expect(app.playing, isFalse);
    expect(app.track, same(Track.none));
  });

  test('打开随机：当前这首不动，后面的打乱，歌不多不少', () {
    app.playList([for (final i in ids) _t(i)], start: 2);
    app.toggleShuffle();
    expect(app.track.ref!.id, '2');
    expect(_ids(app).take(3), ['0', '1', '2']);
    expect(_ids(app).toSet(), ids.toSet());
  });

  test('关掉随机：恢复原顺序，随机期间加的歌接在后面', () {
    app.playList([for (final i in ids) _t(i)], start: 2);
    app.toggleShuffle();
    app.addToQueue(_t('x'));
    app.next();
    final cur = app.track.ref!.id;
    app.toggleShuffle();
    expect(_ids(app), [...ids, 'x']);
    expect(app.track.ref!.id, cur);
  });

  test(
    'turning shuffle off after relaunch restores the original queue',
    () async {
      app.playList([for (final i in ids) _t(i), _t('2')], start: 2);
      final original = _ids(app);
      for (var attempt = 0; attempt < 10; attempt++) {
        app.toggleShuffle();
        if (!listEquals(_ids(app), original)) break;
        app.toggleShuffle();
      }
      expect(app.shuffle, isTrue);
      expect(_ids(app), isNot(original));
      final remaining = [...original]..remove('1');
      app.removeQueueAt(1);
      app.addNext(_t('x'));
      final shuffled = _ids(app);
      await _settle();
      app.dispose();
      app = AppState();

      expect(app.shuffle, isTrue);
      expect(_ids(app), shuffled);
      final current = app.track;
      app.toggleShuffle();
      expect(_ids(app), [...remaining, 'x']);
      expect(app.index, 1);
      expect(app.track, same(current));
    },
  );

  test('随机期间删掉的歌，关掉随机后不会回来', () {
    app.playList([for (final i in ids) _t(i)], start: 0);
    app.toggleShuffle();
    final victim = _ids(app)[3];
    app.removeQueueAt(3);
    app.toggleShuffle();
    expect(_ids(app), isNot(contains(victim)));
    expect(_ids(app), hasLength(7));
    expect(app.track.ref!.id, '0');
  });

  test(
    'Play Next keeps a queued copy in added order across relaunch',
    () async {
      app.playList([_t('a'), _t('b'), _t('c')]);
      app.toggleShuffle();
      final upcoming = app.queue.last;
      app.addNext(_t('x'));
      app.addNext(upcoming);
      await _settle();
      app.dispose();
      app = AppState();

      app.toggleShuffle();
      expect(_ids(app), ['a', 'b', 'c', upcoming.ref!.id, 'x']);
    },
  );

  test(
    'adding an existing queued track after relaunch keeps both copies',
    () async {
      app.playList([_t('a'), _t('b'), _t('c')]);
      app.toggleShuffle();
      await _settle();
      app.dispose();
      app = AppState();
      final upcoming = app.queue.last;

      app.addNext(upcoming);
      app.addToQueue(upcoming);
      app.toggleShuffle();
      expect(_ids(app), ['a', 'b', 'c', upcoming.ref!.id, upcoming.ref!.id]);
    },
  );

  test('a saved shuffled queue without original order keeps its order', () {
    app.dispose();
    final saved = File('${AppState.supportDir()}/player.json');
    saved.parent.createSync(recursive: true);
    saved.writeAsStringSync(
      jsonEncode({
        'tracks': [
          for (final id in ['2', '0', '1']) _t(id).ref!.toJson(),
        ],
        'index': 1,
        'shuffle': true,
      }),
    );
    app = AppState();

    expect(app.shuffle, isTrue);
    app.toggleShuffle();
    expect(app.shuffle, isFalse);
    expect(_ids(app), ['2', '0', '1']);
    expect(app.index, 1);
  });

  for (final relaunch in [false, true]) {
    test(
      'Shuffle off does not bring back disliked songs (relaunch: $relaunch)',
      () async {
        const original = ['a', 'b', 'c', 'd'];
        app.playList([
          for (final i in original) _t(i),
        ], from: 'station:nosrc/radio');
        app.toggleShuffle();
        await _settle();
        if (relaunch) {
          app.dispose();
          app = AppState();
        }
        final source = _DislikeSource();
        app.sources.add(source);

        final upcoming = app.queue.last;
        final current = app.track;
        await app.dislike(upcoming);
        await app.dislike(current);
        final dislikedIds = {upcoming.ref!.id, current.ref!.id};
        expect(source.disliked, [
          (upcoming.ref!.id, 'radio'),
          (current.ref!.id, 'radio'),
        ]);
        expect(_ids(app), isNot(anyElement(dislikedIds.contains)));
        final next = app.track;
        app.toggleShuffle();
        expect(_ids(app), [
          for (final id in original)
            if (!dislikedIds.contains(id)) id,
        ]);
        expect(app.track, same(next));
      },
    );
  }

  test('playTrack：队列里有就跳过去，没有就插在当前之后', () async {
    app.playList([for (final i in ids.take(3)) _t(i)]);
    app.playTrack(_t('2'));
    expect(app.index, 2);
    await _settle();
    app.playQueueAt(0);
    app.playTrack(_t('new'));
    expect(_ids(app), ['0', 'new', '1', '2']);
    expect(app.index, 1);
  });

  test('addNext 插到当前之后，空队列时直接加', () {
    app.addNext(_t('a'));
    expect(_ids(app), ['a']);
    app.playList([for (final i in ids.take(3)) _t(i)]);
    app.addNext(_t('n'));
    expect(_ids(app), ['0', 'n', '1', '2']);
  });

  test('upNext / nextTrack', () {
    app.playList([for (final i in ids.take(3)) _t(i)], start: 1);
    expect([for (final t in app.upNext) t.ref!.id], ['2']);
    app.playQueueAt(2);
    app.setLoopMode(LoopMode.all);
    expect(app.nextTrack!.ref!.id, '0');
    app.setLoopMode(LoopMode.one);
    expect(app.nextTrack!.ref!.id, '2');
    app.setLoopMode(LoopMode.off);
    expect(app.nextTrack, isNull);
  });

  test(
    'unavailable stream errors skip ahead until a playable track opens',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);

      final source = _UnavailableSource()..playable.add('good');
      app.sources.add(source);
      app.playList([
        _flakyTrack('bad-1'),
        _flakyTrack('good'),
        _flakyTrack('bad-2'),
      ]);
      await _settle();
      await _settle();

      expect(source.calls, ['bad-1', 'good']);
      expect(app.index, 1);
      expect(app.playing, isTrue);
      expect(app.track.ref!.id, 'good');
      expect(eng.opens, [(key: _flakyTrack('good').key, play: true)]);
    },
  );

  test(
    'all unavailable tracks are tried once before repeat playback stops',
    () async {
      final source = _UnavailableSource();
      app.sources.add(source);
      app.setLoopMode(LoopMode.all);
      app.playList([_flakyTrack('bad-1'), _flakyTrack('bad-2')]);
      await _settle();
      await _settle();

      expect(source.calls, ['bad-1', 'bad-2']);
      expect(app.playing, isFalse);
    },
  );

  test(
    'repeat one skips an unavailable track when a playable one follows',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);

      final source = _UnavailableSource()..playable.add('good');
      app.sources.add(source);
      app.setLoopMode(LoopMode.one);
      app.playList([_flakyTrack('bad'), _flakyTrack('good')]);
      await _settle();
      await _settle();

      expect(source.calls, ['bad', 'good']);
      expect(app.index, 1);
      expect(app.playing, isTrue);
    },
  );

  test(
    'repeat one with a single unavailable track stops instead of looping',
    () async {
      final source = _UnavailableSource();
      app.sources.add(source);
      app.setLoopMode(LoopMode.one);
      app.playList([_flakyTrack('bad')]);
      await _settle();
      await _settle();

      expect(source.calls, ['bad']);
      expect(app.index, 0);
      expect(app.playing, isFalse);
    },
  );

  test(
    'an unavailable failure arriving while paused does not advance the queue',
    () async {
      final prevFactory = AppState.engineFactory;
      AppState.engineFactory = _FakeEngine.new;
      addTearDown(() => AppState.engineFactory = prevFactory);

      final source = _UnavailableSource()..playable.add('good');
      app.sources.add(source);
      app.setLoopMode(LoopMode.all);
      app.playList([_flakyTrack('bad'), _flakyTrack('good')]);
      // Pausing before the 300 ms stream debounce resolves means the failure
      // arrives while the user is not listening: the queue must stay put.
      app.pause();
      await _settle();
      await _settle();

      expect(source.calls, ['bad']);
      expect(app.index, 0);
      expect(app.playing, isFalse);
    },
  );

  test(
    'skips re-arm after direct selection once natural playback continues',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);

      final source = _UnavailableSource()..playable.addAll(['good', 'good2']);
      app.sources.add(source);
      app.setLoopMode(LoopMode.off);
      app.playList([
        _flakyTrack('good'),
        _flakyTrack('bad-auto'),
        _flakyTrack('good2'),
      ]);
      await _settle();
      expect(app.track.ref!.id, 'good');
      // The directly selected song fails without skipping (suppression applies
      // to that one load), and playback stops there.
      app.playTrack(_flakyTrack('bad-sel'));
      await _settle();
      expect(app.playing, isFalse);
      // Go back to the playable song; its open consumes nothing but proves a
      // successful load. Its natural completion then advances past the failed
      // selection onto the next unavailable song, which must auto-skip: the
      // suppression latch must not survive into natural playback.
      app.playQueueAt(0);
      await _settle();
      expect(app.playing, isTrue);
      eng.onCompleted!();
      await _settle();
      await _settle();
      await _settle();

      expect(source.calls, contains('bad-auto'));
      expect(app.track.ref!.id, 'good2');
      expect(app.playing, isTrue);
    },
  );

  test(
    'directly selecting an unavailable track only reports the error',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);

      final source = _UnavailableSource()..playable.add('good');
      app.sources.add(source);
      app.playList([_flakyTrack('good')]);
      await _settle();
      app.playTrack(_flakyTrack('bad'));
      await _settle();

      expect(source.calls, ['good', 'bad']);
      expect(app.index, 1);
      expect(app.playing, isFalse);
    },
  );

  test(
    'prev while paused starts playback on both seek-to-start and track switch',
    () async {
      final prevFactory = AppState.engineFactory;
      final eng = _FakeEngine();
      AppState.engineFactory = () => eng;
      addTearDown(() => AppState.engineFactory = prevFactory);

      Track localTrack(String id) => Track.of(
        m.Track(id: id, name: 'Song $id', source: 'local', duration: 180000),
      );
      Future<void> tick() =>
          Future<void>.delayed(const Duration(milliseconds: 30));

      app.sources.add(_FakeLocal());
      final t0 = localTrack('0');
      final t1 = localTrack('1');
      app.playList([t0, t1], start: 1);
      await tick();
      expect(eng.opens, [(key: t1.key, play: true)]);

      // Pause, advance past 3s, and press prev: restarts current track and resumes playback
      app.pause();
      await tick();
      expect(app.playing, isFalse);
      app.position = 10;
      app.prev();
      await tick();
      expect(app.index, 1);
      expect(app.position, 0);
      expect(app.playing, isTrue);
      expect(eng.seeks, [Duration.zero]);
      expect(eng.playCalls, 1);

      // Pause within first 3s and press prev: switches to previous track and starts playing
      app.pause();
      await tick();
      expect(app.playing, isFalse);
      app.position = 1;
      app.prev();
      await tick();
      expect(app.index, 0);
      expect(app.position, 0);
      expect(app.playing, isTrue);
      expect(eng.opens.last, (key: t0.key, play: true));

      // Pause on the first track (index == 0) and press prev: restarts from 0 and resumes playback
      app.pause();
      await tick();
      expect(app.playing, isFalse);
      app.position = 1;
      app.prev();
      await tick();
      expect(app.index, 0);
      expect(app.position, 0);
      expect(app.playing, isTrue);
      expect(eng.seeks.length, 2);
      expect(eng.playCalls, 2);
    },
  );
}
