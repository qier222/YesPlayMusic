import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/media_session.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/state.dart';

class _StubSource extends Source {
  @override
  final m.SourceInfo info = const m.SourceInfo(id: 'local', name: 'local');

  @override
  final Set<String> ops = {Op.stream};

  @override
  Future<m.AudioStream> stream(String id, {String quality = 'high'}) async =>
      m.AudioStream(url: 'file:///music/$id.flac', type: 'flac');
}

class _StubEngine implements PlaybackEngine {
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
  String? get queuedKey => null;

  @override
  Duration duration = const Duration(seconds: 180);

  Duration? sought;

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
  Future<void> seek(Duration d) async => sought = d;

  @override
  Future<void> setVolume(double v) async {}

  @override
  Future<void> setFade(double f) async {}

  @override
  Future<void> stop() async {}

  @override
  Future<void> dispose() async {}
}

Track _track(String id, {String cover = ''}) => Track.of(
  m.Track(
    id: id,
    name: 'Song $id',
    source: 'local',
    duration: 180000,
    artists: const [m.Artist(id: 'a1', name: 'Artist')],
    album: m.Album(id: 'al1', name: 'Album', imageUrl: cover),
  ),
);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late AppState app;
  late MediaSession session;
  late MethodChannel channel;
  late List<MethodCall> outgoing;
  late PlaybackEngine Function() prevFactory;

  setUp(() {
    prevFactory = AppState.engineFactory;
    AppState.engineFactory = _StubEngine.new;
    app = AppState();
    app.sources.add(_StubSource());
    app.clearQueue();
    if (app.shuffle) app.toggleShuffle();
    app.setLoopMode(LoopMode.all);

    outgoing = [];
    channel = const MethodChannel('yesplaymusic/media_test');
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          outgoing.add(call);
          return null;
        });
    session = MediaSession(
      app,
      channel: channel,
      isWindows: true,
      isMacOS: false,
      isLinux: false,
    );
  });

  tearDown(() {
    session.detach();
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
    app.dispose();
    AppState.engineFactory = prevFactory;
  });

  Future<void> dispatch(String method, [Object? arguments]) async {
    final data = const StandardMethodCodec().encodeMethodCall(
      MethodCall(method, arguments),
    );
    await TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .handlePlatformMessage(channel.name, data, (_) {});
  }

  void useLinuxSession() {
    session = MediaSession(
      app,
      channel: channel,
      isWindows: false,
      isMacOS: false,
      isLinux: true,
    );
  }

  test('syncs shuffle, repeat, liked, and clear state changes', () async {
    session.attach();
    outgoing.clear();

    app.playList([_track('1'), _track('2')]);
    await pumpEventQueue();

    final updates = outgoing.where((c) => c.method == 'update').toList();
    expect(updates, isNotEmpty);
    final initial = Map<Object?, Object?>.from(updates.last.arguments as Map);
    expect(initial['title'], 'Song 1');
    expect(initial['artist'], 'Artist');
    expect(initial['album'], 'Album');
    expect(initial['playing'], isTrue);
    expect(initial['shuffle'], isFalse);
    expect(initial['repeat'], isTrue);
    expect(initial['repeatMode'], 'all');
    expect(initial['liked'], isFalse);

    outgoing.clear();
    app.toggleShuffle();
    expect(outgoing.single.method, 'update');
    expect((outgoing.single.arguments as Map)['shuffle'], isTrue);

    outgoing.clear();
    app.setLoopMode(LoopMode.one);
    expect(outgoing.single.method, 'update');
    expect((outgoing.single.arguments as Map)['repeat'], isTrue);
    expect((outgoing.single.arguments as Map)['repeatMode'], 'one');

    outgoing.clear();
    app.setLoopMode(LoopMode.off);
    expect(outgoing.single.method, 'update');
    expect((outgoing.single.arguments as Map)['repeat'], isFalse);
    expect((outgoing.single.arguments as Map)['repeatMode'], 'off');

    outgoing.clear();
    app.toggleLike();
    expect(outgoing.single.method, 'update');
    expect((outgoing.single.arguments as Map)['liked'], isTrue);

    outgoing.clear();
    app.clearQueue();
    expect(outgoing.single.method, 'clear');
  });

  test(
    'dock art preference syncs immediately in every update payload',
    () async {
      session.attach();
      app.playList([_track('1', cover: 'https://img/cover.jpg')]);
      await pumpEventQueue();

      final updates = outgoing.where((c) => c.method == 'update').toList();
      expect(updates, isNotEmpty);
      expect(
        (updates.last.arguments as Map)['dockArt'],
        isTrue,
        reason: 'default on',
      );

      outgoing.clear();
      app.setDockArt(false);
      await pumpEventQueue();
      expect(outgoing.single.method, 'update');
      expect((outgoing.single.arguments as Map)['dockArt'], isFalse);

      outgoing.clear();
      app.setDockArt(true);
      await pumpEventQueue();
      expect(outgoing.single.method, 'update');
      expect((outgoing.single.arguments as Map)['dockArt'], isTrue);
    },
  );

  test('handles playback, shuffle, repeat, stop, and like commands', () async {
    session.attach();
    app.playList([_track('1'), _track('2')]);
    await pumpEventQueue();
    app.seekTo(42);

    await dispatch('pause');
    expect(app.playing, isFalse);

    await dispatch('play');
    expect(app.playing, isTrue);

    await dispatch('stop');
    expect(app.playing, isFalse);
    expect(app.position, 0);
    expect(app.queue, hasLength(2));

    await dispatch('shuffle', true);
    expect(app.shuffle, isTrue);
    await dispatch('shuffle', true);
    expect(app.shuffle, isTrue);
    await dispatch('shuffle');
    expect(app.shuffle, isFalse);

    await dispatch('repeat', false);
    expect(app.repeatMode, LoopMode.off);
    await dispatch('repeat', true);
    expect(app.repeatMode, LoopMode.all);
    await dispatch('repeat', 'one');
    expect(app.repeatMode, LoopMode.one);
    await dispatch('repeat', true);
    expect(app.repeatMode, LoopMode.one);
    await dispatch('repeat', 'all');
    expect(app.repeatMode, LoopMode.all);
    await dispatch('repeat');
    expect(app.repeatMode, LoopMode.one);
    await dispatch('repeat', 'off');
    expect(app.repeatMode, LoopMode.off);

    await dispatch('like');
    expect(app.isLiked, isTrue);
    await dispatch('like');
    expect(app.isLiked, isFalse);

    await dispatch('seek', 25.5);
    expect(app.position, 25.5);

    await dispatch('next');
    expect(app.track.ref?.id, '2');

    app.seekTo(0);
    await dispatch('previous');
    expect(app.track.ref?.id, '1');

    await dispatch('openNowPlaying');
    expect(app.npOpen, isTrue);
  });

  test('ignores like command when queue is empty', () async {
    session.attach();
    await dispatch('like');
    expect(app.liked, isEmpty);
  });

  test(
    'linux sync exposes MPRIS metadata, loop, volume, and artwork',
    () async {
      useLinuxSession();
      session.attach();
      app.playList([
        _track('1', cover: 'https://example.com/cover.jpg'),
        _track('2'),
      ]);
      await pumpEventQueue();

      final updates = outgoing.where((c) => c.method == 'update').toList();
      expect(updates, isNotEmpty);
      final initial = Map<Object?, Object?>.from(updates.last.arguments as Map);
      expect(initial['key'], 'local:1');
      expect(initial['repeatMode'], 'all');
      expect(initial['volume'], app.effectiveVolume);
      expect(initial['art'], 'https://example.com/cover.jpg');

      outgoing.clear();
      app.setLoopMode(LoopMode.one);
      expect(outgoing.single.method, 'update');
      expect((outgoing.single.arguments as Map)['repeatMode'], 'one');

      outgoing.clear();
      app.setVolume(0.4);
      expect(outgoing.single.method, 'update');
      expect((outgoing.single.arguments as Map)['volume'], 0.4);

      outgoing.clear();
      app.clearQueue();
      expect(outgoing.single.method, 'clear');
    },
  );

  test('linux commands map MPRIS loop status and volume', () async {
    useLinuxSession();
    session.attach();
    app.playList([_track('1'), _track('2')]);
    await pumpEventQueue();

    app.pause();
    await dispatch('next', false);
    expect(app.track.ref?.id, '2');
    expect(app.playing, isFalse);
    await dispatch('previous', false);
    expect(app.track.ref?.id, '1');
    expect(app.playing, isFalse);
    await dispatch('next');
    expect(app.track.ref?.id, '2');
    expect(app.playing, isTrue);

    await dispatch('repeat', 'Track');
    expect(app.repeatMode, LoopMode.one);
    await dispatch('repeat', 'None');
    expect(app.repeatMode, LoopMode.off);
    await dispatch('repeat', 'Playlist');
    expect(app.repeatMode, LoopMode.all);
    await dispatch('repeat', 'invalid');
    expect(app.repeatMode, LoopMode.all);

    await dispatch('volume', 0);
    expect(app.volume, 0);
    expect(app.muted, isTrue);
    await dispatch('volume', 0.5);
    expect(app.volume, 0.5);
    expect(app.muted, isFalse);
  });
}
