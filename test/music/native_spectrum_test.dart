import 'dart:ffi';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/spectrum.dart';

@Native<Void Function()>(
  symbol: 'ypm_spectrum_test_reset',
  assetId: 'package:yesplaymusic/qjs',
)
external void _reset();

@Native<Void Function(Pointer<Float>, Int32, Double, Double, Pointer<Double>)>(
  symbol: 'ypm_spectrum_test_step',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external void _step(
  Pointer<Float> pcm,
  int n,
  double rate,
  double dt,
  Pointer<Double> out,
);

@Native<Int32 Function(Pointer<Double>)>(
  symbol: 'ypm_tap_bands',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _tapBands(Pointer<Double> out);

/// A chord with a beat: the bands rise and fall, so the attack chain works.
Float32List _signal(int frame, {double rate = 48000}) {
  final out = Float32List(spectrumWindow);
  final beat = frame % 8 < 2 ? 1.0 : 0.25;
  final start = frame * 800;
  for (var i = 0; i < spectrumWindow; i++) {
    final t = (start + i) / rate;
    out[i] =
        beat * 0.5 * math.sin(2 * math.pi * 60 * t) +
        0.3 * math.sin(2 * math.pi * 440 * t) +
        0.15 * math.sin(2 * math.pi * 2500 * t) +
        beat * 0.1 * math.sin(2 * math.pi * 7000 * t);
  }
  return out;
}

void main() {
  test('the C analyzer (native/spectrum.c) matches SpectrumAnalyzer', () {
    final dart = SpectrumAnalyzer();
    final c = Float64List(spectrumBands);
    _reset();
    var peak = 0.0;
    for (var frame = 0; frame < 60; frame++) {
      final pcm = _signal(frame);
      final dt = frame.isEven ? 1 / 60 : 1 / 120;
      final want = frame % 20 == 19
          ? dart.silence(dt)
          : dart.step(pcm, 48000, dt);
      if (frame % 20 == 19) {
        _step(nullptr, 0, 48000, dt, c.address);
      } else {
        _step(pcm.address, pcm.length, 48000, dt, c.address);
      }
      for (var b = 0; b < spectrumBands; b++) {
        expect(c[b], closeTo(want[b], 1e-9), reason: 'frame $frame band $b');
        peak = math.max(peak, c[b]);
      }
    }
    // The signal actually drives the bars
    expect(peak, greaterThan(0.3));
  });

  test('the tap reports no audio before anything played', () {
    final out = Float64List(spectrumBands)..fillRange(0, spectrumBands, 9);
    expect(_tapBands(out.address), 0);
    expect(out, everyElement(0.0));
  });
}
