// Phase 3: Declarative surface templates, AST, and structural validation.
//
// Supported surfaces:
//   shell, rail, playerBar, nowPlaying, trackRow, albumCard, playlistCard,
//   artistBubble, pageHeader, toast.
//
// Security & layout guarantees enforced at load time:
// - Strict allowlist of node types (layout primitives, bound controls, built-in slots)
// - Strict allowlist of onTap actions (no plugin/permission/network/URL/file/clipboard actions)
// - No text input primitive (prevents phishing forms)
// - Bounded node count (<= 2000), nesting depth (<= 32), gradient stops (<= 8), blur (<= 40)
// - Static text length <= 200 chars
// - Structural invariants: `shell` must contain exactly 1 `slot.page` and >= 1 `nav.settings`;
//   `flex` only valid directly inside `row`/`column`; `scroll` cannot contain `scroll` or `slot.page`.

import 'package:flutter/widgets.dart';

import 'expr.dart';

const int maxTemplateNodes = 2000;
const int maxTemplateDepth = 32;
const int maxGradientStops = 8;
const double maxTemplateBlur = 40;
const int maxBlurNodesPerSurface = 4;
const int maxStaticTextLength = 200;
const int maxTooltipLength = 120;

const Set<String> _repeatingItemSurfaces = {
  'trackRow',
  'albumCard',
  'playlistCard',
  'artistBubble',
};

const Set<String> _windowActionSurfaces = {'shell', 'rail', 'pageHeader'};

/// Surfaces an Appearance plugin is allowed to replace with a template.
const Set<String> allowedSurfaces = {
  'shell',
  'rail',
  'playerBar',
  'nowPlaying',
  'trackRow',
  'albumCard',
  'playlistCard',
  'artistBubble',
  'pageHeader',
  'toast',
};

/// Allowlisted `onTap` actions. Keep in sync with `lib/appearance/bindings.dart`.
const Set<String> allowedSkinActions = {
  // Playback
  'player.togglePlay',
  'player.next',
  'player.prev',
  'player.toggleShuffle',
  'player.toggleRepeat',
  'player.toggleLike',
  'player.toggleMute',
  // Now Playing
  'nowPlaying.open',
  'nowPlaying.open(lyrics)',
  'nowPlaying.open(queue)',
  'nowPlaying.open(comments)',
  'nowPlaying.open(similar)',
  'nowPlaying.close',
  // Navigation
  'nav.go(home)',
  'nav.go(discover)',
  'nav.go(library)',
  'nav.go(library/albums)',
  'nav.go(library/songs)',
  'nav.go(library/playlists)',
  'nav.go(library/artists)',
  'nav.go(search)',
  'nav.go(coverflow)',
  'nav.go(profile)',
  'nav.go(settings)',
  'nav.back',
  'nav.forward',
  'nav.currentAlbum',
  'nav.currentArtist',
  // Source switcher
  'source.switcher',
  // Window chrome
  'window.minimize',
  'window.zoom',
  'window.close',
};

/// Bound semantic elements rendered by the app.
const Set<String> allowedBoundElements = {
  'track.cover',
  'track.title',
  'track.artists',
  'track.album',
  'track.source',
  'time.elapsed',
  'time.total',
  'lyric.current',
  'queue.name',
  'control.playPause',
  'control.prev',
  'control.next',
  'control.shuffle',
  'control.repeat',
  'control.like',
  'control.volume',
  'control.queue',
  'control.scrubber',
  'control.miniLyric',
  'nav.home',
  'nav.discover',
  'nav.library',
  'nav.search',
  'nav.settings',
  'nav.back',
  'nav.sourceAvatar',
  'window.buttons',
  'window.dragArea',
};

/// Built-in complex slots embeddable inside surface templates.
const Set<String> allowedSlots = {
  'slot.page',
  'slot.lyrics',
  'slot.queue',
  'slot.comments',
  'slot.similar',
  'slot.art',
};

/// Layout & display primitives.
const Set<String> allowedPrimitives = {
  'row',
  'column',
  'stack',
  'box',
  'spacer',
  'align',
  'scroll',
  'text',
  'image',
  'icon',
};

/// A color value in a template: either a `@token` reference or a literal `#hex` color.
@immutable
class SkinColorRef {
  const SkinColorRef.token(this.token) : literal = null;
  const SkinColorRef.literal(this.literal) : token = null;

