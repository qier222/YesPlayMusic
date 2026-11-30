// Turns a plugin into a music source: each plugin runs in its own isolate (the QuickJS runtime is only used
// in that isolate), and PluginSource on the main isolate translates Source methods into
// plugin calls and converts the resulting JSON into models.
//
// Plugin directory: <app support dir>/plugins/<id>/plugin.json
// Plugin data: <app support dir>/plugin-data/<id>/ (storage.json, settings.json)

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:isolate';

import 'package:path/path.dart' as p;

import '../l10n/l10n.dart';
import '../music/models.dart';
import '../net/proxy.dart';
import '../music/source.dart';
import '../version.dart';
import 'locale.dart';
import 'manifest.dart';
import 'qjs.dart' show HostError;
import 'runtime.dart';
import 'diagnostics.dart';

/// Startup arguments for the plugin isolate.
class _Boot {
  _Boot(
    this.port,
    this.dir,
    this.dataDir,
    this.manifest,
    this.settings,
    this.proxy,
    this.allowPrograms,
    this.language,
  );
  final SendPort port;
  final String dir, dataDir, manifest, language;
  final Map<String, String> settings;
  final Map<String, Object?>? proxy;
  final bool allowPrograms;
}

Future<void> _worker(_Boot b) async {
  final inbox = ReceivePort();
  b.port.send(inbox.sendPort);
  // Things the main isolate must do (showing a sign-in window etc.): send ask, wait for answer.
  final asks = <int, Completer<Object?>>{};
  var nextAsk = 0;
  Future<Object?> ask(String op, Map<String, Object?> args) {
    final id = ++nextAsk;
    final c = asks[id] = Completer<Object?>();
    b.port.send(['ask', id, op, args]);
    return c.future;
  }

  // Error messages in this isolate also follow the app language
  L = l10nForTag(b.language);
  final rt = PluginRuntime(
    language: b.language,
    manifest: PluginManifest.parse(b.manifest),
    dir: b.dir,
    dataDir: b.dataDir,
    settings: b.settings,
    proxy: HttpProxy.fromJson(b.proxy),
    allowPrograms: b.allowPrograms,
    onAsk: ask,
    onLog: (level, msg) => b.port.send(['log', level, msg]),
  )..onBroken = (why) => b.port.send(['broken', why]);
  try {
    b.port.send(['ready', await rt.load()]);
  } catch (e, st) {
    // Async host calls are posted with Timer.run, one event-loop turn after the
    // plugin asked for them. A module that fails during loading can have such a
    // call in flight (host.ui.dialog at the top level): let it reach the app
    // before the failure does, so the app can cancel that UI instead of the
    // message dying with this isolate.
    await Future<void>.delayed(Duration.zero);
    await Future<void>.delayed(Duration.zero);
    final detail = e is PluginError && e.stack.isNotEmpty ? e.stack : '$st';
    b.port.send(['failed', e is PluginError ? e.message : '$e', detail]);
    rt.dispose();
    inbox.close();
    return;
  }
  await for (final m in inbox) {
    final msg = m as List;
    switch (msg[0]) {
      case 'call':
        final id = msg[1] as int;
        rt
            .call(msg[2] as String, (msg[3] as Map?)?.cast())
            .then(
              (v) => b.port.send(['result', id, true, v]),
              onError: (Object e) => b.port.send([
                'result',
                id,
                false,
                e is PluginError
                    ? [e.code, e.message, e.stack]
                    : ['', '$e', ''],
              ]),
            );
      case 'setting':
        rt.setSetting(msg[1] as String, msg[2] as String);
      case 'language':
        rt.language = msg[1] as String;
        L = l10nForTag(rt.language);
      case 'answer':
        final c = asks.remove(msg[1]);
        if (c == null) break;
        if (msg[2] == true) {
          c.complete(msg[3]);
        } else {
          c.completeError(HostError(msg[3] as String));
        }
      case 'uiClosing':
        rt.closeUi();
        b.port.send(['uiClosingAck']);
      case 'uiFlush':
        // By the time this event is reached, earlier cancellation answers have
        // completed their host-call futures and Dart has run their microtasks.
        b.port.send(['uiFlushed']);
      case 'close':
        // Let host.ui.dialog cancellation answers settle their JS promise jobs
        // before QuickJS is torn down; the close message itself was already
        // ordered after those answers by PluginSource.close().
        await Future<void>.microtask(() {});
        rt.dispose();
        inbox.close();
        b.port.send(['closed']);
    }
  }
}

