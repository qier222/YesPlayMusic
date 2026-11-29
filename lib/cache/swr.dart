// SWR cache: serve what's cached (even stale), refetch in the background when stale, swap in the new data.
//
// Stores the raw JSON from plugins: plugins return JSON and every model has fromJson, so no model
// needs a toJson. Decoded models are kept in memory; the same data is decoded only once.
//
// One file per key on disk: <dir>/<namespace>/<hash of key>.json, containing
// {v, key, at, data}. The namespace is the part of the key before the first / ("source@account"),
// so switching accounts switches directories and the old account's cache stays. Writes go to a temp file then rename;
// when the total size exceeds the cap the least recently used are deleted (reads touch the file time).

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:isolate';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart';
import 'package:path/path.dart' as p;

/// Freshness for one kind of data.
class CachePolicy {
  const CachePolicy({
    required this.fresh,
    required this.maxAge,
    this.persist = true,
  });

  /// Used as-is within this long after fetching, no refetch.
  final Duration fresh;

  /// Older than this counts as missing (not shown, wait for new data).
  final Duration maxAge;

  /// Whether to store on disk.
  final bool persist;
}

const _largeJsonBytes = 64 << 10;

int _estimateJsonSize(Object? data) {
  if (data is String) return data.length;
  if (data is List) return data.length * 160;
  if (data is Map) {
    var size = data.length * 80;
    var count = 0;
    for (final value in data.values) {
      if (++count > 64) break;
      if (value is String) {
        size += value.length;
      } else if (value is List) {
        size += value.length * 160;
      } else if (value is Map) {
        size += value.length * 80;
      }
    }
    return size;
  }
  return 64;
}

Future<Object?> _decodeJson(String text) {
  if (text.length < _largeJsonBytes) {
    return Future.sync(() => jsonDecode(text));
  }
  return Isolate.run(() => jsonDecode(text));
}

/// One entry in the cache.
class CacheEntry {
  CacheEntry(this.data, this.at, {int? sizeHint})
    : sizeHint = sizeHint ?? _estimateJsonSize(data);

  /// Raw JSON returned by the plugin.
  final Object? data;

  /// When it was fetched.
  final DateTime at;

  /// Approximate serialized size, used to decide whether decoding is worth moving off the UI isolate.
  final int sizeHint;

  Object? _value;
  Object? _decoder;
  Future<Object?>? _decoding;
  Object? _decodingDecoder;
  int _decodeGeneration = 0;

  /// Decodes into a model with [decode]; each decode runs only once.
  T value<T>(T Function(Object? raw) decode) {
    if (!identical(_decoder, decode)) {
      _decodeGeneration++;
      _decoding = null;
      _decodingDecoder = null;
      _value = decode(data);
      _decoder = decode;
    }
    return _value as T;
  }

  /// Like [value], but large object graphs are decoded in a worker isolate.
  Future<T> valueAsync<T>(T Function(Object? raw) decode) {
    if (identical(_decoder, decode)) return Future.value(_value as T);
    final pending = _decoding;
    if (pending != null && identical(_decodingDecoder, decode)) {
      return pending.then((value) => value as T);
    }
    final generation = ++_decodeGeneration;
    Future<T> run() {
      if (sizeHint < _largeJsonBytes) {
        return Future.microtask(() => decode(data));
      }
      final raw = data;
      return Isolate.run(() => decode(raw)).catchError((Object e) {
        if (e is ArgumentError || e is RemoteError) return decode(data);
        throw e;
      });
    }

    final decoded = run();
    _decoding = decoded;
    _decodingDecoder = decode;
    decoded
        .then((value) {
          if (generation == _decodeGeneration) {
            _value = value;
            _decoder = decode;
          }
        }, onError: (_) {})
        .whenComplete(() {
          if (identical(_decoding, decoded)) {
            _decoding = null;
            _decodingDecoder = null;
          }
        });
    return decoded;
  }
}

class _Hydration {
  _Hydration(this.dirEpoch);

