import 'platform/io.dart';

import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import 'appearance/components.dart';
import 'appearance/loader.dart';
import 'appearance/spec.dart';
import 'appearance/template.dart';
import 'l10n/l10n.dart';

export 'appearance/components.dart';
export 'appearance/spec.dart'
    show
        AppearanceTokens,
        CjkWeightMode,
        CornerStyle,
        CoverTintTokens,
        MotionTokens,
        PageTransitionStyle,
        Palette,
        ShapeTokens,
        TypeTokens;

/// Resolved visual state currently applied to the app.
/// When [trusted] is true (Settings or a security dialog is open), this is always built-in.
@immutable
class ActiveLook {
  const ActiveLook({
    required this.tokens,
    required this.accent,
    required this.swatches,
    this.darkPalette = Palette.darkPalette,
    this.components = ComponentsConfig.defaults,
    this.appearance,
    this.trusted = false,
  });

  final AppearanceTokens tokens;
  final Color accent;
  final List<Color> swatches;
  final Palette darkPalette;
  final ComponentsConfig components;
  final ActiveAppearance? appearance;
  final bool trusted;

  Map<String, String> get fontFamilies =>
      trusted ? const {} : (appearance?.fontFamilies ?? const {});
  Map<String, File> get iconFiles =>
      trusted ? const {} : (appearance?.iconFiles ?? const {});
  bool get iconTint => trusted ? true : (appearance?.iconTint ?? true);
  Map<String, File> get imageFiles =>
      trusted ? const {} : (appearance?.imageFiles ?? const {});
  Map<String, SurfaceTemplate> get surfaces =>
      trusted ? const {} : (appearance?.surfaces ?? const {});

  static ActiveLook builtIn({
    bool dark = true,
    int swatch = 0,
    bool trusted = false,
  }) {
    final sw = dark ? swatchesDark : swatchesLight;
    final idx = swatch.clamp(0, sw.length - 1);
    return ActiveLook(
      tokens: dark
          ? AppearanceTokens.builtInDark
          : AppearanceTokens.builtInLight,
      accent: sw[idx],
      swatches: sw,
      darkPalette: Palette.darkPalette,
      components: ComponentsConfig.defaults,
      trusted: trusted,
    );
  }

  static ActiveLook lerp(ActiveLook a, ActiveLook b, double t) {
    if (t <= 0) return a;
    if (t >= 1) return b;
    final pal = Palette.lerp(a.tokens.palette, b.tokens.palette, t);
    final hr = Color.lerp(a.tokens.heart, b.tokens.heart, t) ?? b.tokens.heart;
    final ac = Color.lerp(a.accent, b.accent, t) ?? b.accent;
    final dp = Palette.lerp(a.darkPalette, b.darkPalette, t);
    return ActiveLook(
      tokens: AppearanceTokens(
        palette: pal,
        accent: ac,
        heart: hr,
        swatches: b.tokens.swatches,
        cover: b.tokens.cover,
        type: b.tokens.type,
        shape: b.tokens.shape,
        motion: b.tokens.motion,
      ),
      accent: ac,
      swatches: b.swatches,
      darkPalette: dp,
      components: b.components,
      appearance: b.appearance,
      trusted: b.trusted,
    );
  }
}

/// Active look applied globally. The whole tree rebuilds when [setActiveLook] runs.
ActiveLook activeLook = ActiveLook.builtIn();

/// The global current palette. The whole tree rebuilds when the theme changes.
Palette P = Palette.darkPalette;

/// Active dark palette for overlays that always sit on a dark background (e.g. Coverflow).
Palette darkP = Palette.darkPalette;

/// Theme accent color (changeable in Settings or supplied by the active appearance).
Color accent = const Color(0xFFD6B0FA);

/// Active component options (Phase 2).
ComponentsConfig get C => activeLook.components;

/// Applies [look] to all global visual tokens.
void setActiveLook(ActiveLook look) {
  activeLook = look;
  P = look.tokens.palette;
  darkP = look.darkPalette;
  accent = look.accent;
  heart = look.tokens.heart;
}

const swatchesDark = [
  Color(0xFFD6B0FA),
  Color(0xFF8EC5FF),
  Color(0xFF8FE3C0),
  Color(0xFFF6C453),
  Color(0xFFFF9EB5),
  Color(0xFFFF9A5C),
];
const swatchesLight = [
  Color(0xFF7C4FD6),
  Color(0xFF2F7DE1),
  Color(0xFF1F9E6E),
  Color(0xFFC88A0A),
  Color(0xFFD6406A),
  Color(0xFFD9601E),
];
const swatchKeys = ['lilac', 'sky', 'mint', 'sun', 'rose', 'flame'];

