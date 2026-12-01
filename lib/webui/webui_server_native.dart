// Desktop in-app WebUI HTTP + WebSocket server.
//
// Serves the compiled Flutter Web bundle and exposes:
//   GET  /api/bootstrap              Initial sources, theme, and desktop playback snapshot
//   POST /api/source/<id>/<op>       Proxy any Source op to the desktop app's sources/plugins
//   GET  /api/stream?source=&id=     Audio stream proxy with HTTP Range support (local + remote)
//   GET  /api/cover?url=             Cover image proxy (local files + remote cached images)
//   POST /api/remote/<action>        Remote-control desktop playback (play/pause/seek/queue/...)
//   GET  /api/ws                     WebSocket live sync of desktop playback state

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:path/path.dart' as p;

import '../cache/image_cache.dart';
import '../data.dart' as ui_data;
import '../music/models.dart' as m;
import '../music/source.dart';
import '../net/proxy.dart';
import '../state.dart';
import '../version.dart';
import 'config.dart';
import 'model_codec.dart';

class WebUiServer {
  WebUiServer(this.app, {this.onStatusChanged, this.webDirOverride});

  final AppState app;
  final void Function()? onStatusChanged;

  /// Optional override for tests or custom bundle locations.
  final String? webDirOverride;

  HttpServer? _http;
  WebUiConfig _config = const WebUiConfig();
  final Set<WebSocket> _wsClients = {};
  String? _error;
  bool _listeningState = false;
  Timer? _posBroadcast;
  List<String> _lanAddresses = const [];
  String? _resolvedWebDir;

  WebUiConfig get config => _config;
  bool get running => _http != null;
  String? get error => _error;
  int get clientCount => _wsClients.length;
  List<String> get lanAddresses => _lanAddresses;
  bool get hasWebBundle => _findWebDir() != null;

  Future<void> applyConfig(WebUiConfig next) async {
    final prev = _config;
    _config = next;

    if (!next.enabled) {
      await stop();
      return;
    }

    // Ensure LAN mode always has a non-empty access token.
    if (next.allowLan && next.token.isEmpty) {
      _config = next.copyWith(token: WebUiConfig.generateToken());
    }

    final needRestart =
        _http == null ||
        prev.port != _config.port ||
        prev.allowLan != _config.allowLan;
    if (needRestart) {
      await _start(_config.port, _config.allowLan);
    } else {
      onStatusChanged?.call();
    }
  }

  Future<void> _start(int port, bool allowLan) async {
    await stop(notify: false);
    _error = null;
    _resolvedWebDir = _findWebDir();
    _lanAddresses = await _discoverLanIps();
    try {
      final addr = allowLan
          ? InternetAddress.anyIPv4
          : InternetAddress.loopbackIPv4;
      final server = await HttpServer.bind(addr, port);
      _http = server;
      if (!_listeningState) {
        app.addListener(_onAppStateChanged);
        _listeningState = true;
      }
      _posBroadcast = Timer.periodic(const Duration(milliseconds: 500), (_) {
        if (_wsClients.isEmpty || !app.playing) return;
        _broadcast({
          'type': 'position',
          'posMs': (app.pos.value * 1000).round(),
          'durMs': (app.playbackDuration * 1000).round(),
          'playing': app.playing,
        });
      });
      server.listen(
        _handleHttp,
        onError: (Object e) {
          _error = '$e';
          onStatusChanged?.call();
        },
      );
      onStatusChanged?.call();
    } catch (e) {
      _error = '$e';
      onStatusChanged?.call();
    }
  }

  Future<void> stop({bool notify = true}) async {
    _posBroadcast?.cancel();
    _posBroadcast = null;
    if (_listeningState) {
      app.removeListener(_onAppStateChanged);
      _listeningState = false;
    }
    for (final ws in _wsClients.toList()) {
      try {
        await ws.close();
      } catch (_) {}
    }
    _wsClients.clear();
    final h = _http;
    _http = null;
    if (h != null) {
      await h.close(force: true);
    }
    if (notify) onStatusChanged?.call();
  }

  void _onAppStateChanged() {
    if (_wsClients.isEmpty) return;
    _broadcast({'type': 'state', 'data': _playbackSnapshot()});
  }

