// Regression tests for the shelf timeline/spine caching:
// repeated animation frames must not re-layout or re-place tick labels,
// and rapid year picking must keep the shelf correct.
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

var strongYears = <int>{};

List<TickMark> yearMarks() {
  final years = <int>[];
  for (var y = 1970; y <= 2026; y++) {
    for (var k = 0; k < 6; k++) {
      years.add(y);
    }
  }
  return [
    for (var i = 0; i < years.length; i++)
      if (i == 0 || years[i] != years[i - 1])
        (
          pos: i.toDouble(),
          text: '${years[i]}',
          strong: strongYears.contains(years[i]),
          level: years[i] % 10 == 0 ? 2 : (years[i] % 5 == 0 ? 1 : 0),
        ),
  ];
}

void paintTicks(List<TickMark> marks, {double curX = 100, double w = 1300}) {
  final r = ui.PictureRecorder();
  TicksPainter(
    curX: curX,
    from: 0,
    to: 339,
    ink: const Color(0xff000000),
    marks: marks,
  ).paint(ui.Canvas(r), Size(w, TicksPainter.height));
  r.endRecording().dispose();
}

void main() {
  setUpAll(prepareEnv);

  test(
    'tick labels are not re-laid-out or re-placed across animation frames',
    () {
      strongYears = {1990};
      final marks = yearMarks();
      paintTicks(marks);
      final layouts = TicksPainter.debugTextLayouts;
      final placements = TicksPainter.debugPlacements;
      // 200 animation frames over identical inputs: only curX moves.
      for (var f = 0; f < 200; f++) {
        paintTicks(marks, curX: f * 8.0);
      }
      expect(TicksPainter.debugTextLayouts, layouts);
      expect(TicksPainter.debugPlacements, placements);
    },
  );

  test('moving the strong year re-lays-out at most the two changed labels', () {
    strongYears = {1990};
    paintTicks(yearMarks());
    final layouts = TicksPainter.debugTextLayouts;
    final placements = TicksPainter.debugPlacements;
    strongYears = {1995};
    paintTicks(yearMarks());
    expect(TicksPainter.debugPlacements, placements + 1);
    // Only 1990 (strong→normal) and 1995 (normal→strong) change style.
    expect(TicksPainter.debugTextLayouts - layouts, lessThanOrEqualTo(2));
  });

  test('picking back and forth reuses cached placements completely', () {
    strongYears = {1990};
    paintTicks(yearMarks());
    strongYears = {1995};
    paintTicks(yearMarks());
    final layouts = TicksPainter.debugTextLayouts;
    final placements = TicksPainter.debugPlacements;
    // Rapid picking between the same two years: equal-content lists rebuild.
    for (var k = 0; k < 50; k++) {
      strongYears = k.isEven ? {1990} : {1995};
      paintTicks(yearMarks(), curX: k.toDouble());
    }
    expect(TicksPainter.debugTextLayouts, layouts);
    expect(TicksPainter.debugPlacements, placements);
  });

  test('width changes invalidate placement', () {
    strongYears = {1990};
    final marks = yearMarks();
    paintTicks(marks);
    final placements = TicksPainter.debugPlacements;
    paintTicks(marks, w: 1100);
    expect(TicksPainter.debugPlacements, placements + 1);
  });

  testWidgets('rapid year picking keeps shelf and timeline correct', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final albums = [
      for (var i = 0; i < 120; i++)
        Album(
          id: 'al-$i',
          title: '专辑标题第$i号',
          artist: 'Artist $i',
          cover: '',
          year: 1970 + i ~/ 6,
          spine: 48,
        ),
    ];
    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.albums = albums;
    app.shelfId = albums.first.id;

    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'albums')),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);

    // Rapidly re-pick years mid-animation, as in the crash report gesture.
    for (final jump in [40, 90, 10, 60, 30]) {
      app.update(() => app.shelfId = albums[jump].id);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 90));
    }
    expect(tester.takeException(), isNull);
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(app.shelfId, albums[30].id);
    // The selected spine is open: its title renders in the shelf.
    expect(find.text('专辑标题第30号'), findsWidgets);
  });
}
