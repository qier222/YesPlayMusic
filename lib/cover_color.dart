import 'dart:async';
import 'dart:convert';
import 'platform/io.dart';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import 'cache/image_cache.dart';
import 'theme.dart';

/// A set of colors extracted from a cover.
///
/// - [dominant]: the most representative color in the cover (original, unadjusted).
/// - [deep]: a darkened version for large backgrounds (Now Playing, Coverflow, album page header, playlist detail panel),
///   keeping white text readable, with lightness close to the Moon River burgundy #7B1D2E in the design.
/// - [card]: card background, keeping the cover's own lightness (a light cover gives a light card).
/// - [onCard]: text color on the card, white or black depending on the brightness of [card].
@immutable
class CoverPalette {
  const CoverPalette({
    required this.dominant,
    required this.deep,
    required this.card,
    required this.onCard,
  });

  final Color dominant, deep, card, onCard;

  /// Whether the card background is light (needs dark text).
  bool get darkText => onCard != const Color(0xFFFFFFFF);

  /// Neutral dark gray fallback used before extraction completes or when a cover is unavailable.
  static const fallback = CoverPalette(
    dominant: Color(0xFF242428),
    deep: Color(0xFF1C1C20),
    card: Color(0xFF242428),
    onCard: Color(0xFFFFFFFF),
  );

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is CoverPalette &&
          dominant == other.dominant &&
          deep == other.deep &&
          card == other.card &&
          onCard == other.onCard;

  @override
  int get hashCode => Object.hash(dominant, deep, card, onCard);

  /// Pure function: computes the palette from RGBA pixels. Separate so it can be tested.
  factory CoverPalette.fromPixels(Uint8List rgba) {
    final dominant = _dominant(rgba);
    return CoverPalette.fromColor(dominant);
  }

  factory CoverPalette.fromColor(Color c) {
    final hsl = HSLColor.fromColor(c);
    // Nearly colorless covers (black-and-white photos etc.) stay neutral instead of inventing a hue
    final chromatic = hsl.saturation > 0.12;
    final s = chromatic ? math.min(hsl.saturation, 0.72) : 0.0;
    final deep = HSLColor.fromAHSL(
      1,
      hsl.hue,
      s,
      chromatic ? 0.3 : 0.2,
    ).toColor();
    final card = HSLColor.fromAHSL(
      1,
      hsl.hue,
      s,
      hsl.lightness.clamp(0.3, 0.82),
    ).toColor();
    final onCard = card.computeLuminance() > 0.42
        ? const Color(0xFF0B0B0D)
        : const Color(0xFFFFFFFF);
    return CoverPalette(dominant: c, deep: deep, card: card, onCard: onCard);
  }
}

