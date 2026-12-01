// Bounded condition expression parser and evaluator for appearance templates.
//
// Grammar (no loops, functions, assignments, or recursion):
//   expr := or
//   or   := and ("||" and)*
//   and  := not ("&&" not)*
//   not  := "!" not | cmp
//   cmp  := atom (("==" | "!=" | "<" | "<=" | ">" | ">=") atom)?
//   atom := KEY | NUMBER | STRING | "true" | "false" | "(" expr ")"
//
// Evaluated in linear time over a fixed snapshot of allowlisted state keys.

/// Allowlisted state keys that expressions may reference.
const Set<String> allowedSkinKeys = {
  'player.playing',
  'player.hasQueue',
  'player.shuffle',
  'player.repeat',
  'player.liked',
  'player.hasLyrics',
  'player.lyricsLoading',
  'player.muted',
  'player.volume',
  'track.mv',
  'nowPlaying.open',
  'nowPlaying.tab',
  'nowPlaying.hasComments',
  'nowPlaying.hasSimilar',
  'nav.route',
  'nav.hasHome',
  'nav.hasDiscover',
  'nav.canBack',
  'nav.canForward',
  'rail.showLogo',
  'window.width',
  'window.height',
  'platform',
  'source.local',
  'theme.dark',
};

/// Hard resource caps on expression parsing to prevent pathological inputs.
const int maxExprLength = 256;
const int maxExprTokens = 64;
const int maxExprDepth = 16;

/// Immutable snapshot of allowlisted state passed into [SkinExpr.eval].
class SkinContext {
  const SkinContext({
    required this.playing,
    required this.hasQueue,
    required this.shuffle,
    required this.repeat,
    required this.liked,
    required this.hasLyrics,
    this.lyricsLoading = false,
    required this.muted,
    required this.volume,
    this.trackMv = false,
    required this.nowPlayingOpen,
    this.nowPlayingTab = 'lyrics',
    this.hasComments = false,
    this.hasSimilar = false,
    required this.navRoute,
    this.navHasHome = true,
    this.navHasDiscover = true,
    this.navCanBack = false,
    this.navCanForward = false,
    this.railShowLogo = true,
    required this.windowWidth,
    required this.windowHeight,
    required this.platform,
    required this.sourceLocal,
    required this.themeDark,
  });

  final bool playing;
  final bool hasQueue;
  final bool shuffle;
  final bool repeat;
  final bool liked;
  final bool hasLyrics;
  final bool lyricsLoading;
  final bool muted;
  final double volume;
  final bool trackMv;
  final bool nowPlayingOpen;
  final String nowPlayingTab;
  final bool hasComments;
  final bool hasSimilar;
  final String navRoute;
  final bool navHasHome;
  final bool navHasDiscover;
  final bool navCanBack;
  final bool navCanForward;
  final bool railShowLogo;
  final double windowWidth;
  final double windowHeight;
  final String platform;
  final bool sourceLocal;
  final bool themeDark;

  Object valueOf(String key) => switch (key) {
    'player.playing' => playing,
    'player.hasQueue' => hasQueue,
    'player.shuffle' => shuffle,
    'player.repeat' => repeat,
    'player.liked' => liked,
    'player.hasLyrics' => hasLyrics,
    'player.lyricsLoading' => lyricsLoading,
    'player.muted' => muted,
    'player.volume' => volume,
    'track.mv' => trackMv,
    'nowPlaying.open' => nowPlayingOpen,
    'nowPlaying.tab' => nowPlayingTab,
    'nowPlaying.hasComments' => hasComments,
    'nowPlaying.hasSimilar' => hasSimilar,
    'nav.route' => navRoute,
    'nav.hasHome' => navHasHome,
    'nav.hasDiscover' => navHasDiscover,
    'nav.canBack' => navCanBack,
    'nav.canForward' => navCanForward,
    'rail.showLogo' => railShowLogo,
    'window.width' => windowWidth,
    'window.height' => windowHeight,
    'platform' => platform,
    'source.local' => sourceLocal,
    'theme.dark' => themeDark,
    _ => false,
  };
}

/// A parsed, validated condition expression.
sealed class SkinExpr {
  const SkinExpr();

  /// Evaluates to a boolean against [ctx] with no side effects.
  bool eval(SkinContext ctx) => _truthy(_evalValue(ctx));

  Object _evalValue(SkinContext ctx);

