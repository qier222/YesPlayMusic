import 'dart:async';

class LibraryPagePublisher<T> {
  LibraryPagePublisher({
    required this.publish,
    required this.notify,
    this.interval = const Duration(milliseconds: 150),
    this.progressive = true,
  });

  final void Function(List<T> items) publish;
  final void Function() notify;
  final Duration interval;
  final bool progressive;

  final List<T> items = [];

  Timer? _timer;
  bool _dirty = false;
  bool _published = false;
  bool _closed = false;

  void addAll(Iterable<T> page) {
    if (_closed) return;
    items.addAll(page);
    _dirty = true;
    if (!progressive) return;
    if (!_published) {
      _publish();
      return;
    }
    _timer ??= Timer(interval, () {
      _timer = null;
      flush();
    });
  }

  void flush() {
    if (_closed) return;
    _publish();
  }

  void finish({required bool publish}) {
    _timer?.cancel();
    _timer = null;
    if (publish) _publish();
    _dirty = false;
    _closed = true;
  }

  void _publish() {
    if (!_dirty) return;
    _timer?.cancel();
    _timer = null;
    _dirty = false;
    _published = true;
    publish(List.unmodifiable(items));
    notify();
  }
}
