import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/plugin/plugin_source.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui/misc.dart';

void _cleanSupport() {
  final support = Directory(AppState.supportDir());
  if (!support.existsSync()) return;
  for (final e in support.listSync(followLinks: false)) {
    e.deleteSync(recursive: true);
  }
}

void _writeUiPlugin() {
  final dir = Directory(p.join(AppState.pluginsDir(), 'uiplug'))
    ..createSync(recursive: true);
  File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
    jsonEncode({'id': 'uiplug', 'name': 'UI Plug', 'main': 'index.js'}),
  );
  File(p.join(dir.path, 'index.js')).writeAsStringSync(r'''
export async function toast() {
  host.ui.toast("hello");
  return null;
}
export async function ask() {
  return await host.ui.dialog({ title: "Continue?", message: "Pick one" });
}
export async function askFollowup() {
  await host.ui.dialog({ title: "First?" });
  try {
    return await host.ui.dialog({ title: "Follow-up?" });
  } catch (e) {
    return "rejected:" + e.message;
  }
}
export async function askCatch() {
  try {
    return await host.ui.dialog({ title: "Race?" });
  } catch (e) {
    return "rejected:" + e.message;
  }
}
''');
}

void _writeStartupFailingPlugin() {
  final dir = Directory(p.join(AppState.pluginsDir(), 'uistartfail'))
    ..createSync(recursive: true);
  File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
    jsonEncode({
      'id': 'uistartfail',
      'name': 'UI Start Fail',
      'main': 'index.js',
    }),
  );
  File(p.join(dir.path, 'index.js')).writeAsStringSync(r'''
host.ui.dialog({ title: "Startup dialog" }).catch(() => {});
throw new Error("startup failure");
''');
}

String _writeSameIdPlugin(String directory) {
  final dir = Directory(p.join(AppState.pluginsDir(), directory))
    ..createSync(recursive: true);
  File(p.join(dir.path, 'plugin.json')).writeAsStringSync(
    jsonEncode({
      'id': 'same.generation',
      'name': 'Same Generation',
      'main': 'index.js',
    }),
  );
  File(p.join(dir.path, 'index.js')).writeAsStringSync(r'''
export async function ask() {
  return await host.ui.dialog({ title: "Generation?" });
}
''');
  return dir.path;
}

