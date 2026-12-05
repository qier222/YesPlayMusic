import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:intl/intl.dart';

import '../l10n/l10n.dart';
import '../plugin/diagnostics.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';

void showPluginDiagnostics(
  BuildContext context, {
  required String dir,
  required String name,
}) {
  final l = context.l10n;
  final diagnostics = context.appRead.pluginDiagnostics(dir);
  showDialogCard(
    context,
    title: '$name · ${l.pluginDiagnostics}',
    width: 680,
    body: (_) => _DiagnosticsView(diagnostics: diagnostics),
  );
}

String _logTime(DateTime at) {
  try {
    return DateFormat(
      'yyyy-MM-dd HH:mm:ss.SSS',
      currentLocale.toLanguageTag(),
    ).format(at);
  } catch (_) {
    return DateFormat('yyyy-MM-dd HH:mm:ss.SSS', 'en_US').format(at);
  }
}

class _DiagnosticsView extends StatefulWidget {
  const _DiagnosticsView({required this.diagnostics});
  final PluginDiagnostics diagnostics;

  @override
  State<_DiagnosticsView> createState() => _DiagnosticsViewState();
}

class _DiagnosticsViewState extends State<_DiagnosticsView> {
  final _text = TextEditingController();
  final _focus = FocusNode();
  final _scroll = ScrollController();

  /// Within this distance of the end counts as "following" the newest output.
  static const _stickSlack = 24.0;

  @override
  void initState() {
    super.initState();
    _text.text = widget.diagnostics.asText(_logTime);
    widget.diagnostics.addListener(_changed);
    _toEnd();
  }

  @override
  void didUpdateWidget(_DiagnosticsView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.diagnostics != widget.diagnostics) {
      oldWidget.diagnostics.removeListener(_changed);
      widget.diagnostics.addListener(_changed);
      _changed();
    }
  }

  @override
  void dispose() {
    widget.diagnostics.removeListener(_changed);
    _text.dispose();
    _focus.dispose();
    _scroll.dispose();
    super.dispose();
  }

  bool get _atEnd =>
      !_scroll.hasClients ||
      _scroll.position.pixels >= _scroll.position.maxScrollExtent - _stickSlack;

  void _toEnd() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scroll.hasClients) return;
      _scroll.jumpTo(_scroll.position.maxScrollExtent);
    });
  }

  void _changed() {
    final text = widget.diagnostics.asText(_logTime);
    if (text == _text.text) return;
    final follow = _atEnd;
    final sel = _text.selection;
    // Keep a selection the user is holding when it still fits; eviction of
    // old entries may shift it, which is acceptable for a live log.
    _text.value = TextEditingValue(
      text: text,
      selection: sel.isValid && sel.end <= text.length
          ? sel
          : const TextSelection.collapsed(offset: -1),
    );
    setState(() {});
    if (follow) _toEnd();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final empty = widget.diagnostics.entries.isEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            const Spacer(),
            Btn(
              label: l.actionCopy,
              size: BtnSize.s,
              enabled: !empty,
              onTap: () async {
                await Clipboard.setData(
                  ClipboardData(text: widget.diagnostics.asText(_logTime)),
                );
                showToast(L.mcpCopiedLabel(l.pluginDiagnostics));
              },
            ),
            const SizedBox(width: 8),
            Btn(
              label: l.actionClear,
              size: BtnSize.s,
              enabled: !empty,
              onTap: widget.diagnostics.clear,
            ),
          ],
        ),
        const SizedBox(height: 14),
        Flexible(
          child: empty
              ? Center(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 52),
                    child: EmptyMessage(
                      title: l.pluginDiagnosticsEmpty,
                      sub: l.pluginDiagnosticsEmptySub,
                    ),
                  ),
                )
              : Container(
                  decoration: squircle(12, color: P.surface),
                  padding: const EdgeInsets.symmetric(vertical: 4),
                  child: ScrollEdgeFade(
                    child: SingleChildScrollView(
                      controller: _scroll,
                      padding: const EdgeInsets.symmetric(
                        horizontal: 14,
                        vertical: 10,
                      ),
                      child: SelectionGestures(
                        builder: (_, key) => EditableText(
                          key: key,
                          rendererIgnoresPointer: true,
                          controller: _text,
                          focusNode: _focus,
                          readOnly: true,
                          showCursor: false,
                          enableInteractiveSelection: true,
                          style: ts(12, w: w500, c: P.ink, h: 1.5, tnum: true),
                          cursorColor: accent,
                          backgroundCursorColor: P.muted,
                          selectionColor: accent.withValues(alpha: 0.35),
                          maxLines: null,
                          scrollPhysics: const NeverScrollableScrollPhysics(),
                        ),
                      ),
                    ),
                  ),
                ),
        ),
      ],
    );
  }
}
