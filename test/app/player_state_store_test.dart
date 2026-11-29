import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:isolate';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/player_state_store.dart';

PlayerStateSnapshot _snapshot() => PlayerStateSnapshot(
  tracks: const [
    m.Track(
      id: 't1',
      name: 'Song 1',
      source: 'test',
      artists: [m.Artist(id: 'a1', name: 'Artist')],
      album: m.Album(id: 'al1', name: 'Album'),
      duration: 180000,
    ),
  ],
  unshuffled: const [0],
  index: 0,
  position: 12,
  from: 'library',
  name: 'Queue',
  shuffle: true,
  repeat: 'one',
);

void main() {
  late Directory dir;
  late String path;

  setUp(() {
    dir = Directory.systemTemp.createTempSync('ypm_player_store_');
    path = p.join(dir.path, 'player.json');
  });

  tearDown(() {
    if (dir.existsSync()) dir.deleteSync(recursive: true);
  });

  test('player snapshots can be encoded in a worker isolate', () async {
    final text = await Isolate.run(
      () => encodePlayerStateSnapshot(_snapshot()),
    );
    final j = (jsonDecode(text) as Map).cast<String, Object?>();
    expect((j['tracks'] as List).single, isA<Map>());
    expect(j['unshuffled'], [0]);
    expect(j['position'], 12);
    expect(j['repeat'], 'one');
  });

  test('flush writes player state atomically as valid json', () async {
    final store = AsyncAtomicStateStore<PlayerStateSnapshot>(
      path: path,
      encode: encodePlayerStateSnapshot,
    );

    await store.flush(_snapshot());

    final j = (jsonDecode(File(path).readAsStringSync()) as Map)
        .cast<String, Object?>();
    expect((j['tracks'] as List).single['name'], 'Song 1');
    expect(j['from'], 'library');
    expect(j['shuffle'], isTrue);
    expect(dir.listSync().where((f) => f.path.endsWith('.tmp')), isEmpty);
  });

  test('coalesces a superseded write instead of committing it', () async {
    final entered = {
      for (final i in [1, 2]) i: Completer<void>(),
    };
    final gates = {
      for (final i in [1, 2]) i: Completer<void>(),
    };
    final store = AsyncAtomicStateStore<String>(
      path: path,
      encode: (s) => s,
      encodeInIsolate: false,
      beforeCommit: (generation) {
        entered[generation]?.complete();
        return gates[generation]?.future ?? Future.value();
      },
    );

    store.schedule('old');
    await entered[1]!.future.timeout(const Duration(seconds: 2));
    store.schedule('new');
    gates[1]!.complete();
    await entered[2]!.future.timeout(const Duration(seconds: 2));

    expect(File(path).existsSync(), isFalse);
    gates[2]!.complete();
    await store.waitForIdle().timeout(const Duration(seconds: 2));
    expect(File(path).readAsStringSync(), 'new');
  });

  test('writeNow wins over an older write already in flight', () async {
    final entered = Completer<void>();
    final gate = Completer<void>();
    final store = AsyncAtomicStateStore<String>(
      path: path,
      encode: (s) => s,
      encodeInIsolate: false,
      beforeCommit: (_) {
        entered.complete();
        return gate.future;
      },
    );

    store.schedule('old');
    await entered.future.timeout(const Duration(seconds: 2));
    store.writeNow('new');
    final idle = store.waitForIdle();
    gate.complete();
    await idle.timeout(const Duration(seconds: 2));

    expect(File(path).readAsStringSync(), 'new');
  });

  test('clear supersedes an older write already in flight', () async {
    final entered = Completer<void>();
    final gate = Completer<void>();
    final store = AsyncAtomicStateStore<String>(
      path: path,
      encode: (s) => s,
      encodeInIsolate: false,
      beforeCommit: (_) {
        entered.complete();
        return gate.future;
      },
    );

    store.schedule('old');
    await entered.future.timeout(const Duration(seconds: 2));
    store.clear();
    final idle = store.waitForIdle();
    gate.complete();
    await idle.timeout(const Duration(seconds: 2));

    expect(File(path).existsSync(), isFalse);
  });
}
