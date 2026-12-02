// Local music flow e2e: scan a fixture folder, see the songs in the library,
// play them from the list, and check the mini player and the queue tab.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:yesplaymusic/state.dart';

import 'support/fixture_music.dart';
import 'support/harness.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('scan fixture folder, songs listed, double-click plays', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    final dir = writeFixtureMusic();

    // No mini player before anything is in the queue.
    expect(find.byKey(const Key('mini-now-seg')), findsNothing);

    await scanMusicFolder(t, app, dir);

    expect(app.hasLibrary, isTrue);
    expect(app.scanning, isFalse);
    // Songs tab: the fixture songs show by their RIFF INFO titles.
    await tapAndSettle(t, find.text('歌曲'));
    expect(app.path, '/library/songs');
    expect(find.text('Morning Light'), findsOneWidget);
    expect(find.text('Evening Tide'), findsOneWidget);
    // Third song may be below the fold; the library data is the contract.
    expect(
      app.library!.tracks.map((x) => x.title).toSet(),
      containsAll({'Morning Light', 'Evening Tide', 'Midnight Run'}),
    );
    // Nothing plays yet: scanning never queues by itself.
    expect(app.hasQueue, isFalse);
    expect(find.byKey(const Key('mini-now-seg')), findsNothing);

    // Double-clicking a row replaces the queue with the library list and
    // plays the double-clicked song.
    await doubleTapAndSettle(t, find.text('Morning Light'));
    expect(app.playing, isTrue);
    expect(app.hasQueue, isTrue);
    expect(app.track.title, 'Morning Light');
    expect(rig.engine.opens, isNotEmpty);
    expect(rig.engine.isPlaying, isTrue);
    // The queue is the whole library in list order, starting at the row.
    expect(app.queue.length, 3);

    // Mini player now shows the song.
    await frames(t, 4);
    expect(find.byKey(const Key('mini-now-seg')), findsOneWidget);
  });

  e2eTest('context menu adds a song to the queue', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    await scanMusicFolder(t, app, writeFixtureMusic());
    await tapAndSettle(t, find.text('歌曲'));
    await doubleTapAndSettle(t, firstSongRow);
    expect(app.queue.length, 3);
    final before = app.queue.length;
    // The third song row is a different song than the one playing.
    final target = find.byWidgetPredicate(
      (w) =>
          w.key is ValueKey<String> &&
          (w.key! as ValueKey<String>).value.startsWith('song-row-3-'),
    );
    final key = (target.evaluate().first.widget.key! as ValueKey<String>).value;
    // The key is song-row-N-<track key>; the title comes from the queue.
    expect(key, isNot(startsWith('song-row-3-${app.track.key}')));

    // Right-click the row: the context menu opens with the song actions.
    await rightClickAndSettle(t, target);
    expect(find.text('播放'), findsWidgets);
    expect(find.text('加入播放队列'), findsOneWidget);

    // Clicking the item appends the song to the queue and closes the menu.
    await tapAndSettle(t, find.text('加入播放队列'));
    expect(find.text('加入播放队列'), findsNothing);
    expect(app.queue.length, before + 1);
    expect(key, endsWith(app.queue.last.key));
  });

  e2eTest('up next in the queue tab reflects the playing queue', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    await scanMusicFolder(t, app, writeFixtureMusic());
    await tapAndSettle(t, find.text('歌曲'));
    await doubleTapAndSettle(t, firstSongRow);
    expect(app.playing, isTrue);

    // Open Now Playing on the queue tab.
    app.openNowPlaying(NpTab.queue);
    await frames(t, 8);
    expect(find.text('接下来'), findsOneWidget);

    // The library queue has three songs; playing the first leaves the other
    // two in up next, and the panel lists the next title.
    expect(app.queue.length, 3);
    expect(app.upNext.length, 2);
    expect(find.text(app.upNext.first.title), findsWidgets);

    // Empty state: with nothing queued the panel shows the empty text.
    app.clearQueue();
    await frames(t, 6);
    expect(find.text('队列里没有更多歌曲了'), findsOneWidget);
  });
}
