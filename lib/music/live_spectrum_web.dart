import 'dart:typed_data';

import 'package:flutter/foundation.dart' show visibleForTesting;

import 'spectrum.dart';

class LiveSpectrum {
  LiveSpectrum._();

  static final _defaultInstance = LiveSpectrum._();

  @visibleForTesting
  static LiveSpectrum? debugInstance;

  static LiveSpectrum get instance => debugInstance ?? _defaultInstance;

  bool _available = false;
  bool get available => _available;
  bool _playing = false;
  bool _held = false;

  bool Function(Float32List out)? _webRead;
  double Function()? _webSampleRate;

  final _pcm = Float32List(spectrumWindow);
  final _analyzer = SpectrumAnalyzer();
  Duration? _frame;

  void install() {}

  set gain(double g) {}

  set playing(bool on) {
    _playing = on;
  }

  String? get linuxFilter => null;

  void attachFilter(Future<String> Function(String property)? read) {}

  void attachWebAnalyser({
    required bool Function(Float32List out) readPcm,
    required double Function() sampleRate,
  }) {
    _webRead = readPcm;
    _webSampleRate = sampleRate;
    _available = true;
  }

  void detachWebAnalyser() {
    _webRead = null;
    _webSampleRate = null;
    _available = false;
  }

  void reset({bool hold = false}) {
    _held = hold;
    _analyzer.reset();
    _frame = null;
  }

  void resume() {
    if (!_held) return;
    reset(hold: false);
  }

  Float64List? targets(Duration now) {
    if (!_available || _webRead == null) return null;
    if (_held) return _analyzer.output;
    if (now == _frame) return _analyzer.output;
    final prev = _frame;
    _frame = now;
    final dt = prev == null || now < prev
        ? 1 / 60
        : (now - prev).inMicroseconds / 1e6;
    if (!_playing) return _analyzer.silence(dt);
    final ok = _webRead!(_pcm);
    if (!ok) return _analyzer.silence(dt);
    return _analyzer.step(_pcm, _webSampleRate?.call() ?? 48000, dt);
  }
}