/// Dominant color algorithm:
/// 1. Quantize each channel to 4 bits (4096 buckets), counting pixels and summing colors;
/// 2. Score each bucket = count × (0.01 + chroma²), down-weighting too dark / too light buckets, so vivid, large areas win;
/// 3. Around the winning bucket's hue, average the vivid enough pixels within ±18° again for a steadier result;
/// 4. With too few colorful pixels (<4%) the cover is treated as black-and-white and the overall average is returned.
Color _dominant(Uint8List rgba) {
  final count = Int32List(4096);
  final sumR = Int32List(4096), sumG = Int32List(4096), sumB = Int32List(4096);
  var total = 0, ar = 0, ag = 0, ab = 0;
  for (var i = 0; i + 3 < rgba.length; i += 4) {
    if (rgba[i + 3] < 128) continue;
    final r = rgba[i], g = rgba[i + 1], b = rgba[i + 2];
    final k = (r >> 4) << 8 | (g >> 4) << 4 | (b >> 4);
    count[k]++;
    sumR[k] += r;
    sumG[k] += g;
    sumB[k] += b;
    total++;
    ar += r;
    ag += g;
    ab += b;
  }
  if (total == 0) return CoverPalette.fallback.dominant;
  final average = Color.fromARGB(255, ar ~/ total, ag ~/ total, ab ~/ total);

  var best = -1;
  var bestScore = 0.0;
  var chromaticPixels = 0;
  for (var k = 0; k < 4096; k++) {
    final n = count[k];
    if (n == 0) continue;
    final r = sumR[k] / n / 255, g = sumG[k] / n / 255, b = sumB[k] / n / 255;
    final mx = math.max(r, math.max(g, b)), mn = math.min(r, math.min(g, b));
    final chroma = mx - mn;
    final l = (mx + mn) / 2;
    if (chroma > 0.16) chromaticPixels += n;
    // Chroma squared: a small but vivid color (e.g. a red coat) can beat a large gray-brown background
    var w = 0.01 + chroma * chroma;
    if (l < 0.12 || l > 0.92) w *= 0.15;
    final score = n * w;
    if (score > bestScore) {
      bestScore = score;
      best = k;
    }
  }
  if (best < 0 || chromaticPixels < total * 0.04) return average;

  final seed = HSLColor.fromColor(
    Color.fromARGB(
      255,
      sumR[best] ~/ count[best],
      sumG[best] ~/ count[best],
      sumB[best] ~/ count[best],
    ),
  );
  var n = 0, r = 0, g = 0, b = 0;
  for (var k = 0; k < 4096; k++) {
    final c = count[k];
    if (c == 0) continue;
    final col = Color.fromARGB(255, sumR[k] ~/ c, sumG[k] ~/ c, sumB[k] ~/ c);
    final h = HSLColor.fromColor(col);
    if (h.saturation < 0.2 || h.lightness < 0.12 || h.lightness > 0.92) {
      continue;
    }
    final dh = (h.hue - seed.hue).abs();
    if (math.min(dh, 360 - dh) > 18) continue;
    n += c;
    r += sumR[k];
    g += sumG[k];
    b += sumB[k];
  }
  if (n == 0) return seed.toColor();
  return Color.fromARGB(255, r ~/ n, g ~/ n, b ~/ n);
}

/// Cover color cache with optional lightweight disk persistence.
///
/// At launch [initDiskCache] hydrates previously extracted colors synchronously,
/// and [preload] warms any remaining covers; uncached covers are computed
/// asynchronously and notify listeners to rebuild when done.
class CoverColors extends ChangeNotifier {
  CoverColors._();
  static final instance = CoverColors._();

  static const _schemaVersion = 1;
  static const defaultMaxEntries = 2000;
  static const defaultSaveDebounce = Duration(milliseconds: 500);

  final _cache = <String, CoverPalette>{};
  final _pending = <String, Future<CoverPalette>>{};
  // Insertion-ordered map (oldest first, most recently used last) for LRU eviction.
  final _diskEntries = <String, int>{};

  String? _diskPath;
  int _maxEntries = defaultMaxEntries;
  Duration _saveDebounce = defaultSaveDebounce;
  Timer? _saveTimer;
  Future<void> _writing = Future.value();

  /// Test hook to override cover extraction without touching disk or network.
  @visibleForTesting
  Future<CoverPalette?> Function(String coverId)? debugExtractor;

  /// Configures the disk cache file path and synchronously hydrates cached colors.
  /// Pass `null` to disable disk persistence (e.g. in tests).
  void initDiskCache(
    String? filePath, {
    int maxEntries = defaultMaxEntries,
    Duration saveDebounce = defaultSaveDebounce,
  }) {
    _saveTimer?.cancel();
    _saveTimer = null;
    _diskPath = filePath;
    _maxEntries = math.max(1, maxEntries);
    _saveDebounce = saveDebounce;
    _diskEntries.clear();
    if (filePath == null) return;

    try {
      final file = File(filePath);
      if (!file.existsSync()) return;
      final decoded = jsonDecode(file.readAsStringSync());
      if (decoded is! Map || decoded['v'] != _schemaVersion) return;
      final entries = decoded['entries'];
      if (entries is! Map) return;
      for (final entry in entries.entries) {
        final key = entry.key;
        final val = entry.value;
        if (key is String && key.isNotEmpty && val is int) {
          _diskEntries.remove(key);
          _diskEntries[key] = val;
          _cache[key] = CoverPalette.fromColor(Color(val));
        }
      }
      _trimDiskEntries();
    } catch (_) {
      // Silently ignore corrupted or unreadable cache files.
      _diskEntries.clear();
    }
  }