  void _broadcast(Map<String, Object?> payload) {
    final text = jsonEncode(payload);
    for (final ws in _wsClients.toList()) {
      try {
        ws.add(text);
      } catch (_) {
        _wsClients.remove(ws);
      }
    }
  }

  String? _findWebDir() {
    if (webDirOverride != null) {
      final d = Directory(webDirOverride!);
      if (File(p.join(d.path, 'index.html')).existsSync()) return d.path;
    }
    final exeDir = p.dirname(Platform.resolvedExecutable);
    final candidates = [
      p.join(Directory.current.path, 'build', 'web'),
      p.join(exeDir, 'webui'),
      // macOS .app/Contents/MacOS/../Resources/webui
      p.normalize(p.join(exeDir, '..', 'Resources', 'webui')),
      p.join(exeDir, 'data', 'flutter_assets', 'webui'),
    ];
    for (final c in candidates) {
      if (File(p.join(c, 'index.html')).existsSync()) return c;
    }
    return null;
  }

  static Future<List<String>> _discoverLanIps() async {
    try {
      final ifaces = await NetworkInterface.list(
        type: InternetAddressType.IPv4,
        includeLoopback: false,
      );
      final ips = <String>[];
      for (final iface in ifaces) {
        for (final addr in iface.addresses) {
          final ip = addr.address;
          if (!ip.startsWith('169.254.') && !ips.contains(ip)) {
            ips.add(ip);
          }
        }
      }
      return ips;
    } catch (_) {
      return const [];
    }
  }

  bool _isLoopback(HttpRequest req) {
    final remote = req.connectionInfo?.remoteAddress;
    if (remote == null) return false;
    return remote.isLoopback ||
        remote.address == '127.0.0.1' ||
        remote.address == '::1';
  }

  bool _checkAuth(HttpRequest req) {
    final token = _config.token;
    if (token.isEmpty) return true;
    // Loopback is trusted on the local machine.
    if (_isLoopback(req)) return true;

    final q = req.uri.queryParameters['token'];
    if (q != null && _constEq(q, token)) return true;

    final auth = req.headers.value(HttpHeaders.authorizationHeader) ?? '';
    if (auth.startsWith('Bearer ') && _constEq(auth.substring(7), token)) {
      return true;
    }

    for (final c in req.cookies) {
      if (c.name == 'ypm_token' && _constEq(c.value, token)) return true;
    }
    return false;
  }

