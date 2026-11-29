import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/pages/plugin_install.dart';
import 'package:yesplaymusic/pages/plugin_settings.dart';
import 'package:yesplaymusic/pages/plugin_ui.dart';
import 'package:yesplaymusic/plugin/installer.dart';
import 'package:yesplaymusic/plugin/manifest.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

String _writeNavPlugin(String root) {
  final dir = p.join(root, 'nav-fixture');
  File(p.join(dir, 'plugin.json'))
    ..parent.createSync(recursive: true)
    ..writeAsStringSync(
      jsonEncode({
        'id': 'navfixture',
        'name': 'Nav Fixture',
        'version': '1.0.0',
        'main': 'index.js',
        'navigation': [
          {'title': '排行榜', 'page': 'charts'},
        ],
      }),
    );
  File(
    p.join(dir, 'index.js'),
  ).writeAsStringSync('export function search() { return { tracks: [] }; }\n');
  return dir;
}

void _expectNavChipHasNoIcon() {
  final chips = find
      .byType(InfoChip)
      .evaluate()
      .map((e) => e.widget as InfoChip)
      .toList();
  final nav = chips.where((c) => c.label == '排行榜').toList();
  expect(nav, hasLength(1));
  expect(nav.single.icon, isNull);
  expect(chips.where((c) => c.label != '排行榜'), isNotEmpty);
}

Future<void> _closeDialog(WidgetTester t) async {
  final close = find.byWidgetPredicate(
    (w) => w is IconBtn && w.icon == 'close',
  );
  t.widget<IconBtn>(close.first).onTap?.call();
  await _frames(t);
}

Future<GlobalKey> _boot(WidgetTester t, AppState app) async {
  t.view.physicalSize = const Size(1280, 800);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final probe = GlobalKey();
  await t.pumpWidget(
    appFor(
      app,
      child: SizedBox.expand(key: probe),
      locale: const Locale('zh'),
    ),
  );
  await _frames(t);
  return probe;
}

void main() {
  setUpAll(prepareEnv);

  testWidgets('plugin settings renders custom navigation chips without icons', (
    t,
  ) async {
    final app = AppState();
    addTearDown(app.dispose);
    final temp = Directory.systemTemp.createTempSync('ypm_nav_chip_test_');
    addTearDown(() {
      try {
        temp.deleteSync(recursive: true);
      } catch (_) {}
    });
    final dir = _writeNavPlugin(temp.path);
    final mf = PluginManifest.parse(
      File(p.join(dir, 'plugin.json')).readAsStringSync(),
    );
    final probe = await _boot(t, app);

    showPluginSettings(probe.currentContext!, mf, dir);
    await _frames(t);

    expect(t.takeException(), isNull);
    _expectNavChipHasNoIcon();
    await _closeDialog(t);
  });

  testWidgets(
    'plugin install review renders custom navigation chips without icons',
    (t) async {
      final app = AppState();
      addTearDown(app.dispose);
      final temp = Directory.systemTemp.createTempSync('ypm_nav_chip_test_');
      addTearDown(() {
        try {
          temp.deleteSync(recursive: true);
        } catch (_) {}
      });
      final source = _writeNavPlugin(temp.path);
      final pkg = (await t.runAsync(
        () => fetchPluginFromFolder(source, pluginsRoot: AppState.pluginsDir()),
      ))!;
      addTearDown(pkg.discard);
      final probe = await _boot(t, app);

      showInstallPlugin(probe.currentContext!, package: pkg);
      await _frames(t);

      expect(t.takeException(), isNull);
      _expectNavChipHasNoIcon();
      await _closeDialog(t);
    },
  );
}