  /// Parses [source] into a [SkinExpr], validating key allowlist and limits.
  /// Throws [FormatException] on syntax errors, unknown keys, or limit violations.
  static SkinExpr parse(String source) {
    final s = source.trim();
    if (s.isEmpty) {
      throw const FormatException('Empty expression');
    }
    if (s.length > maxExprLength) {
      throw FormatException('Expression exceeds $maxExprLength characters');
    }
    final tokens = _tokenize(s);
    if (tokens.length > maxExprTokens) {
      throw FormatException('Expression exceeds $maxExprTokens tokens');
    }
    final parser = _Parser(tokens);
    final expr = parser.parseOr(0);
    if (!parser.atEnd) {
      throw FormatException('Unexpected token "${parser.peek.text}"');
    }
    return expr;
  }

  static bool _truthy(Object v) => switch (v) {
    final bool b => b,
    final num n => n != 0,
    final String s => s.isNotEmpty,
    _ => false,
  };
}

class _LiteralExpr extends SkinExpr {
  const _LiteralExpr(this.value);
  final Object value;

  @override
  Object _evalValue(SkinContext ctx) => value;
}

class _KeyExpr extends SkinExpr {
  const _KeyExpr(this.key);
  final String key;

  @override
  Object _evalValue(SkinContext ctx) => ctx.valueOf(key);
}

class _NotExpr extends SkinExpr {
  const _NotExpr(this.inner);
  final SkinExpr inner;

  @override
  Object _evalValue(SkinContext ctx) => !inner.eval(ctx);
}

class _LogicExpr extends SkinExpr {
  const _LogicExpr(this.op, this.left, this.right);
  final String op; // '&&' or '||'
  final SkinExpr left, right;

  @override
  Object _evalValue(SkinContext ctx) => op == '&&'
      ? (left.eval(ctx) && right.eval(ctx))
      : (left.eval(ctx) || right.eval(ctx));
}

class _CmpExpr extends SkinExpr {
  const _CmpExpr(this.op, this.left, this.right);
  final String op;
  final SkinExpr left, right;

  @override
  Object _evalValue(SkinContext ctx) {
    final l = left._evalValue(ctx);
    final r = right._evalValue(ctx);
    if (op == '==') return _eq(l, r);
    if (op == '!=') return !_eq(l, r);
    if (l is num && r is num) {
      return switch (op) {
        '<' => l < r,
        '<=' => l <= r,
        '>' => l > r,
        '>=' => l >= r,
        _ => false,
      };
    }
    if (l is String && r is String) {
      final c = l.compareTo(r);
      return switch (op) {
        '<' => c < 0,
        '<=' => c <= 0,
        '>' => c > 0,
        '>=' => c >= 0,
        _ => false,
      };
    }
    return false;
  }

  static bool _eq(Object a, Object b) {
    if (a is num && b is num) return a.toDouble() == b.toDouble();
    return a == b;
  }
}

enum _TokKind { key, number, string, boolLit, op, lparen, rparen }

class _Tok {
  const _Tok(this.kind, this.text, [this.value]);
  final _TokKind kind;
  final String text;
  final Object? value;
}

