// Capsule spectrum: PCM → six bar heights that move like the iOS audio capsule.
//
// A Dart port of apple-like-waves (alwave, https://github.com/kmgcc/apple-like-waves),
// MIT License, Copyright (c) 2026 apple-like-waves contributors. Default tuning
// profile, 6-band layout; matches its golden vectors (test/music/spectrum_test.dart).
// Per frame:
//   2048-sample Hann window → real FFT → magnitudes summed into 6 octave bands
//   → per-band gain^exponent → attack boost against a 3-tap reference envelope,
//   gated by a slow follower → [0, 1] targets.
// [CapsuleSprings] then chases the targets with an exact damped spring
// (ζ = 0.83, ω ≈ 27.5 rad/s).

import 'dart:math' as math;
import 'dart:typed_data';

/// Bars the spectrum produces (alwave's baseline layout).
const spectrumBands = 6;

/// Samples per analysis window.
const spectrumWindow = 2048;

// ───── Default tuning profile (spec/default-tuning.json) ─────
const _edges = [20.0, 81.0, 170.0, 527.0, 1500.0, 4500.0, 10000.0];
const _gains = [0.706, 0.706, 0.433, 0.433, 0.339, 0.300];
const _exponents = [1.15, 0.85, 0.75, 0.85, 0.70, 0.75];
const _punch = [3.45, 2.07, 3.45, 11.5, 1.38, 1.38];
const _kernel = [0.5, 0.3, 0.2];
const _punchBase = 1.05;
const _gateLow = 0.35;
const _slowTau = 0.8;
const _deadbandLow = 0.01;
const _deadbandHigh = 0.06;
const _windowCalibration = [1.828, 1.765, 1.324, 1.351, 1.369, 1.424];

/// FFT + band binning + attack/gate chain. Stateful: call [step] once per frame.
class SpectrumAnalyzer {
  SpectrumAnalyzer() {
    const n = spectrumWindow;
    for (var i = 0; i < n; i++) {
      _window[i] = 0.5 - 0.5 * math.cos(2 * math.pi * i / n);
      final angle = -2 * math.pi * i / n;
      _cos[i] = math.cos(angle);
      _sin[i] = math.sin(angle);
      var rev = 0;
      for (var b = 0; b < _bits; b++) {
        rev = (rev << 1) | ((i >> b) & 1);
      }
      _bitRev[i] = rev;
    }
  }

  static final _bits = (math.log(spectrumWindow) / math.ln2).round();

  final _window = Float64List(spectrumWindow);
  final _cos = Float64List(spectrumWindow);
  final _sin = Float64List(spectrumWindow);
  final _bitRev = Int32List(spectrumWindow);
  final _re = Float64List(spectrumWindow);
  final _im = Float64List(spectrumWindow);
  final _mags = Float64List(spectrumWindow ~/ 2);

  final _history = List.generate(3, (_) => Float64List(spectrumBands));
  final _slow = Float64List(spectrumBands);

  /// Last output, [0, 1] per band.
  final output = Float64List(spectrumBands);

  /// Analyzes the newest [spectrumWindow] samples of [pcm] and advances the
  /// envelopes by [dt] seconds. Returns [output].
  Float64List step(Float32List pcm, double sampleRate, double dt) =>
      stepBands(bands(pcm, sampleRate), dt);

  /// The raw band levels of the newest [spectrumWindow] samples of [pcm],
  /// before gain and the attack chain.
  Float64List bands(Float32List pcm, double sampleRate) {
    _magnitudes(pcm);
    return _bandsOf(sampleRate / spectrumWindow);
  }

  /// Advances the gain/attack chain with raw band levels measured elsewhere
  /// (on Linux mpv's filters measure them, see live_spectrum.dart).
  Float64List stepBands(Float64List acc, double dt) => _chain(acc, dt);

  /// Feeds silence (paused, buffering): the envelopes decay naturally.
  Float64List silence(double dt) => _chain(Float64List(spectrumBands), dt);

  void reset() {
    for (final h in _history) {
      h.fillRange(0, spectrumBands, 0);
    }
    _slow.fillRange(0, spectrumBands, 0);
    output.fillRange(0, spectrumBands, 0);
  }

  /// Hann window + radix-2 FFT; magnitudes scaled like vDSP (2·|X| / (N/2)).
  void _magnitudes(Float32List pcm) {
    const n = spectrumWindow;
    final off = pcm.length - n;
    for (var i = 0; i < n; i++) {
      final j = _bitRev[i];
      _re[j] = (off + i >= 0 ? pcm[off + i] : 0) * _window[i];
      _im[j] = 0;
    }
    for (var m = 2; m <= n; m <<= 1) {
      final m2 = m >> 1;
      final stride = n ~/ m;
      for (var j = 0; j < m2; j++) {
        final wr = _cos[j * stride], wi = _sin[j * stride];
        for (var i = j; i < n; i += m) {
          final k = i + m2;
          final tr = wr * _re[k] - wi * _im[k];
          final ti = wr * _im[k] + wi * _re[k];
          _re[k] = _re[i] - tr;
          _im[k] = _im[i] - ti;
          _re[i] += tr;
          _im[i] += ti;
        }
      }
    }
    const half = n ~/ 2;
    const scale = 1.0 / half;
    _mags[0] = 2 * _hypot(_re[0], _re[half]) * scale;
    for (var k = 1; k < half; k++) {
      _mags[k] = 2 * _hypot(_re[k], _im[k]) * scale;
    }
  }