/// Things a plugin asks the app to do, set by the app. webSignIn returns `{cookie}`; when it can't, it throws,
/// and the message is passed to the plugin.
typedef PluginAsk = Future<Object?> Function(
  PluginSource plugin,
  String op,
  Map<String, Object?> args,
);

/// Called when a plugin instance starts closing. The source object is the
/// generation-specific ownership token for UI owned by that instance.
typedef PluginClosing = void Function(PluginSource source);

class PluginSource extends Source {
  PluginSource._(
    this.manifest,
    this.dir,
    this.dataDir,
    this._settings,
    this.allowPrograms,
  );

  /// Where the app handles plugin requests (on the main isolate). All requests fail when unset.
  static PluginAsk? onAsk;

  /// Application-owned cleanup for a closing instance. This is static so even a
  /// plugin which created UI during module loading can be cleaned up if startup fails.
  static PluginClosing? onClosing;

  /// App UI language (BCP-47) used by newly started plugins; when it changes, [setLanguage] notifies running ones.
  static String language = 'zh-CN';

  /// Tells the plugin the UI language changed (host.language() and host.t() follow).
  void setLanguage(String tag) {
    if (_closed != null || _dead) return;
    _to.send(['language', tag]);
  }

  /// Translates static text (e.g. plugin.json fields) with `locales/<language>.json` in the plugin directory.
  String tr(String text) => pluginTranslate(dir, language, text);

  /// The user allowed this plugin to run local programs.
  final bool allowPrograms;

  final PluginManifest manifest;
  final String dir, dataDir;
  final Map<String, String> _settings;

  /// Plugin console output.
  void Function(String level, String message)? onLog;

  /// Operation call diagnostics: the operation, timing and result only, never parameters or return values.
  void Function(PluginCallTrace trace)? onTrace;

  /// Why the plugin stopped mid-run (infinite loop, out of memory, process exit); null while running normally.
  String? stopped;

  /// Called when the plugin stops mid-run (not including [close]).
  void Function(PluginSource source)? onStopped;

  void _stop(String why) {
    if (stopped != null || _closed != null) return;
    stopped = why;
    onStopped?.call(this);
  }

  late final SendPort _to;
  late final ReceivePort _from;
  late final Isolate _isolate;
  final _pending = <int, Completer<Object?>>{};
  var _next = 0;
  var _exports = const <String>{};
  Completer<void>? _closed;
  Completer<void>? _uiClosingAck;
  Completer<void>? _uiFlushAck;
  var _dead = false;

  void _failPending() {
    final cs = _pending.values.toList();
    _pending.clear();
    for (final c in cs) {
      c.completeError(
        SourceError(SourceErrorKind.failed, L.pluginErrStopped(info.name)),
      );
    }
  }

  @override
  SourceInfo get info => manifest.info;

  /// Plugin exports the app recognises (other exports are ignored).
  static Set<String> get knownOps => _known;

  static const _known = {
    Op.signIn, Op.signOut, Op.account, Op.testConnection, Op.profile, //
    Op.home, Op.browse,
    Op.search,
    Op.hotSearches,
    Op.suggest, Op.library, Op.recent, Op.played, Op.liked, Op.isLiked, Op.like,
    Op.album, Op.artist, Op.saveAlbum, Op.followArtist, Op.savedAlbums,
    Op.playlists, Op.playlist, Op.savePlaylist, Op.createPlaylist,
    Op.renamePlaylist, Op.deletePlaylist, Op.addToPlaylist,
    Op.removeFromPlaylist, Op.movePlaylistTrack, Op.lyrics, Op.stream,
    Op.similar, Op.station, Op.dislike, Op.trackMenu, Op.menuAction,
    Op.comments, Op.postComment, Op.likeComment,
    Op.nowPlaying, Op.scrobble, Op.playback, Op.lyricsChanged,
  };

  @override
  Set<String> get ops => _exports;

  @override
  bool can(String op) {
    if (!super.can(op)) return false;
    for (final s in info.settings) {
      if (s.type == 'boolean' && s.op == op && setting(s.key) != 'true') {
        return false;
      }
    }
    return true;
  }

