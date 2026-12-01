// Sidebar nav icon colors: semi-transparent white/black in the dark theme,
// compositing to the opaque P.ink / P.muted tones over plain P.ground.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Finder navIco(String name) => find.descendant(
  of: find.byType(Rail),
  matching: find.byWidgetPredicate(
    (w) =>
        w is Image &&
        w.image is AssetImage &&
        (w.image as AssetImage).assetName == 'assets/icons/png/24/$name.png',
  ),
);

void main() {
  late AppState app;

  setUpAll(prepareEnv);
  setUp(() {
    app = AppState();
    app.clearQueue();
  });
  tearDown(() => app.dispose());

  testWidgets('nav icons use translucent tints in the dark theme', (t) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(appFor(app, child: const Shell()));
    await _frames(t);

    expect(t.takeException(), isNull);
    expect(find.byType(Rail), findsOneWidget);

    // On the start page the library tab is active, every other tab inactive.
    final active = t.widget<Image>(navIco('library'));
    expect(active.color, const Color(0xF2FFFFFF));
    for (final name in ['search', 'gear']) {
      final inactive = t.widget<Image>(navIco(name));
      expect(inactive.color, const Color(0xA8FFFFFF), reason: name);
    }
  });
}