  static double _hypot(double a, double b) => math.sqrt(a * a + b * b);

  /// Sums magnitudes into the 6 base bands (alwave RealFFT.bands, not "clean"),
  /// then divides by the window calibration.
  Float64List _bandsOf(double binWidth) {
    const k = 3.265986323710904; // 2·√(8/3)
    final row = Float64List(spectrumBands);
    var band = 0;
    for (var i = 0; i < _mags.length; i++) {
      final f = i * binWidth;
      final m = _mags[i];
      final lo = _edges[band], hi = _edges[band + 1];
      if (f < lo || f > hi) {
        while (band + 1 < spectrumBands && f >= _edges[band + 1]) {
          band++;
        }
        // Bins outside the band spill in, weighted down by the band's width.
        row[band] += m / (hi - lo);
      } else {
        row[band] += m;
      }
    }
    for (var b = 0; b < spectrumBands; b++) {
      row[b] = row[b] * k / _windowCalibration[b];
    }
    return row;
  }

  Float64List _chain(Float64List acc, double dt) {
    const n = spectrumBands;
    final value = Float64List(n);
    for (var i = 0; i < n; i++) {
      final raw = math.max(0.0, acc[i] * _gains[i]);
      value[i] = math.pow(raw, _exponents[i]).toDouble().clamp(0.0, 1.0);
    }

    final stepDt = dt.clamp(0.001, 0.2);
    final alpha = 1 - math.exp(-stepDt / _slowTau);
    for (var i = 0; i < n; i++) {
      _slow[i] += (value[i] - _slow[i]) * alpha;
    }

    for (var i = 0; i < n; i++) {
      var ref = 0.0;
      for (var t = 0; t < _kernel.length; t++) {
        ref += _kernel[t] * _history[t][i];
      }
      final rise = math.max(0.0, value[i] - ref);
      final gate = (1 - _slow[i] / _gateLow).clamp(0.0, 1.0);
      final amount = _punch[i] * gate + _punchBase;
      final shape = ((rise - _deadbandLow) / (_deadbandHigh - _deadbandLow))
          .clamp(0.0, 1.0);
      output[i] = (value[i] + amount * rise * shape).clamp(0.0, 1.0);
    }

    final oldest = _history.removeLast();
    oldest.setAll(0, value);
    _history.insert(0, oldest);
    return output;
  }
}

/// One damped spring per bar, solved in closed form (stable at any frame rate).
class CapsuleSprings {
  CapsuleSprings(int count, {List<double>? initial})
    : positions = Float64List(count),
      _velocities = Float64List(count) {
    if (initial != null) positions.setAll(0, initial);
  }

  final Float64List positions;
  final Float64List _velocities;

  /// While playing: ~0.325s settle, ζ = 0.83 (about 1% overshoot).
  static const play = (duration: 0.325, damping: 0.83);

  /// Collapsing on pause: slower and critically damped.
  static const pause = (duration: 0.6, damping: 1.0);

  /// Advances toward [targets] by [dt] seconds (clamped to 1/30, sub-stepped at 120 Hz).
  void step(
    List<double> targets,
    double dt, {
    ({double duration, double damping}) spring = play,
  }) {
    dt = dt.clamp(0.0, 1 / 30);
    if (dt <= 0) return;
    final omega = 8.95 / math.max(0.01, spring.duration);
    final zeta = spring.damping;
    var remaining = dt;
    while (remaining > 1e-9) {
      final h = math.min(remaining, 1 / 120);
      for (var i = 0; i < positions.length && i < targets.length; i++) {
        _solve(i, targets[i], omega, zeta, h);
      }
      remaining -= h;
    }
  }

  /// Every bar is within a hair of its target and at rest.
  bool settled(List<double> targets) {
    for (var i = 0; i < positions.length && i < targets.length; i++) {
      if ((targets[i] - positions[i]).abs() > 0.0008) return false;
      if (_velocities[i].abs() > 0.0016) return false;
    }
    return true;
  }

  void _solve(int i, double target, double omega, double zeta, double dt) {
    final d0 = positions[i] - target;
    final v0 = _velocities[i];
    double d, v;
    if (zeta < 1 - 1e-4) {
      final wd = omega * math.sqrt(1 - zeta * zeta);
      final e = math.exp(-zeta * omega * dt);
      final c = math.cos(wd * dt), s = math.sin(wd * dt);
      final b = (v0 + zeta * omega * d0) / wd;
      d = e * (d0 * c + b * s);
      v = e * (-zeta * omega * (d0 * c + b * s) + wd * (-d0 * s + b * c));
    } else if (zeta <= 1 + 1e-4) {
      final e = math.exp(-omega * dt);
      final b = v0 + omega * d0;
      d = (d0 + b * dt) * e;
      v = (b - omega * (d0 + b * dt)) * e;
    } else {
      final r = math.sqrt(zeta * zeta - 1);
      final r1 = -omega * (zeta - r), r2 = -omega * (zeta + r);
      final c2 = (v0 - r1 * d0) / (r2 - r1);
      final c1 = d0 - c2;
      final e1 = math.exp(r1 * dt), e2 = math.exp(r2 * dt);
      d = c1 * e1 + c2 * e2;
      v = c1 * r1 * e1 + c2 * r2 * e2;
    }
    positions[i] = target + d;
    _velocities[i] = v;
  }
}
