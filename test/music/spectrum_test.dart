// Golden vectors in test/music/fixtures/alwave_short_pulse_6bands.json are
// from apple-like-waves (https://github.com/kmgcc/apple-like-waves),
// MIT License, Copyright (c) 2026 apple-like-waves contributors.

import 'dart:convert';
import 'dart:io';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/spectrum.dart';

Float32List sine(double hz, {double amp = 0.5, double rate = 48000}) =>
    Float32List.fromList([
      for (var i = 0; i < spectrumWindow; i++)
        amp * math.sin(2 * math.pi * hz * i / rate),
    ]);

/// Steady state of the analyzer for a constant input.
List<double> settle(Float32List pcm) {
  final a = SpectrumAnalyzer();
  late List<double> out;
  for (var i = 0; i < 120; i++) {
    out = List.of(a.step(pcm, 48000, 1 / 60));
  }
  return out;
}

int loudest(List<double> v) =>
    List.generate(v.length, (i) => i).reduce((a, b) => v[a] >= v[b] ? a : b);

void main() {
  test('silence leaves every bar at zero', () {
    expect(settle(Float32List(spectrumWindow)), everyElement(0.0));
  });

  test('a tone lights the band it falls in', () {
    // Band edges: 20 81 170 527 1500 4500 10000 Hz
    const tones = [50.0, 120.0, 300.0, 900.0, 2500.0, 7000.0];
    for (var b = 0; b < tones.length; b++) {
      final v = settle(sine(tones[b]));
      expect(loudest(v), b, reason: '${tones[b]} Hz → $v');
      expect(v[b], greaterThan(0.2), reason: '${tones[b]} Hz → $v');
    }
  });

  test('values stay in [0, 1] even when clipping', () {
    final v = settle(sine(120, amp: 1));
    expect(v, everyElement(inInclusiveRange(0.0, 1.0)));
  });

  test('an onset is boosted above its steady level', () {
    final a = SpectrumAnalyzer();
    final quiet = sine(900, amp: 0.02);
    for (var i = 0; i < 120; i++) {
      a.step(quiet, 48000, 1 / 60);
    }
    final loud = sine(900, amp: 0.2);
    final hit = a.step(loud, 48000, 1 / 60)[3];
    for (var i = 0; i < 120; i++) {
      a.step(loud, 48000, 1 / 60);
    }
    expect(hit, greaterThan(a.output[3]));
  });

  test('silence after audio decays the envelopes', () {
    final a = SpectrumAnalyzer();
    for (var i = 0; i < 30; i++) {
      a.step(sine(300), 48000, 1 / 60);
    }
    expect(a.silence(1 / 60), everyElement(0.0));
  });

  test('matches alwave golden vectors (Swift vDSP reference)', () {
    // spec/golden-vectors/short_pulse_6bands.json from apple-like-waves (MIT)
    final d = jsonDecode(
      File('test/music/fixtures/alwave_short_pulse_6bands.json')
          .readAsStringSync(),
    );
    final a = SpectrumAnalyzer();
    final window = Float32List(spectrumWindow);
    var maxErr = 0.0;
    for (final s in d['steps'] as List) {
      // Each step pushes 800 new samples into the 2048-sample window
      final pcm = (s['pcm'] as List).cast<num>();
      window.setRange(0, spectrumWindow - pcm.length, window, pcm.length);
      for (var i = 0; i < pcm.length; i++) {
        window[spectrumWindow - pcm.length + i] = pcm[i].toDouble();
      }
      final out = a.step(window, 48000, (d['dt'] as num).toDouble());
      final expected = (s['output'] as List).cast<num>();
      for (var b = 0; b < spectrumBands; b++) {
        maxErr = math.max(maxErr, (out[b] - expected[b]).abs());
      }
    }
    expect(maxErr, lessThan(1e-4));
  });

  group('CapsuleSprings', () {
    test('settles on the target with about 1% overshoot', () {
      final s = CapsuleSprings(1);
      var peak = 0.0;
      for (var i = 0; i < 120; i++) {
        s.step(const [1], 1 / 60);
        peak = math.max(peak, s.positions[0]);
      }
      expect(peak, inInclusiveRange(1.0, 1.02));
      expect(s.settled(const [1]), isTrue);
    });

    test('is frame-rate independent', () {
      final a = CapsuleSprings(1), b = CapsuleSprings(1);
      for (var i = 0; i < 6; i++) {
        a.step(const [1], 1 / 30);
      }
      for (var i = 0; i < 24; i++) {
        b.step(const [1], 1 / 120);
      }
      expect(a.positions[0], closeTo(b.positions[0], 1e-9));
    });

    test('the pause spring collapses without overshoot', () {
      final s = CapsuleSprings(1, initial: const [1]);
      for (var i = 0; i < 120; i++) {
        s.step(const [0], 1 / 60, spring: CapsuleSprings.pause);
        expect(s.positions[0], greaterThanOrEqualTo(0));
      }
      expect(s.settled(const [0]), isTrue);
    });
  });
}
