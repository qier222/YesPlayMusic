import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import 'data.dart';
import 'playback_artwork.dart';
import 'state.dart';

/// Publishes Now Playing and receives media commands via MPRemoteCommandCenter
/// on macOS, System Media Transport Controls on Windows, and MPRIS on Linux.
class MediaSession {
  MediaSession(
    this.app, {
    @visibleForTesting MethodChannel? channel,
    @visibleForTesting bool? isWindows,
    @visibleForTesting bool? isMacOS,
    @visibleForTesting bool? isLinux,
  }) : _channel = channel ?? _defaultChannel,
       _isWindows = isWindows ?? Platform.isWindows,
       _isMacOS = isMacOS ?? Platform.isMacOS,
       _isLinux = isLinux ?? Platform.isLinux;
  final AppState app;

  static bool get supportsMediaKeys =>
      Platform.isMacOS || Platform.isWindows || Platform.isLinux;

  static const _defaultChannel = MethodChannel('yesplaymusic/media');
  final MethodChannel _channel;
  final bool _isWindows;
  final bool _isMacOS;
  final bool _isLinux;
  bool get _supported => _isMacOS || _isWindows || _isLinux;
  bool get _clearsWhenEmpty => _isWindows || _isLinux;
  Timer? _drift;

  // State last sent to the system; it extrapolates progress from the playback rate, so only resend on changes or when progress drifts.
  String? _key;
  String? _cover;
  int _artworkRevision = 0;
  bool? _playing;
  bool? _island;
  bool? _dockArt;
  bool? _shuffle;
  LoopMode? _repeatMode;
  bool? _liked;
  double? _volume;
  double? _duration;
  double _sentPos = 0;
  DateTime _sentAt = DateTime(0);

  void attach() {
    if (!_supported) return;
    _channel.setMethodCallHandler(_onCommand);
    app.addListener(_sync);
    // Seeking and skipping don't always notify, so check progress every second
    _drift = Timer.periodic(const Duration(seconds: 1), (_) => _sync());
    _sync();
  }

  void detach() {
    if (!_supported) return;
    _drift?.cancel();
    app.removeListener(_sync);
    _channel.setMethodCallHandler(null);
    if (_clearsWhenEmpty) {
      _resetSent();
      _send('clear');
    }
  }

  void _resetSent() {
    _key = null;
    _cover = null;
    _playing = null;
    _shuffle = null;
    _repeatMode = null;
    _liked = null;
    _volume = null;
    _duration = null;
    _artworkRevision++;
  }

  void _sync() {
    final t = app.track;
    if (_clearsWhenEmpty && identical(t, Track.none)) {
      if (_key != null) {
        _resetSent();
        _send('clear');
      }
      return;
    }
    final pos = app.position;
    final duration = app.playbackDuration;
    final expected = _playing == true
        ? _sentPos + DateTime.now().difference(_sentAt).inMilliseconds / 1000
        : _sentPos;
    final trackChanged = t.key != _key;
    final artworkChanged =
        trackChanged || ((_isWindows || _isLinux) && t.cover != _cover);
    final liked = app.isLiked;
    final volume = app.effectiveVolume;
    if (!artworkChanged &&
        app.playing == _playing &&
        app.island == _island &&
        app.dockArt == _dockArt &&
        app.shuffle == _shuffle &&
        app.repeatMode == _repeatMode &&
        (!_isWindows || liked == _liked) &&
        (!_isLinux || volume == _volume) &&
        duration == _duration &&
        (pos - expected).abs() < 1.5) {
      return;
    }
    _key = t.key;
    _cover = t.cover;
    _playing = app.playing;
    _island = app.island;
    _dockArt = app.dockArt;
    _shuffle = app.shuffle;
    _repeatMode = app.repeatMode;
    _liked = liked;
    _volume = volume;
    _duration = duration;
    _sentPos = pos;
    _sentAt = DateTime.now();
    _send('update', {
      'title': t.title,
      'artist': t.artist,
      'album': t.album,
      'duration': duration,
      'position': pos,
      'playing': app.playing,
      'shuffle': app.shuffle,
      'repeat': app.repeat,
      'repeatMode': app.repeatMode.name,
      // Dynamic Island toggle (native code in DynamicIsland.swift)
      'island': app.island,
      // macOS Dock icon as album art (native code in MainFlutterWindow.swift);
      // ignored on Windows and Linux. Sent on every sync so a changed setting
      // takes effect immediately.
      'dockArt': app.dockArt,
      if (_isLinux) 'key': t.key,
      if (_isLinux) 'volume': volume,
      if (_isWindows) 'liked': liked,
      if (_isWindows) 'artworkChanged': artworkChanged,
      if ((_isMacOS && trackChanged) || (_isLinux && artworkChanged))
        'art': _art(t.cover),
    });
    if (_isWindows && artworkChanged) {
      final revision = ++_artworkRevision;
      if (t.cover.isNotEmpty) unawaited(_loadArtwork(t.cover, revision));
    }
  }