  /// Reads [dir]/plugin.json and starts the plugin in a new isolate. Throws [SourceError]
  /// (kind setup) on failure; the reason can be shown to the user as-is.
  static Future<PluginSource> start(
    String dir, {
    required String dataRoot,
    void Function(String level, String message)? onLog,
    bool allowPrograms = false,
  }) async {
    final PluginManifest m;
    final String text;
    try {
      text = await File(p.join(dir, 'plugin.json')).readAsString();
      m = PluginManifest.parse(text);
    } on FormatException catch (e) {
      throw SourceError(
        SourceErrorKind.setup,
        '${p.basename(dir)}：${e.message}',
      );
    } on FileSystemException {
      throw SourceError(
        SourceErrorKind.setup,
        L.pluginErrNoManifestDir(p.basename(dir)),
      );
    }
    if (m.minAppVersion.isNotEmpty &&
        compareVersions(appVersion, m.minAppVersion) < 0) {
      throw SourceError(
        SourceErrorKind.setup,
        L.pluginErrMinVersionSimple(m.info.name, m.minAppVersion),
      );
    }
    final dataDir = p.join(dataRoot, m.id);
    final initial = {
      for (final x in m.info.settings)
        if (x.key.isNotEmpty && x.defaultValue.isNotEmpty)
          x.key: x.defaultValue,
      ..._readSettings(dataDir),
    };
    final s = PluginSource._(
      m,
      dir,
      dataDir,
      initial,
      allowPrograms && m.process.isNotEmpty,
    )..onLog = onLog;
    try {
      await s._spawn(text);
      return s;
    } catch (_) {
      // A module can create host.ui UI and then fail during loading. The isolate
      // is already being torn down by _spawn, but instance-owned UI in the app
      // still has to be cancelled even though close() will never be callable here.
      onClosing?.call(s);
      rethrow;
    }
  }

  static Map<String, String> _readSettings(String dataDir) {
    try {
      final j = jsonDecode(
        File(p.join(dataDir, 'settings.json')).readAsStringSync(),
      );
      if (j is Map) {
        return {for (final e in j.entries) '${e.key}': '${e.value}'};
      }
    } catch (_) {}
    return {};
  }

  Future<void> _spawn(String manifestText) async {
    _from = ReceivePort();
    final ready = Completer<void>();
    final port = Completer<SendPort>();
    _from.listen((m) {
      if (m is SendPort) return port.complete(m);
      if (m == null) {
        // The isolate exited (closed normally or crashed): all pending calls fail.
        _dead = true;
        _failPending();
        if (!ready.isCompleted) {
          ready.completeError(
            SourceError(
              SourceErrorKind.setup,
              L.pluginErrProcessExited(info.name),
            ),
          );
        }
        if (_closed?.isCompleted == false) _closed!.complete();
        if (ready.isCompleted) _stop(L.pluginErrProcessExited(info.name));
        return;
      }
      final msg = m as List;
      switch (msg[0]) {
        case 'ready':
          _exports = {
            for (final x in msg[1] as List)
              if (_known.contains(x)) x as String,
          };
          ready.complete();
        case 'failed':
          ready.completeError(
            SourceError(
              SourceErrorKind.setup,
              '${info.name}：${msg[1]}',
              msg.length > 2 ? msg[2] as String : '',
            ),
          );
        case 'log':
          onLog?.call(msg[1] as String, msg[2] as String);
        case 'broken':
          _stop(msg[1] as String);
        case 'result':
          final c = _pending.remove(msg[1]);
          if (c == null) break;
          if (msg[2] == true) {
            c.complete(msg[3]);
          } else {
            final e = msg[3] as List;
            c.completeError(
              _error(
                e[0] as String,
                e[1] as String,
                e.length > 2 ? e[2] as String : '',
              ),
            );
          }
        case 'ask':
          _answer(msg[1] as int, msg[2] as String, (msg[3] as Map).cast());
        case 'uiClosingAck':
          final c = _uiClosingAck;
          if (c != null && !c.isCompleted) c.complete();
        case 'uiFlushed':
          final c = _uiFlushAck;
          if (c != null && !c.isCompleted) c.complete();
        case 'closed':
          _closed?.complete();
      }
    });
    _isolate = await Isolate.spawn(
      _worker,
      _Boot(
        _from.sendPort,
        dir,
        dataDir,
        manifestText,
        {..._settings},
        systemProxy()?.toJson(),
        allowPrograms,
        language,
      ),
      debugName: 'plugin:${manifest.id}',
      onExit: _from.sendPort,
    );
    _to = await port.future;
    try {
      await ready.future;
    } catch (_) {
      _isolate.kill();
      _from.close();
      rethrow;
    }
  }

