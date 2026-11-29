import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/cover_color.dart';

String hex(Color c) => '#${c.toARGB32().toRadixString(16).substring(2)}';

void main() {
  tearDown(() => CoverColors.instance.resetForTest());

  test('纯色像素：主色就是它本身', () {
    final px = Uint8List(4 * 100);
    for (var i = 0; i < 100; i++) {
      px.setAll(i * 4, [200, 30, 60, 255]);
    }
    final p = CoverPalette.fromPixels(px);
    expect(HSLColor.fromColor(p.dominant).hue, closeTo(345, 5));
    expect(p.onCard, const Color(0xFFFFFFFF));
  });

  test('黑白像素：不硬造色相', () {
    final px = Uint8List(4 * 100);
    for (var i = 0; i < 100; i++) {
      final v = i.isEven ? 20 : 220;
      px.setAll(i * 4, [v, v, v, 255]);
    }
    final p = CoverPalette.fromPixels(px);
    expect(HSLColor.fromColor(p.deep).saturation, 0);
  });

  test('粉红 / 品红像素 → 酒红系背景', () {
    final px = Uint8List(4 * 100);
    for (var i = 0; i < 100; i++) {
      px.setAll(i * 4, [230 - i, 80 + i ~/ 4, 160 + i ~/ 3, 255]);
    }
    final p = CoverPalette.fromPixels(px);
    final h = HSLColor.fromColor(p.deep).hue;
    expect(h > 300 || h < 20, isTrue, reason: '实际 ${hex(p.deep)}');
  });

  test('fallback is neutral dark gray with readable white text', () {
    const fb = CoverPalette.fallback;
    for (final c in [fb.dominant, fb.deep, fb.card]) {
      final hsl = HSLColor.fromColor(c);
      expect(hsl.saturation, lessThan(0.12), reason: 'should stay neutral');
      expect(hsl.lightness, lessThan(0.22), reason: 'should stay dark');
    }
    expect(fb.deep, isNot(const Color(0xFF7B1D2E)));
    expect(fb.card, isNot(const Color(0xFF7B1D2E)));
    expect(fb.onCard, const Color(0xFFFFFFFF));
    expect(fb.darkText, isFalse);
  });

  testWidgets(
    'CoverTone keeps last valid color while switching to an uncached cover',
    (tester) async {
      final blue = CoverPalette.fromColor(const Color(0xFF2B6CB0));
      final green = CoverPalette.fromColor(const Color(0xFF2F855A));
      final pendingA = Completer<CoverPalette?>();
      final pendingB = Completer<CoverPalette?>();

      CoverColors.instance.debugExtractor = (id) => switch (id) {
        'cover-a' => pendingA.future,
        'cover-b' => pendingB.future,
        _ => Future.value(null),
      };

      late CoverPalette seen;
      Widget buildTone(String coverId) => CoverTone(
        coverId: coverId,
        duration: const Duration(milliseconds: 200),
        builder: (_, pal) {
          seen = pal;
          return ColoredBox(color: pal.deep);
        },
      );

      // 1. Initial mount with uncached cover -> neutral dark gray fallback
      await tester.pumpWidget(buildTone('cover-a'));
      expect(seen, CoverPalette.fallback);

      // 2. First cover resolves -> transitions to blue
      pendingA.complete(blue);
      await tester.pumpAndSettle();
      expect(seen.deep, blue.deep);

      // 3. Switch to uncached cover-b -> holds blue instead of flashing fallback
      await tester.pumpWidget(buildTone('cover-b'));
      await tester.pump(const Duration(milliseconds: 100));
      await tester.pump(const Duration(milliseconds: 100));
      expect(seen.deep, blue.deep);
      expect(seen.deep, isNot(CoverPalette.fallback.deep));

      // 4. cover-b resolves -> transitions directly to green
      pendingB.complete(green);
      await tester.pumpAndSettle();
      expect(seen.deep, green.deep);

      // 5. Empty coverId -> cleanly falls back to neutral dark gray
      await tester.pumpWidget(buildTone(''));
      await tester.pumpAndSettle();
      expect(seen.deep, CoverPalette.fallback.deep);
    },
  );

  group('CoverColors preload scheduling', () {
    final palette = CoverPalette.fromColor(const Color(0xFF336699));

    test('bounds concurrency and keeps input order', () async {
      final ids = [for (var i = 0; i < 12; i++) 'cover-$i'];
      final completers = {for (final id in ids) id: Completer<CoverPalette?>()};
      final started = <String>[];
      var active = 0;
      var maxActive = 0;
      CoverColors.instance.debugExtractor = (id) {
        started.add(id);
        active++;
        if (active > maxActive) maxActive = active;
        return completers[id]!.future.whenComplete(() => active--);
      };

      final done = CoverColors.instance.preload(ids);
      expect(started, ids.sublist(0, 6));
      expect(active, 6);
      expect(maxActive, 6);

      for (var i = ids.length - 1; i >= 0; i--) {
        completers[ids[i]]!.complete(palette);
      }
      await done;

      expect(started, ids);
      expect(maxActive, 6);
    });

    test('foreground load promotes a queued preload cover', () async {
      final ids = [for (var i = 0; i < 10; i++) 'cover-$i'];
      final completers = {for (final id in ids) id: Completer<CoverPalette?>()};
      final started = <String>[];
      CoverColors.instance.debugExtractor = (id) {
        started.add(id);
        return completers[id]!.future;
      };

      final done = CoverColors.instance.preload(ids);
      expect(started, ids.sublist(0, 6));

      final direct = CoverColors.instance.load(ids[8]);
      completers[ids[0]]!.complete(palette);
      await pumpEventQueue();
      expect(started[6], ids[8]);

      for (var i = 1; i < ids.length; i++) {
        completers[ids[i]]!.complete(palette);
      }
      await done;
      expect(await direct, palette);
    });

    test(
      'deduplicates preload input and coalesces direct load calls',
      () async {
        final completer = Completer<CoverPalette?>();
        var calls = 0;
        CoverColors.instance.debugExtractor = (id) {
          calls++;
          return completer.future;
        };

        final done = CoverColors.instance.preload(['same', 'same']);
        final direct = CoverColors.instance.load('same');
        expect(calls, 1);

        completer.complete(palette);
        expect(await direct, palette);
        await done;
        expect(calls, 1);
      },
    );

    test('preload uses memory cache without extracting again', () async {
      CoverColors.instance.debugPut('cached', palette);
      final completer = Completer<CoverPalette?>();
      final started = <String>[];
      CoverColors.instance.debugExtractor = (id) {
        started.add(id);
        return completer.future;
      };

      final done = CoverColors.instance.preload(['cached', 'new']);
      expect(started, ['new']);
      completer.complete(palette);
      await done;
      expect(started, ['new']);
      expect(CoverColors.instance.peek('cached'), palette);
    });

    test('batches notifications from completed extractions', () async {
      final completers = {
        'a': Completer<CoverPalette?>(),
        'b': Completer<CoverPalette?>(),
      };
      CoverColors.instance.debugExtractor = (id) => completers[id]!.future;
      var notifications = 0;
      void listener() => notifications++;
      CoverColors.instance.addListener(listener);
      try {
        final done = CoverColors.instance.preload(['a', 'b']);
        completers['a']!.complete(palette);
        completers['b']!.complete(palette);
        await pumpEventQueue();
        expect(notifications, 0);

        await Future<void>.delayed(const Duration(milliseconds: 150));
        expect(notifications, 1);
        await done;
      } finally {
        CoverColors.instance.removeListener(listener);
      }
    });
  });

  group('CoverColors disk cache', () {
    late Directory tmpDir;
    late String cachePath;

    setUp(() {
      tmpDir = Directory.systemTemp.createTempSync('ypm_cover_color_test_');
      cachePath = p.join(tmpDir.path, 'cover_colors.json');
    });

    tearDown(() {
      CoverColors.instance.resetForTest();
      if (tmpDir.existsSync()) tmpDir.deleteSync(recursive: true);
    });

    test(
      'persists extracted colors and hydrates synchronously on restart',
      () async {
        final blue = CoverPalette.fromColor(const Color(0xFF1D4ED8));
        CoverColors.instance.initDiskCache(
          cachePath,
          saveDebounce: const Duration(milliseconds: 10),
        );
        CoverColors.instance.debugExtractor = (id) async {
          if (id == 'ok') return blue;
          return null; // failed extraction should not be persisted
        };

        await CoverColors.instance.load('ok');
        await CoverColors.instance.load('broken');
        await CoverColors.instance.flush();

        expect(File(cachePath).existsSync(), isTrue);
        expect(File('$cachePath.tmp').existsSync(), isFalse);

        // Simulate cold restart
        CoverColors.instance.resetForTest();
        CoverColors.instance.initDiskCache(cachePath);

        final hydrated = CoverColors.instance.peek('ok');
        expect(hydrated, isNotNull);
        expect(hydrated!.dominant, blue.dominant);
        expect(hydrated.deep, blue.deep);
        expect(hydrated.card, blue.card);

        // Failed extraction was not persisted to disk
        final raw = jsonDecode(File(cachePath).readAsStringSync()) as Map;
        expect(raw['v'], 1);
        expect((raw['entries'] as Map).containsKey('broken'), isFalse);
      },
    );

    test(
      'evicts least recently used entries when exceeding maxEntries',
      () async {
        CoverColors.instance.initDiskCache(
          cachePath,
          maxEntries: 3,
          saveDebounce: const Duration(milliseconds: 10),
        );

        CoverColors.instance.debugPut(
          'a',
          CoverPalette.fromColor(const Color(0xFF112233)),
        );
        CoverColors.instance.debugPut(
          'b',
          CoverPalette.fromColor(const Color(0xFF223344)),
        );
        CoverColors.instance.debugPut(
          'c',
          CoverPalette.fromColor(const Color(0xFF334455)),
        );

        // Touch 'a' so 'b' becomes the least recently used entry
        expect(CoverColors.instance.peek('a'), isNotNull);

        CoverColors.instance.debugPut(
          'd',
          CoverPalette.fromColor(const Color(0xFF445566)),
        );
        await CoverColors.instance.flush();

        final raw = jsonDecode(File(cachePath).readAsStringSync()) as Map;
        final entries = raw['entries'] as Map;
        expect(entries.length, 3);
        expect(entries.containsKey('b'), isFalse);
        expect(entries.keys, containsAll(['a', 'c', 'd']));
      },
    );

    test(
      'silently ignores corrupted or mismatched-version cache files',
      () async {
        File(cachePath).writeAsStringSync('{not valid json!!!');
        expect(
          () => CoverColors.instance.initDiskCache(cachePath),
          returnsNormally,
        );
        expect(CoverColors.instance.peek('anything'), isNull);

        File(cachePath).writeAsStringSync(
          jsonEncode({
            'v': 999,
            'entries': {'old': 0xFF123456},
          }),
        );
        CoverColors.instance.resetForTest();
        CoverColors.instance.initDiskCache(cachePath);
        expect(CoverColors.instance.peek('old'), isNull);

        // Subsequent writes still overwrite cleanly with valid v1 schema
        CoverColors.instance.debugPut(
          'fresh',
          CoverPalette.fromColor(const Color(0xFF10B981)),
        );
        await CoverColors.instance.flush();

        final raw = jsonDecode(File(cachePath).readAsStringSync()) as Map;
        expect(raw['v'], 1);
        expect((raw['entries'] as Map).containsKey('fresh'), isTrue);
      },
    );

    test('clear removes both memory and disk cache', () async {
      CoverColors.instance.initDiskCache(
        cachePath,
        saveDebounce: const Duration(milliseconds: 10),
      );
      CoverColors.instance.debugPut(
        'a',
        CoverPalette.fromColor(const Color(0xFF112233)),
      );
      await CoverColors.instance.flush();
      expect(File(cachePath).existsSync(), isTrue);

      await CoverColors.instance.clear();
      expect(File(cachePath).existsSync(), isFalse);
      expect(CoverColors.instance.peek('a'), isNull);
    });
  });
}
