import 'dart:async';
import 'platform/io.dart';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:path/path.dart' as p;

import 'data.dart';
import 'playback_artwork.dart';
import 'state.dart';

/// Sends a desktop system notification when playback switches to another track.
///
/// Native handlers live in:
/// - macOS: `macos/Runner/MainFlutterWindow.swift` (`UNUserNotificationCenter`)
/// - Windows: `windows/runner/notifications.cpp` (`ToastNotificationManager`)
/// - Linux: `linux/runner/my_application.cc` (`org.freedesktop.Notifications`)
class TrackNotificationService {
  TrackNotificationService(
    this.app, {
    @visibleForTesting MethodChannel? channel,
    @visibleForTesting this.debounce = const Duration(milliseconds: 350),
    @visibleForTesting Future<String?> Function(String cover)? resolveArtwork,
    @visibleForTesting bool? supported,
  }) : _channel = channel ?? _defaultChannel,
       _resolveArtwork = resolveArtwork ?? _defaultResolveArtwork,
       _supported =
           supported ??
           (Platform.isMacOS || Platform.isWindows || Platform.isLinux);

  final AppState app;

  static const _defaultChannel = MethodChannel('yesplaymusic/notifications');
  static const notificationId = 'yesplaymusic.track_change';

  final MethodChannel _channel;
  final Duration debounce;
  final Future<String?> Function(String cover) _resolveArtwork;
  final bool _supported;

  bool _attached = false;
  String? _lastKey;
  Timer? _timer;
  int _revision = 0;

  void attach() {
    if (!_supported || _attached) return;
    _attached = true;
    // Capture the restored track so startup state restoration (or resuming that
    // same restored track) does not misfire a track-change notification.
    _lastKey = identical(app.track, Track.none) ? null : app.track.key;
    app.addListener(_onStateChanged);
  }

  void detach() {
    if (!_attached) return;
    _attached = false;
    _cancelPending();
    app.removeListener(_onStateChanged);
  }

  void _onStateChanged() {
    final t = app.track;
    if (identical(t, Track.none)) {
      _lastKey = null;
      _cancelPending();
      return;
    }
    if (!app.playing) {
      _cancelPending();
      return;
    }
    final key = t.key;
    if (key == _lastKey) return;
    _lastKey = key;
    if (!app.trackChangeNotification) {
      _cancelPending();
      return;
    }
    if (t.title.trim().isEmpty) {
      _cancelPending();
      return;
    }
    _schedule(t);
  }

  void _cancelPending() {
    _timer?.cancel();
    _timer = null;
    _revision++;
  }

  void _schedule(Track track) {
    _timer?.cancel();
    final rev = ++_revision;
    if (debounce <= Duration.zero) {
      unawaited(_deliver(track, rev));
      return;
    }
    _timer = Timer(debounce, () {
      _timer = null;
      unawaited(_deliver(track, rev));
    });
  }

  Future<void> _deliver(Track track, int rev) async {
    if (!_attached ||
        rev != _revision ||
        !app.playing ||
        !app.trackChangeNotification) {
      return;
    }
    String? artworkPath;
    if (track.cover.isNotEmpty) {
      try {
        artworkPath = await _resolveArtwork(track.cover)
            .timeout(const Duration(seconds: 2));
      } catch (_) {
        artworkPath = null;
      }
    }
    if (!_attached ||
        rev != _revision ||
        !app.playing ||
        !app.trackChangeNotification) {
      return;
    }
    final title = track.title.trim();
    if (title.isEmpty) return;
    final body = track.artist.trim();
    try {
      await _channel.invokeMethod<void>('show', {
        'id': notificationId,
        'title': title,
        'body': body,
        if (artworkPath != null && artworkPath.isNotEmpty)
          'artworkPath': artworkPath,
      });
    } catch (_) {
      // Notification failures (or missing handlers in tests) are non-fatal.
    }
  }

  static int _coverSlot = 0;

  static Future<String?> _defaultResolveArtwork(String cover) async {
    final uri = Uri.tryParse(cover);
    if (uri?.scheme != 'http' && uri?.scheme != 'https') {
      final file = uri?.scheme == 'file' ? File.fromUri(uri!) : File(cover);
      final lower = file.path.toLowerCase();
      if ((lower.endsWith('.jpg') ||
              lower.endsWith('.jpeg') ||
              lower.endsWith('.png')) &&
          await file.exists()) {
        return file.path;
      }
    }
    final bytes = await loadPlaybackArtwork(cover);
    if (bytes.isEmpty) return null;
    final ext = _isPng(bytes) ? '.png' : '.jpg';
    final slot = (_coverSlot++) & 1;
    final out = File(
      p.join(AppState.supportDir(), 'cache', 'notification_cover_$slot$ext'),
    );
    await out.parent.create(recursive: true);
    await out.writeAsBytes(bytes, flush: true);
    return out.path;
  }

  static bool _isPng(Uint8List bytes) =>
      bytes.length >= 4 &&
      bytes[0] == 0x89 &&
      bytes[1] == 0x50 &&
      bytes[2] == 0x4E &&
      bytes[3] == 0x47;
}
