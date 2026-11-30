// A plugin's runtime: QuickJS + prelude + host capabilities (fetch, timers, storage…).
//
// Used in only one isolate (see plugin_source.dart, which puts it in its own isolate).
// All JS is driven by Dart events: calls, fetch completions and timer firings enter JS, and it returns after running
// Promise jobs. Each entry into JS has a time limit ([sliceMs]); on timeout it's interrupted and the plugin is disabled.

import 'dart:async';
import 'dart:convert';
import 'dart:ffi' show Abi;
import 'dart:io';
import 'dart:typed_data' show BytesBuilder, Uint8List;

import 'package:crypto/crypto.dart' as crypto;
import 'package:path/path.dart' as p;
import 'package:pointycastle/export.dart'
    show
        AESEngine,
        ECBBlockCipher,
        KeyParameter,
        PKCS7Padding,
        PaddedBlockCipherImpl,
        PaddedBlockCipherParameters;

import '../l10n/l10n.dart';
import '../net/proxy.dart';

import 'cache_invalidation.dart';
import 'ipc.dart';
import 'locale.dart';
import 'manifest.dart';
import 'process.dart';
import 'prelude.dart';
import 'qjs.dart';

/// A plugin call failed. [code] is the plugin's error code (signIn, setup…), may be empty.
class PluginError implements Exception {
  PluginError(this.message, {this.code = '', this.stack = ''});
  final String code, message, stack;
  @override
  String toString() =>
      'PluginError(${code.isEmpty ? 'failed' : code}): $message';
}

typedef PluginLog = void Function(String level, String message);

class PluginRuntime {
  PluginRuntime({
    required this.manifest,
    required this.dir,
    required this.dataDir,
    Map<String, String> settings = const {},
    String language = 'zh-CN',
    this.onLog,
    this.callTimeout = const Duration(seconds: 30),
    this.sliceMs = 5000,
    this.maxBody = 32 << 20,
    int memoryLimit = 128 << 20,
    HttpClient? http,
    HttpProxy? proxy,
    this.allowPrograms = false,
    this.onAsk,
  }) : // named parameters can't be private, so this._language can't be used
       // ignore: prefer_initializing_formals
       _language = language,
       _settings = {...settings},
       _proxy = proxy,
       _http = http ?? HttpClient() {
    _http.connectionTimeout = const Duration(seconds: 15);
    if (proxy != null) _http.findProxy = proxy.findProxy;
    _js = JsRuntime(host: _host, memoryLimit: memoryLimit);
    _js.eval(prelude, name: '<prelude>', budgetMs: sliceMs);
  }

  final PluginManifest manifest;
  final String dir, dataDir;

  /// App UI language (BCP-47); host.language() returns it and host.t() uses it to find locales/.
  String get language => _language;
  set language(String v) {
    if (v == _language) return;
    _language = v;
    _locale = null;
  }

  String _language;
  final PluginLog? onLog;
  final Duration callTimeout;
  final int sliceMs, maxBody;
  final Map<String, String> _settings;

  /// Settings brought by testConnection calls in progress, see [call].
  final _trials = <Map<String, String>>[];
  final HttpClient _http;
  final HttpProxy? _proxy;

  /// The user allowed this plugin to run local programs (host.spawn) in settings.
  final bool allowPrograms;

  /// Things for the app to do (e.g. webSignIn showing a sign-in window), forwarded to the main isolate.
  final Future<Object?> Function(String op, Map<String, Object?> args)? onAsk;

  final _procs = <int, PluginProcess>{};
  var _nextProc = 0;
  final _ipcs = <int, IpcConnection>{};
  var _nextIpc = 0;
  late final JsRuntime _js;

  /// The plugin is disabled after a timeout or running out of memory; the reason is here.
  String? broken;

  /// Called when the plugin is disabled for an infinite loop or running out of memory, with a user-facing reason.
  void Function(String why)? onBroken;

