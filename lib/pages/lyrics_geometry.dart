import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../data.dart';
import '../state.dart';
import '../theme.dart';

/// Inputs that determine lyric measurement and line positions.
///
/// [lines] is compared by identity: AppState replaces the list when lyrics
/// change, so a new list correctly misses the cache while unchanged lyrics hit
/// it without an O(N) comparison on every playback-position tick.
class LyricsGeometrySpec {
  const LyricsGeometrySpec({
    required this.lines,
    required this.mode,
    required this.maxWidth,
    required this.textScaler,
    this.locale,
    this.big = 40,
    this.subBig = 18,
    this.small = 0.55,
    this.subSmall = 0.8,
    this.gap = 34,
    this.subGap = 8,
  });

  final List<LyricLine> lines;
  final LyricMode mode;
  final double maxWidth;
  final TextScaler textScaler;
  final Locale? locale;

  /// Full-size lyrics. Every line is laid out at this font, so line breaks are fixed;
  /// other rows only paint scaled down (scaling doesn't re-layout), so lines don't jump when switching.
  /// Other rows use [small] for lyrics (about 22pt) and [subSmall] for translations (about 14pt).
  final double big, subBig, small, subSmall;

  /// Vertical gap between rows and between the lyrics and translation inside a row.
  final double gap, subGap;

  String mainText(int row) =>
      mode == LyricMode.trans && lines[row].trans.isNotEmpty
      ? lines[row].trans
      : lines[row].text;

  String? subText(int row) =>
      mode == LyricMode.both && lines[row].trans.isNotEmpty
      ? lines[row].trans
      : null;

  @override
  bool operator ==(Object other) =>
      other is LyricsGeometrySpec &&
      identical(lines, other.lines) &&
      mode == other.mode &&
      maxWidth == other.maxWidth &&
      textScaler == other.textScaler &&
      locale == other.locale &&
      big == other.big &&
      subBig == other.subBig &&
      small == other.small &&
      subSmall == other.subSmall &&
      gap == other.gap &&
      subGap == other.subGap;

  @override
  int get hashCode => Object.hash(
    identityHashCode(lines),
    mode,
    maxWidth,
    textScaler,
    locale,
    big,
    subBig,
    small,
    subSmall,
    gap,
    subGap,
  );
}

/// Inclusive-exclusive range of lyric rows to build.
class LyricsWindow {
  const LyricsWindow(this.start, this.end);

  final int start, end;

  int get length => end - start;
  bool get isEmpty => end <= start;

  @override
  bool operator ==(Object other) =>
      other is LyricsWindow && start == other.start && end == other.end;

  @override
  int get hashCode => Object.hash(start, end);

  @override
  String toString() => 'LyricsWindow($start, $end)';
}

/// Cached line measurements and positions for one immutable lyric list/configuration.
///
/// Positions are stored for browsing geometry (every row small). Follow geometry
/// enlarges only the active row, so its positions are derived in O(1): rows after
/// the active row shift by that row's height delta.
class LyricsGeometry {
  LyricsGeometry._(
    this.spec,
    this._tops,
    this._mainHeights,
    this._browseHeights,
    this._activeHeights,
    this.maxActiveDelta,
    this.maxBrowseHeight,
  );

