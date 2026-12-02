import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart' show SearchFieldBar;
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui.dart' show ScrollEdgeFade;

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _SearchSource extends Source {
  _SearchSource(this._hot);
  final List<m.HotSearch> _hot;

  @override
  final info = const m.SourceInfo(id: 'demo', name: 'Demo');

  @override
  Set<String> get ops => {Op.search, Op.hotSearches};

  @override
  Future<List<m.HotSearch>> hotSearches() async => _hot;

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int limit = 20,
    int offset = 0,
  }) async => const m.SearchResult();
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

void main() {
  setUpAll(prepareEnv);

  Future<AppState> boot(
    WidgetTester t, {
    List<String> queries = const [],
    List<SearchHit> hits = const [],
    List<m.HotSearch> hot = const [],
  }) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState()..clearQueue();
    addTearDown(app.dispose);
    app.sources.add(_SearchSource(hot));
    app.setSource('demo');
    app.searchQueries = List.of(queries);
    app.searchHits = List.of(hits);

    await t.pumpWidget(appFor(app));
    app.open('/search');
    await _frames(t);
    return app;
  }

  testWidgets('recent search hits do not overlap hot searches section', (
    t,
  ) async {
    final hits = [
      const SearchHit(
        kind: 'track',
        source: 'demo',
        id: 't1',
        title: '晴天 Sunny Day',
        sub: '周杰伦 Jay Chou',
        cover: '',
      ),
      const SearchHit(
        kind: 'album',
        source: 'demo',
        id: 'a1',
        title: 'A Very Long Album Name With Mixed 中英文内容 That Should Ellipsize',
        sub: 'Artist Name With Long Subtitle 副标题测试',
        cover: '',
      ),
      const SearchHit(
        kind: 'artist',
        source: 'demo',
        id: 'ar1',
        title: '坂本龍一 Ryuichi Sakamoto',
        sub: '',
        cover: '',
      ),
      const SearchHit(
        kind: 'playlist',
        source: 'demo',
        id: 'p1',
        title: '深夜工作歌单 Late Night Coding',
        sub: 'Curator',
        cover: '',
      ),
    ];
    final hot = [
      for (var i = 0; i < 6; i++) m.HotSearch('热搜词 Hot $i', '热搜说明 $i'),
    ];

    await boot(
      t,
      queries: [
        '周杰伦',
        'Taylor Swift',
        'A very long search query with 中英文混排 to test wrapping and ellipsis',
        'Radiohead',
      ],
      hits: hits,
      hot: hot,
    );

    expect(t.takeException(), isNull);
    expect(find.text('最近搜索'), findsOneWidget);
    expect(find.text('最近搜索结果'), findsOneWidget);
    expect(find.text('热门搜索'), findsOneWidget);

    final hotTitleRect = t.getRect(find.text('热门搜索'));
    for (final h in hits) {
      final hitRect = t.getRect(find.text(h.title));
      expect(
        hitRect.bottom,
        lessThan(hotTitleRect.top),
        reason:
            'Hit "${h.title}" ($hitRect) should sit above "热门搜索" ($hotTitleRect)',
      );
    }

    // Left column items (0, 1) should not overlap each other vertically,
    // and right column items (2, 3) should sit to the right of left column.
    final r0 = t.getRect(find.text(hits[0].title));
    final r1 = t.getRect(find.text(hits[1].title));
    final r2 = t.getRect(find.text(hits[2].title));
    expect(r0.bottom, lessThan(r1.top));
    expect(r0.right, lessThan(r2.left));
  });

  testWidgets('hovering recent hit shows remove button without overlap', (
    t,
  ) async {
    final hit = const SearchHit(
      kind: 'track',
      source: 'demo',
      id: 't1',
      title: 'A Very Long Track Title With 中英文内容 That Truncates On Hover',
      sub: 'Long Artist Name 很长的歌手名字',
      cover: '',
    );
    final app = await boot(t, hits: [hit]);

    final titleFinder = find.text(hit.title);
    expect(titleFinder, findsOneWidget);

    final gesture = await t.createGesture(kind: PointerDeviceKind.mouse);
    await gesture.addPointer(location: Offset.zero);
    addTearDown(gesture.removePointer);
    await gesture.moveTo(t.getCenter(titleFinder));
    await _frames(t);

    expect(t.takeException(), isNull);
    final badgeRect = t.getRect(find.text('歌曲'));
    final titleRect = t.getRect(titleFinder);
    expect(titleRect.right, lessThanOrEqualTo(badgeRect.left));

    // Tap the close button (to the right of the badge) to remove the hit.
    await t.tapAt(Offset(badgeRect.right + 20, badgeRect.center.dy));
    await _frames(t);
    expect(app.searchHits, isEmpty);
  });

  testWidgets('hot search two-column list has full layout height', (t) async {
    final hot = [for (var i = 0; i < 6; i++) m.HotSearch('榜单词 $i', '简介 $i')];
    await boot(t, hot: hot);

    expect(t.takeException(), isNull);
    expect(find.text('热门搜索'), findsOneWidget);

    final scrollView = find.byType(SingleChildScrollView);
    final column = find
        .descendant(of: scrollView, matching: find.byType(Column))
        .first;
    final colRect = t.getRect(column);
    // 3 rows * 60px + title + spacing should be well over 200px tall.
    expect(colRect.height, greaterThan(200));

    final r0 = t.getRect(find.text('榜单词 0'));
    final r1 = t.getRect(find.text('榜单词 1'));
    final r3 = t.getRect(find.text('榜单词 3'));
    expect(r0.bottom, lessThan(r1.top));
    expect(r0.right, lessThan(r3.left));
  });

  testWidgets('recent search tags wrap cleanly without overlapping', (t) async {
    final queries = [
      '周杰伦',
      'Taylor Swift',
      'A' * 120,
      '中英文混排测试 Mixed CJK & Latin Query With Extra Length',
      'Radiohead',
      '坂本龍一',
    ];
    await boot(t, queries: queries);

    expect(t.takeException(), isNull);
    final rects = [for (final q in queries) t.getRect(find.text(q))];
    for (var i = 0; i < rects.length; i++) {
      for (var j = i + 1; j < rects.length; j++) {
        expect(
          rects[i].overlaps(rects[j]),
          isFalse,
          reason: 'Tag $i (${rects[i]}) overlaps tag $j (${rects[j]})',
        );
      }
    }
  });

  testWidgets(
    'idle row hover highlight extends outside headings without clipping',
    (t) async {
      final hot = [for (var i = 0; i < 10; i++) m.HotSearch('榜单词 $i', '简介 $i')];
      await boot(t, hot: hot);

      final fieldRect = t.getRect(find.byType(SearchFieldBar));
      final titleRect = t.getRect(find.text('热门搜索'));
      expect(titleRect.left, closeTo(fieldRect.left, 0.5));

      final fadeRect = t.getRect(find.byType(ScrollEdgeFade));
      final leftRowFinder = find
          .ancestor(
            of: find.text('榜单词 0'),
            matching: find.byType(AnimatedContainer),
          )
          .first;
      final leftRect = t.getRect(leftRowFinder);
      expect(leftRect.left, closeTo(fieldRect.left - 8, 0.5));
      expect(leftRect.left, greaterThanOrEqualTo(fadeRect.left));

      final rightRowFinder = find
          .ancestor(
            of: find.text('榜单词 5'),
            matching: find.byType(AnimatedContainer),
          )
          .first;
      final rightRect = t.getRect(rightRowFinder);
      expect(rightRect.right, closeTo(fieldRect.right + 8, 0.5));
      expect(rightRect.right, lessThanOrEqualTo(fadeRect.right));

      final mouse = await t.createGesture(kind: PointerDeviceKind.mouse);
      addTearDown(mouse.removePointer);
      await mouse.addPointer(location: Offset.zero);
      await mouse.moveTo(Offset(leftRect.left + 3, leftRect.center.dy));
      await t.pump();
      await t.pump(const Duration(milliseconds: 250));
      final color =
          (t.widget<AnimatedContainer>(leftRowFinder).decoration!
                  as ShapeDecoration)
              .color;
      expect(color, P.surface);
    },
  );
}