  /// Set when orderly plugin shutdown starts. New dialog attempts fail inside
  /// the isolate, so cancellation promise continuations cannot enqueue more UI.
  var _uiClosing = false;

  void closeUi() => _uiClosing = true;

  var _nextCall = 0, _nextBody = 0;
  final _calls = <int, Completer<Object?>>{};
  final _timers = <int, Timer>{};
  final _requests = <int, HttpClientRequest>{};
  final _aborted = <int>{};
  final _bodies = <int, List<int>>{};
  Map<String, Object?>? _storage;
  Map<String, String>? _locale;

  /// Function names the plugin exports.
  List<String> exports = const [];

  // ── Driving ──

  /// Enters JS to run [src], then runs Promise jobs. Disables the plugin on timeout / out of memory.
  void _enter(String src) {
    if (broken != null || _js.disposed) return;
    try {
      _js.eval(src, budgetMs: sliceMs);
      _js.pump(budgetMs: sliceMs);
    } on JsError catch (e) {
      final why = e.interrupted
          ? L.pluginErrTimeoutDisabled(sliceMs ~/ 1000)
          : e.outOfMemory
          ? L.pluginErrOomDisabled
          : null;
      if (why == null) {
        onLog?.call('error', e.message);
        return;
      }
      broken = why;
      onLog?.call('error', '$why\n${e.message}');
      _failAll(PluginError(why));
      onBroken?.call(why);
    }
  }

  void _failAll(PluginError e) {
    final pending = _calls.values.toList();
    _calls.clear();
    for (final c in pending) {
      if (!c.isCompleted) c.completeError(e);
    }
  }

  /// Loads the main module and returns the exported function names.
  Future<List<String>> load() async {
    final c = _calls[0] = Completer<Object?>();
    _enter('__ypm.load(${jsonEncode(manifest.main)})');
    final v = await c.future.timeout(
      callTimeout,
      onTimeout: () => throw PluginError(L.pluginErrLoadTimeout),
    );
    return exports = [for (final x in v as List) x as String];
  }

  /// Calls the plugin's exported [op] with an object argument. Returns the plugin's JSON value.
  Future<Object?> call(String op, [Map<String, Object?>? params]) {
    if (broken != null) return Future.error(PluginError(broken!));
    final id = ++_nextCall;
    final c = _calls[id] = Completer<Object?>();
    // Test Connection uses settings that aren't saved yet: during this call,
    // {setting:key} also allows the hosts in them (the server just entered).
    final trial = op == 'testConnection' && params?['settings'] is Map
        ? {
            for (final e in (params!['settings'] as Map).entries)
              '${e.key}': '${e.value}',
          }
        : null;
    if (trial != null) _trials.add(trial);
    _enter('__ypm.call($id, ${jsonEncode(op)}, ${jsonEncode(params)})');
    // Sign-in waits for the user to act in a web page; getting a playback URL may rely on an external program and be slower.
    final limit = switch (op) {
      'signIn' => const Duration(minutes: 10),
      'stream' => callTimeout * 2,
      _ => callTimeout,
    };
    final out = c.future.timeout(
      limit,
      onTimeout: () {
        _calls.remove(id);
        throw PluginError(L.pluginErrOpTimeout(op, limit.inSeconds));
      },
    );
    return trial == null ? out : out.whenComplete(() => _trials.remove(trial));
  }

  void setSetting(String key, String value) => _settings[key] = value;

  void dispose() {
    for (final t in _timers.values) {
      t.cancel();
    }
    _timers.clear();
    for (final r in _requests.values) {
      r.abort();
    }
    for (final pr in _procs.values) {
      pr.kill();
    }
    _procs.clear();
    for (final c in _ipcs.values) {
      c.close();
    }
    _ipcs.clear();
    _failAll(PluginError(L.pluginErrClosed));
    _http.close(force: true);
    _js.dispose();
  }

  void _resolve(int id, bool ok, Object? value) =>
      _enter('__ypm.resolve($id, $ok, ${jsonEncode(value)})');

