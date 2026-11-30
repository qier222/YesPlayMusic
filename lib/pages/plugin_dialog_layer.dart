// The Shell layer for plugin-triggered confirmation dialogs (host.ui.dialog).

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../plugin/ui_controller.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import '../ui/modal_depth.dart';

class PluginDialogLayer extends StatefulWidget {
  const PluginDialogLayer({super.key});

  @override
  State<PluginDialogLayer> createState() => _PluginDialogLayerState();
}

class _PluginDialogLayerState extends State<PluginDialogLayer> {
  final _focus = FocusNode();

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final ui = app.pluginUi;
    return ListenableBuilder(
      listenable: Listenable.merge([ui, appModalDepth]),
      builder: (context, _) {
        final r = ui.active;
        if (r == null) return const SizedBox.shrink();
        // OverlayEntry dialogs are visually above this Shell layer. While one
        // is open (or the sign-in layer above us is), keyboard input belongs to it.
        final blocked = appModalDepth.value > 0 || app.signInPrompt != null;
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted || ui.active == null) return;
          if (blocked) {
            if (_focus.hasFocus) _focus.unfocus();
          } else if (!_focus.hasFocus) {
            _focus.requestFocus();
          }
        });
        return _PluginDialog(
          request: r,
          controller: ui,
          focus: _focus,
          keyboardEnabled: !blocked,
        );
      },
    );
  }
}

class _PluginDialog extends StatelessWidget {
  const _PluginDialog({
    required this.request,
    required this.controller,
    required this.focus,
    required this.keyboardEnabled,
  });

  final PluginDialogRequest request;
  final PluginUiController controller;
  final FocusNode focus;
  final bool keyboardEnabled;

  void _cancel() => controller.complete(request, false);
  void _confirm() => controller.complete(request, true);

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return Shortcuts(
      shortcuts: const {
        SingleActivator(LogicalKeyboardKey.escape): DismissIntent(),
        SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
        SingleActivator(LogicalKeyboardKey.numpadEnter): ActivateIntent(),
      },
      child: Actions(
        actions: {
          DismissIntent: CallbackAction<DismissIntent>(
            onInvoke: (_) {
              _cancel();
              return null;
            },
          ),
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              _confirm();
              return null;
            },
          ),
        },
        child: Focus(
          focusNode: focus,
          canRequestFocus: keyboardEnabled,
          child: Stack(
            children: [
              Positioned.fill(
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: _cancel,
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
                    constraints: BoxConstraints(
                      maxHeight: MediaQuery.sizeOf(context).height - 64,
                    ),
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
                              color: request.danger
                                  ? const Color(0x29E5484D)
                                  : wa(0.08),
                            ),
                            child: const Ico('plugin', size: 24),
                          ),
                        ),
                        const SizedBox(height: 12),
                        Center(
                          child: CjkText(
                            l.pluginUiFrom(request.pluginName),
                            textAlign: TextAlign.center,
                            style: ts(12, w: w600, c: wa(0.45)),
                          ),
                        ),
                        const SizedBox(height: 8),
                        CjkText(
                          request.title,
                          textAlign: TextAlign.center,
                          style: ts(20, w: w700),
                        ),
                        if (request.message != null) ...[
                          const SizedBox(height: 10),
                          Flexible(
                            child: SingleChildScrollView(
                              child: CjkText(
                                request.message!,
                                textAlign: TextAlign.center,
                                style: ts(14, w: w500, c: wa(0.6), h: 22 / 14),
                              ),
                            ),
                          ),
                        ],
                        const SizedBox(height: 32),
                        Row(
                          children: [
                            Expanded(
                              child: Btn(
                                label: request.cancelText.isEmpty
                                    ? l.actionCancel
                                    : request.cancelText,
                                size: BtnSize.l,
                                expand: true,
                                onTap: _cancel,
                              ),
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Btn(
                                label: request.confirmText.isEmpty
                                    ? l.actionConfirm
                                    : request.confirmText,
                                size: BtnSize.l,
                                kind: request.danger
                                    ? BtnKind.danger
                                    : BtnKind.primary,
                                expand: true,
                                onTap: _confirm,
                              ),
                            ),
                          ],
                        ),
                      ],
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
