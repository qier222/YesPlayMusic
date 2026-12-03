import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

List<LibraryArtist> artists(int count) => [
  for (var i = 0; i < count; i++)
    LibraryArtist(
      id: 'artist-$i',
      name: 'Listed Artist $i',
      cover: 'artist-avatar-$i',
      route: '/artist/@local/artist-$i',
      weight: count - i,
    ),
];

void main() {
  setUpAll(prepareEnv);

  Future<(WidgetTester, _LibraryApp)> pumpArtists(
    WidgetTester tester,
    List<LibraryArtist> list,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.artists = list;
    await tester.pumpWidget(
      appFor(
        app,
        locale: const Locale('en'),
        child: const LibraryPage(tab: 'artists'),
      ),
    );
    await tester.pump();
    return (tester, app);
  }

  testWidgets(
    'large artist list builds rows lazily and keeps decoding covers at display size',
    (tester) async {
      final (_, _) = await pumpArtists(tester, artists(1000));

      expect(find.text('Listed Artist 0'), findsOneWidget);
      expect(find.text('Listed Artist 999'), findsNothing);
      final mounted = find.textContaining('Listed Artist').evaluate().length;
      expect(mounted, greaterThan(0));
      expect(
        mounted,
        lessThan(100),
        reason: 'a 1000-artist list must not instantiate every row',
      );

      final images = tester.widgetList<Image>(find.byType(Image)).toList();
      expect(images, isNotEmpty);
      expect(images.where((image) => image.image is ResizeImage), isNotEmpty);
      expect(
        images.where((image) => image.image is FileImage),
        isEmpty,
        reason: 'library artwork should be decoded at its display size',
      );
      expect(tester.takeException(), isNull);

      final scrollable = tester.state<ScrollableState>(
        find.byType(Scrollable).first,
      );
      scrollable.position.jumpTo(scrollable.position.maxScrollExtent);
      await tester.pump();

      expect(find.text('Listed Artist 999'), findsOneWidget);
      expect(find.text('Listed Artist 0'), findsNothing);
      expect(
        find.textContaining('Listed Artist').evaluate().length,
        lessThan(100),
        reason: 'scrolling must replace rows instead of accumulating them',
      );
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets('tapping an artist row opens its artist page', (tester) async {
    final (_, app) = await pumpArtists(tester, artists(20));
    final before = app.path;

    await tester.tap(find.text('Listed Artist 1'));
    await tester.pump();

    expect(app.path, '/artist/@local/artist-1');
    expect(app.path, isNot(before));
    expect(tester.takeException(), isNull);
  });

  testWidgets('empty artist list keeps the empty state', (tester) async {
    await pumpArtists(tester, const []);

    expect(find.text('No artists yet'), findsOneWidget);
    expect(find.text('Go to Search'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('artists still loading keeps the loading notice', (tester) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.loading.add('artists');

    await tester.pumpWidget(
      appFor(
        app,
        locale: const Locale('en'),
        child: const LibraryPage(tab: 'artists'),
      ),
    );
    await tester.pump();

    expect(find.text('Loading…'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
