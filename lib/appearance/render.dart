// Phase 3: Declarative surface template renderer + unspoofable Keep-Appearance banner.
//
// - Renders a validated [SurfaceTemplate] when active and not in trusted chrome.
// - Falls back seamlessly to the built-in widget when a surface isn't declared or fails.
// - Isolates high-frequency updates (elapsed time, scrubber, active lyric) via `app.pos`.

import 'dart:math' as math;
import 'dart:ui' show ImageFilter;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../pages/links.dart';
import '../plugin/locale.dart';
import '../shell.dart' show DragWindow, WindowButtons;
import '../platform/file_image.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import 'bindings.dart';
import 'template.dart';

/// Optional item context passed when rendering item-level surfaces (`trackRow`, `albumCard`, etc.).
class SkinItemData {
  const SkinItemData({
    this.title = '',
    this.subtitle = '',
    this.album = '',
    this.cover = '',
    this.duration = '',
    this.source = '',
    this.liked = false,
    this.onTap,
    this.onDoubleTap,
    this.onMenu,
    this.onToggleLike,
  });

  final String title, subtitle, album, cover, duration, source;
  final bool liked;
  final VoidCallback? onTap;
  final VoidCallback? onDoubleTap;
  final void Function(Offset globalPos)? onMenu;
  final VoidCallback? onToggleLike;
}

/// Ref-counted scoped FlutterError / ErrorWidget boundary for active [SkinSurface] widgets.
/// Restores original handlers when no templated surface is mounted (keeps Flutter test invariants intact).
class _SkinErrorGuard {
  static int _refs = 0;
  static FlutterExceptionHandler? _prevOnError;
  static ErrorWidgetBuilder? _prevErrorWidget;
  static ({String surface, AppState app, Widget fallback})? _current;

  static void attach() {
    if (_refs++ > 0) return;
    _prevOnError = FlutterError.onError;
    _prevErrorWidget = ErrorWidget.builder;
    FlutterError.onError = (details) {
      final cur = _current;
      if (cur != null) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          cur.app.reportSurfaceError(cur.surface, details.exception);
        });
        return;
      }
      _prevOnError?.call(details);
    };
    ErrorWidget.builder = (details) {
      final cur = _current;
      if (cur != null) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          cur.app.reportSurfaceError(cur.surface, details.exception);
        });
        return cur.fallback;
      }
      return _prevErrorWidget?.call(details) ?? ErrorWidget(details.exception);
    };
  }

  static void detach() {
    if (_refs <= 0) return;
    if (--_refs == 0) {
      FlutterError.onError = _prevOnError;
      if (_prevErrorWidget != null) ErrorWidget.builder = _prevErrorWidget!;
      _prevOnError = null;
      _prevErrorWidget = null;
      _current = null;
    }
  }
}

/// Renders the active appearance's template for [surface] if present; otherwise renders [fallback].
class SkinSurface extends StatefulWidget {
  const SkinSurface({
    super.key,
    required this.surface,
    required this.fallback,
    this.slots = const {},
    this.item,
    this.onDark = false,
  });

  final String surface;
  final Widget fallback;
  final Map<String, WidgetBuilder> slots;
  final SkinItemData? item;
  final bool onDark;

  @override
  State<SkinSurface> createState() => _SkinSurfaceState();
}

class _SkinSurfaceState extends State<SkinSurface> {
  bool _guarded = false;

  void _setGuarded(bool on) {
    if (_guarded == on) return;
    _guarded = on;
    on ? _SkinErrorGuard.attach() : _SkinErrorGuard.detach();
  }

  @override
  void dispose() {
    _setGuarded(false);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    if (activeLook.trusted || app.brokenSurfaces.contains(widget.surface)) {
      _setGuarded(false);
      return widget.fallback;
    }
    final tpl = activeLook.surfaces[widget.surface];
    if (tpl == null) {
      _setGuarded(false);
      return widget.fallback;
    }

    _setGuarded(true);
    final size = MediaQuery.maybeSizeOf(context) ?? const Size(1280, 800);
    final ctx = skinContextOf(app, size);
    final prev = _SkinErrorGuard._current;
    _SkinErrorGuard._current = (
      surface: widget.surface,
      app: app,
      fallback: widget.fallback,
    );
    try {
      var rendered = _renderNode(
        context,
        app,
        tpl.root,
        ctx,
        slots: widget.slots,
        item: widget.item,
        pal: widget.onDark ? darkP : P,
        parentAxis: null,
      );
      if (rendered == null) return const SizedBox.shrink();
      final item = widget.item;
      if (item != null &&
          (item.onTap != null ||
              item.onDoubleTap != null ||
              item.onMenu != null)) {
        final inner = rendered;
        rendered = Tap(
          onTap: item.onTap,
          onDoubleTap: item.onDoubleTap,
          onMenu: item.onMenu,
          builder: (_, _, _) => inner,
        );
      }
      return rendered;
    } catch (e) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        app.reportSurfaceError(widget.surface, e);
      });
      return widget.fallback;
    } finally {
      _SkinErrorGuard._current = prev;
    }
  }
}

/// Checks whether a template tree contains a node of [type].
bool templateContainsType(SkinNode node, String type) {
  if (node.type == type) return true;
  if (node is ContainerNode) {
    return node.children.any((c) => templateContainsType(c, type));
  }
  return false;
}

