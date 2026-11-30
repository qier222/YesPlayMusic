import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/plugin/manifest.dart';
import 'package:yesplaymusic/plugin/runtime.dart';

const _js = r'''
export async function toast({ text }) {
  host.ui.toast(text);
  return "ok";
}
export async function manyToasts() {
  for (let i = 0; i < 20; i++) host.ui.toast("toast " + i);
  return "ok";
}
export async function toastBad({ kind }) {
  let value;
  if (kind === "toJSONObject") value = { toJSON: () => "encoded" };
  if (kind === "boxedString") value = new String("boxed");
  if (kind === "object") value = { text: "object" };
  if (kind === "array") value = ["array"];
  if (kind === "number") value = 42;
  if (kind === "boolean") value = true;
  if (kind === "null") value = null;
  if (kind === "undefined") value = undefined;
  if (kind === "function") value = () => "function";
  if (kind === "symbol") value = Symbol("symbol");
  host.ui.toast(value);
  return "ok";
}
export async function dialog({ options }) {
  return await host.ui.dialog(options);
}
export async function dialogWithBadOptional({ kind }) {
  const options = { title: "T" };
  if (kind === "messageFunction") options.message = () => {};
  if (kind === "confirmSymbol") options.confirmText = Symbol("confirm");
  if (kind === "cancelObject") options.cancelText = { toJSON: () => "cancel" };
  if (kind === "dangerFunction") options.danger = () => true;
  return await host.ui.dialog(options);
}
''';