List<String> swatchNamesOf(AppLocalizations l) => [
  l.swatchLilac,
  l.swatchSky,
  l.swatchMint,
  l.swatchSun,
  l.swatchRose,
  l.swatchFlame,
];

Color heart = const Color(0xFFFF5C7A);
const wine = Color(0xFF7B1D2E); // Moon River cover color
const white = Color(0xFFFFFFFF);
const black = Color(0xFF000000);
const darkInk = Color(0xFF0B0B0D);

/// A translucent version of a solid color: over the page background P.ground it looks exactly like [solid];
/// over a cover-color background the color underneath shows through instead of an abrupt gray block.
/// Uses the smallest achievable opacity, with the color solved back from the background.
Color glass(Color solid) {
  final g = P.ground;
  final gs = [g.r, g.g, g.b], ts = [solid.r, solid.g, solid.b];
  // Dark theme layers toward lighter
  final up = ts[0] + ts[1] + ts[2] >= gs[0] + gs[1] + gs[2];
  var a = 0.0;
  for (var i = 0; i < 3; i++) {
    final room = up ? 1 - gs[i] : gs[i];
    final need = (ts[i] - gs[i]).abs();
    if (room > 0 && need / room > a) a = need / room;
  }
  if (a == 0) return solid.withValues(alpha: 0);
  double ch(int i) => (gs[i] + (ts[i] - gs[i]) / a).clamp(0.0, 1.0);
  return Color.from(alpha: a, red: ch(0), green: ch(1), blue: ch(2));
}

Color wa(double a) => Color.fromRGBO(255, 255, 255, a);
Color ba(double a) => Color.fromRGBO(0, 0, 0, a);

double scaledRadius(double radius) {
  final sh = activeLook.tokens.shape;
  if (sh.corner == CornerStyle.sharp) return 0;
  return (radius * sh.radiusScale).clamp(0.0, 512.0);
}

/// Corner-aware shape decoration used across the app; honors active appearance `corner`,
/// `radiusScale`, and optional hairline `borderWidth` on surfaces.
ShapeDecoration squircle(
  double radius, {
  Color? color,
  Gradient? gradient,
  DecorationImage? image,
  BorderSide? side,
  List<BoxShadow>? shadows,
}) {
  final sh = activeLook.tokens.shape;
  final r = scaledRadius(radius);
  final effectiveSide =
      side ??
      (sh.borderWidth > 0 && (color == P.surface || color == P.floating)
          ? BorderSide(color: P.line, width: sh.borderWidth)
          : BorderSide.none);
  final OutlinedBorder shape = switch (sh.corner) {
    CornerStyle.sharp => RoundedRectangleBorder(
      borderRadius: BorderRadius.zero,
      side: effectiveSide,
    ),
    CornerStyle.rounded => RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(r),
      side: effectiveSide,
    ),
    CornerStyle.squircle => RoundedSuperellipseBorder(
      borderRadius: BorderRadius.circular(r),
      side: effectiveSide,
    ),
  };
  final effectiveColor = (color == null || color.a == 0) ? null : color;
  return ShapeDecoration(
    color: effectiveColor,
    gradient: gradient,
    image: image,
    shadows: shadows,
    shape: shape,
  );
}

/// Vertical gap between adjacent interactive rows (track lists, pickers, etc.)
/// so rounded hover and active pills never stick together.
const double kRowGap = 4.0;

/// Vertical gap between adjacent items in popup and context menus.
const double kMenuRowGap = 3.0;

/// Horizontal gap between adjacent segments in segmented controls and pill groups.
const double kSegmentGap = 4.0;

/// Effective height of a track row from the active appearance's `components.trackRow`
/// and `components.density`, clamped to `[min, max]`.
double trackRowHeight({double min = 40.0, double max = 84.0}) =>
    (C.trackRow.height * C.densityScale).clamp(min, max);

/// Full vertical slot extent of a track row including [kRowGap], for `ListView.itemExtent`
/// and fixed-height containers so rows never overflow or collide with their slot.
double trackRowExtent({double min = 40.0, double max = 84.0}) =>
    trackRowHeight(min: min, max: max) + kRowGap;

