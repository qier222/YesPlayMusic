// Shared fake playback engine for UI e2e tests (integration_test/).
//
// Implements PlaybackEngine without libmpv: every call is recorded, and the
// tests drive playback state themselves by calling the emitted callbacks
// (position/duration/playing/completed). Nothing happens on a timer, so tests
// stay deterministic. Designed so test/ unit tests can converge on it later.
import 'package:yesplaymusic/music/eq.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/player.dart';

class FakePlaybackEngine implements PlaybackEngine {
  /// Every open() call: the track key and whether playback should start.
  final opens = <({String key, bool play, Duration? start})>[];

  /// Every play/pause/seek/stop the app asked the engine for.
  int playCalls = 0;
  int pauseCalls = 0;
  int stopCalls = 0;
  final seeks = <Duration>[];
  final queuedKeys = <String>[];

  /// True while the engine is "playing" (driven by play()/pause()).
  bool isPlaying = false;

  /// Position/duration the engine reports on the next [tick]; tests set these.
  Duration position = Duration.zero;
  Duration trackDuration = const Duration(minutes: 3);

  /// Emitted while open() runs, so a test can fail open for specific keys.
  String? failOpenForKey;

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
  Duration get duration => trackDuration;

  /// Reports the current position (and duration once) to the app, like mpv's
  // position timer would while playing.
  void tick([Duration? at]) {
    if (at != null) position = at;
    onPosition?.call(position);
  }

  /// Simulates the track ending naturally.
  void complete() => onCompleted?.call();

  /// Simulates mpv advancing to a queued gapless track by itself.
  void advance(String key) {
    queuedKey = null;
    onAdvanced?.call(key);
  }

  @override
  Future<void> open(
    m.AudioStream s, {
    required String key,
    bool play = true,
    Duration? start,
    String rg = 'no',
    double gainDb = 0,
  }) async {
    if (failOpenForKey == key) {
      throw StateError('fake engine: cannot open $key');
    }
    opens.add((key: key, play: play, start: start));
    isPlaying = play;
    position = start ?? Duration.zero;
    // mpv reports the duration as soon as the file is demuxed.
    onDuration?.call(trackDuration);
    onPlaying?.call(play);
  }

  @override
  Future<void> queueNext(
    m.AudioStream s, {
    required String key,
    String rg = 'no',
    double gainDb = 0,
  }) async {
    queuedKey = key;
    queuedKeys.add(key);
  }

  @override
  Future<void> dropQueued() async {
    queuedKey = null;
  }

  @override
  Future<void> setReplayGain(String rg, double gainDb) async {}

  @override
  Future<void> setEq(EqSettings s) async {}

  @override
  Future<void> play() async {
    playCalls++;
    isPlaying = true;
    onPlaying?.call(true);
  }

  @override
  Future<void> pause() async {
    pauseCalls++;
    isPlaying = false;
    onPlaying?.call(false);
  }

  @override
  Future<void> seek(Duration d) async {
    seeks.add(d);
    position = d;
    onPosition?.call(d);
  }

  @override
  Future<Duration> readDuration() async => trackDuration;

  @override
  Future<void> setVolume(double v) async {}

  @override
  Future<void> setFade(double f) async {}

  @override
  Future<void> stop() async {
    stopCalls++;
    isPlaying = false;
  }

  @override
  Future<void> dispose() async {}
}
