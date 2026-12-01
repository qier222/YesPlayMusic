// Comments layout: the action row and every comment row share one width ([commentsWidth]),
// so the Write Comment button's right edge aligns exactly with the right edge of the comment
// content below; long localizations shrink the comment count instead of overflowing the row.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/comments.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _CommentSource extends Source {
  @override
  final info = const m.SourceInfo(id: 'test', name: 'Test');

  @override
  Set<String> get ops => const {Op.comments, Op.postComment, Op.likeComment};

  /// Pretend comment total; read when a page is fetched, so a test can raise it before opening the panel.
  var total = 3;

  @override
  Future<m.CommentPage> comments(
    String id, {
    String sort = 'hot',
    int offset = 0,
  }) async {
    if (offset > 0) return const m.CommentPage(more: false);
    return m.CommentPage(
      comments: [
        for (var i = 0; i < 3; i++)
          m.Comment(
            id: 'c$i',
            text: 'Comment body $i',
            userName: 'User $i',
            time: 1700000000000,
            likes: 5,
          ),
      ],
      total: total,
      more: false,
    );
  }
}

Track _track() => const Track(
  title: '测试歌曲',
  artist: '测试歌手',
  album: '测试专辑',
  cover: '',
  seconds: 200,
  ref: m.Track(id: 't1', name: '测试歌曲', source: 'test', duration: 200000),
);

void main() {
  late AppState app;

  setUpAll(prepareEnv);

  late _CommentSource source;

  setUp(() {
    source = _CommentSource();
    app = AppState();
    app.clearQueue();
    app.sources.add(source);
    app.playList([_track()]);
  });
  tearDown(() => app.dispose());

  /// Opens Now Playing on the comments tab at the minimum window size and waits for the first comment page.
  Future<void> openComments(
    WidgetTester t, {
    Locale locale = const Locale('zh'),
  }) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(appFor(app, locale: locale));
    app.openNowPlaying(NpTab.comments);
    for (var i = 0; i < 12; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    // Let the playback debounce (a real 300ms timer in AppState) finish,
    // otherwise it notifies after the app is disposed between tests.
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 400)),
    );
    await t.pump();
  }

  /// The Write Comment button, found by its localized label.
  Finder writeButton(WidgetTester t) {
    final l = AppLocalizations.of(t.element(find.byType(CommentsPanel)));
    return find.byWidgetPredicate((w) => w is Btn && w.label == l.commentWrite);
  }

  /// The panel's width-fixing box: the one render object holding [commentsWidth].
  Finder contentBox() =>
      find.byWidgetPredicate((w) => w is SizedBox && w.width == commentsWidth);

  testWidgets('panel and comment rows share one width', (t) async {
    await openComments(t);
    expect(t.takeException(), isNull);

    expect(find.byType(CommentsPanel), findsOneWidget);
    final box = contentBox();
    expect(box, findsOneWidget);
    expect(t.getRect(box).width, commentsWidth);

    // The comment row body spans the full width, so the row's right edge is the content edge.
    final body = find.byWidgetPredicate(
      (w) => w is CjkText && w.data == 'Comment body 0',
    );
    expect(body, findsOneWidget);
    double? widest;
    t.element(body).visitAncestorElements((e) {
      final r = e.renderObject;
      if (r is RenderBox && r.hasSize && r.size.width <= commentsWidth) {
        widest = widest == null
            ? r.size.width
            : widest! > r.size.width
            ? widest
            : r.size.width;
        if (r.size.width == commentsWidth) return false;
      }
      return true;
    });
    expect(widest, commentsWidth);
  });

  testWidgets(
    'write button right edge aligns with the comment content right edge',
    (t) async {
      const locale = Locale('zh');
      await openComments(t, locale: locale);
      expect(t.takeException(), isNull);

      final panelRight = t.getRect(contentBox()).right;

      final btn = writeButton(t);
      expect(btn, findsOneWidget);
      expect(t.getRect(btn).right, closeTo(panelRight, 0.5));

      // The reply affordance ends the bottom row of each comment, so its right edge is the content edge too.
      final reply = find.byWidgetPredicate(
        (w) => w is CjkText && w.data == '回复',
      );
      expect(reply, findsWidgets);
      expect(t.getRect(reply.first).right, closeTo(panelRight, 0.5));
    },
  );

  testWidgets('action row does not overflow in long locales', (t) async {
    for (final locale in AppLocalizations.supportedLocales) {
      await openComments(t, locale: locale);
      expect(
        t.takeException(),
        isNull,
        reason: 'overflow in ${locale.languageCode}',
      );
    }
  });

  testWidgets('long comment count yields instead of pushing the button', (
    t,
  ) async {
    source.total = 2147483647;

    const locale = Locale('ru');
    await openComments(t, locale: locale);
    expect(t.takeException(), isNull);

    final panelRight = t.getRect(contentBox()).right;
    final btn = writeButton(t);
    expect(btn, findsOneWidget);
    expect(t.getRect(btn).right, closeTo(panelRight, 0.5));

    // The count is right-aligned inside the slack next to the button.
    final count = find.byWidgetPredicate(
      (w) => w is CjkText && (w.data ?? '').contains('коммент.'),
    );
    expect(count, findsOneWidget);
    expect(
      t.getRect(count).right,
      closeTo(t.getRect(writeButton(t)).left - 16, 0.5),
    );
  });
}