  // ── Host capabilities ──

  String? _host(String op, String json) {
    if (op == 'module') return _module(json);
    final a = jsonDecode(json);
    final args = a is Map<String, Object?> ? a : const <String, Object?>{};
    final out = switch (op) {
      'info' => {
        'platform': _platform,
        'arch': _arch,
        'dir': dir,
        'dataDir': dataDir,
        'pid': pid,
      },
      'log' => _log(args),
      'settle' => _settle(args),
      'timer' => _timer(args),
      'clearTimer' => _clearTimer(args['id']),
      'fetch' => _fetchStart(args),
      'abort' => _abort(args['id'] as int),
      'body' => _body(args),
      'storage.get' => _store[args['key']],
      'storage.set' => _storeSet(args['key'] as String, args['value']),
      'storage.remove' => _storeSet(args['key'] as String, null),
      'cache.invalidate' => _cacheInvalidate(args),
      'files.write' => _fileWrite(args),
      'files.read' => _fileRead(args),
      'files.url' => _fileUrl(args),
      'files.remove' => _fileRemove(args),
      'language' => language,
      't' => _t(args['text'] as String),
      'setting' => _settings[args['key']] ?? '',
      'openURL' => _openURL(args['url'] as String),
      'md5' =>
        crypto.md5.convert(utf8.encode(args['text'] as String)).toString(),
      'aesEcbEncrypt' => _aesEcbEncrypt(
        args['key'] as String,
        args['text'] as String,
      ),
      'player.current' => _playerAsk(args, 'state'),
      'player.lyrics' => _playerAsk(args, 'lyrics'),
      'ui.toast' => _uiToast(args),
      'ui.dialog' => _uiDialog(args),
      'signInPrompt' => _signInPrompt(args),
      'webSignIn' => _webSignIn(args),
      'spawn' => _spawn(args),
      'proc.pid' => _proc(args).pid,
      'proc.write' => _procDo(args, (x) => x.write('${args['text']}')),
      'proc.closeStdin' => _procDo(args, (x) => x.closeStdin()),
      'proc.kill' => _procDo(args, (x) => x.kill()),
      'proc.stderr' => _proc(args).errorOutput,
      'proc.readLine' => _later(args, () => _proc(args).readLine()),
      'proc.wait' => _later(args, () => _proc(args).wait()),
      'ipc.connect' => _later(args, () => _ipcConnect(args)),
      'ipc.write' => _later(
        args,
        () => _ipc(args).write(base64Decode(args['data'] as String)),
      ),
      'ipc.read' => _later(
        args,
        () async => switch (await _ipc(args).read()) {
          final d? => base64Encode(d),
          null => null,
        },
      ),
      'ipc.close' => _ipcClose(args),
      _ => throw HostError('unknown host op: $op'),
    };
    return out == null ? null : jsonEncode(out);
  }

  static String get _platform => switch (Platform.operatingSystem) {
    'macos' => 'darwin',
    final o => o,
  };

  static String get _arch {
    final a = Abi.current().toString();
    return a.endsWith('arm64')
        ? 'arm64'
        : a.endsWith('x64')
        ? 'amd64'
        : a.split('_').last;
  }

  Object? _clearTimer(Object? id) {
    _timers.remove(id)?.cancel();
    return null;
  }

  Object? _log(Map<String, Object?> a) {
    onLog?.call('${a['level']}', '${a['message']}');
    return null;
  }

  Object? _cacheInvalidate(Map<String, Object?> a) {
    final ask = onAsk;
    if (ask == null) throw HostError('cache.invalidate is not available here');
    final List<String>? paths;
    try {
      paths = normalizePluginCachePaths(a['paths']);
    } on PluginCachePathException catch (e) {
      throw HostError(e.message);
    }
    if (paths != null && paths.isEmpty) return null;
    ask('cache.invalidate', {'paths': paths}).ignore();
    return null;
  }

