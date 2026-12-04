import 'dart:async';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:flutter/foundation.dart'
    show ValueListenable, visibleForTesting;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../cover_color.dart';
import '../l10n/l10n.dart';
import '../music/live_spectrum.dart';
import '../music/spectrum.dart';
import '../music/source.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import '../ui/modal_depth.dart';

/// Shows a menu right below this element (for "More" buttons).
void menuBelow(BuildContext context, MenuSpec spec) {
  final box = context.findRenderObject() as RenderBox;
  showMenu(context, box.localToGlobal(Offset(0, box.size.height + 6)), spec);
}

/// Standard round icon button (secondary style; the icon turns the theme color when on).
class RoundBtn extends StatelessWidget {
  const RoundBtn({
    super.key,
    required this.icon,
    required this.tip,
    this.on = false,
    this.onTap,
    this.onCover = false,
    this.size = 48,
  });
  final String icon, tip;
  final bool on, onCover;
  final double size;
  final void Function(BuildContext context)? onTap;

  @override
  Widget build(BuildContext context) {
    final spec = BtnSize.fromHeight(size);
    final darkSurface = onCover || P.dark;
    final col = on
        ? (icon == 'heart-filled' ? heart : accent)
        : (darkSurface ? const Color(0xFFF7F7F8) : darkInk);
    final bg = darkSurface ? wa(0.08) : ba(0.06);
    final hover = darkSurface ? wa(0.12) : ba(0.10);
    final press = darkSurface ? wa(0.04) : ba(0.04);
    return Builder(
      builder: (ctx) => Tap(
        tip: tip,
        tipOnCover: onCover,
        onTap: () => onTap?.call(ctx),
        builder: (_, h, p) => PressScale(
          pressed: p,
          down: 0.9,
          child: AnimatedContainer(
            duration: fast,
            width: spec.height,
            height: spec.height,
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: p ? press : (h ? hover : bg),
              shape: BoxShape.circle,
            ),
            child: TweenAnimationBuilder<double>(
              key: ValueKey('$icon$on'),
              tween: Tween(begin: on ? 1.3 : 0.9, end: 1),
              duration: const Duration(milliseconds: 380),
              curve: bouncy,
              builder: (_, s, c) => Transform.scale(scale: s, child: c),
              child: Ico(icon, size: spec.icon, color: col),
            ),
          ),
        ),
      ),
    );
  }
}

/// Cover-color background for the top half of the page: the cover's deep color at the top, fading down to the page background.
/// Replaces the old blurred cover background.
class CoverWash extends StatelessWidget {
  const CoverWash({super.key, required this.coverId, this.height = 640});
  final String coverId;
  final double height;