Color _resolveColor(SkinColorRef? ref, Palette pal, Color fallback) {
  if (ref == null) return fallback;
  if (ref.literal != null) return ref.literal!;
  return switch (ref.token) {
    'ground' => pal.ground,
    'surface' => pal.surface,
    'raised' => pal.raised,
    'hover' => pal.hover,
    'line' => pal.line,
    'ink' => pal.ink,
    'muted' => pal.muted,
    'faint' => pal.faint,
    'thumb' => pal.thumb,
    'floating' => pal.floating,
    'tip' => pal.tip,
    'accent' => accent,
    'heart' => heart,
    'transparent' => const Color(0x00000000),
    _ => fallback,
  };
}

FontWeight _weightOf(int? w, FontWeight fallback) => switch (w) {
  100 => FontWeight.w100,
  200 => FontWeight.w200,
  300 => FontWeight.w300,
  400 => FontWeight.w400,
  500 => FontWeight.w500,
  600 => FontWeight.w600,
  700 => FontWeight.w700,
  800 => FontWeight.w800,
  900 => FontWeight.w900,
  _ => fallback,
};

MainAxisAlignment _mainAlign(String? a) => switch (a) {
  'center' => MainAxisAlignment.center,
  'end' => MainAxisAlignment.end,
  'spaceBetween' => MainAxisAlignment.spaceBetween,
  'spaceAround' => MainAxisAlignment.spaceAround,
  'spaceEvenly' => MainAxisAlignment.spaceEvenly,
  _ => MainAxisAlignment.start,
};

CrossAxisAlignment _crossAlign(
  String? a, {
  CrossAxisAlignment fallback = CrossAxisAlignment.center,
}) => switch (a) {
  'start' => CrossAxisAlignment.start,
  'end' => CrossAxisAlignment.end,
  'stretch' => CrossAxisAlignment.stretch,
  'center' => CrossAxisAlignment.center,
  _ => fallback,
};

Alignment _boxAlign(String? a) => switch (a) {
  'topLeft' => Alignment.topLeft,
  'topCenter' => Alignment.topCenter,
  'topRight' => Alignment.topRight,
  'centerLeft' || 'start' => Alignment.centerLeft,
  'centerRight' || 'end' => Alignment.centerRight,
  'bottomLeft' => Alignment.bottomLeft,
  'bottomCenter' => Alignment.bottomCenter,
  'bottomRight' => Alignment.bottomRight,
  _ => Alignment.center,
};

String _skinTranslate(String dir, String localesDir, String lang, String text) {
  if (text.isEmpty || dir.isEmpty) return text;
  if (localesDir.isEmpty || localesDir == 'locales') {
    return pluginTranslate(dir, lang, text);
  }
  return pluginTranslate(dir, lang, text, subDir: localesDir);
}

String _fmtTime(double seconds) {
  final s = seconds.isFinite && seconds > 0 ? seconds.floor() : 0;
  final m = s ~/ 60;
  final r = s % 60;
  return '$m:${r.toString().padLeft(2, '0')}';
}

