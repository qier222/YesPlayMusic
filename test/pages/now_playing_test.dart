// Now Playing page: the cover on the right scales with window size, stays out of the lyrics area on the left, and is vertically centered on the right when space is tight.
import 'package:flutter/rendering.dart' show RenderParagraph;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/pages/now_playing.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui.dart' show Cover, Ico;

import 'pages_smoke_test.dart' show appFor, prepareEnv;

void main() {
  late AppState app;

  setUpAll(prepareEnv);

  setUp(() {
    app = AppState();
    app.clearQueue();
    app.playList(const [
      Track(
        title: '测试歌曲',
        artist: '测试歌手',
        album: '测试专辑',
        cover: '',
        seconds: 200,
      ),
    ]);
  });
  tearDown(() => app.dispose());

  Future<Rect> measureCover(WidgetTester t, Size window) async {
    t.view.physicalSize = window;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(appFor(app));
    app.openNowPlaying(NpTab.lyrics);
    for (var i = 0; i < 10; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(t.takeException(), isNull);
    final cover = find.descendant(
      of: find.byType(NowPlayingPage),
      matching: find.byType(Cover),
    );
    expect(cover, findsOneWidget);
    return t.getRect(cover);
  }

  testWidgets('右侧封面随窗口宽高自适应且不侵入左侧歌词区，受限时垂直居中', (t) async {
    final r1280 = await measureCover(t, const Size(1280, 800));
    final r1440 = await measureCover(t, const Size(1440, 900));
    final r1920 = await measureCover(t, const Size(1920, 1080));
    final rNarrowTall = await measureCover(t, const Size(1280, 1200));

    // Grows with larger windows and shrinks at the minimum window size to stay clear of the lyrics area (x = 820)
    expect(r1280.width, lessThan(r1440.width));
    expect(r1440.width, lessThan(r1920.width));
    expect(r1280.left, greaterThan(820));
    expect(r1440.left, greaterThan(820));
    expect(r1920.left, greaterThan(820));

    // In a narrow, tall window it's width-constrained and can't grow, so it should be vertically centered within [80, H - 110] on the right
    expect(rNarrowTall.width, closeTo(r1280.width, 1.0));
    const expectedCenterY = 80.0 + (1200.0 - 80.0 - 110.0) / 2;
    expect(rNarrowTall.center.dy, closeTo(expectedCenterY, 2.0));
  });

  testWidgets('底部播放栏与正在播放页循环按钮支持三态切换并切换单曲循环图标', (t) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    app.playList([
      Track.of(
        const m.Track(
          id: 't1',
          name: '测试歌曲',
          source: 'nosrc',
          duration: 200000,
        ),
      ),
    ]);
    app.setLoopMode(LoopMode.off);

    await t.pumpWidget(appFor(app));
    await t.pump(const Duration(milliseconds: 400));

    Finder repeatIco(String name) =>
        find.byWidgetPredicate((w) => w is Ico && w.name == name);

    // 1. off -> all
    expect(repeatIco('repeat'), findsOneWidget);
    expect(repeatIco('repeat-one'), findsNothing);
    await t.tap(repeatIco('repeat'));
    await t.pump(const Duration(milliseconds: 100));
    expect(app.repeatMode, LoopMode.all);
    expect(repeatIco('repeat'), findsOneWidget);
    expect(repeatIco('repeat-one'), findsNothing);

    // 2. all -> one
    await t.tap(repeatIco('repeat'));
    await t.pump(const Duration(milliseconds: 100));
    expect(app.repeatMode, LoopMode.one);
    expect(repeatIco('repeat-one'), findsOneWidget);
    expect(repeatIco('repeat'), findsNothing);

    // NowPlaying page also shows repeat-one icon and cycles back to off
    app.openNowPlaying(NpTab.lyrics);
    for (var i = 0; i < 6; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    final npRepeatOne = find.descendant(
      of: find.byType(NowPlayingPage),
      matching: repeatIco('repeat-one'),
    );
    expect(npRepeatOne, findsOneWidget);

    // 3. one -> off
    await t.tap(npRepeatOne);
    await t.pump(const Duration(milliseconds: 100));
    expect(app.repeatMode, LoopMode.off);
    expect(
      find.descendant(
        of: find.byType(NowPlayingPage),
        matching: repeatIco('repeat'),
      ),
      findsOneWidget,
    );
    await t.pump(const Duration(milliseconds: 400));
  });

  testWidgets(
    'long track artist credits stay within left column and ellipsize',
    (t) async {
      t.view.physicalSize = const Size(1280, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final artists = [
        for (var i = 1; i <= 25; i++)
          m.Artist(id: 'a$i', name: 'Guest Artist $i'),
      ];
      final track = Track.of(
        m.Track(
          id: 't-many',
          name: '测试多歌手歌曲',
          source: 'nosrc',
          artists: artists,
          duration: 200000,
        ),
      );
      app.playList([track]);

      await t.pumpWidget(appFor(app));
      // Queue tab shows the compact _TrackInfo header at the top of the 780px left column
      app.openNowPlaying(NpTab.queue);
      for (var i = 0; i < 10; i++) {
        await t.pump(const Duration(milliseconds: 100));
      }

      expect(t.takeException(), isNull);
      final artistText = find.descendant(
        of: find.byType(NowPlayingPage),
        matching: find.text(track.artist),
      );
      expect(artistText, findsOneWidget);
      // Left column is positioned at left: 40, width: 780 -> right edge <= 820
      expect(t.getTopRight(artistText).dx, lessThanOrEqualTo(820));
      final paragraph = t.renderObject<RenderParagraph>(artistText);
      expect(paragraph.maxLines, 1);
      expect(paragraph.overflow, TextOverflow.ellipsis);
      expect(paragraph.didExceedMaxLines, isTrue);
    },
  );
}
