// Empty/error states e2e: empty library, search with no results, and search
// hits that play into the queue.
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:yesplaymusic/music/models.dart' as m;

import 'support/fake_source.dart';
import 'support/harness.dart';

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(prepareE2E);
  tearDown(cleanupE2E);

  e2eTest('empty library shows the empty state with actions', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;

    expect(app.hasLibrary, isFalse);
    expect(app.library, isNull);
    expect(find.text('音乐库还是空的'), findsOneWidget);
    expect(find.text('添加音乐文件夹'), findsOneWidget);
    expect(find.text('添加音乐源'), findsOneWidget);
  });

  FakeRemoteSource sourceWithHits() {
    final src = FakeRemoteSource();
    src.tracks.addAll([
      m.Track(
        id: 's1',
        name: 'Sunrise Avenue',
        source: src.id,
        duration: 200000,
        artists: [const m.Artist(id: 'a1', name: 'Sunset Band')],
      ),
      m.Track(
        id: 's2',
        name: 'Sunset Valley',
        source: src.id,
        duration: 190000,
        artists: [const m.Artist(id: 'a1', name: 'Sunset Band')],
      ),
    ]);
    return src;
  }

  e2eTest('search with matches lists songs that play on click', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    final src = sourceWithHits();
    app.sources.add(src);
    app.setSource(src.id);
    await frames(t);

    await tapAndSettle(t, find.byKey(const Key('nav-search')));
    await tapAndSettle(t, find.byType(EditableText));
    await t.enterText(find.byType(EditableText), 'sun');
    // The search box debounces input by 450 ms before querying.
    await frames(t, 8);
    expect(find.text('Sunrise Avenue'), findsOneWidget);
    expect(find.text('Sunset Valley'), findsOneWidget);

    // Double-clicking a result plays it (fake stream URL, fake engine);
    // the same interaction as the library list.
    await doubleTapAndSettle(t, find.text('Sunrise Avenue'));
    expect(app.track.ref?.id, 's1');
    expect(app.playing, isTrue);
  });

  e2eTest('search without matches shows the no-results text', (t) async {
    final rig = await bootE2E(t);
    final app = rig.app;
    final src = sourceWithHits();
    app.sources.add(src);
    app.setSource(src.id);
    await frames(t);

    await tapAndSettle(t, find.byKey(const Key('nav-search')));
    await tapAndSettle(t, find.byType(EditableText));
    await t.enterText(find.byType(EditableText), 'zzzznothing');
    await frames(t, 8);
    expect(find.text('没有找到「zzzznothing」'), findsOneWidget);
  });
}
