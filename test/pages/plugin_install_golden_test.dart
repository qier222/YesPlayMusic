// Golden coverage of the plugin install dialog's link step: the local folder
// and .zip entries are quiet settings-style rows between the support hint and
// the primary footer, brightening with a soft tint on hover.
import 'package:file_selector_platform_interface/file_selector_platform_interface.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart' hide Image;
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/plugin_install.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _NullFileSelector extends FileSelectorPlatform {
  @override
  Future<String?> getDirectoryPath({
    String? initialDirectory,
    String? confirmButtonText,
  }) async => null;

  @override
  Future<XFile?> openFile({
    List<XTypeGroup>? acceptedTypeGroups,
    String? initialDirectory,
    String? confirmButtonText,
  }) async => null;
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

/// PNG icons decode on real async I/O that fake-test-zone pumping never lets
/// finish, so the first dialog would golden without its icons; decode them ahead.
Future<void> _warmIcons(WidgetTester t) async {
  final ctx = t.element(find.byType(WidgetsApp));
  await t.runAsync(() async {
    for (final name in ['folder', 'download']) {
      await precacheImage(AssetImage('assets/icons/png/16/$name.png'), ctx);
    }
    await precacheImage(const AssetImage('assets/icons/png/24/link.png'), ctx);
  });
}

void main() {
  setUpAll(prepareEnv);

  testWidgets('install dialog link step golden (dark)', (t) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    final platform = FileSelectorPlatform.instance;
    FileSelectorPlatform.instance = _NullFileSelector();
    addTearDown(() => FileSelectorPlatform.instance = platform);

    await t.pumpWidget(
      appFor(
        app,
        locale: const Locale('en'),
        child: Builder(
          builder: (ctx) => GestureDetector(
            onTap: () => showInstallPlugin(ctx),
            child: const Text('open'),
          ),
        ),
      ),
    );
    await _warmIcons(t);
    await t.tap(find.text('open'));
    await _frames(t);

    expect(find.text('Install from local folder…'), findsOneWidget);
    expect(find.text('Install from .zip…'), findsOneWidget);

    await expectLater(
      find.byType(WidgetsApp),
      matchesGoldenFile('goldens/plugin_install_link_step.png'),
    );

    // Hover state: the folder row brightens with a soft tint.
    final row = t.getCenter(find.text('Install from local folder…'));
    final gesture = await t.createGesture(kind: PointerDeviceKind.mouse);
    await gesture.addPointer(location: row);
    await gesture.moveTo(row);
    await _frames(t);
    await expectLater(
      find.byType(WidgetsApp),
      matchesGoldenFile('goldens/plugin_install_link_step_hover.png'),
    );
    await gesture.removePointer();

    await t.tap(find.text('Cancel'));
    await _frames(t);
  }, tags: 'goldens');

  testWidgets('install dialog link step golden (dark, German truncation)', (
    t,
  ) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    await t.pumpWidget(
      appFor(
        app,
        locale: const Locale('de'),
        child: Builder(
          builder: (ctx) => GestureDetector(
            onTap: () => showInstallPlugin(ctx),
            child: const Text('open'),
          ),
        ),
      ),
    );
    await _warmIcons(t);
    await t.tap(find.text('open'));
    await _frames(t);

    // Long German labels must fit the row layout without wrapping or
    // truncating: no exception is thrown.
    expect(t.takeException(), isNull);

    await expectLater(
      find.byType(WidgetsApp),
      matchesGoldenFile('goldens/plugin_install_link_step_de.png'),
    );

    await t.tap(find.text('Abbrechen'));
    await _frames(t);
  }, tags: 'goldens');
}
