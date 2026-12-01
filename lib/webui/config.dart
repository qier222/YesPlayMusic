// WebUI server config model: persisted in the `webui` field of prefs.json.

import 'dart:math';

class WebUiConfig {
  const WebUiConfig({
    this.enabled = false,
    this.port = defaultPort,
    this.allowLan = false,
    this.token = '',
  });

  static const int defaultPort = 27232;

  /// Whether the local WebUI HTTP/WS server is enabled.
  final bool enabled;

  /// Listening port (1024–65535).
  final int port;

  /// When false, binds to 127.0.0.1 only. When true, binds to 0.0.0.0 so
  /// devices on the same LAN can connect (protected by [token]).
  final bool allowLan;

  /// Access token used to authenticate LAN clients (and optional `?token=` URLs).
  final String token;

  String get localUrl => 'http://127.0.0.1:$port/';

  String lanUrl(String ip) {
    final base = 'http://$ip:$port/';
    if (token.isEmpty) return base;
    return '$base?token=${Uri.encodeQueryComponent(token)}';
  }

  WebUiConfig copyWith({
    bool? enabled,
    int? port,
    bool? allowLan,
    String? token,
  }) => WebUiConfig(
    enabled: enabled ?? this.enabled,
    port: (port ?? this.port).clamp(1024, 65535),
    allowLan: allowLan ?? this.allowLan,
    token: token ?? this.token,
  );

  factory WebUiConfig.fromJson(Object? raw) {
    if (raw is! Map) return const WebUiConfig();
    final portRaw = raw['port'];
    final parsedPort = portRaw is num
        ? portRaw.toInt()
        : int.tryParse('$portRaw') ?? defaultPort;
    return WebUiConfig(
      enabled: raw['enabled'] == true,
      port: parsedPort.clamp(1024, 65535),
      allowLan: raw['allowLan'] == true,
      token: raw['token'] is String ? raw['token'] as String : '',
    );
  }

  Map<String, Object?> toJson() => {
    'enabled': enabled,
    'port': port,
    'allowLan': allowLan,
    'token': token,
  };

  /// Generates a random 24-char hex token.
  static String generateToken() {
    final rng = Random.secure();
    final sb = StringBuffer();
    for (var i = 0; i < 12; i++) {
      sb.write(rng.nextInt(256).toRadixString(16).padLeft(2, '0'));
    }
    return sb.toString();
  }
}