  @override
  Widget build(BuildContext context) {
    return IgnorePointer(
      child: CoverTone(
        coverId: coverId,
        builder: (_, p) => Align(
          alignment: Alignment.topCenter,
          child: Container(
            height: height,
            decoration: BoxDecoration(
              gradient: LinearGradient(
                begin: Alignment.topCenter,
                end: Alignment.bottomCenter,
                colors: [
                  p.deep,
                  p.deep.withValues(alpha: 0.55),
                  P.ground.withValues(alpha: 0),
                ],
                stops: const [0, 0.45, 1],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class InputBox extends StatefulWidget {
  const InputBox({
    super.key,
    required this.controller,
    required this.focusNode,
    required this.placeholder,
    this.size = 13,
    this.weight = FontWeight.w500,
    this.onChanged,
    this.onSubmitted,
    this.autofocus = false,
    this.color,
    this.maxLength,
  });

  /// Maximum number of characters (counted as characters, not UTF-16 units).
  final int? maxLength;
  final TextEditingController controller;
  final FocusNode focusNode;
  final String placeholder;
  final double size;
  final FontWeight weight;
  final ValueChanged<String>? onChanged, onSubmitted;
  final bool autofocus;
  final Color? color;

  @override
  State<InputBox> createState() => _InputBoxState();
}

class _InputBoxState extends State<InputBox>
    implements TextSelectionGestureDetectorBuilderDelegate {
  @override
  final editableTextKey = GlobalKey<EditableTextState>();

  @override
  bool get forcePressEnabled => false;

  @override
  bool get selectionEnabled => true;

  late final _selectionGestures = TextSelectionGestureDetectorBuilder(
    delegate: this,
  );

  @override
  Widget build(BuildContext context) {
    return Stack(
      alignment: Alignment.centerLeft,
      children: [
        ListenableBuilder(
          listenable: widget.controller,
          builder: (_, _) => widget.controller.text.isEmpty
              ? IgnorePointer(
                  child: tx(
                    widget.placeholder,
                    widget.size,
                    w: widget.weight,
                    c: P.faint,
                  ),
                )
              : const SizedBox.shrink(),
        ),
        _selectionGestures.buildGestureDetector(
          behavior: HitTestBehavior.translucent,
          child: EditableText(
            key: editableTextKey,
            rendererIgnoresPointer: true,
            controller: widget.controller,
            focusNode: widget.focusNode,
            autofocus: widget.autofocus,
            style: ts(widget.size, w: widget.weight, c: widget.color ?? P.ink),
            cursorColor: accent,
            inputFormatters: [
              if (widget.maxLength != null)
                LengthLimitingTextInputFormatter(widget.maxLength),
            ],
            backgroundCursorColor: P.muted,
            selectionColor: accent.withValues(alpha: 0.35),
            cursorWidth: 2,
            cursorRadius: const Radius.circular(1),
            onChanged: widget.onChanged,
            onSubmitted: widget.onSubmitted,
            maxLines: 1,
          ),
        ),
      ],
    );
  }
}

/// Leftmost cell of a list row: play/pause on hover, a note while playing, otherwise the index.
class RowIndex extends StatelessWidget {
  const RowIndex({
    super.key,
    required this.n,
    required this.hover,
    required this.current,
    required this.playing,
    this.width = 32,
    this.align = Alignment.centerLeft,
    this.onTap,
    this.color,
  });
  final int n;
  final bool hover, current, playing;
  final double width;
  final Alignment align;
  final VoidCallback? onTap;

  /// Color of the index, [P.faint] by default; pass one in to match the duration color on the same row.
  final Color? color;

  @override
  Widget build(BuildContext context) {
    Widget child;
    if (hover) {
      child = Ico(
        current && playing ? 'pause' : 'play',
        key: const ValueKey('h'),
        size: 16,
        color: P.ink,
      );
    } else if (current) {
      child = PlayingBars(key: const ValueKey('m'), playing: playing);
    } else {
      child = tx(
        '$n',
        13,
        key: const ValueKey('n'),
        w: w600,
        c: color ?? P.faint,
        tnum: true,
      );
    }
    final box = SizedBox(
      width: width,
      height: double.infinity,
      child: Align(
        alignment: align,
        child: AnimatedSwitcher(
          transitionBuilder: fadeOnly,
          duration: const Duration(milliseconds: 120),
          child: child,
        ),
      ),
    );
    if (hover && onTap != null) {
      return Tap(onTap: onTap, builder: (_, _, _) => box);
    }
    return box;
  }
}

/// Height of [SearchFieldBar], also used to anchor floating search UI below it.
const kSearchFieldBarHeight = 56.0;

/// Sketch component `Search Field/胶囊 56`: 56 high fully rounded capsule, white 8% fill, 22 magnifier, 20 text, clear/status on the right.
class SearchFieldBar extends StatelessWidget {
  const SearchFieldBar({
    super.key,
    required this.controller,
    required this.focusNode,
    required this.placeholder,
    this.autofocus = true,
    this.onChanged,
    this.onSubmitted,
    this.onClear,
    this.trailing,
  });

  final TextEditingController controller;
  final FocusNode focusNode;
  final String placeholder;
  final bool autofocus;
  final ValueChanged<String>? onChanged, onSubmitted;
  final VoidCallback? onClear;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    final bg = P.dark
        ? (focusNode.hasFocus ? wa(0.11) : wa(0.08))
        : (focusNode.hasFocus ? ba(0.09) : ba(0.06));
    return GestureDetector(
      onTap: focusNode.requestFocus,
      child: AnimatedContainer(
        duration: fast,
        height: kSearchFieldBarHeight,
        padding: const EdgeInsets.symmetric(horizontal: 24),
        decoration: squircle(28, color: bg),
        child: Row(
          children: [
            Ico('search', size: 24, color: P.muted),
            const SizedBox(width: 14),
            Expanded(
              child: InputBox(
                controller: controller,
                focusNode: focusNode,
                autofocus: autofocus,
                placeholder: placeholder,
                size: 20,
                weight: w700,
                color: P.ink,
                onChanged: onChanged,
                onSubmitted: onSubmitted,
              ),
            ),
            if (trailing != null) ...[
              const SizedBox(width: 12),
              trailing!,
            ] else if (onClear != null && controller.text.isNotEmpty) ...[
              const SizedBox(width: 12),
              Tap(
                tip: context.l10n.actionClear,
                onTap: onClear,
                builder: (_, h, _) =>
                    Ico('close', size: 24, color: h ? P.ink : P.muted),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Sketch component `Tab/文字`; with `showLine` true it has a full-width divider and a selected indicator at the bottom (search page, plugin search page);
/// with false it shows only text and count (library top navigation).
class LineTabs extends StatelessWidget {
  const LineTabs({
    super.key,
    required this.items,
    required this.selected,
    required this.onChanged,
    this.gap = 28,
    this.showLine = true,
  });

  final List<(String label, String? count)> items;
  final int selected;
  final ValueChanged<int> onChanged;
  final double gap;
  final bool showLine;

  @override
  Widget build(BuildContext context) {
    final row = Row(
      mainAxisSize: showLine ? MainAxisSize.max : MainAxisSize.min,
      children: [
        for (final (i, it) in items.indexed) ...[
          if (i > 0) SizedBox(width: gap),
          Tap(
            onTap: () => onChanged(i),
            builder: (_, h, _) {
              final active = i == selected;
              final content = SizedBox(
                height: 28,
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.center,
                  children: [
                    AnimatedDefaultTextStyle(
                      duration: fast,
                      style: ts(
                        20,
                        w: w700,
                        f: F.semi,
                        c: active ? P.ink : (h ? P.muted : P.faint),
                      ),
                      child: CjkText(it.$1),
                    ),
                    if (it.$2 != null) ...[
                      const SizedBox(width: 6),
                      Padding(
                        padding: const EdgeInsets.only(bottom: 2),
                        child: tx(
                          it.$2!,
                          13,
                          w: w700,
                          c: active ? P.muted : P.faint,
                          tnum: true,
                        ),
                      ),
                    ],
                  ],
                ),
              );
              if (!showLine) return content;
              return IntrinsicWidth(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    content,
                    const SizedBox(height: 6),
                    AnimatedOpacity(
                      duration: const Duration(milliseconds: 150),
                      opacity: active ? 1 : 0,
                      child: Container(height: 2, color: P.ink),
                    ),
                  ],
                ),
              );
            },
          ),
        ],
      ],
    );
    if (!showLine) return row;
    return Stack(
      children: [
        Positioned(
          left: 0,
          right: 0,
          bottom: 0,
          child: Container(height: 1, color: P.dark ? wa(0.08) : P.line),
        ),
        row,
      ],
    );
  }
}

/// Now-playing waveform: 18×18, six capsules like the iOS audio capsule.
/// While playing, the heights follow the live spectrum of what mpv is playing
/// (macOS; see music/live_spectrum.dart), or a procedural rhythm where there's
/// no tap. They chase their targets with a damped spring, widening slightly as
/// they grow. On pause they collapse to dots (or a static silhouette via [rest])
/// and the clock stops.
///
/// Driven by the shared 60 Hz [FrameClock] rather than a vsync ticker: every
/// frame re-rasterizes the whole window, so the bars only ask for one when a
/// bar moved at least half a physical pixel.
class PlayingBars extends StatefulWidget {
  const PlayingBars({
    super.key,
    required this.playing,
    this.color,
    this.rest = 0,
    this.clock,
  });
  final bool playing;
  final Color? color;

  /// Bar height when paused (0–1). 0 is a few dots; it still has to read as an indicator when stopped on the home station card.
  final double rest;

  /// Defaults to [FrameClock.instance]; tests pass their own.
  final FrameClock? clock;

  @override
  State<PlayingBars> createState() => _PlayingBarsState();
}

class _PlayingBarsState extends State<PlayingBars> {
  static const _bars = spectrumBands;

  /// Procedural fallback steps to new heights this often.
  static const _beat = 0.16;

  /// Skip the repaint while every bar moved less than this (physical px).
  static const _minMovePx = 0.5;

  final _repaint = _Repaint();
  late final _springs = CapsuleSprings(_bars, initial: _rest());

  /// Positions as last painted.
  late final _painted = Float64List.fromList(_springs.positions);
  double _clockTime = 0;
  bool _running = false;
  bool _enabled = true;
  double _dpr = 2;

  FrameClock get _clock => widget.clock ?? FrameClock.instance;

  static double _waveLevel(int i, int tick) {
    final a = math.sin(tick * 1.7 + i * 2.1);
    final b = math.sin(tick * 0.9 + i * 1.3);
    return 0.28 + 0.72 * (a * 0.6 + b * 0.4).abs();
  }

  List<double> _rest() => List.generate(
    _bars,
    (i) => widget.rest > 0 ? _waveLevel(i, 1) * widget.rest : 0,
  );

  List<double> _targets(Duration now) {
    if (!widget.playing) return _rest();
    final live = LiveSpectrum.instance.targets(now);
    if (live != null) return live;
    final tick = (_clockTime / _beat).floor() + 1;
    return List.generate(_bars, (i) => _waveLevel(i, tick));
  }

  void _tick(Duration now, double dt) {
    _clockTime += dt;
    final targets = _targets(now);
    _springs.step(
      targets,
      dt,
      spring: widget.playing ? CapsuleSprings.play : CapsuleSprings.pause,
    );
    final settled = !widget.playing && _springs.settled(targets);
    if (settled) _stop();
    // Repaint only (no rebuild or relayout), and only when a bar visibly moved
    if (settled || _moved()) {
      _painted.setAll(0, _springs.positions);
      _repaint.notify();
    }
  }

  /// Whether any bar moved at least [_minMovePx] since the last paint.
  bool _moved() {
    final minLevel = _minMovePx / (_BarsPainter.travel * _dpr);
    final p = _springs.positions;
    for (var i = 0; i < p.length; i++) {
      if ((p[i] - _painted[i]).abs() >= minLevel) return true;
    }
    return false;
  }

  void _run() {
    if (_running || !_enabled) return;
    _running = true;
    _clock.add(_tick);
  }

  void _stop() {
    if (!_running) return;
    _running = false;
    _clock.remove(_tick);
  }

  @override
  void initState() {
    super.initState();
    if (widget.playing) _run();
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _dpr = MediaQuery.maybeDevicePixelRatioOf(context) ?? 2;
    // Offstage / muted subtrees (TickerMode off) don't animate
    _enabled = TickerMode.valuesOf(context).enabled;
    if (!_enabled) {
      _stop();
    } else if (widget.playing || !_springs.settled(_rest())) {
      _run();
    }
  }

  @override
  void didUpdateWidget(PlayingBars old) {
    super.didUpdateWidget(old);
    if (widget.clock != old.clock && _running) {
      (old.clock ?? FrameClock.instance).remove(_tick);
      _clock.add(_tick);
    }
    if (widget.playing != old.playing || widget.rest != old.rest) _run();
  }

  @override
  void dispose() {
    _stop();
    _repaint.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: CustomPaint(
        size: const Size(18, 18),
        painter: _BarsPainter(_painted, widget.color ?? accent, _repaint),
      ),
    );
  }
}

/// Current spring heights of a mounted [PlayingBars], for widget tests.
@visibleForTesting
List<double> playingBarsLevels(State state) =>
    List<double>.of((state as _PlayingBarsState)._springs.positions);

class _Repaint extends ChangeNotifier {
  void notify() => notifyListeners();
}

class _BarsPainter extends CustomPainter {
  _BarsPainter(this.levels, this.color, Listenable repaint)
    : super(repaint: repaint);

  /// Positions as of the last repaint; [repaint] fires when they move.
  final List<double> levels;
  final Color color;

  // Six 2px capsules with 1.2px gaps fill the 18px box; at full height a
  // capsule widens by 14.5% (alwave's width expansion).
  static const _barW = 2.0;
  static const _gap = 1.2;
  static const _maxH = 16.0;
  static const _widen = 0.145;

  /// Height range a bar covers from level 0 to 1 (logical px).
  static const travel = _maxH - _barW;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()..color = color;
    final pitch = _barW + _gap;
    final totalW = levels.length * _barW + (levels.length - 1) * _gap;
    final startX = (size.width - totalW) / 2;
    for (var i = 0; i < levels.length; i++) {
      final v = levels[i].clamp(0.0, 1.0);
      final h = _barW + (_maxH - _barW) * v;
      final w = _barW * (1 + _widen * v);
      final cx = startX + i * pitch + _barW / 2;
      canvas.drawRRect(
        RRect.fromRectAndRadius(
          Rect.fromLTWH(cx - w / 2, (size.height - h) / 2, w, h),
          Radius.circular(w / 2),
        ),
        p,
      );
    }
  }

  @override
  bool shouldRepaint(_BarsPainter o) =>
      o.color != color || !identical(o.levels, levels);
}

// ───────────── Common dialog (Sketch component comparison "通用弹窗 · 定稿") ─────────────
// Width 400, padding 32, radius 28. A 64 icon circle on top, then the centered title (20),
// description (14, line height 22), optional content (input field), and finally two equal-width L buttons:
// cancel on the left, confirm on the right. For dangerous actions the icon circle and button are red. Esc cancels, Enter confirms.

OverlayEntry? _actionEntry;
AppModalLease? _actionLease;

void _openActionDialog(
  BuildContext context, {
  required String icon,
  required String title,
  String? message,
  Widget? content,
  required String action,
  String? cancel,
  bool danger = false,
  ValueListenable<bool>? canSubmit,
  required VoidCallback onSubmit,
  required VoidCallback onCancel,
  required void Function(VoidCallback close) bindClose,
}) {
  final cancelLabel = cancel ?? context.l10n.actionCancel;
  _actionEntry?.remove();
  _actionLease?.release();
  _actionEntry = null;
  _actionLease = null;
  final lease = AppModalLease()..acquire();
  late final OverlayEntry self;
  var closed = false;
  void close() {
    if (closed) return;
    closed = true;
    if (identical(_actionEntry, self)) {
      _actionEntry = null;
      _actionLease = null;
    }
    lease.release();
    self.remove();
  }

  bindClose(close);
  void cancelNow() {
    onCancel();
    close();
  }

  void submitNow() {
    if (canSubmit != null && !canSubmit.value) return;
    onSubmit();
  }

  Widget buttons() {
    Widget ok(bool enabled) => Btn(
      label: action,
      size: BtnSize.l,
      kind: danger ? BtnKind.danger : BtnKind.primary,
      expand: true,
      enabled: enabled,
      onTap: submitNow,
    );
    return Row(
      children: [
        Expanded(
          child: Btn(
            label: cancelLabel,
            size: BtnSize.l,
            expand: true,
            onTap: cancelNow,
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: canSubmit == null
              ? ok(true)
              : ValueListenableBuilder<bool>(
                  valueListenable: canSubmit,
                  builder: (_, v, _) => ok(v),
                ),
        ),
      ],
    );
  }

  self = _actionEntry = OverlayEntry(
    builder: (_) => Shortcuts(
      shortcuts: const {
        SingleActivator(LogicalKeyboardKey.escape): DismissIntent(),
        SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
        SingleActivator(LogicalKeyboardKey.numpadEnter): ActivateIntent(),
      },
      child: Actions(
        actions: {
          DismissIntent: CallbackAction<DismissIntent>(
            onInvoke: (_) {
              cancelNow();
              return null;
            },
          ),
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              submitNow();
              return null;
            },
          ),
        },
        child: Focus(
          autofocus: true,
          child: Stack(
            children: [
              Positioned.fill(
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: cancelNow,
                  child: ColoredBox(color: ba(0.6)),
                ),
              ),
              Center(
                child: TweenAnimationBuilder<double>(
                  tween: Tween(begin: 0, end: 1),
                  duration: const Duration(milliseconds: 200),
                  curve: Curves.easeOutCubic,
                  builder: (_, t, c) => Opacity(
                    opacity: t,
                    child: Transform.scale(scale: 0.96 + 0.04 * t, child: c),
                  ),
                  child: Container(
                    width: 400,
                    padding: const EdgeInsets.all(32),
                    decoration: squircle(
                      28,
                      color: const Color(0xFF1C1C1F),
                      side: BorderSide(color: wa(0.08)),
                      shadows: [
                        BoxShadow(
                          color: ba(0.6),
                          blurRadius: 64,
                          spreadRadius: -8,
                          offset: const Offset(0, 24),
                        ),
                        BoxShadow(
                          color: ba(0.4),
                          blurRadius: 8,
                          offset: const Offset(0, 2),
                        ),
                      ],
                    ),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Center(
                          child: Container(
                            width: 64,
                            height: 64,
                            alignment: Alignment.center,
                            decoration: BoxDecoration(
                              shape: BoxShape.circle,
                              color: danger
                                  ? const Color(0x29E5484D)
                                  : wa(0.08),
                            ),
                            child: Ico(icon, size: 24),
                          ),
                        ),
                        const SizedBox(height: 20),
                        CjkText(
                          title,
                          textAlign: TextAlign.center,
                          style: ts(20, w: w700),
                        ),
                        if (message != null) ...[
                          const SizedBox(height: 10),
                          CjkText(
                            message,
                            textAlign: TextAlign.center,
                            style: ts(14, w: w500, c: wa(0.6), h: 22 / 14),
                          ),
                        ],
                        if (content != null) ...[
                          const SizedBox(height: 24),
                          content,
                        ],
                        const SizedBox(height: 32),
                        buttons(),
                      ],
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    ),
  );
  _actionLease = lease;
  final overlay = context is StatefulElement && context.state is OverlayState
      ? context.state as OverlayState
      : Overlay.of(context, rootOverlay: true);
  overlay.insert(self);
}

/// Confirmation dialog: confirm returns true, cancel (button, Esc, clicking outside) returns false.
/// Use [danger] for actions like delete or sign out. [message] can use \n for manual line breaks.
Future<bool> confirmAction(
  BuildContext context, {
  required String icon,
  required String title,
  String? message,
  required String action,
  bool danger = false,
}) {
  final done = Completer<bool>();
  late VoidCallback close;
  _openActionDialog(
    context,
    icon: icon,
    title: title,
    message: message,
    action: action,
    danger: danger,
    onSubmit: () {
      if (!done.isCompleted) done.complete(true);
      close();
    },
    onCancel: () {
      if (!done.isCompleted) done.complete(false);
    },
    bindClose: (c) => close = c,
  );
  return done.future;
}

/// Dialog asking the user for a name (e.g. new playlist). Cancel returns null; the name is trimmed,
/// and empty names can't be submitted. Below the input is a left-aligned [hint], with the character count on the right.
Future<String?> askName(
  BuildContext context, {
  required String title,
  required String placeholder,
  String? action,
  String initial = '',
  String icon = 'music',
  String? hint,
  int maxLength = 40,
}) {
  final actionLabel = action ?? context.l10n.actionConfirm;
  final done = Completer<String?>();
  final ctrl = TextEditingController(text: initial);
  final focus = FocusNode();
  final valid = ValueNotifier(initial.trim().isNotEmpty);
  ctrl.addListener(() => valid.value = ctrl.text.trim().isNotEmpty);
  late VoidCallback close;
  void finish(String? v) {
    if (!done.isCompleted) done.complete(v);
    close();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ctrl.dispose();
      focus.dispose();
      valid.dispose();
    });
  }

  _openActionDialog(
    context,
    icon: icon,
    title: title,
    action: actionLabel,
    canSubmit: valid,
    content: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Container(
          height: 48,
          padding: const EdgeInsets.symmetric(horizontal: 20),
          decoration: squircle(24, color: wa(0.08)),
          child: Row(
            children: [
              Expanded(
                child: InputBox(
                  controller: ctrl,
                  focusNode: focus,
                  placeholder: placeholder,
                  size: 15,
                  autofocus: true,
                  maxLength: maxLength,
                  onSubmitted: (_) {
                    if (valid.value) finish(ctrl.text.trim());
                  },
                ),
              ),
              const SizedBox(width: 12),
              ListenableBuilder(
                listenable: ctrl,
                builder: (_, _) => tx(
                  '${ctrl.text.characters.length} / $maxLength',
                  12,
                  w: w600,
                  c: wa(0.35),
                  tnum: true,
                ),
              ),
            ],
          ),
        ),
        if (hint != null) ...[
          const SizedBox(height: 10),
          tx(hint, 12, w: w500, c: wa(0.4)),
        ],
      ],
    ),
    onSubmit: () => finish(ctrl.text.trim()),
    onCancel: () => finish(null),
    bindClose: (c) => close = c,
  );
  // The dialog's outer layer needs focus too (for Esc); the input field must request it after that
  WidgetsBinding.instance.addPostFrameCallback((_) => focus.requestFocus());
  return done.future;
}

/// Asks before signing out of a source's account. Returns true if signed out.
Future<bool> confirmSignOut(BuildContext context, Source s) async {
  final l = context.l10n;
  final ok = await confirmAction(
    context,
    icon: 'user',
    title: l.signOutConfirmTitle(s.info.name),
    message: l.signOutConfirmMessage,
    action: l.actionSignOut,
    danger: true,
  );
  if (ok && context.mounted) await context.appRead.signOut(s);
  return ok;
}
