import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/live_spectrum.dart';
import 'package:yesplaymusic/music/spectrum.dart';

Float32List _sine(double hz, {double amp = 0.5, double rate = 48000}) =>
    Float32List.fromList([
      for (var i = 0; i < spectrumWindow; i++)
        amp * math.sin(2 * math.pi * hz * i / rate),
    ]);

void main() {
  test('the filter quotes the whole graph by its byte length', () {
    final f = vizFilter;
    expect(f, startsWith('@$vizLabel:lavfi=graph=%${vizGraph.length}%'));
    expect(f, endsWith(vizGraph));
  });

  test('the graph passes stereo through and meters six bands', () {
    final g = vizGraph;
    expect(RegExp(r'highpass=f=\d+,highpass').allMatches(g).length, 6);
    expect(g, contains('amerge=inputs=7'));
    expect(g, endsWith('pan=stereo|c0=c0|c1=c1'));
  });

  group('parseVizLevels', () {
    String json(List<String> db) => [
      '{"lavfi.astats.1.RMS_level":"-6.0"',
      for (var i = 0; i < 6; i++)
        '"lavfi.astats.${i + 3}.RMS_level":"${db[i]}"',
      '"lavfi.astats.Overall.RMS_level":"-6.0"}',
    ].join(',');

    test('reads the six band channels from mpv JSON', () {
      final l = parseVizLevels(
        json(['0', '-20', '-40', '-inf', '-6.5', '-120']),
      )!;
      expect(l[0], greaterThan(l[1]));
      expect(l[1], greaterThan(l[2]));
      expect(l[3], 0);
      expect(l[5], lessThan(1e-4));
    });

    test('reads key=value too', () {
      final meta = [
        for (var i = 3; i <= 8; i++) 'lavfi.astats.$i.RMS_level=-10.0',
      ].join(',');
      expect(parseVizLevels(meta), hasLength(6));
    });

    test('null when the bands are missing', () {
      expect(parseVizLevels(''), isNull);
      expect(parseVizLevels('{"lavfi.astats.1.RMS_level":"-6"}'), isNull);
    });
  });

  group('track switch reset', () {
    test('native tap stays at zero across track switch until new audio arrives', () {
      var pcm = _sine(300, amp: 0.6);
      var written = 2048;
      var cleared = 0;

      final live = LiveSpectrum.forTest(
        readTap: (out) {
          out.setAll(0, pcm);
          return written;
        },
        readRate: () => 48000,
        clearTap: () {
          cleared++;
          pcm = Float32List(spectrumWindow);
        },
      );

      // Song A is actively playing.
      var t = const Duration(milliseconds: 100);
      for (var i = 0; i < 10; i++) {
        written += 512;
        t += const Duration(milliseconds: 16);
        live.targets(t);
      }
      final activeA = live.targets(t)!;
      expect(activeA.any((v) => v > 0.2), isTrue);

      // Switch starts: stop() resets and holds the gate.
      live.reset(hold: true);
      expect(cleared, 1);

      // Even if a late audio buffer from Song A arrives within the 150ms stale
      // window while mpv is stopping, targets stay at zero (and non-null, so
      // PlayingBars does not fall back to procedural animation).
      pcm = _sine(300, amp: 0.8);
      written += 512;
      t += const Duration(milliseconds: 16);
      final held = live.targets(t);
      expect(held, isNotNull);
      expect(held, everyElement(0.0));

      // New track opens: resume() clears any late Song A buffer and releases.
      live.resume();
      expect(cleared, 2);

      // Before Song B writes its first audio frame, targets stay at zero.
      t += const Duration(milliseconds: 16);
      expect(live.targets(t), everyElement(0.0));

      // Song B starts producing audio: bars rise cleanly from zero.
      pcm = _sine(2500, amp: 0.6);
      written += 512;
      t += const Duration(milliseconds: 16);
      final activeB = live.targets(t)!;
      expect(activeB.any((v) => v > 0.1), isTrue);

      // Normal pause/resume does not hold the gate, so resume() is a no-op.
      final clearsBefore = cleared;
      live.resume();
      expect(cleared, clearsBefore);
    });

    test('linux filter stays at zero across track switch until new metadata arrives', () async {
      String meta = [
        for (var i = 3; i <= 8; i++) 'lavfi.astats.$i.RMS_level=-6.0',
      ].join(',');

      final live = LiveSpectrum.forTest(isLinux: true, available: false);
      live.attachFilter((_) async => meta);
      expect(live.available, isTrue);

      var t = const Duration(milliseconds: 100);
      live.targets(t);
      await Future<void>.delayed(Duration.zero);
      t += const Duration(milliseconds: 16);
      final activeA = live.targets(t)!;
      expect(activeA.any((v) => v > 0.1), isTrue);

      // Track switch starts.
      live.reset(hold: true);
      t += const Duration(milliseconds: 16);
      expect(live.targets(t), everyElement(0.0));

      // New track opens, but mpv metadata hasn't changed from Song A yet.
      live.resume();
      t += const Duration(milliseconds: 16);
      live.targets(t);
      await Future<void>.delayed(Duration.zero);
      t += const Duration(milliseconds: 16);
      expect(live.targets(t), everyElement(0.0));
      await Future<void>.delayed(Duration.zero);

      // New metadata from Song B arrives.
      meta = [for (var i = 3; i <= 8; i++) 'lavfi.astats.$i.RMS_level=-4.0']
          .join(',');
      t += const Duration(milliseconds: 16);
      live.targets(t);
      await Future<void>.delayed(Duration.zero);
      t += const Duration(milliseconds: 16);
      final activeB = live.targets(t)!;
      expect(activeB.any((v) => v > 0.1), isTrue);
    });
  });
}