  /// Gets colors synchronously; returns null and starts computing if not ready yet.
  CoverPalette? peek(String coverId) {
    if (coverId.isEmpty) return null;
    final hit = _cache[coverId];
    if (hit == null) {
      load(coverId);
      return null;
    }
    final argb = _diskEntries.remove(coverId);
    if (argb != null) _diskEntries[coverId] = argb;
    return hit;
  }

  Future<CoverPalette> load(String coverId) {
    if (coverId.isEmpty) return SynchronousFuture(CoverPalette.fallback);
    final hit = _cache[coverId];
    if (hit != null) {
      final argb = _diskEntries.remove(coverId);
      if (argb != null) _diskEntries[coverId] = argb;
      return SynchronousFuture(hit);
    }
    return _pending[coverId] ??= _runExtract(coverId).then((extracted) {
      final palette = extracted ?? CoverPalette.fallback;
      _cache[coverId] = palette;
      _pending.remove(coverId);
      if (extracted != null) {
        _recordDiskEntry(coverId, extracted.dominant.toARGB32());
      }
      notifyListeners();
      return palette;
    });
  }

  Future<void> preload(Iterable<String> coverIds) =>
      Future.wait(coverIds.toSet().map(load));

  /// Flushes any debounced disk write and waits for in-flight writes to finish.
  Future<void> flush() async {
    if (_saveTimer != null) {
      _saveTimer!.cancel();
      _saveTimer = null;
      _enqueueWrite();
    }
    await _writing;
  }

  /// Clears both memory and disk cover color caches.
  Future<void> clear() async {
    _saveTimer?.cancel();
    _saveTimer = null;
    _cache.clear();
    _diskEntries.clear();
    final path = _diskPath;
    if (path != null) {
      _writing = _writing.then((_) async {
        for (final target in [path, '$path.tmp']) {
          try {
            final f = File(target);
            if (await f.exists()) await f.delete();
          } catch (_) {}
        }
      });
      await _writing;
    }
    notifyListeners();
  }

  /// Resets all in-memory state and test hooks without deleting any disk file.
  @visibleForTesting
  void resetForTest() {
    _saveTimer?.cancel();
    _saveTimer = null;
    _cache.clear();
    _pending.clear();
    _diskEntries.clear();
    _diskPath = null;
    _maxEntries = defaultMaxEntries;
    _saveDebounce = defaultSaveDebounce;
    debugExtractor = null;
  }

  /// Seeds a palette in memory (and schedules disk persistence if enabled).
  @visibleForTesting
  void debugPut(String coverId, CoverPalette palette) {
    _cache[coverId] = palette;
    _recordDiskEntry(coverId, palette.dominant.toARGB32());
    notifyListeners();
  }

  void _recordDiskEntry(String coverId, int argb) {
    _diskEntries.remove(coverId);
    _diskEntries[coverId] = argb;
    _trimDiskEntries();
    _scheduleSave();
  }

  void _trimDiskEntries() {
    while (_diskEntries.length > _maxEntries) {
      final oldest = _diskEntries.keys.first;
      _diskEntries.remove(oldest);
      _cache.remove(oldest);
    }
  }

  void _scheduleSave() {
    if (_diskPath == null) return;
    _saveTimer?.cancel();
    _saveTimer = Timer(_saveDebounce, () {
      _saveTimer = null;
      _enqueueWrite();
    });
  }

  void _enqueueWrite() {
    final path = _diskPath;
    if (path == null) return;
    final snapshot = jsonEncode({
      'v': _schemaVersion,
      'entries': Map<String, int>.from(_diskEntries),
    });
    _writing = _writing.then((_) async {
      try {
        final file = File(path);
        await file.parent.create(recursive: true);
        final tmp = File('$path.tmp');
        await tmp.writeAsString(snapshot, flush: true);
        await tmp.rename(path);
      } catch (_) {
        // Disk cache is best-effort; never break UI on I/O errors.
      }
    });
  }

  Future<CoverPalette?> _runExtract(String coverId) {
    final custom = debugExtractor;
    if (custom != null) return custom(coverId);
    return _extract(coverId);
  }

