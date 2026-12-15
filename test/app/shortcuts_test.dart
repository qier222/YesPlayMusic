import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/global_shortcuts.dart';
import 'package:yesplaymusic/shortcuts.dart';
import 'package:yesplaymusic/state.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('KeyBinding & ShortcutConfig', () {
    test('defaults match macOS and Windows/Linux conventions', () {
      final mac = ShortcutConfig.defaults(mac: true);
      expect(mac.globalEnabled, isTrue);
      expect(
        mac.appBindings[ShortcutAction.playPause],
        const KeyBinding(key: 'Space'),
      );
      expect(
        mac.appBindings[ShortcutAction.next],
        const KeyBinding(key: 'ArrowRight', meta: true),
      );
      expect(
        mac.globalBindings[ShortcutAction.playPause],
        const KeyBinding(key: 'P', alt: true, meta: true),
      );
      expect(mac.globalBindings[ShortcutAction.mute], isNull);
      expect(mac.globalBindings[ShortcutAction.likeCurrent], isNull);
      expect(mac.globalBindings[ShortcutAction.search], isNull);

      final win = ShortcutConfig.defaults(mac: false);
      expect(
        win.appBindings[ShortcutAction.next],
        const KeyBinding(key: 'ArrowRight', ctrl: true),
      );
      expect(
        win.globalBindings[ShortcutAction.playPause],
        const KeyBinding(key: 'P', ctrl: true, alt: true),
      );
    });

    test('KeyBinding serialization round-trips across all key categories', () {
      const cases = [
        KeyBinding(key: 'Space'),
        KeyBinding(key: 'P', alt: true, meta: true),
        KeyBinding(key: 'F8', ctrl: true, shift: true),
        KeyBinding(key: 'BracketLeft', meta: true),
        KeyBinding(
          key: 'Slash',
          ctrl: true,
          alt: true,
          shift: true,
          meta: true,
        ),
        KeyBinding(key: 'ArrowUp', alt: true),
      ];
      for (final b in cases) {
        final spec = b.toSpec();
        expect(KeyBinding.tryParse(spec), b, reason: spec);
      }
      expect(KeyBinding.tryParse(''), isNull);
      expect(KeyBinding.tryParse('unknownMod+A'), isNull);
      expect(KeyBinding.tryParse('ctrl+NonExistentKey'), isNull);
    });

    test('ShortcutConfig JSON round-trip and backward-compatible upgrade', () {
      final initial = ShortcutConfig.defaults(mac: true)
          .withGlobalEnabled(false)
          .withBinding(
            ShortcutScope.app,
            ShortcutAction.mute,
            const KeyBinding(key: 'M', meta: true),
          )
          .withBinding(ShortcutScope.global, ShortcutAction.playPause, null);

      final restored = ShortcutConfig.fromJson(initial.toJson(), mac: true);
      expect(restored, initial);
      expect(restored.globalEnabled, isFalse);
      expect(restored.globalBindings[ShortcutAction.playPause], isNull);

      // Missing/corrupt prefs fall back cleanly to defaults.
      expect(
        ShortcutConfig.fromJson(null, mac: true),
        ShortcutConfig.defaults(mac: true),
      );
      expect(
        ShortcutConfig.fromJson('corrupt', mac: true),
        ShortcutConfig.defaults(mac: true),
      );

      // Partial prefs keep defaults for missing keys while honoring explicit null.
      final partial = ShortcutConfig.fromJson({
        'globalEnabled': true,
        'app': {'playPause': null},
        'global': {
          // Global binding without modifier is ignored and falls back to default.
          'playPause': 'P',
        },
      }, mac: true);
      expect(partial.appBindings[ShortcutAction.playPause], isNull);
      expect(
        partial.appBindings[ShortcutAction.next],
        ShortcutConfig.defaults(mac: true).appBindings[ShortcutAction.next],
      );
      expect(
        partial.globalBindings[ShortcutAction.playPause],
        const KeyBinding(key: 'P', alt: true, meta: true),
      );
    });

    test('conflict detection and replacement are scoped per-scope', () {
      final cfg = ShortcutConfig.defaults(mac: true);
      const nextGlobal = KeyBinding(key: 'ArrowRight', alt: true, meta: true);

      // Same scope conflict detected.
      expect(
        cfg.findConflict(
          ShortcutScope.global,
          nextGlobal,
          excluding: ShortcutAction.prev,
        ),
        ShortcutAction.next,
      );
      // Same action excluded does not self-conflict.
      expect(
        cfg.findConflict(
          ShortcutScope.global,
          nextGlobal,
          excluding: ShortcutAction.next,
        ),
        isNull,
      );
      // Different scope does not conflict.
      expect(
        cfg.findConflict(
          ShortcutScope.app,
          nextGlobal,
          excluding: ShortcutAction.prev,
        ),
        isNull,
      );

      // Replace clears the previously bound action in that scope.
      final replaced = cfg.withBinding(
        ShortcutScope.global,
        ShortcutAction.prev,
        nextGlobal,
        replaceConflict: true,
      );
      expect(replaced.globalBindings[ShortcutAction.prev], nextGlobal);
      expect(replaced.globalBindings[ShortcutAction.next], isNull);
      // In-app binding for next is untouched.
      expect(
        replaced.appBindings[ShortcutAction.next],
        cfg.appBindings[ShortcutAction.next],
      );
    });
  });

  group('AppState persistence & GlobalShortcutService', () {
    late AppState app;

    setUp(() {
      app = AppState();
      app.resetShortcuts();
    });

    tearDown(() {
      app.resetShortcuts();
      app.dispose();
    });

    test(
      'persists shortcut changes and global toggle across AppState restart',
      () {
        app.setGlobalShortcutsEnabled(false);
        app.setShortcutBinding(
          ShortcutScope.global,
          ShortcutAction.mute,
          const KeyBinding(key: 'M', ctrl: true, shift: true),
        );
        app.setShortcutBinding(
          ShortcutScope.app,
          ShortcutAction.mute,
          const KeyBinding(key: 'K', meta: true),
        );
        app.dispose();

        app = AppState();
        expect(app.shortcuts.globalEnabled, isFalse);
        expect(
          app.shortcuts.globalBindings[ShortcutAction.mute],
          const KeyBinding(key: 'M', ctrl: true, shift: true),
        );
        expect(
          app.shortcuts.appBindings[ShortcutAction.mute],
          const KeyBinding(key: 'K', meta: true),
        );

        app.resetShortcuts();
        expect(app.shortcuts, ShortcutConfig.defaults());
      },
    );

    test(
      'GlobalShortcutService syncs registrations and handles native triggers',
      () async {
        const channel = MethodChannel('yesplaymusic/hotkeys_test');
        final calls = <MethodCall>[];
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(channel, (call) async {
              calls.add(call);
              if (call.method == 'register') return <String>[];
              return null;
            });
        addTearDown(() {
          TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
              .setMockMethodCallHandler(channel, null);
        });

        final service = GlobalShortcutService(
          app,
          channel: channel,
          supported: true,
        );
        service.attach();

        // Initial sync registers default global bindings.
        expect(calls.length, 1);
        expect(calls.last.method, 'register');
        final initArgs = calls.last.arguments as Map;
        expect(initArgs['enabled'], isTrue);
        expect((initArgs['bindings'] as List).length, 5);

        // In-app binding change does NOT re-register global hotkeys.
        app.setShortcutBinding(
          ShortcutScope.app,
          ShortcutAction.mute,
          const KeyBinding(key: 'M', meta: true),
        );
        expect(calls.length, 1);

        // Global binding change DOES re-register.
        app.setShortcutBinding(
          ShortcutScope.global,
          ShortcutAction.mute,
          const KeyBinding(key: 'M', alt: true, meta: true),
        );
        expect(calls.length, 2);
        expect(((calls.last.arguments as Map)['bindings'] as List).length, 6);

        // Incoming native trigger executes the action.
        final wasMuted = app.muted;
        await TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .handlePlatformMessage(
              channel.name,
              const StandardMethodCodec().encodeMethodCall(
                const MethodCall('trigger', 'mute'),
              ),
              (_) {},
            );
        expect(app.muted, !wasMuted);

        // While editingShortcut is true, native trigger is ignored.
        app.editingShortcut = true;
        await TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .handlePlatformMessage(
              channel.name,
              const StandardMethodCodec().encodeMethodCall(
                const MethodCall('trigger', 'mute'),
              ),
              (_) {},
            );
        expect(app.muted, !wasMuted);
        app.editingShortcut = false;
        if (app.muted != wasMuted) app.toggleMute();

        // Disabling global shortcuts sends enabled: false with empty bindings.
        app.setGlobalShortcutsEnabled(false);
        expect(calls.length, 3);
        expect((calls.last.arguments as Map)['enabled'], isFalse);
        expect((calls.last.arguments as Map)['bindings'], isEmpty);

        // Detach unregisters all hotkeys cleanly.
        await service.detach();
        expect(calls.last.method, 'unregisterAll');
      },
    );
  });

  group('ShortcutHandler dynamic in-app dispatch', () {
    testWidgets('uses customized in-app binding and respects editingShortcut', (
      t,
    ) async {
      final app = AppState();
      app.resetShortcuts();
      final handler = ShortcutHandler(app)..attach();
      addTearDown(() {
        handler.detach();
        app.resetShortcuts();
        app.dispose();
      });

      // Rebind mute to plain M.
      app.setShortcutBinding(
        ShortcutScope.app,
        ShortcutAction.mute,
        const KeyBinding(key: 'M'),
      );
      final initialMuted = app.muted;

      await t.sendKeyDownEvent(LogicalKeyboardKey.keyM);
      await t.sendKeyUpEvent(LogicalKeyboardKey.keyM);
      expect(app.muted, !initialMuted);

      // While editing a shortcut, pressing M does not toggle mute.
      app.editingShortcut = true;
      await t.sendKeyDownEvent(LogicalKeyboardKey.keyM);
      await t.sendKeyUpEvent(LogicalKeyboardKey.keyM);
      expect(app.muted, !initialMuted);
      app.editingShortcut = false;
      if (app.muted != initialMuted) app.toggleMute();
      // Flush AppState's debounced player-state save timer before test ends.
      await t.pump(const Duration(seconds: 3));
    });
  });

  group('close window shortcut', () {
    const channel = MethodChannel('yesplaymusic/window');
    final calls = <MethodCall>[];

    setUp(() {
      calls.clear();
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, (call) async {
            calls.add(call);
            return null;
          });
    });

    tearDown(() {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, null);
    });

    test('built-in closeWindow sends close to the window channel', () {
      final matches = builtInShortcuts.where((s) => s.id == 'closeWindow');
      expect(
        matches,
        hasLength(1),
        reason: 'builtInShortcuts has no closeWindow entry',
      );
      final app = AppState();
      addTearDown(app.dispose);

      expect(matches.single.run(app), isTrue);
      expect(calls.map((c) => c.method), ['close']);
    });

    testWidgets('primary modifier + W closes the window', (t) async {
      final app = AppState();
      app.resetShortcuts();
      final handler = ShortcutHandler(app)..attach();
      addTearDown(() {
        handler.detach();
        app.resetShortcuts();
        app.dispose();
      });

      // ⌘W on macOS hosts, Ctrl+W elsewhere: the primary modifier is the
      // platform's command key (see _cmd in shortcuts.dart).
      final mod = Platform.isMacOS
          ? LogicalKeyboardKey.metaLeft
          : LogicalKeyboardKey.controlLeft;
      await t.sendKeyDownEvent(mod);
      await t.sendKeyDownEvent(LogicalKeyboardKey.keyW);
      await t.sendKeyUpEvent(LogicalKeyboardKey.keyW);
      await t.sendKeyUpEvent(mod);
      expect(calls.map((c) => c.method), ['close']);

      // Flush AppState's debounced player-state save timer before test ends.
      await t.pump(const Duration(seconds: 3));
    });
  });
}