  Object? _settle(Map<String, Object?> a) {
    final c = _calls.remove(a['id']);
    if (c == null || c.isCompleted) return null;
    if (a['ok'] == true) {
      c.complete(a['value']);
    } else {
      final e = a['error'] is Map ? a['error'] as Map : const {};
      c.completeError(
        PluginError(
          '${e['message'] ?? ''}',
          code: '${e['code'] ?? ''}',
          stack: '${e['stack'] ?? ''}',
        ),
      );
    }
    return null;
  }

  Object? _timer(Map<String, Object?> a) {
    final id = a['id'] as int;
    final d = Duration(milliseconds: (a['ms'] as num).toInt());
    if (_timers.length > 1000) throw HostError('too many timers');
    _timers[id] = a['repeat'] == true
        ? Timer.periodic(
            d < const Duration(milliseconds: 1)
                ? const Duration(milliseconds: 1)
                : d,
            (_) => _enter('__ypm.fire($id)'),
          )
        : Timer(d, () {
            _timers.remove(id);
            _enter('__ypm.fire($id)');
          });
    return null;
  }

  /// Module loading: can only read files in the plugin directory (also after resolving symlinks).
  String _module(String name) {
    final root = Directory(dir).resolveSymbolicLinksSync();
    final path = p.normalize(p.join(root, name));
    if (!p.isWithin(root, path)) throw HostError('outside the plugin: $name');
    final f = File(path);
    if (!f.existsSync()) throw HostError('no such file: $name');
    if (!p.isWithin(root, f.resolveSymbolicLinksSync())) {
      throw HostError('outside the plugin: $name');
    }
    return f.readAsStringSync();
  }

  // ── Storage: dataDir/storage.json ──

  File get _storeFile => File(p.join(dataDir, 'storage.json'));

  Map<String, Object?> get _store {
    if (_storage != null) return _storage!;
    try {
      final j = jsonDecode(_storeFile.readAsStringSync());
      if (j is Map<String, Object?>) return _storage = j;
    } catch (_) {}
    return _storage = {};
  }

  Object? _storeSet(String key, Object? value) {
    final s = _store;
    if (value == null) {
      if (s.remove(key) == null) return null;
    } else {
      s[key] = value;
    }
    final text = jsonEncode(s);
    if (text.length > 8 << 20) {
      s.remove(key);
      throw HostError('storage is full (8 MB)');
    }
    Directory(dataDir).createSync(recursive: true);
    final tmp = File('${_storeFile.path}.tmp')..writeAsStringSync(text);
    tmp.renameSync(_storeFile.path);
    return null;
  }

  // ── Files: dataDir/files/ ──
  // Files the plugin stores itself (covers, indexes…), only inside this
  // directory, each at most [maxBody]. Returns file:// URLs that work directly
  // as imageUrl or AudioStream.url.

  String get _filesDir => p.join(dataDir, 'files');

  File _file(Map<String, Object?> a) {
    final name = '${a['name'] ?? ''}';
    final parts = name.split(RegExp(r'[/\\]'));
    // No colons: a drive-relative path like C:x escapes the directory on Windows.
    if (name.isEmpty ||
        name.contains(':') ||
        p.isAbsolute(name) ||
        parts.any((s) => s.isEmpty || s == '.' || s == '..')) {
      throw HostError('files: invalid name: $name');
    }
    return File(p.joinAll([_filesDir, ...parts]));
  }

  String _fileUri(File f) => Uri.file(f.path).toString();

  Object? _fileWrite(Map<String, Object?> a) {
    final f = _file(a);
    final List<int> bytes = a['base64'] is String
        ? base64Decode(a['base64'] as String)
        : utf8.encode('${a['text'] ?? ''}');
    if (bytes.length > maxBody) {
      throw HostError('files: ${a['name']} is larger than ${maxBody >> 20} MB');
    }
    try {
      f.parent.createSync(recursive: true);
      final tmp = File('${f.path}.tmp')..writeAsBytesSync(bytes, flush: true);
      tmp.renameSync(f.path);
    } on FileSystemException catch (e) {
      throw HostError('files: can\'t write ${a['name']}: ${e.message}');
    }
    return _fileUri(f);
  }

