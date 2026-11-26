// The window geometry rules in native/window_placement.h, which every runner
// uses to restore the main window (issue #2526). Called through the test entry
// points in native/window_placement.c, so this is the code that ships.

import 'dart:convert';
import 'dart:ffi';
import 'dart:typed_data';

import 'package:ffi/ffi.dart';
import 'package:flutter_test/flutter_test.dart';

@Native<
  Int32 Function(
    Pointer<Double>,
    Int32,
    Pointer<Double>,
    Int32,
    Int32,
    Pointer<Double>,
    Pointer<Double>,
  )
>(
  symbol: 'ypm_window_place_test',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _place(
  Pointer<Double> saved,
  int flags,
  Pointer<Double> screens,
  int count,
  int primary,
  Pointer<Double> limits,
  Pointer<Double> out,
);

@Native<Int32 Function(Pointer<Utf8>, Pointer<Double>)>(
  symbol: 'ypm_window_parse_test',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _parse(Pointer<Utf8> json, Pointer<Double> out);

@Native<
  Int32 Function(Pointer<Double>, Double, Int32, Int32, Pointer<Utf8>, Int32)
>(
  symbol: 'ypm_window_save_json_test',
  assetId: 'package:yesplaymusic/qjs',
  isLeaf: true,
)
external int _saveJson(
  Pointer<Double> rect,
  double scale,
  int state,
  int position,
  Pointer<Utf8> buf,
  int size,
);

// YPM_WINDOW_HAS_* / YPM_PLACE_* / YPM_WINDOW_* state bits.
const hasSize = 1, hasPosition = 2, both = hasSize | hasPosition;
const none = -1, byDefault = 0, restored = 1, adjusted = 2, moved = 3;
const minimized = 1, maximized = 2, fullscreen = 4, tiled = 8;

/// x, y, width, height.
typedef Box = (double, double, double, double);

class Screen {
  const Screen(this.x, this.y, this.width, this.height, {this.scale = 1});
  final double x, y, width, height, scale;
}

Pointer<Double> _doubles(Arena a, List<double> values) {
  final p = a<Double>(values.isEmpty ? 1 : values.length);
  p.asTypedList(values.isEmpty ? 1 : values.length).setAll(0, values);
  return p;
}

(int, Box) place(
  Box? saved,
  List<Screen> screens, {
  int flags = both,
  int primary = 0,
}) => using((a) {
  final out = a<Double>(4);
  final code = _place(
    saved == null
        ? nullptr
        : _doubles(a, [saved.$1, saved.$2, saved.$3, saved.$4]),
    saved == null ? 0 : flags,
    _doubles(a, [
      for (final s in screens) ...[s.x, s.y, s.width, s.height, s.scale],
    ]),
    screens.length,
    primary,
    nullptr,
    out,
  );
  return (code, (out[0], out[1], out[2], out[3]));
});

(int, Box) parse(String json) => using((a) {
  final out = a<Double>(4);
  final flags = _parse(json.toNativeUtf8(allocator: a), out);
  return (flags, (out[0], out[1], out[2], out[3]));
});

String? saveJson(
  Box frame, {
  double scale = 1,
  int state = 0,
  bool position = true,
}) => using((a) {
  final buf = a<Uint8>(256);
  final n = _saveJson(
    _doubles(a, [frame.$1, frame.$2, frame.$3, frame.$4]),
    scale,
    state,
    position ? 1 : 0,
    buf.cast(),
    256,
  );
  return n == 0 ? null : utf8.decode(Uint8List.fromList(buf.asTypedList(n)));
});

// A 1920 × 1080 laptop-style primary screen with a 40 px taskbar at the bottom,
// and a 1600 × 900 monitor to its left (negative x) or above it (negative y).
const primary = Screen(0, 0, 1920, 1040);
const left = Screen(-1600, 0, 1600, 860);
const above = Screen(160, -900, 1600, 860);
const right = Screen(1920, 0, 2560, 1400);

void main() {
  group('restore', () {
    test('nothing saved: design size, centered on the primary screen', () {
      expect(place(null, [primary]), (byDefault, (240.0, 70.0, 1440.0, 900.0)));
      // On the second screen of the list when that's the primary one.
      expect(place(null, [left, primary], primary: 1), (
        byDefault,
        (240.0, 70.0, 1440.0, 900.0),
      ));
    });

    test('single screen: restored exactly', () {
      expect(place((100, 50, 1500, 950), [primary]), (
        restored,
        (100.0, 50.0, 1500.0, 950.0),
      ));
    });

    test('secondary screen left of the primary (negative x)', () {
      expect(place((-1500, 20, 1300, 820), [primary, left]), (
        restored,
        (-1500.0, 20.0, 1300.0, 820.0),
      ));
    });

    test('secondary screen above the primary (negative y)', () {
      expect(place((200, -880, 1400, 840), [primary, above]), (
        restored,
        (200.0, -880.0, 1400.0, 840.0),
      ));
    });

    test('spanning two screens that are both still there', () {
      expect(place((1500, 100, 1400, 900), [primary, right]), (
        restored,
        (1500.0, 100.0, 1400.0, 900.0),
      ));
    });
  });

  group('fewer or different screens', () {
    test('secondary screen unplugged: moved to the primary, centered', () {
      expect(place((-1500, 20, 1300, 820), [primary]), (
        moved,
        (310.0, 110.0, 1300.0, 820.0),
      ));
      expect(place((2200, 300, 1600, 1000), [primary]), (
        moved,
        (160.0, 20.0, 1600.0, 1000.0),
      ));
    });

    test(
      'unplugged screen: falls back to the primary, not the first listed',
      () {
        expect(place((5000, 5000, 1440, 900), [left, primary], primary: 1), (
          moved,
          (240.0, 70.0, 1440.0, 900.0),
        ));
      },
    );

    test('spanning onto a screen that is gone: pulled onto the one left', () {
      expect(place((1500, 100, 1400, 900), [primary]), (
        adjusted,
        (520.0, 100.0, 1400.0, 900.0),
      ));
    });

    test('lower resolution: size clamped to the work area', () {
      const small = Screen(0, 0, 1366, 728);
      expect(place((50, 40, 1440, 900), [small]), (
        adjusted,
        (0.0, 0.0, 1366.0, 728.0),
      ));
    });

    test('smaller screen that still fits the saved size: pulled inside', () {
      const mid = Screen(0, 25, 1680, 1025);
      expect(place((300, 200, 1600, 1000), [mid]), (
        adjusted,
        (80.0, 50.0, 1600.0, 1000.0),
      ));
    });

    test('a saved size below the minimum grows to the minimum', () {
      expect(place((100, 100, 800, 600), [primary]), (
        adjusted,
        (100.0, 100.0, 1280.0, 800.0),
      ));
    });
  });

  group('reachability', () {
    test('title bar above the work area (under the menu bar): moved down', () {
      const mac = Screen(0, 25, 1920, 1055);
      expect(place((100, 0, 1440, 900), [mac]), (
        adjusted,
        (100.0, 25.0, 1440.0, 900.0),
      ));
    });

    test('mostly off the right edge: pulled back in', () {
      expect(place((1700, 100, 1440, 900), [primary]), (
        adjusted,
        (480.0, 100.0, 1440.0, 900.0),
      ));
    });

    test('hanging below the taskbar: pulled up', () {
      expect(place((100, 400, 1440, 900), [primary]), (
        adjusted,
        (100.0, 140.0, 1440.0, 900.0),
      ));
    });

    test('a few pixels off an edge is still fine', () {
      // Windows counts the invisible resize border in the frame.
      expect(place((-7, 0, 1454, 907), [primary]), (
        restored,
        (-7.0, 0.0, 1454.0, 907.0),
      ));
    });

    test('title bar in the gap between screens of different heights', () {
      // The left screen is shorter; its bottom edge is at 860.
      expect(place((-1500, 600, 1300, 820), [primary, left]), (
        adjusted,
        (-1500.0, 40.0, 1300.0, 820.0),
      ));
    });
  });

  group('mixed DPI (Windows: physical pixels, size saved in logical)', () {
    const hiDpi = Screen(0, 0, 3840, 2100, scale: 2);
    const lowDpi = Screen(3840, 0, 1920, 1040);

    test('restored at the scale of the screen it was on', () {
      expect(place((200, 100, 1440, 900), [hiDpi, lowDpi]), (
        restored,
        (200.0, 100.0, 2880.0, 1800.0),
      ));
      expect(place((4000, 50, 1440, 900), [hiDpi, lowDpi]), (
        restored,
        (4000.0, 50.0, 1440.0, 900.0),
      ));
    });

    test('low-DPI screen gone: moved to the high-DPI primary, scaled', () {
      expect(place((4000, 50, 1440, 900), [hiDpi]), (
        moved,
        (480.0, 150.0, 2880.0, 1800.0),
      ));
    });

    test('minimum size is applied at the target scale', () {
      const scaled = Screen(0, 0, 2560, 1400, scale: 1.25);
      final (code, (_, _, w, h)) = place((0, 0, 1000, 700), [scaled]);
      expect(code, adjusted);
      expect((w, h), (1600.0, 1000.0));
    });
  });

  group('edge cases', () {
    test('no screens: leave it to the platform', () {
      expect(place((0, 0, 1440, 900), []).$1, none);
    });

    test('invalid primary index: first usable screen', () {
      expect(place(null, [const Screen(0, 0, 0, 0), primary], primary: 7), (
        byDefault,
        (240.0, 70.0, 1440.0, 900.0),
      ));
    });

    test('size only (Wayland): centered on the primary', () {
      expect(place((0, 0, 1500, 950), [primary], flags: hasSize), (
        restored,
        (210.0, 45.0, 1500.0, 950.0),
      ));
      expect(place((0, 0, 3000, 2000), [primary], flags: hasSize), (
        adjusted,
        (0.0, 0.0, 1920.0, 1040.0),
      ));
    });

    test('nonsense sizes count as nothing saved', () {
      expect(place((0, 0, 0, 900), [primary]).$1, byDefault);
      expect(place((0, 0, -5, 900), [primary]).$1, byDefault);
      expect(place((0, 0, double.nan, 900), [primary]).$1, byDefault);
      expect(place((double.infinity, 0, 1440, 900), [primary]).$1, restored);
    });
  });

  group('window.json', () {
    test('parses what it writes', () {
      final json = saveJson((-1500, -20, 1300, 820))!;
      expect(jsonDecode(json), {
        'version': 1,
        'x': -1500,
        'y': -20,
        'width': 1300,
        'height': 820,
      });
      expect(parse(json), (both, (-1500.0, -20.0, 1300.0, 820.0)));
    });

    test('size is saved in logical pixels', () {
      final json = saveJson((3840, 0, 2880, 1800), scale: 2)!;
      expect(parse(json), (both, (3840.0, 0.0, 1440.0, 900.0)));
      // 125 %: rounded to whole pixels.
      expect(parse(saveJson((10, 10, 1801, 1125), scale: 1.25)!).$2, (
        10.0,
        10.0,
        1441.0,
        900.0,
      ));
    });

    test('maximized, minimized, full screen or snapped: nothing written', () {
      for (final state in [minimized, maximized, fullscreen, tiled]) {
        expect(saveJson((0, 0, 1920, 1040), state: state), isNull);
      }
      expect(saveJson((0, 0, 1920, 1040), state: 0), isNotNull);
    });

    test('without a position (Wayland)', () {
      final json = saveJson((0, 0, 1500, 950), position: false)!;
      expect(jsonDecode(json), {'version': 1, 'width': 1500, 'height': 950});
      expect(parse(json), (hasSize, (0.0, 0.0, 1500.0, 950.0)));
    });

    test('a frame that is not a usable size is not written', () {
      expect(saveJson((0, 0, 0, 900)), isNull);
      expect(saveJson((0, 0, double.nan, 900)), isNull);
    });

    test('tolerates spacing, key order, other keys and fractions', () {
      expect(
        parse(
          '{ "height" :900,\n"extra": "x", "width": 1440.6, "y": 5, "x": -3 }',
        ),
        (both, (-3.0, 5.0, 1440.0, 900.0)),
      );
    });

    test('damaged or missing data: nothing usable', () {
      for (final json in [
        '',
        '{}',
        'not json',
        '{"width": 1440}',
        '{"width": 1440, "height":',
        '{"width": "1440", "height": "900"}',
        '{"width": 0, "height": 900}',
        '{"width": -1440, "height": 900}',
        '{"width": 1e9, "height": 900}',
        '{"width": 99999999999, "height": 900}',
        '{"width": 14x0, "height": 900}',
      ]) {
        expect(parse(json).$1, 0, reason: json);
      }
    });

    test('a damaged position keeps the size', () {
      expect(parse('{"x": "left", "y": 10, "width": 1440, "height": 900}'), (
        hasSize,
        (0.0, 0.0, 1440.0, 900.0),
      ));
    });
  });
}