Widget? _renderNode(
  BuildContext context,
  AppState app,
  SkinNode node,
  SkinContext ctx, {
  required Map<String, WidgetBuilder> slots,
  required SkinItemData? item,
  required Palette pal,
  required Axis? parentAxis,
  bool ignoreVisible = false,
  int flexMultiplier = 1,
}) {
  if (!ignoreVisible && node.visible != null) {
    final isVis = node.visible!.eval(ctx);
    if (node.style.animate && (parentAxis == null || node.style.flex == null)) {
      return _AnimatedSkinVisibility(
        visible: isVis,
        axis: parentAxis ?? Axis.vertical,
        child: isVis
            ? (_renderNode(
                    context,
                    app,
                    node,
                    ctx,
                    slots: slots,
                    item: item,
                    pal: pal,
                    parentAxis: parentAxis,
                    ignoreVisible: true,
                    flexMultiplier: flexMultiplier,
                  ) ??
                  const SizedBox.shrink())
            : const SizedBox.shrink(),
      );
    }
    if (!isVis) return null;
  }

  final st = node.style;
  var bgRef = st.background;
  var fgRef = st.color;
  var opacity = st.opacity;
  for (final v in st.variants) {
    if (v.when.eval(ctx)) {
      if (v.background != null) bgRef = v.background;
      if (v.color != null) fgRef = v.color;
      if (v.opacity != null) opacity = v.opacity;
    }
  }

  final bgColor = bgRef != null ? _resolveColor(bgRef, pal, pal.surface) : null;
  final fgColor = fgRef != null ? _resolveColor(fgRef, pal, pal.ink) : null;

  Widget core;
  switch (node) {
    case SlotNode():
      final builder = slots[node.type];
      core = builder != null ? builder(context) : const SizedBox.shrink();

    case TextLeafNode():
      final inst = activeLook.appearance?.installed;
      final label = inst != null
          ? _skinTranslate(
              inst.dir,
              inst.spec.localesDir,
              bcp47Of(currentLocale),
              node.text,
            )
          : node.text;
      core = tx(
        label,
        st.fontSize ?? 13,
        w: _weightOf(st.fontWeight, w500),
        c: fgColor ?? pal.ink,
        lines: st.maxLines ?? 1,
      );

    case ImageLeafNode():
      final file = activeLook.imageFiles[node.imageKey];
      if (file == null) {
        core = const SizedBox.shrink();
      } else {
        core = fileIconImage(
          file,
          width: st.width,
          height: st.height,
          fit: node.fit,
          filterQuality: FilterQuality.medium,
          gaplessPlayback: true,
          errorBuilder: (_, _, _) => const SizedBox.shrink(),
        );
      }

    case IconLeafNode():
      core = Ico(node.name, size: st.size ?? 20, color: fgColor ?? pal.ink);

    case BoundNode():
      core = _renderBound(
        context,
        app,
        node,
        item: item,
        pal: pal,
        fgColor: fgColor,
      );

    case ContainerNode():
      core = _renderContainer(
        context,
        app,
        node,
        ctx,
        slots: slots,
        item: item,
        pal: pal,
        parentAxis: parentAxis,
      );
  }

  // Apply decoration (background, gradient, border, radius, blur, hover)
  final radius = st.radius ?? 0;
  final hoverBg = st.hoverBackground != null
      ? _resolveColor(st.hoverBackground, pal, pal.hover)
      : null;

  Widget decorate(Widget content, {required Color? bg, required double? op}) {
    var w = content;
    final hasDec = bg != null || st.gradient != null || st.border != null;
    if (st.blur > 0) {
      w = ClipRect(
        child: BackdropFilter(
          filter: ImageFilter.blur(sigmaX: st.blur, sigmaY: st.blur),
          child: w,
        ),
      );
    }
    if (hasDec || st.padding != EdgeInsets.zero) {
      Gradient? grad;
      if (st.gradient != null) {
        final rad = st.gradient!.angleDeg * math.pi / 180;
        final dx = math.sin(rad);
        final dy = -math.cos(rad);
        grad = LinearGradient(
          begin: Alignment(-dx, -dy),
          end: Alignment(dx, dy),
          colors: [
            for (final c in st.gradient!.colors)
              _resolveColor(c, pal, pal.surface),
          ],
        );
      }
      Decoration? dec;
      if (hasDec) {
        final b = st.border;
        if (b != null && b.all == null) {
          BorderSide sideOf(SkinBorderSide? s) => s == null
              ? BorderSide.none
              : BorderSide(
                  color: _resolveColor(s.color, pal, pal.line),
                  width: s.width,
                );
          dec = BoxDecoration(
            color: grad == null ? bg : null,
            gradient: grad,
            border: Border(
              top: sideOf(b.top),
              bottom: sideOf(b.bottom),
              left: sideOf(b.left),
              right: sideOf(b.right),
            ),
            borderRadius: radius > 0
                ? BorderRadius.circular(scaledRadius(radius))
                : null,
          );
        } else {
          dec = squircle(
            radius,
            color: grad == null ? bg : null,
            gradient: grad,
            side: b?.all == null
                ? null
                : BorderSide(
                    color: _resolveColor(b!.all!.color, pal, pal.line),
                    width: b.all!.width,
                  ),
          );
        }
      }
      w = Container(
        padding: st.padding,
        decoration: dec,
        clipBehavior: dec == null
            ? Clip.none
            : (radius > 0 ? Clip.antiAlias : Clip.hardEdge),
        child: w,
      );
    } else if (radius > 0) {
      w = clipShape(radius, child: w);
    }

    if (st.width != null || st.height != null) {
      w = SizedBox(width: st.width, height: st.height, child: w);
    }
    if (st.minWidth != null ||
        st.maxWidth != null ||
        st.minHeight != null ||
        st.maxHeight != null) {
      w = ConstrainedBox(
        constraints: BoxConstraints(
          minWidth: st.minWidth ?? 0,
          maxWidth: st.maxWidth ?? double.infinity,
          minHeight: st.minHeight ?? 0,
          maxHeight: st.maxHeight ?? double.infinity,
        ),
        child: w,
      );
    }
    if (op != null && op < 1) {
      w = Opacity(opacity: op.clamp(0, 1), child: w);
    }
    return w;
  }

  final isInteractive =
      node is ContainerNode &&
      (node.onTap != null ||
          node.tip != null ||
          hoverBg != null ||
          st.hoverOpacity != null);
  if (isInteractive) {
    final act = node.onTap;
    final inst = activeLook.appearance?.installed;
    final tipText = node.tip == null
        ? ''
        : (inst != null
              ? _skinTranslate(
                  inst.dir,
                  inst.spec.localesDir,
                  bcp47Of(currentLocale),
                  node.tip!,
                )
              : node.tip!);
    final content = core;
    core = Tap(
      tip: tipText,
      onTap: act == null ? null : () => runSkinAction(context, app, act),
      builder: (_, h, p) {
        final effBg = h ? (hoverBg ?? bgColor) : bgColor;
        final effOp = h ? (st.hoverOpacity ?? opacity) : opacity;
        final w = decorate(content, bg: effBg, op: effOp);
        return act != null ? PressScale(pressed: p, down: 0.96, child: w) : w;
      },
    );
  } else {
    core = decorate(core, bg: bgColor, op: opacity);
  }

  if (st.margin != EdgeInsets.zero) {
    core = Padding(padding: st.margin, child: core);
  }
  if (parentAxis != null && st.flex != null) {
    core = Expanded(flex: st.flex! * flexMultiplier, child: core);
  }
  return core;
}

