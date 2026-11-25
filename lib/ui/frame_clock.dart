import 'dart:async';

import 'package:clock/clock.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

/// Called on every [FrameClock] tick: [now] is the clock time (the same value
/// for every listener of one tick), [dt] the seconds since the previous tick.
typedef FrameTick = void Function(Duration now, double dt);

/// A fixed-rate clock shared by small always-on animations (the playing bars).
///
/// A [Ticker] fires on every vsync (120 Hz on ProMotion) and every tick is a
/// full frame. On macOS each frame re-rasterizes the whole window (no partial
/// repaint, no raster cache under Impeller), so a 18 px indicator would cost as
/// much as animating the whole page. This clock runs at most at [interval]
/// (60 Hz) and only schedules a frame when a listener actually repaints. It
/// runs while it has listeners and the window is visible; it stops when the app
/// is hidden, minimized or paused and resumes when it is visible again.
class FrameClock {
  FrameClock({
    this.interval = const Duration(microseconds: 16667),
    Duration Function()? now,
    this.watchLifecycle = true,
  }) : _now = now ?? _stopwatch();

  static final instance = FrameClock();

  /// A monotonic stopwatch; under a zone clock (package:clock, e.g. the fake
  /// async zone of widget tests) that clock's time instead.
  static Duration Function() _stopwatch() {
    final s = Stopwatch()..start();
    return () {
      final c = clock;
      if (identical(c, const Clock())) return s.elapsed;
      return Duration(microseconds: c.now().microsecondsSinceEpoch);
    };
  }

  final Duration interval;
  final Duration Function() _now;

  /// Follow the app lifecycle (off in tests without a binding).
  final bool watchLifecycle;

  final _listeners = <FrameTick>[];
  Timer? _timer;
  Duration? _last;
  bool _visible = true;
  AppLifecycleListener? _lifecycle;

  /// Whether the periodic timer is running.
  bool get running => _timer != null;

  /// Number of subscribed listeners.
  @visibleForTesting
  int get listeners => _listeners.length;

  /// Whether the window is visible (from the app lifecycle).
  bool get visible => _visible;

  void add(FrameTick tick) {
    if (_listeners.contains(tick)) return;
    _listeners.add(tick);
    _watch();
    _sync();
  }

  void remove(FrameTick tick) {
    _listeners.remove(tick);
    _sync();
  }

  /// Applies an app lifecycle state: only [AppLifecycleState.resumed] and
  /// [AppLifecycleState.inactive] (visible but unfocused) keep the clock going.
  void lifecycle(AppLifecycleState state) {
    final v =
        state == AppLifecycleState.resumed ||
        state == AppLifecycleState.inactive;
    if (v == _visible) return;
    _visible = v;
    _sync();
  }

  /// Runs one tick now (the timer calls this; tests can too).
  @visibleForTesting
  void tick() {
    final now = _now();
    final last = _last;
    _last = now;
    final dt = last == null || now <= last
        ? interval.inMicroseconds / 1e6
        : (now - last).inMicroseconds / 1e6;
    for (final l in List.of(_listeners)) {
      if (_listeners.contains(l)) l(now, dt);
    }
  }

  void _watch() {
    if (!watchLifecycle || _lifecycle != null) return;
    try {
      _lifecycle = AppLifecycleListener(onStateChange: lifecycle);
      final s = WidgetsBinding.instance.lifecycleState;
      if (s != null) lifecycle(s);
    } catch (_) {
      // No binding (plain unit tests): assume visible
    }
  }

  void _sync() {
    final want = _listeners.isNotEmpty && _visible;
    if (want && _timer == null) {
      // The first tick after a (re)start gets one interval, not the pause.
      _last = null;
      _timer = Timer.periodic(interval, (_) => tick());
    } else if (!want && _timer != null) {
      _timer!.cancel();
      _timer = null;
    }
  }
}

/// A [ValueListenable] over [source] that only notifies when [select] gives a
/// different value: e.g. the playback position ticks 10× a second, but the
/// mini player only needs a rebuild when the shown second, the progress bar's
/// pixel or the lyric line changes.
class DistinctListenable<T> extends ChangeNotifier
    implements ValueListenable<T> {
  DistinctListenable(this.source, T Function() select)
    : _select = select,
      _value = select() {
    source.addListener(_check);
  }

  final Listenable source;
  T Function() _select;
  T _value;

  @override
  T get value => _value;

  /// Swaps the selector (e.g. the device pixel ratio changed) and re-checks.
  set select(T Function() s) {
    _select = s;
    _check();
  }

  void _check() {
    final v = _select();
    if (v == _value) return;
    _value = v;
    notifyListeners();
  }

  @override
  void dispose() {
    source.removeListener(_check);
    super.dispose();
  }
}
