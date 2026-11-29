import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/plugin/cache_invalidation.dart';

void main() {
  test('normalizes and validates invalidation paths', () {
    expect(normalizePluginCachePaths(null), isNull);
    expect(normalizePluginCachePaths(const []), isEmpty);
    expect(
      normalizePluginCachePaths(const ['home', 'browse/charts', 'stream/t1']),
      ['home', 'browse/charts', 'stream/t1'],
    );

    for (final bad in [
      '',
      '/home',
      'home/',
      'home//x',
      '../home',
      'home/../x',
      'nope',
      'home/subpage',
      'library/history',
    ]) {
      expect(
        () => normalizePluginCachePaths([bad]),
        throwsA(
          isA<PluginCachePathException>().having(
            (e) => e.message,
            'message',
            contains('cache.invalidate:'),
          ),
        ),
        reason: bad,
      );
    }
    expect(
      () => normalizePluginCachePaths(const ['home', 1]),
      throwsA(isA<PluginCachePathException>()),
    );
    expect(
      () => normalizePluginCachePaths('home'),
      throwsA(isA<PluginCachePathException>()),
    );
  });

  test('API key matching crosses account and language namespaces only', () {
    const source = 'music';
    bool m(String path, String key) => pluginCacheApiMatches(source, path, key);

    expect(m('playlist/123', 'music@guest/zh-CN/playlist/123'), isTrue);
    expect(m('playlist/123', 'music@u42/en/playlist/123'), isTrue);
    expect(m('playlist/123', 'music@u42/en/playlist/1234'), isFalse);
    expect(m('playlist', 'music@u42/en/playlist/123'), isTrue);
    expect(m('browse', 'music@guest/zh-CN/browse'), isTrue);
    expect(m('browse', 'music@guest/zh-CN/browse/charts'), isTrue);
    expect(m('browse/charts', 'music@guest/zh-CN/browse/charts'), isTrue);
    expect(m('home', 'music@guest/zh-CN/home'), isTrue);
    expect(m('home', 'music@guest/zh-CN/homeless'), isFalse);
    expect(m('library/tracks', 'music@u42/library/tracks'), isTrue);
    expect(m('library', 'music@u42/library/playlists'), isTrue);
    expect(m('home', 'other@guest/zh-CN/home'), isFalse);
    expect(pluginCacheApiMatches(source, null, 'music@u42/en/home'), isTrue);
    expect(pluginCacheApiMatches(source, null, 'other@u42/en/home'), isFalse);
  });

  test('audio key matching is exact for a track and broad for stream', () {
    bool m(String path, String key) =>
        pluginCacheAudioMatches('music', path, key);

    expect(m('stream', 'music@guest/t1'), isTrue);
    expect(m('stream', 'music@u42/nested/t1'), isTrue);
    expect(m('stream/t1', 'music@guest/t1'), isTrue);
    expect(m('stream/t1', 'music@u42/t1'), isTrue);
    expect(m('stream/t1', 'music@u42/t10'), isFalse);
    expect(m('stream/t1', 'other@u42/t1'), isFalse);
    expect(pluginCacheAudioMatches('music', null, 'music@u42/t1'), isTrue);
  });

  test('queue coalesces bursts and throttles trailing invalidations', () async {
    final applied = <(String, Set<String>?)>[];
    final q = PluginCacheInvalidationQueue(
      (source, paths) => applied.add((source, paths)),
      coalesce: const Duration(milliseconds: 20),
      minInterval: const Duration(milliseconds: 80),
    );
    addTearDown(q.dispose);

    for (var i = 0; i < 100; i++) {
      q.request('music', {'home', 'browse/$i'});
    }
    await Future<void>.delayed(const Duration(milliseconds: 50));
    expect(applied, hasLength(1));
    // More than 64 pending paths collapse to the plugin-wide form.
    expect(applied.single.$2, isNull);

    q.request('music', {'profile'});
    await Future<void>.delayed(const Duration(milliseconds: 30));
    expect(applied, hasLength(1));
    await Future<void>.delayed(const Duration(milliseconds: 80));
    expect(applied, hasLength(2));
    expect(applied.last.$2, {'profile'});

    q.request('other', {'home'});
    await Future<void>.delayed(const Duration(milliseconds: 40));
    expect(applied, hasLength(3));
    expect(applied.last.$1, 'other');
  });
}