  factory LyricsGeometry.measure(LyricsGeometrySpec spec) {
    final heights = <(double, int, F, double, String), double>{};
    double measure(String s, double size, FontWeight w, F f, double h) =>
        heights.putIfAbsent((size, w.value, f, h, s), () {
          final tp = TextPainter(
            text: cjkSpan(s, ts(size, w: w, f: f, h: h)),
            textDirection: TextDirection.ltr,
            textScaler: spec.textScaler,
            locale: spec.locale,
          )..layout(maxWidth: spec.maxWidth);
          final height = tp.height;
          tp.dispose();
          return height;
        });

    final count = spec.lines.length;
    final tops = List<double>.filled(count, 0);
    final mainHeights = List<double>.filled(count, 0);
    final browseHeights = List<double>.filled(count, 0);
    final activeHeights = List<double>.filled(count, 0);
    var y = 0.0;
    var maxDelta = 0.0;
    var maxBrowse = 0.0;
    for (var i = 0; i < count; i++) {
      tops[i] = y;
      final mainHeight = measure(spec.mainText(i), spec.big, w900, F.wide, 1.1);
      mainHeights[i] = mainHeight;
      final sub = spec.subText(i);
      final subHeight = sub == null
          ? 0.0
          : measure(sub, spec.subBig, w700, F.body, 1.3);
      final browse =
          mainHeight * spec.small +
          (sub == null ? 0.0 : spec.subGap + subHeight * spec.subSmall);
      final active = mainHeight + (sub == null ? 0.0 : spec.subGap + subHeight);
      browseHeights[i] = browse;
      activeHeights[i] = active;
      maxDelta = math.max(maxDelta, active - browse);
      maxBrowse = math.max(maxBrowse, browse);
      y += browse + spec.gap;
    }
    return LyricsGeometry._(
      spec,
      tops,
      mainHeights,
      browseHeights,
      activeHeights,
      maxDelta,
      maxBrowse,
    );
  }

  final LyricsGeometrySpec spec;
  final List<double> _tops;
  final List<double> _mainHeights;
  final List<double> _browseHeights;
  final List<double> _activeHeights;

  /// The largest height increase when a row becomes active.
  final double maxActiveDelta;

  /// The largest browsing-mode row height, used to choose enough overscan for line-change motion.
  final double maxBrowseHeight;

  int get lineCount => _tops.length;

  String mainText(int row) => spec.mainText(row);
  String? subText(int row) => spec.subText(row);
  double mainHeight(int row) => _mainHeights[row];

  double _delta(int row) => _activeHeights[row] - _browseHeights[row];

  /// Top of [row]. Pass the singing row as [activeRow], or -1 while browsing.
  double top(int row, {required int activeRow}) {
    var out = _tops[row];
    if (activeRow >= 0 && row > activeRow) out += _delta(activeRow);
    return out;
  }

  double height(int row, {required int activeRow}) =>
      row == activeRow ? _activeHeights[row] : _browseHeights[row];

  /// Binary-search the rows intersecting the viewport plus [overscan].
  ///
  /// [offset] is subtracted from row tops when painting, so content in
  /// `[offset - overscan, offset + viewportHeight + overscan]` can be visible.
  LyricsWindow visibleWindow({
    required int activeRow,
    required double offset,
    required double viewportHeight,
    required double overscan,
  }) {
    if (lineCount == 0) return const LyricsWindow(0, 0);
    final minY = offset - overscan;
    final maxY = offset + viewportHeight + overscan;

    var lo = 0, hi = lineCount;
    while (lo < hi) {
      final mid = (lo + hi) >> 1;
      final bottom =
          top(mid, activeRow: activeRow) + height(mid, activeRow: activeRow);
      if (bottom < minY) {
        lo = mid + 1;
      } else {
        hi = mid;
      }
    }
    final start = lo;

    lo = 0;
    hi = lineCount;
    while (lo < hi) {
      final mid = (lo + hi) >> 1;
      if (top(mid, activeRow: activeRow) <= maxY) {
        lo = mid + 1;
      } else {
        hi = mid;
      }
    }
    return LyricsWindow(start, math.max(start, lo));
  }
}

class _BoundedCache<K, V> {
  _BoundedCache(this.max);
  final int max;
  final _m = <K, V>{};

  V putIfAbsent(K k, V Function() f) {
    final hit = _m[k];
    if (hit != null) return hit;
    if (_m.length >= max) _m.clear();
    return _m[k] = f();
  }

  void clear() => _m.clear();
}

final _geometries = _BoundedCache<LyricsGeometrySpec, LyricsGeometry>(8);

/// Geometry for [spec], measuring all rows only on the first use of that exact configuration.
LyricsGeometry lyricsGeometryFor(LyricsGeometrySpec spec) =>
    _geometries.putIfAbsent(spec, () => LyricsGeometry.measure(spec));

@visibleForTesting
void clearLyricsGeometryCache() => _geometries.clear();
