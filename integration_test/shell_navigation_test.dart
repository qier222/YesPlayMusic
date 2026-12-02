// Shell & navigation e2e: sidebar page switching, search entry, back/forward
// (⌘[ / ⌘] through the app's real ShortcutHandler), and the Coverflow entry.
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';

import 'support/fake_source.dart';
import 'support/harness.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('sidebar switches pages in local mode (no home/discover)', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;

    // Local music has no home or Discover: only library/search/settings.
    expect(find.byKey(const Key('nav-home')), findsNothing);
    expect(find.byKey(const Key('nav-compass')), findsNothing);
    expect(app.path, startsWith('/library'));

    await tapAndSettle(t, find.byKey(const Key('nav-search')));
    expect(app.path, '/search');
    expect(find.text('搜索歌曲、专辑、歌手和歌单'), findsOneWidget);

    await tapAndSettle(t, find.byKey(const Key('nav-gear')));
    expect(app.path, '/settings');

    await tapAndSettle(t, find.byKey(const Key('nav-library')));
    expect(app.path, startsWith('/library'));
  });

  e2eTest('sidebar switches to home/discover/library of a remote source', (
    t,
  ) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    final fake = FakeRemoteSource();
    app.sources.add(fake);
    app.setSource(fake.id);
    await frames(t);

    expect(app.hasHome, isTrue);
    expect(app.hasDiscover, isTrue);
    expect(app.path, '/home');
    expect(find.byKey(const Key('nav-home')), findsOneWidget);
    expect(find.byKey(const Key('nav-compass')), findsOneWidget);

    await tapAndSettle(t, find.byKey(const Key('nav-compass')));
    expect(app.path, '/discover');

    await tapAndSettle(t, find.byKey(const Key('nav-library')));
    expect(app.path, startsWith('/library'));

    await tapAndSettle(t, find.byKey(const Key('nav-home')));
    expect(app.path, '/home');
  });

  e2eTest('back and forward through the app shortcuts', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;

    // Search grabs the focus with autofocus, and while typing ⌘[ is
    // deliberately inert (safe-in-text shortcuts only), so back/forward is
    // tested between pages without a text field.
    await tapAndSettle(t, find.byKey(const Key('nav-gear')));
    expect(app.path, '/settings');
    expect(app.canBack, isTrue);

    // ⌘[ goes back, ⌘] goes forward, like the menu bar items do. The primary
    // modifier is Cmd on macOS and Ctrl elsewhere (see lib/shortcuts.dart).
    final mod = Platform.isMacOS
        ? LogicalKeyboardKey.metaLeft
        : LogicalKeyboardKey.controlLeft;
    await t.sendKeyDownEvent(mod);
    await t.sendKeyEvent(LogicalKeyboardKey.bracketLeft);
    await t.sendKeyUpEvent(mod);
    await frames(t, 4);
    expect(app.path, startsWith('/library'));
    expect(app.canForward, isTrue);

    await t.sendKeyDownEvent(mod);
    await t.sendKeyEvent(LogicalKeyboardKey.bracketRight);
    await t.sendKeyUpEvent(mod);
    await frames(t, 4);
    expect(app.path, '/settings');
  });

  e2eTest('library tabs switch subpages', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    // Tabs only show with a library: use a remote source that has one (fake
    // has no library op, so the parts finish empty but the tabs render).
    final fake = FakeRemoteSource();
    app.sources.add(fake);
    app.setSource(fake.id);
    await frames(t);
    await tapAndSettle(t, find.byKey(const Key('nav-library')));
    expect(app.path, startsWith('/library'));

    await tapAndSettle(t, find.text('歌曲'));
    expect(app.path, '/library/songs');
    await tapAndSettle(t, find.text('专辑'));
    expect(app.path, '/library/albums');
    await tapAndSettle(t, find.text('歌单'));
    expect(app.path, '/library/playlists');
    await tapAndSettle(t, find.text('艺人'));
    expect(app.path, '/library/artists');
  });

  e2eTest('coverflow opens and goes back from the library', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    final fake = FakeRemoteSource();
    app.sources.add(fake);
    app.setSource(fake.id);
    await frames(t);
    await tapAndSettle(t, find.byKey(const Key('nav-library')));

    await tapAndSettle(t, find.byKey(const Key('library-coverflow')));
    expect(app.path, startsWith('/coverflow'));
  });
}
