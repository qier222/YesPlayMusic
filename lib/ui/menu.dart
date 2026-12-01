// Common widgets: context menus.

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../theme.dart';
import 'modal_depth.dart';
import 'icons.dart';
import 'scroll_edge_fade.dart';
import 'tap.dart';

// ───────────── Context menu ─────────────

class MenuItem {
  const MenuItem(
    this.icon,
    this.label, {
    this.onTap,
    this.enabled = true,
    this.danger = false,
    this.sub,
    this.subGroups,
    this.checked = false,
    this.subSplit = true,
    this.subLoad,
    this.id,
  });
  final String icon;
  final String label;
  final VoidCallback? onTap;
  final bool enabled;
  final bool danger;
  final List<MenuItem>? sub;

  /// A grouped submenu with dividers between groups. When set, [sub] / [subSplit] are ignored.
  final List<List<MenuItem>>? subGroups;
  final bool checked;

  /// Draws a divider between a submenu's first item and the rest ("New playlist" and existing playlists).
  final bool subSplit;

  /// Submenus only known after a wait (e.g. the user's playlists) show "Loading…" on hover.
  final Future<List<MenuItem>> Function()? subLoad;

  /// Name of a built-in item, which plugins can use to hide it (see [MenuSpec.more]).
  final String? id;

  bool get hasSub => sub != null || subGroups != null || subLoad != null;
}

/// Late menu additions: groups to insert and item ids to hide.
typedef MenuMore = ({List<List<MenuItem>> groups, Set<String> hide});

class MenuSpec {
  const MenuSpec({
    this.title,
    this.subtitle,
    this.cover,
    this.round = false,
    required this.groups,
    this.more,
    this.moreAt,
  });
  final String? title, subtitle, cover;
  final bool round;
  final List<List<MenuItem>> groups;

  /// Items known only a little later (e.g. plugin-defined ones), inserted before group [moreAt] when they arrive
  /// (last by default). Nothing is added on error or when empty.
  final Future<MenuMore>? more;
  final int? moreAt;
}

/// The element that opened the current menu (the right-clicked row). It keeps its hover style while the menu is open.
final menuOwner = ValueNotifier<Object?>(null);

OverlayEntry? _menuEntry;
final _menuLease = AppModalLease();

void closeMenu() {
  _menuEntry?.remove();
  _menuEntry = null;
  _menuLease.release();
  menuOwner.value = null;
}

/// [above]: open the menu above [global] (for buttons on the bottom player bar).
void showMenu(
  BuildContext context,
  Offset global,
  MenuSpec spec, {
  bool above = false,
}) {
  closeMenu();
  final overlay = Overlay.of(context, rootOverlay: true);
  _menuLease.acquire();
  _menuEntry = OverlayEntry(
    builder: (_) => _MenuLayer(at: global, spec: spec, above: above),
  );
  overlay.insert(_menuEntry!);
}

// Open menu panels (main and submenus) register here so the backdrop can tell
// a click inside a panel from a click outside (see _MenuLayer).
final _panels = <_MenuPanelState>[];

class _MenuLayer extends StatelessWidget {
  const _MenuLayer({required this.at, required this.spec, this.above = false});
  final Offset at;
  final MenuSpec spec;
  final bool above;

  // A click anywhere hits this full-size backdrop too (hit tests collect every
  // overlapping render box, and a Listener never contests the gesture arena),
  // so it must ignore presses that land inside a menu panel: closing on pointer
  // down would unmount the row before the tap's pointer up arrives.
  static void _closeIfOutsidePanels(PointerDownEvent e) {
    for (final panel in _panels) {
      final box = panel.context.findRenderObject() as RenderBox?;
      if (box != null && box.hasSize) {
        final rect = box.localToGlobal(Offset.zero) & box.size;
        if (rect.contains(e.position)) return;
      }
    }
    closeMenu();
  }