List<_Tok> _tokenize(String s) {
  final out = <_Tok>[];
  var i = 0;
  while (i < s.length) {
    final c = s.codeUnitAt(i);
    // Whitespace
    if (c == 0x20 || c == 0x09 || c == 0x0A || c == 0x0D) {
      i++;
      continue;
    }
    if (c == 0x28) {
      out.add(const _Tok(_TokKind.lparen, '('));
      i++;
      continue;
    }
    if (c == 0x29) {
      out.add(const _Tok(_TokKind.rparen, ')'));
      i++;
      continue;
    }
    // Two-character operators
    if (i + 1 < s.length) {
      final two = s.substring(i, i + 2);
      if (const {'&&', '||', '==', '!=', '<=', '>='}.contains(two)) {
        out.add(_Tok(_TokKind.op, two));
        i += 2;
        continue;
      }
    }
    // Single-character operators
    if (c == 0x21 || c == 0x3C || c == 0x3E) {
      out.add(_Tok(_TokKind.op, s[i]));
      i++;
      continue;
    }
    // String literal ('...' or "...")
    if (c == 0x27 || c == 0x22) {
      final quote = c;
      i++;
      final buf = StringBuffer();
      var closed = false;
      while (i < s.length) {
        final ch = s.codeUnitAt(i);
        if (ch == 0x5C && i + 1 < s.length) {
          i++;
          final esc = s[i];
          buf.write(switch (esc) {
            'n' => '\n',
            't' => '\t',
            _ => esc,
          });
          i++;
          continue;
        }
        if (ch == quote) {
          closed = true;
          i++;
          break;
        }
        buf.writeCharCode(ch);
        i++;
      }
      if (!closed) throw const FormatException('Unterminated string literal');
      final str = buf.toString();
      out.add(_Tok(_TokKind.string, str, str));
      continue;
    }
    // Number literal (optional leading '-')
    if ((c >= 0x30 && c <= 0x39) ||
        (c == 0x2D &&
            i + 1 < s.length &&
            s.codeUnitAt(i + 1) >= 0x30 &&
            s.codeUnitAt(i + 1) <= 0x39)) {
      final start = i;
      if (c == 0x2D) i++;
      var sawDot = false;
      while (i < s.length) {
        final ch = s.codeUnitAt(i);
        if (ch >= 0x30 && ch <= 0x39) {
          i++;
        } else if (ch == 0x2E && !sawDot) {
          sawDot = true;
          i++;
        } else {
          break;
        }
      }
      final raw = s.substring(start, i);
      final parsed = double.tryParse(raw);
      if (parsed == null) throw FormatException('Invalid number "$raw"');
      out.add(_Tok(_TokKind.number, raw, parsed));
      continue;
    }
    // Identifier / dotted key / boolean literal
    if ((c >= 0x41 && c <= 0x5A) || (c >= 0x61 && c <= 0x7A) || c == 0x5F) {
      final start = i;
      while (i < s.length) {
        final ch = s.codeUnitAt(i);
        if ((ch >= 0x41 && ch <= 0x5A) ||
            (ch >= 0x61 && ch <= 0x7A) ||
            (ch >= 0x30 && ch <= 0x39) ||
            ch == 0x5F ||
            ch == 0x2E) {
          i++;
        } else {
          break;
        }
      }
      final raw = s.substring(start, i);
      if (raw == 'true') {
        out.add(const _Tok(_TokKind.boolLit, 'true', true));
      } else if (raw == 'false') {
        out.add(const _Tok(_TokKind.boolLit, 'false', false));
      } else {
        if (!allowedSkinKeys.contains(raw)) {
          throw FormatException('Unknown state key "$raw"');
        }
        out.add(_Tok(_TokKind.key, raw));
      }
      continue;
    }
    throw FormatException('Unexpected character "${s[i]}"');
  }
  return out;
}

class _Parser {
  _Parser(this.tokens);
  final List<_Tok> tokens;
  int _pos = 0;

  bool get atEnd => _pos >= tokens.length;
  _Tok get peek => tokens[_pos];

  _Tok _take() => tokens[_pos++];

  bool _matchOp(String op) {
    if (!atEnd && peek.kind == _TokKind.op && peek.text == op) {
      _pos++;
      return true;
    }
    return false;
  }

  SkinExpr parseOr(int depth) {
    if (depth > maxExprDepth) {
      throw const FormatException('Expression nesting exceeds limit');
    }
    var left = parseAnd(depth);
    while (_matchOp('||')) {
      left = _LogicExpr('||', left, parseAnd(depth));
    }
    return left;
  }

  SkinExpr parseAnd(int depth) {
    var left = parseNot(depth);
    while (_matchOp('&&')) {
      left = _LogicExpr('&&', left, parseNot(depth));
    }
    return left;
  }

  SkinExpr parseNot(int depth) {
    if (depth > maxExprDepth) {
      throw const FormatException('Expression nesting exceeds limit');
    }
    if (_matchOp('!')) {
      return _NotExpr(parseNot(depth + 1));
    }
    return parseCmp(depth);
  }

  SkinExpr parseCmp(int depth) {
    final left = parseAtom(depth);
    if (!atEnd &&
        peek.kind == _TokKind.op &&
        const {'==', '!=', '<', '<=', '>', '>='}.contains(peek.text)) {
      final op = _take().text;
      final right = parseAtom(depth);
      return _CmpExpr(op, left, right);
    }
    return left;
  }

  SkinExpr parseAtom(int depth) {
    if (atEnd) throw const FormatException('Unexpected end of expression');
    final t = _take();
    switch (t.kind) {
      case _TokKind.key:
        return _KeyExpr(t.text);
      case _TokKind.number:
      case _TokKind.string:
      case _TokKind.boolLit:
        return _LiteralExpr(t.value!);
      case _TokKind.lparen:
        final inner = parseOr(depth + 1);
        if (atEnd || peek.kind != _TokKind.rparen) {
          throw const FormatException('Missing closing ")"');
        }
        _take();
        return inner;
      case _TokKind.op:
      case _TokKind.rparen:
        throw FormatException('Unexpected token "${t.text}"');
    }
  }
}
