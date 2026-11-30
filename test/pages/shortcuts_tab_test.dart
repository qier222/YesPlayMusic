import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/shortcuts_tab.dart';
import 'package:yesplaymusic/shortcuts.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  setUpAll(prepareEnv);

  late AppState app;

  setUp(() {
    app = AppState();
    app.resetShortcuts();
  });

  tearDown(() {
    app.resetShortcuts();
    app.dispose();
  });

  Future<void> flushTimers(WidgetTester t) =>
      t.pump(const Duration(seconds: 3));

  Future<void> mount(
    WidgetTester t, {
    bool isMac = true,
    bool supportsMediaKeys = true,
  }) async {
    t.view.physicalSize = const Size(1440, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    await t.pumpWidget(
      appFor(
        app,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(40),
          child: ShortcutsTab(
            supportsMediaKeys: supportsMediaKeys,
            isMacOverride: isMac,
          ),
        ),
      ),
    );
    await _frames(t);
  }

  testWidgets(
    'renders table, global toggle, media keys, and disables global column when off',
    (t) async {
      await mount(t, isMac: true, supportsMediaKeys: true);

      expect(find.text('启用全局快捷键'), findsOneWidget);
      expect(find.text('恢复默认'), findsOneWidget);
      expect(find.text('操作'), findsOneWidget);
      expect(find.text('应用内'), findsOneWidget);
      expect(find.text('全局'), findsOneWidget);
      expect(find.text('播放 / 暂停'), findsOneWidget);
      expect(find.text('喜欢 / 取消喜欢'), findsOneWidget);
      expect(find.text('打开搜索'), findsOneWidget);
      expect(find.text('媒体键'), findsOneWidget);
      expect(find.text('键盘媒体键与耳机按键'), findsOneWidget);

      // Turning off global toggle prevents opening global slot editor.
      await t.tap(find.byKey(const ValueKey('shortcuts-global-toggle')));
      await _frames(t);
      expect(app.shortcuts.globalEnabled, isFalse);

      await t.tap(
        find.byKey(const ValueKey('slot-global-playPause')),
        warnIfMissed: false,
      );
      await _frames(t);
      expect(
        find.byKey(const ValueKey('shortcut-editor-popover')),
        findsNothing,
      );
      await flushTimers(t);
    },
  );

  testWidgets(
    'macOS popover: multi-select modifiers, mini QWERTY, More Keys, direct key press',
    (t) async {
      await mount(t, isMac: true);

      // Open global slot for "mute" (initially unset).
      await t.tap(find.byKey(const ValueKey('slot-global-mute')));
      await _frames(t);
      expect(
        find.byKey(const ValueKey('shortcut-editor-popover')),
        findsOneWidget,
      );
      expect(app.editingShortcut, isTrue);

      // macOS modifier labels present.
      expect(find.text('Control'), findsOneWidget);
      expect(find.text('Option'), findsOneWidget);
      expect(find.text('Shift'), findsOneWidget);
      expect(find.text('Command'), findsOneWidget);

      // Select a main key without modifiers: global scope requires >= 1 modifier.
      await t.tap(find.byKey(const ValueKey('key-M')));
      await _frames(t);
      await t.tap(find.byKey(const ValueKey('shortcut-editor-confirm')));
      await _frames(t);
      // Still open because confirm is disabled without modifier.
      expect(
        find.byKey(const ValueKey('shortcut-editor-popover')),
        findsOneWidget,
      );

      // Toggle Shift + Command modifiers.
      await t.tap(find.byKey(const ValueKey('mod-shift')));
      await t.tap(find.byKey(const ValueKey('mod-meta')));
      await _frames(t);

      // Switch to More Keys and pick F8.
      await t.tap(find.byKey(const ValueKey('shortcut-more-keys-toggle')));
      await _frames(t);
      expect(find.byKey(const ValueKey('key-F8')), findsOneWidget);
      expect(find.byKey(const ValueKey('key-Minus')), findsOneWidget);
      await t.tap(find.byKey(const ValueKey('key-F8')));
      await _frames(t);

      // Switch back to Common Keys.
      await t.tap(find.byKey(const ValueKey('shortcut-more-keys-toggle')));
      await _frames(t);
      expect(find.byKey(const ValueKey('key-Q')), findsOneWidget);

      // Direct physical key press F9 auto-switches to More Keys and selects F9.
      await t.sendKeyDownEvent(LogicalKeyboardKey.f9);
      await t.sendKeyUpEvent(LogicalKeyboardKey.f9);
      await _frames(t);
      expect(find.byKey(const ValueKey('key-F9')), findsOneWidget);

      // Confirm saves Shift + Command + F9.
      await t.tap(find.byKey(const ValueKey('shortcut-editor-confirm')));
      await _frames(t);
      expect(
        find.byKey(const ValueKey('shortcut-editor-popover')),
        findsNothing,
      );
      expect(app.editingShortcut, isFalse);
      expect(
        app.shortcuts.globalBindings[ShortcutAction.mute],
        const KeyBinding(key: 'F9', shift: true, meta: true),
      );
      await flushTimers(t);
    },
  );

  testWidgets('Windows/Linux popover shows Ctrl/Alt/Shift/Win modifiers', (
    t,
  ) async {
    await mount(t, isMac: false, supportsMediaKeys: false);
    expect(find.text('媒体键'), findsNothing);

    await t.tap(find.byKey(const ValueKey('slot-global-prev')));
    await _frames(t);
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('mod-ctrl')),
        matching: find.text('Ctrl'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('mod-alt')),
        matching: find.text('Alt'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('mod-shift')),
        matching: find.text('Shift'),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('mod-meta')),
        matching: find.text('Win'),
      ),
      findsOneWidget,
    );
    expect(find.text('Command'), findsNothing);
    await flushTimers(t);
  });

  testWidgets(
    'conflict banner shows used-by action and Replace clears previous owner',
    (t) async {
      await mount(t, isMac: true);
      final expectedNext =
          ShortcutConfig.defaults().globalBindings[ShortcutAction.next]!;

      // Open global slot for "prev", change key to → (used by "next").
      await t.tap(find.byKey(const ValueKey('slot-global-prev')));
      await _frames(t);

      await t.tap(find.byKey(const ValueKey('key-ArrowRight')));
      await _frames(t);

      expect(
        find.byKey(const ValueKey('shortcut-conflict-banner')),
        findsOneWidget,
      );
      expect(find.text('已用于「下一首」'), findsOneWidget);
      expect(find.text('替换'), findsOneWidget);

      // Click Replace: prev takes next's binding, next becomes null.
      await t.tap(find.byKey(const ValueKey('shortcut-editor-confirm')));
      await _frames(t);
      expect(
        find.byKey(const ValueKey('shortcut-editor-popover')),
        findsNothing,
      );
      expect(app.shortcuts.globalBindings[ShortcutAction.prev], expectedNext);
      expect(app.shortcuts.globalBindings[ShortcutAction.next], isNull);

      // Clear removes the binding; Reset Defaults restores everything.
      await t.tap(find.byKey(const ValueKey('slot-global-prev')));
      await _frames(t);
      await t.tap(find.byKey(const ValueKey('shortcut-editor-clear')));
      await _frames(t);
      expect(app.shortcuts.globalBindings[ShortcutAction.prev], isNull);

      await t.tap(find.byKey(const ValueKey('shortcuts-reset-defaults')));
      await _frames(t);
      expect(app.shortcuts, ShortcutConfig.defaults());
      await flushTimers(t);
    },
  );
}