  final String? token;
  final Color? literal;

  static SkinColorRef? parse(Object? raw) {
    if (raw == null) return null;
    if (raw is! String) throw FormatException('Invalid color value "$raw"');
    final s = raw.trim();
    if (s.startsWith('@')) {
      final tok = s.substring(1);
      if (!allowedColorTokens.contains(tok)) {
        throw FormatException('Unknown color token "$s"');
      }
      return SkinColorRef.token(tok);
    }
    final c = parseHexColor(s);
    if (c == null) throw FormatException('Invalid hex color "$s"');
    return SkinColorRef.literal(c);
  }
}

const Set<String> allowedColorTokens = {
  'ground',
  'surface',
  'raised',
  'hover',
  'line',
  'ink',
  'muted',
  'faint',
  'thumb',
  'floating',
  'tip',
  'accent',
  'heart',
  'transparent',
};

/// Parses `#RRGGBB` or `#AARRGGBB`. Returns null if invalid.
Color? parseHexColor(String s) {
  final t = s.trim();
  if (!t.startsWith('#')) return null;
  final hex = t.substring(1);
  if (hex.length != 6 && hex.length != 8) return null;
  final v = int.tryParse(hex, radix: 16);
  if (v == null) return null;
  return Color(hex.length == 6 ? (0xFF000000 | v) : v);
}

@immutable
class SkinBorderSide {
  const SkinBorderSide({required this.color, required this.width});
  final SkinColorRef color;
  final double width;
}

@immutable
class SkinBorder {
  const SkinBorder({this.all, this.top, this.bottom, this.left, this.right});
  final SkinBorderSide? all, top, bottom, left, right;
}

@immutable
class SkinGradient {
  const SkinGradient({required this.colors, required this.angleDeg});
  final List<SkinColorRef> colors;
  final double angleDeg;
}

@immutable
class SkinStyleVariant {
  const SkinStyleVariant({
    required this.when,
    this.background,
    this.color,
    this.opacity,
  });

  final SkinExpr when;
  final SkinColorRef? background;
  final SkinColorRef? color;
  final double? opacity;
}

@immutable
class SkinNodeStyle {
  const SkinNodeStyle({
    this.width,
    this.height,
    this.minWidth,
    this.maxWidth,
    this.minHeight,
    this.maxHeight,
    this.flex,
    this.gap = 0,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.radius,
    this.opacity,
    this.blur = 0,
    this.background,
    this.hoverBackground,
    this.gradient,
    this.color,
    this.hoverColor,
    this.hoverOpacity,
    this.border,
    this.align,
    this.crossAlign,
    this.fontSize,
    this.fontWeight,
    this.maxLines,
    this.size,
    this.animate = false,
    this.variants = const [],
  });

  final double? width, height, minWidth, maxWidth, minHeight, maxHeight;
  final int? flex;
  final double gap;
  final EdgeInsets padding, margin;
  final double? radius;
  final double? opacity;
  final double blur;
  final SkinColorRef? background;
  final SkinColorRef? hoverBackground;
  final SkinGradient? gradient;
  final SkinColorRef? color;
  final SkinColorRef? hoverColor;
  final double? hoverOpacity;
  final SkinBorder? border;
  final String? align;
  final String? crossAlign;
  final double? fontSize;
  final int? fontWeight;
  final int? maxLines;
  final double? size;
  final bool animate;
  final List<SkinStyleVariant> variants;
}

/// Sealed AST node for declarative surface templates.
sealed class SkinNode {
  const SkinNode({required this.type, required this.style, this.visible});

  final String type;
  final SkinNodeStyle style;
  final SkinExpr? visible;
}

class ContainerNode extends SkinNode {
  const ContainerNode({
    required super.type,
    required super.style,
    super.visible,
    required this.children,
    this.onTap,
    this.tip,
    this.axis = Axis.vertical,
  });

  final List<SkinNode> children;
  final String? onTap;
  final String? tip;
  final Axis axis;
}

class TextLeafNode extends SkinNode {
  const TextLeafNode({required super.style, super.visible, required this.text})
    : super(type: 'text');

  final String text;
}

class ImageLeafNode extends SkinNode {
  const ImageLeafNode({
    required super.style,
    super.visible,
    required this.imageKey,
    this.fit = BoxFit.cover,
  }) : super(type: 'image');

