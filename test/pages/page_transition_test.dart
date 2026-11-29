import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/pages/profile.dart';
import 'package:yesplaymusic/pages/remote.dart';
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

int _pageCount(WidgetTester t, Type type) => find
    .descendant(of: find.byType(PageHost), matching: find.byType(type))
    .evaluate()
    .length;

List<double> _pageXPositions(WidgetTester t, Type type) {
  final pages = find.descendant(
    of: find.byType(PageHost),
    matching: find.byType(type),
  );
  return [
    for (var i = 0; i < pages.evaluate().length; i++)
      t.getTopLeft(pages.at(i)).dx,
  ];
}

Future<void> _bootPageHost(WidgetTester t, AppState app) async {
  t.view.physicalSize = const Size(1280, 800);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(appFor(app, child: const PageHost()));
  await t.pump(const Duration(milliseconds: 100));
}

Future<void> _finishTransition(WidgetTester t) async {
  await t.pump(const Duration(milliseconds: 400));
  await t.pump();
}

void main() {
  setUpAll(prepareEnv);

  late AppState app;

  setUp(() {
    app = AppState();
    app.clearQueue();
  });
  tearDown(() => app.dispose());

  testWidgets('back navigation to an outgoing page does not duplicate it', (
    t,
  ) async {
    await _bootPageHost(t, app);

    app.open('/settings');
    await t.pump();
    await _finishTransition(t);
    expect(_pageCount(t, SettingsPage), 1);

    app.open('/profile');
    await t.pump();
    await t.pump(const Duration(milliseconds: 100));
    expect(_pageCount(t, SettingsPage), 1);
    expect(_pageCount(t, ProfilePage), 1);

    app.back();
    await t.pump();

    expect(app.path, '/settings');
    expect(_pageCount(t, SettingsPage), 1);
    expect(_pageCount(t, ProfilePage), 1);
  });

  testWidgets('repeated rapid navigation keeps at most two page subtrees', (
    t,
  ) async {
    await _bootPageHost(t, app);

    app.open('/settings');
    await t.pump();
    await _finishTransition(t);

    for (final route in [
      '/profile',
      '/search',
      '/settings',
      '/profile',
      '/search',
    ]) {
      app.open(route);
      await t.pump();
      await t.pump(const Duration(milliseconds: 40));
    }

    final pages =
        _pageCount(t, SettingsPage) +
        _pageCount(t, ProfilePage) +
        _pageCount(t, RemoteSearchPage);
    expect(pages, lessThanOrEqualTo(2));
  });

  testWidgets('reversing mid-transition moves pages back toward the right', (
    t,
  ) async {
    await _bootPageHost(t, app);

    app.open('/settings');
    await t.pump();
    await _finishTransition(t);

    app.open('/profile');
    await t.pump();
    await t.pump(const Duration(milliseconds: 120));

    app.back();
    await t.pump();
    await t.pump(const Duration(milliseconds: 16));
    final before = _pageXPositions(t, SettingsPage);
    await t.pump(const Duration(milliseconds: 50));
    final after = _pageXPositions(t, SettingsPage);

    expect(before, isNotEmpty);
    expect(after, hasLength(before.length));
    for (var i = 0; i < before.length; i++) {
      expect(
        after[i],
        greaterThanOrEqualTo(before[i]),
        reason: 'every Settings transition copy must retrace toward the right',
      );
    }
  });

  testWidgets('ordinary navigation animates instead of switching instantly', (
    t,
  ) async {
    await _bootPageHost(t, app);

    app.open('/settings');
    await t.pump();
    await _finishTransition(t);

    app.open('/profile');
    await t.pump();
    await t.pump(const Duration(milliseconds: 80));

    expect(_pageCount(t, SettingsPage), 1);
    expect(_pageCount(t, ProfilePage), 1);

    await _finishTransition(t);
    expect(_pageCount(t, SettingsPage), 0);
    expect(_pageCount(t, ProfilePage), 1);
  });

  testWidgets('library subpages still switch without a full-page transition', (
    t,
  ) async {
    await _bootPageHost(t, app);
    expect(_pageCount(t, LibraryPage), 1);

    app.open('/library/songs');
    await t.pump();
    await t.pump(const Duration(milliseconds: 80));

    expect(app.path, '/library/songs');
    expect(_pageCount(t, LibraryPage), 1);
    expect(t.widget<LibraryPage>(find.byType(LibraryPage)).tab, 'songs');
  });
}
