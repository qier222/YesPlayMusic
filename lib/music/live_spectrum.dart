// Live spectrum of what mpv is playing, for the six capsule bars.
//
// macOS and Windows use the native audio tap (native/audio_tap.c: mpv's
// CoreAudio unit / WASAPI loopback), which also runs the analysis
// (native/spectrum.c, the C twin of [SpectrumAnalyzer]) once per frame for
// every consumer: the Dynamic Island and these bars. On
// Linux the system ffmpeg is complete, so mpv's own filters measure the six
// bands ([linuxFilter]) and the app polls the result. Where neither works
// [LiveSpectrum.targets] returns null and the bars fall back to their
// procedural motion.

import 'dart:ffi';
import 'dart:io';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter/foundation.dart' show visibleForTesting;

import 'spectrum.dart';

class LiveSpectrum {
  LiveSpectrum._([
    this._readTapFn,
    this._readRateFn,
    this._clearTapFn,
    this._isLinuxOverride,
    this._available = false,
  ]);

  @visibleForTesting
  LiveSpectrum.forTest({
    int Function(Float32List out)? readTap,
    double Function()? readRate,
    void Function()? clearTap,
    bool isLinux = false,
    bool available = true,
  }) : this._(readTap, readRate, clearTap, isLinux, available);

  static final _defaultInstance = LiveSpectrum._();

  @visibleForTesting
  static LiveSpectrum? debugInstance;

  static LiveSpectrum get instance => debugInstance ?? _defaultInstance;

  final int Function(Float32List out)? _readTapFn;
  final double Function()? _readRateFn;
  final void Function()? _clearTapFn;
  final bool? _isLinuxOverride;
  bool get _linux => _isLinuxOverride ?? Platform.isLinux;

  int _readPcm(Float32List out) =>
      _readTapFn?.call(out) ?? _tapRead(out.address, out.length);
  double _sampleRate() => _readRateFn?.call() ?? _tapRate();
  void _clearRing() => _clearTapFn != null ? _clearTapFn() : _tapClear();

  /// The native tap analyzes (production on macOS/Windows); tests inject the
  /// raw samples instead and run [SpectrumAnalyzer] here.
  bool get _nativeBands => _readTapFn == null && !_linux;
  final _bands = Float64List(spectrumBands);

  bool _available;

  /// Live levels can be read (the tap is installed, or on Linux the filter is
  /// in mpv's chain).
  bool get available => _available;

  /// Sets up the native tap. Call once before the first track plays.
  void install() {
    if (_available || !(Platform.isMacOS || Platform.isWindows)) return;
    try {
      _available = _tapInstall() == 1;
      if (_available) _tapSetGain(_gain);
    } catch (_) {
      // Native asset missing (tests) or mpv not found: stay procedural
    }
  }

  /// Multiplies the tapped samples to undo mpv's software volume, so the bars
  /// (here and in the Dynamic Island) don't shrink with the volume slider.
  /// Set by the audio engine. (The Linux filter sits before the volume.)
  set gain(double g) {
    _gain = g;
    if (_available && !_linux) _tapSetGain(g);
  }

  double _gain = 1;

  /// Whether the app is playing. Windows captures the whole output device,
  /// so capture only runs while the app plays.
  set playing(bool on) {
    if (_available && Platform.isWindows) _tapActive(on ? 1 : 0);
  }

  final _pcm = Float32List(spectrumWindow);
  final _analyzer = SpectrumAnalyzer();
  Duration? _frame;
  int _written = -1;
  Duration? _lastAudio;
  bool _held = false;

  /// Clears analyzer envelopes and buffered tap samples on a track switch so
  /// the new track's bars don't inherit the previous track's waveform or its
  /// collapse-to-zero tail. When [hold] is true, [targets] stays at zero until
  /// [resume] is called, ignoring any late audio buffers while mpv stops.
  void reset({bool hold = false}) {
    _held = hold;
    _analyzer.reset();
    _frame = null;
    _lastAudio = null;
    _levelsAt = null;
    _lastBlock = null;
    if (!_available) return;
    if (_linux) {
      if (_levels != null) _levels = Float64List(spectrumBands);
      return;
    }
    if (_nativeBands) {
      // Clears the ring and the shared analysis; the island sees it too
      _tapHold(hold ? 1 : 0);
      return;
    }
    _clearRing();
    _written = _readPcm(_pcm);
  }