  final String imageKey;
  final BoxFit fit;
}

class IconLeafNode extends SkinNode {
  const IconLeafNode({required super.style, super.visible, required this.name})
    : super(type: 'icon');

  final String name;
}

class BoundNode extends SkinNode {
  const BoundNode({
    required super.type,
    required super.style,
    super.visible,
    this.variantStyle = '',
    this.showLabel = false,
  });

  final String variantStyle;
  final bool showLabel;
}

class SlotNode extends SkinNode {
  const SlotNode({required super.type, required super.style, super.visible});
}

/// Validated template for a single named surface.
@immutable
class SurfaceTemplate {
  const SurfaceTemplate({
    required this.surface,
    required this.root,
    required this.nodeCount,
  });

  final String surface;
  final SkinNode root;
  final int nodeCount;

  /// Parses and structurally validates a surface template JSON object.
  /// Throws [FormatException] on any structural, type, action, or limit violation.
  static SurfaceTemplate parse(
    String surface,
    Map<String, Object?> raw, {
    Set<String> declaredImages = const {},
  }) {
    if (!allowedSurfaces.contains(surface)) {
      throw FormatException('Unsupported surface "$surface"');
    }
    var nodeCount = 0;
    var blurCount = 0;
    var pageSlotCount = 0;
    var settingsNavCount = 0;

    SkinNode parseNode(
      Object? obj, {
      required int depth,
      required bool parentIsFlex,
      required bool insideScroll,
      required bool parentHidden,
    }) {
      if (depth > maxTemplateDepth) {
        throw const FormatException(
          'Template nesting exceeds maximum depth ($maxTemplateDepth)',
        );
      }
      if (obj is! Map<String, Object?>) {
        throw const FormatException('Template node must be a JSON object');
      }
      nodeCount++;
      if (nodeCount > maxTemplateNodes) {
        throw const FormatException(
          'Template exceeds maximum node count ($maxTemplateNodes)',
        );
      }

      final type = obj['type'];
      if (type is! String || type.isEmpty) {
        throw const FormatException('Node missing string "type"');
      }
      if (!allowedPrimitives.contains(type) &&
          !allowedBoundElements.contains(type) &&
          !allowedSlots.contains(type)) {
        throw FormatException('Disallowed node type "$type"');
      }

      final style = _parseStyle(obj, allowFlex: parentIsFlex);
      if (style.blur > 0) {
        if (_repeatingItemSurfaces.contains(surface)) {
          throw FormatException(
            'Backdrop blur is not allowed on repeating surface "$surface"',
          );
        }
        blurCount++;
        if (blurCount > maxBlurNodesPerSurface) {
          throw const FormatException(
            'Template exceeds maximum blur nodes ($maxBlurNodesPerSurface)',
          );
        }
      }
      final visible = obj['visible'] is String
          ? SkinExpr.parse(obj['visible'] as String)
          : null;
      final nodeHidden =
          parentHidden ||
          visible != null ||
          style.opacity == 0 ||
          style.width == 0 ||
          style.height == 0;

      if (allowedSlots.contains(type)) {
        if (type == 'slot.page') {
          if (insideScroll) {
            throw const FormatException('slot.page cannot be inside scroll');
          }
          if (surface == 'shell' && nodeHidden) {
            throw const FormatException(
              'slot.page in shell must be unconditionally visible',
            );
          }
          pageSlotCount++;
        }
        return SlotNode(type: type, style: style, visible: visible);
      }

      if (allowedBoundElements.contains(type)) {
        if (type == 'nav.settings' && !nodeHidden) settingsNavCount++;
        return BoundNode(
          type: type,
          style: style,
          visible: visible,
          variantStyle: obj['style'] is String ? obj['style'] as String : '',
          showLabel: obj['showLabel'] == true,
        );
      }

      if (type == 'text') {
        final txt = obj['text'];
        if (txt is! String) {
          throw const FormatException('text node requires string "text"');
        }
        if (txt.length > maxStaticTextLength) {
          throw const FormatException(
            'Static text exceeds $maxStaticTextLength characters',
          );
        }
        return TextLeafNode(style: style, visible: visible, text: txt);
      }

      if (type == 'image') {
        final key = obj['image'];
        if (key is! String || key.isEmpty) {
          throw const FormatException('image node requires string "image"');
        }
        if (declaredImages.isNotEmpty && !declaredImages.contains(key)) {
          throw FormatException('Unknown declared image "$key"');
        }
        final fit = switch (obj['fit']) {
          'contain' => BoxFit.contain,
          'fill' => BoxFit.fill,
          'fitWidth' => BoxFit.fitWidth,
          'fitHeight' => BoxFit.fitHeight,
          _ => BoxFit.cover,
        };
        return ImageLeafNode(
          style: style,
          visible: visible,
          imageKey: key,
          fit: fit,
        );
      }

      if (type == 'icon') {
        final name = obj['name'];
        if (name is! String || name.isEmpty || name.length > 64) {
          throw const FormatException('icon node requires string "name"');
        }
        return IconLeafNode(style: style, visible: visible, name: name);
      }

      if (type == 'spacer') {
        return ContainerNode(
          type: type,
          style: style,
          visible: visible,
          children: const [],
        );
      }

      // Container primitives: row, column, stack, box, align, scroll
      if (type == 'scroll' && insideScroll) {
        throw const FormatException('Nested scroll containers are not allowed');
      }

      String? onTap;
      if (obj['onTap'] != null) {
        if (type != 'box') {
          throw FormatException('onTap is only allowed on "box", not "$type"');
        }
        final action = obj['onTap'];
        if (action is! String || !allowedSkinActions.contains(action)) {
          throw FormatException('Disallowed onTap action "$action"');
        }
        if (action.startsWith('window.') &&
            !_windowActionSurfaces.contains(surface)) {
          throw FormatException(
            'Action "$action" is not allowed on surface "$surface"',
          );
        }
        onTap = action;
        if (onTap == 'nav.go(settings)' && !nodeHidden) settingsNavCount++;
      }

      String? tip;
      if (obj['tip'] != null) {
        if (type != 'box') {
          throw FormatException('tip is only allowed on "box", not "$type"');
        }
        final rawTip = obj['tip'];
        if (rawTip is! String || rawTip.length > maxTooltipLength) {
          throw const FormatException(
            'Tooltip exceeds $maxTooltipLength characters',
          );
        }
        if (rawTip.isNotEmpty) tip = rawTip;
      }

      final axis = obj['axis'] == 'horizontal'
          ? Axis.horizontal
          : Axis.vertical;
      final isFlexParent = type == 'row' || type == 'column';
      final nextScroll = insideScroll || type == 'scroll';

      final children = <SkinNode>[];
      if (obj['children'] is List) {
        for (final c in obj['children'] as List) {
          children.add(
            parseNode(
              c,
              depth: depth + 1,
              parentIsFlex: isFlexParent,
              insideScroll: nextScroll,
              parentHidden: nodeHidden,
            ),
          );
        }
      } else if (obj['child'] != null) {
        children.add(
          parseNode(
            obj['child'],
            depth: depth + 1,
            parentIsFlex: isFlexParent,
            insideScroll: nextScroll,
            parentHidden: nodeHidden,
          ),
        );
      }

      return ContainerNode(
        type: type,
        style: style,
        visible: visible,
        children: children,
        onTap: onTap,
        tip: tip,
        axis: axis,
      );
    }

    final root = parseNode(
      raw,
      depth: 0,
      parentIsFlex: false,
      insideScroll: false,
      parentHidden: false,
    );

    if (surface == 'shell') {
      if (pageSlotCount != 1) {
        throw FormatException(
          'shell template must contain exactly one slot.page (found $pageSlotCount)',
        );
      }
      if (settingsNavCount < 1) {
        throw const FormatException(
          'shell template must contain at least one nav.settings element',
        );
      }
    }

    return SurfaceTemplate(surface: surface, root: root, nodeCount: nodeCount);
  }
}