  Future<void> _answer(int id, String op, Map<String, Object?> args) async {
    List<Object?> reply;
    // Once close begins, new dialog requests are rejected instead of entering
    // the visible/queued UI. Requests already accepted before this point are
    // settled by the closing cleanup and still use the reply path below.
    if (_closed != null && op == 'ui.dialog') {
      reply = ['answer', id, false, 'ui.dialog: plugin is closing'];
    } else {
      try {
        final f = onAsk;
        if (f == null) throw StateError('$op is not available');
        reply = ['answer', id, true, await f(this, op, args)];
      } catch (e) {
        reply = ['answer', id, false, e is StateError ? e.message : '$e'];
      }
    }
    // UI cancellation is part of orderly shutdown: those answers must still
    // reach the isolate after close() has started so host.ui.dialog resolves false.
    if (!_dead && (_closed == null || op == 'ui.dialog')) _to.send(reply);
  }

  static SourceError _error(
    String code,
    String message, [
    String detail = '',
  ]) => SourceError(
    switch (code) {
      'signIn' => SourceErrorKind.signIn,
      'setup' => SourceErrorKind.setup,
      'unavailable' => SourceErrorKind.unavailable,
      'unsupported' => SourceErrorKind.unsupported,
      _ => SourceErrorKind.failed,
    },
    message,
    detail,
  );

  /// Calls the plugin; every song in the result is tagged with this source's id.
  Future<Object?> invoke(String op, [Map<String, Object?>? params]) async {
    final started = DateTime.now();
    try {
      if (_closed != null || _dead) {
        throw SourceError(
          SourceErrorKind.failed,
          L.pluginErrStopped(info.name),
        );
      }
      final id = ++_next;
      final c = _pending[id] = Completer<Object?>();
      _to.send(['call', id, op, params]);
      final value = _tag(await c.future);
      _trace(op, started, true);
      return value;
    } catch (e) {
      _trace(op, started, false, e);
      rethrow;
    }
  }

  void _trace(String op, DateTime started, bool success, [Object? error]) {
    final trace = onTrace;
    if (trace == null) return;
    var message = '', detail = '';
    if (error is SourceError) {
      message = error.reason.isEmpty ? error.kind.name : error.reason;
      detail = error.detail;
    } else if (error != null) {
      message = '$error';
    }
    try {
      trace(
        PluginCallTrace(
          op: op,
          startedAt: started,
          duration: DateTime.now().difference(started),
          success: success,
          error: message,
          detail: detail,
        ),
      );
    } catch (_) {}
  }

  Object? _tag(Object? v, [String? key]) {
    if (v is List) {
      for (final x in v) {
        if (key == 'tracks' && x is Map) x['source'] = id;
        _tag(x);
      }
    } else if (v is Map) {
      for (final e in v.entries) {
        _tag(e.value, e.key as String?);
      }
    }
    return v;
  }

  /// The raw object returned by the plugin (songs already tagged with this source's id). Stored for the home and Discover pages:
  /// the next launch draws the page from the stored JSON first.
  /// [trackList]: the result is a plain list of songs (e.g. similar), each tagged with this source's id.
  Future<Object?> raw(
    String op, [
    Map<String, Object?>? params,
    bool trackList = false,
  ]) async {
    final v = await invoke(op, params);
    if (trackList && v is List) {
      for (final t in v) {
        if (t is Map) t['source'] = id;
      }
    }
    return v;
  }

  Future<Json> _obj(String op, [Map<String, Object?>? params]) async {
    final v = await invoke(op, params);
    if (v is Map) return v.cast();
    throw SourceError(
      SourceErrorKind.failed,
      L.pluginErrNotObject(info.name, op),
    );
  }

  Future<List<Json>> _list(String op, [Map<String, Object?>? params]) async {
    final v = await invoke(op, params);
    if (v is List) {
      return [
        for (final x in v)
          if (x is Map) x.cast(),
      ];
    }
    if (v == null) return const [];
    throw SourceError(
      SourceErrorKind.failed,
      L.pluginErrNotArray(info.name, op),
    );
  }

  Future<List<Track>> _tracks(String op, [Map<String, Object?>? p]) async => [
    for (final t
        in (await _list(op, p)
          ..forEach((t) => t['source'] = id)))
      Track.fromJson(t),
  ];

  // ── Settings ──