  /// Releases a [reset](hold: true) gate once the new track is open and ready
  /// to play, discarding any samples written while the old track was stopping.
  /// No-op when not held (so normal pause/resume is untouched).
  void resume() {
    if (!_held) return;
    reset(hold: false);
  }

  /// Band targets (0–1) for the frame at [now] (a vsync timestamp); computed
  /// once per frame however many bars ask. null when no audio has flowed yet.
  Float64List? targets(Duration now) {
    if (!_available) return null;
    if (_held) return _analyzer.output;
    if (now == _frame) return _analyzer.output;
    final prev = _frame;
    _frame = now;
    final dt = prev == null || now < prev
        ? 1 / 60
        : (now - prev).inMicroseconds / 1e6;
    if (_linux) return _linuxTargets(now, dt);
    if (_nativeBands) {
      if (_tapBands(_bands.address) == 0) return null;
      _analyzer.output.setAll(0, _bands);
      return _analyzer.output;
    }

    final written = _readPcm(_pcm);
    if (written == 0) return null;
    final fresh = written != _written;
    _written = written;
    if (fresh) _lastAudio = now;
    // No new audio for a while (stopped, buffering): let the bars fall.
    final last = _lastAudio;
    if (last == null || now - last > _stale) return _analyzer.silence(dt);
    return _analyzer.step(_pcm, _sampleRate(), dt);
  }

  static const _stale = Duration(milliseconds: 150);

  // ───── Linux: band levels measured by mpv's filters ─────

  Future<String> Function(String property)? _read;
  bool _polling = false;
  String _meta = '';
  Float64List? _levels;
  Duration? _levelsAt;

  /// The af entry (appended after the equalizer) that measures the six bands,
  /// or null where the native tap is used instead.
  String? get linuxFilter => Platform.isLinux ? vizFilter : null;

  /// Linux: the engine put [linuxFilter] in mpv's chain; [read] reads an mpv
  /// property. [read] null = the filter isn't there (mpv refused it).
  void attachFilter(Future<String> Function(String property)? read) {
    if (!_linux) return;
    _read = read;
    _available = read != null;
  }

  Float64List? _linuxTargets(Duration now, double dt) {
    _poll();
    final levels = _levels;
    if (levels == null) return null;
    final at = _levelsAt;
    if (at != null) {
      // A new block came in since the last frame: advance the chain by the
      // time it covers, so the attack boost sees each block once.
      _levelsAt = null;
      _lastAudio = now;
      final prev = _lastBlock;
      _lastBlock = at;
      final blockDt = prev == null || at < prev
          ? dt
          : (at - prev).inMicroseconds / 1e6;
      return _analyzer.stepBands(levels, blockDt);
    }
    final last = _lastAudio;
    if (last == null || now - last > _stale) return _analyzer.silence(dt);
    return _analyzer.output;
  }

  Duration? _lastBlock;

  /// Reads the filter's latest metadata, one request at a time.
  void _poll() {
    final read = _read;
    if (read == null || _polling) return;
    _polling = true;
    read('af-metadata/$vizLabel')
        .then((meta) {
          // Paused or between files the metadata doesn't change.
          if (meta.isEmpty || meta == _meta) return;
          _meta = meta;
          final levels = parseVizLevels(meta);
          if (levels == null) return;
          _levels = levels;
          _levelsAt = Duration(microseconds: _clock.elapsedMicroseconds);
        })
        .catchError((Object _) {})
        .whenComplete(() => _polling = false);
  }

  final _clock = Stopwatch()..start();
}

/// Label of the Linux measuring filter in mpv's af chain.
const vizLabel = 'ypmviz';

// Band edges (Hz) shared with SpectrumAnalyzer's default tuning.
const _vizEdges = [20, 81, 170, 527, 1500, 4500, 10000];