SkinNodeStyle _parseStyle(Map<String, Object?> j, {required bool allowFlex}) {
  int? flex;
  if (j['flex'] != null) {
    if (!allowFlex) {
      throw const FormatException(
        '"flex" is only valid directly inside row or column',
      );
    }
    if (j['flex'] is! num) {
      throw const FormatException('"flex" must be a number');
    }
    flex = (j['flex'] as num).round().clamp(1, 24);
  }

  final variants = <SkinStyleVariant>[];
  if (j['when'] is List) {
    for (final v in j['when'] as List) {
      if (v is! Map<String, Object?> || v['expr'] is! String) continue;
      variants.add(
        SkinStyleVariant(
          when: SkinExpr.parse(v['expr'] as String),
          background: SkinColorRef.parse(v['background']),
          color: SkinColorRef.parse(v['color']),
          opacity: _optDim(v['opacity'], 0, 1),
        ),
      );
    }
  }

  return SkinNodeStyle(
    width: _optDim(j['width'], 0, 4096),
    height: _optDim(j['height'], 0, 4096),
    minWidth: _optDim(j['minWidth'], 0, 4096),
    maxWidth: _optDim(j['maxWidth'], 0, 4096),
    minHeight: _optDim(j['minHeight'], 0, 4096),
    maxHeight: _optDim(j['maxHeight'], 0, 4096),
    flex: flex,
    gap: _optDim(j['gap'], 0, 128) ?? 0,
    padding: _parseInsets(j['padding']),
    margin: _parseInsets(j['margin']),
    radius: _optDim(j['radius'], 0, 256),
    opacity: _optDim(j['opacity'], 0, 1),
    blur: _optDim(j['blur'], 0, maxTemplateBlur) ?? 0,
    background: SkinColorRef.parse(j['background']),
    hoverBackground: SkinColorRef.parse(j['hoverBackground']),
    gradient: _parseGradient(j['gradient']),
    color: SkinColorRef.parse(j['color']),
    hoverColor: SkinColorRef.parse(j['hoverColor']),
    hoverOpacity: _optDim(j['hoverOpacity'], 0, 1),
    border: _parseBorder(j['border']),
    align: j['align'] is String ? j['align'] as String : null,
    crossAlign: j['crossAlign'] is String ? j['crossAlign'] as String : null,
    fontSize: _optDim(j['fontSize'], 8, 96),
    fontWeight: j['fontWeight'] is num
        ? ((j['fontWeight'] as num).round() ~/ 100 * 100).clamp(100, 900)
        : null,
    maxLines: j['maxLines'] is num
        ? (j['maxLines'] as num).round().clamp(1, 10)
        : null,
    size: _optDim(j['size'], 8, 512),
    animate: j['animate'] == true,
    variants: variants,
  );
}

