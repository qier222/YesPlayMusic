import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/pages/common.dart';
import 'package:yesplaymusic/pages/library.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Track _track(
  String title, {
  String artist = '',
  String album = '',
  DateTime? added,
}) => Track(
  title: title,
  artist: artist,
  album: album,
  cover: '',
  seconds: 180,
  added: added,
);

List<String> _titles(List<Track> tracks) => [for (final t in tracks) t.title];

class _LibraryApp extends AppState {
  @override
  final SourceLibrary library = SourceLibrary();
}

void main() {
  setUpAll(prepareEnv);

  group('sortedLibraryTracks', () {
    test('sorts added time newest first with deterministic fallbacks', () {
      final same = DateTime(2024, 1, 1);
      final input = [
        _track('undated A'),
        _track('same A', added: same),
        _track('old', added: DateTime(2020, 1, 2)),
        _track('undated B'),
        _track('new', added: DateTime(2026, 1, 1)),
        _track('same B', added: same),
      ];
      final original = _titles(input);

      final sorted = sortedLibraryTracks(input, LibrarySongSort.added);

      expect(_titles(sorted), [
        'new',
        'same A',
        'same B',
        'old',
        'undated A',
        'undated B',
      ]);
      expect(_titles(input), original, reason: 'sorting must not mutate input');
    });

    test('sorts titles A-Z with Chinese in Pinyin order', () {
      final sorted = sortedLibraryTracks([
        _track('晴天'),
        _track('夜曲'),
        _track('安静'),
        _track('爱在西元前'),
        _track('Apple'),
      ], LibrarySongSort.title);

      expect(_titles(sorted), ['爱在西元前', '安静', 'Apple', '晴天', '夜曲']);
    });

    test('sorts artists and albums by their own fields in Pinyin order', () {
      final input = [
        _track('one', artist: '周杰伦', album: '叶惠美'),
        _track('two', artist: '阿信', album: '范特西'),
        _track('three', artist: '陈奕迅', album: '八度空间'),
      ];

      expect(_titles(sortedLibraryTracks(input, LibrarySongSort.artist)), [
        'two',
        'three',
        'one',
      ]);
      expect(_titles(sortedLibraryTracks(input, LibrarySongSort.album)), [
        'three',
        'two',
        'one',
      ]);
    });

    test('keeps input order for identical A-Z keys', () {
      final sorted = sortedLibraryTracks([
        _track('同名', artist: 'first'),
        _track('同名', artist: 'second'),
      ], LibrarySongSort.title);

      expect([for (final t in sorted) t.artist], ['first', 'second']);
    });

    test('sorts textual fields Z-A stably when descending', () {
      final titles = sortedLibraryTracks(
        [
          _track('晴天'),
          _track('夜曲'),
          _track('安静'),
          _track('爱在西元前'),
          _track('Apple'),
        ],
        LibrarySongSort.title,
        descending: true,
      );
      expect(_titles(titles), ['夜曲', '晴天', 'Apple', '安静', '爱在西元前']);

      final input = [
        _track('one', artist: '周杰伦', album: '叶惠美'),
        _track('two', artist: '阿信', album: '范特西'),
        _track('three', artist: '陈奕迅', album: '八度空间'),
      ];
      expect(
        _titles(
          sortedLibraryTracks(input, LibrarySongSort.artist, descending: true),
        ),
        ['one', 'three', 'two'],
      );
      expect(
        _titles(
          sortedLibraryTracks(input, LibrarySongSort.album, descending: true),
        ),
        ['one', 'two', 'three'],
      );

      final tied = sortedLibraryTracks(
        [_track('同名', artist: 'first'), _track('同名', artist: 'second')],
        LibrarySongSort.title,
        descending: true,
      );
      expect([for (final t in tied) t.artist], ['first', 'second']);
    });

    test('descending does not change Date Added newest-first order', () {
      final sorted = sortedLibraryTracks(
        [
          _track('old', added: DateTime(2020)),
          _track('new', added: DateTime(2026)),
        ],
        LibrarySongSort.added,
        descending: true,
      );
      expect(_titles(sorted), ['new', 'old']);
    });
  });

  testWidgets('song sort tabs reorder the library list and letter rail', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      _track('晴天', artist: '周杰伦', album: '叶惠美', added: DateTime(2020, 1, 1)),
      _track('夜曲', artist: '阿信', album: '范特西', added: DateTime(2024, 1, 1)),
      _track('安静', artist: '陈奕迅', album: '八度空间', added: DateTime(2026, 1, 1)),
    ];
    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'songs')),
    );
    await tester.pumpAndSettle();

    double topOf(String text) => tester.getTopLeft(find.text(text).first).dy;
    void expectOrder(List<String> titles) {
      for (var i = 0; i < titles.length - 1; i++) {
        expect(
          topOf(titles[i]),
          lessThan(topOf(titles[i + 1])),
          reason: '${titles[i]} should appear above ${titles[i + 1]}',
        );
      }
    }

    // The default remains added time, newest first.
    expectOrder(['安静', '夜曲', '晴天']);

    await tester.tap(find.text('标题 A-Z'));
    await tester.pumpAndSettle();
    expectOrder(['安静', '晴天', '夜曲']);
    expect(app.songSortDescending, isFalse);

    await tester.tap(find.text('标题 A-Z'));
    await tester.pumpAndSettle();
    expect(find.text('标题 Z-A'), findsOneWidget);
    expect(app.songSortDescending, isTrue);
    expectOrder(['夜曲', '晴天', '安静']);

    await tester.tap(find.text('标题 Z-A'));
    await tester.pumpAndSettle();
    expect(find.text('标题 A-Z'), findsOneWidget);
    expect(app.songSortDescending, isFalse);
    expectOrder(['安静', '晴天', '夜曲']);
    for (final initial in ['A', 'Q', 'Y']) {
      expect(find.text(initial), findsOneWidget);
    }
    final rail = tester.widget<CustomPaint>(
      find.byWidgetPredicate(
        (w) => w is CustomPaint && w.painter is YearTicksPainter,
      ),
    );
    final labels = [
      for (final p in (rail.painter! as YearTicksPainter).placedMarks)
        p.mark.label,
    ];
    expect(labels, containsAll(['A', 'Q', 'Y']));

    await tester.tap(find.text('艺人 A-Z'));
    await tester.pumpAndSettle();
    expect(app.songSortDescending, isFalse);
    expectOrder(['夜曲', '安静', '晴天']);

    await tester.tap(find.text('艺人 A-Z'));
    await tester.pumpAndSettle();
    expect(find.text('艺人 Z-A'), findsOneWidget);
    expectOrder(['晴天', '安静', '夜曲']);

    await tester.tap(find.text('专辑 A-Z'));
    await tester.pumpAndSettle();
    expect(app.songSortDescending, isFalse);
    expectOrder(['安静', '夜曲', '晴天']);

    await tester.tap(find.text('专辑 A-Z'));
    await tester.pumpAndSettle();
    expect(find.text('专辑 Z-A'), findsOneWidget);
    expectOrder(['晴天', '夜曲', '安静']);

    await tester.tap(find.text('加入时间'));
    await tester.pumpAndSettle();
    expect(app.songSortDescending, isFalse);
    expectOrder(['安静', '夜曲', '晴天']);
    expect(tester.takeException(), isNull);
  });

  testWidgets('letter rail jumps to the start of an A-Z section', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [
      for (var i = 0; i < 10; i++) _track('爱 $i'),
      for (var i = 0; i < 40; i++) _track('晴 $i'),
      for (var i = 0; i < 20; i++) _track('夜 $i'),
    ];
    await tester.pumpWidget(
      appFor(app, child: const LibraryPage(tab: 'songs')),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.text('标题 A-Z'));
    await tester.pumpAndSettle();

    YearTicksPainter painter() =>
        tester
                .widget<CustomPaint>(
                  find.byWidgetPredicate(
                    (w) => w is CustomPaint && w.painter is YearTicksPainter,
                  ),
                )
                .painter!
            as YearTicksPainter;
    final rail = find.byWidgetPredicate(
      (w) => w is CustomPaint && w.painter is YearTicksPainter,
    );
    final railTopLeft = tester.getTopLeft(rail);
    final markY = painter().placedMarks.firstWhere((p) => p.mark.label == 'Y');

    await tester.tapAt(
      railTopLeft + Offset(36, (markY.top + markY.bottom) / 2),
    );
    await tester.pumpAndSettle();

    expect(find.text('Y'), findsOneWidget);
    expect(find.text('夜 0'), findsOneWidget);
    final listTop = tester.getTopLeft(find.byType(ListView)).dy;
    final headerTop = tester.getTopLeft(find.text('Y')).dy;
    expect(headerTop - listTop, lessThan(40));
    expect(tester.takeException(), isNull);
  });

  testWidgets('song sort tabs fit next to library tabs in Russian', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = _LibraryApp();
    addTearDown(app.dispose);
    app.library.tracks = [_track('song', added: DateTime(2026, 1, 1))];
    await tester.pumpWidget(
      appFor(
        app,
        locale: const Locale('ru'),
        child: const LibraryPage(tab: 'songs'),
      ),
    );
    await tester.pumpAndSettle();

    final libraryTabs = tester.getRect(find.byType(LineTabs));
    final sortTabs = tester.getRect(find.byType(TextTabs));
    expect(sortTabs.left, greaterThanOrEqualTo(libraryTabs.right));
    expect(tester.takeException(), isNull);
  });
}