/// Waits for a plugin host message to land. The plugin runtime delivers
/// messages asynchronously, so a single event-queue pump is not enough under
/// loaded CI schedulers; poll until [test] holds or the deadline passes.
Future<void> _pumpUntil(
  bool Function() test, {
  Duration timeout = const Duration(seconds: 10),
}) async {
  final deadline = DateTime.now().add(timeout);
  while (!test() && DateTime.now().isBefore(deadline)) {
    await pumpEventQueue();
    await Future<void>.delayed(const Duration(milliseconds: 10));
  }
  expect(test(), isTrue, reason: 'condition not met within $timeout');
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(_cleanSupport);
  tearDown(_cleanSupport);

  test(
    'toast is attributed without a permission and dialog completes',
    () async {
      _writeUiPlugin();
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final plugin = app.plugins.singleWhere((s) => s.id == 'uiplug');

      await plugin.invoke('toast');
      expect(toast.value, 'UI Plug · hello');

      final answer = plugin.invoke('ask');
      await _pumpUntil(() => app.pluginUi.active != null);
      final active = app.pluginUi.active;
      expect(active, isNotNull);
      expect(active!.pluginName, 'UI Plug');
      expect(active.title, 'Continue?');
      app.pluginUi.complete(active, true);
      expect(await answer, true);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );

  test('closing a plugin settles its active dialog as false', () async {
    _writeUiPlugin();
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    final plugin = app.plugins.singleWhere((s) => s.id == 'uiplug');

    final answer = plugin.invoke('ask');
    await _pumpUntil(() => app.pluginUi.active != null);
    expect(app.pluginUi.active, isNotNull);
    await plugin.close();
    expect(await answer, false);
    expect(app.pluginUi.active, isNull);
  }, timeout: const Timeout(Duration(seconds: 30)));

  test('closing a plugin settles queued dialogs as false too', () async {
    _writeUiPlugin();
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    final plugin = app.plugins.singleWhere((s) => s.id == 'uiplug');

    final first = plugin.invoke('ask');
    final second = plugin.invoke('ask');
    await _pumpUntil(
      () => app.pluginUi.active != null && app.pluginUi.queued.isNotEmpty,
    );
    expect(app.pluginUi.active, isNotNull);
    expect(app.pluginUi.queued, hasLength(1));

    await plugin.close();
    expect(await first, false);
    expect(await second, false);
    expect(app.pluginUi.active, isNull);
    expect(app.pluginUi.queued, isEmpty);
  }, timeout: const Timeout(Duration(seconds: 30)));

  test('shutdown promise continuations cannot recreate dialog UI', () async {
    _writeUiPlugin();
    final app = AppState();
    addTearDown(app.dispose);
    await app.loadPlugins();
    final plugin = app.plugins.singleWhere((s) => s.id == 'uiplug');

    final answer = plugin.invoke('askFollowup');
    await _pumpUntil(() => app.pluginUi.active != null);
    await plugin.close();

    expect(await answer, 'rejected:ui.dialog: plugin is closing');
    expect(app.pluginUi.active, isNull);
    expect(app.pluginUi.queued, isEmpty);
  }, timeout: const Timeout(Duration(seconds: 30)));

  test(
    'an in-flight dialog racing close is rejected and leaves no UI',
    () async {
      _writeUiPlugin();
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final plugin = app.plugins.singleWhere((s) => s.id == 'uiplug');

      final answer = plugin.invoke('askCatch');
      final closing = plugin.close();

      expect(await answer, 'rejected:ui.dialog: plugin is closing');
      await closing;
      expect(app.pluginUi.active, isNull);
      expect(app.pluginUi.queued, isEmpty);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );

  test(
    'closing one same-id generation does not cancel the replacement instance',
    () async {
      final app = AppState();
      addTearDown(app.dispose);
      await app.loadPlugins();
      final firstDir = _writeSameIdPlugin('generation-one');
      final secondDir = _writeSameIdPlugin('generation-two');
      final dataRoot = p.join(AppState.supportDir(), 'plugin-data');
      final first = await PluginSource.start(firstDir, dataRoot: dataRoot);
      final second = await PluginSource.start(secondDir, dataRoot: dataRoot);
      addTearDown(() async {
        await first.close();
        await second.close();
      });

      final firstAnswer = first.invoke('ask');
      await _pumpUntil(() => app.pluginUi.active != null);
      final secondAnswer = second.invoke('ask');
      await _pumpUntil(() => app.pluginUi.queued.isNotEmpty);

      await first.close();
      expect(await firstAnswer, false);
      expect(app.pluginUi.active, isNotNull);
      expect(app.pluginUi.active!.owner, same(second));

      await second.close();
      expect(await secondAnswer, false);
      expect(app.pluginUi.active, isNull);
      expect(app.pluginUi.queued, isEmpty);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );

  test(
    'startup-created dialog UI is cleaned when module loading fails',
    () async {
      _writeStartupFailingPlugin();
      final app = AppState();
      addTearDown(app.dispose);
      var sawStartupDialog = false;
      app.pluginUi.addListener(() {
        sawStartupDialog |= app.pluginUi.active != null;
      });
      await app.loadPlugins();
      await _pumpUntil(() => app.pluginErrors.isNotEmpty);

      expect(sawStartupDialog, isTrue, reason: '${app.pluginErrors}');
      expect(app.pluginUi.active, isNull);
      expect(app.pluginUi.queued, isEmpty);
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );
}
