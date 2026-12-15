import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/shortcuts.dart';
import 'package:yesplaymusic/state.dart';

/// The Window menu's Close item, or null when the menu bar lost it.
PlatformMenuItem? closeItem(AppLocalizations l, AppState app) {
  final windowMenu = buildAppMenus(
    app,
    l,
  ).firstWhere((m) => m.label == l.menuBarWindow);
  for (final group in windowMenu.menus) {
    if (group is! PlatformMenuItemGroup) continue;
    for (final item in group.members) {
      if (item.label == l.actionClose) return item;
    }
  }
  return null;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test(
    'Window menu offers Close with the primary-modifier W activator',
    () async {
      final l = await AppLocalizations.delegate.load(const Locale('en'));
      final app = AppState();
      addTearDown(app.dispose);

      final close = closeItem(l, app);
      expect(close, isNotNull, reason: 'Window menu has no Close item');
      final shortcut = close!.shortcut;
      expect(
        shortcut,
        isA<SingleActivator>(),
        reason: 'Close item does not declare a key equivalent',
      );
      final activator = shortcut! as SingleActivator;
      expect(activator.trigger, LogicalKeyboardKey.keyW);
      // ⌘W on macOS, Ctrl+W elsewhere (the _cmd convention in shortcuts.dart).
      expect(activator.meta, Platform.isMacOS);
      expect(activator.control, !Platform.isMacOS);
    },
  );

  test('selecting Close sends close to the window channel', () async {
    const channel = MethodChannel('yesplaymusic/window');
    final calls = <MethodCall>[];
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(channel, (call) async {
          calls.add(call);
          return null;
        });
    addTearDown(() {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, null);
    });

    final l = await AppLocalizations.delegate.load(const Locale('en'));
    final app = AppState();
    addTearDown(app.dispose);

    final close = closeItem(l, app);
    expect(close, isNotNull, reason: 'Window menu has no Close item');
    close!.onSelected!();
    expect(calls.map((c) => c.method), ['close']);
  });
}
