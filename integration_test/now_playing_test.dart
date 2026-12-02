// Now Playing e2e: open/close, transport buttons driving the fake engine,
// progress display, and the lyrics panel (with and without lyrics).
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:path/path.dart' as p;

import 'support/fixture_music.dart';
import 'support/harness.dart';

/// Boots, scans the fixture folder and starts playing the first row.
Future<E2ERig> bootPlaying(E2EDriver t) async {
  final rig = await bootE2E(t);
  await scanMusicFolder(t, rig.app, writeFixtureMusic());
  await tapAndSettle(t, find.text('歌曲'));
  await doubleTapAndSettle(t, firstSongRow);
  return rig;
}

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('opens from the mini player and collapses back', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    expect(app.npOpen, isFalse);

    await tapAndSettle(t, find.byKey(const Key('mini-now-seg')));
    expect(app.npOpen, isTrue);
    // The big play/pause control of the Now Playing bottom bar is up.
    expect(find.byKey(const Key('np-ctl-pause')), findsOneWidget);

    await tapAndSettle(t, find.byKey(const Key('np-seg-chevron-down')));
    expect(app.npOpen, isFalse);
  });

  e2eTest('play/pause/next/previous buttons drive playback state', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    expect(app.playing, isTrue);

    // Mini player transport: pause then play.
    await tapAndSettle(t, find.byKey(const Key('mini-ctl-pause')));
    expect(app.playing, isFalse);
    expect(rig.engine.isPlaying, isFalse);
    expect(find.byKey(const Key('mini-ctl-play')), findsOneWidget);

    await tapAndSettle(t, find.byKey(const Key('mini-ctl-play')));
    expect(app.playing, isTrue);
    expect(rig.engine.isPlaying, isTrue);

    // Next moves to the next track in the queue; previous returns (position
    // is 0, so it steps back instead of restarting).
    final first = app.track.title;
    await tapAndSettle(t, find.byKey(const Key('mini-ctl-next')));
    expect(app.track.title, isNot(first));
    final second = app.track.title;
    expect(app.playing, isTrue);
    expect(rig.engine.opens.length, greaterThanOrEqualTo(2));

    await tapAndSettle(t, find.byKey(const Key('mini-ctl-previous')));
    expect(app.track.title, first);
    expect(app.track.title, isNot(second));
  });

  e2eTest('the same controls on Now Playing drive playback state', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    app.openNowPlaying();
    await frames(t, 8);

    await tapAndSettle(t, find.byKey(const Key('np-ctl-pause')));
    expect(app.playing, isFalse);

    await tapAndSettle(t, find.byKey(const Key('np-ctl-play')));
    expect(app.playing, isTrue);

    final first = app.track.title;
    await tapAndSettle(t, find.byKey(const Key('np-ctl-next')));
    expect(app.track.title, isNot(first));
  });

  e2eTest('progress label follows the fake engine position', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    app.openNowPlaying();
    await frames(t, 8);

    // mpv would report positions continuously; the fake reports on tick().
    rig.engine.tick(const Duration(minutes: 1));
    await frames(t, 4);
    expect(app.position, closeTo(60, 1));
    expect(find.text('1:00'), findsWidgets);
  });

  e2eTest('lyrics panel: no lyrics shows the big info layout', (t) async {
    final rig = await bootPlaying(t);
    final app = rig.app;
    app.openNowPlaying();
    await frames(t, 10);

    // Local files without .lrc sidecars have no lyrics: the lyrics tab shows
    // the big track info instead of a lyrics list.
    expect(app.hasLyrics, isFalse);
    expect(find.byKey(const ValueKey('lyrics')), findsNothing);
    expect(find.text(app.track.title), findsWidgets);
  });

  e2eTest('lyrics panel: .lrc sidecar lines are rendered', (t) async {
    // Every fixture song gets lyrics: the playing row is whichever sorts
    // first, and all of them must have some.
    final dir = writeFixtureMusic();
    for (final s in fixtureSongs) {
      File(p.join(dir, s.file.replaceAll('.wav', '.lrc'))).writeAsStringSync(
        '[00:01.00]First fixture line\n[00:03.00]Second fixture line\n',
      );
    }
    final rig = await bootE2E(t);
    await scanMusicFolder(t, rig.app, dir);
    await tapAndSettle(t, find.text('歌曲'));
    await doubleTapAndSettle(t, firstSongRow);

    rig.app.openNowPlaying();
    await frames(t, 12);

    expect(rig.app.hasLyrics, isTrue);
    expect(find.byKey(const ValueKey('lyrics')), findsOneWidget);
    expect(find.textContaining('fixture line'), findsWidgets);
  });
}
