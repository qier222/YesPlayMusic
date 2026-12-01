import 'platform/io.dart';

import 'package:flutter/services.dart';

import 'shortcut_config.dart';
import 'state.dart';

/// Synchronizes global shortcuts with the platform runner over
/// `yesplaymusic/hotkeys` and dispatches triggered hotkeys to [AppState].
class GlobalShortcutService {
  GlobalShortcutService(this.app, {MethodChannel? channel, bool? supported})
    : _channel = channel ?? const MethodChannel('yesplaymusic/hotkeys'),
      _supported =
          supported ??
          (Platform.isMacOS || Platform.isWindows || Platform.isLinux);

  final AppState app;
  final MethodChannel _channel;
  final bool _supported;

  bool _attached = false;
  ShortcutConfig? _lastSynced;

  void attach() {
    if (_attached || !_supported) return;
    _attached = true;
    _channel.setMethodCallHandler(_onMethodCall);
    app.addListener(_syncIfChanged);
    _sync(force: true);
  }

  Future<void> detach() async {
    if (!_attached) return;
    _attached = false;
    app.removeListener(_syncIfChanged);
    _channel.setMethodCallHandler(null);
    _lastSynced = null;
    try {
      await _channel.invokeMethod<void>('unregisterAll');
    } catch (_) {
      // Ignore MissingPluginException in tests or unsupported platforms.
    }
  }

  void _syncIfChanged() => _sync();

  void _sync({bool force = false}) {
    final cfg = app.shortcuts;
    if (!force && _lastSynced != null && _lastSynced!.globalEquals(cfg)) {
      return;
    }
    _lastSynced = cfg;
    final bindings = <Map<String, Object?>>[];
    if (cfg.globalEnabled) {
      for (final action in ShortcutAction.values) {
        final b = cfg.globalBindings[action];
        if (b != null && b.hasModifier) {
          bindings.add(b.toNativeMap(action.id));
        }
      }
    }
    _channel
        .invokeMethod<List<Object?>>('register', {
          'enabled': cfg.globalEnabled,
          'bindings': bindings,
        })
        .catchError((_) => null);
  }

  Future<void> _onMethodCall(MethodCall call) async {
    if (call.method != 'trigger') return;
    if (!app.shortcuts.globalEnabled || app.editingShortcut) return;
    final id = call.arguments as String?;
    if (id == null) return;
    final action = ShortcutAction.byId(id);
    if (action == null) return;
    app.runShortcutAction(action);
  }
}
