import 'dart:math' as math;

import 'package:pinyin/pinyin.dart';

/// Maximum Han phrase length checked against [PinyinHelper.phraseMap] for
/// polyphone disambiguation (e.g. 重庆 -> chong qing, 音乐 -> yin yue).
const _maxPhraseLen = 4;

final _whitespace = RegExp(r'\s+');
final Map<int, String> _charPinyinCache = {};
final Map<String, String> _phrasePinyinCache = {};

/// Precomputed sort key for A–Z title/name sorting with Chinese Pinyin support.
///
/// English text is compared case-insensitively, Chinese characters (Simplified
/// and Traditional) are converted to tone-less Pinyin syllables so they
/// interleave naturally with Latin A–Z order, and ties break deterministically
/// on the trimmed and raw original strings.
final class PinyinSortKey implements Comparable<PinyinSortKey> {
  const PinyinSortKey._({
    required this.primary,
    required this.trimmed,
    required this.raw,
  });

  /// Builds a [PinyinSortKey] for [text].
  factory PinyinSortKey.of(String text) {
    final trimmed = text.trim();
    if (trimmed.isEmpty) {
      return PinyinSortKey._(primary: '', trimmed: '', raw: text);
    }
    return PinyinSortKey._(
      primary: _buildPrimary(trimmed),
      trimmed: trimmed,
      raw: text,
    );
  }

  /// Normalized lowercase primary key with Han characters converted to Pinyin.
  final String primary;

  /// Leading/trailing whitespace-trimmed original text used as first tie-breaker.
  final String trimmed;

  /// Raw original text used as final deterministic tie-breaker.
  final String raw;

  @override
  int compareTo(PinyinSortKey other) {
    final c = primary.compareTo(other.primary);
    if (c != 0) return c;
    final t = trimmed.compareTo(other.trimmed);
    if (t != 0) return t;
    return raw.compareTo(other.raw);
  }
}

/// Returns the normalized Pinyin A–Z primary sort key for [text].
String pinyinSortKey(String text) => PinyinSortKey.of(text).primary;

/// Compares two names/titles in A–Z order with Chinese sorted by Pinyin.
int compareByPinyin(String a, String b) =>
    PinyinSortKey.of(a).compareTo(PinyinSortKey.of(b));

/// Returns the A–Z section initial for [text] (using Pinyin for Chinese), or
/// `'#'` if the leading character does not map to an ASCII letter A–Z.
String sortInitial(String text) {
  final key = pinyinSortKey(text);
  if (key.isEmpty) return '#';
  final code = key.codeUnitAt(0);
  if (code >= 0x61 && code <= 0x7A) {
    return String.fromCharCode(code - 0x20);
  }
  return '#';
}

/// Sorts [list] in-place by [keyOf] using Pinyin A–Z ordering.
///
/// Uses a Schwartzian transform so each item's Pinyin sort key is computed
/// once rather than on every comparator call, and preserves relative input
/// order when keys (and optional [tieBreaker]) are equal. [descending] reverses
/// the key comparison without reversing those equal-key ties.
void sortByPinyin<T>(
  List<T> list,
  String Function(T item) keyOf, {
  int Function(T a, T b)? tieBreaker,
  bool descending = false,
}) {
  if (list.length < 2) return;
  final keyed = [
    for (var i = 0; i < list.length; i++)
      (item: list[i], key: PinyinSortKey.of(keyOf(list[i])), index: i),
  ];
  keyed.sort((a, b) {
    final c = a.key.compareTo(b.key);
    if (c != 0) return descending ? -c : c;
    if (tieBreaker != null) {
      final t = tieBreaker(a.item, b.item);
      if (t != 0) return t;
    }
    return a.index.compareTo(b.index);
  });
  for (var i = 0; i < keyed.length; i++) {
    list[i] = keyed[i].item;
  }
}

/// Returns a new list containing [items] sorted by [keyOf] in Pinyin A–Z order,
/// or Z–A order when [descending] is true.
List<T> sortedByPinyin<T>(
  Iterable<T> items,
  String Function(T item) keyOf, {
  int Function(T a, T b)? tieBreaker,
  bool descending = false,
}) {
  final list = List<T>.of(items);
  sortByPinyin(list, keyOf, tieBreaker: tieBreaker, descending: descending);
  return list;
}