double? _optDim(Object? v, double min, double max) {
  if (v is num && v.isFinite) return v.toDouble().clamp(min, max);
  return null;
}

EdgeInsets _parseInsets(Object? v) {
  double d(Object? x) =>
      x is num && x.isFinite ? x.toDouble().clamp(0, 256) : 0;
  if (v is num) return EdgeInsets.all(d(v));
  if (v is List) {
    if (v.length == 2) {
      return EdgeInsets.symmetric(vertical: d(v[0]), horizontal: d(v[1]));
    }
    if (v.length == 4) {
      return EdgeInsets.fromLTRB(d(v[3]), d(v[0]), d(v[1]), d(v[2]));
    }
  }
  return EdgeInsets.zero;
}

SkinGradient? _parseGradient(Object? v) {
  if (v is! Map<String, Object?>) return null;
  final rawColors = v['colors'];
  if (rawColors is! List || rawColors.length < 2) return null;
  if (rawColors.length > maxGradientStops) {
    throw const FormatException(
      'Gradient exceeds $maxGradientStops color stops',
    );
  }
  final colors = <SkinColorRef>[];
  for (final c in rawColors) {
    final parsed = SkinColorRef.parse(c);
    if (parsed != null) colors.add(parsed);
  }
  if (colors.length < 2) return null;
  final angle = v['angle'] is num && (v['angle'] as num).isFinite
      ? (v['angle'] as num).toDouble()
      : 180.0;
  return SkinGradient(colors: colors, angleDeg: angle);
}

SkinBorder? _parseBorder(Object? v) {
  if (v is! Map<String, Object?>) return null;
  SkinBorderSide? side(Object? s) {
    if (s is! Map<String, Object?>) return null;
    final c = SkinColorRef.parse(s['color']);
    if (c == null) return null;
    final w = _optDim(s['width'], 0, 16) ?? 1;
    return SkinBorderSide(color: c, width: w);
  }

  if (v.containsKey('color')) {
    return SkinBorder(all: side(v));
  }
  return SkinBorder(
    top: side(v['top']),
    bottom: side(v['bottom']),
    left: side(v['left']),
    right: side(v['right']),
  );
}
