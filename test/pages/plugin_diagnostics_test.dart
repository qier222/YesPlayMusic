import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/plugin_diagnostics.dart';
import 'package:yesplaymusic/plugin/diagnostics.dart';
import 'package:yesplaymusic/state.dart';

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
        l.pluginDiagnosticsKindConsole,
        l.pluginDiagnosticsKindLifecycle,
        l.pluginDiagnosticsKindCall,
        l.pluginDiagnosticsOk,
        l.pluginDiagnosticsFailed,
      ];
      for (final v in values) {
        expect(v, isNotEmpty, reason: 'locale=${loc.toLanguageTag()}');
      }
    }
  });

  testWidgets('diagnostics dialog shows, expands, copies, and clears entries', (
    t,
  ) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final d = app.pluginDiagnostics('/tmp/fixture-plugin');
    d.console('log', 'hello');
    d.call(
      PluginCallTrace(
        op: 'search',
        startedAt: DateTime.now(),
        duration: const Duration(milliseconds: 12),
        success: false,
        error: 'diagnostic boom',
        detail: 'at search (index.js:10)',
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
    expect(find.text('hello'), findsOneWidget);
    expect(find.text('diagnostic boom'), findsOneWidget);

    await t.tap(find.text('diagnostic boom'));
    await _frames(t);
    expect(t.takeException(), isNull);
    expect(find.byType(EditableText), findsWidgets);

    await t.tap(find.text('复制'));
    await _frames(t);
    expect(copied, contains('call/search failed'));
    expect(copied, contains('at search (index.js:10)'));

    await t.tap(find.text('清除'));
    await _frames(t);
    expect(d.entries, isEmpty);
    expect(find.text('还没有诊断记录'), findsOneWidget);
    expect(t.takeException(), isNull);
    await t.pump(const Duration(seconds: 2));
  });
}