Widget _renderContainer(
  BuildContext context,
  AppState app,
  ContainerNode node,
  SkinContext ctx, {
  required Map<String, WidgetBuilder> slots,
  required SkinItemData? item,
  required Palette pal,
  required Axis? parentAxis,
}) {
  final st = node.style;
  if (node.type == 'spacer') {
    return st.flex != null
        ? const SizedBox.shrink()
        : SizedBox(width: st.width ?? 8, height: st.height ?? 8);
  }
  final childAxis = switch (node.type) {
    'row' => Axis.horizontal,
    'column' => Axis.vertical,
    _ => null,
  };
  if (childAxis != null &&
      node.children.any(
        (c) => c.style.animate && c.visible != null && c.style.flex != null,
      )) {
    return _AnimatedSkinAxis(
      axis: childAxis,
      node: node,
      app: app,
      ctx: ctx,
      slots: slots,
      item: item,
      pal: pal,
      parentAxis: parentAxis,
    );
  }
  final rendered = <Widget>[];
  var hasFlexChild = false;
  for (final c in node.children) {
    final w = _renderNode(
      context,
      app,
      c,
      ctx,
      slots: slots,
      item: item,
      pal: pal,
      parentAxis: childAxis,
    );
    if (w != null) {
      if (childAxis != null && c.style.flex != null) hasFlexChild = true;
      rendered.add(w);
    }
  }
  List<Widget> withGap(bool horizontal) {
    if (st.gap <= 0 || rendered.length < 2) return rendered;
    final out = <Widget>[];
    for (var i = 0; i < rendered.length; i++) {
      if (i > 0) {
        out.add(
          horizontal ? SizedBox(width: st.gap) : SizedBox(height: st.gap),
        );
      }
      out.add(rendered[i]);
    }
    return out;
  }

  return switch (node.type) {
    'row' => Row(
      mainAxisSize:
          (st.width != null ||
              hasFlexChild ||
              (parentAxis == Axis.horizontal && st.flex != null))
          ? MainAxisSize.max
          : MainAxisSize.min,
      mainAxisAlignment: _mainAlign(st.align),
      crossAxisAlignment: _crossAlign(st.crossAlign),
      children: withGap(true),
    ),
    'column' => Column(
      mainAxisSize:
          (st.height != null ||
              hasFlexChild ||
              (parentAxis == Axis.vertical && st.flex != null))
          ? MainAxisSize.max
          : MainAxisSize.min,
      mainAxisAlignment: _mainAlign(st.align),
      crossAxisAlignment: _crossAlign(
        st.crossAlign,
        fallback: CrossAxisAlignment.start,
      ),
      children: withGap(false),
    ),
    'stack' => Stack(alignment: _boxAlign(st.align), children: rendered),
    'align' => Align(
      alignment: _boxAlign(st.align),
      child: rendered.isEmpty ? const SizedBox.shrink() : rendered.first,
    ),
    'scroll' => SingleChildScrollView(
      scrollDirection: node.axis,
      child: rendered.isEmpty ? const SizedBox.shrink() : rendered.first,
    ),
    _ => rendered.isEmpty ? const SizedBox.shrink() : rendered.first,
  };
}

