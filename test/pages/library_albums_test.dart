import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

void main() {
  setUpAll(prepareEnv);

  testWidgets(
    'long album artist credits on record shelf spine do not overflow',
    (tester) async {
      tester.view.physicalSize = const Size(1440, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final manyArtists = [for (var i = 1; i <= 25; i++) 'Guest Artist $i']
          .join(', ');
      final app = _LibraryApp();
      addTearDown(app.dispose);
      app.library.albums = [
        const Album(
          id: 'al-0',
          title: 'First Album',
          artist: 'Solo Artist',
          cover: '',
          year: 2025,
          spine: 48,
        ),
        Album(
          id: 'al-1',
          title: 'Compilation Title',
          artist: manyArtists,
          cover: '',
          year: 2024,
          spine: 48,
        ),
      ];

      await tester.pumpWidget(
        WidgetsApp(
          color: const Color(0xFF0B0B0D),
          locale: const Locale('en'),
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: const [
            AppLocalizations.delegate,
            GlobalWidgetsLocalizations.delegate,
          ],
          builder: (context, _) {
            syncGlobalL10n(context);
            return AppScope(
              state: app,
              child: const LibraryPage(tab: 'albums'),
            );
          },
        ),
      );
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      final title = find.text('Compilation Title');
      final artist = find.text(manyArtists);
      expect(title, findsOneWidget);
      expect(artist, findsOneWidget);
      // Title stays visible on the rotated spine instead of being squeezed to zero
      expect(tester.getSize(title).height, greaterThan(0));
      final paragraph = tester.renderObject<RenderParagraph>(artist);
      expect(paragraph.overflow, TextOverflow.ellipsis);
      expect(paragraph.didExceedMaxLines, isTrue);
    },
  );

  testWidgets('collapsed spine keeps its title visible beside a long artist', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    const selected = Album(
      id: 'selected',
      title: 'Selected album',
      artist: 'Selected artist',
      cover: '',
      year: 2025,
      spine: 40,
    );
    final collapsed = Album(
      id: 'collapsed',
      title: 'Scout Ensemble',
      artist: List.generate(25, (i) => 'Scout Artist ${i + 1}').join(', '),
      cover: '',
      year: 2025,
      spine: 40,
    );
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.albums = [selected, collapsed];
    app.shelfId = selected.id;

    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'albums')),
    );
    await tester.pumpAndSettle();

    RenderParagraph spineText(String text) =>
        tester.renderObject<RenderParagraph>(
          find.descendant(
            of: find.byType(RotatedBox),
            matching: find.text(text),
          ),
        );

    final title = spineText(collapsed.title);
    expect(title.size.width, greaterThan(0));
    expect(title.didExceedMaxLines, isFalse);
    final artist = spineText(collapsed.artist);
    expect(artist.size.width, greaterThan(0));
    expect(artist.didExceedMaxLines, isTrue);
    expect(artist.overflow, TextOverflow.ellipsis);
    expect(tester.takeException(), isNull);
  });
}
