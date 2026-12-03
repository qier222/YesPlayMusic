import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/pages/common.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

class _TrackedSong extends Track {
  _TrackedSong()
    : super(title: 'Old song', artist: '', cover: '', seconds: 180);

  int durationReads = 0;

  @override
  String get dur {
    durationReads++;
    return super.dur;
  }
}

Track _sourceTrack(String id, {bool unavailable = false}) => Track.of(
  m.Track(
    id: id,
    name: 'Song $id',
    source: 'test',
    duration: 180000,
    unavailable: unavailable,
  ),
);

void main() {
  setUpAll(prepareEnv);

  test(
    'year rail tap and drag fractions agree at tick centers and endpoints',
    () {
      for (var tick = 0; tick < YearTicksPainter.n; tick++) {
        expect(
          YearTicksPainter.fracForY(YearTicksPainter.yForTick(tick)),
          closeTo(YearTicksPainter.fracForTick(tick), 1e-9),
          reason: 'tick $tick',
        );
      }
      expect(YearTicksPainter.fracForY(-1), 0.0);
      expect(YearTicksPainter.fracForY(0), 0.0);
      expect(YearTicksPainter.fracForY(YearTicksPainter.railHeight), 1.0);
      expect(YearTicksPainter.fracForY(YearTicksPainter.railHeight + 1), 1.0);
    },
  );

  testWidgets('scrolling updates the year rail without reformatting songs', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final oldSong = _TrackedSong();
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      oldSong,
      for (var i = 0; i < 40; i++)
        Track(
          title: 'Song $i',
          artist: '',
          cover: '',
          seconds: 180,
          added: DateTime(2025, 1, i + 1),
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
            child: const LibraryPage(tab: 'songs'),
          );
        },
      ),
    );
    await tester.pumpAndSettle();

    final list = find.byType(ListView);
    final controller = tester.widget<ListView>(list).controller!;
    final rail = find.byWidgetPredicate(
      (w) => w is CustomPaint && w.size.width == 44 && w.painter != null,
    );
    final oldPaint = tester.widget<CustomPaint>(rail).painter!;
    expect(find.text(oldSong.title), findsNothing);
    final initialReads = oldSong.durationReads;
    expect(initialReads, greaterThan(0));

    await tester.sendEventToBinding(
      PointerScrollEvent(
        position: tester.getCenter(list),
        scrollDelta: const Offset(0, 300),
      ),
    );
    await tester.pump();

    expect(controller.offset, 300);
    expect(
      tester.widget<CustomPaint>(rail).painter!.shouldRepaint(oldPaint),
      isTrue,
    );
    expect(oldSong.durationReads, initialReads);
  });

  Future<void> pumpSongs(WidgetTester tester, _LibraryApp app) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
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
            child: const LibraryPage(tab: 'songs'),
          );
        },
      ),
    );
    await tester.pumpAndSettle();
  }

  testWidgets('unrelated app updates reuse prepared song row metadata', (
    tester,
  ) async {
    final oldSong = _TrackedSong();
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      oldSong,
      for (var i = 0; i < 12; i++)
        Track(
          title: 'Song $i',
          artist: '',
          cover: '',
          seconds: 180,
          added: DateTime(2025, 1, i + 1),
        ),
    ];
    await pumpSongs(tester, app);

    final initialReads = oldSong.durationReads;
    expect(initialReads, greaterThan(0));

    app.update(() {});
    await tester.pump();
    expect(oldSong.durationReads, initialReads);

    app.update(() => app.songSort = LibrarySongSort.title);
    await tester.pumpAndSettle();
    final sortedReads = oldSong.durationReads;
    expect(sortedReads, greaterThan(initialReads));

    app.update(() {});
    await tester.pump();
    expect(oldSong.durationReads, sortedReads);

    app.update(() => app.songSortDescending = true);
    await tester.pumpAndSettle();
    final descendingReads = oldSong.durationReads;
    expect(descendingReads, greaterThan(sortedReads));

    app.update(() {});
    await tester.pump();
    expect(oldSong.durationReads, descendingReads);
  });

  testWidgets(
    'unavailable library songs are greyed out and excluded from queues',
    (tester) async {
      final app = _LibraryApp();
      addTearDown(app.dispose);
      final unavailable = _sourceTrack('bad', unavailable: true);
      final first = _sourceTrack('first');
      final second = _sourceTrack('second');
      app.library.tracks = [unavailable, first, second];
      await pumpSongs(tester, app);

      final unavailableTitle = find.byWidgetPredicate(
        (w) => w is CjkText && w.data == unavailable.title,
      );
      expect(unavailableTitle, findsOneWidget);
      expect(tester.widget<CjkText>(unavailableTitle).style!.color, P.faint);
      final unavailableRow = tester.widget<Tap>(
        find.ancestor(of: unavailableTitle, matching: find.byType(Tap)).last,
      );
      expect(unavailableRow.onDoubleTap, isNull);

      tester.widget<PlayPill>(find.byType(PlayPill)).onTap!();
      expect([for (final t in app.queue) t.ref!.id], ['first', 'second']);
      expect(app.index, 0);
      app.clearQueue();

      tester.widget<SoftPill>(find.byType(SoftPill)).onTap!();
      expect([
        for (final t in app.queue) t.ref!.id,
      ], unorderedEquals(['first', 'second']));
      app.clearQueue();

      final secondTitle = find.byWidgetPredicate(
        (w) => w is CjkText && w.data == second.title,
      );
      final secondRow = tester.widget<Tap>(
        find.ancestor(of: secondTitle, matching: find.byType(Tap)).last,
      );
      secondRow.onDoubleTap!();
      expect([for (final t in app.queue) t.ref!.id], ['first', 'second']);
      expect(app.index, 1);
    },
  );

  testWidgets('with every song unavailable the pills build no queue', (
    tester,
  ) async {
    final app = _LibraryApp();
    addTearDown(app.dispose);
    // AppState restores the persisted player queue, which other tests in this
    // file may have populated: start from an empty one.
    app.clearQueue();
    app.library.tracks = [
      _sourceTrack('gone-a', unavailable: true),
      _sourceTrack('gone-b', unavailable: true),
    ];
    await pumpSongs(tester, app);

    tester.widget<PlayPill>(find.byType(PlayPill)).onTap!();
    expect(app.queue, isEmpty);
    expect(app.playing, isFalse);
    tester.widget<SoftPill>(find.byType(SoftPill)).onTap!();
    expect(app.queue, isEmpty);
    expect(app.playing, isFalse);
  });

  testWidgets('the row-index play affordance is disabled when unavailable', (
    tester,
  ) async {
    final app = _LibraryApp();
    addTearDown(app.dispose);
    final unavailable = _sourceTrack('bad', unavailable: true);
    final good = _sourceTrack('good');
    app.library.tracks = [unavailable, good];
    await pumpSongs(tester, app);

    for (final (track, enabled) in [(unavailable, false), (good, true)]) {
      final title = find.byWidgetPredicate(
        (w) => w is CjkText && w.data == track.title,
      );
      final row = find.ancestor(of: title, matching: find.byType(Tap)).last;
      final index = find.descendant(of: row, matching: find.byType(RowIndex));
      expect(index, findsOneWidget);
      if (enabled) {
        expect(tester.widget<RowIndex>(index).onTap, isNotNull);
      } else {
        expect(tester.widget<RowIndex>(index).onTap, isNull);
      }
    }
  });

  Finder findRail() => find.byWidgetPredicate(
    (w) => w is CustomPaint && w.painter is YearTicksPainter,
  );

  YearTicksPainter railPainter(WidgetTester tester) =>
      tester.widget<CustomPaint>(findRail()).painter! as YearTicksPainter;

  testWidgets('year rail drag matches tap at tick centers and endpoints', (
    tester,
  ) async {
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      for (var i = 0; i < 80; i++)
        Track(
          title: 'Song $i',
          artist: '',
          cover: '',
          seconds: 180,
          added: DateTime(2026, 1, 1),
        ),
    ];
    await pumpSongs(tester, app);

    final railTopLeft = tester.getTopLeft(findRail());
    final controller = tester
        .widget<ListView>(find.byType(ListView))
        .controller!;
    Offset tickPos(int tick) =>
        railTopLeft + Offset(10, YearTicksPainter.yForTick(tick));

    Future<double> tapTick(int tick) async {
      await tester.tapAt(tickPos(tick));
      await tester.pumpAndSettle();
      return controller.offset;
    }

    Future<double> dragToTick(int tick, int from) async {
      final gesture = await tester.startGesture(tickPos(from));
      await tester.pump();
      await gesture.moveTo(tickPos(tick));
      await tester.pumpAndSettle();
      await gesture.up();
      await tester.pumpAndSettle();
      return controller.offset;
    }

    for (final tick in [0, 10, YearTicksPainter.n - 1]) {
      final from = tick == 0 ? 10 : 0;
      final tapped = await tapTick(tick);
      expect(railPainter(tester).cur, tick, reason: 'tap tick $tick');
      final dragged = await dragToTick(tick, from);
      expect(railPainter(tester).cur, tick, reason: 'drag tick $tick');
      expect(dragged, closeTo(tapped, 0.01), reason: 'tick $tick');
    }
  });

  testWidgets(
    'year rail places labels at each year start, hovers accurately, and jumps to first song',
    (tester) async {
      final app = _LibraryApp();
      addTearDown(app.dispose);
      app.library.tracks = [
        for (var i = 0; i < 4; i++)
          Track(
            title: 'Nov $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2026, 11, 20 - i),
          ),
        for (var i = 0; i < 30; i++)
          Track(
            title: 'Oct $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2026, 10, 1),
          ),
        for (var i = 0; i < 10; i++)
          Track(
            title: 'Mar $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2020, 3, 1),
          ),
      ];
      await pumpSongs(tester, app);

      final rail = findRail();
      final railTopLeft = tester.getTopLeft(rail);
      final initial = railPainter(tester);
      expect(initial.placedMarks.map((p) => p.mark.label).toList(), [
        '2026',
        '2020',
      ]);
      final mark2026 = initial.placedMarks[0];
      final mark2020 = initial.placedMarks[1];
      expect(mark2026.mark.frac, 0.0);
      expect(mark2020.mark.frac, greaterThan(0.9));
      expect(mark2020.top, greaterThan(450));

      final pointer = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await pointer.addPointer(location: Offset.zero);
      addTearDown(pointer.removePointer);

      // Hover directly on the 2020 label -> must show 2020.03, not 2026.10.
      final label2020Center =
          railTopLeft + Offset(36, (mark2020.top + mark2020.bottom) / 2);
      await pointer.moveTo(label2020Center);
      await tester.pumpAndSettle();
      expect(railPainter(tester).hoverLabel, '2020.03');

      // Hover in the middle of the rail -> must show 2026.10.
      await pointer.moveTo(railTopLeft + const Offset(10, 200));
      await tester.pumpAndSettle();
      expect(railPainter(tester).hoverLabel, '2026.10');

      // Near a tick boundary, tapping an unmarked tick must scroll to the
      // same offset that hover previewed (the snapped tick center).
      final boundaryPos =
          railTopLeft + Offset(10, YearTicksPainter.yForTick(10) + 4);
      await pointer.moveTo(boundaryPos);
      await tester.pumpAndSettle();
      expect(railPainter(tester).hover, 10);
      await tester.tapAt(boundaryPos);
      await tester.pumpAndSettle();
      final listCtrl = tester
          .widget<ListView>(find.byType(ListView))
          .controller!;
      final offsetFromEdge = listCtrl.offset;
      expect(railPainter(tester).cur, 10);

      await tester.tapAt(
        railTopLeft + Offset(10, YearTicksPainter.yForTick(10)),
      );
      await tester.pumpAndSettle();
      expect(listCtrl.offset, closeTo(offsetFromEdge, 0.01));

      // Tap the 2020 label -> must scroll 2020-3 and first 2020 song to the top.
      await tester.tapAt(label2020Center);
      await tester.pumpAndSettle();
      expect(find.text('2020-3'), findsOneWidget);
      expect(find.text('Mar 0'), findsOneWidget);
      final listTop = tester.getTopLeft(find.byType(ListView)).dy;
      final headerTop = tester.getTopLeft(find.text('2020-3')).dy;
      expect(headerTop - listTop, lessThan(40));
      expect(railPainter(tester).cur, mark2020.tick);

      // Tap the 2026 label -> must jump back to the very top.
      final label2026Center =
          railTopLeft + Offset(36, (mark2026.top + mark2026.bottom) / 2);
      await tester.tapAt(label2026Center);
      await tester.pumpAndSettle();
      final controller = tester
          .widget<ListView>(find.byType(ListView))
          .controller!;
      expect(controller.offset, 0.0);
      expect(find.text('2026-11'), findsOneWidget);
      expect(find.text('Nov 0'), findsOneWidget);
    },
  );

  testWidgets(
    'clamped bottom year still hovers its own month and jumps to it',
    (tester) async {
      final app = _LibraryApp();
      addTearDown(app.dispose);
      app.library.tracks = [
        for (var i = 0; i < 30; i++)
          Track(
            title: 'Oct $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2026, 10, 1),
          ),
        for (var i = 0; i < 2; i++)
          Track(
            title: 'Mar $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2020, 3, 1),
          ),
      ];
      await pumpSongs(tester, app);

      final rail = findRail();
      final railTopLeft = tester.getTopLeft(rail);
      final mark2020 = railPainter(tester).placedMarks
          .firstWhere((p) => p.mark.label == '2020');
      expect(mark2020.mark.frac, 1.0);

      final pointer = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await pointer.addPointer(location: Offset.zero);
      addTearDown(pointer.removePointer);

      final label2020Center =
          railTopLeft + Offset(36, (mark2020.top + mark2020.bottom) / 2);
      await pointer.moveTo(label2020Center);
      await tester.pumpAndSettle();
      expect(railPainter(tester).hoverLabel, '2020.03');

      await tester.tapAt(label2020Center);
      await tester.pumpAndSettle();
      expect(find.text('2020-3'), findsOneWidget);
      expect(find.text('Mar 0'), findsOneWidget);
    },
  );

  testWidgets(
    'rail supports more than 6 years without fixed slots or overlap',
    (tester) async {
      final app = _LibraryApp();
      addTearDown(app.dispose);
      app.library.tracks = [
        for (var year = 2026; year >= 2019; year--)
          for (var i = 0; i < 12; i++)
            Track(
              title: 'Y$year-$i',
              artist: '',
              cover: '',
              seconds: 45,
              added: DateTime(year, 6, 1),
            ),
      ];
      await pumpSongs(tester, app);

      final rail = findRail();
      final railTopLeft = tester.getTopLeft(rail);
      final placed = railPainter(tester).placedMarks;
      expect(placed.length, 8);
      for (var i = 1; i < placed.length; i++) {
        expect(placed[i].top, greaterThan(placed[i - 1].bottom));
      }

      final mark2019 = placed.last;
      expect(mark2019.mark.label, '2019');
      await tester.tapAt(
        railTopLeft + Offset(36, (mark2019.top + mark2019.bottom) / 2),
      );
      await tester.pumpAndSettle();
      expect(find.text('2019-6'), findsOneWidget);
      expect(find.text('Y2019-0'), findsOneWidget);
    },
  );

  testWidgets(
    'undated Earlier tracks and short non-scrollable lists work safely',
    (tester) async {
      final app = _LibraryApp();
      addTearDown(app.dispose);
      app.library.tracks = [
        for (var i = 0; i < 3; i++)
          Track(
            title: 'Recent $i',
            artist: '',
            cover: '',
            seconds: 45,
            added: DateTime(2026, 5, 1),
          ),
        Track(title: 'Undated', artist: '', cover: '', seconds: 45),
      ];
      await pumpSongs(tester, app);

      final rail = findRail();
      final railTopLeft = tester.getTopLeft(rail);
      final placed = railPainter(tester).placedMarks;
      expect(placed.map((p) => p.mark.label).toList(), ['2026']);

      final pointer = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await pointer.addPointer(location: Offset.zero);
      addTearDown(pointer.removePointer);

      // Hover near the bottom of the rail -> shows Earlier label without NaN/errors.
      await pointer.moveTo(railTopLeft + const Offset(10, 520));
      await tester.pumpAndSettle();
      expect(railPainter(tester).hoverLabel, 'Earlier');

      // Tapping on a non-scrollable list is a safe no-op.
      await tester.tapAt(railTopLeft + const Offset(36, 30));
      await tester.pumpAndSettle();
      expect(find.text('Recent 0'), findsOneWidget);
    },
  );

  testWidgets('year rail active tick starts at tick 0 with no top dead zone', (
    tester,
  ) async {
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      for (var i = 0; i < 60; i++)
        Track(
          title: 'Song $i',
          artist: '',
          cover: '',
          seconds: 180,
          added: DateTime(2026 - (i ~/ 20), 6, 1),
        ),
    ];
    await pumpSongs(tester, app);

    final rail = findRail();
    final topLeft = tester.getTopLeft(rail);
    final painter = railPainter(tester);
    expect(painter.cur, 0);
    expect(painter.placedMarks.first.tick, 0);
    expect(painter.placedMarks.first.top, 0.0);

    final controller = tester
        .widget<ListView>(find.byType(ListView))
        .controller!;
    // Tick 2 (y ~ 21) was inside the old 3-tick top dead zone; it must scroll down now.
    await tester.tapAt(topLeft + Offset(10, YearTicksPainter.yForTick(2)));
    await tester.pumpAndSettle();
    expect(controller.offset, greaterThan(0));
    expect(railPainter(tester).cur, 2);

    // Tapping tick 0 returns to the top.
    await tester.tapAt(topLeft + Offset(10, YearTicksPainter.yForTick(0)));
    await tester.pumpAndSettle();
    expect(controller.offset, 0.0);
    expect(railPainter(tester).cur, 0);
  });
}
