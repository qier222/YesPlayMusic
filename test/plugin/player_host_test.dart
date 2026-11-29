import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/plugin/manifest.dart';
import 'package:yesplaymusic/plugin/runtime.dart';

void main() {
  late Directory tmp;

  setUp(() => tmp = Directory.systemTemp.createTempSync('ypm_player_host_'));
  tearDown(() => tmp.deleteSync(recursive: true));

  Future<({PluginRuntime rt, List<String> asks})> make({
    List<String> player = const [],
  }) async {
    final dir = Directory(p.join(tmp.path, 'plugin'))..createSync();
    File(p.join(dir.path, 'index.js')).writeAsStringSync('''
export async function current() { return await host.player.current(); }
export async function lyrics() { return await host.player.lyrics(); }
''');
    final manifestText = jsonEncode({
      'id': 'bridge.test',
      'name': 'Bridge',
      'permissions': {'player': player},
    });
    final asks = <String>[];
    final rt = PluginRuntime(
      manifest: PluginManifest.parse(manifestText),
      dir: dir.path,
      dataDir: p.join(tmp.path, 'data'),
      onAsk: (op, args) async {
        asks.add(op);
        return op == 'player.current'
            ? {
                'track': null,
                'playing': false,
                'position': 0,
                'updatedAt': 1795952400000,
              }
            : {'track': null, 'loading': false, 'lyrics': null};
      },
    );
    await rt.load();
    return (rt: rt, asks: asks);
  }

  test('player permissions are enforced before asking the app', () async {
    final (:rt, :asks) = await make();
    addTearDown(rt.dispose);
    for (final op in ['current', 'lyrics']) {
      await expectLater(
        rt.call(op),
        throwsA(
          isA<PluginError>().having(
            (e) => e.message,
            'message',
            contains('missing player permission'),
          ),
        ),
      );
    }
    expect(asks, isEmpty);
  });

  test('state and lyrics permissions are independent', () async {
    final (:rt, :asks) = await make(player: ['state']);
    addTearDown(rt.dispose);
    final state = await rt.call('current') as Map;
    expect(state['position'], 0);
    expect(state['updatedAt'], 1795952400000);
    await expectLater(rt.call('lyrics'), throwsA(isA<PluginError>()));
    expect(asks, ['player.current']);
  });

  test('lyrics permission allows the lyrics snapshot', () async {
    final (:rt, :asks) = await make(player: ['lyrics']);
    addTearDown(rt.dispose);
    expect(await rt.call('lyrics'), {
      'track': null,
      'loading': false,
      'lyrics': null,
    });
    await expectLater(rt.call('current'), throwsA(isA<PluginError>()));
    expect(asks, ['player.lyrics']);
  });
}
