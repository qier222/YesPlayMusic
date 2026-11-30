// Serialized confirmation dialogs requested by plugins through host.ui.dialog.
//
// The controller is isolate-independent UI state: plugin runtimes only send
// validated request data here, and the Shell renders at most one request at a
// time. Every request completes exactly once; disabling or reloading a plugin
// completes its active and queued requests as cancelled.

import 'dart:async';
import 'dart:collection';

import 'package:flutter/foundation.dart';

class PluginDialogRequest {
  PluginDialogRequest({
    required this.owner,
    required this.pluginId,
    required this.pluginName,
    required this.title,
    required this.message,
    required this.confirmText,
    required this.cancelText,
    required this.danger,
  });

  /// The exact plugin instance/generation that owns this request. Lifecycle
  /// cleanup must never use [pluginId] alone: an auto-restarted replacement can
  /// have the same manifest id while the old instance is still closing.
  final Object owner;
  final String pluginId, pluginName, title, confirmText, cancelText;
  final String? message;
  final bool danger;

  final _done = Completer<bool>();
  Future<bool> get future => _done.future;

  bool complete(bool value) {
    if (_done.isCompleted) return false;
    _done.complete(value);
    return true;
  }
}

class PluginUiController extends ChangeNotifier {
  static const maxQueuedPerPlugin = 2;
  static const maxQueuedGlobal = 5;

  PluginDialogRequest? active;
  final Queue<PluginDialogRequest> _queue = Queue();
  var _disposed = false;

  /// Queued requests, oldest first. Exposed for tests and diagnostics.
  List<PluginDialogRequest> get queued => List.unmodifiable(_queue);

  int queuedFor(String pluginId) =>
      _queue.where((r) => r.pluginId == pluginId).length;

  /// Enqueues a dialog. The returned future is true only for the confirm
  /// button/Enter; cancellation, dismissal and plugin shutdown are false.
  Future<bool> dialog({
    required Object owner,
    required String pluginId,
    required String pluginName,
    required String title,
    String? message,
    required String confirmText,
    required String cancelText,
    required bool danger,
  }) {
    if (_disposed) throw StateError('ui.dialog: the UI is closed');
    if (queuedFor(pluginId) >= maxQueuedPerPlugin) {
      throw StateError(
        'ui.dialog: too many queued dialogs for this plugin (at most $maxQueuedPerPlugin)',
      );
    }
    if (_queue.length >= maxQueuedGlobal) {
      throw StateError(
        'ui.dialog: too many queued dialogs (at most $maxQueuedGlobal)',
      );
    }
    final r = PluginDialogRequest(
      owner: owner,
      pluginId: pluginId,
      pluginName: pluginName,
      title: title,
      message: message,
      confirmText: confirmText,
      cancelText: cancelText,
      danger: danger,
    );
    if (active == null) {
      active = r;
    } else {
      _queue.add(r);
    }
    notifyListeners();
    return r.future;
  }

  void _promote() {
    if (active == null && _queue.isNotEmpty) {
      active = _queue.removeFirst();
    }
  }

  /// Settles [request] if it is still visible. Passing the request object
  /// prevents a double tap landing in the next frame from answering the next dialog.
  void complete(PluginDialogRequest request, bool value) {
    if (!identical(active, request)) return;
    active = null;
    request.complete(value);
    _promote();
    notifyListeners();
  }

  /// Settles the visible request. Anything else waiting is left in order.
  void completeActive(bool value) {
    final r = active;
    if (r == null) return;
    complete(r, value);
  }

  /// Cancels everything belonging to one exact plugin instance (disable,
  /// reload, uninstall or a crash). Queued requests are removed; the visible one disappears.
  void closePlugin(Object owner) {
    var changed = false;
    if (active != null && identical(active!.owner, owner)) {
      final r = active!;
      active = null;
      r.complete(false);
      changed = true;
    }
    final rest = <PluginDialogRequest>[];
    while (_queue.isNotEmpty) {
      final r = _queue.removeFirst();
      if (identical(r.owner, owner)) {
        r.complete(false);
        changed = true;
      } else {
        rest.add(r);
      }
    }
    _queue.addAll(rest);
    if (changed) {
      _promote();
      notifyListeners();
    }
  }

  void closeAll() {
    final r = active;
    active = null;
    r?.complete(false);
    while (_queue.isNotEmpty) {
      _queue.removeFirst().complete(false);
    }
    notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    closeAll();
    super.dispose();
  }
}
