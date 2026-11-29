import 'dart:async';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/cache/playlist_mutations.dart';
import 'package:yesplaymusic/cache/swr.dart';

void main() {
  const pol = CachePolicy(
    fresh: Duration(minutes: 5),
    maxAge: Duration(days: 1),
    persist: false,
  );

  Map<String, Object?> detail(List<String> ids) => {
    'id': 'p1',
    'name': 'Old',
    'tracks': [
      for (final id in ids) {'source': 'plug', 'id': id, 'name': id},
    ],
  };

  List<String> idsOf(Object? raw) => [
    for (final t in (raw! as Map)['tracks'] as List) (t as Map)['id'] as String,
  ];

  test('rename mutation updates detail and playlist-list raw JSON copies', () {
    final oldDetail = detail(['a']);
    final renamedDetail = rawPlaylistRenamed(oldDetail, 'New')! as Map;
    expect(renamedDetail['name'], 'New');
    expect(oldDetail['name'], 'Old');

    final oldList = <Object?>[
      {'id': 'p1', 'name': 'Old'},
      {'id': 'p2', 'name': 'Other'},
    ];
    final renamedList = rawPlaylistInListRenamed(oldList, 'p1', 'New')! as List;
    expect(renamedList, [
      {'id': 'p1', 'name': 'New'},
      {'id': 'p2', 'name': 'Other'},
    ]);
    expect((oldList[0]! as Map)['name'], 'Old');
  });

  test('playlist removal removes only the matching raw list entry', () {
    final raw = <Object?>[
      {'id': 'p1', 'name': 'One'},
      {'id': 'p2', 'name': 'Two'},
      'not-a-playlist',
    ];
    expect(rawPlaylistInListRemoved(raw, 'p1'), [
      {'id': 'p2', 'name': 'Two'},
      'not-a-playlist',
    ]);
    expect(raw, hasLength(3));
  });

  test('move uses final zero-based index, including the last position', () {
    expect(idsOf(rawPlaylistTrackMoved(detail(['a', 'b', 'c']), 0, 2)), [
      'b',
      'c',
      'a',
    ]);
    expect(idsOf(rawPlaylistTrackMoved(detail(['a', 'b', 'c']), 2, 0)), [
      'c',
      'a',
      'b',
    ]);
    expect(idsOf(rawPlaylistTrackMoved(detail(['a', 'b', 'c']), 1, 2)), [
      'a',
      'c',
      'b',
    ]);
  });

  group('cache race behavior', () {
    late Directory tmp;
    late SwrStore cache;

    setUp(() {
      tmp = Directory.systemTemp.createTempSync('ypm_playlist_cache_test_');
      cache = SwrStore(dir: tmp.path);
    });

    tearDown(() {
      if (tmp.existsSync()) tmp.deleteSync(recursive: true);
    });

    test(
      'discardInflight stops a pre-mutation fetch but not a newer fetch',
      () async {
        const key = 'plug@acct/zh-CN/playlist/p1';
        final oldLoad = Completer<Object?>();
        final oldFetch = cache.fetch(key, pol, () => oldLoad.future);

        // The mutation starts while no cache entry exists yet: the older load
        // is detached before optimistic content is written.
        cache.discardInflight(key);
        cache.put(key, pol, detail(['b', 'c', 'a']));

        final newLoad = Completer<Object?>();
        final newFetch = cache.fetch(key, pol, () => newLoad.future);
        oldLoad.complete(detail(['a', 'b', 'c']));
        await oldFetch;
        expect(idsOf(cache.peek(key, pol)!.data), ['b', 'c', 'a']);

        newLoad.complete(detail(['c', 'a', 'b']));
        await newFetch;
        expect(idsOf(cache.peek(key, pol)!.data), ['c', 'a', 'b']);
      },
    );

    test(
      'mutate detaches a pre-mutation fetch even when no cache entry exists',
      () async {
        const key = 'plug@acct/zh-CN/playlist/p1';
        final oldLoad = Completer<Object?>();
        final oldFetch = cache.fetch(key, pol, () => oldLoad.future);

        // There is nothing to mutate yet, but starting the mutation still
        // retires the older load instead of letting it write the first cache entry.
        expect(cache.mutate(key, pol, (raw) => raw), isNull);
        oldLoad.complete(detail(['a', 'b', 'c']));
        await oldFetch;
        expect(cache.peek(key, pol), isNull);

        final fresh = await cache.fetch(key, pol, () async => detail(['x']));
        expect(identical(cache.peek(key, pol)!.data, fresh), isTrue);
      },
    );

    test('failed move restore puts back the exact previous raw value', () {
      const key = 'plug@acct/zh-CN/playlist/p1';
      final before = detail(['a', 'b', 'c']);
      cache.put(key, pol, before);

      final previous = cache.mutate(
        key,
        pol,
        (raw) => rawPlaylistTrackMoved(raw, 0, 2),
      );
      expect(idsOf(cache.peek(key, pol)!.data), ['b', 'c', 'a']);

      cache.restore(key, pol, previous);
      final restored = cache.peek(key, pol)!.data;
      expect(identical(restored, before), isTrue);
      expect(idsOf(restored), ['a', 'b', 'c']);
    });

    test('post-success move reapplication is idempotent', () {
      const key = 'plug@acct/zh-CN/playlist/p1';
      final before = detail(['a', 'b', 'c']);
      final movedToken = rawPlaylistTrackToken(before, 0);
      cache.put(key, pol, before);

      mutateCachedPlaylistTrack(
        cache,
        key,
        pol,
        0,
        2,
        expectedTrack: movedToken,
      );
      final optimistic = cache.peek(key, pol)!.data;
      expect(idsOf(optimistic), ['b', 'c', 'a']);

      // The post-success reapplication sees the moved track already at its
      // final position and leaves the exact cache object alone.
      mutateCachedPlaylistTrack(
        cache,
        key,
        pol,
        0,
        2,
        expectedTrack: movedToken,
      );
      expect(identical(cache.peek(key, pol)!.data, optimistic), isTrue);
      expect(idsOf(cache.peek(key, pol)!.data), ['b', 'c', 'a']);

      // If a refresh did overwrite it with the old order, the same
      // reapplication applies the move exactly once.
      cache.put(key, pol, before);
      mutateCachedPlaylistTrack(
        cache,
        key,
        pol,
        0,
        2,
        expectedTrack: movedToken,
      );
      expect(idsOf(cache.peek(key, pol)!.data), ['b', 'c', 'a']);
    });
  });
}