/// Corner-aware clipper replacing raw [ClipRSuperellipse] calls so skins control corner style.
Widget clipShape(
  double radius, {
  required Widget child,
  bool circular = false,
}) {
  if (circular) {
    return ClipOval(child: child);
  }
  final sh = activeLook.tokens.shape;
  final r = scaledRadius(radius);
  if (r <= 0 || sh.corner == CornerStyle.sharp) {
    return ClipRect(child: child);
  }
  if (sh.corner == CornerStyle.rounded) {
    return ClipRRect(borderRadius: BorderRadius.circular(r), child: child);
  }
  return ClipRSuperellipse(
    borderRadius: BorderRadius.circular(r),
    child: child,
  );
}

/// Fonts: Archivo's three widths split into three families, overridable by active appearance.
enum F { body, semi, wide }

const _defaultFamilies = {
  F.body: 'Archivo',
  F.semi: 'ArchivoSemi',
  F.wide: 'ArchivoWide',
};

String fontFamilyOf(F f) {
  final key = switch (f) {
    F.body => 'body',
    F.semi => 'semi',
    F.wide => 'wide',
  };
  return activeLook.fontFamilies[key] ?? _defaultFamilies[f]!;
}

const _fallback = [
  'PingFang SC',
  'PingFang TC',
  'Hiragino Sans GB',
  'Hiragino Sans',
  'Apple SD Gothic Neo',
  'Heiti SC',
  'Microsoft YaHei',
  'Noto Sans CJK SC',
];

FontWeight _adjustWeight(FontWeight w, int delta) {
  if (delta == 0) return w;
  final v = (w.value + delta).clamp(100, 900);
  const table = [
    FontWeight.w100,
    FontWeight.w200,
    FontWeight.w300,
    FontWeight.w400,
    FontWeight.w500,
    FontWeight.w600,
    FontWeight.w700,
    FontWeight.w800,
    FontWeight.w900,
  ];
  return table[((v - 100) / 100).round().clamp(0, 8)];
}

TextStyle ts(
  double size, {
  FontWeight w = FontWeight.w600,
  Color? c,
  F f = F.body,
  double? h,
  bool tnum = false,
  double? ls,
}) {
  final ty = activeLook.tokens.type;
  final effSize = size * ty.sizeScale;
  final effW = _adjustWeight(w, ty.weightDelta);
  final effLs = ls == null
      ? (ty.letterSpacing == 0 ? null : ty.letterSpacing)
      : ls + ty.letterSpacing;
  return TextStyle(
    fontFamily: fontFamilyOf(f),
    fontFamilyFallback: _fallback,
    fontSize: effSize,
    fontWeight: effW,
    color: c ?? P.ink,
    height: h,
    letterSpacing: effLs,
    fontFeatures: tnum ? const [FontFeature.tabularFigures()] : null,
    decoration: TextDecoration.none,
  );
}

/// Single-line ellipsized text.
Widget tx(
  String s,
  double size, {
  FontWeight w = FontWeight.w600,
  Color? c,
  F f = F.body,
  bool tnum = false,
  int? lines = 1,
  double? h,
  TextAlign? align,
  Key? key,
}) {
  return CjkText(
    s,
    key: key,
    maxLines: lines,
    overflow: lines == null ? null : TextOverflow.ellipsis,
    softWrap: lines != 1,
    textAlign: align,
    style: ts(size, w: w, c: c, f: f, tnum: tnum, h: h),
  );
}

/// Weight for CJK glyphs drawn at [size] when the surrounding text asks for [w].
///
/// macOS falls back to PingFang for CJK, whose heaviest face is Semibold (600).
/// Asking for w800/w900 makes Flutter fake-bold that face, and at 13–16pt even
/// real Semibold fills in the gaps of dense characters (粤, 霄). So on macOS
/// CJK runs are capped at Semibold, and small text drops one step.
FontWeight cjkWeight(FontWeight w, double size) {
  if (activeLook.tokens.type.cjkWeight == CjkWeightMode.off) return w;
  if (defaultTargetPlatform != TargetPlatform.macOS) return w;
  if (size <= 16) {
    if (w.value >= 600) return FontWeight.w500;
    if (w.value == 500) return FontWeight.w400;
    return w;
  }
  return w.value > 600 ? FontWeight.w600 : w;
}