Widget _renderBound(
  BuildContext context,
  AppState app,
  BoundNode node, {
  required SkinItemData? item,
  required Palette pal,
  required Color? fgColor,
}) {
  final l = context.l10n;
  final st = node.style;
  final t = app.track;
  final ink = fgColor ?? pal.ink;

  switch (node.type) {
    case 'track.cover':
      final sz = st.size ?? 44;
      final coverId = item != null ? item.cover : t.cover;
      return Cover(
        coverId,
        w: sz,
        h: sz,
        r: st.radius ?? 8,
        circular: node.variantStyle == 'vinyl',
      );
    case 'track.title':
      if (item != null) {
        return tx(
          item.title,
          st.fontSize ?? 14,
          w: _weightOf(st.fontWeight, w600),
          c: ink,
          lines: st.maxLines ?? 1,
        );
      }
      final titleRoute = app.albumRouteOf(t);
      if (titleRoute == null) {
        return tx(
          t.title,
          st.fontSize ?? 14,
          w: _weightOf(st.fontWeight, w600),
          c: ink,
          lines: st.maxLines ?? 1,
        );
      }
      return LinkText(
        [(text: t.title, route: titleRoute)],
        hover: ink,
        style: ts(st.fontSize ?? 14, w: _weightOf(st.fontWeight, w600), c: ink),
        lines: st.maxLines ?? 1,
      );
    case 'track.artists':
      if (item != null) {
        return tx(
          item.subtitle,
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
          lines: st.maxLines ?? 1,
        );
      }
      final artistParts = joinLinks([artistLinks(app, t)]);
      if (artistParts.every((p) => p.route == null)) {
        return tx(
          t.artist,
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
          lines: st.maxLines ?? 1,
        );
      }
      return LinkText(
        artistParts,
        hover: pal.ink,
        style: ts(
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
        ),
        lines: st.maxLines ?? 1,
      );
    case 'track.album':
      if (item != null) {
        return tx(
          item.album,
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
          lines: st.maxLines ?? 1,
        );
      }
      final albumParts = albumLinks(app, t);
      if (albumParts.isEmpty || albumParts.every((p) => p.route == null)) {
        return tx(
          t.album,
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
          lines: st.maxLines ?? 1,
        );
      }
      return LinkText(
        albumParts,
        hover: pal.ink,
        style: ts(
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
        ),
        lines: st.maxLines ?? 1,
      );
    case 'track.source':
      return tx(
        item != null ? item.source : app.sourceId,
        st.fontSize ?? 11,
        w: _weightOf(st.fontWeight, w500),
        c: fgColor ?? pal.faint,
      );
    case 'time.elapsed':
      return ValueListenableBuilder<double>(
        valueListenable: app.pos,
        builder: (_, v, _) => tx(
          _fmtTime(v),
          st.fontSize ?? 12,
          w: _weightOf(st.fontWeight, w500),
          c: fgColor ?? pal.muted,
          tnum: true,
        ),
      );
    case 'time.total':
      return tx(
        item != null ? item.duration : _fmtTime(app.playbackDuration),
        st.fontSize ?? 12,
        w: _weightOf(st.fontWeight, w500),
        c: fgColor ?? pal.muted,
        tnum: true,
      );
    case 'lyric.current':
      return ValueListenableBuilder<double>(
        valueListenable: app.pos,
        builder: (_, _, _) {
          final lines = app.lyricLines;
          final idx = app.lyricIndex;
          final text = (idx >= 0 && idx < lines.length) ? lines[idx].text : '';
          return tx(
            text,
            st.fontSize ?? 13,
            w: _weightOf(st.fontWeight, w500),
            c: fgColor ?? pal.muted,
            lines: st.maxLines ?? 1,
          );
        },
      );
    case 'queue.name':
      return tx(
        app.queueName,
        st.fontSize ?? 13,
        w: _weightOf(st.fontWeight, w600),
        c: ink,
      );
    case 'control.playPause':
      final sz = st.size ?? 32;
      return Tap(
        tip: app.playing ? l.actionPause : l.actionPlay,
        onTap: app.togglePlay,
        builder: (_, _, p) => PressScale(
          pressed: p,
          child: SizedBox(
            width: sz,
            height: sz,
            child: Center(
              child: Ico(
                app.playing ? 'pause' : 'play',
                size: (sz * 0.65).clamp(16, 28),
                color: ink,
              ),
            ),
          ),
        ),
      );
    case 'control.prev':
      return _boundIconBtn('previous', l.actionPrev, ink, st.size, app.prev);
    case 'control.next':
      return _boundIconBtn('next', l.actionNext, ink, st.size, app.next);
    case 'control.shuffle':
      return _boundIconBtn(
        'shuffle',
        app.shuffle ? l.miniShuffleOn : l.actionShuffle,
        app.shuffle ? accent : (fgColor ?? pal.muted),
        st.size,
        app.toggleShuffle,
      );
    case 'control.repeat':
      return _boundIconBtn(
        'repeat',
        app.repeat ? l.miniRepeatOn : l.miniRepeatOff,
        app.repeat ? accent : (fgColor ?? pal.muted),
        st.size,
        app.toggleRepeat,
      );
    case 'control.like':
      final liked = item != null ? item.liked : app.isLiked;
      return _boundIconBtn(
        liked ? 'heart-filled' : 'heart',
        liked ? l.actionUnlike : l.actionLike,
        liked ? heart : (fgColor ?? pal.muted),
        st.size,
        item?.onToggleLike ?? app.toggleLike,
      );
    case 'control.queue':
      final inQueue = app.npOpen && app.npTab == NpTab.queue;
      return _boundIconBtn(
        'queue',
        l.miniQueue,
        inQueue ? accent : ink,
        st.size,
        () => app.openNowPlaying(inQueue ? NpTab.lyrics : NpTab.queue),
      );
    case 'control.miniLyric':
      return _boundIconBtn(
        'music',
        l.capLyrics,
        app.miniLyric ? accent : (fgColor ?? pal.muted),
        st.size,
        () => app.miniLyric = !app.miniLyric,
      );
    case 'control.volume':
      final w = st.width ?? 96;
      return SizedBox(
        width: w,
        child: Row(
          children: [
            _boundIconBtn(
              app.muted || app.volume == 0 ? 'mute' : 'volume',
              l.miniMute,
              fgColor ?? pal.muted,
              24,
              app.toggleMute,
            ),
            const SizedBox(width: 6),
            Expanded(
              child: _FlatScrubBar(
                value: app.effectiveVolume,
                onChanged: app.setVolume,
                onCommit: app.setVolume,
                trackColor: pal.raised,
                fillColor: fgColor ?? accent,
                barHeight: 4,
              ),
            ),
          ],
        ),
      );
    case 'control.scrubber':
      final isEdge = node.variantStyle == 'edge';
      return ValueListenableBuilder<double>(
        valueListenable: app.pos,
        builder: (_, _, _) => _FlatScrubBar(
          value: app.progress,
          onChanged: app.scrub,
          onCommit: app.seek,
          trackColor: pal.raised,
          fillColor: fgColor ?? accent,
          barHeight: isEdge ? (st.height ?? 3) : 4,
          hoverHeight: isEdge ? (st.height ?? 3) + 2 : 6,
          edge: isEdge,
        ),
      );
    case 'nav.home':
      return app.hasHome
          ? _boundNavBtn(
              'home',
              l.navHome,
              app.path.startsWith('/home'),
              node.showLabel,
              pal,
              () => app.goTab(0),
            )
          : const SizedBox.shrink();
    case 'nav.discover':
      return app.hasDiscover
          ? _boundNavBtn(
              'compass',
              l.navDiscover,
              app.path.startsWith('/discover'),
              node.showLabel,
              pal,
              () => app.goTab(1),
            )
          : const SizedBox.shrink();
    case 'nav.library':
      return _boundNavBtn(
        'library',
        l.navLibrary,
        app.path.startsWith('/library') ||
            app.path.startsWith('/album') ||
            app.path.startsWith('/playlist'),
        node.showLabel,
        pal,
        () => app.goTab(2),
      );
    case 'nav.search':
      return _boundNavBtn(
        'search',
        l.navSearch,
        app.path.startsWith('/search'),
        node.showLabel,
        pal,
        () => app.goTab(3),
      );
    case 'nav.settings':
      return _boundNavBtn(
        'gear',
        l.navSettings,
        app.path.startsWith('/settings'),
        node.showLabel,
        pal,
        () => app.go('/settings'),
      );
    case 'nav.back':
      return app.canBack
          ? _boundIconBtn('arrow-left', l.actionBack, ink, st.size, app.back)
          : const SizedBox.shrink();
    case 'nav.sourceAvatar':
      return _boundIconBtn(
        'user',
        l.sourceMusicSource,
        ink,
        st.size ?? 32,
        () => runSkinAction(context, app, 'source.switcher'),
      );
    case 'window.buttons':
      return WindowButtons.shown
          ? const WindowButtons()
          : const SizedBox.shrink();
    case 'window.dragArea':
      return const DragWindow();
    default:
      return const SizedBox.shrink();
  }
}

