// Browser playback engine: HTML5 <audio> + Web Audio API
// (10-band BiquadFilterNode EQ, GainNode ReplayGain/fade/volume, AnalyserNode live spectrum).

import 'dart:async';
import 'dart:js_interop';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:web/web.dart' as web;

import 'eq.dart';
import 'live_spectrum_web.dart';
import 'models.dart';
import 'player_interface.dart';
import 'spectrum.dart';

class AudioEngine implements PlaybackEngine {
  AudioEngine() {
    _audio = web.HTMLAudioElement()
      ..crossOrigin = 'anonymous'
      ..preload = 'auto';

    _audio.onplay = ((web.Event _) {
      LiveSpectrum.instance.playing = true;
      onPlaying?.call(true);
    }).toJS;

    _audio.onpause = ((web.Event _) {
      LiveSpectrum.instance.playing = false;
      onPlaying?.call(false);
    }).toJS;

    _audio.onended = ((web.Event _) {
      LiveSpectrum.instance.playing = false;
      onPlaying?.call(false);
      onCompleted?.call();
    }).toJS;

    _audio.ondurationchange = ((web.Event _) {
      final d = _currentDuration();
      if (d > Duration.zero) {
        _dur = d;
        onDuration?.call(d);
      }
    }).toJS;

    _audio.ontimeupdate = ((web.Event _) {
      final sec = _audio.currentTime;
      if (sec.isFinite && sec >= 0) {
        onPosition?.call(Duration(milliseconds: (sec * 1000).round()));
      }
    }).toJS;

    _audio.onerror = ((web.Event _) {
      final err = _audio.error;
      final msg = err != null
          ? 'MediaError(${err.code}): ${err.message}'
          : 'Audio playback error';
      onError?.call(msg);
    }).toJS;

    // Smooth ~10Hz position updates while playing (timeupdate only fires ~4Hz).
    _posTimer = Timer.periodic(const Duration(milliseconds: 100), (_) {
      if (!_audio.paused && !_audio.ended) {
        final sec = _audio.currentTime;
        if (sec.isFinite && sec >= 0) {
          onPosition?.call(Duration(milliseconds: (sec * 1000).round()));
        }
      }
    });
  }

  static void init() {}

  late final web.HTMLAudioElement _audio;
  web.AudioContext? _ctx;
  web.MediaElementAudioSourceNode? _source;
  final List<web.BiquadFilterNode> _eqNodes = [];
  web.GainNode? _rgGain;
  web.GainNode? _fadeGain;
  web.GainNode? _volGain;
  web.AnalyserNode? _analyser;
  JSFloat32Array? _analyserBuf;

  Timer? _posTimer;
  Duration _dur = Duration.zero;
  double _volume = 1.0;
  double _fade = 1.0;
  double _rgLinear = 1.0;
  EqSettings _eq = const EqSettings();
  bool _disposed = false;

  @override
  void Function(Duration)? onPosition;

  @override
  void Function(Duration)? onDuration;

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
  Duration get duration => _dur;

  @override
  Future<Duration> readDuration() async => _currentDuration();

  Duration _currentDuration() {
    final d = _audio.duration;
    if (!d.isFinite || d <= 0) return _dur;
    return Duration(milliseconds: (d * 1000).round());
  }

  void _ensureAudioGraph() {
    if (_ctx != null) {
      if (_ctx!.state == 'suspended') {
        _ctx!.resume();
      }
      return;
    }
    try {
      final ctx = web.AudioContext();
      final src = ctx.createMediaElementSource(_audio);

      web.AudioNode tail = src;
      _eqNodes.clear();
      for (final freq in eqBands) {
        final f = ctx.createBiquadFilter()
          ..type = 'peaking'
          ..Q.value = 1.4;
        f.frequency.value = freq.toDouble();
        f.gain.value = 0;
        tail.connect(f);
        tail = f;
        _eqNodes.add(f);
      }

      final rg = ctx.createGain()..gain.value = _rgLinear;
      final fade = ctx.createGain()..gain.value = _fade;
      final analyser = ctx.createAnalyser()
        ..fftSize = spectrumWindow
        ..smoothingTimeConstant = 0;
      final vol = ctx.createGain()..gain.value = _volume;

      tail.connect(rg);
      rg.connect(fade);
      // Analyser sits before volume so bars don't shrink when volume is lowered.
      fade.connect(analyser);
      analyser.connect(vol);
      vol.connect(ctx.destination);

      _ctx = ctx;
      _source = src;
      _rgGain = rg;
      _fadeGain = fade;
      _analyser = analyser;
      _volGain = vol;
      _analyserBuf = Float32List(spectrumWindow).toJS;
      _applyEq();

      LiveSpectrum.instance.attachWebAnalyser(
        readPcm: (out) {
          final a = _analyser;
          final buf = _analyserBuf;
          if (a == null || buf == null) return false;
          a.getFloatTimeDomainData(buf);
          final dart = buf.toDart;
          final n = math.min(out.length, dart.length);
          for (var i = 0; i < n; i++) {
            out[i] = dart[i];
          }
          return true;
        },
        sampleRate: () => _ctx?.sampleRate.toDouble() ?? 48000,
      );
    } catch (_) {
      // Fallback: plain HTMLAudioElement without Web Audio graph
      _audio.volume = (_volume * _fade).clamp(0.0, 1.0);
    }
  }

