import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/plugin_diagnostics.dart';
import 'package:yesplaymusic/plugin/diagnostics.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui/selection_gestures.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

void main() {
  setUpAll(prepareEnv);

  test('plugin diagnostics l10n keys exist in all 17 locales', () {
    expect(AppLocalizations.supportedLocales, hasLength(17));
    for (final loc in AppLocalizations.supportedLocales) {
      final l = lookupAppLocalizations(loc);
      final values = [
        l.pluginDiagnostics,
        l.pluginDiagnosticsEmpty,
        l.pluginDiagnosticsEmptySub,
      ];
      for (final v in values) {
        expect(v, isNotEmpty, reason: 'locale=${loc.toLanguageTag()}');
      }
    }
  });

  testWidgets('diagnostics dialog shows a selectable plain-text log', (
    t,
  ) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final d = app.pluginDiagnostics('/tmp/fixture-plugin');
    d.console('log', 'hello\nsecond line');
    d.console('log', 'hello\nsecond line');
    d.console('log', 'hello\nsecond line');
    d.call(
      PluginCallTrace(
        op: 'search',
        startedAt: DateTime.now(),
        duration: const Duration(milliseconds: 12),
        success: false,
        error: 'diagnostic boom',
        detail: 'Error: diagnostic boom\n    at search (index.js:10)',
      ),
    );

    String? copied;
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
    messenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
      if (call.method == 'Clipboard.setData') {
        copied = (call.arguments as Map)['text'] as String?;
      }
      return null;
    });
    addTearDown(
      () => messenger.setMockMethodCallHandler(SystemChannels.platform, null),
    );

    final probe = GlobalKey();
    await t.pumpWidget(
      appFor(
        app,
        child: SizedBox.expand(key: probe),
        locale: const Locale('zh'),
      ),
    );
    await _frames(t);

    showPluginDiagnostics(
      probe.currentContext!,
      dir: '/tmp/fixture-plugin',
      name: 'Fixture',
    );
    await _frames(t);
    expect(t.takeException(), isNull);
    expect(find.textContaining('诊断日志'), findsOneWidget);

    // One read-only, selectable text area holds the whole log, with
    // multi-line output, stacks, repeat counts and failure metadata visible.
    final log = find.descendant(
      of: find.byType(SelectionGestures),
      matching: find.byType(EditableText),
    );
    expect(log, findsOneWidget);
    final field = t.widget<EditableText>(log);
    expect(field.readOnly, isTrue);
    expect(field.enableInteractiveSelection, isTrue);
    expect(field.maxLines, isNull);
    final visible = field.controller.text;
    expect(visible, contains('console/log ×3\n  hello\n  second line\n'));
    expect(visible, contains('call/search failed 12ms\n  diagnostic boom\n'));
    expect(visible, contains('      at search (index.js:10)'));

    // New entries land in the same text.
    d.lifecycle('loaded', 'Loaded');
    await _frames(t);
    expect(field.controller.text, endsWith('lifecycle/loaded\n  Loaded\n'));

    await t.tap(find.text('复制'));
    await _frames(t);
    expect(copied, field.controller.text);

    await t.tap(find.text('清除'));
    await _frames(t);
    expect(d.entries, isEmpty);
    expect(find.text('还没有诊断记录'), findsOneWidget);
    expect(t.takeException(), isNull);
    await t.pump(const Duration(seconds: 2));
  });
}
