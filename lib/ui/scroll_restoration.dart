// In-memory scroll-position restoration for the app's custom page stack.
//
// The store is deliberately session-only: it is owned by AppState and is never
// written to prefs.json. Keys are hierarchical, URI-encoded parts joined by |.

import 'dart:collection';

import 'package:flutter/widgets.dart';

/// Encodes restoration key parts so user-controlled text (queries, titles and
/// entity ids) cannot accidentally change the key hierarchy.
String scrollRestoreKey(Iterable<Object?> parts) =>
    parts.map((part) => Uri.encodeComponent('$part')).join('|');

/// A small LRU store for scroll offsets and the bits of page UI state needed
/// to recreate the same scrollable content (for example a Discover filter).
class ScrollRestorationStore {
  ScrollRestorationStore({this.maxEntries = 256});

  /// Maximum entries in each of the offset and page-state maps. Entries are
  /// cheap primitives/objects, so even both maps full are only a few dozen KB.
  final int maxEntries;

  final LinkedHashMap<String, double> _offsets = LinkedHashMap();
  final LinkedHashMap<String, Object> _values = LinkedHashMap();

  double? offset(String key) {
    final value = _offsets.remove(key);
    if (value == null) return null;
    _offsets[key] = value;
    return value;
  }

  void writeOffset(String key, double value) {
    if (!value.isFinite || maxEntries <= 0) return;
    _offsets.remove(key);
    _offsets[key] = value < 0 ? 0 : value;
    while (_offsets.length > maxEntries) {
      _offsets.remove(_offsets.keys.first);
    }
  }

  Object? value(String key) {
    final value = _values.remove(key);
    if (value == null) return null;
    _values[key] = value;
    return value;
  }

  void writeValue(String key, Object value) {
    if (maxEntries <= 0) return;
    _values.remove(key);
    _values[key] = value;
    while (_values.length > maxEntries) {
      _values.remove(_values.keys.first);
    }
  }

  @visibleForTesting
  int get size => _offsets.length + _values.length;
}

/// A ScrollController that continuously saves its offset under a restoration
/// key and reapplies the saved offset after layout when the key (or content
/// token) is shown again.
///
/// Capture is suspended while a restore is pending. This prevents an initial
/// scroll correction or a short skeleton layout from overwriting a larger
/// offset before asynchronously loaded content has a chance to lay out.
class RestoredScrollController extends ScrollController {
  RestoredScrollController({
    required this.store,
    required String restorationKey,
    Object? token,
  }) : _restorationKey = restorationKey,
       _restoreToken = token,
       super(initialScrollOffset: store.offset(restorationKey) ?? 0) {
    addListener(_capture);
    _scheduleRestore();
  }

  final ScrollRestorationStore store;
  String _restorationKey;
  Object? _restoreToken;
  bool _captureSuspended = true;
  bool _restoreQueued = false;
  bool _applyingRestore = false;
  double? _restoredPixels;
  bool _disposed = false;
  int _restoreAttempts = 0;
  int _captureGeneration = 0;

  static const _maxRestoreAttempts = 3;

  String get restorationKey => _restorationKey;

  /// Points the controller at [restorationKey]. A key with no saved offset
  /// returns to the top, which keeps positions from leaking across tabs,
  /// queries, sort orders or detail-page entities.
  void retune(String restorationKey, {Object? restoreToken}) {
    if (restorationKey == _restorationKey && restoreToken == _restoreToken) {
      return;
    }
    _restorationKey = restorationKey;
    _restoreToken = restoreToken;
    _captureSuspended = true;
    _restoreAttempts = 0;
    _captureGeneration++;
    _scheduleRestore();
  }

  /// Applies the stored offset again, used when asynchronously loaded content
  /// has just replaced a shorter placeholder for the same restoration key.
  void restoreAgain() {
    _captureSuspended = true;
    _restoreAttempts = 0;
    _captureGeneration++;
    _scheduleRestore();
  }

  void _capture() {
    if (!hasClients || _applyingRestore) return;
    if (_captureSuspended) {
      final saved = store.offset(_restorationKey);
      if (saved != null &&
          (position.pixels - saved).abs() > 0.5 &&
          position.hasContentDimensions &&
          position.maxScrollExtent >= saved) {
        _scheduleRestore();
      }
      return;
    }
    final pixels = position.pixels;
    final restored = _restoredPixels;
    if (restored != null && (pixels - restored).abs() <= 0.5) {
      _restoredPixels = null;
      return;
    }
    store.writeOffset(_restorationKey, pixels);
  }

  void _scheduleRestore() {
    if (_restoreQueued || _disposed) return;
    _restoreQueued = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _restoreQueued = false;
      if (_disposed) return;
      _applyRestore();
    });
  }

  void _enableCapture() {
    final generation = _captureGeneration;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_disposed && generation == _captureGeneration) {
        _captureSuspended = false;
      }
    });
  }

  void _applyRestore() {
    if (!hasClients) {
      if (++_restoreAttempts < _maxRestoreAttempts) {
        _scheduleRestore();
      } else {
        _enableCapture();
      }
      return;
    }
    final metrics = position;
    if (!metrics.hasContentDimensions) {
      if (++_restoreAttempts < _maxRestoreAttempts) {
        _scheduleRestore();
      } else {
        _enableCapture();
      }
      return;
    }
    final saved = store.offset(_restorationKey) ?? 0;
    final target = saved
        .clamp(metrics.minScrollExtent, metrics.maxScrollExtent)
        .toDouble();
    _restoredPixels = null;
    _applyingRestore = true;
    try {
      if ((metrics.pixels - target).abs() > 0.5) {
        _restoredPixels = target;
        jumpTo(target);
      }
    } finally {
      _applyingRestore = false;
    }
    if (saved > metrics.maxScrollExtent + 0.5 &&
        ++_restoreAttempts < _maxRestoreAttempts) {
      _scheduleRestore();
    } else {
      _enableCapture();
    }
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

/// SingleChildScrollView with an owned [RestoredScrollController]. Use this
/// for simple page scrollables; lazy lists and grids can use the controller
/// directly so their builder options stay unchanged.
class RestoredSingleChildScrollView extends StatefulWidget {
  const RestoredSingleChildScrollView({
    super.key,
    required this.store,
    required this.restorationKey,
    required this.child,
    this.restoreToken,
    this.scrollDirection = Axis.vertical,
    this.padding,
    this.physics,
  });

  final ScrollRestorationStore store;
  final String restorationKey;
  final Object? restoreToken;
  final Axis scrollDirection;
  final EdgeInsetsGeometry? padding;
  final ScrollPhysics? physics;
  final Widget child;

  @override
  State<RestoredSingleChildScrollView> createState() =>
      _RestoredSingleChildScrollViewState();
}

class _RestoredSingleChildScrollViewState
    extends State<RestoredSingleChildScrollView> {
  late final RestoredScrollController _controller;

  @override
  void initState() {
    super.initState();
    _controller = RestoredScrollController(
      store: widget.store,
      restorationKey: widget.restorationKey,
      token: widget.restoreToken,
    );
  }

  @override
  void didUpdateWidget(RestoredSingleChildScrollView oldWidget) {
    super.didUpdateWidget(oldWidget);
    _controller.retune(
      widget.restorationKey,
      restoreToken: widget.restoreToken,
    );
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => SingleChildScrollView(
    controller: _controller,
    scrollDirection: widget.scrollDirection,
    padding: widget.padding,
    physics: widget.physics,
    child: widget.child,
  );
}