  void _applyEq() {
    if (_eqNodes.length != eqBands.length) return;
    final gains = _eq.enabled ? _eq.gains : null;
    for (var i = 0; i < _eqNodes.length; i++) {
      _eqNodes[i].gain.value = gains != null ? gains[i] : 0;
    }
  }

  void _applyGain() {
    if (_volGain != null) {
      _volGain!.gain.value = _volume;
      _fadeGain?.gain.value = _fade;
      _rgGain?.gain.value = _rgLinear;
      _audio.volume = 1.0;
    } else {
      _audio.volume = (_volume * _fade * _rgLinear).clamp(0.0, 1.0);
    }
  }

  @override
  Future<void> open(
    AudioStream s, {
    required String key,
    bool play = true,
    Duration? start,
    String rg = 'no',
    double gainDb = 0,
  }) async {
    if (_disposed) return;
    _dur = Duration.zero;
    _rgLinear = rg == 'no' ? 1.0 : math.pow(10, gainDb / 20.0).toDouble();
    _audio.src = s.url;
    _audio.load();
    if (start != null && start > Duration.zero) {
      _audio.currentTime = start.inMilliseconds / 1000.0;
    }
    _ensureAudioGraph();
    _applyGain();
    if (play) {
      try {
        await _audio.play().toDart;
      } catch (e) {
        onError?.call('$e');
      }
    }
  }

  @override
  Future<void> queueNext(
    AudioStream s, {
    required String key,
    String rg = 'no',
    double gainDb = 0,
  }) async {
    // HTMLAudioElement does not support native gapless playlist queuing.
  }

  @override
  Future<void> dropQueued() async {}

  @override
  Future<void> setReplayGain(String rg, double gainDb) async {
    _rgLinear = rg == 'no' ? 1.0 : math.pow(10, gainDb / 20.0).toDouble();
    _applyGain();
  }

  @override
  Future<void> setEq(EqSettings s) async {
    _eq = s;
    _applyEq();
  }

  @override
  Future<void> play() async {
    if (_disposed) return;
    _ensureAudioGraph();
    try {
      await _audio.play().toDart;
    } catch (e) {
      onError?.call('$e');
    }
  }

  @override
  Future<void> pause() async {
    if (_disposed) return;
    _audio.pause();
  }

  @override
  Future<void> seek(Duration d) async {
    if (_disposed) return;
    final target = d.inMilliseconds / 1000.0;
    if (target.isFinite && target >= 0) {
      _audio.currentTime = target;
    }
  }

  @override
  Future<void> setVolume(double v) async {
    _volume = v.clamp(0.0, 1.0);
    _applyGain();
  }

  @override
  Future<void> setFade(double f) async {
    _fade = f.clamp(0.0, 1.0);
    _applyGain();
  }

  @override
  Future<void> stop() async {
    if (_disposed) return;
    _audio.pause();
    _audio.removeAttribute('src');
    _audio.load();
    _dur = Duration.zero;
    LiveSpectrum.instance.playing = false;
    onPlaying?.call(false);
  }

  @override
  Future<void> dispose() async {
    _disposed = true;
    _posTimer?.cancel();
    LiveSpectrum.instance.detachWebAnalyser();
    _audio.pause();
    _audio.removeAttribute('src');
    _source?.disconnect();
    await _ctx?.close().toDart;
  }
}