  Object? _fileRead(Map<String, Object?> a) {
    final f = _file(a);
    if (!f.existsSync()) return null;
    try {
      final b = f.readAsBytesSync();
      return a['as'] == 'text'
          ? utf8.decode(b, allowMalformed: true)
          : base64Encode(b);
    } on FileSystemException catch (e) {
      throw HostError('files: can\'t read ${a['name']}: ${e.message}');
    }
  }

  Object? _fileUrl(Map<String, Object?> a) {
    final f = _file(a);
    return f.existsSync() ? _fileUri(f) : null;
  }

  Object? _fileRemove(Map<String, Object?> a) {
    final f = _file(a);
    try {
      if (f.existsSync()) f.deleteSync();
    } on FileSystemException catch (e) {
      throw HostError('files: can\'t remove ${a['name']}: ${e.message}');
    }
    return null;
  }

  // ── Localisation: locales/<language>.json (with fallback) ──

  String _t(String text) {
    _locale ??= loadPluginLocale(dir, language);
    return _locale![text] ?? text;
  }

  Object? _openURL(String url) {
    final u = Uri.tryParse(url);
    if (u == null || (u.scheme != 'http' && u.scheme != 'https')) {
      throw HostError('not a web address: $url');
    }
    final (cmd, args) = Platform.isMacOS
        ? ('open', [url])
        : Platform.isWindows
        ? ('rundll32', ['url.dll,FileProtocolHandler', url])
        : ('xdg-open', [url]);
    // A failure to open (e.g. no xdg-open on Linux) must not become an uncaught exception in the isolate.
    Process.start(
      cmd,
      args,
      mode: ProcessStartMode.detached,
    ).then<void>((_) {}, onError: (Object e) => onLog?.call('warn', '$e'));
    return null;
  }

  // ── fetch ──

  /// Whether permissions.network includes this host.
  // ── Local programs (host.spawn) ──

  Object? _spawn(Map<String, Object?> a) {
    final cmd = a['command'];
    final args = a['args'];
    if (cmd is! String || cmd.isEmpty) throw HostError('spawn: no command');
    if (!processAllowed(cmd, manifest.process, dir)) {
      throw HostError("spawn: $cmd is not in the plugin's process permission");
    }
    if (!allowPrograms) {
      throw HostError(
        'spawn: starting programs is not allowed: allow it for this plugin in Settings',
      );
    }
    final path = findProgram(cmd, dir);
    if (path == null) throw HostError('spawn: $cmd was not found');
    if (_procs.length >= 16) throw HostError('spawn: too many programs');
    final id = ++_nextProc;
    final pr = _procs[id] = PluginProcess.start(path, [
      if (args is List)
        for (final x in args) '$x',
    ], environment: childEnvironment(_proxy));
    // Once the program has ended and its output is read, there's no need to keep it.
    pr
        .wait()
        .then((_) => Future.delayed(const Duration(minutes: 1)))
        .then((_) => _procs.remove(id), onError: (_) => _procs.remove(id));
    return {'proc': id, 'path': path};
  }

  PluginProcess _proc(Map<String, Object?> a) =>
      _procs[a['proc']] ?? (throw HostError('the program has ended'));

  Object? _procDo(Map<String, Object?> a, void Function(PluginProcess) f) {
    f(_proc(a));
    return null;
  }

  // ── Local channels (host.ipc) ──

  Future<Object?> _ipcConnect(Map<String, Object?> a) async {
    final name = a['name'];
    if (name is! String || !ipcAllowed(name, manifest.ipc)) {
      throw HostError("ipc: $name is not in the plugin's ipc permission");
    }
    if (_ipcs.length >= 4) throw HostError('ipc: too many connections');
    final IpcConnection c;
    try {
      c = await IpcConnection.connect(name);
    } catch (e) {
      throw HostError('ipc: cannot connect to $name');
    }
    final id = ++_nextIpc;
    _ipcs[id] = c;
    return id;
  }

