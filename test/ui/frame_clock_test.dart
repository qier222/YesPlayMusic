import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/shell.dart' show miniProgressKey;
import 'package:yesplaymusic/ui/frame_clock.dart';

void main() {
  group('FrameClock', () {
    testWidgets('runs at about 60 Hz only while it has listeners', (
      tester,
    ) async {
      final c = FrameClock(watchLifecycle: false);
      final dts = <double>[];
      void tick(Duration _, double dt) => dts.add(dt);

      expect(c.running, isFalse);
      c.add(tick);
      expect(c.running, isTrue);
      await tester.pump(const Duration(milliseconds: 500));
      // 500 ms / 16.667 ms
      expect(dts.length, inInclusiveRange(29, 30));

      c.remove(tick);
      expect(c.running, isFalse);
      final n = dts.length;
      await tester.pump(const Duration(milliseconds: 200));
      expect(dts.length, n);
    });

    test('listeners share one tick: same time and dt', () {
      var t = Duration.zero;
      final c = FrameClock(now: () => t, watchLifecycle: false);
      final seen = <(String, Duration, double)>[];
      void a(Duration now, double dt) => seen.add(('a', now, dt));
      void b(Duration now, double dt) => seen.add(('b', now, dt));
      c
        ..add(a)
        ..add(b)
        ..add(a); // added once
      expect(c.listeners, 2);

      c.tick(); // first tick after a start: one interval
      t = const Duration(milliseconds: 40);
      c.tick();
      expect(
        [for (final (n, now, dt) in seen) (n, now, (dt * 1e4).round())],
        [
          ('a', Duration.zero, 167),
          ('b', Duration.zero, 167),
          ('a', t, 400),
          ('b', t, 400),
        ],
      );
      c
        ..remove(a)
        ..remove(b);
    });

    test('stops while hidden and resumes when visible', () {
      var t = Duration.zero;
      final c = FrameClock(now: () => t, watchLifecycle: false);
      final dts = <double>[];
      void tick(Duration _, double dt) => dts.add(dt);
      c.add(tick);
      expect(c.running, isTrue);

      c.lifecycle(AppLifecycleState.inactive); // visible, unfocused
      expect(c.running, isTrue);
      for (final s in [
        AppLifecycleState.hidden,
        AppLifecycleState.paused,
        AppLifecycleState.detached,
      ]) {
        c.lifecycle(s);
        expect(c.running, isFalse, reason: '$s');
      }

      c.lifecycle(AppLifecycleState.resumed);
      expect(c.running, isTrue);
      // The time spent hidden isn't fed to the animation as one huge step
      t = const Duration(seconds: 30);
      c.tick();
      expect(dts.single, closeTo(1 / 60, 1e-4));
      c.remove(tick);
    });

    test('no listeners: stays stopped when made visible', () {
      final c = FrameClock(watchLifecycle: false);
      c.lifecycle(AppLifecycleState.hidden);
      c.lifecycle(AppLifecycleState.resumed);
      expect(c.running, isFalse);
    });
  });

  group('DistinctListenable', () {
    test('notifies only when the selected value changes', () {
      final src = ValueNotifier<double>(0);
      final d = DistinctListenable<int>(src, () => src.value.round());
      var n = 0;
      d.addListener(() => n++);
      for (final v in [0.1, 0.2, 0.4]) {
        src.value = v;
      }
      expect(n, 0);
      src.value = 0.6;
      expect((n, d.value), (1, 1));
      src.value = 0.9;
      expect(n, 1);

      // A new selector is applied right away
      d.select = () => (src.value * 10).round();
      expect((n, d.value), (2, 9));

      d.dispose();
      src.value = 5;
      expect(n, 2);
    });
  });

  group('miniProgressKey', () {
    (int, int, int) key(double pos, {int lyric = 0, double dpr = 2}) =>
        miniProgressKey(
          position: pos,
          progress: pos / 240,
          lyric: lyric,
          width: 300,
          dpr: dpr,
        );

    test('a 10 Hz position mostly maps to the same key', () {
      // 4-minute track, 300 pt bar at 2×: 2.5 physical px per second
      final keys = {for (var i = 0; i < 10; i++) key(60 + i / 10)};
      expect(keys.length, lessThanOrEqualTo(4));
      expect(keys.length, greaterThan(1));
    });

    test('changes with the shown second, the pixel and the lyric line', () {
      expect(key(10.4), isNot(key(10.6))); // fmtTime rounds: 0:10 → 0:11
      expect(key(10, lyric: 1), isNot(key(10, lyric: 2)));
      expect(key(10, dpr: 1).$2, 13);
      expect(key(10, dpr: 2).$2, 25);
    });
  });
}