  static Future<Uint8List> _bytes(String id) async {
    if (id.startsWith('http://') || id.startsWith('https://')) {
      // Shares the disk cache with cover display, downloads only once
      return ImageDiskCache.instance.bytes(id);
    }
    final path = id.startsWith('file://') ? Uri.parse(id).toFilePath() : id;
    return File(path).readAsBytes();
  }

  static Future<CoverPalette?> _extract(String coverId) async {
    try {
      final codec = await ui.instantiateImageCodec(
        await _bytes(coverId),
        targetWidth: 48,
        targetHeight: 48,
      );
      final frame = await codec.getNextFrame();
      final bytes = await frame.image.toByteData(
        format: ui.ImageByteFormat.rawRgba,
      );
      frame.image.dispose();
      codec.dispose();
      if (bytes == null) return null;
      return CoverPalette.fromPixels(bytes.buffer.asUint8List());
    } catch (_) {
      return null;
    }
  }
}

/// Picks colors from the cover and transitions smoothly when the cover changes.
///
/// While switching to a new cover whose palette is still loading, keeps the last
/// valid palette so the background transitions directly to the new cover's color
/// instead of flashing back to [CoverPalette.fallback].
///
/// ```dart
/// CoverTone(coverId: al.cover, builder: (context, p) => Container(color: p.deep))
/// ```
class CoverTone extends StatefulWidget {
  const CoverTone({
    super.key,
    required this.coverId,
    required this.builder,
    this.duration = const Duration(milliseconds: 500),
    this.curve = Curves.easeOutCubic,
  });

  final String coverId;
  final Widget Function(BuildContext context, CoverPalette palette) builder;
  final Duration duration;
  final Curve curve;

  @override
  State<CoverTone> createState() => _CoverToneState();
}

class _CoverToneState extends State<CoverTone> {
  CoverPalette? _lastValid;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: CoverColors.instance,
      builder: (context, _) {
        final CoverPalette rawTarget;
        if (widget.coverId.isEmpty) {
          _lastValid = null;
          rawTarget = CoverPalette.fallback;
        } else {
          final hit = CoverColors.instance.peek(widget.coverId);
          if (hit != null) {
            _lastValid = hit;
          }
          rawTarget = hit ?? _lastValid ?? CoverPalette.fallback;
        }
        final target = _applyCoverTint(rawTarget);
        return TweenAnimationBuilder<CoverPalette>(
          tween: _PaletteTween(end: target),
          duration: scaleDuration(widget.duration),
          curve: widget.curve,
          builder: (context, v, _) => widget.builder(context, v),
        );
      },
    );
  }

  static CoverPalette _applyCoverTint(CoverPalette raw) {
    final ct = activeLook.tokens.cover;
    if (!ct.enabled || ct.strength <= 0) {
      return CoverPalette(
        dominant: P.surface,
        deep: P.ground,
        card: P.surface,
        onCard: P.ink,
      );
    }
    if (ct.saturation >= 0.999 && ct.strength >= 0.999) return raw;
    Color adjust(Color c, Color base) {
      var out = c;
      if (ct.saturation < 0.999) {
        final hsl = HSLColor.fromColor(c);
        out = hsl
            .withSaturation((hsl.saturation * ct.saturation).clamp(0, 1))
            .toColor();
      }
      if (ct.strength < 0.999) {
        out = Color.lerp(base, out, ct.strength)!;
      }
      return out;
    }

    final deep = adjust(raw.deep, P.ground);
    final card = adjust(raw.card, P.surface);
    final onCard = card.computeLuminance() > 0.42
        ? const Color(0xFF0B0B0D)
        : const Color(0xFFFFFFFF);
    return CoverPalette(
      dominant: adjust(raw.dominant, P.surface),
      deep: deep,
      card: card,
      onCard: onCard,
    );
  }
}

class _PaletteTween extends Tween<CoverPalette> {
  _PaletteTween({super.end});

  @override
  CoverPalette lerp(double t) {
    final a = begin ?? end!, b = end!;
    return CoverPalette(
      dominant: Color.lerp(a.dominant, b.dominant, t)!,
      deep: Color.lerp(a.deep, b.deep, t)!,
      card: Color.lerp(a.card, b.card, t)!,
      // Text color doesn't animate; it switches halfway
      onCard: t < 0.5 ? a.onCard : b.onCard,
    );
  }
}
