import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart' show RoundBtn;
import 'package:yesplaymusic/state.dart';

import '../pages/pages_smoke_test.dart' show appFor, prepareEnv;

class _PlaylistSaveSource extends Source {
  _PlaylistSaveSource({this.playlistDetail, this.asyncSave = false});

  final m.Playlist? playlistDetail;
  final bool asyncSave;

  @override
  final info = const m.SourceInfo(id: 'demo', name: 'Demo');

  @override
  final ops = {Op.playlist, Op.playlists, Op.savePlaylist};

  final saveCalls = <(String, bool)>[];
  final pending = <Completer<void>>[];

  @override
  Future<m.Playlist> playlist(String id) async =>
      playlistDetail ??
      m.Playlist(id: id, name: 'Demo Playlist', owner: 'Other');

  @override
  Future<List<m.Playlist>> playlists() async => const [];

  @override
  Future<void> savePlaylist(String id, bool on) {
    saveCalls.add((id, on));
    if (!asyncSave) return Future.value();
    final c = Completer<void>();
    pending.add(c);
    return c.future;
  }
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

void main() {
  setUpAll(prepareEnv);

  group('AppState.toggleSavePlaylist', () {
    late AppState app;
    late _PlaylistSaveSource src;
    const pl = m.Playlist(id: 'pl42', name: 'Indie Mix', owner: 'Alice');

    setUp(() {
      app = AppState();
      src = _PlaylistSaveSource(asyncSave: true);
      app.sources.add(src);
    });

    tearDown(() => app.dispose());

    test('saves, ignores concurrent taps, and unsaves', () async {
      final key = AppState.playlistKey('demo', 'pl42');

      unawaited(app.toggleSavePlaylist('demo', pl));
      expect(app.savedPlaylists, contains(key));

      // Duplicate tap while in flight is ignored.
      unawaited(app.toggleSavePlaylist('demo', pl));
      expect(src.saveCalls, [('pl42', true)]);

      src.pending.single.complete();
      await pumpEventQueue();
      expect(app.savedPlaylists, contains(key));

      unawaited(app.toggleSavePlaylist('demo', pl));
      expect(app.savedPlaylists, isNot(contains(key)));
      expect(src.saveCalls, [('pl42', true), ('pl42', false)]);

      src.pending.last.complete();
      await pumpEventQueue();
      expect(app.savedPlaylists, isNot(contains(key)));
    });

    test('reverts savedPlaylists on error and allows retry', () async {
      final key = AppState.playlistKey('demo', 'pl42');

      unawaited(app.toggleSavePlaylist('demo', pl));
      expect(app.savedPlaylists, contains(key));

      src.pending.single.completeError(
        const SourceError(SourceErrorKind.failed, 'boom'),
      );
      await pumpEventQueue();
      expect(app.savedPlaylists, isNot(contains(key)));

      unawaited(app.toggleSavePlaylist('demo', pl));
      expect(src.saveCalls, [('pl42', true), ('pl42', true)]);
      src.pending.last.complete();
      await pumpEventQueue();
      expect(app.savedPlaylists, contains(key));
    });

    test('updates loaded library playlists when saving and unsaving', () async {
      app.setSource('demo');
      final lib = app.library!;
      await pumpEventQueue();
      expect(lib.playlists, isEmpty);

      unawaited(app.toggleSavePlaylist('demo', pl));
      src.pending.last.complete();
      await pumpEventQueue();
      expect(lib.playlists.map((p) => p.id), ['pl42']);
      expect(lib.playlists.single.saved, isTrue);

      unawaited(app.toggleSavePlaylist('demo', pl));
      src.pending.last.complete();
      await pumpEventQueue();
      expect(lib.playlists, isEmpty);
    });
  });

  group('RemotePlaylistPage save button', () {
    testWidgets('shows synced saved state and toggles via savePlaylist', (
      t,
    ) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final src = _PlaylistSaveSource(
        playlistDetail: const m.Playlist(
          id: 'p1',
          name: 'Curated Mix',
          owner: 'Curator',
          saved: true,
        ),
      );
      final app = AppState()..sources.add(src);
      app.go(AppState.remoteRoute('playlist', 'demo', 'p1'));
      addTearDown(app.dispose);

      await t.pumpWidget(appFor(app));
      await _frames(t);

      RoundBtn heartBtn() => t
          .widgetList<RoundBtn>(find.byType(RoundBtn))
          .firstWhere((b) => b.icon == 'heart' || b.icon == 'heart-filled');

      expect(heartBtn().icon, 'heart-filled');
      expect(heartBtn().on, isTrue);

      await t.tap(find.byWidget(heartBtn()));
      await _frames(t);

      expect(src.saveCalls, [('p1', false)]);
      expect(heartBtn().icon, 'heart');
      expect(heartBtn().on, isFalse);

      await t.tap(find.byWidget(heartBtn()));
      await _frames(t);

      expect(src.saveCalls, [('p1', false), ('p1', true)]);
      expect(heartBtn().icon, 'heart-filled');
      expect(heartBtn().on, isTrue);

      // Settle the toast auto-dismiss timer.
      await t.pump(const Duration(seconds: 2));
    });

    testWidgets('hides save button for user-owned playlists', (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final src = _PlaylistSaveSource(
        playlistDetail: const m.Playlist(
          id: 'mine1',
          name: 'My Playlist',
          owner: 'Me',
          mine: true,
        ),
      );
      final app = AppState()..sources.add(src);
      app.go(AppState.remoteRoute('playlist', 'demo', 'mine1'));
      addTearDown(app.dispose);

      await t.pumpWidget(appFor(app));
      await _frames(t);

      final hearts = t
          .widgetList<RoundBtn>(find.byType(RoundBtn))
          .where((b) => b.icon == 'heart' || b.icon == 'heart-filled');
      expect(hearts, isEmpty);
    });
  });
}
