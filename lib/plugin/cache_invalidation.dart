import 'dart:async';

class PluginCachePathException implements Exception {
  const PluginCachePathException(this.message);
  final String message;
  @override
  String toString() => message;
}

const pluginCacheRoots = {
  'home',
  'browse',
  'profile',
  'hotSearches',
  'library',
  'album',
  'artist',
  'playlist',
  'lyrics',
  'similar',
  'stream',
};

String? pluginCacheLogicalPath(String key) {
  final first = key.indexOf('/');
  if (first < 0 || first == key.length - 1) return null;
  final rest = key.substring(first + 1);
  if (rest.startsWith('library/')) return rest;
  final second = rest.indexOf('/');
  if (second < 0 || second == rest.length - 1) return null;
  return rest.substring(second + 1);
}

bool pluginCacheApiMatches(String source, String? path, String key) {
  if (!key.startsWith('$source@')) return false;
  if (path == null) return true;
  if (path == 'stream' || path.startsWith('stream/')) return false;
  final logical = pluginCacheLogicalPath(key);
  return logical == path || (logical != null && logical.startsWith('$path/'));
}

bool pluginCacheAudioMatches(String source, String? path, String key) {
  if (!key.startsWith('$source@')) return false;
  if (path == null || path == 'stream') return true;
  if (!path.startsWith('stream/')) return false;
  final first = key.indexOf('/');
  if (first < 0) return false;
  return key.substring(first + 1) == path.substring('stream/'.length);
}

String _validatePluginCachePath(String path) {
  if (path.isEmpty ||
      path.length > 512 ||
      path.startsWith('/') ||
      path.endsWith('/') ||
      path.contains('//') ||
      path.contains('\\') ||
      path.split('/').any((s) => s == '.' || s == '..')) {
    throw PluginCachePathException(
      'cache.invalidate: invalid cache path "$path"',
    );
  }
  final root = path.split('/').first;
  if (!pluginCacheRoots.contains(root)) {
    throw PluginCachePathException(
      'cache.invalidate: unsupported cache root "$root"',
    );
  }
  final tail = path.substring(root.length);
  final exactOnly = const {'home', 'profile', 'hotSearches'};
  if (exactOnly.contains(root) && tail.isNotEmpty) {
    throw PluginCachePathException(
      'cache.invalidate: "$root" does not have subpaths',
    );
  }
  if (root == 'library' &&
      tail.isNotEmpty &&
      !const {'/tracks', '/albums', '/artists', '/playlists'}.contains(tail)) {
    throw PluginCachePathException(
      'cache.invalidate: unsupported library cache path "$path"',
    );
  }
  return path;
}

/// Normalizes the host payload: null means all of the plugin's caches; a list means those logical paths.
List<String>? normalizePluginCachePaths(Object? raw) {
  if (raw == null) return null;
  if (raw is! List) {
    throw const PluginCachePathException(
      'cache.invalidate: expected no argument, a string, or an array of strings',
    );
  }
  if (raw.length > 32) {
    throw const PluginCachePathException(
      'cache.invalidate: at most 32 paths per call',
    );
  }
  return [
    for (final x in raw)
      if (x is String)
        _validatePluginCachePath(x)
      else
        throw const PluginCachePathException(
          'cache.invalidate: paths must be strings',
        ),
  ];
}

class PluginCacheInvalidationQueue {
  PluginCacheInvalidationQueue(
    this.apply, {
    this.coalesce = const Duration(milliseconds: 100),
    this.minInterval = const Duration(seconds: 1),
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;

  final void Function(String source, Set<String>? paths) apply;
  final Duration coalesce, minInterval;
  final DateTime Function() _now;
  final _states = <String, _PluginCacheInvalidationState>{};

  static const maxPendingPaths = 64;

  void request(String source, Set<String>? paths) {
    if (paths != null && paths.isEmpty) return;
    final st = _states.putIfAbsent(source, _PluginCacheInvalidationState.new);
    if (!st.all) {
      if (paths == null || st.paths.length + paths.length > maxPendingPaths) {
        st.all = true;
        st.paths.clear();
      } else {
        st.paths.addAll(paths);
      }
    }
    st.timer ??= Timer(coalesce, () => _flushWhenDue(source));
  }

  void _flushWhenDue(String source) {
    final st = _states[source];
    if (st == null) return;
    st.timer = null;
    final wait = st.lastRun.add(minInterval).difference(_now());
    if (wait > Duration.zero) {
      st.timer = Timer(wait, () => _flushWhenDue(source));
      return;
    }
    final all = st.all;
    final paths = Set<String>.of(st.paths);
    st.all = false;
    st.paths.clear();
    if (!all && paths.isEmpty) return;
    st.lastRun = _now();
    apply(source, all ? null : paths);
  }

  void dispose() {
    for (final st in _states.values) {
      st.timer?.cancel();
    }
    _states.clear();
  }
}

class _PluginCacheInvalidationState {
  bool all = false;
  final Set<String> paths = {};
  DateTime lastRun = DateTime.fromMillisecondsSinceEpoch(0);
  Timer? timer;
}
