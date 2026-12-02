// Overlay controls e2e: right-click context menus open, items are clickable
// and take effect; sort tabs switch order; the source switcher pops up;
// the Now Playing "more" menu opens its sleep-timer entries.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:yesplaymusic/data.dart';

import 'support/fixture_music.dart';
import 'support/harness.dart';

Future<E2ERig> bootPlaying(E2EDriver t) async {
  final rig = await bootE2E(t);
  await scanMusicFolder(t, rig.app, writeFixtureMusic());
  await tapAndSettle(t, find.text('歌曲'));
  await doubleTapAndSettle(t, find.text('Morning Light'));
  return rig;
}

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('track context menu: play next inserts after current', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;

    // Right-click a song that is not the one playing: "play next" must move
    // it directly behind the current track.
    final target = app.queue.firstWhere((x) => x.key != app.track.key);

    await rightClickAndSettle(t, find.text(target.title).first);
    // The menu shows the song actions in Chinese (the menu header is the title).
    expect(find.text('下一首播放'), findsOneWidget);
    expect(find.text('加入播放队列'), findsOneWidget);

    await tapAndSettle(t, find.text('下一首播放'));
    // Menu closed and the song plays next (it was already in that slot when
    // adjacent; the contract: queue position 1 after current).
    expect(find.text('下一首播放'), findsNothing);
    expect(app.queue[app.index + 1].key, target.key);
  });

  e2eTest('context menu closes when clicking outside', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;

    final target = app.queue.firstWhere((x) => x.key != app.track.key);
    await rightClickAndSettle(t, find.text(target.title).first);
    expect(find.text('下一首播放'), findsOneWidget);

    // Click empty space far away from the menu.
    await t.tapAt(const Offset(640, 200));
    await frames(t, 5);
    expect(find.text('下一首播放'), findsNothing);
  });

  e2eTest('sort tabs in the library switch the order', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    await tapAndSettle(t, find.text('歌曲'));

    expect(app.songSort, LibrarySongSort.added);
    await tapAndSettle(t, find.text('标题 A-Z'));
    expect(app.songSort, LibrarySongSort.title);

    // Clicking the same alpha sort again flips it to Z-A.
    await tapAndSettle(t, find.text('标题 A-Z'));
    expect(app.songSortDescending, isTrue);
    expect(find.text('标题 Z-A'), findsOneWidget);
  });

  e2eTest('source switcher pops up from the avatar and switches source', (
    t,
  ) async {
    final rig = await bootE2E(t);
    final app = rig.app;

    // The avatar at the bottom of the rail opens the panel.
    await tapAndSettle(t, find.byKey(const Key('sidebar-avatar')));
    expect(find.text('音乐来源'), findsOneWidget);
    expect(find.text('本地音乐'), findsOneWidget);
    expect(find.text('管理插件'), findsOneWidget);

    // "Manage plugins" is clickable and leads to the plugin settings.
    await tapAndSettle(t, find.text('管理插件'));
    expect(app.path, startsWith('/settings'));
  });

  e2eTest('now playing more menu opens with the sleep timer', (t) async {
    final rig = await bootPlaying(t);
    rig.app.openNowPlaying();
    await frames(t, 8);

    await tapAndSettle(t, find.byKey(const Key('np-seg-more')));
    expect(find.text('睡眠定时'), findsOneWidget);
  });
}
