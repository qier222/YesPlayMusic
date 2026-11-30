import 'dart:convert';
import 'dart:io';
import 'dart:ui';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  void writeSkin(
    String pluginsDir, {
    String id = 'alice.paper',
    String ground = '#F4EFE6',
  }) {
    final dir = Directory(p.join(pluginsDir, id))..createSync(recursive: true);
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
      jsonEncode({
        'id': id,
        'kind': 'appearance',
        'name': 'Warm Paper',
        'version': '1.0.0',
      }),
    );
    File(p.join(dir.path, 'appearance.json')).writeAsStringSync(
      jsonEncode({
        'variants': [
          {
            'id': 'light',
            'name': 'Paper',
            'base': 'light',
            'tokens': {
              'colors': {'ground': ground, 'accent': '#B4532A'},
            },
          },
          {
            'id': 'dark',
            'name': 'Ink',
            'base': 'dark',
            'tokens': {
              'colors': {'ground': '#121316', 'accent': '#7AA2F7'},
            },
          },
        ],
      }),
    );
  }

  tearDown(() {
    final dir = Directory(AppState.pluginsDir());
    if (dir.existsSync()) dir.deleteSync(recursive: true);
    final prefs = File(p.join(AppState.supportDir(), 'prefs.json'));
    if (prefs.existsSync()) prefs.deleteSync();
    setActiveLook(ActiveLook.builtIn());
  });

  test('activates appearance, enforces trusted chrome on /settings and pushTrusted, and keeps/reverts', () async {
    writeSkin(AppState.pluginsDir());
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    expect(app.appearances.map((a) => a.id), ['alice.paper']);

    await app.setAppearance(
      'alice.paper',
      variant: 'light',
      confirm: true,
      timeout: const Duration(seconds: 2),
      loadFonts: false,
    );
    expect(app.activeAppearance?.id, 'alice.paper');
    expect(app.confirmingAppearance, isTrue);
    expect(P.ground, const Color(0xFFF4EFE6));
    expect(app.isDark, isFalse);

    // Confirming cancels auto-revert
    app.keepAppearance();
    expect(app.confirmingAppearance, isFalse);

    // Entering /settings keeps a readable custom appearance active (no jarring snap-back)
    app.go('/settings');
    expect(app.inTrustedChrome, isFalse);
    expect(activeLook.trusted, isFalse);
    expect(P.ground, const Color(0xFFF4EFE6));

    // Leaving /settings keeps custom appearance active
    app.back();
    expect(app.inTrustedChrome, isFalse);
    expect(P.ground, const Color(0xFFF4EFE6));

    // Trusted dialog pushes/pops built-in look
    app.pushTrusted();
    expect(app.inTrustedChrome, isTrue);
    expect(activeLook.trusted, isTrue);
    expect(P.ground, Palette.darkPalette.ground);
    app.popTrusted();
    expect(app.inTrustedChrome, isFalse);
    expect(P.ground, const Color(0xFFF4EFE6));
  });

  test('falls back to built-in palette on /settings if active appearance has unreadable contrast', () async {
    final dir = Directory(p.join(AppState.pluginsDir(), 'alice.blind'))
      ..createSync(recursive: true);
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
      jsonEncode({
        'id': 'alice.blind',
        'kind': 'appearance',
        'name': 'Unreadable',
      }),
    );
    File(p.join(dir.path, 'appearance.json')).writeAsStringSync(
      jsonEncode({
        'tokens': {
          'colors': {'ground': '#111111', 'ink': '#161616'},
        },
      }),
    );

    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    await app.setAppearance('alice.blind', confirm: false, loadFonts: false);
    expect(P.ground, const Color(0xFF111111));

    app.go('/settings');
    expect(activeLook.trusted, isTrue);
    expect(P.ground, Palette.darkPalette.ground);

    app.back();
    expect(activeLook.trusted, isFalse);
    expect(P.ground, const Color(0xFF111111));
  });

  test(
    'auto-keeps appearance after timeout and supports manual revert',
    () async {
      writeSkin(AppState.pluginsDir());
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();

      await app.setAppearance(
        'alice.paper',
        variant: 'light',
        confirm: true,
        timeout: const Duration(seconds: 1),
        loadFonts: false,
      );
      expect(app.activeAppearance?.id, 'alice.paper');
      expect(app.confirmingAppearance, isTrue);

      await Future<void>.delayed(const Duration(milliseconds: 1200));
      expect(app.activeAppearance?.id, 'alice.paper');
      expect(app.confirmingAppearance, isFalse);
      expect(P.ground, const Color(0xFFF4EFE6));

      // Manual revert restores previous appearance
      await app.setAppearance('', confirm: false, loadFonts: false);
      await app.setAppearance(
        'alice.paper',
        variant: 'light',
        confirm: true,
        timeout: const Duration(seconds: 10),
        loadFonts: false,
      );
      expect(app.confirmingAppearance, isTrue);
      await app.revertAppearance(loadFonts: false);
      expect(app.activeAppearance, isNull);
      expect(app.confirmingAppearance, isFalse);
      expect(P.ground, Palette.darkPalette.ground);
    },
  );

  test(
    'persists appearanceSmoothTransition toggle (defaults to true)',
    () async {
      final app = AppState();
      addTearDown(app.dispose);
      expect(app.appearanceSmoothTransition, isTrue);
      app.setAppearanceSmoothTransition(false);
      expect(app.appearanceSmoothTransition, isFalse);
      app.setAppearanceSmoothTransition(true);
      expect(app.appearanceSmoothTransition, isTrue);
    },
  );

  test('safeMode skips activation without erasing saved preference', () async {
    writeSkin(AppState.pluginsDir());
    final app1 = AppState();
    await app1.loadPlugins();
    await app1.setAppearance(
      'alice.paper',
      variant: 'light',
      confirm: false,
      loadFonts: false,
    );
    expect(app1.appearancePref, 'alice.paper:light');
    app1.dispose();

    final safeApp = AppState(safeMode: true);
    addTearDown(safeApp.dispose);
    await safeApp.loadPlugins();
    expect(safeApp.activeAppearance, isNull);
    expect(safeApp.appearancePref, 'alice.paper:light');
    expect(P.ground, Palette.darkPalette.ground);
  });

  test('turns off custom appearance after 3 surface render failures', () async {
    writeSkin(AppState.pluginsDir());
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    await app.setAppearance(
      'alice.paper',
      variant: 'light',
      confirm: false,
      loadFonts: false,
    );
    expect(app.activeAppearance, isNotNull);

    app.reportSurfaceError('playerBar', StateError('boom 1'));
    expect(app.activeAppearance, isNotNull);
    expect(app.brokenSurfaces, contains('playerBar'));

    app.reportSurfaceError('rail', StateError('boom 2'));
    expect(app.activeAppearance, isNotNull);

    app.reportSurfaceError('toast', StateError('boom 3'));
    expect(app.activeAppearance, isNull);
    expect(P.ground, Palette.darkPalette.ground);
  });

  test(
    'falls back to built-in when active appearance is removed on reload',
    () async {
      writeSkin(AppState.pluginsDir());
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      await app.setAppearance(
        'alice.paper',
        variant: 'light',
        confirm: false,
        loadFonts: false,
      );
      expect(app.activeAppearance?.id, 'alice.paper');

      // Remove directory on disk and reload
      Directory(p.join(AppState.pluginsDir(), 'alice.paper'))
          .deleteSync(recursive: true);
      await app.loadPlugins();
      expect(app.activeAppearance, isNull);
      expect(P.ground, Palette.darkPalette.ground);
    },
  );

  test(
    'exposes and applies custom swatches declared by active appearance',
    () async {
      final dir = Directory(p.join(AppState.pluginsDir(), 'alice.sw'))
        ..createSync(recursive: true);
      File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': 'alice.sw',
          'kind': 'appearance',
          'name': 'Custom Swatches',
        }),
      );
      File(p.join(dir.path, 'appearance.json')).writeAsStringSync(
        jsonEncode({
          'tokens': {
            'swatches': ['#112233', '#445566', '#778899'],
          },
        }),
      );

      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      await app.setAppearance('alice.sw', confirm: false, loadFonts: false);
      expect(app.activeSwatches, const [
        Color(0xFF112233),
        Color(0xFF445566),
        Color(0xFF778899),
      ]);
      app.setSwatch(2);
      expect(accent, const Color(0xFF778899));
    },
  );
}