  static String _art(String cover) =>
      cover.startsWith('http') ||
          cover.startsWith('file://') ||
          cover.startsWith('/')
      ? cover
      : '';

  Future<void> _loadArtwork(String cover, int revision) async {
    try {
      final bytes = await loadPlaybackArtwork(cover);
      if (revision == _artworkRevision) await _send('artwork', bytes);
    } catch (error) {
      if (revision == _artworkRevision) {
        debugPrint('Media artwork failed: ${error.runtimeType}');
      }
    }
  }

  Future<void> _send(String method, [Object? arguments]) async {
    try {
      await _channel.invokeMethod<void>(method, arguments);
    } catch (error) {
      if (_isWindows) debugPrint('SMTC $method failed: $error');
      if (_isLinux) debugPrint('MPRIS $method failed: $error');
    }
  }

  Future<void> _onCommand(MethodCall call) async {
    switch (call.method) {
      case 'play':
        if (!app.playing) app.togglePlay();
      case 'pause':
        if (app.playing) app.togglePlay();
      case 'stop':
        app.pause();
        app.seekTo(0);
      case 'toggle':
        app.togglePlay();
      case 'next':
        app.next(play: (call.arguments as bool?) ?? true);
      case 'previous':
        app.prev(play: (call.arguments as bool?) ?? true);
      case 'seek':
        final s = (call.arguments as num?)?.toDouble() ?? 0;
        app.seekTo(s);
      case 'shuffle':
        final target = call.arguments;
        if (target is bool) {
          if (app.shuffle != target) app.toggleShuffle();
        } else {
          app.toggleShuffle();
        }
      case 'repeat':
        final target = call.arguments;
        if (target is bool) {
          if (app.repeat != target) {
            app.setLoopMode(target ? LoopMode.all : LoopMode.off);
          }
        } else if (target is String) {
          final mode = switch (target.toLowerCase()) {
            'none' || 'off' => LoopMode.off,
            'track' || 'one' => LoopMode.one,
            'playlist' || 'all' => LoopMode.all,
            _ => null,
          };
          if (mode != null) app.setLoopMode(mode);
        } else {
          final mode = switch (target) {
            'off' => LoopMode.off,
            'all' => LoopMode.all,
            'one' => LoopMode.one,
            _ => null,
          };
          if (mode != null) {
            app.setLoopMode(mode);
          } else {
            app.toggleRepeat();
          }
        }
      case 'volume':
        final target = (call.arguments as num?)?.toDouble();
        if (target != null) {
          if (target > 0 && app.muted) app.toggleMute();
          app.setVolume(target);
        }
      case 'like':
        if (!identical(app.track, Track.none)) app.toggleLike();
      case 'openNowPlaying':
        app.openNowPlaying();
    }
    _sync();
  }
}
