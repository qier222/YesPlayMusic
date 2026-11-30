import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/live_spectrum.dart';
import 'package:yesplaymusic/music/spectrum.dart';
import 'package:yesplaymusic/pages/common.dart';
import 'package:yesplaymusic/ui/frame_clock.dart';

Float32List _sine(double hz, {double amp = 0.6, double rate = 48000}) =>
    Float32List.fromList([
      for (var i = 0; i < spectrumWindow; i++)
        amp * math.sin(2 * math.pi * hz * i / rate),
    ]);

Widget _twoRows({required int currentIndex, required bool playing}) {
  return Directionality(
    textDirection: TextDirection.ltr,
    child: Column(
      children: [
        for (var i = 0; i < 2; i++)
          SizedBox(
            key: ValueKey('row-$i'),
            height: 46,
            child: RowIndex(
              n: i + 1,
              hover: false,
              current: currentIndex == i,
              playing: playing,
            ),
          ),
      ],
    ),
  );
}

void main() {
  testWidgets(
    'switching tracks starts the new row wave cleanly without carrying over the previous track collapse',
    (tester) async {
      var pcm = _sine(300, amp: 0.7);
      var written = 2048;

      final live = LiveSpectrum.forTest(
        readTap: (out) {
          out.setAll(0, pcm);
          return written;
        },
        readRate: () => 48000,
        clearTap: () {
          pcm = Float32List(spectrumWindow);
        },
      );
      LiveSpectrum.debugInstance = live;
      addTearDown(() => LiveSpectrum.debugInstance = null);

      // 1. Track A (row 0) is playing and its bars are active.
      await tester.pumpWidget(_twoRows(currentIndex: 0, playing: true));
      for (var i = 0; i < 12; i++) {
        written += 512;
        await tester.pump(const Duration(milliseconds: 16));
      }
      final barsA = find.descendant(
        of: find.byKey(const ValueKey('row-0')),
        matching: find.byType(PlayingBars),
      );
      expect(barsA, findsOneWidget);
      final levelsA = playingBarsLevels(tester.state(barsA));
      expect(levelsA.any((v) => v > 0.2), isTrue);

      // 2. Switch to Track B (row 1): engine stops Track A and holds spectrum.
      live.reset(hold: true);
      await tester.pumpWidget(_twoRows(currentIndex: 1, playing: true));

      final barsB = find.descendant(
        of: find.byKey(const ValueKey('row-1')),
        matching: find.byType(PlayingBars),
      );
      expect(barsB, findsOneWidget);

      // During the loading gap (even with a late buffer from Track A), Track B
      // stays cleanly at rest (0) instead of jumping to Track A's wave and
      // collapsing back to zero.
      pcm = _sine(300, amp: 0.8);
      written += 512;
      for (var i = 0; i < 10; i++) {
        await tester.pump(const Duration(milliseconds: 16));
        expect(playingBarsLevels(tester.state(barsB)), everyElement(0.0));
      }

      // 3. Track B opens and begins outputting audio: bars spring up cleanly.
      live.resume();
      pcm = _sine(900, amp: 0.7);
      for (var i = 0; i < 12; i++) {
        written += 512;
        await tester.pump(const Duration(milliseconds: 16));
      }
      final levelsB = playingBarsLevels(tester.state(barsB));
      expect(levelsB.any((v) => v > 0.2), isTrue);

      // 4. Pause Track B: bars collapse smoothly (not instantly) to 0.
      await tester.pumpWidget(_twoRows(currentIndex: 1, playing: false));
      await tester.pump(const Duration(milliseconds: 32));
      final collapsing = playingBarsLevels(tester.state(barsB));
      expect(collapsing.any((v) => v > 0.05), isTrue);
      for (var i = 0; i < 50; i++) {
        await tester.pump(const Duration(milliseconds: 20));
      }
      expect(
        playingBarsLevels(tester.state(barsB)),
        everyElement(closeTo(0.0, 0.002)),
      );

      // 5. Resume Track B: bars rise again smoothly.
      await tester.pumpWidget(_twoRows(currentIndex: 1, playing: true));
      for (var i = 0; i < 12; i++) {
        written += 512;
        await tester.pump(const Duration(milliseconds: 16));
      }
      expect(
        playingBarsLevels(tester.state(barsB)).any((v) => v > 0.2),
        isTrue,
      );
    },
  );

  late Duration t;
  late FrameClock clock;

  setUp(() {
    t = Duration.zero;
    clock = FrameClock(now: () => t, watchLifecycle: false);
  });

  Widget bars({bool playing = true, int count = 1}) => Directionality(
    textDirection: TextDirection.ltr,
    child: Row(
      children: [
        for (var i = 0; i < count; i++)
          PlayingBars(
            playing: playing,
            color: const Color(0xFFFFFFFF),
            clock: clock,
          ),
      ],
    ),
  );

  /// Advances the clock by [d] and runs one tick; true if a frame was asked for.
  bool step(WidgetTester tester, Duration d) {
    t += d;
    clock.tick();
    return tester.binding.hasScheduledFrame;
  }

  const frame = Duration(microseconds: 16667);

  testWidgets('instances share the clock instead of vsync tickers', (
    tester,
  ) async {
    await tester.pumpWidget(bars(count: 3));
    expect(clock.listeners, 3);
    expect(clock.running, isTrue);
    // No ticker: nothing schedules frames on its own
    expect(tester.binding.hasScheduledFrame, isFalse);

    await tester.pumpWidget(const SizedBox());
    expect(clock.listeners, 0);
    expect(clock.running, isFalse);
  });

  testWidgets('moving bars repaint; sub-pixel moves skip the frame', (
    tester,
  ) async {
    await tester.pumpWidget(bars());
    // Procedural rhythm (no live tap in tests): the bars rise
    expect(step(tester, frame), isTrue);
    await tester.pump();
    expect(step(tester, frame), isTrue);
    await tester.pump();

    // A 1 µs step moves them far less than half a pixel: no frame
    expect(step(tester, const Duration(microseconds: 1)), isFalse);
  });

  testWidgets('on pause the bars settle, then leave the clock', (tester) async {
    await tester.pumpWidget(bars());
    for (var i = 0; i < 20; i++) {
      step(tester, frame);
      await tester.pump();
    }
    await tester.pumpWidget(bars(playing: false));
    expect(clock.listeners, 1);
    var n = 0;
    while (clock.listeners > 0 && n < 300) {
      step(tester, frame);
      await tester.pump();
      n++;
    }
    expect(clock.listeners, 0);
    expect(clock.running, isFalse);
    // ~0.6 s critically damped collapse
    expect(n, lessThan(120));

    // Playing again rejoins it
    await tester.pumpWidget(bars());
    expect(clock.listeners, 1);
  });

  testWidgets('a hidden window stops the clock; visible again resumes it', (
    tester,
  ) async {
    await tester.pumpWidget(bars());
    expect(clock.running, isTrue);
    clock.lifecycle(AppLifecycleState.hidden);
    expect(clock.running, isFalse);
    clock.lifecycle(AppLifecycleState.resumed);
    expect(clock.running, isTrue);
  });

  testWidgets('TickerMode off (offstage) keeps the bars off the clock', (
    tester,
  ) async {
    await tester.pumpWidget(TickerMode(enabled: false, child: bars()));
    expect(clock.listeners, 0);
    await tester.pumpWidget(TickerMode(enabled: true, child: bars()));
    expect(clock.listeners, 1);
  });
}