  @override
  String setting(String key) => _settings[key] ?? '';

  @override
  Future<void> setSetting(String key, String value) async {
    _settings[key] = value;
    _to.send(['setting', key, value]);
    await Directory(dataDir).create(recursive: true);
    await File(p.join(dataDir, 'settings.json'))
        .writeAsString(jsonEncode(_settings));
  }

  @override
  Future<String> testConnection(Map<String, String> settings) async {
    final v = await invoke(Op.testConnection, {'settings': settings});
    if (v is String) return v;
    if (v is Map && v['message'] is String) return v['message'] as String;
    return '';
  }

  // ── Account ──

  Future<Account?> _account(String op) async {
    final v = await invoke(op);
    return v is Map ? Account.fromJson(v.cast()) : null;
  }

  @override
  Future<Account?> signIn() => _account(Op.signIn);
  @override
  Future<void> signOut() => invoke(Op.signOut);
  @override
  Future<Account?> account() => _account(Op.account);
  @override
  Future<Profile> profile() async => Profile.fromJson(await _obj(Op.profile));

  // ── Discover ──

  @override
  Future<Browse> home() async => Browse.fromJson(await _obj(Op.home));
  @override
  Future<Browse> browse(String page) async =>
      Browse.fromJson(await _obj(Op.browse, {'page': page}));
  @override
  Future<SearchResult> search(
    String query,
    SearchKind kind, {
    int offset = 0,
  }) async => SearchResult.fromJson(
    await _obj(Op.search, {
      'query': query,
      'kind': kind.name,
      'offset': offset,
    }),
  );
  @override
  Future<List<HotSearch>> hotSearches() async =>
      HotSearch.listFrom(await invoke(Op.hotSearches, const {}));
  @override
  Future<SearchResult> library(SearchKind kind, {int offset = 0}) async =>
      SearchResult.fromJson(
        await _obj(Op.library, {'kind': kind.name, 'offset': offset}),
      );

  @override
  Future<List<String>> suggest(String query) async {
    final v = await invoke(Op.suggest, {'query': query});
    return [
      if (v is List)
        for (final x in v)
          if (x != null) '$x',
    ];
  }

  // ── Library ──

  @override
  Future<List<Track>> recent() => _tracks(Op.recent);

  @override
  Future<List<Track>> similar(String id) => _tracks(Op.similar, {'id': id});
  @override
  Future<TrackPage> station(String id, {String seed = ''}) async =>
      TrackPage.fromJson(await _obj(Op.station, {'id': id, 'seed': seed}));
  @override
  Future<void> dislike(String id, {String station = ''}) =>
      invoke(Op.dislike, {'id': id, 'station': station});

  @override
  Future<CommentPage> comments(
    String id, {
    String sort = 'hot',
    int offset = 0,
  }) async => CommentPage.fromJson(
    await _obj(Op.comments, {'id': id, 'sort': sort, 'offset': offset}),
  );

  @override
  Future<Comment?> postComment(
    String id,
    String text, {
    String replyTo = '',
  }) async {
    final v = await invoke(Op.postComment, {
      'id': id,
      'text': text,
      'replyTo': replyTo,
    });
    return v is Map ? Comment.fromJson(v.cast()) : null;
  }

  @override
  Future<void> likeComment(String id, String commentId, bool on) =>
      invoke(Op.likeComment, {'id': id, 'commentId': commentId, 'on': on});
  @override
  Future<TrackMenu> trackMenu(Track track, {String playlist = ''}) async =>
      TrackMenu.fromJson(
        await invoke(Op.trackMenu, {
          'track': track.toJson(),
          'playlist': playlist,
        }),
      );
  @override
  Future<MenuResult> menuAction(
    String id,
    Track track, {
    String playlist = '',
  }) async => MenuResult.fromJson(
    await invoke(Op.menuAction, {
      'id': id,
      'track': track.toJson(),
      'playlist': playlist,
    }),
  );
  @override
  Future<void> played(Track track) async {
    if (!can(Op.played)) return;
    try {
      await invoke(Op.played, {'id': track.id});
    } on SourceError catch (_) {}
  }

  @override
  Future<void> nowPlaying(Track track) =>
      invoke(Op.nowPlaying, {'track': track.toJson()});
  @override
  Future<void> scrobble(
    Track track, {
    required DateTime startedAt,
    required int playedMs,
  }) => invoke(Op.scrobble, {
    'track': track.toJson(),
    'startedAt': startedAt.toUtc().toIso8601String(),
    'played': playedMs,
  });

