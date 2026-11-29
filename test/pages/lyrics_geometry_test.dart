import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/pages/lyrics_geometry.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show prepareEnv;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(prepareEnv);
  tearDown(clearLyricsGeometryCache);

  LyricsGeometrySpec specFor(
    List<LyricLine> lines, {
    LyricMode mode = LyricMode.both,
    double maxWidth = 760,
    TextScaler textScaler = TextScaler.noScaling,
    Locale? locale,
    double big = 40,
  }) => LyricsGeometrySpec(
    lines: lines,
    mode: mode,
    maxWidth: maxWidth,
    textScaler: textScaler,
    locale: locale,
    big: big,
  );

  test(
    'geometry cache hits the same inputs and misses every key dimension',
    () {
      final lines = [
        const LyricLine('first line', '第一行', 0),
        const LyricLine('second line', '第二行', 1000),
      ];
      final base = specFor(lines, locale: const Locale('zh'));
      final cached = lyricsGeometryFor(base);
      expect(
        identical(
          cached,
          lyricsGeometryFor(specFor(lines, locale: const Locale('zh'))),
        ),
        isTrue,
      );

      final missed = [
        specFor([
          const LyricLine('first line', '第一行', 0),
          const LyricLine('second line', '第二行', 1000),
        ], locale: const Locale('zh')),
        specFor(lines, mode: LyricMode.original, locale: const Locale('zh')),
        specFor(lines, maxWidth: 500, locale: const Locale('zh')),
        specFor(
          lines,
          textScaler: const TextScaler.linear(1.4),
          locale: const Locale('zh'),
        ),
        specFor(lines, locale: const Locale('en')),
        specFor(lines, big: 38, locale: const Locale('zh')),
      ];
      for (final spec in missed) {
        expect(identical(cached, lyricsGeometryFor(spec)), isFalse);
      }
    },
  );

  test(
    'follow positions derive from browsing positions with one active-row delta',
    () {
      final lines = [
        const LyricLine('short', '', 0),
        const LyricLine(
          'a much longer active line that wraps at the lyric width and has a translation',
          '一行很长而且会换行的翻译文本',
          1000,
        ),
        const LyricLine('after', '之后', 2000),
        const LyricLine('last', '', 3000),
      ];
      final g = lyricsGeometryFor(specFor(lines));
      final active = 1;
      final delta =
          g.height(active, activeRow: active) - g.height(active, activeRow: -1);
      expect(delta, greaterThan(0));

      for (var row = 0; row < lines.length; row++) {
        final browseTop = g.top(row, activeRow: -1);
        final expected = row > active ? browseTop + delta : browseTop;
        expect(g.top(row, activeRow: active), closeTo(expected, 0.0001));
      }
      expect(g.mainText(1), lines[1].text);
      expect(g.subText(1), lines[1].trans);
    },
  );

  test('lyric mode selects original, translation, or both rows', () {
    final lines = [const LyricLine('original words', '翻译歌词', 0)];
    final both = lyricsGeometryFor(specFor(lines));
    expect(both.mainText(0), 'original words');
    expect(both.subText(0), '翻译歌词');

    final original = lyricsGeometryFor(
      specFor(lines, mode: LyricMode.original),
    );
    expect(original.mainText(0), 'original words');
    expect(original.subText(0), isNull);

    final trans = lyricsGeometryFor(specFor(lines, mode: LyricMode.trans));
    expect(trans.mainText(0), '翻译歌词');
    expect(trans.subText(0), isNull);
  });

  test('visible window binary search matches brute-force row intersection', () {
    final lines = [
      for (var i = 0; i < 90; i++)
        LyricLine(
          i % 7 == 0
              ? 'line $i with enough text to wrap around the lyrics column'
              : 'line $i',
          i % 5 == 0 ? '第 $i 行翻译，用来改变这一行的高度' : '',
          i * 1000,
        ),
    ];
    final g = lyricsGeometryFor(specFor(lines));
    final maxOffset = g.top(lines.length - 1, activeRow: -1) + 500;

    for (final activeRow in [-1, 0, 41, 89]) {
      for (final offset in [-120.0, 0.0, 733.0, maxOffset]) {
        for (final viewport in [240.0, 458.0]) {
          const overscan = 137.0;
          final actual = g.visibleWindow(
            activeRow: activeRow,
            offset: offset,
            viewportHeight: viewport,
            overscan: overscan,
          );
          final minY = offset - overscan;
          final maxY = offset + viewport + overscan;
          bool visible(int row) {
            final top = g.top(row, activeRow: activeRow);
            final bottom = top + g.height(row, activeRow: activeRow);
            return bottom >= minY && top <= maxY;
          }

          var start = 0;
          while (start < lines.length && !visible(start)) {
            start++;
          }
          var end = start;
          while (end < lines.length && visible(end)) {
            end++;
          }
          expect(
            actual,
            LyricsWindow(start, end),
            reason: 'active=$activeRow offset=$offset viewport=$viewport',
          );
        }
      }
    }
  });

  test('text scaling participates in measurement', () {
    final lines = [const LyricLine('scaling lyric line', '', 0)];
    final normal = lyricsGeometryFor(specFor(lines));
    final scaled = lyricsGeometryFor(
      specFor(lines, textScaler: const TextScaler.linear(1.5)),
    );
    expect(scaled.mainHeight(0), greaterThan(normal.mainHeight(0)));
  });
}
