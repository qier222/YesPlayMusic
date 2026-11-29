import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/cover_color.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

void main() {
  setUpAll(prepareEnv);
  tearDown(() => CoverColors.instance.resetForTest());

  testWidgets('playlist cards update automatically when cover color loads', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final pending = Completer<CoverPalette?>();
    final extracted = CoverPalette.fromColor(const Color(0xFF2563EB));
    CoverColors.instance.debugExtractor = (id) =>
        id == 'playlist-cover-1' ? pending.future : Future.value(null);

    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.playlists = [
      const m.Playlist(
        id: 'pl-1',
        name: 'Late Night Jazz',
        imageUrl: 'playlist-cover-1',
        trackCount: 12,
        mine: true,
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
            child: const LibraryPage(tab: 'playlists'),
          );
        },
      ),
    );
    await tester.pump(const Duration(milliseconds: 100));

    Color? cardColor() {
      final containers = tester
          .widgetList<AnimatedContainer>(find.byType(AnimatedContainer))
          .where((c) => c.decoration is ShapeDecoration);
      for (final c in containers) {
        final dec = c.decoration as ShapeDecoration;
        if (dec.color != null) return dec.color;
      }
      return null;
    }

    // Before extraction completes, uses neutral dark gray fallback (not red)
    expect(cardColor(), CoverPalette.fallback.card);

    // Extraction completes without any user interaction -> card updates via ListenableBuilder
    pending.complete(extracted);
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));

    expect(cardColor(), extracted.card);
  });

  testWidgets('large playlist grid builds cards on demand', (tester) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.playlists = [
      for (var i = 0; i < 300; i++)
        m.Playlist(
          id: 'playlist-$i',
          name: 'Grid Playlist $i',
          imageUrl: '',
          trackCount: i,
          mine: true,
        ),
    ];

    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'playlists')),
    );
    await tester.pump();

    expect(find.text('Grid Playlist 0'), findsOneWidget);
    expect(find.text('Grid Playlist 299'), findsNothing);
    expect(
      find.textContaining('Grid Playlist').evaluate().length,
      lessThan(60),
      reason: 'playlist cards must be built lazily instead of all at once',
    );

    final scrollable = tester.state<ScrollableState>(
      find.byType(Scrollable).first,
    );
    scrollable.position.jumpTo(scrollable.position.maxScrollExtent);
    await tester.pump();

    expect(find.text('Grid Playlist 299'), findsOneWidget);
    expect(find.text('Grid Playlist 0'), findsNothing);
    expect(tester.takeException(), isNull);
  });
}