Widget _boundIconBtn(
  String icon,
  String tip,
  Color color,
  double? size,
  VoidCallback onTap,
) {
  final box = size ?? 32;
  return Tap(
    tip: tip,
    onTap: onTap,
    builder: (_, h, p) => PressScale(
      pressed: p,
      child: SizedBox(
        width: box,
        height: box,
        child: Center(
          child: Ico(
            icon,
            size: (box * 0.62).clamp(16, 24),
            color: h ? P.ink : color,
          ),
        ),
      ),
    ),
  );
}

Widget _boundNavBtn(
  String icon,
  String label,
  bool active,
  bool showLabel,
  Palette pal,
  VoidCallback onTap,
) {
  return Tap(
    tip: showLabel ? '' : label,
    onTap: onTap,
    builder: (_, h, p) => PressScale(
      pressed: p,
      child: Container(
        height: 40,
        padding: EdgeInsets.symmetric(horizontal: showLabel ? 12 : 10),
        decoration: squircle(
          12,
          color: active ? pal.raised : (h ? pal.surface : null),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Ico(
              icon,
              size: 20,
              color: active ? accent : (h ? pal.ink : pal.muted),
            ),
            if (showLabel) ...[
              const SizedBox(width: 10),
              Flexible(
                child: tx(
                  label,
                  13,
                  w: active ? w600 : w500,
                  c: active ? pal.ink : pal.muted,
                ),
              ),
            ],
          ],
        ),
      ),
    ),
  );
}

class _FlatScrubBar extends StatelessWidget {
  const _FlatScrubBar({
    required this.value,
    required this.onChanged,
    required this.onCommit,
    required this.trackColor,
    required this.fillColor,
    this.barHeight = 4,
    this.hoverHeight = 6,
    this.edge = false,
  });

  final double value, barHeight, hoverHeight;
  final Color trackColor, fillColor;
  final ValueChanged<double> onChanged, onCommit;
  final bool edge;

  @override
  Widget build(BuildContext context) {
    return Scrubber(
      onChanged: onChanged,
      onCommit: onCommit,
      builder: (_, at, dragging) {
        final h = (at != null || dragging) ? hoverHeight : barHeight;
        final frac = (dragging && at != null ? at : value).clamp(0.0, 1.0);
        Widget bar(double width) {
          final track = Container(
            height: h,
            width: width,
            color: trackColor,
            alignment: Alignment.centerLeft,
            child: Container(width: width * frac, height: h, color: fillColor),
          );
          return edge ? track : clipShape(h / 2, child: track);
        }

        return SizedBox(
          height: math.max(h, 12),
          child: Align(
            alignment: edge ? Alignment.topLeft : Alignment.center,
            child: LayoutBuilder(builder: (_, box) => bar(box.maxWidth)),
          ),
        );
      },
    );
  }
}

class _AnimatedSkinVisibility extends StatelessWidget {
  const _AnimatedSkinVisibility({
    required this.visible,
    required this.axis,
    required this.child,
  });
  final bool visible;
  final Axis axis;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final dur = scaleDuration(const Duration(milliseconds: 320));
    return ClipRect(
      child: AnimatedSize(
        duration: dur,
        curve: Curves.easeInOutCubic,
        alignment: axis == Axis.horizontal
            ? Alignment.centerLeft
            : Alignment.topCenter,
        child: AnimatedOpacity(
          duration: dur,
          curve: Curves.easeInOutCubic,
          opacity: visible ? 1 : 0,
          child: IgnorePointer(ignoring: !visible, child: child),
        ),
      ),
    );
  }
}

/// Smoothly animates flex share, gap, clip, and opacity for `row`/`column` children
/// that declare `animate: true` alongside a `visible` expression, so sibling panels
/// glide cleanly (e.g., centering Now Playing art when a track has no lyrics) with zero overflow.
class _AnimatedSkinAxis extends StatefulWidget {
  const _AnimatedSkinAxis({
    required this.axis,
    required this.node,
    required this.app,
    required this.ctx,
    required this.slots,
    required this.item,
    required this.pal,
    required this.parentAxis,
  });

  final Axis axis;
  final ContainerNode node;
  final AppState app;
  final SkinContext ctx;
  final Map<String, WidgetBuilder> slots;
  final SkinItemData? item;
  final Palette pal;
  final Axis? parentAxis;