  @override
  Widget build(BuildContext context) {
    final size = MediaQuery.sizeOf(context);
    return Stack(
      children: [
        Positioned.fill(
          child: Listener(
            behavior: HitTestBehavior.opaque,
            onPointerDown: _closeIfOutsidePanels,
          ),
        ),
        CustomSingleChildLayout(
          delegate: _MenuPos(at, size, above: above),
          child: Shortcuts(
            shortcuts: const {
              SingleActivator(LogicalKeyboardKey.escape): DismissIntent(),
            },
            child: Actions(
              actions: {
                DismissIntent: CallbackAction<DismissIntent>(
                  onInvoke: (_) => closeMenu(),
                ),
              },
              child: Focus(
                autofocus: true,
                child: _MenuPanel(spec: spec, origin: at),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _MenuPos extends SingleChildLayoutDelegate {
  _MenuPos(this.at, this.size, {this.above = false});
  final Offset at;
  final Size size;
  final bool above;

  @override
  BoxConstraints getConstraintsForChild(BoxConstraints c) =>
      BoxConstraints.loose(size);

  @override
  Offset getPositionForChild(Size s, Size child) {
    var x = at.dx + 2;
    var y = above ? at.dy - child.height - 2 : at.dy + 2;
    if (x + child.width > size.width - 8) x = at.dx - child.width - 2;
    if (y < 8) y = 8;
    if (y + child.height > size.height - 8) {
      y = (size.height - 8 - child.height).clamp(8, double.infinity);
    }
    return Offset(x, y);
  }

  @override
  bool shouldRelayout(_MenuPos old) =>
      old.at != at || old.size != size || old.above != above;
}

/// Fallback delay before switching submenu when the pointer pauses inside the safe triangle.
@visibleForTesting
const kSubmenuSafeTriangleTimeout = Duration(milliseconds: 280);

/// Vertical padding (in logical pixels) added to the submenu's main-menu-facing edge
/// when building the safe triangle, reducing sensitivity to edge jitter.
@visibleForTesting
const kSubmenuSafeTriangleEdgePadding = 8.0;

/// Horizontal retreat threshold (in logical pixels) away from the submenu that
/// cancels safe-triangle protection immediately.
@visibleForTesting
const kSubmenuRetreatThreshold = 6.0;

/// Vertical drift threshold (in logical pixels) without horizontal progress
/// toward the submenu that cancels safe-triangle protection immediately.
@visibleForTesting
const kSubmenuVerticalDriftThreshold = 18.0;

/// Returns whether [point] lies inside (or on the boundary of) triangle ([a], [b], [c])
/// using the cross-product same-side test.
@visibleForTesting
bool pointInTriangle(Offset point, Offset a, Offset b, Offset c) {
  double sign(Offset p1, Offset p2, Offset p3) =>
      (p1.dx - p3.dx) * (p2.dy - p3.dy) - (p2.dx - p3.dx) * (p1.dy - p3.dy);

  if (sign(a, b, c) == 0) return false;

  final d1 = sign(point, a, b);
  final d2 = sign(point, b, c);
  final d3 = sign(point, c, a);

  final hasNeg = d1 < 0 || d2 < 0 || d3 < 0;
  final hasPos = d1 > 0 || d2 > 0 || d3 > 0;
  return !(hasNeg && hasPos);
}

/// Returns whether [point] lies within the safe triangle formed by [anchor] and
/// the main-menu-facing vertical edge of [subRect] (padded vertically by [edgePadding]).
@visibleForTesting
bool isInSubmenuSafeTriangle({
  required Offset anchor,
  required Offset point,
  required Rect subRect,
  required bool opensLeft,
  double edgePadding = kSubmenuSafeTriangleEdgePadding,
}) {
  if (subRect.isEmpty) return false;
  final edgeX = opensLeft ? subRect.right : subRect.left;
  if (opensLeft) {
    if (anchor.dx <= edgeX || point.dx >= anchor.dx) return false;
  } else {
    if (anchor.dx >= edgeX || point.dx <= anchor.dx) return false;
  }
  final topCorner = Offset(edgeX, subRect.top - edgePadding);
  final bottomCorner = Offset(edgeX, subRect.bottom + edgePadding);
  return pointInTriangle(point, anchor, topCorner, bottomCorner);
}

/// Returns whether a pointer at [point] is still making acceptable progress
/// toward the submenu, given the furthest horizontal coordinate [furthestX]
/// reached toward the submenu and the last position [lastProgressPos] where
/// horizontal progress was made.
@visibleForTesting
bool isProgressingTowardSubmenu({
  required Offset point,
  required double furthestX,
  required Offset lastProgressPos,
  required bool opensLeft,
  double retreatThreshold = kSubmenuRetreatThreshold,
  double verticalDriftThreshold = kSubmenuVerticalDriftThreshold,
}) {
  final retreated = opensLeft
      ? point.dx - furthestX > retreatThreshold
      : furthestX - point.dx > retreatThreshold;
  if (retreated) return false;

  final madeHorizontalProgress = opensLeft
      ? point.dx < furthestX
      : point.dx > furthestX;
  if (!madeHorizontalProgress &&
      (point.dy - lastProgressPos.dy).abs() > verticalDriftThreshold) {
    return false;
  }
  return true;
}

class _MenuPanel extends StatefulWidget {
  const _MenuPanel({
    required this.spec,
    required this.origin,
    this.isSub = false,
    this.maxHeight,
  });
  final MenuSpec spec;
  final Offset origin;
  final bool isSub;
  final double? maxHeight;

  @override
  State<_MenuPanel> createState() => _MenuPanelState();
}

class _MenuPanelState extends State<_MenuPanel> {
  int? _subOpen;
  final _links = <int, LayerLink>{};
  final _subKeys = <int, GlobalKey<_SubMenuHostState>>{};
  List<List<MenuItem>> _more = const [];
  Set<String> _hide = const {};

  // Safe triangle tracking for diagonal pointer movement toward an open submenu.
  Offset? _anchor;
  Offset? _lastPos;
  bool _hasPending = false;
  int? _pendingSub;
  double? _furthestX;
  Offset? _lastProgressPos;
  Timer? _switchTimer;

  @override
  void initState() {
    super.initState();
    _panels.add(this);
    widget.spec.more?.then((m) {
      if (!mounted) return;
      setState(() {
        _more = m.groups.where((x) => x.isNotEmpty).toList();
        _hide = m.hide;
      });
    }, onError: (Object _) {});
  }

  @override
  void dispose() {
    _panels.remove(this);
    _cancelPending();
    super.dispose();
  }

  void _cancelPending() {
    _switchTimer?.cancel();
    _switchTimer = null;
    _hasPending = false;
    _pendingSub = null;
    _furthestX = null;
    _lastProgressPos = null;
  }

  void _restartSwitchTimer() {
    _switchTimer?.cancel();
    _switchTimer = Timer(kSubmenuSafeTriangleTimeout, _commitPending);
  }

  void _switchSubOpen(int? next, {Offset? anchor}) {
    _cancelPending();
    _anchor = anchor;
    if (_subOpen != next) {
      setState(() => _subOpen = next);
    }
  }

  void _commitPending() {
    if (!mounted || !_hasPending) return;
    final next = _pendingSub;
    _switchSubOpen(next, anchor: next != null ? _lastPos : null);
  }

  void _handleSubEnter() {
    _cancelPending();
    _anchor = null;
  }

  void _handleRowEnter(int i, bool hasSub, Offset pos) {
    _lastPos = pos;
    if (_subOpen == i) {
      _cancelPending();
      _anchor = pos;
      return;
    }
    final targetSub = hasSub ? i : null;
    if (_subOpen == null) {
      _switchSubOpen(targetSub, anchor: hasSub ? pos : null);
      return;
    }
    final geo = _subKeys[_subOpen]?.currentState?.submenuGeometry;
    if (geo != null &&
        _anchor != null &&
        isInSubmenuSafeTriangle(
          anchor: _anchor!,
          point: pos,
          subRect: geo.rect,
          opensLeft: geo.opensLeft,
        )) {
      if (_hasPending) {
        if (!isProgressingTowardSubmenu(
          point: pos,
          furthestX: _furthestX!,
          lastProgressPos: _lastProgressPos!,
          opensLeft: geo.opensLeft,
        )) {
          _switchSubOpen(targetSub, anchor: hasSub ? pos : null);
          return;
        }
        _pendingSub = targetSub;
        final madeProgress = geo.opensLeft
            ? pos.dx < _furthestX!
            : pos.dx > _furthestX!;
        if (madeProgress) {
          _furthestX = pos.dx;
          _lastProgressPos = pos;
          _restartSwitchTimer();
        }
      } else {
        _hasPending = true;
        _pendingSub = targetSub;
        _furthestX = pos.dx;
        _lastProgressPos = pos;
        _restartSwitchTimer();
      }
      return;
    }
    _switchSubOpen(targetSub, anchor: hasSub ? pos : null);
  }

  void _handleRowHover(int i, Offset pos) {
    _lastPos = pos;
    if (_subOpen == i) {
      _cancelPending();
      _anchor = pos;
      return;
    }
    if (_hasPending) {
      _handlePendingMove(pos);
    }
  }

  void _handlePendingMove(Offset pos) {
    _lastPos = pos;
    if (!_hasPending || _subOpen == null) return;
    final geo = _subKeys[_subOpen]?.currentState?.submenuGeometry;
    if (geo == null || _anchor == null) {
      _commitPending();
      return;
    }
    if (!isInSubmenuSafeTriangle(
          anchor: _anchor!,
          point: pos,
          subRect: geo.rect,
          opensLeft: geo.opensLeft,
        ) ||
        !isProgressingTowardSubmenu(
          point: pos,
          furthestX: _furthestX!,
          lastProgressPos: _lastProgressPos!,
          opensLeft: geo.opensLeft,
        )) {
      _commitPending();
      return;
    }
    final madeProgress = geo.opensLeft
        ? pos.dx < _furthestX!
        : pos.dx > _furthestX!;
    if (madeProgress) {
      _furthestX = pos.dx;
      _lastProgressPos = pos;
      _restartSwitchTimer();
    }
  }

  @override
  Widget build(BuildContext context) {
    final base = [
      for (final g in widget.spec.groups)
        g.where((i) => i.id == null || !_hide.contains(i.id)).toList(),
    ].where((g) => g.isNotEmpty).toList();
    final at = (widget.spec.moreAt ?? base.length).clamp(0, base.length);
    final groups = [...base.take(at), ..._more, ...base.skip(at)];
    final spec = widget.spec;
    var idx = 0;
    final children = <Widget>[];
    if (spec.title != null) {
      children.add(
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 16, 12, 12),
          child: Row(
            children: [
              if (spec.cover != null)
                Cover(spec.cover!, w: 36, h: 36, r: spec.round ? 18 : 6),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    tx(spec.title!, 14, w: w700),
                    const SizedBox(height: 3),
                    tx(spec.subtitle ?? '', 12, w: w500, c: P.muted),
                  ],
                ),
              ),
            ],
          ),
        ),
      );
    }
    for (var g = 0; g < groups.length; g++) {
      if (g > 0 || spec.title != null) {
        children.add(
          Container(
            height: 1,
            margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
            color: P.line,
          ),
        );
      }
      for (final item in groups[g]) {
        final i = idx++;
        final link = _links.putIfAbsent(i, LayerLink.new);
        final subKey = item.hasSub
            ? _subKeys.putIfAbsent(i, GlobalKey<_SubMenuHostState>.new)
            : null;
        children.add(
          _MenuRow(
            item: item,
            link: link,
            subKey: subKey,
            subOpen: _subOpen == i,
            onPointerEnter: (pos) => _handleRowEnter(i, item.hasSub, pos),
            onPointerHover: (pos) => _handleRowHover(i, pos),
            onSubEnter: item.hasSub ? _handleSubEnter : null,
          ),
        );
      }
    }
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: const Duration(milliseconds: 160),
      curve: Curves.easeOutCubic,
      builder: (_, t, child) => Opacity(
        opacity: t,
        child: Transform.scale(
          scale: 0.96 + 0.04 * t,
          alignment: Alignment.topLeft,
          child: child,
        ),
      ),
      child: MouseRegion(
        opaque: false,
        onHover: (e) {
          if (_hasPending) _handlePendingMove(e.position);
        },
        child: Container(
          width: 248,
          constraints: BoxConstraints(
            maxHeight:
                (widget.maxHeight ?? MediaQuery.sizeOf(context).height - 16)
                    .clamp(0.0, double.infinity),
          ),
          padding: const EdgeInsets.symmetric(vertical: 6),
          decoration: squircle(
            14,
            color: P.dark ? const Color(0xFF17171A) : white,
            side: BorderSide(color: P.dark ? wa(0.08) : ba(0.08)),
            shadows: [
              BoxShadow(
                color: ba(P.dark ? 0.5 : 0.18),
                blurRadius: 32,
                offset: const Offset(0, 12),
              ),
            ],
          ),
          child: ScrollEdgeFade(
            fadeSize: 16,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: children,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _MenuRow extends StatelessWidget {
  const _MenuRow({
    required this.item,
    required this.link,
    required this.subOpen,
    required this.onPointerEnter,
    required this.onPointerHover,
    this.subKey,
    this.onSubEnter,
  });
  final MenuItem item;
  final LayerLink link;
  final GlobalKey<_SubMenuHostState>? subKey;
  final bool subOpen;
  final ValueChanged<Offset> onPointerEnter;
  final ValueChanged<Offset> onPointerHover;
  final VoidCallback? onSubEnter;

  @override
  Widget build(BuildContext context) {
    final enabled = item.enabled;
    final col = !enabled ? P.faint : (item.danger ? heart : P.ink);
    final icol = !enabled ? P.faint : (item.danger ? heart : P.muted);
    Widget row = Tap(
      onTap: !enabled || item.hasSub
          ? null
          : () {
              closeMenu();
              item.onTap?.call();
            },
      builder: (_, h, _) => AnimatedContainer(
        duration: const Duration(milliseconds: 80),
        height: 34,
        margin: const EdgeInsets.symmetric(horizontal: 6),
        padding: const EdgeInsets.symmetric(horizontal: 10),
        decoration: squircle(
          8,
          color: enabled && (h || subOpen)
              ? (P.dark ? const Color(0xFF232327) : P.surface)
              : const Color(0x00000000),
        ),
        child: Row(
          children: [
            // No space reserved when the icon is null (e.g. radio menus that only use a check for selection)
            if (item.icon.isNotEmpty) ...[
              Ico(item.icon, size: 20, color: icol),
              const SizedBox(width: 10),
            ],
            Expanded(
              child: tx(item.label, 14, w: w600, c: col),
            ),
            if (item.hasSub) Ico('chevron-right', size: 16, color: P.faint),
            if (item.checked) Ico('check', size: 16, color: accent),
          ],
        ),
      ),
    );
    if (enabled) {
      row = MouseRegion(
        opaque: false,
        onEnter: (e) => onPointerEnter(e.position),
        onHover: (e) => onPointerHover(e.position),
        child: row,
      );
    }
    if (!item.hasSub) return row;
    return CompositedTransformTarget(
      link: link,
      child: _SubMenuHost(
        key: subKey,
        link: link,
        open: subOpen,
        items: item.sub ?? const [],
        groups: item.subGroups,
        load: item.subLoad,
        split: item.subSplit,
        onSubEnter: onSubEnter,
        child: row,
      ),
    );
  }
}

class _SubMenuHost extends StatefulWidget {
  const _SubMenuHost({
    super.key,
    required this.link,
    required this.open,
    required this.items,
    required this.child,
    this.split = true,
    this.groups,
    this.load,
    this.onSubEnter,
  });
  final LayerLink link;
  final bool open, split;
  final List<MenuItem> items;
  final List<List<MenuItem>>? groups;
  final Future<List<MenuItem>> Function()? load;
  final VoidCallback? onSubEnter;
  final Widget child;

  @override
  State<_SubMenuHost> createState() => _SubMenuHostState();
}

class _SubMenuHostState extends State<_SubMenuHost> {
  final _ctrl = OverlayPortalController();
  final _panelKey = GlobalKey();
  Future<List<MenuItem>>? _loading;
  bool _left = false, _up = false;
  double? _maxH;

  ({Rect rect, bool opensLeft})? get submenuGeometry {
    if (!_ctrl.isShowing) return null;
    final box = _panelKey.currentContext?.findRenderObject() as RenderBox?;
    if (box == null || !box.hasSize) return null;
    final rect = MatrixUtils.transformRect(
      box.getTransformTo(null),
      Offset.zero & box.size,
    );
    return (rect: rect, opensLeft: _left);
  }

  @override
  void didUpdateWidget(covariant _SubMenuHost oldWidget) {
    super.didUpdateWidget(oldWidget);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      if (widget.open && !_ctrl.isShowing) {
        // No room on the right (e.g. the menu is at the right edge): open to the left
        final box = context.findRenderObject() as RenderBox?;
        if (box != null && box.hasSize) {
          final at = box.localToGlobal(Offset.zero);
          final screen = MediaQuery.sizeOf(context);
          _left = at.dx + box.size.width + 10 + 248 + 8 > screen.width;
          // No room below (e.g. the menu is at the bottom): open upwards, bottom aligned with this row.
          // Cap height to the available space on whichever side has more room so long submenus scroll inside the viewport.
          final g = widget.groups;
          final rows = g == null
              ? widget.items.length
              : g.fold(0, (n, x) => n + x.length);
          final h = 12 + rows * 34 + (g == null ? 0 : (g.length - 1) * 9);
          final below = (screen.height - 8 - (at.dy - 6)).clamp(
            0.0,
            screen.height - 16,
          );
          final above = (at.dy + box.size.height + 6 - 8).clamp(
            0.0,
            screen.height - 16,
          );
          if (h <= below) {
            _up = false;
            _maxH = below;
          } else if (above > below) {
            _up = true;
            _maxH = above;
          } else {
            _up = false;
            _maxH = below;
          }
        }
        _ctrl.show();
      }
      if (!widget.open && _ctrl.isShowing) _ctrl.hide();
    });
  }

  @override
  Widget build(BuildContext context) {
    return OverlayPortal(
      controller: _ctrl,
      overlayChildBuilder: (_) => Align(
        alignment: Alignment.topLeft,
        child: CompositedTransformFollower(
          link: widget.link,
          targetAnchor: Alignment(_left ? -1 : 1, _up ? 1 : -1),
          followerAnchor: Alignment(_left ? 1 : -1, _up ? 1 : -1),
          offset: Offset(_left ? -10 : 10, _up ? 6 : -6),
          child: MouseRegion(
            key: _panelKey,
            onEnter: (_) => widget.onSubEnter?.call(),
            child: widget.load == null
                ? _panel(widget.items)
                : FutureBuilder<List<MenuItem>>(
                    future: _loading ??= widget.load!(),
                    builder: (_, snap) => _panel(
                      snap.hasData
                          ? snap.data!
                          : [
                              MenuItem(
                                '',
                                snap.hasError
                                    ? context.l10n.stateCouldNotLoad
                                    : context.l10n.stateLoading,
                              ),
                            ],
                    ),
                  ),
          ),
        ),
      ),
      child: widget.child,
    );
  }

  Widget _panel(List<MenuItem> items) => _MenuPanel(
    spec: MenuSpec(
      groups: widget.groups != null && widget.load == null
          ? widget.groups!
          : widget.split && items.length > 1
          ? [items.take(1).toList(), items.skip(1).toList()]
          : [items],
    ),
    origin: Offset.zero,
    isSub: true,
    maxHeight: _maxH,
  );
}