  final int dirEpoch;
  late final Future<void> future;
  Object? Function(Object? raw)? decode;
  bool active = true;
  bool revalidateQueued = false;
}

class _Invalidation {
  _Invalidation(this.test);

  final bool Function(String key) test;
}

class SwrStore {
  SwrStore({
    required this.dir,
    this.maxBytes = 200 << 20,
    this.version = 1,
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;

  String dir;
  int maxBytes;

  /// Changes the cache directory and resets the cached size tally.
  void setDir(String newDir) {
    if (dir == newDir) return;
    _dirEpoch++;
    _retireHydrations();
    _diskMisses.clear();
    dir = newDir;
    _bytes = null;
  }

  /// Cache format version: bump when the on-disk format changes; old files become invalid.
  final int version;
  final DateTime Function() _now;

  final Map<String, CacheEntry> _mem = {};
  final Map<String, Future<Object?>> _inflight = {};
  final Map<String, _Hydration> _hydrating = {};
  final Set<String> _diskMisses = {};
  final List<_Invalidation> _invalidations = [];
  int _dirEpoch = 0;
  int _clearing = 0;

  void _retireHydrations([bool Function(String key)? test]) {
    for (final entry in _hydrating.entries.toList()) {
      if (test != null && !test(entry.key)) continue;
      entry.value.active = false;
      _hydrating.remove(entry.key);
    }
  }

  /// A key changed (fetched, modified or deleted).
  final _changes = StreamController<String>.broadcast(sync: true);
  Stream<String> get changes => _changes.stream;

  /// Keys whose background refetch failed: when to retry next and how many times in a row it failed.
  final Map<String, (DateTime, int)> _backoff = {};

  // ── Read ──

  CacheEntry? _memoryHit(String key, CachePolicy policy) {
    final e = _mem[key];
    if (e == null || _now().difference(e.at) > policy.maxAge) return null;
    return e;
  }

  /// What's in memory now; a persistent disk miss is hydrated in the background and reported through [changes].
  CacheEntry? peek(
    String key,
    CachePolicy policy, {
    Object? Function(Object? raw)? decode,
  }) {
    final e = _memoryHit(key, policy);
    if (e != null) return e;
    if (!_mem.containsKey(key) && policy.persist) {
      _hydrate(key, policy, decode: decode);
    }
    return null;
  }

  /// Reads memory first, then waits for a persistent disk entry if there is one.
  Future<CacheEntry?> read(
    String key,
    CachePolicy policy, {
    Object? Function(Object? raw)? decode,
  }) async {
    final e = _memoryHit(key, policy);
    if (e != null || !policy.persist || _mem.containsKey(key)) return e;
    final hydration = _hydrate(key, policy, decode: decode);
    if (hydration == null) return null;
    await hydration.future;
    return _memoryHit(key, policy);
  }

  bool _invalidationActiveFor(String key) =>
      _clearing > 0 || _invalidations.any((x) => x.test(key));

  _Hydration? _hydrate(
    String key,
    CachePolicy policy, {
    Object? Function(Object? raw)? decode,
  }) {
    if (!policy.persist || _mem.containsKey(key) || _diskMisses.contains(key)) {
      return null;
    }
    final going = _hydrating[key];
    if (going != null) {
      going.decode ??= decode;
      return going;
    }
    if (_invalidationActiveFor(key)) return null;

    final h = _Hydration(_dirEpoch)..decode = decode;
    bool current() =>
        h.active && h.dirEpoch == _dirEpoch && identical(_hydrating[key], h);
    _hydrating[key] = h;
    h.future =
        () async {
          final e = await _readDiskAsync(key);
          if (!current()) return;
          if (e == null || _now().difference(e.at) > policy.maxAge) {
            _diskMisses.add(key);
            return;
          }
          if (_mem.containsKey(key)) return;
          final prepare = h.decode;
          if (prepare != null) {
            try {
              await e.valueAsync(prepare);
            } catch (_) {}
          }
          if (!current() || _mem.containsKey(key)) return;
          _diskMisses.remove(key);
          _mem[key] = e;
          _changes.add(key);
        }().whenComplete(() {
          if (identical(_hydrating[key], h)) _hydrating.remove(key);
        });
    return h;
  }

  /// [key] is not fresh (missing, or past fresh).
  bool isStale(
    String key,
    CachePolicy policy, {
    Object? Function(Object? raw)? decode,
  }) {
    final e = peek(key, policy, decode: decode);
    return e == null || _now().difference(e.at) >= policy.fresh;
  }

  // ── Fetch ──

  /// Fetches new data: if the same key is already being fetched, waits for that one. Stores the result (and writes to disk if needed).
  Future<Object?> fetch(
    String key,
    CachePolicy policy,
    Future<Object?> Function() load,
  ) {
    final going = _inflight[key];
    if (going != null) return going;
    late final Future<Object?> f;
    // Still the request registered for this key: if it was invalidated / cleared meanwhile, discard the result
    bool current() => identical(_inflight[key], f);
    f = () async {
      await null; // register first, then start
      try {
        final data = await load();
        if (current()) {
          _backoff.remove(key);
          _put(key, data, policy);
        }
        return data;
      } catch (_) {
        if (current()) {
          final n = (_backoff[key]?.$2 ?? 0) + 1;
          final wait = Duration(seconds: 5 << (n - 1).clamp(0, 6));
          _backoff[key] = (
            _now().add(wait > _maxBackoff ? _maxBackoff : wait),
            n,
          );
        }
        rethrow;
      } finally {
        if (current()) _inflight.remove(key);
      }
    }();
    _inflight[key] = f;
    return f;
  }

  static const _maxBackoff = Duration(minutes: 5);

  void _prepareDecodedWhen(
    String key,
    Future<Object?> fetched,
    Object? Function(Object? raw)? decode,
  ) {
    if (decode == null) return;
    unawaited(() async {
      try {
        final raw = await fetched;
        final e = _mem[key];
        if (e != null && identical(e.data, raw)) await e.valueAsync(decode);
      } catch (_) {}
    }());
  }

  void _revalidateAfterHydration(
    _Hydration h,
    String key,
    CachePolicy policy,
    Future<Object?> Function() load,
    Object? Function(Object? raw)? decode,
  ) {
    if (h.revalidateQueued) return;
    h.revalidateQueued = true;
    h.future.then((_) {
      if (!h.active || h.dirEpoch != _dirEpoch) return;
      revalidate(key, policy, load, decode: decode);
    }).ignore();
  }

  /// Refetches in the background when stale (doesn't throw: the old data still works). Returns whether data is loading or a request was sent.
  /// Keys that just failed wait before retrying, with growing intervals up to 5 minutes.
  bool revalidate(
    String key,
    CachePolicy policy,
    Future<Object?> Function() load, {
    Object? Function(Object? raw)? decode,
  }) {
    final going = _inflight[key];
    if (going != null) {
      _prepareDecodedWhen(key, going, decode);
      return true;
    }
    final stale = isStale(key, policy, decode: decode);
    final hydrating = _hydrating[key];
    if (hydrating != null) {
      hydrating.decode ??= decode;
      _revalidateAfterHydration(hydrating, key, policy, load, decode);
      return true;
    }
    if (!stale) return false;
    final b = _backoff[key];
    if (b != null && _now().isBefore(b.$1)) return false;
    final fetched = fetch(key, policy, load);
    fetched.ignore();
    _prepareDecodedWhen(key, fetched, decode);
    return true;
  }

  // ── Write ──

  void _put(String key, Object? data, CachePolicy policy) {
    _diskMisses.remove(key);
    _mem[key] = CacheEntry(data, _now());
    if (policy.persist) _writeDisk(key, _mem[key]!);
    _changes.add(key);
  }

  /// Stores data directly (data assembled by the caller, e.g. a whole list after fetching all pages).
  void put(String key, CachePolicy policy, Object? data) {
    _inflight.remove(key);
    _backoff.remove(key);
    _put(key, data, policy);
  }

  /// Stops registering the fetch in progress for [key]. The request still finishes
  /// for its caller, but its result is discarded instead of overwriting newer
  /// optimistic cached content.
  void discardInflight(String key) {
    _inflight.remove(key);
  }

  /// Changes cached content directly (optimistic update). [update] gets the old raw JSON and returns the new one;
  /// writes no entry when it is missing, but still detaches a pre-mutation fetch so it can't commit stale content later.
  /// The time stays: it will still be refetched when due. Returns the previous value, to put back with [restore] on error.
  Object? mutate(
    String key,
    CachePolicy policy,
    Object? Function(Object? raw) update,
  ) {
    discardInflight(key);
    final old = peek(key, policy);
    if (old == null) return null;
    final e = CacheEntry(update(old.data), old.at);
    _diskMisses.remove(key);
    _mem[key] = e;
    if (policy.persist) _writeDisk(key, e);
    _changes.add(key);
    return old.data;
  }

  /// Puts back the content from before [mutate].
  void restore(String key, CachePolicy policy, Object? raw) =>
      mutate(key, policy, (_) => raw);

  _Invalidation _beginInvalidation(bool Function(String key) test) {
    final invalidation = _Invalidation(test);
    _invalidations.add(invalidation);
    _retireHydrations(test);
    _diskMisses.removeWhere(test);
    return invalidation;
  }

  void _endInvalidation(_Invalidation invalidation) {
    _invalidations.remove(invalidation);
  }

  /// Deletes all keys starting with [prefix] (memory and disk), and drops fetches in progress too.
  void invalidate(String prefix) {
    bool test(String key) => key.startsWith(prefix);
    final invalidation = _beginInvalidation(test);
    _inflight.removeWhere((k, _) => k.startsWith(prefix));
    _backoff.removeWhere((k, _) => k.startsWith(prefix));
    final gone = _mem.keys.where((k) => k.startsWith(prefix)).toList();
    for (final k in gone) {
      _mem.remove(k);
      _deleteDisk(k);
    }
    // On-disk entries never read into memory: delete the directory when removing a whole namespace; otherwise check each key
    unawaited(
      _deletePrefixOnDisk(prefix)
          .whenComplete(() => _endInvalidation(invalidation)),
    );
    for (final k in gone) {
      _changes.add(k);
    }
  }

  /// Deletes every key accepted by [test] (memory and disk), and drops matching fetches in progress too.
  void invalidateWhere(bool Function(String key) test) {
    final at = _now();
    final invalidation = _beginInvalidation(test);
    _inflight.removeWhere((k, _) => test(k));
    _backoff.removeWhere((k, _) => test(k));
    final gone = _mem.keys.where(test).toList();
    for (final k in gone) {
      _mem.remove(k);
      _deleteDisk(k);
    }
    unawaited(
      _deleteMatchingOnDisk(
        test,
        at,
      ).whenComplete(() => _endInvalidation(invalidation)),
    );
    for (final k in gone) {
      _changes.add(k);
    }
  }

  Future<void> _deleteMatchingOnDisk(
    bool Function(String key) test,
    DateTime at,
  ) async {
    try {
      await _settleWrites();
      final root = Directory(dir);
      if (await root.exists()) {
        await for (final f in root.list(recursive: true)) {
          if (f is! File || !f.path.endsWith('.json')) continue;
          try {
            final j = await _decodeJson(await f.readAsString());
            if (j is Map && test('${j['key']}')) await f.delete();
          } catch (_) {}
        }
      }
      // A read during the scan can load an entry back into memory before its file was
      // deleted. Anything older than the invalidation is the stale copy: fresh data
      // is only written after it (in-flight writes were dropped above).
      final resurrected = _mem.keys
          .where((k) => test(k) && _mem[k]!.at.isBefore(at))
          .toList();
      for (final k in resurrected) {
        _mem.remove(k);
        _changes.add(k);
      }
      _bytes = null;
    } catch (e) {
      debugPrint('swr invalidate: $e');
    }
  }

  /// Clears everything.
  Future<void> clear() async {
    _clearing++;
    _retireHydrations();
    _diskMisses.clear();
    final keys = _mem.keys.toList();
    try {
      _inflight.clear();
      _backoff.clear();
      _mem.clear();
      // Wait for queued disk writes to finish before deleting, or they'd bring the old data back.
      await _settleWrites();
      try {
        final d = Directory(dir);
        if (await d.exists()) await d.delete(recursive: true);
      } on FileSystemException catch (e) {
        debugPrint('swr clear: $e');
      }
      _bytes = 0;
    } finally {
      _clearing--;
    }
    for (final k in keys) {
      _changes.add(k);
    }
  }

  // ── Disk ──

  static String _ns(String key) {
    final i = key.indexOf('/');
    final ns = i < 0 ? '_' : key.substring(0, i);
    return ns.replaceAll(RegExp(r'[^\w@.\-]'), '_');
  }

  String _path(String key) => p.join(
    dir,
    _ns(key),
    '${sha1.convert(utf8.encode(key)).toString().substring(0, 24)}.json',
  );

  Future<CacheEntry?> _readDiskAsync(String key) async {
    final f = File(_path(key));
    try {
      if (!await f.exists()) return null;
      final text = await f.readAsString();
      final j = await _decodeJson(text);
      if (j is! Map || j['v'] != version || j['key'] != key) return null;
      f.setLastModified(_now()).ignore();
      return CacheEntry(
        j['data'],
        DateTime.fromMillisecondsSinceEpoch(j['at'] as int),
        sizeHint: text.length,
      );
    } catch (_) {
      return null;
    }
  }

  /// Writes in progress: a later write to the same file waits for the earlier one, so old data never overwrites new.
  final Map<String, Future<void>> _writing = {};
  int? _bytes;
  bool _trimming = false;

  void _writeDisk(String key, CacheEntry e) {
    final path = _path(key);
    final text = jsonEncode({
      'v': version,
      'key': key,
      'at': e.at.millisecondsSinceEpoch,
      'data': e.data,
    });
    final prev = _writing[path] ?? Future.value();
    final w = prev.then((_) async {
      try {
        final f = File(path);
        await f.parent.create(recursive: true);
        final old = await f.exists() ? await f.length() : 0;
        final tmp = File('$path.tmp');
        await tmp.writeAsString(text, flush: true);
        await tmp.rename(path);
        if (_bytes != null) _bytes = _bytes! - old + utf8.encode(text).length;
      } on FileSystemException catch (err) {
        debugPrint('swr write: $err');
      }
    });
    _writing[path] = w;
    w.whenComplete(() {
      if (identical(_writing[path], w)) _writing.remove(path);
      _trimSoon();
    });
  }

  /// Deletion queues behind writes in progress for this file, or the write would bring the old data back.
  void _deleteDisk(String key) {
    final path = _path(key);
    final prev = _writing[path] ?? Future.value();
    prev.then((_) => File(path).delete()).then((_) {}, onError: (_) {});
  }

  /// Waits for all queued disk writes to finish (errors count as finished).
  Future<void> _settleWrites() async {
    final pending = _writing.values.toList();
    if (pending.isEmpty) return;
    await Future.wait(pending.map((w) => w.catchError((Object _) {})));
  }

  /// [prefix] is "source@" (all accounts), "source@account/" (a whole namespace) or a finer
  /// prefix. The first two delete the directory; the last has to open files to check the key.
  Future<void> _deletePrefixOnDisk(String prefix) async {
    try {
      await _settleWrites();
      final root = Directory(dir);
      if (!await root.exists()) return;
      final slash = prefix.indexOf('/');
      if (slash < 0) {
        final head = _ns('$prefix/');
        await for (final d in root.list()) {
          if (d is Directory && p.basename(d.path).startsWith(head)) {
            await d.delete(recursive: true);
          }
        }
        return;
      }
      final d = Directory(p.join(dir, _ns(prefix)));
      if (!await d.exists()) return;
      if (slash == prefix.length - 1) {
        await d.delete(recursive: true);
        return;
      }
      await for (final f in d.list()) {
        if (f is! File || !f.path.endsWith('.json')) continue;
        try {
          final j = await _decodeJson(await f.readAsString());
          if (j is Map && '${j['key']}'.startsWith(prefix)) await f.delete();
        } catch (_) {}
      }
    } catch (e) {
      debugPrint('swr invalidate: $e');
    }
  }

  /// Bytes in use (scans the directory).
  Future<int> size() async {
    var n = 0;
    final d = Directory(dir);
    if (!await d.exists()) return 0;
    try {
      await for (final f in d.list(recursive: true)) {
        if (f is File) {
          try {
            n += await f.length();
          } on FileSystemException {
            // Just deleted
          }
        }
      }
    } on FileSystemException {
      // Directory removed while scanning
    }
    return _bytes = n;
  }

  Timer? _trimTimer;
  void _trimSoon() {
    _trimTimer?.cancel();
    _trimTimer = Timer(const Duration(seconds: 2), () => trim().ignore());
  }

  /// Over the cap, deletes the least recently used down to 90% of the cap.
  Future<void> trim() async {
    if (_trimming || maxBytes <= 0) return;
    _trimming = true;
    try {
      final total = _bytes ?? await size();
      if (total <= maxBytes) return;
      // The tally only grows (deleting files doesn't subtract), so when over the cap recheck against actual usage,
      // or caches still under the cap would be deleted too.
      final files = <(File, DateTime, int)>[];
      var n = 0;
      await for (final f in Directory(dir).list(recursive: true)) {
        if (f is File) {
          final st = await f.stat();
          files.add((f, st.modified, st.size));
          n += st.size;
        }
      }
      _bytes = n;
      if (n <= maxBytes) return;
      files.sort((a, b) => a.$2.compareTo(b.$2));
      for (final (f, _, sz) in files) {
        if (n <= maxBytes * 0.9) break;
        try {
          await f.delete();
          n -= sz;
        } on FileSystemException {
          // Being written, try next time
        }
      }
      _bytes = n;
    } catch (e) {
      debugPrint('swr trim: $e');
    } finally {
      _trimming = false;
    }
  }

  /// Lists cached disk files for cross-cache LRU eviction.
  Future<List<({DateTime modified, int bytes, Future<void> Function() delete})>>
  evictableEntries() async {
    final root = Directory(dir);
    if (!await root.exists()) return const [];
    final items =
        <({DateTime modified, int bytes, Future<void> Function() delete})>[];
    await for (final f in root.list(recursive: true)) {
      if (f is! File || f.path.endsWith('.tmp')) continue;
      try {
        final st = await f.stat();
        items.add((
          modified: st.modified,
          bytes: st.size,
          delete: () async {
            try {
              if (await f.exists()) await f.delete();
            } on FileSystemException {
              // Being written, try next time
            }
            _bytes = null;
          },
        ));
      } catch (_) {}
    }
    return items;
  }

  /// For tests: waits for all disk writes to finish.
  @visibleForTesting
  Future<void> flush() async {
    while (_writing.isNotEmpty) {
      await Future.wait(_writing.values.toList());
    }
  }

  /// For tests: waits for background disk hydration to finish.
  @visibleForTesting
  Future<void> flushHydration() async {
    while (_hydrating.isNotEmpty) {
      await Future.wait(_hydrating.values.map((h) => h.future));
    }
  }

  /// For tests: clears memory only, simulating a restart.
  @visibleForTesting
  void dropMemory() {
    _mem.clear();
    _diskMisses.clear();
    _retireHydrations();
  }

  void dispose() {
    _trimTimer?.cancel();
    _changes.close();
  }
}