bool _isCjk(int r) =>
    (r >= 0x2E80 &&
        r <= 0x9FFF) || // radicals, CJK punctuation, kana, ideographs
    (r >= 0xF900 && r <= 0xFAFF) || // compatibility ideographs
    (r >= 0xFE30 && r <= 0xFE4F) || // compatibility forms
    (r >= 0xFF00 && r <= 0xFFEF) || // fullwidth forms
    (r >= 0x20000 && r <= 0x3FFFF); // extension ideographs

/// Rebuilds [span] so CJK runs carry [cjkWeight] of the weight they inherit.
/// [inherited] is the style the span is laid out under (DefaultTextStyle merged
/// with the widget's style). Returns [span] itself when nothing changes.
InlineSpan cjkify(InlineSpan span, TextStyle inherited) {
  if (span is! TextSpan) return span;
  final eff = inherited.merge(span.style);
  final w = eff.fontWeight ?? FontWeight.w400;
  final cw = cjkWeight(w, eff.fontSize ?? 14);
  final kids = span.children;
  final newKids = kids?.map((k) => cjkify(k, eff)).toList();
  final kidsChanged =
      newKids != null &&
      Iterable.generate(kids!.length)
          .any((i) => !identical(kids[i], newKids[i]));
  final text = span.text;
  final runs = <InlineSpan>[];
  if (text != null && cw != w && text.runes.any(_isCjk)) {
    final buf = StringBuffer();
    bool? cur;
    void flush() {
      if (buf.isEmpty) return;
      runs.add(
        TextSpan(
          text: buf.toString(),
          style: cur! ? TextStyle(fontWeight: cw) : null,
          recognizer: span.recognizer,
          mouseCursor: span.mouseCursor,
          onEnter: span.onEnter,
          onExit: span.onExit,
        ),
      );
      buf.clear();
    }

    for (final r in text.runes) {
      final c = _isCjk(r);
      if (cur != null && c != cur) flush();
      cur = c;
      buf.writeCharCode(r);
    }
    flush();
  }
  if (runs.isEmpty && !kidsChanged) return span;
  return TextSpan(
    style: span.style,
    text: runs.isEmpty ? text : null,
    children: [...runs, ...?(newKids ?? kids)],
    recognizer: span.recognizer,
    mouseCursor: span.mouseCursor,
    onEnter: span.onEnter,
    onExit: span.onExit,
    semanticsLabel: span.semanticsLabel,
    locale: span.locale,
    spellOut: span.spellOut,
  );
}

/// [text] in [style] as a span with CJK weights applied, for TextPainter measuring.
InlineSpan cjkSpan(String text, TextStyle style) =>
    cjkify(TextSpan(text: text, style: style), const TextStyle());

/// [Text] that draws CJK runs at [cjkWeight]. Use it instead of Text for UI copy.
class CjkText extends StatelessWidget {
  const CjkText(
    String this.data, {
    super.key,
    this.style,
    this.textAlign,
    this.maxLines,
    this.overflow,
    this.softWrap,
    this.strutStyle,
  }) : span = null;

  const CjkText.rich(
    InlineSpan this.span, {
    super.key,
    this.style,
    this.textAlign,
    this.maxLines,
    this.overflow,
    this.softWrap,
    this.strutStyle,
  }) : data = null;

  final String? data;
  final InlineSpan? span;
  final TextStyle? style;
  final TextAlign? textAlign;
  final int? maxLines;
  final TextOverflow? overflow;
  final bool? softWrap;
  final StrutStyle? strutStyle;

  @override
  Widget build(BuildContext context) {
    final eff = DefaultTextStyle.of(context).style.merge(style);
    return Text.rich(
      cjkify(span ?? TextSpan(text: data), eff),
      style: style,
      textAlign: textAlign,
      maxLines: maxLines,
      overflow: overflow,
      softWrap: softWrap,
      strutStyle: strutStyle,
    );
  }
}

/// Draws a single continuous underline across `[start, end)` of a descendant
/// [RenderParagraph], avoiding stepped/broken underlines when mixed CJK and Latin
/// font runs have different underline metrics.
class UniformUnderline extends SingleChildRenderObjectWidget {
  const UniformUnderline({
    super.key,
    required this.start,
    required this.end,
    required this.color,
    required this.fontSize,
    required super.child,
  });

  final int? start;
  final int? end;
  final Color color;
  final double fontSize;

  @override
  RenderProxyBox createRenderObject(BuildContext context) =>
      _RenderUniformUnderline(
        start: start,
        end: end,
        color: color,
        fontSize: fontSize,
      );