  IpcConnection _ipc(Map<String, Object?> a) =>
      _ipcs[a['conn']] ?? (throw HostError('ipc: the connection is closed'));

  Object? _ipcClose(Map<String, Object?> a) {
    _ipcs.remove(a['conn'])?.close();
    return null;
  }

  /// Async host call: starts after the host callback returns, resolving the JS promise when done.
  Object? _later(Map<String, Object?> a, Future<Object?> Function() f) {
    final id = a['id'] as int;
    Future(f).then(
      (v) => _resolve(id, true, v),
      onError: (Object e) => _resolve(id, false, {
        'name': 'Error',
        'message': e is HostError
            ? e.message
            : e is ProcessException
            ? '${e.executable}: ${e.message}'
            : '$e',
        if (e is PluginError) 'code': e.code,
      }),
    );
    return null;
  }

  // ── Crypto (host.crypto.aesEcbEncrypt) ──

  /// AES-ECB with PKCS#7 padding; key and plaintext are UTF-8; returns lowercase hex.
  static String _aesEcbEncrypt(String key, String text) {
    final k = Uint8List.fromList(utf8.encode(key));
    if (k.length != 16 && k.length != 24 && k.length != 32) {
      throw HostError('aesEcbEncrypt: key must be 16, 24 or 32 bytes');
    }
    final cipher = PaddedBlockCipherImpl(
      PKCS7Padding(),
      ECBBlockCipher(AESEngine()),
    )..init(true, PaddedBlockCipherParameters(KeyParameter(k), null));
    final out = cipher.process(Uint8List.fromList(utf8.encode(text)));
    final sb = StringBuffer();
    for (final b in out) {
      sb.write(b.toRadixString(16).padLeft(2, '0'));
    }
    return sb.toString();
  }

  // ── Read-only player state and lyrics (host.player) ──

  /// The runtime only checks the manifest permission; the main isolate assembles the snapshot.
  Object? _playerAsk(Map<String, Object?> a, String permission) {
    if (!manifest.player.contains(permission)) {
      throw HostError(
        'player.${permission == 'state' ? 'current' : 'lyrics'}: missing player permission "$permission"',
      );
    }
    final ask = onAsk;
    if (ask == null) throw HostError('host.player is not available here');
    return _later(
      a,
      () => ask(
        permission == 'state' ? 'player.current' : 'player.lyrics',
        const {},
      ),
    );
  }

  // ── Plugin UI (host.ui) ──

  static String _uiString(
    Map<String, Object?> a,
    String op,
    String key, {
    required bool required,
    required int max,
  }) {
    if (!a.containsKey(key)) {
      if (required) throw HostError('$op: $key is required');
      return '';
    }
    final v = a[key];
    if (v == null && required) throw HostError('$op: $key is required');
    if (v is! String) throw HostError('$op: $key must be a string');
    if (v.length > max) {
      throw HostError('$op: $key is limited to $max characters');
    }
    return v;
  }

  /// Fire-and-forget toast. Frequency is deliberately not limited; the app
  /// toast itself replaces a toast that is still visible.
  Object? _uiToast(Map<String, Object?> a) {
    final text = _uiString(a, 'ui.toast', 'text', required: true, max: 120);
    final ask = onAsk;
    if (ask == null) throw HostError('host.ui is not available here');
    ask('ui.toast', {'text': text}).ignore();
    return null;
  }