  @override
  Future<void> playback(
    Track? track, {
    required bool playing,
    required int positionMs,
  }) => invoke(Op.playback, {
    'track': track?.toJson(),
    'playing': playing,
    'position': positionMs,
  });

  @override
  Future<void> lyricsChanged(Map<String, Object?> snapshot) =>
      invoke(Op.lyricsChanged, snapshot);

  @override
  Future<TrackPage> liked({int offset = 0}) async =>
      TrackPage.fromJson(await _obj(Op.liked, {'offset': offset}));
  @override
  Future<Map<String, bool>> isLiked(List<String> ids) async {
    final v = await invoke(Op.isLiked, {'ids': ids});
    if (v is Map) {
      return {for (final e in v.entries) '${e.key}': e.value == true};
    }
    // Also accepts a boolean array matching ids one-to-one.
    if (v is List) {
      return {
        for (var i = 0; i < ids.length && i < v.length; i++)
          ids[i]: v[i] == true,
      };
    }
    return {};
  }

  @override
  Future<void> like(String id, bool on) =>
      invoke(Op.like, {'id': id, 'on': on});
  @override
  Future<AlbumPage> album(String id) async =>
      AlbumPage.fromJson(await _obj(Op.album, {'id': id}));
  @override
  Future<ArtistPage> artist(String id) async =>
      ArtistPage.fromJson(await _obj(Op.artist, {'id': id}));
  @override
  Future<void> saveAlbum(String id, bool on) =>
      invoke(Op.saveAlbum, {'id': id, 'on': on});
  @override
  Future<void> followArtist(String id, bool on) =>
      invoke(Op.followArtist, {'id': id, 'on': on});
  @override
  Future<List<Album>> savedAlbums({int offset = 0}) async {
    // Also accepts {albums, more}, same as what library returns
    final v = await invoke(Op.savedAlbums, {'offset': offset});
    if (v is Map) return SearchResult.fromJson(v.cast()).albums;
    if (v == null || v is List) {
      return [
        for (final a in v as List? ?? const [])
          if (a is Map) Album.fromJson(a.cast()),
      ];
    }
    throw SourceError(
      SourceErrorKind.failed,
      L.pluginErrNotArray(info.name, Op.savedAlbums),
    );
  }

  // ── Playlists ──

  @override
  Future<List<Playlist>> playlists() async => [
    for (final x in await _list(Op.playlists)) Playlist.fromJson(x),
  ];
  @override
  Future<Playlist> playlist(String id) async =>
      Playlist.fromJson(await _obj(Op.playlist, {'id': id}));
  @override
  Future<void> savePlaylist(String id, bool on) =>
      invoke(Op.savePlaylist, {'id': id, 'on': on});
  @override
  Future<Playlist> createPlaylist(String name) async =>
      Playlist.fromJson(await _obj(Op.createPlaylist, {'name': name}));
  @override
  Future<void> renamePlaylist(String id, String name) =>
      invoke(Op.renamePlaylist, {'id': id, 'name': name});
  @override
  Future<void> deletePlaylist(String id) =>
      invoke(Op.deletePlaylist, {'id': id});
  @override
  Future<void> addToPlaylist(String id, List<String> trackIds) =>
      invoke(Op.addToPlaylist, {'id': id, 'trackIds': trackIds});
  @override
  Future<void> removeFromPlaylist(String id, List<String> trackIds) =>
      invoke(Op.removeFromPlaylist, {'id': id, 'trackIds': trackIds});
  @override
  Future<void> movePlaylistTrack(String id, int from, int to) =>
      invoke(Op.movePlaylistTrack, {'id': id, 'from': from, 'to': to});

  // ── Playback ──

  @override
  Future<Lyrics> lyrics(String id) async =>
      Lyrics.fromJson(await _obj(Op.lyrics, {'id': id}));

  @override
  Future<AudioStream> stream(String id, {String quality = 'high'}) async {
    final s = AudioStream.fromJson(
      await _obj(Op.stream, {'id': id, 'quality': quality}),
    );
    final u = Uri.tryParse(s.url);
    final ok = switch (u?.scheme) {
      'http' || 'https' => true,
      // Audio bundled with or downloaded by the plugin is allowed; other local files aren't.
      'file' => _ownsFile(u!.toFilePath()),
      _ => false,
    };
    if (!ok) {
      throw SourceError(
        SourceErrorKind.failed,
        L.pluginErrInvalidStreamUrl(info.name),
      );
    }
    return s;
  }

