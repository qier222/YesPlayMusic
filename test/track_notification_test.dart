import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/track_notification.dart';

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
  Future<void> seek(Duration d) async {}

  @override
  Future<void> setVolume(double v) async {}

  @override
  Future<void> setFade(double f) async {}

  @override
  Future<void> stop() async {}

  @override
  Future<void> dispose() async {}
}

Track _track(
  String id, {
  String title = '',
  String artist = 'Artist',
  String album = 'Album',
  String cover = '',
}) => Track.of(
  m.Track(
    id: id,
    name: title.isEmpty ? 'Song $id' : title,
    source: 'local',
    duration: 180000,
    artists: artist.isEmpty ? const [] : [m.Artist(id: 'a1', name: artist)],
    album: m.Album(id: 'al1', name: album, imageUrl: cover),
  ),
);

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));
File _playerFile() => File(p.join(AppState.supportDir(), 'player.json'));

void _cleanFiles() {
  for (final f in [_prefsFile(), _playerFile()]) {
    if (f.existsSync()) f.deleteSync();
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  late MethodChannel channel;
  late List<MethodCall> calls;
  late PlaybackEngine Function() prevFactory;

  setUp(() {
    _cleanFiles();
    prevFactory = AppState.engineFactory;
    AppState.engineFactory = _StubEngine.new;
    calls = [];
    channel = const MethodChannel('yesplaymusic/notifications_test');
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          calls.add(call);
          return null;
        });
  });

  tearDown(() {
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, null);
    AppState.engineFactory = prevFactory;
    _cleanFiles();
  });

  test(
    'trackChangeNotification defaults to true and persists to prefs.json',
    () {
      final app1 = AppState();
      addTearDown(app1.dispose);
      expect(app1.trackChangeNotification, isTrue);

      app1.setTrackChangeNotification(false);
      expect(app1.trackChangeNotification, isFalse);

      final raw = jsonDecode(_prefsFile().readAsStringSync()) as Map;
      expect(raw['trackChangeNotification'], isFalse);

      final app2 = AppState();
      addTearDown(app2.dispose);
      expect(app2.trackChangeNotification, isFalse);

      app2.setTrackChangeNotification(true);
      final app3 = AppState();
      addTearDown(app3.dispose);
      expect(app3.trackChangeNotification, isTrue);
    },
  );

  test('omits album and sends empty body when artist is missing', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: Duration.zero,
      resolveArtwork: (_) async => null,
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.playList([
      _track(
        '1',
        title: '  Song 1  ',
        artist: '  Artist A  ',
        album: 'Album X',
      ),
      _track('2', title: 'Song 2', artist: '', album: 'Album Y'),
    ]);
    await pumpEventQueue();
    expect(calls, hasLength(1));
    final first = Map<Object?, Object?>.from(calls.single.arguments as Map);
    expect(first['title'], 'Song 1');
    expect(first['body'], 'Artist A');
    expect(first.containsKey('album'), isFalse);
    expect(first.containsKey('subtitle'), isFalse);

    calls.clear();
    app.next();
    await pumpEventQueue();
    expect(calls, hasLength(1));
    final second = Map<Object?, Object?>.from(calls.single.arguments as Map);
    expect(second['title'], 'Song 2');
    expect(second['body'], '');
    expect(second.containsKey('album'), isFalse);
    expect(second.containsKey('subtitle'), isFalse);
  });

  test('triggers on track change while playing, not on pause/resume or metadata refresh', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: Duration.zero,
      resolveArtwork: (_) async => null,
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.playList([_track('1'), _track('2')]);
    await pumpEventQueue();
    expect(calls, hasLength(1));
    final first = Map<Object?, Object?>.from(calls.single.arguments as Map);
    expect(calls.single.method, 'show');
    expect(first['id'], TrackNotificationService.notificationId);
    expect(first['title'], 'Song 1');
    expect(first['body'], 'Artist');
    expect(first.containsKey('album'), isFalse);
    expect(first.containsKey('subtitle'), isFalse);

    // Pause and resume same track: no duplicate notification.
    calls.clear();
    app.pause();
    await pumpEventQueue();
    app.play();
    await pumpEventQueue();
    expect(calls, isEmpty);

    // Silent metadata / UI state refresh while playing same track: no duplicate.
    app.toggleLike();
    app.toggleShuffle();
    await pumpEventQueue();
    expect(calls, isEmpty);

    // Switch to next track: triggers notification.
    app.next();
    await pumpEventQueue();
    expect(calls, hasLength(1));
    expect((calls.single.arguments as Map)['title'], 'Song 2');
  });

  test(
    'does not misfire on startup restored queue or resuming restored track',
    () async {
      final t1 = m.Track(
        id: 'restored-1',
        name: 'Restored Song',
        source: 'local',
        duration: 180000,
        artists: const [m.Artist(id: 'a1', name: 'Artist')],
        album: const m.Album(id: 'al1', name: 'Album'),
      );
      final t2 = m.Track(
        id: 'restored-2',
        name: 'Next Song',
        source: 'local',
        duration: 180000,
        artists: const [m.Artist(id: 'a1', name: 'Artist')],
        album: const m.Album(id: 'al1', name: 'Album'),
      );
      _playerFile().parent.createSync(recursive: true);
      _playerFile().writeAsStringSync(
        jsonEncode({
          'tracks': [t1.toJson(), t2.toJson()],
          'index': 0,
          'position': 42,
          'from': '',
          'name': '',
          'shuffle': false,
          'repeat': 'all',
        }),
      );

      final app = AppState();
      addTearDown(app.dispose);
      app.sources.add(_StubSource());
      expect(app.track.title, 'Restored Song');
      expect(app.playing, isFalse);

      final service = TrackNotificationService(
        app,
        channel: channel,
        debounce: Duration.zero,
        resolveArtwork: (_) async => null,
        supported: true,
      );
      service.attach();
      addTearDown(service.detach);

      await pumpEventQueue();
      expect(calls, isEmpty);

      // Resuming the restored track should not trigger a track-change notification.
      app.play();
      await pumpEventQueue();
      expect(calls, isEmpty);

      // Actually switching to the next track triggers a notification.
      app.next();
      await pumpEventQueue();
      expect(calls, hasLength(1));
      expect((calls.single.arguments as Map)['title'], 'Next Song');
    },
  );

  test('does not fire when disabled and does not fire stale notification when re-enabled', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: Duration.zero,
      resolveArtwork: (_) async => null,
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.setTrackChangeNotification(false);
    app.playList([_track('1'), _track('2'), _track('3')]);
    await pumpEventQueue();
    expect(calls, isEmpty);

    app.next();
    await pumpEventQueue();
    expect(calls, isEmpty);

    // Re-enabling while still on Song 2 should not immediately pop Song 2.
    app.setTrackChangeNotification(true);
    await pumpEventQueue();
    expect(calls, isEmpty);

    // Switching to Song 3 now notifies.
    app.next();
    await pumpEventQueue();
    expect(calls, hasLength(1));
    expect((calls.single.arguments as Map)['title'], 'Song 3');
  });

  test('does not notify when stepping to next track without playing', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: Duration.zero,
      resolveArtwork: (_) async => null,
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.playList([_track('1'), _track('2')]);
    await pumpEventQueue();
    calls.clear();

    app.next(play: false);
    await pumpEventQueue();
    expect(calls, isEmpty);
  });

  test('debounces rapid track skips to the latest track', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: const Duration(milliseconds: 60),
      resolveArtwork: (_) async => null,
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.playList([_track('1'), _track('2'), _track('3'), _track('4')]);
    app.next();
    app.next();
    app.next();

    await Future<void>.delayed(const Duration(milliseconds: 120));
    await pumpEventQueue();
    expect(calls, hasLength(1));
    expect((calls.single.arguments as Map)['title'], 'Song 4');
  });

  test('still delivers notification when artwork resolution fails', () async {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_StubSource());
    final service = TrackNotificationService(
      app,
      channel: channel,
      debounce: Duration.zero,
      resolveArtwork: (_) async => throw Exception('network error'),
      supported: true,
    );
    service.attach();
    addTearDown(service.detach);

    app.playList([_track('1', cover: 'https://example.com/cover.jpg')]);
    await pumpEventQueue();
    expect(calls, hasLength(1));
    final payload = Map<Object?, Object?>.from(calls.single.arguments as Map);
    expect(payload['title'], 'Song 1');
    expect(payload.containsKey('artworkPath'), isFalse);
  });
}