  Object? _uiDialog(Map<String, Object?> a) {
    if (_uiClosing) throw HostError('ui.dialog: plugin is closing');
    final raw = a['options'];
    if (raw is! Map) throw HostError('ui.dialog: options must be an object');
    final o = raw.cast<String, Object?>();
    final title = _uiString(o, 'ui.dialog', 'title', required: true, max: 80);
    if (title.isEmpty) throw HostError('ui.dialog: title is required');
    final message = _uiString(
      o,
      'ui.dialog',
      'message',
      required: false,
      max: 1000,
    );
    final confirmText = _uiString(
      o,
      'ui.dialog',
      'confirmText',
      required: false,
      max: 24,
    );
    final cancelText = _uiString(
      o,
      'ui.dialog',
      'cancelText',
      required: false,
      max: 24,
    );
    final danger = o['danger'];
    if (o.containsKey('danger') && danger is! bool) {
      throw HostError('ui.dialog: danger must be a boolean');
    }
    final ask = onAsk;
    if (ask == null) throw HostError('host.ui is not available here');
    return _later(
      a,
      () async =>
          await ask('ui.dialog', {
            'title': title,
            'message': message,
            'confirmText': confirmText,
            'cancelText': cancelText,
            'danger': danger == true,
          }) ==
          true,
    );
  }

  // ── Sign-in prompt (host.signInPrompt) ──

  /// What the app should show during sign-in: a QR code and instructions. Doesn't wait for the app to reply.
  Object? _signInPrompt(Map<String, Object?> a) {
    onAsk?.call('signInPrompt', {
      'qr': '${a['qr'] ?? ''}',
      'text': '${a['text'] ?? ''}',
    }).ignore();
    return null;
  }

  // ── Web sign-in (host.webSignIn) ──

  Object? _webSignIn(Map<String, Object?> a) {
    final url = Uri.tryParse('${a['url']}');
    if (url == null || (url.scheme != 'https' && url.scheme != 'http')) {
      throw HostError('webSignIn: url must be http(s)');
    }
    final raw = '${a['cookiesOf']}';
    final of = Uri.tryParse(raw.contains('://') ? raw : 'https://$raw');
    if (of == null || of.host.isEmpty || !allows(of)) {
      throw HostError(
        "webSignIn: cookiesOf must be a host in the plugin's network permission",
      );
    }
    final until = a['until'];
    if (until is! List || until.isEmpty) {
      throw HostError('webSignIn: until must name the cookies to wait for');
    }
    final ask = onAsk;
    if (ask == null) throw HostError('webSignIn is not available here');
    return _later(
      a,
      () => ask('webSignIn', {
        'url': url.toString(),
        'cookiesOf': of.replace(path: of.path.isEmpty ? '/' : null).toString(),
        'until': [for (final x in until) '$x'],
        'userAgent': a['userAgent'] is String ? a['userAgent'] : null,
        'title': manifest.info.name,
      }),
    );
  }

  bool allows(Uri u) =>
      // Once allowed to run programs, it may also reach localhost (to talk to programs it started).
      (allowPrograms &&
          manifest.process.isNotEmpty &&
          const {'localhost', '127.0.0.1', '::1'}.contains(u.host)) ||
      [_settings, ..._trials].any(
        (s) => hostAllowed(
          u.host,
          manifest.network,
          settingHost: (k) => _settingHost(s[k]),
        ),
      );

  /// The host of an address entered in settings, also without http:// (127.0.0.1:5244).
  static String? _settingHost(String? v) {
    final s = (v ?? '').trim();
    if (s.isEmpty) return null;
    return Uri.tryParse(s.contains('://') ? s : 'http://$s')?.host;
  }

  Object? _fetchStart(Map<String, Object?> a) {
    final u = Uri.tryParse(a['url'] as String? ?? '');
    if (u == null || (u.scheme != 'http' && u.scheme != 'https')) {
      throw HostError('fetch: only http(s) URLs: ${a['url']}');
    }
    if (!allows(u)) {
      throw HostError(
        'fetch: ${u.host} is not in the plugin\'s network permission',
      );
    }
    // JS can't be re-entered from a host callback, so start after the callback returns.
    Future(() => _fetch(a['id'] as int, u, a));
    return null;
  }

  Object? _abort(int id) {
    _aborted.add(id);
    _requests.remove(id)?.abort();
    return null;
  }

