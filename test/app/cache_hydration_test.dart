import 'dart:async';
import 'dart:convert';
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

void _addHomeOps(String dir) {
  File(p.join(dir, 'index.js')).writeAsStringSync(r'''
export async function home() {
  const n = (host.storage.get("homeCalls") ?? 0) + 1;
  host.storage.set("homeCalls", n);
  if (host.storage.get("offline")) throw new Error("offline");
  return { sections: [{ title: "home " + n }] };
}
export function homeCalls() { return host.storage.get("homeCalls") ?? 0; }
export function setOffline({ on }) { host.storage.set("offline", on); }
''', mode: FileMode.append);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(_cleanSupport);
  tearDown(_cleanSupport);

  test(
    'getData hydrates a fresh disk entry without another plugin call',
    () async {
      final dir = writeFixture(AppState.pluginsDir(), id: 'cachehydration');
      _addHomeOps(dir);
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final plugin = app.plugins.singleWhere((s) => s.dir == dir);
      final req = DataReq.home('cachehydration');

      final first = await app.getData(req);
      expect(first.sections.single.title, 'home 1');
      await app.cache.flush();

      app.cache.dropMemory();
      final second = await app.getData(req);

      expect(second.sections.single.title, 'home 1');
      expect(await plugin.invoke('homeCalls'), 1);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );

  test(
    'getData falls back to stale disk data when revalidation fails',
    () async {
      final dir = writeFixture(AppState.pluginsDir(), id: 'cachehydration');
      _addHomeOps(dir);
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final plugin = app.plugins.singleWhere((s) => s.dir == dir);
      final req = DataReq.home('cachehydration');

      final first = await app.getData(req);
      expect(first.sections.single.title, 'home 1');
      await app.cache.flush();

      final cacheFile = Directory(app.cache.dir)
          .listSync(recursive: true)
          .whereType<File>()
          .singleWhere((f) => f.path.endsWith('.json'));
      final stored = jsonDecode(cacheFile.readAsStringSync()) as Map;
      stored['at'] = DateTime.now()
          .subtract(const Duration(minutes: 6))
          .millisecondsSinceEpoch;
      cacheFile.writeAsStringSync(jsonEncode(stored), flush: true);

      await plugin.invoke('setOffline', {'on': true});
      app.cache.dropMemory();
      final stale = await app.getData(req);

      expect(stale.sections.single.title, 'home 1');
      await _waitFor(() async => await plugin.invoke('homeCalls') == 2);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );
}