  bool _ownsFile(String path) {
    try {
      final real = File(path).resolveSymbolicLinksSync();
      return [dir, dataDir].any((d) {
        final r = Directory(d);
        return r.existsSync() && p.isWithin(r.resolveSymbolicLinksSync(), real);
      });
    } on FileSystemException {
      return false;
    }
  }

  @override
  Future<void> close() async {
    if (_closed != null) return _closed!.future;
    _closed = Completer<void>();
    if (!_dead) {
      // Ordering matters: the isolate learns that later host.ui.dialog calls
      // must fail before it receives the cancellation answers below. Its
      // acknowledgement is also ordered after every ask it had already sent,
      // so waiting for it lets those racing calls receive a rejection before
      // the isolate is torn down instead of disappearing into the UI queue.
      final ack = _uiClosingAck = Completer<void>();
      _to.send(['uiClosing']);
      onClosing?.call(this);
      // UI cancellation completes host.ui.dialog futures synchronously, but the
      // isolate bridge forwards those answers in microtasks. Those continuations
      // are already queued, so yielding once to the microtask queue lets them
      // send before the close message; the plugin promise can settle as false.
      await Future<void>.microtask(() {});
      await ack.future.timeout(
        const Duration(milliseconds: 500),
        onTimeout: () {},
      );
      // Flush the answer messages behind the closing barrier. This second
      // round-trip is what lets rejection/cancellation promise jobs finish (and
      // exported calls send their results) before QuickJS is disposed.
      final flushed = _uiFlushAck = Completer<void>();
      _to.send(['uiFlush']);
      await flushed.future.timeout(
        const Duration(milliseconds: 500),
        onTimeout: () {},
      );
      _to.send(['close']);
      await _closed!.future.timeout(
        const Duration(seconds: 2),
        onTimeout: () {},
      );
      _isolate.kill(priority: Isolate.immediate);
    } else {
      onClosing?.call(this);
    }
    _from.close();
    _failPending();
  }
}

/// Starts the plugin in each subdirectory of [root]. Failures go into [failed] (directory → reason).
Future<List<PluginSource>> startPlugins(
  String root, {
  required String dataRoot,
  Map<String, String>? failed,
  Map<String, String>? failedDetails,
  void Function(String plugin, String level, String message)? onLog,
  Set<String> allowPrograms = const {},
  Set<String> disabled = const {},
  Map<String, PluginManifest>? skipped,
}) async {
  final d = Directory(root);
  if (!d.existsSync()) return [];
  final dirs = [
    for (final e in d.listSync())
      if (e is Directory && !p.basename(e.path).startsWith('.')) e.path,
  ]..sort();
  final out = <PluginSource>[];
  final ids = <String>{};
  for (final dir in dirs) {
    // Plugins the user disabled aren't started; only plugin.json is read for the settings page
    if (disabled.contains(_idIn(dir))) {
      try {
        final m = PluginManifest.parse(
          File(p.join(dir, 'plugin.json')).readAsStringSync(),
        );
        if (ids.add(m.id)) {
          skipped?[dir] = m;
          continue;
        }
      } catch (_) {}
    }
    try {
      final s = await PluginSource.start(
        dir,
        dataRoot: dataRoot,
        onLog: (l, m) => onLog?.call(dir, l, m),
        allowPrograms: allowPrograms.contains(_idIn(dir)),
      );
      if (!ids.add(s.id)) {
        await s.close();
        throw SourceError(SourceErrorKind.setup, L.pluginErrDuplicateId(s.id));
      }
      out.add(s);
    } on SourceError catch (e) {
      failed?[dir] = e.reason;
      failedDetails?[dir] = e.detail;
    } catch (e) {
      // Unexpected errors (can't read the directory, isolate won't start, etc.) only fail this one plugin;
      // they must not stop the other plugins from starting
      failed?[dir] = '$e';
      failedDetails?[dir] = '$e';
    }
  }
  return out;
}

/// The id of the plugin in a directory (the directory name if unreadable), used to look up permissions the user granted.
String _idIn(String dir) {
  try {
    final j = jsonDecode(File(p.join(dir, 'plugin.json')).readAsStringSync());
    if (j is Map && j['id'] is String) return j['id'] as String;
  } catch (_) {}
  return p.basename(dir);
}