// RMS (linear) → SpectrumAnalyzer.bands scale per band. Fitted offline: the
// same graph run with ffmpeg on three tracks against the analyzer's levels of
// the same audio (median ratio). Sum-of-magnitudes and RMS only agree on
// average, so bars on sparse treble come out a bit lower than on macOS.
const _vizScale = [5.88, 3.71, 7.09, 6.76, 10.09, 11.49];

/// The lavfi graph: a mono copy of the audio is split into the six bands
/// (4th-order Butterworth band-passes); astats measures each band's RMS per
/// 1024 samples and attaches it as frame metadata, which mpv exposes as
/// af-metadata. The stereo audio passes through unchanged. Only filters and
/// options that exist since ffmpeg 4.x.
@visibleForTesting
String get vizGraph {
  final e = _vizEdges;
  final b = StringBuffer(
    'aformat=channel_layouts=stereo,asplit=2[o][a];'
    '[a]pan=mono|c0=0.5*c0+0.5*c1,asplit=6',
  );
  for (var i = 0; i < 6; i++) {
    b.write('[s$i]');
  }
  for (var i = 0; i < 6; i++) {
    final lo = e[i], hi = e[i + 1];
    b.write(
      ';[s$i]highpass=f=$lo,highpass=f=$lo,lowpass=f=$hi,lowpass=f=$hi[b$i]',
    );
  }
  b.write(';[o]');
  for (var i = 0; i < 6; i++) {
    b.write('[b$i]');
  }
  // Channels 1–2 are the audio, 3–8 the bands; pan drops the bands again.
  b.write(
    'amerge=inputs=7,asetnsamples=n=1024:p=0,'
    'astats=metadata=1:reset=1,pan=stereo|c0=c0|c1=c1',
  );
  return b.toString();
}

/// The mpv af entry. %n% quoting (n = bytes) passes the graph through mpv's
/// option parser untouched, brackets, commas and all.
@visibleForTesting
String get vizFilter {
  final g = vizGraph;
  return '@$vizLabel:lavfi=graph=%${g.length}%$g';
}

/// Parses af-metadata (mpv prints it as JSON; key=value tolerated too) into
/// the analyzer's raw band levels. null when the bands aren't in it.
@visibleForTesting
Float64List? parseVizLevels(String meta) {
  final out = Float64List(6);
  var found = 0;
  for (final m in _rmsKey.allMatches(meta)) {
    final band = int.parse(m[1]!) - 3;
    final db = double.tryParse(m[2]!);
    // -inf (silent band) or garbage → 0
    out[band] = db == null || !db.isFinite ? 0 : _vizScale[band] * _dbToAmp(db);
    found++;
  }
  return found == 6 ? out : null;
}

final _rmsKey = RegExp(
  r'lavfi\.astats\.([3-8])\.RMS_level"?\s*[:=]\s*"?(-?inf|[-+0-9.eE]+)',
);

double _dbToAmp(double db) => math.pow(10, db / 20).toDouble();

@Native<Int32 Function()>(
  symbol: 'ypm_tap_install',
  assetId: 'package:yesplaymusic/qjs',
)
external int _tapInstall();

@Native<Void Function(Int32)>(
  symbol: 'ypm_tap_active',
  assetId: 'package:yesplaymusic/qjs',
)
external void _tapActive(int on);

@Native<Void Function(Double)>(
  symbol: 'ypm_tap_set_gain',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external void _tapSetGain(double gain);

@Native<Void Function()>(
  symbol: 'ypm_tap_clear',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external void _tapClear();

@Native<Void Function(Int32)>(
  symbol: 'ypm_tap_hold',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external void _tapHold(int on);

@Native<Int32 Function(Pointer<Double>)>(
  symbol: 'ypm_tap_bands',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _tapBands(Pointer<Double> out);

@Native<Int64 Function(Pointer<Float>, Int32)>(
  symbol: 'ypm_tap_read',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _tapRead(Pointer<Float> out, int n);

@Native<Double Function()>(
  symbol: 'ypm_tap_rate',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external double _tapRate();
