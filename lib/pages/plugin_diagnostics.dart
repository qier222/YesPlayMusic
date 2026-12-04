import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:intl/intl.dart';

import '../l10n/l10n.dart';
import '../plugin/diagnostics.dart';
import '../state.dart';
import '../theme.dart';
import '../ui.dart';
import 'plugin_ui.dart';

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

class _DiagnosticsView extends StatefulWidget {
  const _DiagnosticsView({required this.diagnostics});
  final PluginDiagnostics diagnostics;

  @override
  State<_DiagnosticsView> createState() => _DiagnosticsViewState();
}

class _DiagnosticsViewState extends State<_DiagnosticsView> {
  final _expanded = <PluginDiagnosticEntry>{};

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return ListenableBuilder(
      listenable: widget.diagnostics,
      builder: (context, _) {
        final entries = widget.diagnostics.entries;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                const Spacer(),
                Btn(
                  label: l.actionCopy,
                  size: BtnSize.s,
                  enabled: entries.isNotEmpty,
                  onTap: () async {
                    await Clipboard.setData(
                      ClipboardData(
                        text: widget.diagnostics.asText(
                          (at) => DateFormat(
                            'yyyy-MM-dd HH:mm:ss.SSS',
                            currentLocale.toLanguageTag(),
                          ).format(at),
                        ),
                      ),
                    );
                    showToast(L.mcpCopiedLabel(l.pluginDiagnostics));
                  },
                ),
                const SizedBox(width: 8),
                Btn(
                  label: l.actionClear,
                  size: BtnSize.s,
                  enabled: entries.isNotEmpty,
                  onTap: widget.diagnostics.clear,
                ),
              ],
            ),
            const SizedBox(height: 14),
            Flexible(
              child: entries.isEmpty
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.symmetric(vertical: 52),
                        child: EmptyMessage(
                          title: l.pluginDiagnosticsEmpty,
                          sub: l.pluginDiagnosticsEmptySub,
                        ),
                      ),
                    )
                  : ScrollEdgeFade(
                      fadeEnd: false,
                      child: ListView.builder(
                        reverse: true,
                        itemCount: entries.length,
                        itemBuilder: (context, index) => _EntryRow(
                          entry: entries[entries.length - 1 - index],
                          expanded: _expanded.contains(
                            entries[entries.length - 1 - index],
                          ),
                          onToggle: () {
                            final e = entries[entries.length - 1 - index];
                            setState(
                              () => _expanded.contains(e)
                                  ? _expanded.remove(e)
                                  : _expanded.add(e),
                            );
                          },
                        ),
                      ),
                    ),
            ),
          ],
        );
      },
    );
  }
}

class _SelectableDetail extends StatefulWidget {
  const _SelectableDetail({required this.text, required this.style});
  final String text;
  final TextStyle style;

  @override
  State<_SelectableDetail> createState() => _SelectableDetailState();
}

class _SelectableDetailState extends State<_SelectableDetail> {
  late final TextEditingController _controller;
  late final FocusNode _focus;

  @override
  void initState() {
    super.initState();
    _controller = TextEditingController(text: widget.text);
    _focus = FocusNode();
  }

  @override
  void didUpdateWidget(_SelectableDetail oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.text != widget.text) _controller.text = widget.text;
  }

  @override
  void dispose() {
    _controller.dispose();
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => SelectionGestures(
    builder: (_, key) => EditableText(
      key: key,
      rendererIgnoresPointer: true,
      controller: _controller,
      focusNode: _focus,
      readOnly: true,
      showCursor: false,
      enableInteractiveSelection: true,
      style: widget.style,
      cursorColor: accent,
      backgroundCursorColor: P.muted,
      selectionColor: accent.withValues(alpha: 0.35),
      maxLines: null,
      scrollPhysics: const NeverScrollableScrollPhysics(),
    ),
  );
}