  @override
  void updateRenderObject(
    BuildContext context,
    covariant RenderProxyBox renderObject,
  ) {
    (renderObject as _RenderUniformUnderline)
      ..start = start
      ..end = end
      ..color = color
      ..fontSize = fontSize;
  }
}

class _RenderUniformUnderline extends RenderProxyBox {
  _RenderUniformUnderline({
    required this._start,
    required this._end,
    required this._color,
    required this._fontSize,
  });

  int? _start;
  set start(int? v) {
    if (_start == v) return;
    _start = v;
    markNeedsPaint();
  }

  int? _end;
  set end(int? v) {
    if (_end == v) return;
    _end = v;
    markNeedsPaint();
  }

  Color _color;
  set color(Color v) {
    if (_color == v) return;
    _color = v;
    markNeedsPaint();
  }

  double _fontSize;
  set fontSize(double v) {
    if (_fontSize == v) return;
    _fontSize = v;
    markNeedsPaint();
  }

  RenderParagraph? _findParagraph(RenderObject? node) {
    if (node == null) return null;
    if (node is RenderParagraph) return node;
    RenderParagraph? found;
    node.visitChildren((c) {
      found ??= _findParagraph(c);
    });
    return found;
  }

  @override
  void paint(PaintingContext context, Offset offset) {
    super.paint(context, offset);
    final s = _start;
    final e = _end;
    if (s == null || e == null || s >= e) return;

    final paragraph = _findParagraph(child);
    if (paragraph == null) return;

    final boxes = paragraph.getBoxesForSelection(
      TextSelection(baseOffset: s, extentOffset: e),
    );
    if (boxes.isEmpty) return;

    // Group boxes by visual line (mixed CJK/Latin runs on the same line overlap vertically).
    final lines = <({double left, double right, double top, double bottom})>[];
    for (final b in boxes) {
      if (b.right <= b.left) continue;
      final idx = lines.indexWhere(
        (ln) => b.top < ln.bottom && b.bottom > ln.top,
      );
      if (idx < 0) {
        lines.add((left: b.left, right: b.right, top: b.top, bottom: b.bottom));
      } else {
        final ln = lines[idx];
        lines[idx] = (
          left: math.min(ln.left, b.left),
          right: math.max(ln.right, b.right),
          top: math.min(ln.top, b.top),
          bottom: math.max(ln.bottom, b.bottom),
        );
      }
    }

    final thickness = (_fontSize * 0.065).clamp(1.0, 2.5);
    final paint = Paint()
      ..color = _color
      ..strokeWidth = thickness
      ..style = PaintingStyle.stroke;

    for (final ln in lines) {
      final y = offset.dy + ln.bottom - thickness * 0.5;
      context.canvas.drawLine(
        Offset(offset.dx + ln.left, y),
        Offset(offset.dx + ln.right, y),
        paint,
      );
    }
  }
}

const w500 = FontWeight.w500;
const w600 = FontWeight.w600;
const w700 = FontWeight.w700;
const w800 = FontWeight.w800;
const w900 = FontWeight.w900;

/// Scales a duration by the active appearance's motion `durationScale`.
Duration scaleDuration(Duration d) {
  final s = activeLook.tokens.motion.durationScale;
  if (s <= 0) return Duration.zero;
  if (s == 1.0) return d;
  return Duration(microseconds: (d.inMicroseconds * s).round());
}

/// Common animation durations and curves (respecting active appearance motion tokens).
Duration get fast => scaleDuration(const Duration(milliseconds: 120));
Duration get medium => scaleDuration(const Duration(milliseconds: 200));

/// A spring curve with a little bounce (approximating the spring in the Sketch prototype).
class SpringCurve extends Curve {
  const SpringCurve({this.bounce = 0.15});
  final double bounce;

  @override
  double transformInternal(double t) {
    // Damped oscillation: the larger the bounce, the more overshoot.
    final zeta = 1 - bounce.clamp(0.0, 0.9);
    const omega = 12.0;
    if (zeta >= 1) {
      return 1 - (1 + omega * t) * math.exp(-omega * t);
    }
    final wd = omega * math.sqrt(1 - zeta * zeta);
    return 1 -
        math.exp(-zeta * omega * t) *
            (math.cos(wd * t) + (zeta * omega / wd) * math.sin(wd * t));
  }
}

Curve get bouncy {
  final b = activeLook.tokens.motion.bounce;
  return b <= 0.001 ? Curves.easeOutCubic : SpringCurve(bounce: b);
}

const snappy = Curves.easeOutCubic;
const smooth = Curves.easeOutQuart;
