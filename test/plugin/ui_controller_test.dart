import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/plugin/ui_controller.dart';

PluginDialogRequest activeOf(PluginUiController ui) => ui.active!;

final _owners = <String, Object>{};
Object ownerOf(String plugin) => _owners.putIfAbsent(plugin, () => Object());

Future<bool> dialog(
  PluginUiController ui,
  String plugin, {
  String title = 'Question',
  Object? owner,
}) => ui.dialog(
  owner: owner ?? ownerOf(plugin),
  pluginId: plugin,
  pluginName: 'Name $plugin',
  title: title,
  confirmText: '',
  cancelText: '',
  danger: false,
);

void main() {
  late PluginUiController ui;

  setUp(() => ui = PluginUiController());
  tearDown(() => ui.dispose());

  test('dialogs are serialized globally and complete exactly once', () async {
    final first = dialog(ui, 'a');
    final second = dialog(ui, 'b');
    final third = dialog(ui, 'a');
    expect(ui.active?.pluginId, 'a');
    expect(ui.queued.map((r) => r.pluginId), ['b', 'a']);

    ui.completeActive(true);
    expect(await first, true);
    expect(ui.active?.pluginId, 'b');

    ui.completeActive(false);
    expect(await second, false);
    expect(ui.active?.pluginId, 'a');

    final active = activeOf(ui);
    ui.complete(active, false);
    expect(await third, false);
    // A stale completion for the same request cannot settle it again or consume another dialog.
    ui.complete(active, true);
    expect(ui.active, isNull);
  });

  test('per-plugin and global queue limits reject without queuing', () async {
    dialog(ui, 'a').ignore();
    dialog(ui, 'a').ignore();
    dialog(ui, 'a').ignore();
    expect(
      () => dialog(ui, 'a'),
      throwsA(
        isA<StateError>().having(
          (e) => e.message,
          'message',
          contains('too many queued dialogs for this plugin'),
        ),
      ),
    );
    expect(ui.queued, hasLength(2));

    dialog(ui, 'b').ignore();
    dialog(ui, 'c').ignore();
    dialog(ui, 'd').ignore();
    expect(ui.queued, hasLength(5));
    expect(
      () => dialog(ui, 'e'),
      throwsA(
        isA<StateError>().having(
          (e) => e.message,
          'message',
          contains('too many queued dialogs'),
        ),
      ),
    );
  });

  test('closing a plugin cancels its active and queued dialogs only', () async {
    final activeA = dialog(ui, 'a');
    final queuedB = dialog(ui, 'b');
    final queuedA = dialog(ui, 'a');

    ui.closePlugin(ownerOf('a'));
    expect(await activeA, false);
    expect(await queuedA, false);
    expect(ui.active?.pluginId, 'b');
    expect(ui.queued, isEmpty);

    ui.completeActive(true);
    expect(await queuedB, true);
  });

  test(
    'cleanup is instance-specific even when generations share a plugin id',
    () async {
      final oldOwner = Object();
      final newOwner = Object();
      final oldDialog = dialog(ui, 'same', owner: oldOwner);
      final newDialog = dialog(ui, 'same', owner: newOwner);

      ui.closePlugin(oldOwner);
      expect(await oldDialog, false);
      expect(ui.active?.owner, same(newOwner));

      ui.completeActive(true);
      expect(await newDialog, true);
    },
  );

  test('closeAll settles every pending request false', () async {
    final one = dialog(ui, 'a');
    final two = dialog(ui, 'b');
    ui.closeAll();
    expect(await one, false);
    expect(await two, false);
    expect(ui.active, isNull);
    expect(ui.queued, isEmpty);
  });
}
