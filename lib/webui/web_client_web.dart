// Browser client for communicating with the desktop WebUI server (/api/bootstrap,
// /api/remote/*, and live WebSocket /api/ws).

import 'dart:async';
import 'dart:convert';
import 'dart:js_interop';

import 'package:http/http.dart' as http;
import 'package:web/web.dart' as web;

class WebUiClient {
  WebUiClient._();
  static final instance = WebUiClient._();

  web.WebSocket? _ws;
  Timer? _reconnectTimer;
  bool _connected = false;
  bool _disposed = false;

  bool get connected => _connected;

  void Function(Map<String, dynamic> state)? _onState;
  void Function(int posMs, int durMs, bool playing)? _onPosition;
  void Function(bool connected)? _onConnection;

  Future<Map<String, dynamic>?> fetchBootstrap() async {
    try {
      final res = await http.get(Uri.parse('/api/bootstrap'));
      if (res.statusCode == 200) {
        final decoded = jsonDecode(res.body);
        if (decoded is Map) return decoded.cast<String, dynamic>();
      }
    } catch (_) {}
    return null;
  }

  void connectWs({
    required void Function(Map<String, dynamic> state) onState,
    required void Function(int posMs, int durMs, bool playing) onPosition,
    void Function(bool connected)? onConnection,
  }) {
    _onState = onState;
    _onPosition = onPosition;
    _onConnection = onConnection;
    _openWs();
  }

  void _openWs() {
    if (_disposed) return;
    _reconnectTimer?.cancel();
    try {
      final loc = web.window.location;
      final proto = loc.protocol == 'https:' ? 'wss:' : 'ws:';
      final ws = web.WebSocket('$proto//${loc.host}/api/ws');
      _ws = ws;

      ws.onopen = ((web.Event _) {
        _connected = true;
        _onConnection?.call(true);
      }).toJS;

      ws.onmessage = ((web.MessageEvent e) {
        final raw = e.data;
        if (!raw.isA<JSString>()) return;
        try {
          final msg = jsonDecode((raw as JSString).toDart);
          if (msg is! Map) return;
          final type = msg['type'];
          if (type == 'state' && msg['data'] is Map) {
            _onState?.call((msg['data'] as Map).cast<String, dynamic>());
          } else if (type == 'position') {
            _onPosition?.call(
              (msg['posMs'] as num?)?.toInt() ?? 0,
              (msg['durMs'] as num?)?.toInt() ?? 0,
              msg['playing'] == true,
            );
          }
        } catch (_) {}
      }).toJS;

      ws.onclose = ((web.CloseEvent _) {
        _connected = false;
        _onConnection?.call(false);
        _scheduleReconnect();
      }).toJS;

      ws.onerror = ((web.Event _) {
        _connected = false;
        _onConnection?.call(false);
      }).toJS;
    } catch (_) {
      _scheduleReconnect();
    }
  }

  void _scheduleReconnect() {
    if (_disposed) return;
    _reconnectTimer?.cancel();
    _reconnectTimer = Timer(const Duration(seconds: 3), _openWs);
  }

  Future<Map<String, dynamic>?> sendRemote(
    String action, [
    Map<String, Object?> args = const {},
  ]) async {
    try {
      final res = await http.post(
        Uri.parse('/api/remote/$action'),
        headers: const {'content-type': 'application/json'},
        body: jsonEncode(args),
      );
      if (res.statusCode == 200) {
        final decoded = jsonDecode(res.body);
        if (decoded is Map) return decoded.cast<String, dynamic>();
      }
    } catch (_) {}
    return null;
  }

  void dispose() {
    _disposed = true;
    _reconnectTimer?.cancel();
    _ws?.close();
    _ws = null;
  }
}