class _EntryRow extends StatelessWidget {
  const _EntryRow({
    required this.entry,
    required this.expanded,
    required this.onToggle,
  });
  final PluginDiagnosticEntry entry;
  final bool expanded;
  final VoidCallback onToggle;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final e = entry;
    final tag = currentLocale.toLanguageTag();
    String time;
    try {
      time = DateFormat.Hms(tag).format(e.at);
    } catch (_) {
      time = DateFormat.Hms('en_US').format(e.at);
    }
    final canExpand = e.message.isNotEmpty || e.detail.isNotEmpty;
    final meta = _meta(l, e);
    return Tap(
      onTap: canExpand ? onToggle : null,
      cursor: canExpand ? SystemMouseCursors.click : SystemMouseCursors.basic,
      builder: (_, hover, pressed) => AnimatedContainer(
        duration: fast,
        decoration: BoxDecoration(
          color: pressed
              ? (P.dark ? wa(0.07) : ba(0.06))
              : hover && canExpand
              ? (P.dark ? wa(0.04) : ba(0.025))
              : const Color(0x00000000),
          border: Border(bottom: BorderSide(color: P.line)),
        ),
        padding: const EdgeInsets.symmetric(horizontal: 2, vertical: 10),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Ico(meta.icon, size: 16, color: meta.color),
                const SizedBox(width: 8),
                tx(time, 12, c: P.faint, tnum: true),
                const SizedBox(width: 10),
                UiBadge(meta.kind),
                const SizedBox(width: 8),
                Flexible(
                  child: tx(
                    meta.subject,
                    13,
                    w: w700,
                    c: meta.color == P.muted ? P.ink : meta.color,
                  ),
                ),
                if (e.duration != null) ...[
                  const SizedBox(width: 8),
                  tx(_duration(e.duration!, tag), 12, c: P.muted, tnum: true),
                ],
                if (e.repeat > 1) ...[
                  const SizedBox(width: 8),
                  tx(
                    '×${formatCount(e.repeat, currentLocale)}',
                    12,
                    w: w700,
                    c: P.muted,
                    tnum: true,
                  ),
                ],
                if (canExpand) ...[
                  const SizedBox(width: 8),
                  Ico(
                    expanded ? 'chevron-up' : 'chevron-down',
                    size: 16,
                    color: P.faint,
                  ),
                ],
              ],
            ),
            if (e.message.isNotEmpty) ...[
              const SizedBox(height: 6),
              Padding(
                padding: const EdgeInsets.only(left: 24),
                child: expanded
                    ? SizedBox(
                        width: double.infinity,
                        child: _SelectableDetail(
                          text: e.message,
                          style: ts(13, c: P.ink, h: 1.4),
                        ),
                      )
                    : tx(e.message, 13, c: P.ink, lines: 2, h: 1.4),
              ),
            ],
            if (expanded && e.detail.isNotEmpty && e.detail != e.message) ...[
              const SizedBox(height: 8),
              Container(
                width: double.infinity,
                margin: const EdgeInsets.only(left: 24),
                padding: const EdgeInsets.all(12),
                decoration: squircle(10, color: P.surface),
                child: _SelectableDetail(
                  text: e.detail,
                  style: ts(12, c: P.muted, h: 1.4),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  String _duration(Duration d, String tag) {
    final ms = d.inMicroseconds / 1000;
    final nf = NumberFormat.decimalPattern(tag)
      ..minimumFractionDigits = ms < 10 && ms != ms.roundToDouble() ? 1 : 0
      ..maximumFractionDigits = 1;
    return '${nf.format(ms)} ms';
  }

  ({String icon, String kind, String subject, Color color}) _meta(
    AppLocalizations l,
    PluginDiagnosticEntry e,
  ) {
    switch (e.kind) {
      case PluginDiagnosticKind.console:
        final color = e.level == 'error'
            ? errorColor
            : e.level == 'warn'
            ? warnColor
            : P.muted;
        return (
          icon: e.level == 'error' || e.level == 'warn'
              ? 'warning'
              : 'terminal',
          kind: l.pluginDiagnosticsKindConsole,
          subject: e.level,
          color: color,
        );
      case PluginDiagnosticKind.lifecycle:
        final bad = const {
          'loadFailed',
          'restartFailed',
          'stopped',
          'broken',
        }.contains(e.event);
        return (
          icon: bad ? 'warning' : 'info',
          kind: l.pluginDiagnosticsKindLifecycle,
          subject: e.event,
          color: bad ? errorColor : P.muted,
        );
      case PluginDiagnosticKind.call:
        final ok = e.success == true;
        return (
          icon: ok ? 'check-circle' : 'warning',
          kind: l.pluginDiagnosticsKindCall,
          subject:
              '${e.op} · ${ok ? l.pluginDiagnosticsOk : l.pluginDiagnosticsFailed}',
          color: ok ? P.muted : errorColor,
        );
    }
  }
}