  Object? _body(Map<String, Object?> a) {
    final b = _bodies.remove(a['rid']);
    if (b == null) throw HostError('body is gone');
    return a['as'] == 'base64'
        ? base64.encode(b)
        : utf8.decode(b, allowMalformed: true);
  }

  static const _credentialHeaders = {
    'authorization',
    'cookie',
    'proxy-authorization',
  };

  static bool _sameOrigin(Uri a, Uri b) =>
      a.scheme == b.scheme && a.host == b.host && a.port == b.port;

  Future<void> _fetch(int id, Uri uri, Map<String, Object?> a) async {
    var redirects = 0;
    try {
      var method = a['method'] as String? ?? 'GET';
      var headers = [
        for (final h in a['headers'] as List? ?? const [])
          ((h as List)[0] as String, h[1] as String),
      ];
      List<int>? body = a['bodyBase64'] is String
          ? base64.decode(a['bodyBase64'] as String)
          : a['body'] is String
          ? utf8.encode(a['body'] as String)
          : null;
      final redirect = a['redirect'] as String? ?? 'follow';
      while (true) {
        final req = await _http.openUrl(method, uri);
        if (_aborted.remove(id)) {
          req.abort();
          return;
        }
        _requests[id] = req;
        req.followRedirects = false;
        for (final (k, v) in headers) {
          req.headers.add(k, v, preserveHeaderCase: true);
        }
        if (body != null) {
          if (req.headers.contentType == null && a['body'] is String) {
            req.headers.set('content-type', 'text/plain;charset=UTF-8');
          }
          req.contentLength = body.length;
          req.add(body);
        }
        final res = await req.close().timeout(const Duration(seconds: 60));
        final loc = res.headers.value(HttpHeaders.locationHeader);
        if (res.isRedirect && loc != null && redirect != 'manual') {
          await res.drain<void>();
          if (redirect == 'error') throw HostError('fetch: redirected');
          if (++redirects > 10) throw HostError('fetch: too many redirects');
          final from = uri;
          uri = uri.resolve(loc);
          // Redirect to another domain: credentials don't follow, so tokens and cookies don't leak to third parties
          if (!_sameOrigin(from, uri)) {
            headers = [
              for (final h in headers)
                if (!_credentialHeaders.contains(h.$1.toLowerCase())) h,
            ];
          }
          // The redirect target must be in the permissions too.
          if (!allows(uri)) {
            throw HostError(
              'fetch: redirected to ${uri.host}, which is not in the plugin\'s network permission',
            );
          }
          if (res.statusCode == 303 ||
              ((res.statusCode == 301 || res.statusCode == 302) &&
                  method == 'POST')) {
            method = 'GET';
            body = null;
          }
          continue;
        }
        final bytes = BytesBuilder(copy: false);
        await for (final chunk in res.timeout(const Duration(seconds: 60))) {
          bytes.add(chunk);
          if (bytes.length > maxBody) {
            throw HostError('fetch: response is over ${maxBody >> 20} MB');
          }
        }
        _requests.remove(id);
        if (_aborted.remove(id)) return;
        final rid = ++_nextBody;
        _bodies[rid] = bytes.takeBytes();
        // An unread response body isn't held forever.
        while (_bodies.length > 32) {
          _bodies.remove(_bodies.keys.first);
        }
        final hs = <List<String>>[];
        res.headers.forEach((k, vs) {
          for (final v in vs) {
            hs.add([k, v]);
          }
        });
        _resolve(id, true, {
          'status': res.statusCode,
          'statusText': res.reasonPhrase,
          'url': uri.toString(),
          'redirected': redirects > 0,
          'headers': hs,
          'rid': rid,
        });
        return;
      }
    } catch (e) {
      _requests.remove(id);
      if (_aborted.remove(id)) return;
      _resolve(id, false, {
        'name': 'TypeError',
        'message': e is HostError ? e.message : 'fetch failed: $e',
      });
    }
  }
}
