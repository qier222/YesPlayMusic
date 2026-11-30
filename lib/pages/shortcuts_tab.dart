import 'dart:io';
import 'dart:ui' show PathMetric;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../shortcuts.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import '../ui/modal_depth.dart';

/// Settings → Shortcuts tab: global toggle, 3-column customizable shortcut table,
/// anchored popover editor, and media keys card.
class ShortcutsTab extends StatefulWidget {
  const ShortcutsTab({
    super.key,
    required this.supportsMediaKeys,
    @visibleForTesting this.isMacOverride,
  });

  final bool supportsMediaKeys;
  final bool? isMacOverride;

  @override
  State<ShortcutsTab> createState() => _ShortcutsTabState();
}

class _ShortcutsTabState extends State<ShortcutsTab> {
  OverlayEntry? _popoverEntry;
  final _popoverLease = AppModalLease();
  (ShortcutScope, ShortcutAction)? _editing;
  AppState? _app;

  bool get _isMac => widget.isMacOverride ?? Platform.isMacOS;

  @override
  void dispose() {
    _closePopover(notify: false);
    super.dispose();
  }

  void _closePopover({bool notify = true}) {
    _popoverEntry?.remove();
    _popoverEntry = null;
    _popoverLease.release();
    _app?.editingShortcut = false;
    if (_editing != null) {
      _editing = null;
      if (notify && mounted) setState(() {});
    }
  }