void main() {
  late Directory tmp;

  setUp(() => tmp = Directory.systemTemp.createTempSync('ypm_ui_host_'));
  tearDown(() => tmp.deleteSync(recursive: true));

  Future<({PluginRuntime rt, List<Map<String, Object?>> asks})> make({
    Future<Object?> Function(String op, Map<String, Object?> args)? onAsk,
  }) async {
    final dir = Directory(p.join(tmp.path, 'plugin'))..createSync();
    File(p.join(dir.path, 'index.js')).writeAsStringSync(_js);
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
      jsonEncode({'id': 'ui.test', 'name': 'UI Test', 'main': 'index.js'}),
    );
    final asks = <Map<String, Object?>>[];
    final rt = PluginRuntime(
      manifest: PluginManifest.parse(
        File(p.join(dir.path, 'plugin.json')).readAsStringSync(),
      ),
      dir: dir.path,
      dataDir: p.join(tmp.path, 'data'),
      onAsk:
          onAsk ??
          (op, args) async {
            asks.add({'op': op, ...args});
            return op == 'ui.dialog' ? true : null;
          },
    );
    await rt.load();
    addTearDown(rt.dispose);
    return (rt: rt, asks: asks);
  }

  Matcher fails(String text) => throwsA(
    isA<PluginError>().having((e) => e.message, 'message', contains(text)),
  );

  test('toast is fire-and-forget and is not rate limited', () async {
    final (:rt, :asks) = await make();
    expect(await rt.call('toast', {'text': 'hello'}), 'ok');
    expect(await rt.call('manyToasts'), 'ok');
    expect(asks, hasLength(21));
    expect(asks.first['op'], 'ui.toast');
    expect(asks.first['text'], 'hello');
    expect(asks.last['text'], 'toast 19');
  });

  test(
    'toast validation rejects missing, non-string and over-limit text',
    () async {
      final (:rt, :asks) = await make();
      await expectLater(rt.call('toast', {}), fails('text is required'));
      await expectLater(
        rt.call('toast', {'text': 42}),
        fails('text must be a string'),
      );
      await expectLater(
        rt.call('toast', {'text': 'x' * 121}),
        fails('limited to 120 characters'),
      );
      expect(asks, isEmpty);
    },
  );

  test(
    'toast rejects coercible and wrong primitive values before dispatch',
    () async {
      final (:rt, :asks) = await make();
      final cases = {
        'toJSONObject': 'text must be a string',
        'boxedString': 'text must be a string',
        'object': 'text must be a string',
        'array': 'text must be a string',
        'number': 'text must be a string',
        'boolean': 'text must be a string',
        'function': 'text must be a string',
        'symbol': 'text must be a string',
        'null': 'text is required',
        'undefined': 'text is required',
      };
      for (final e in cases.entries) {
        await expectLater(
          rt.call('toastBad', {'kind': e.key}),
          fails(e.value),
          reason: e.key,
        );
        expect(asks, isEmpty, reason: e.key);
      }

      expect(await rt.call('toast', {'text': 'still valid'}), 'ok');
      expect(asks, [
        {'op': 'ui.toast', 'text': 'still valid'},
      ]);
    },
  );

  test(
    'dialog returns the host boolean and forwards validated options',
    () async {
      final (:rt, :asks) = await make();
      expect(
        await rt.call('dialog', {
          'options': {
            'title': 'Delete?',
            'message': 'This cannot be undone',
            'confirmText': 'Delete',
            'cancelText': 'Keep',
            'danger': true,
          },
        }),
        true,
      );
      expect(asks.single, {
        'op': 'ui.dialog',
        'title': 'Delete?',
        'message': 'This cannot be undone',
        'confirmText': 'Delete',
        'cancelText': 'Keep',
        'danger': true,
      });
    },
  );

  test('dialog false reaches the plugin as false', () async {
    final res = await make(onAsk: (op, args) async => false);
    expect(
      await res.rt.call('dialog', {
        'options': {'title': 'Continue?'},
      }),
      false,
    );
  });

  test('dialog validation rejects bad shapes and over-limit input', () async {
    final (:rt, :asks) = await make();
    Future<void> bad(Object? options, String text) async {
      await expectLater(rt.call('dialog', {'options': options}), fails(text));
    }

    await bad(null, 'options must be an object');
    await bad([], 'options must be an object');
    await bad({}, 'title is required');
    await bad({'title': ''}, 'title is required');
    await bad({'title': 1}, 'title must be a string');
    await bad({'title': 'x' * 81}, 'limited to 80 characters');
    await bad({'title': 'T', 'message': null}, 'message must be a string');
    await bad({
      'title': 'T',
      'message': 'x' * 1001,
    }, 'limited to 1000 characters');
    await bad({
      'title': 'T',
      'confirmText': 'x' * 25,
    }, 'limited to 24 characters');
    await bad({'title': 'T', 'cancelText': 2}, 'cancelText must be a string');
    await bad({'title': 'T', 'danger': 1}, 'danger must be a boolean');
    await bad({'title': 'T', 'danger': null}, 'danger must be a boolean');
    expect(asks, isEmpty);
  });

  test('non-JSON optional dialog values reject before serialization', () async {
    final (:rt, :asks) = await make();
    Future<void> bad(String kind, String text) async {
      await expectLater(
        rt.call('dialogWithBadOptional', {'kind': kind}),
        fails(text),
      );
    }

    await bad('messageFunction', 'message must be a string');
    await bad('confirmSymbol', 'confirmText must be a string');
    await bad('cancelObject', 'cancelText must be a string');
    await bad('dangerFunction', 'danger must be a boolean');
    expect(asks, isEmpty);
  });

  test('marking the runtime as closing rejects new dialogs locally', () async {
    final (:rt, :asks) = await make();
    rt.closeUi();
    await expectLater(
      rt.call('dialog', {
        'options': {'title': 'Continue?'},
      }),
      fails('plugin is closing'),
    );
    expect(asks, isEmpty);
  });

  test('dialog queue overflow from the host rejects the promise', () async {
    final res = await make(
      onAsk: (op, args) async =>
          throw StateError('ui.dialog: too many queued dialogs (at most 5)'),
    );
    await expectLater(
      res.rt.call('dialog', {
        'options': {'title': 'Continue?'},
      }),
      fails('too many queued dialogs'),
    );
  });
}
