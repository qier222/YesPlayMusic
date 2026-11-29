import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:isolate';

import 'music/models.dart' as m;

class PlayerStateSnapshot {
  const PlayerStateSnapshot({
    required this.tracks,
    required this.index,
    required this.position,
    required this.from,
    required this.name,
    required this.shuffle,
    required this.repeat,
    this.unshuffled,
  });

  final List<m.Track> tracks;
  final List<int>? unshuffled;
  final int index;
  final double position;
  final String from;
  final String name;
  final bool shuffle;
  final String repeat;
}

String encodePlayerStateSnapshot(PlayerStateSnapshot snapshot) => jsonEncode({
  'tracks': [for (final t in snapshot.tracks) t.toJson()],
  if (snapshot.unshuffled != null) 'unshuffled': snapshot.unshuffled,
  'index': snapshot.index,
  'position': snapshot.position,
  'from': snapshot.from,
  'name': snapshot.name,
  'shuffle': snapshot.shuffle,
  'repeat': snapshot.repeat,
});

typedef StateEncoder<T> = String Function(T);

class _StateWrite<T> {
  const _StateWrite(this.generation, this.snapshot);

  final int generation;
  final T snapshot;
}

class AsyncAtomicStateStore<T> {
  AsyncAtomicStateStore({
    required this.path,
    required this.encode,
    this.encodeInIsolate = true,
    this.beforeCommit,
    this.onError,
  }) : _storeId = ++_nextStoreId;

  final String path;
  final StateEncoder<T> encode;
  final bool encodeInIsolate;
  final Future<void> Function(int generation)? beforeCommit;
  final void Function(Object error)? onError;

  static int _nextStoreId = 0;
  final int _storeId;

  int _latestGeneration = 0;
  _StateWrite<T>? _pending;
  Future<void>? _writing;
  Completer<void>? _idle;
  String? _lastText;

  void schedule(T snapshot) {
    _pending = _StateWrite(++_latestGeneration, snapshot);
    _pump();
  }

  Future<void> flush(T snapshot) {
    schedule(snapshot);
    return waitForIdle();
  }

  Future<void> waitForIdle() {
    if (_writing == null && _pending == null) return Future.value();
    return (_idle ??= Completer<void>()).future;
  }

  void clear() {
    _latestGeneration++;
    _pending = null;
    _lastText = null;
    try {
      File(path).deleteSync();
    } on FileSystemException {
      // Wasn't there to begin with.
    }
    _completeIdleIfNeeded();
  }

  void writeNow(T snapshot) {
    final generation = ++_latestGeneration;
    _pending = null;
    final tmp = File(_tmpPath(generation));
    try {
      final text = encode(snapshot);
      if (text == _lastText) return;
      final f = File(path);
      f.parent.createSync(recursive: true);
      tmp.writeAsStringSync(text, flush: true);
      tmp.renameSync(path);
      _lastText = text;
    } catch (e) {
      _log(e);
      try {
        if (tmp.existsSync()) tmp.deleteSync();
      } catch (_) {}
    } finally {
      _completeIdleIfNeeded();
    }
  }

  void _pump() {
    if (_writing != null || _pending == null) return;
    final job = _pending!;
    _pending = null;
    final writing = _write(job);
    _writing = writing;
    writing.whenComplete(() {
      if (!identical(_writing, writing)) return;
      _writing = null;
      if (_pending != null) {
        _pump();
      } else {
        _completeIdleIfNeeded();
      }
    });
  }

  void _completeIdleIfNeeded() {
    if (_writing != null || _pending != null) return;
    final idle = _idle;
    _idle = null;
    idle?.complete();
  }

  Future<void> _write(_StateWrite<T> job) async {
    try {
      final snapshot = job.snapshot;
      final encoder = encode;
      final text = encodeInIsolate
          ? await _encodeInIsolate(encoder, snapshot)
          : encoder(snapshot);
      if (_superseded(job.generation) || text == _lastText) return;
      final f = File(path);
      await f.parent.create(recursive: true);
      final tmp = File(_tmpPath(job.generation));
      await tmp.writeAsString(text, flush: true);
      final gate = beforeCommit;
      if (gate != null) await gate(job.generation);
      if (_superseded(job.generation) || text == _lastText) {
        await _deleteTmp(tmp);
        return;
      }
      tmp.renameSync(path);
      _lastText = text;
    } catch (e) {
      _log(e);
    }
  }

  Future<String> _encodeInIsolate(StateEncoder<T> encoder, T snapshot) async {
    try {
      return await Isolate.run(() => encoder(snapshot));
    } on ArgumentError {
      return encoder(snapshot);
    } on RemoteError {
      return encoder(snapshot);
    }
  }

  bool _superseded(int generation) => generation != _latestGeneration;

  String _tmpPath(int generation) => '$path.$_storeId.$generation.tmp';

  Future<void> _deleteTmp(File tmp) async {
    try {
      await tmp.delete();
    } catch (_) {}
  }

  void _log(Object error) {
    try {
      onError?.call(error);
    } catch (_) {}
  }
}