  @override
  State<_AnimatedSkinAxis> createState() => _AnimatedSkinAxisState();
}

class _AnimatedSkinAxisState extends State<_AnimatedSkinAxis>
    with TickerProviderStateMixin {
  final Map<int, AnimationController> _ctrls = {};
  final Map<int, double> _targets = {};

  bool _isAnimatedFlex(SkinNode c) =>
      c.style.animate && c.visible != null && c.style.flex != null;

  void _syncControllers({required bool initial}) {
    final kids = widget.node.children;
    final dur = scaleDuration(const Duration(milliseconds: 320));
    final keep = <int>{};
    for (var i = 0; i < kids.length; i++) {
      final c = kids[i];
      if (!_isAnimatedFlex(c)) continue;
      keep.add(i);
      final target = c.visible!.eval(widget.ctx) ? 1.0 : 0.0;
      final existing = _ctrls[i];
      if (existing == null) {
        _ctrls[i] = AnimationController(
          vsync: this,
          value: target,
          duration: dur,
        );
        _targets[i] = target;
      } else if (!initial && _targets[i] != target) {
        _targets[i] = target;
        if (dur == Duration.zero) {
          existing.value = target;
        } else {
          existing.animateTo(
            target,
            duration: dur,
            curve: Curves.easeInOutCubic,
          );
        }
      }
    }
    for (final k in _ctrls.keys.where((k) => !keep.contains(k)).toList()) {
      _ctrls.remove(k)?.dispose();
      _targets.remove(k);
    }
  }

  @override
  void initState() {
    super.initState();
    _syncControllers(initial: true);
  }

  @override
  void didUpdateWidget(covariant _AnimatedSkinAxis oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncControllers(initial: false);
  }

  @override
  void dispose() {
    for (final c in _ctrls.values) {
      c.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final horizontal = widget.axis == Axis.horizontal;
    final st = widget.node.style;
    final kids = widget.node.children;

    // Pre-build children once per parent build rather than every animation tick.
    var totalFullFlex = 0;
    var fullSlotCount = 0;
    final prebuilt = <int, Widget>{};
    for (var i = 0; i < kids.length; i++) {
      final c = kids[i];
      if (_isAnimatedFlex(c)) {
        totalFullFlex += c.style.flex!;
        fullSlotCount++;
        final inner = _renderNode(
          context,
          widget.app,
          c,
          widget.ctx,
          slots: widget.slots,
          item: widget.item,
          pal: widget.pal,
          parentAxis: null,
          ignoreVisible: true,
        );
        if (inner != null) prebuilt[i] = inner;
      } else {
        final w = _renderNode(
          context,
          widget.app,
          c,
          widget.ctx,
          slots: widget.slots,
          item: widget.item,
          pal: widget.pal,
          parentAxis: widget.axis,
        );
        if (w != null) {
          if (c.style.flex != null) totalFullFlex += c.style.flex!;
          fullSlotCount++;
          prebuilt[i] = w;
        }
      }
    }

    return AnimatedBuilder(
      animation: Listenable.merge(_ctrls.values),
      builder: (context, _) => LayoutBuilder(
        builder: (context, box) {
          final avail = horizontal ? box.maxWidth : box.maxHeight;
          final out = <Widget>[];
          var hasFlexChild = false;
          var hasPrev = false;

          void addGap(double factor) {
            if (!hasPrev || st.gap <= 0 || factor <= 0.001) return;
            final g = st.gap * factor;
            out.add(horizontal ? SizedBox(width: g) : SizedBox(height: g));
          }

          for (var i = 0; i < kids.length; i++) {
            final c = kids[i];
            final child = prebuilt[i];
            if (child == null) continue;
            if (_isAnimatedFlex(c)) {
              final t = _ctrls[i]?.value ?? 0.0;
              if (t <= 0.001) continue;
              final childFlex = c.style.flex!;
              addGap(t);
              hasFlexChild = true;
              hasPrev = true;
              if (t >= 0.999) {
                out.add(Expanded(flex: childFlex, child: child));
                continue;
              }
              final isVis = _targets[i] == 1.0;
              final fullExtent = avail.isFinite && totalFullFlex > 0
                  ? math.max(
                      0.0,
                      (avail - st.gap * math.max(0, fullSlotCount - 1)) *
                          (childFlex / totalFullFlex),
                    )
                  : null;
              final content = IgnorePointer(
                ignoring: !isVis,
                child: Opacity(
                  opacity: t.clamp(0.0, 1.0),
                  child: ClipRect(
                    child: fullExtent != null && fullExtent > 0
                        ? OverflowBox(
                            alignment: horizontal
                                ? Alignment.centerLeft
                                : Alignment.topCenter,
                            minWidth: horizontal ? fullExtent : null,
                            maxWidth: horizontal ? fullExtent : null,
                            minHeight: horizontal ? null : fullExtent,
                            maxHeight: horizontal ? null : fullExtent,
                            child: child,
                          )
                        : child,
                  ),
                ),
              );
              if (fullExtent != null) {
                final curExtent = fullExtent * t;
                out.add(
                  SizedBox(
                    width: horizontal ? curExtent : null,
                    height: horizontal ? null : curExtent,
                    child: content,
                  ),
                );
              } else {
                final effFlex = (childFlex * 100 * t).round().clamp(
                  1,
                  childFlex * 100,
                );
                out.add(Expanded(flex: effFlex, child: content));
              }
            } else {
              if (c.style.flex != null) hasFlexChild = true;
              addGap(1.0);
              hasPrev = true;
              out.add(child);
            }
          }

          return horizontal
              ? Row(
                  mainAxisSize:
                      (st.width != null ||
                          hasFlexChild ||
                          (widget.parentAxis == Axis.horizontal &&
                              st.flex != null))
                      ? MainAxisSize.max
                      : MainAxisSize.min,
                  mainAxisAlignment: _mainAlign(st.align),
                  crossAxisAlignment: _crossAlign(st.crossAlign),
                  children: out,
                )
              : Column(
                  mainAxisSize:
                      (st.height != null ||
                          hasFlexChild ||
                          (widget.parentAxis == Axis.vertical &&
                              st.flex != null))
                      ? MainAxisSize.max
                      : MainAxisSize.min,
                  mainAxisAlignment: _mainAlign(st.align),
                  crossAxisAlignment: _crossAlign(
                    st.crossAlign,
                    fallback: CrossAxisAlignment.start,
                  ),
                  children: out,
                );
        },
      ),
    );
  }
}

/// Unspoofable 15-second confirmation banner shown right after activating a new appearance.
/// Deliberately bypasses all skin tokens, custom fonts, and icon overrides so a malicious skin
/// cannot disguise the Keep / Revert controls, using hardcoded high-contrast built-in dark/light palettes.
class KeepAppearanceBanner extends StatelessWidget {
  const KeepAppearanceBanner({super.key});

  static const _darkBg = Color(0xFF1C1C1F);
  static const _darkBorder = Color(0x24FFFFFF);
  static const _darkInk = Color(0xFFF7F7F8);
  static const _darkMuted = Color(0xFFA1A1AA);
  static const _darkBtnBg = Color(0xFF2C2C32);
  static const _darkPrimaryBg = Color(0xFFD6B0FA);
  static const _darkPrimaryInk = Color(0xFF0B0B0D);
  static const _darkShadow = Color(0x88000000);

  static const _lightBg = Color(0xFFFFFFFF);
  static const _lightBorder = Color(0x1F0B0B0D);
  static const _lightInk = Color(0xFF0B0B0D);
  static const _lightMuted = Color(0xFF52525B);
  static const _lightBtnBg = Color(0xFFE4E4E7);
  static const _lightPrimaryBg = Color(0xFF0B0B0D);
  static const _lightPrimaryInk = Color(0xFFFFFFFF);
  static const _lightShadow = Color(0x26000000);

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    if (!app.confirmingAppearance) return const SizedBox.shrink();
    final l = context.l10n;
    final dark = P.dark;
    final bg = dark ? _darkBg : _lightBg;
    final border = dark ? _darkBorder : _lightBorder;
    final ink = dark ? _darkInk : _lightInk;
    final muted = dark ? _darkMuted : _lightMuted;
    final btnBg = dark ? _darkBtnBg : _lightBtnBg;
    final primaryBg = dark ? _darkPrimaryBg : _lightPrimaryBg;
    final primaryInk = dark ? _darkPrimaryInk : _lightPrimaryInk;
    final shadow = dark ? _darkShadow : _lightShadow;

    return Align(
      alignment: Alignment.topCenter,
      child: Padding(
        padding: const EdgeInsets.only(top: 16),
        child: Container(
          constraints: const BoxConstraints(maxWidth: 540),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
          decoration: ShapeDecoration(
            color: bg,
            shape: RoundedSuperellipseBorder(
              borderRadius: BorderRadius.circular(18),
              side: BorderSide(color: border),
            ),
            shadows: [
              BoxShadow(
                color: shadow,
                blurRadius: 32,
                offset: const Offset(0, 12),
              ),
            ],
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l.appearanceKeepTitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontFamily: 'Archivo',
                        fontSize: 14,
                        fontWeight: FontWeight.w700,
                        color: ink,
                        decoration: TextDecoration.none,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      l.appearanceKeepMessage(app.pendingKeepSeconds),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontFamily: 'Archivo',
                        fontSize: 12,
                        fontWeight: FontWeight.w500,
                        color: muted,
                        decoration: TextDecoration.none,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 16),
              GestureDetector(
                onTap: () => app.revertAppearance(),
                child: MouseRegion(
                  cursor: SystemMouseCursors.click,
                  child: Container(
                    height: 32,
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    alignment: Alignment.center,
                    decoration: ShapeDecoration(
                      color: btnBg,
                      shape: RoundedSuperellipseBorder(
                        borderRadius: BorderRadius.circular(16),
                      ),
                    ),
                    child: Text(
                      l.appearanceRevertAction,
                      style: TextStyle(
                        fontFamily: 'Archivo',
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                        color: ink,
                        decoration: TextDecoration.none,
                      ),
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 8),
              GestureDetector(
                onTap: app.keepAppearance,
                child: MouseRegion(
                  cursor: SystemMouseCursors.click,
                  child: Container(
                    height: 32,
                    padding: const EdgeInsets.symmetric(horizontal: 14),
                    alignment: Alignment.center,
                    decoration: ShapeDecoration(
                      color: primaryBg,
                      shape: RoundedSuperellipseBorder(
                        borderRadius: BorderRadius.circular(16),
                      ),
                    ),
                    child: Text(
                      l.appearanceKeepAction,
                      style: TextStyle(
                        fontFamily: 'Archivo',
                        fontSize: 13,
                        fontWeight: FontWeight.w700,
                        color: primaryInk,
                        decoration: TextDecoration.none,
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
