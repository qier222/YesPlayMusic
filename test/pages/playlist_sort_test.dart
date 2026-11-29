import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/pages/playlist.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Track _track(String title, String album) => Track(
  title: title,
  artist: 'Artist',
  album: album,
  cover: '',
  seconds: 180,
);

void main() {
  setUpAll(prepareEnv);

  testWidgets('playlist Title A–Z and Album A–Z sort Chinese by Pinyin', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);

    final data = PlaylistData(
      name: '中文测试歌单',
      owner: 'Tester',
      description: '',
      cover: '',
      rows: [
        (track: _track('晴天', '叶惠美'), added: ''),
        (track: _track('夜曲', '十一月的萧邦'), added: ''),
        (track: _track('安静', '范特西'), added: ''),
        (track: _track('Banana', 'Bravo'), added: ''),
        (track: _track('爱在西元前', '范特西'), added: ''),
        (track: _track('Apple', '八度空间'), added: ''),
      ],
    );

    await tester.pumpWidget(appFor(app, child: PlaylistPage(data: data)));
    await tester.pump(const Duration(milliseconds: 500));

    double topOf(String text) => tester.getTopLeft(find.text(text).first).dy;

    // Switch to Title A–Z ("标题 A-Z").
    await tester.tap(find.text('标题 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));

    // Expected Pinyin A–Z order:
    // 爱在西元前 (ai...) < 安静 (an...) < Apple (apple) < Banana (banana) < 晴天 (qing...) < 夜曲 (ye...)
    final byTitle = ['爱在西元前', '安静', 'Apple', 'Banana', '晴天', '夜曲'];
    for (var i = 0; i < byTitle.length - 1; i++) {
      expect(
        topOf(byTitle[i]),
        lessThan(topOf(byTitle[i + 1])),
        reason: '${byTitle[i]} should appear above ${byTitle[i + 1]}',
      );
    }

    // Clicking the active title tab again switches to Z–A, then back.
    await tester.tap(find.text('标题 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('标题 Z-A'), findsOneWidget);
    final byTitleDescending = byTitle.reversed.toList();
    for (var i = 0; i < byTitleDescending.length - 1; i++) {
      expect(
        topOf(byTitleDescending[i]),
        lessThan(topOf(byTitleDescending[i + 1])),
        reason:
            '${byTitleDescending[i]} should appear above ${byTitleDescending[i + 1]}',
      );
    }
    await tester.tap(find.text('标题 Z-A'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('标题 A-Z'), findsOneWidget);
    for (var i = 0; i < byTitle.length - 1; i++) {
      expect(topOf(byTitle[i]), lessThan(topOf(byTitle[i + 1])));
    }

    // Switching dimensions selects Album A–Z in its default direction.
    await tester.tap(find.text('专辑 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));

    // Expected album Pinyin A–Z order:
    // 八度空间 (ba...) -> Apple
    // Bravo (bravo) -> Banana
    // 范特西 (fan...) -> 安静 / 爱在西元前
    // 十一月的萧邦 (shi...) -> 夜曲
    // 叶惠美 (ye...) -> 晴天
    expect(topOf('Apple'), lessThan(topOf('Banana')));
    expect(topOf('Banana'), lessThan(topOf('安静')));
    expect(topOf('安静'), lessThan(topOf('爱在西元前')));
    expect(topOf('爱在西元前'), lessThan(topOf('夜曲')));
    expect(topOf('夜曲'), lessThan(topOf('晴天')));

    // Album Z–A reverses album groups but keeps equal album keys stable.
    await tester.tap(find.text('专辑 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('专辑 Z-A'), findsOneWidget);
    expect(topOf('晴天'), lessThan(topOf('夜曲')));
    expect(topOf('夜曲'), lessThan(topOf('安静')));
    expect(topOf('安静'), lessThan(topOf('爱在西元前')));
    expect(topOf('爱在西元前'), lessThan(topOf('Banana')));
    expect(topOf('Banana'), lessThan(topOf('Apple')));

    await tester.tap(find.text('专辑 Z-A'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('专辑 A-Z'), findsOneWidget);
    expect(topOf('Apple'), lessThan(topOf('Banana')));
    expect(topOf('Banana'), lessThan(topOf('安静')));
    expect(tester.takeException(), isNull);
  });

  testWidgets('playlist sort direction has isolated scroll restoration', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    final app = AppState();
    addTearDown(app.dispose);
    final data = PlaylistData(
      name: 'Long',
      owner: 'Tester',
      description: '',
      cover: '',
      rows: [
        for (var i = 0; i < 100; i++)
          (track: _track('Song ${'$i'.padLeft(3, '0')}', 'Album'), added: ''),
      ],
    );
    await tester.pumpWidget(
      appFor(
        app,
        child: PlaylistPage(data: data, restorationKey: 'playlist-test'),
      ),
    );
    await tester.pump(const Duration(milliseconds: 500));

    ListView list() => tester.widget<ListView>(find.byType(ListView));
    Future<void> jump(double offset) async {
      list().controller!.jumpTo(offset);
      await tester.pump();
    }

    expect(list().controller!.position.maxScrollExtent, greaterThan(500));
    await tester.pump();
    await jump(300);

    await tester.tap(find.text('标题 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(list().controller!.offset, 0);
    await tester.pump();
    await jump(160);

    await tester.tap(find.text('标题 A-Z'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('标题 Z-A'), findsOneWidget);
    expect(list().controller!.offset, 0);
    await tester.pump();
    await jump(220);

    await tester.tap(find.text('标题 Z-A'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(list().controller!.offset, closeTo(160, 0.5));

    await tester.tap(find.text('默认'));
    await tester.pump(const Duration(milliseconds: 500));
    expect(list().controller!.offset, closeTo(300, 0.5));
    expect(tester.takeException(), isNull);
  });
}