  static bool _constEq(String a, String b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a.codeUnitAt(i) ^ b.codeUnitAt(i);
    }
    return diff == 0;
  }

  Future<void> _handleHttp(HttpRequest req) async {
    try {
      // Allow ?token=... to exchange for an HttpOnly cookie on initial load.
      final qToken = req.uri.queryParameters['token'];
      if (qToken != null &&
          _config.token.isNotEmpty &&
          _constEq(qToken, _config.token)) {
        req.response.cookies.add(
          Cookie('ypm_token', _config.token)
            ..httpOnly = true
            ..path = '/'
            ..sameSite = SameSite.lax,
        );
        if (req.uri.path == '/' || req.uri.path.isEmpty) {
          req.response.statusCode = HttpStatus.found;
          req.response.headers.set(HttpHeaders.locationHeader, '/');
          await req.response.close();
          return;
        }
      }

      if (!_checkAuth(req)) {
        if (req.uri.path.startsWith('/api/')) {
          await _sendJson(req, {'error': 'Unauthorized'}, status: 401);
        } else {
          req.response.statusCode = HttpStatus.unauthorized;
          req.response.headers.contentType = ContentType.html;
          req.response.write(_unauthorizedHtml());
          await req.response.close();
        }
        return;
      }

      final path = req.uri.path;
      if (path == '/api/ws') {
        await _handleWs(req);
        return;
      }
      if (path == '/api/bootstrap' && req.method == 'GET') {
        await _sendJson(req, _bootstrapPayload());
        return;
      }
      if (path == '/api/stream' && req.method == 'GET') {
        await _handleStreamProxy(req);
        return;
      }
      if (path == '/api/cover' && req.method == 'GET') {
        await _handleCoverProxy(req);
        return;
      }
      if (path.startsWith('/api/source/') && req.method == 'POST') {
        await _handleSourceOp(req);
        return;
      }
      if (path.startsWith('/api/remote/') && req.method == 'POST') {
        await _handleRemoteControl(req);
        return;
      }

      await _handleStatic(req);
    } catch (e) {
      try {
        await _sendJson(req, {'error': '$e'}, status: 500);
      } catch (_) {}
    }
  }

  Future<void> _handleWs(HttpRequest req) async {
    final ws = await WebSocketTransformer.upgrade(req);
    _wsClients.add(ws);
    onStatusChanged?.call();
    ws.add(jsonEncode({'type': 'state', 'data': _playbackSnapshot()}));
    ws.listen(
      (_) {},
      onDone: () {
        _wsClients.remove(ws);
        onStatusChanged?.call();
      },
      onError: (_) {
        _wsClients.remove(ws);
        onStatusChanged?.call();
      },
    );
  }

  Map<String, Object?> _bootstrapPayload() {
    final sources = <Map<String, Object?>>[];
    for (final s in app.sources.all) {
      sources.add({
        'id': s.id,
        'info': sourceInfoToJson(s.info),
        'ops': s.ops.toList(),
      });
    }
    return {
      'version': appVersion,
      'sourceId': app.sourceId,
      'sources': sources,
      'lang': app.lang,
      'isDark': app.isDark,
      'swatch': app.swatch,
      'playback': _playbackSnapshot(),
    };
  }

  Map<String, Object?> _playbackSnapshot() {
    final cur = app.track;
    return {
      'playing': app.playing,
      'posMs': (app.pos.value * 1000).round(),
      'durMs': (app.playbackDuration * 1000).round(),
      'volume': app.volume,
      'muted': app.muted,
      'shuffle': app.shuffle,
      'loopMode': app.repeatMode.name,
      'index': app.index,
      'queueName': app.queueName,
      'sourceId': app.sourceId,
      'track': cur.ref?.toJson(),
      'queue': [
        for (final t in app.queue)
          if (t.ref != null) t.ref!.toJson(),
      ],
    };
  }

  Future<void> _handleSourceOp(HttpRequest req) async {
    final parts = req.uri.path
        .substring('/api/source/'.length)
        .split('/')
        .where((s) => s.isNotEmpty)
        .toList();
    if (parts.length < 2) {
      await _sendJson(req, {'error': 'Invalid source op path'}, status: 400);
      return;
    }
    final sourceId = Uri.decodeComponent(parts[0]);
    final op = Uri.decodeComponent(parts[1]);
    final s = app.sources[sourceId];
    if (s == null) {
      await _sendJson(req, {
        'error': 'Source not found: $sourceId',
      }, status: 404);
      return;
    }

    final bodyText = await utf8.decoder.bind(req).join();
    final args = bodyText.trim().isEmpty
        ? const <String, dynamic>{}
        : (jsonDecode(bodyText) as Map).cast<String, dynamic>();

    try {
      final result = await _dispatchSourceOp(s, op, args);
      await _sendJson(req, {'ok': true, 'data': result});
    } on SourceError catch (e) {
      await _sendJson(req, {
        'ok': false,
        'kind': e.kind.name,
        'reason': e.reason,
      }, status: 422);
    } catch (e) {
      await _sendJson(req, {'ok': false, 'error': '$e'}, status: 500);
    }
  }

  Future<Object?> _dispatchSourceOp(
    Source s,
    String op,
    Map<String, dynamic> args,
  ) async {
    m.SearchKind parseKind(Object? raw) => m.SearchKind.values.firstWhere(
      (k) => k.name == raw,
      orElse: () => m.SearchKind.tracks,
    );

    switch (op) {
      case Op.account:
        final a = await s.account();
        return a == null ? null : accountToJson(a);
      case Op.profile:
        return profileToJson(await s.profile());
      case Op.home:
        return browseToJson(await s.home());
      case Op.browse:
        return browseToJson(await s.browse('${args['page'] ?? ''}'));
      case Op.search:
        return searchResultToJson(
          await s.search(
            '${args['query'] ?? ''}',
            parseKind(args['kind']),
            offset: (args['offset'] as num?)?.toInt() ?? 0,
          ),
        );
      case Op.suggest:
        return await s.suggest('${args['query'] ?? ''}');
      case Op.hotSearches:
        return [for (final h in await s.hotSearches()) hotSearchToJson(h)];
      case Op.library:
        return searchResultToJson(
          await s.library(
            parseKind(args['kind']),
            offset: (args['offset'] as num?)?.toInt() ?? 0,
          ),
        );
      case Op.recent:
        return [for (final t in await s.recent()) t.toJson()];
      case Op.played:
        if (args['track'] is Map) {
          await s.played(
            m.Track.fromJson((args['track'] as Map).cast<String, dynamic>()),
          );
        }
        return null;
      case Op.liked:
        return trackPageToJson(
          await s.liked(offset: (args['offset'] as num?)?.toInt() ?? 0),
        );
      case Op.isLiked:
        final ids = [for (final x in (args['ids'] as List? ?? const [])) '$x'];
        return await s.isLiked(ids);
      case Op.like:
        await s.like('${args['id'] ?? ''}', args['on'] == true);
        return null;
      case Op.album:
        return albumPageToJson(await s.album('${args['id'] ?? ''}'));
      case Op.artist:
        return artistPageToJson(await s.artist('${args['id'] ?? ''}'));
      case Op.saveAlbum:
        await s.saveAlbum('${args['id'] ?? ''}', args['on'] == true);
        return null;
      case Op.followArtist:
        await s.followArtist('${args['id'] ?? ''}', args['on'] == true);
        return null;
      case Op.savedAlbums:
        return [
          for (final a in await s.savedAlbums(
            offset: (args['offset'] as num?)?.toInt() ?? 0,
          ))
            a.toJson(),
        ];
      case Op.playlists:
        return [for (final p in await s.playlists()) playlistToJson(p)];
      case Op.playlist:
        return playlistToJson(await s.playlist('${args['id'] ?? ''}'));
      case Op.savePlaylist:
        await s.savePlaylist('${args['id'] ?? ''}', args['on'] == true);
        return null;
      case Op.createPlaylist:
        return playlistToJson(await s.createPlaylist('${args['name'] ?? ''}'));
      case Op.renamePlaylist:
        await s.renamePlaylist('${args['id'] ?? ''}', '${args['name'] ?? ''}');
        return null;
      case Op.deletePlaylist:
        await s.deletePlaylist('${args['id'] ?? ''}');
        return null;
      case Op.addToPlaylist:
        await s.addToPlaylist('${args['id'] ?? ''}', [
          for (final x in (args['trackIds'] as List? ?? const [])) '$x',
        ]);
        return null;
      case Op.removeFromPlaylist:
        await s.removeFromPlaylist('${args['id'] ?? ''}', [
          for (final x in (args['trackIds'] as List? ?? const [])) '$x',
        ]);
        return null;
      case Op.movePlaylistTrack:
        await s.movePlaylistTrack(
          '${args['id'] ?? ''}',
          (args['from'] as num?)?.toInt() ?? 0,
          (args['to'] as num?)?.toInt() ?? 0,
        );
        return null;
      case Op.lyrics:
        return lyricsToJson(await s.lyrics('${args['id'] ?? ''}'));
      case Op.similar:
        return [
          for (final t in await s.similar('${args['id'] ?? ''}')) t.toJson(),
        ];
      case Op.station:
        return trackPageToJson(
          await s.station('${args['id'] ?? ''}', seed: '${args['seed'] ?? ''}'),
        );
      case Op.dislike:
        await s.dislike(
          '${args['id'] ?? ''}',
          station: '${args['station'] ?? ''}',
        );
        return null;
      case Op.comments:
        return commentPageToJson(
          await s.comments(
            '${args['id'] ?? ''}',
            sort: '${args['sort'] ?? 'hot'}',
            offset: (args['offset'] as num?)?.toInt() ?? 0,
          ),
        );
      case Op.postComment:
        final c = await s.postComment(
          '${args['id'] ?? ''}',
          '${args['text'] ?? ''}',
          replyTo: '${args['replyTo'] ?? ''}',
        );
        return c == null ? null : commentToJson(c);
      case Op.likeComment:
        await s.likeComment(
          '${args['id'] ?? ''}',
          '${args['commentId'] ?? ''}',
          args['on'] == true,
        );
        return null;
      case Op.trackMenu:
        final t = m.Track.fromJson(
          (args['track'] as Map).cast<String, dynamic>(),
        );
        return trackMenuToJson(
          await s.trackMenu(t, playlist: '${args['playlist'] ?? ''}'),
        );
      case Op.menuAction:
        final t = m.Track.fromJson(
          (args['track'] as Map).cast<String, dynamic>(),
        );
        return menuResultToJson(
          await s.menuAction(
            '${args['id'] ?? ''}',
            t,
            playlist: '${args['playlist'] ?? ''}',
          ),
        );
      default:
        throw SourceError(SourceErrorKind.unsupported, 'Unsupported op: $op');
    }
  }

  Future<void> _handleStreamProxy(HttpRequest req) async {
    final sourceId = req.uri.queryParameters['source'] ?? '';
    final trackId = req.uri.queryParameters['id'] ?? '';
    final quality = req.uri.queryParameters['quality'] ?? 'high';
    final s = app.sources[sourceId];
    if (s == null || trackId.isEmpty) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }

    final stream = await s.stream(trackId, quality: quality);
    final url = stream.url;
    if (url.isEmpty) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }

    // Local file (file:// or absolute path)
    if (url.startsWith('file://') || !url.contains('://')) {
      final path = url.startsWith('file://')
          ? Uri.parse(url).toFilePath()
          : url;
      await _serveFileWithRange(req, File(path), _audioMime(stream.type, path));
      return;
    }

    // Remote HTTP(S) audio stream: proxy with Range & custom headers
    final client = HttpClient()..userAgent = 'YesPlayMusic';
    final proxy = systemProxy();
    if (proxy != null) client.findProxy = proxy.findProxy;
    try {
      final upstreamReq = await client.getUrl(Uri.parse(url));
      stream.headers.forEach((k, v) => upstreamReq.headers.set(k, v));
      final range = req.headers.value(HttpHeaders.rangeHeader);
      if (range != null) {
        upstreamReq.headers.set(HttpHeaders.rangeHeader, range);
      }
      final upstreamRes = await upstreamReq.close();
      req.response.statusCode = upstreamRes.statusCode;
      req.response.headers.set(
        HttpHeaders.contentTypeHeader,
        upstreamRes.headers.value(HttpHeaders.contentTypeHeader) ??
            _audioMime(stream.type, url),
      );
      req.response.headers.set(HttpHeaders.acceptRangesHeader, 'bytes');
      final contentRange = upstreamRes.headers.value(
        HttpHeaders.contentRangeHeader,
      );
      if (contentRange != null) {
        req.response.headers.set(HttpHeaders.contentRangeHeader, contentRange);
      }
      if (upstreamRes.contentLength >= 0) {
        req.response.contentLength = upstreamRes.contentLength;
      }
      await upstreamRes.pipe(req.response);
    } finally {
      client.close(force: true);
    }
  }

  Future<void> _serveFileWithRange(
    HttpRequest req,
    File file,
    String mime,
  ) async {
    if (!await file.exists()) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }
    final total = await file.length();
    final rangeHeader = req.headers.value(HttpHeaders.rangeHeader);
    req.response.headers.set(HttpHeaders.contentTypeHeader, mime);
    req.response.headers.set(HttpHeaders.acceptRangesHeader, 'bytes');

    if (rangeHeader != null && rangeHeader.startsWith('bytes=')) {
      final spec = rangeHeader.substring('bytes='.length).split(',').first;
      final parts = spec.split('-');
      final start = int.tryParse(parts[0]) ?? 0;
      final end = (parts.length > 1 && parts[1].isNotEmpty)
          ? (int.tryParse(parts[1]) ?? (total - 1))
          : (total - 1);
      final clampedStart = start.clamp(0, total - 1);
      final clampedEnd = end.clamp(clampedStart, total - 1);
      final len = clampedEnd - clampedStart + 1;

      req.response.statusCode = HttpStatus.partialContent;
      req.response.headers.set(
        HttpHeaders.contentRangeHeader,
        'bytes $clampedStart-$clampedEnd/$total',
      );
      req.response.contentLength = len;
      await file.openRead(clampedStart, clampedEnd + 1).pipe(req.response);
      return;
    }

    req.response.statusCode = HttpStatus.ok;
    req.response.contentLength = total;
    await file.openRead().pipe(req.response);
  }

  Future<void> _handleCoverProxy(HttpRequest req) async {
    final raw = req.uri.queryParameters['url'] ?? '';
    if (raw.isEmpty) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }
    if (raw.startsWith('http://') || raw.startsWith('https://')) {
      final bytes = await ImageDiskCache.instance.bytes(raw);
      if (bytes.isEmpty) {
        req.response.statusCode = HttpStatus.notFound;
        await req.response.close();
        return;
      }
      req.response.headers.set(
        HttpHeaders.contentTypeHeader,
        _guessImageMime(bytes),
      );
      req.response.headers.set(
        HttpHeaders.cacheControlHeader,
        'public, max-age=86400',
      );
      req.response.add(bytes);
      await req.response.close();
      return;
    }

    final filePath = raw.startsWith('file://')
        ? Uri.parse(raw).toFilePath()
        : raw;
    final file = File(filePath);
    if (!await file.exists()) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }
    final bytes = await file.readAsBytes();
    req.response.headers.set(
      HttpHeaders.contentTypeHeader,
      _guessImageMime(bytes),
    );
    req.response.headers.set(
      HttpHeaders.cacheControlHeader,
      'public, max-age=86400',
    );
    req.response.add(bytes);
    await req.response.close();
  }

  Future<void> _handleRemoteControl(HttpRequest req) async {
    final action = req.uri.path.substring('/api/remote/'.length);
    final bodyText = await utf8.decoder.bind(req).join();
    final args = bodyText.trim().isEmpty
        ? const <String, dynamic>{}
        : (jsonDecode(bodyText) as Map).cast<String, dynamic>();

    switch (action) {
      case 'play':
        app.play();
      case 'pause':
        app.pause();
      case 'toggle':
        app.togglePlay();
      case 'next':
        app.next();
      case 'prev':
        app.prev();
      case 'seek':
        final sec = (args['seconds'] as num?)?.toDouble() ?? 0;
        app.seekTo(sec);
      case 'volume':
        final v = (args['volume'] as num?)?.toDouble() ?? 1.0;
        app.setVolume(v.clamp(0.0, 1.0));
      case 'mute':
        app.toggleMute();
      case 'shuffle':
        app.toggleShuffle();
      case 'loop':
        final modeName = args['mode'] as String?;
        if (modeName != null) {
          final mode = LoopMode.values.firstWhere(
            (m) => m.name == modeName,
            orElse: () => LoopMode.off,
          );
          app.setLoopMode(mode);
        } else {
          app.toggleRepeat();
        }
      case 'playTrack':
        if (args['track'] is Map) {
          final t = m.Track.fromJson(
            (args['track'] as Map).cast<String, dynamic>(),
          );
          app.playTrack(ui_data.Track.of(t));
        }
      case 'playList':
        final rawList = args['tracks'] as List? ?? const [];
        final tracks = [
          for (final x in rawList)
            if (x is Map)
              ui_data.Track.of(m.Track.fromJson(x.cast<String, dynamic>())),
        ];
        final startIndex = (args['index'] as num?)?.toInt() ?? 0;
        final name = args['name'] as String? ?? '';
        if (tracks.isNotEmpty) {
          app.playList(tracks, start: startIndex, name: name);
        }
      case 'playQueueAt':
        final idx = (args['index'] as num?)?.toInt() ?? 0;
        if (idx >= 0 && idx < app.queue.length) {
          app.playQueueAt(idx);
        }
      case 'removeQueueAt':
        final idx = (args['index'] as num?)?.toInt() ?? -1;
        if (idx >= 0 && idx < app.queue.length) {
          app.removeQueueAt(idx);
        }
      case 'clearQueue':
        app.clearQueue();
      default:
        await _sendJson(req, {'error': 'Unknown action: $action'}, status: 400);
        return;
    }

    await _sendJson(req, {'ok': true, 'playback': _playbackSnapshot()});
  }

  Future<void> _handleStatic(HttpRequest req) async {
    final webDir = _resolvedWebDir ?? _findWebDir();
    if (webDir == null) {
      req.response.statusCode = HttpStatus.serviceUnavailable;
      req.response.headers.contentType = ContentType.html;
      req.response.write(_missingBundleHtml());
      await req.response.close();
      return;
    }

    var rel = req.uri.path;
    if (rel.startsWith('/')) rel = rel.substring(1);
    if (rel.isEmpty) rel = 'index.html';

    final resolved = p.normalize(p.join(webDir, rel));
    if (!p.isWithin(webDir, resolved) && resolved != webDir) {
      req.response.statusCode = HttpStatus.forbidden;
      await req.response.close();
      return;
    }

    var file = File(resolved);
    if (!await file.exists()) {
      // SPA fallback for Flutter client-side routes
      file = File(p.join(webDir, 'index.html'));
    }
    if (!await file.exists()) {
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
      return;
    }

    req.response.headers.set(
      HttpHeaders.contentTypeHeader,
      _staticMime(file.path),
    );
    await file.openRead().pipe(req.response);
  }

  Future<void> _sendJson(
    HttpRequest req,
    Object? body, {
    int status = HttpStatus.ok,
  }) async {
    req.response.statusCode = status;
    req.response.headers.contentType = ContentType.json;
    req.response.write(jsonEncode(body));
    await req.response.close();
  }

  static String _audioMime(String type, String path) {
    final ext = type.isNotEmpty
        ? type.toLowerCase()
        : p.extension(path).replaceFirst('.', '').toLowerCase();
    return switch (ext) {
      'mp3' => 'audio/mpeg',
      'flac' => 'audio/flac',
      'm4a' || 'mp4' || 'aac' => 'audio/mp4',
      'ogg' || 'oga' => 'audio/ogg',
      'opus' => 'audio/opus',
      'wav' => 'audio/wav',
      'webm' => 'audio/webm',
      _ => 'application/octet-stream',
    };
  }

  static String _guessImageMime(List<int> b) {
    if (b.length >= 4 && b[0] == 0x89 && b[1] == 0x50) return 'image/png';
    if (b.length >= 12 &&
        b[0] == 0x52 &&
        b[1] == 0x49 &&
        b[8] == 0x57 &&
        b[9] == 0x45) {
      return 'image/webp';
    }
    if (b.length >= 3 && b[0] == 0x47 && b[1] == 0x49) return 'image/gif';
    return 'image/jpeg';
  }

  static String _staticMime(String filePath) {
    return switch (p.extension(filePath).toLowerCase()) {
      '.html' => 'text/html; charset=utf-8',
      '.js' || '.mjs' => 'application/javascript; charset=utf-8',
      '.css' => 'text/css; charset=utf-8',
      '.json' => 'application/json; charset=utf-8',
      '.wasm' => 'application/wasm',
      '.svg' => 'image/svg+xml',
      '.png' => 'image/png',
      '.jpg' || '.jpeg' => 'image/jpeg',
      '.webp' => 'image/webp',
      '.ico' => 'image/x-icon',
      '.ttf' => 'font/ttf',
      '.otf' => 'font/otf',
      '.woff2' => 'font/woff2',
      _ => 'application/octet-stream',
    };
  }

  static String _unauthorizedHtml() => '''
<!doctype html>
<html><head><meta charset="utf-8"><title>YesPlayMusic WebUI</title>
<style>body{font-family:system-ui,sans-serif;background:#111;color:#eee;display:flex;align-items:center;justify-content:center;height:100vh;margin:0}
.box{background:#1c1c1e;padding:28px;border-radius:14px;max-width:360px;width:90%}
input{width:100%;padding:10px;border-radius:8px;border:1px solid #333;background:#111;color:#fff;margin:12px 0;box-sizing:border-box}
button{width:100%;padding:10px;border-radius:8px;border:0;background:#335eea;color:#fff;font-weight:600;cursor:pointer}</style></head>
<body><div class="box"><h3>YesPlayMusic WebUI</h3><p>Enter the access token shown in desktop Settings → WebUI.</p>
<form method="GET" action="/"><input name="token" placeholder="Access token" autofocus/><button type="submit">Connect</button></form></div></body></html>
''';

  static String _missingBundleHtml() => '''
<!doctype html>
<html><head><meta charset="utf-8"><title>YesPlayMusic WebUI</title>
<style>body{font-family:system-ui,sans-serif;background:#111;color:#eee;display:flex;align-items:center;justify-content:center;height:100vh;margin:0}
.box{background:#1c1c1e;padding:28px;border-radius:14px;max-width:460px;width:90%}code{background:#2c2c2e;padding:2px 6px;border-radius:4px}</style></head>
<body><div class="box"><h3>WebUI bundle not found</h3>
<p>Build the Flutter Web bundle with <code>flutter build web -t lib/main_web.dart</code> so <code>build/web/index.html</code> is available.</p></div></body></html>
''';
}
