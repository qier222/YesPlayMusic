import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/artist_cloud_layout.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

void main() {
  setUpAll(prepareEnv);

  testWidgets('large artist cloud mounts and decodes only visible artwork', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final artists = [
      for (var i = 0; i < 1000; i++)
        LibraryArtist(
          id: 'artist-$i',
          name: 'Cloud Artist $i',
          cover: 'artist-avatar-$i',
          route: '/artist/artist-$i',
          weight: 1000 - i,
        ),
    ];
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.artists = artists;

    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'artists')),
    );
    await tester.pump();

    final initialCount = find.textContaining('Cloud Artist').evaluate().length;
    expect(initialCount, greaterThan(0));
    expect(
      initialCount,
      lessThan(400),
      reason: 'a 1000-artist cloud must not instantiate every bubble',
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

    const cloudWidth = 1440.0 - 80.0;
    final (placed, _) = layoutArtistCloud(artists, cloudWidth);
    var bottomName = placed.first.$1.name;
    var bottom = double.negativeInfinity;
    for (final (artist, center, diameter) in placed) {
      final edge = center.dy + diameter / 2;
      if (edge > bottom) {
        bottom = edge;
        bottomName = artist.name;
      }
    }
    final scrollable = tester.state<ScrollableState>(
      find.byType(Scrollable).first,
    );
    scrollable.position.jumpTo(scrollable.position.maxScrollExtent);
    await tester.pump();

    expect(find.text(bottomName), findsOneWidget);
    expect(
      find.textContaining('Cloud Artist').evaluate().length,
      lessThan(400),
      reason: 'scrolling must replace bubbles instead of accumulating them',
    );
    expect(tester.takeException(), isNull);
  });
}