bool _isAscii(String s) {
  for (var i = 0; i < s.length; i++) {
    if (s.codeUnitAt(i) >= 0x80) return false;
  }
  return true;
}

bool _isWhitespaceRune(int rune) =>
    rune == 0x20 ||
    rune == 0x09 ||
    rune == 0x0A ||
    rune == 0x0D ||
    rune == 0x0B ||
    rune == 0x0C ||
    rune == 0x00A0 ||
    rune == 0x3000;

String _charPinyin(int rune) {
  final cached = _charPinyinCache[rune];
  if (cached != null) return cached;
  final ch = String.fromCharCode(rune);
  var raw = PinyinHelper.pinyinMap[ch];
  if (raw == null || raw.isEmpty) {
    final simp = ChineseHelper.convertCharToSimplifiedChinese(ch);
    if (simp != ch) {
      raw = PinyinHelper.pinyinMap[simp];
    }
  }
  if (raw == null || raw.isEmpty) {
    return _charPinyinCache[rune] = ch;
  }
  final formatted = PinyinHelper.convertWithoutTone(raw);
  return _charPinyinCache[rune] = formatted.isNotEmpty ? formatted.first : ch;
}

String? _phrasePinyin(String simplifiedPhrase) {
  final cached = _phrasePinyinCache[simplifiedPhrase];
  if (cached != null) return cached;
  final raw = PinyinHelper.phraseMap[simplifiedPhrase];
  if (raw == null || raw.isEmpty) return null;
  final parts = raw.split(PinyinHelper.pinyinSeparator);
  final out = StringBuffer();
  for (var i = 0; i < parts.length; i++) {
    if (i > 0) out.write(' ');
    final formatted = PinyinHelper.convertWithoutTone(parts[i]);
    out.write(formatted.isNotEmpty ? formatted.first : parts[i]);
  }
  return _phrasePinyinCache[simplifiedPhrase] = out.toString();
}

String _buildPrimary(String trimmed) {
  if (_isAscii(trimmed)) {
    return trimmed.toLowerCase().replaceAll(_whitespace, ' ');
  }

  final runes = trimmed.runes.toList(growable: false);
  final n = runes.length;
  final isHan = List<bool>.filled(n, false);
  var hasHan = false;
  for (var i = 0; i < n; i++) {
    if (ChineseHelper.isChineseCode(runes[i])) {
      isHan[i] = true;
      hasHan = true;
    }
  }
  if (!hasHan) {
    return trimmed.toLowerCase().replaceAll(_whitespace, ' ');
  }

  // Pre-compute simplified characters once for O(1) phrase slicing.
  final simpChars = List<String?>.filled(n, null);
  for (var i = 0; i < n; i++) {
    if (isHan[i]) {
      final ch = String.fromCharCode(runes[i]);
      simpChars[i] = ChineseHelper.convertCharToSimplifiedChinese(ch);
    }
  }

  final sb = StringBuffer();
  var prevWasHan = false;
  var pendingSpace = false;

  var i = 0;
  while (i < n) {
    final rune = runes[i];
    if (_isWhitespaceRune(rune)) {
      pendingSpace = true;
      i++;
      continue;
    }

    if (isHan[i]) {
      if (sb.isNotEmpty) sb.write(' ');
      pendingSpace = false;

      // Find contiguous Han run length capped at _maxPhraseLen.
      var run = 1;
      final maxEnd = math.min(n, i + _maxPhraseLen);
      while (i + run < maxEnd && isHan[i + run]) {
        run++;
      }

      String? matched;
      var matchedLen = 1;
      if (run >= 2) {
        for (var len = run; len >= 2; len--) {
          final buf = StringBuffer();
          for (var j = 0; j < len; j++) {
            buf.write(simpChars[i + j]);
          }
          final hit = _phrasePinyin(buf.toString());
          if (hit != null) {
            matched = hit;
            matchedLen = len;
            break;
          }
        }
      }

      if (matched != null) {
        sb.write(matched);
        i += matchedLen;
      } else {
        sb.write(_charPinyin(rune));
        i++;
      }
      prevWasHan = true;
    } else {
      if (sb.isNotEmpty && (pendingSpace || prevWasHan)) {
        sb.write(' ');
      }
      pendingSpace = false;
      sb.write(String.fromCharCode(rune).toLowerCase());
      prevWasHan = false;
      i++;
    }
  }

  return sb.toString();
}
