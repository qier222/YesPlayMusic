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

    // Switch to Album A–Z ("专辑 A-Z").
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
    expect(topOf('安静'), lessThan(topOf('夜曲')));
    expect(topOf('夜曲'), lessThan(topOf('晴天')));
    expect(tester.takeException(), isNull);
  });
}