  void _openEditor(
    BuildContext slotContext,
    AppState app,
    ShortcutScope scope,
    ShortcutAction action,
  ) {
    _closePopover(notify: false);
    final box = slotContext.findRenderObject() as RenderBox?;
    if (box == null || !box.hasSize) return;
    final origin = box.localToGlobal(Offset.zero);
    final anchorRect = origin & box.size;

    _app = app;
    app.editingShortcut = true;
    setState(() => _editing = (scope, action));

    final overlay = Overlay.of(context, rootOverlay: true);
    _popoverLease.acquire();
    _popoverEntry = OverlayEntry(
      builder: (_) => _ShortcutEditorOverlay(
        anchorRect: anchorRect,
        app: app,
        scope: scope,
        action: action,
        isMac: _isMac,
        onClose: _closePopover,
      ),
    );
    overlay.insert(_popoverEntry!);
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final cfg = app.shortcuts;

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 664,
          child: FadeIn(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                // Header: title + Reset Defaults button
                Row(
                  children: [
                    Expanded(
                      child: tx(l.settingsShortcuts, 20, w: w700, f: F.semi),
                    ),
                    Btn(
                      key: const ValueKey('shortcuts-reset-defaults'),
                      label: l.shortcutResetDefaults,
                      size: BtnSize.s,
                      kind: BtnKind.secondary,
                      onTap: () {
                        _closePopover();
                        app.resetShortcuts();
                      },
                    ),
                  ],
                ),
                const SizedBox(height: 10),
                // Global toggle card
                Container(
                  width: double.infinity,
                  height: 68,
                  padding: const EdgeInsets.symmetric(horizontal: 24),
                  decoration: squircle(24, color: P.surface),
                  child: Row(
                    children: [
                      Expanded(
                        child: tx(
                          l.shortcutEnableGlobal,
                          15,
                          w: w600,
                          c: P.ink,
                        ),
                      ),
                      Toggle(
                        key: const ValueKey('shortcuts-global-toggle'),
                        value: cfg.globalEnabled,
                        onChanged: (on) {
                          if (!on && _editing?.$1 == ShortcutScope.global) {
                            _closePopover();
                          }
                          app.setGlobalShortcutsEnabled(on);
                        },
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                // Main 3-column shortcut table card
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.fromLTRB(24, 6, 24, 6),
                  decoration: squircle(24, color: P.surface),
                  child: Column(
                    children: [
                      SizedBox(
                        height: 40,
                        child: Row(
                          children: [
                            Expanded(
                              child: tx(
                                l.shortcutColumnAction,
                                12,
                                w: w600,
                                c: P.faint,
                              ),
                            ),
                            SizedBox(
                              width: 196,
                              child: tx(
                                l.shortcutScopeApp,
                                12,
                                w: w600,
                                c: P.faint,
                              ),
                            ),
                            SizedBox(
                              width: 196,
                              child: tx(
                                l.shortcutScopeGlobal,
                                12,
                                w: w600,
                                c: P.faint,
                              ),
                            ),
                          ],
                        ),
                      ),
                      Container(height: 1, color: P.line),
                      for (final (i, action)
                          in ShortcutAction.values.indexed) ...[
                        if (i > 0) Container(height: 1, color: P.line),
                        SizedBox(
                          height: 56,
                          child: Row(
                            children: [
                              Expanded(
                                child: tx(
                                  action.label(l),
                                  14,
                                  w: w600,
                                  c: P.ink,
                                ),
                              ),
                              SizedBox(
                                width: 196,
                                child: Align(
                                  alignment: Alignment.centerLeft,
                                  child: Builder(
                                    builder: (slotCtx) => _ShortcutSlot(
                                      key: ValueKey('slot-app-${action.id}'),
                                      binding: cfg.appBindings[action],
                                      isMac: _isMac,
                                      enabled: true,
                                      editing:
                                          _editing ==
                                          (ShortcutScope.app, action),
                                      onTap: () => _openEditor(
                                        slotCtx,
                                        app,
                                        ShortcutScope.app,
                                        action,
                                      ),
                                      onClear: () => app.setShortcutBinding(
                                        ShortcutScope.app,
                                        action,
                                        null,
                                      ),
                                    ),
                                  ),
                                ),
                              ),
                              SizedBox(
                                width: 196,
                                child: Align(
                                  alignment: Alignment.centerLeft,
                                  child: Builder(
                                    builder: (slotCtx) => _ShortcutSlot(
                                      key: ValueKey('slot-global-${action.id}'),
                                      binding: cfg.globalBindings[action],
                                      isMac: _isMac,
                                      enabled: cfg.globalEnabled,
                                      editing:
                                          _editing ==
                                          (ShortcutScope.global, action),
                                      onTap: () => _openEditor(
                                        slotCtx,
                                        app,
                                        ShortcutScope.global,
                                        action,
                                      ),
                                      onClear: () => app.setShortcutBinding(
                                        ShortcutScope.global,
                                        action,
                                        null,
                                      ),
                                    ),
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
        if (widget.supportsMediaKeys) ...[
          const SizedBox(width: 24),
          SizedBox(
            width: 360,
            child: FadeIn(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  tx(l.shortcutGroupMediaKeys, 20, w: w700, f: F.semi),
                  const SizedBox(height: 10),
                  Container(
                    width: double.infinity,
                    height: 68,
                    padding: const EdgeInsets.symmetric(horizontal: 24),
                    decoration: squircle(24, color: P.surface),
                    child: Row(
                      children: [
                        Expanded(
                          child: tx(
                            l.shortcutMediaKeysLabel,
                            14,
                            w: w600,
                            c: P.ink,
                          ),
                        ),
                        const SizedBox(width: 12),
                        const _IconKeycapRow(['previous', 'play', 'next']),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ],
    );
  }
}

/// Interactive slot cell in the shortcuts table: shows bound keycaps (with hover `×`
/// clear button), dashed "Unset" slot, active accent ring while editing, or dimmed
/// non-interactive state when global shortcuts are disabled.
class _ShortcutSlot extends StatefulWidget {
  const _ShortcutSlot({
    super.key,
    required this.binding,
    required this.isMac,
    required this.enabled,
    required this.editing,
    required this.onTap,
    required this.onClear,
  });

  final KeyBinding? binding;
  final bool isMac;
  final bool enabled;
  final bool editing;
  final VoidCallback onTap;
  final VoidCallback onClear;

  @override
  State<_ShortcutSlot> createState() => _ShortcutSlotState();
}

class _ShortcutSlotState extends State<_ShortcutSlot> {
  bool _hovered = false;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final b = widget.binding;

    Widget content;
    if (b == null) {
      // Unset dashed slot
      final borderColor = widget.editing
          ? accent
          : (_hovered && widget.enabled
                ? (P.dark ? wa(0.28) : ba(0.22))
                : (P.dark ? wa(0.14) : ba(0.12)));
      content = CustomPaint(
        painter: _DashedRRectPainter(
          color: borderColor,
          radius: 8,
          strokeWidth: widget.editing ? 1.5 : 1,
        ),
        child: Container(
          height: 28,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          alignment: Alignment.center,
          decoration: widget.editing
              ? squircle(8, color: accent.withValues(alpha: 0.10))
              : null,
          child: tx(
            l.shortcutUnset,
            12,
            w: w600,
            c: widget.editing
                ? accent
                : (_hovered && widget.enabled ? P.muted : P.faint),
          ),
        ),
      );
    } else {
      final labels = b.keycapLabels(l, mac: widget.isMac);
      final showHoverBg = widget.enabled && _hovered && !widget.editing;
      content = AnimatedContainer(
        duration: fast,
        padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 5),
        decoration: widget.editing
            ? squircle(
                10,
                color: accent.withValues(alpha: 0.10),
                side: BorderSide(color: accent, width: 1.5),
              )
            : (showHoverBg
                  ? squircle(10, color: P.dark ? wa(0.06) : ba(0.05))
                  : null),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            _KeycapRow(labels),
            if (showHoverBg) ...[
              const SizedBox(width: 8),
              Tap(
                key: ValueKey('clear-${widget.key}'),
                onTap: widget.onClear,
                builder: (_, h, _) => Container(
                  width: 18,
                  height: 18,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: h ? (P.dark ? wa(0.12) : ba(0.10)) : null,
                    shape: BoxShape.circle,
                  ),
                  child: Ico('close', size: 12, color: h ? P.ink : P.muted),
                ),
              ),
            ],
          ],
        ),
      );
    }

    if (!widget.enabled) {
      return IgnorePointer(child: Opacity(opacity: 0.35, child: content));
    }

    return MouseRegion(
      cursor: SystemMouseCursors.click,
      onEnter: (_) => setState(() => _hovered = true),
      onExit: (_) => setState(() => _hovered = false),
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: widget.onTap,
        child: content,
      ),
    );
  }
}

/// Small keycaps used in table rows.
class _KeycapRow extends StatelessWidget {
  const _KeycapRow(this.labels);
  final List<String> labels;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (final (i, k) in labels.indexed) ...[
          if (i > 0) const SizedBox(width: 5),
          _Keycap(k),
        ],
      ],
    );
  }
}

class _Keycap extends StatelessWidget {
  const _Keycap(this.label);
  final String label;

  @override
  Widget build(BuildContext context) {
    final single = label.characters.length == 1;
    return Container(
      height: 26,
      width: single ? 26 : null,
      padding: single
          ? EdgeInsets.zero
          : const EdgeInsets.symmetric(horizontal: 8),
      alignment: Alignment.center,
      decoration: squircle(
        7,
        color: P.dark ? const Color(0xFF232328) : P.raised,
        side: BorderSide(color: P.dark ? wa(0.08) : ba(0.06)),
      ),
      child: tx(label, single ? 13 : 12, w: w600, c: P.ink),
    );
  }
}

class _IconKeycapRow extends StatelessWidget {
  const _IconKeycapRow(this.icons);
  final List<String> icons;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (final (i, icon) in icons.indexed) ...[
          if (i > 0) const SizedBox(width: 6),
          Container(
            width: 26,
            height: 26,
            alignment: Alignment.center,
            decoration: squircle(
              7,
              color: P.dark ? const Color(0xFF232328) : P.raised,
              side: BorderSide(color: P.dark ? wa(0.08) : ba(0.06)),
            ),
            child: Ico(icon, size: 15, color: P.ink),
          ),
        ],
      ],
    );
  }
}

class _DashedRRectPainter extends CustomPainter {
  const _DashedRRectPainter({
    required this.color,
    required this.radius,
    this.strokeWidth = 1,
  });

  final Color color;
  final double radius;
  final double strokeWidth;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = strokeWidth;
    final rrect = RRect.fromRectAndRadius(
      Offset.zero & size,
      Radius.circular(radius),
    );
    final path = Path()..addRRect(rrect);
    const dash = 4.0;
    const gap = 3.0;
    for (final PathMetric metric in path.computeMetrics()) {
      var dist = 0.0;
      while (dist < metric.length) {
        final end = (dist + dash).clamp(0.0, metric.length);
        canvas.drawPath(metric.extractPath(dist, end), paint);
        dist += dash + gap;
      }
    }
  }

  @override
  bool shouldRepaint(covariant _DashedRRectPainter old) =>
      old.color != color ||
      old.radius != radius ||
      old.strokeWidth != strokeWidth;
}

// ───────────── Anchored Popover Editor ─────────────

class _ShortcutEditorOverlay extends StatelessWidget {
  const _ShortcutEditorOverlay({
    required this.anchorRect,
    required this.app,
    required this.scope,
    required this.action,
    required this.isMac,
    required this.onClose,
  });

  final Rect anchorRect;
  final AppState app;
  final ShortcutScope scope;
  final ShortcutAction action;
  final bool isMac;
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    final screen = MediaQuery.sizeOf(context);
    return Stack(
      children: [
        Positioned.fill(
          child: Listener(
            behavior: HitTestBehavior.opaque,
            onPointerDown: (_) => onClose(),
          ),
        ),
        CustomSingleChildLayout(
          delegate: _PopoverPos(anchorRect, screen),
          child: _ShortcutEditorPopover(
            app: app,
            scope: scope,
            action: action,
            isMac: isMac,
            onClose: onClose,
          ),
        ),
      ],
    );
  }
}

class _PopoverPos extends SingleChildLayoutDelegate {
  const _PopoverPos(this.anchor, this.screen);
  final Rect anchor;
  final Size screen;

  @override
  BoxConstraints getConstraintsForChild(BoxConstraints constraints) =>
      BoxConstraints.loose(screen);

  @override
  Offset getPositionForChild(Size size, Size childSize) {
    const pad = 16.0;
    const gap = 10.0;
    // Place to the left of the slot if there's room (matches Sketch overview),
    // otherwise to the right, and clamp within screen margins.
    double left = anchor.left - childSize.width - gap;
    if (left < pad) {
      final rightCandidate = anchor.right + gap;
      if (rightCandidate + childSize.width <= screen.width - pad) {
        left = rightCandidate;
      } else {
        left = (anchor.center.dx - childSize.width / 2).clamp(
          pad,
          (screen.width - childSize.width - pad).clamp(pad, double.infinity),
        );
      }
    }
    final top = (anchor.center.dy - childSize.height * 0.42).clamp(
      pad,
      (screen.height - childSize.height - pad).clamp(pad, double.infinity),
    );
    return Offset(left, top);
  }

  @override
  bool shouldRelayout(covariant _PopoverPos old) =>
      old.anchor != anchor || old.screen != screen;
}

class _ShortcutEditorPopover extends StatefulWidget {
  const _ShortcutEditorPopover({
    required this.app,
    required this.scope,
    required this.action,
    required this.isMac,
    required this.onClose,
  });

  final AppState app;
  final ShortcutScope scope;
  final ShortcutAction action;
  final bool isMac;
  final VoidCallback onClose;

  @override
  State<_ShortcutEditorPopover> createState() => _ShortcutEditorPopoverState();
}

class _ShortcutEditorPopoverState extends State<_ShortcutEditorPopover> {
  late bool _ctrl;
  late bool _alt;
  late bool _shift;
  late bool _meta;
  String? _key;
  late bool _showMoreKeys;

  @override
  void initState() {
    super.initState();
    final current = widget.app.shortcuts.bindingFor(
      widget.scope,
      widget.action,
    );
    _ctrl = current?.ctrl ?? false;
    _alt = current?.alt ?? false;
    _shift = current?.shift ?? false;
    _meta = current?.meta ?? false;
    _key = current?.key;
    final def = _key == null ? null : shortcutKeyById(_key!);
    _showMoreKeys = def?.inMoreKeys ?? false;
    HardwareKeyboard.instance.addHandler(_onKey);
  }

  @override
  void dispose() {
    HardwareKeyboard.instance.removeHandler(_onKey);
    super.dispose();
  }

  bool _onKey(KeyEvent event) {
    if (event is! KeyDownEvent) return false;
    if (event.logicalKey == LogicalKeyboardKey.escape) {
      widget.onClose();
      return true;
    }
    final def = shortcutKeyFromLogical(event.logicalKey);
    if (def == null) return false;
    setState(() {
      _key = def.id;
      _showMoreKeys = def.inMoreKeys;
    });
    return true;
  }

  bool get _hasModifier => _ctrl || _alt || _shift || _meta;

  KeyBinding? get _draft {
    if (_key == null) return null;
    return KeyBinding(
      key: _key!,
      ctrl: _ctrl,
      alt: _alt,
      shift: _shift,
      meta: _meta,
    );
  }

  bool get _canConfirm {
    if (_key == null) return false;
    if (widget.scope == ShortcutScope.global && !_hasModifier) return false;
    return true;
  }

  ShortcutAction? get _conflict {
    final d = _draft;
    if (d == null || !_canConfirm) return null;
    return widget.app.shortcuts.findConflict(
      widget.scope,
      d,
      excluding: widget.action,
    );
  }

  void _toggleModifier(KeyModifier mod) {
    setState(() {
      switch (mod) {
        case KeyModifier.ctrl:
          _ctrl = !_ctrl;
        case KeyModifier.alt:
          _alt = !_alt;
        case KeyModifier.shift:
          _shift = !_shift;
        case KeyModifier.meta:
          _meta = !_meta;
      }
    });
  }

  bool _isModifierSelected(KeyModifier mod) => switch (mod) {
    KeyModifier.ctrl => _ctrl,
    KeyModifier.alt => _alt,
    KeyModifier.shift => _shift,
    KeyModifier.meta => _meta,
  };

  void _confirm() {
    final d = _draft;
    if (d == null || !_canConfirm) return;
    widget.app.setShortcutBinding(
      widget.scope,
      widget.action,
      d,
      replaceConflict: _conflict != null,
    );
    widget.onClose();
  }

  void _clear() {
    widget.app.setShortcutBinding(widget.scope, widget.action, null);
    widget.onClose();
  }

  List<String> _previewLabels(AppLocalizations l) {
    final out = <String>[];
    if (widget.isMac) {
      if (_ctrl) out.add('⌃');
      if (_alt) out.add('⌥');
      if (_shift) out.add('⇧');
      if (_meta) out.add('⌘');
    } else {
      if (_ctrl) out.add('Ctrl');
      if (_alt) out.add('Alt');
      if (_shift) out.add('Shift');
      if (_meta) out.add('Win');
    }
    if (_key != null) {
      final def = shortcutKeyById(_key!);
      if (def != null) {
        out.add(def.label == 'SPACE' ? l.shortcutSpaceKey : def.label);
      }
    }
    return out;
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final preview = _previewLabels(l);
    final conflict = _conflict;
    final hasConflict = conflict != null;

    return Container(
      key: const ValueKey('shortcut-editor-popover'),
      width: 348,
      padding: const EdgeInsets.fromLTRB(20, 18, 20, 16),
      decoration: squircle(
        20,
        color: P.dark ? const Color(0xFF1C1C20) : P.surface,
        side: BorderSide(color: P.dark ? wa(0.10) : ba(0.08)),
        shadows: [
          BoxShadow(
            color: ba(P.dark ? 0.55 : 0.16),
            blurRadius: 32,
            offset: const Offset(0, 12),
          ),
        ],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Header: action name + scope
          Row(
            children: [
              Expanded(
                child: tx(widget.action.label(l), 16, w: w700, c: P.ink),
              ),
              tx(
                widget.scope == ShortcutScope.global
                    ? l.shortcutScopeGlobal
                    : l.shortcutScopeApp,
                13,
                w: w500,
                c: P.faint,
              ),
            ],
          ),
          const SizedBox(height: 12),
          // Large keycap live preview
          Container(
            key: const ValueKey('shortcut-editor-preview'),
            width: double.infinity,
            height: 76,
            alignment: Alignment.center,
            decoration: squircle(
              14,
              color: P.dark ? const Color(0xFF121215) : P.raised,
            ),
            child: preview.isEmpty
                ? tx(l.shortcutUnset, 13, w: w500, c: P.faint)
                : Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      for (final (i, label) in preview.indexed) ...[
                        if (i > 0) const SizedBox(width: 8),
                        _LargePreviewKeycap(label),
                      ],
                    ],
                  ),
          ),
          const SizedBox(height: 16),
          // Modifiers
          tx(l.shortcutModifiers, 12, w: w500, c: P.faint),
          const SizedBox(height: 8),
          Row(
            children: [
              for (final (i, mod) in KeyModifier.values.indexed) ...[
                if (i > 0) const SizedBox(width: 8),
                Expanded(
                  child: _ModifierPill(
                    key: ValueKey('mod-${mod.name}'),
                    modifier: mod,
                    isMac: widget.isMac,
                    selected: _isModifierSelected(mod),
                    onTap: () => _toggleModifier(mod),
                  ),
                ),
              ],
            ],
          ),
          const SizedBox(height: 16),
          // Main key header + More Keys toggle
          Row(
            children: [
              Expanded(
                child: tx(l.shortcutMainKey, 12, w: w500, c: P.faint),
              ),
              Tap(
                key: const ValueKey('shortcut-more-keys-toggle'),
                onTap: () => setState(() => _showMoreKeys = !_showMoreKeys),
                builder: (_, h, _) => tx(
                  _showMoreKeys
                      ? '‹ ${l.shortcutCommonKeys}'
                      : '${l.shortcutMoreKeys} ›',
                  12,
                  w: w500,
                  c: h ? P.ink : P.muted,
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          if (_showMoreKeys)
            _MoreKeysGrid(
              selectedKey: _key,
              onSelect: (k) => setState(() => _key = k),
            )
          else
            _MiniQwertyGrid(
              selectedKey: _key,
              spaceLabel: l.shortcutSpaceKey,
              onSelect: (k) => setState(() => _key = k),
            ),
          if (hasConflict) ...[
            const SizedBox(height: 12),
            Container(
              key: const ValueKey('shortcut-conflict-banner'),
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              decoration: squircle(
                10,
                color: const Color(0x1AE5484D),
                side: const BorderSide(color: Color(0x66E5484D)),
              ),
              child: tx(
                l.shortcutConflictUsedBy(conflict.label(l)),
                12,
                w: w600,
                c: const Color(0xFFFF6B81),
              ),
            ),
          ],
          const SizedBox(height: 14),
          Container(height: 1, color: P.line),
          const SizedBox(height: 12),
          // Footer: Clear / Cancel / Confirm (or Replace)
          Row(
            children: [
              Tap(
                key: const ValueKey('shortcut-editor-clear'),
                onTap: _clear,
                builder: (_, h, _) =>
                    tx(l.shortcutClear, 13, w: w500, c: h ? P.ink : P.muted),
              ),
              const Spacer(),
              Btn(
                key: const ValueKey('shortcut-editor-cancel'),
                label: l.actionCancel,
                size: BtnSize.s,
                kind: BtnKind.secondary,
                onTap: widget.onClose,
              ),
              const SizedBox(width: 8),
              Btn(
                key: const ValueKey('shortcut-editor-confirm'),
                label: hasConflict ? l.shortcutReplace : l.actionConfirm,
                size: BtnSize.s,
                kind: hasConflict ? BtnKind.danger : BtnKind.primary,
                enabled: _canConfirm,
                onTap: _canConfirm ? _confirm : null,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _LargePreviewKeycap extends StatelessWidget {
  const _LargePreviewKeycap(this.label);
  final String label;

  @override
  Widget build(BuildContext context) {
    final single = label.characters.length == 1;
    return Container(
      height: 40,
      constraints: const BoxConstraints(minWidth: 40),
      padding: EdgeInsets.symmetric(horizontal: single ? 0 : 12),
      alignment: Alignment.center,
      decoration: squircle(
        10,
        color: P.dark ? const Color(0xFF232328) : P.surface,
        side: BorderSide(color: P.dark ? wa(0.10) : ba(0.08)),
      ),
      child: tx(label, single ? 17 : 14, w: w600, c: P.ink),
    );
  }
}

class _ModifierPill extends StatelessWidget {
  const _ModifierPill({
    super.key,
    required this.modifier,
    required this.isMac,
    required this.selected,
    required this.onTap,
  });

  final KeyModifier modifier;
  final bool isMac;
  final bool selected;
  final VoidCallback onTap;

  (String symbol, String name) get _macLabels => switch (modifier) {
    KeyModifier.ctrl => ('⌃', 'Control'),
    KeyModifier.alt => ('⌥', 'Option'),
    KeyModifier.shift => ('⇧', 'Shift'),
    KeyModifier.meta => ('⌘', 'Command'),
  };

  String get _winLabel => switch (modifier) {
    KeyModifier.ctrl => 'Ctrl',
    KeyModifier.alt => 'Alt',
    KeyModifier.shift => 'Shift',
    KeyModifier.meta => 'Win',
  };

  @override
  Widget build(BuildContext context) {
    return Tap(
      onTap: onTap,
      selected: selected,
      builder: (_, h, _) {
        final bg = selected
            ? accent.withValues(alpha: 0.14)
            : (h
                  ? (P.dark ? const Color(0xFF2B2B31) : P.hover)
                  : (P.dark ? const Color(0xFF232328) : P.raised));
        final side = selected
            ? BorderSide(color: accent, width: 1.5)
            : BorderSide(color: P.dark ? wa(0.06) : ba(0.06));
        final fg = selected ? accent : (h ? P.ink : P.muted);
        if (!isMac) {
          return AnimatedContainer(
            duration: fast,
            height: 42,
            alignment: Alignment.center,
            decoration: squircle(12, color: bg, side: side),
            child: tx(_winLabel, 13, w: w600, c: fg),
          );
        }
        final (sym, name) = _macLabels;
        return AnimatedContainer(
          duration: fast,
          height: 58,
          alignment: Alignment.center,
          decoration: squircle(12, color: bg, side: side),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              tx(sym, 16, w: w600, c: fg),
              const SizedBox(height: 2),
              tx(name, 11, w: w500, c: fg),
            ],
          ),
        );
      },
    );
  }
}

/// Mini QWERTY keyboard grid with inverted-T arrow keys matching Sketch 1:1.
/// Exact width = 308px (10 columns × 27.2px + 9 gaps × 4px).
class _MiniQwertyGrid extends StatelessWidget {
  const _MiniQwertyGrid({
    required this.selectedKey,
    required this.spaceLabel,
    required this.onSelect,
  });

  final String? selectedKey;
  final String spaceLabel;
  final ValueChanged<String> onSelect;

  static const _row1 = ['1', '2', '3', '4', '5', '6', '7', '8', '9', '0'];
  static const _row2 = ['Q', 'W', 'E', 'R', 'T', 'Y', 'U', 'I', 'O', 'P'];
  static const _row3 = ['A', 'S', 'D', 'F', 'G', 'H', 'J', 'K', 'L'];
  static const _row4 = ['Z', 'X', 'C', 'V', 'B', 'N', 'M'];

  static const double _gap = 4;
  static const double _keyH = 30;

  Widget _key(String id, double width, {String? label}) {
    final def = shortcutKeyById(id)!;
    final text = label ?? def.label;
    return _MiniKeyButton(
      key: ValueKey('key-$id'),
      label: text,
      width: width,
      height: _keyH,
      selected: selectedKey == id,
      onTap: () => onSelect(id),
    );
  }

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final w = constraints.maxWidth;
        final keyW = (w - _gap * 9) / 10;
        final pitch = keyW + _gap;
        // Inverted-T arrows occupy columns 7, 8, 9:
        //   ArrowLeft at 7*pitch, ArrowDown at 8*pitch, ArrowRight at 9*pitch.
        //   ArrowUp in Row 4 sits at 8*pitch directly above ArrowDown.
        // Row 4 letters Z–M (7 keys) sit centered in the left area before ArrowUp.
        final row4LettersW = keyW * 7 + _gap * 6;
        final arrowUpLeft = pitch * 8;
        final row4Left = ((arrowUpLeft - _gap - row4LettersW) / 2).clamp(
          0.0,
          double.infinity,
        );
        final row4GapBeforeUp = (arrowUpLeft - row4Left - row4LettersW).clamp(
          _gap,
          double.infinity,
        );
        final spaceW = (pitch * 7 - _gap * 2).clamp(keyW * 4, w);

        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            // Row 1: 1–0
            Row(
              children: [
                for (final (i, id) in _row1.indexed) ...[
                  if (i > 0) const SizedBox(width: _gap),
                  _key(id, keyW),
                ],
              ],
            ),
            const SizedBox(height: _gap),
            // Row 2: Q–P
            Row(
              children: [
                for (final (i, id) in _row2.indexed) ...[
                  if (i > 0) const SizedBox(width: _gap),
                  _key(id, keyW),
                ],
              ],
            ),
            const SizedBox(height: _gap),
            // Row 3: A–L (centered)
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                for (final (i, id) in _row3.indexed) ...[
                  if (i > 0) const SizedBox(width: _gap),
                  _key(id, keyW),
                ],
              ],
            ),
            const SizedBox(height: _gap),
            // Row 4: Z–M + ↑ aligned directly above ↓
            Row(
              children: [
                SizedBox(width: row4Left),
                for (final (i, id) in _row4.indexed) ...[
                  if (i > 0) const SizedBox(width: _gap),
                  _key(id, keyW),
                ],
                SizedBox(width: row4GapBeforeUp),
                _key('ArrowUp', keyW),
              ],
            ),
            const SizedBox(height: _gap),
            // Row 5: Space + ← ↓ →
            Row(
              children: [
                _key('Space', spaceW, label: spaceLabel),
                const Spacer(),
                _key('ArrowLeft', keyW),
                const SizedBox(width: _gap),
                _key('ArrowDown', keyW),
                const SizedBox(width: _gap),
                _key('ArrowRight', keyW),
              ],
            ),
          ],
        );
      },
    );
  }
}

/// Expanded "More Keys" grid: F1–F12 (2×6) and common punctuation symbols.
class _MoreKeysGrid extends StatelessWidget {
  const _MoreKeysGrid({required this.selectedKey, required this.onSelect});

  final String? selectedKey;
  final ValueChanged<String> onSelect;

  static const _fnRow1 = ['F1', 'F2', 'F3', 'F4', 'F5', 'F6'];
  static const _fnRow2 = ['F7', 'F8', 'F9', 'F10', 'F11', 'F12'];
  static const _symbols = [
    'Minus',
    'Equal',
    'BracketLeft',
    'BracketRight',
    'Semicolon',
    'Quote',
    'Comma',
    'Period',
    'Slash',
  ];

  Widget _row(List<String> ids, {double gap = 5}) {
    return Row(
      children: [
        for (final (i, id) in ids.indexed) ...[
          if (i > 0) SizedBox(width: gap),
          Expanded(
            child: _MiniKeyButton(
              key: ValueKey('key-$id'),
              label: shortcutKeyById(id)!.label,
              height: 32,
              selected: selectedKey == id,
              onTap: () => onSelect(id),
            ),
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        _row(_fnRow1),
        const SizedBox(height: 5),
        _row(_fnRow2),
        const SizedBox(height: 12),
        _row(_symbols, gap: 4),
      ],
    );
  }
}

class _MiniKeyButton extends StatelessWidget {
  const _MiniKeyButton({
    super.key,
    required this.label,
    required this.height,
    required this.selected,
    required this.onTap,
    this.width,
  });

  final String label;
  final double? width;
  final double height;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tap(
      onTap: onTap,
      selected: selected,
      builder: (_, h, _) {
        final bg = selected
            ? accent
            : (h
                  ? (P.dark ? const Color(0xFF32323A) : P.hover)
                  : (P.dark ? const Color(0xFF232328) : P.raised));
        final fg = selected ? darkInk : (h ? P.ink : P.muted);
        return AnimatedContainer(
          duration: fast,
          width: width,
          height: height,
          alignment: Alignment.center,
          decoration: squircle(7, color: bg),
          child: tx(label, 12, w: selected ? w700 : w600, c: fg),
        );
      },
    );
  }
}
