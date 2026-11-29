import 'dart:async';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/cache/requests.dart';
import 'package:yesplaymusic/state.dart';

import '../plugin/fixture.dart';

void _cleanSupport() {
  final support = Directory(AppState.supportDir());
  if (!support.existsSync()) return;
  for (final e in support.listSync(followLinks: false)) {
    e.deleteSync(recursive: true);
  }
}

Future<void> _waitFor(FutureOr<bool> Function() test) async {
  for (var i = 0; i < 80; i++) {
    if (await test()) return;
    await Future<void>.delayed(const Duration(milliseconds: 25));
  }
  expect(await test(), isTrue);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(_cleanSupport);
  tearDown(_cleanSupport);

  test(
    'host cache invalidation is plugin-scoped and preserves plugin data',
    () async {
      final dir = writeFixture(AppState.pluginsDir(), id: 'cacheplug');
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final plugin = app.plugins.singleWhere((s) => s.dir == dir);

      await plugin.invoke('store', {'v': 'keep'});
      await plugin.invoke('files');
      final dataDir = p.join(AppState.supportDir(), 'plugin-data', 'cacheplug');
      expect(File(p.join(dataDir, 'storage.json')).existsSync(), isTrue);
      expect(File(p.join(dataDir, 'files', 'index.json')).existsSync(), isTrue);

      const pol = Policies.home;
      for (final key in [
        'cacheplug@guest/zh-CN/home',
        'cacheplug@u42/en/home',
        'cacheplug@u42/library/tracks',
        'other@guest/zh-CN/home',
      ]) {
        app.cache.put(key, pol, {'key': key});
      }
      await app.cache.flush();
      app.cache.dropMemory();

      Future<bool> pluginKeysGone() async =>
          await app.cache.read('cacheplug@guest/zh-CN/home', pol) == null &&
          await app.cache.read('cacheplug@u42/en/home', pol) == null &&
          await app.cache.read('cacheplug@u42/library/tracks', pol) == null;

      await plugin.invoke('cacheInvalidateAll');
      await _waitFor(pluginKeysGone);
      // Give the post-scan sweep of resurrected entries a chance to run.
      await Future<void>.delayed(const Duration(milliseconds: 150));
      expect(await pluginKeysGone(), isTrue);
      expect(await app.cache.read('other@guest/zh-CN/home', pol), isNotNull);

      expect(File(p.join(dataDir, 'storage.json')).existsSync(), isTrue);
      expect(File(p.join(dataDir, 'files', 'index.json')).existsSync(), isTrue);
      expect(await plugin.invoke('store', {'v': null}), 'keep');
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );

  test('library invalidation drops the in-memory library snapshot', () async {
    final dir = writeFixture(AppState.pluginsDir(), id: 'cacheplug');
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    final plugin = app.plugins.singleWhere((s) => s.dir == dir);
    app.setSource('cacheplug');

    final before = app.library;
    expect(before, isNotNull);
    await plugin.invoke('cacheInvalidate', {'value': 'library'});
    await _waitFor(() => !identical(app.library, before));
    // Let the replacement library load finish before the app is disposed.
    await pumpEventQueue();
    await Future<void>.delayed(const Duration(milliseconds: 100));
    await pumpEventQueue();
  }, timeout: const Timeout(Duration(seconds: 30)));
}
