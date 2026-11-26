import 'package:flutter/rendering.dart' show RenderParagraph;
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show prepareEnv;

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
}
