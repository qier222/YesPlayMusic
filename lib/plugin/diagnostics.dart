import 'dart:convert';

import 'package:flutter/foundation.dart';

enum PluginDiagnosticKind { console, lifecycle, call }

class PluginCallTrace {
  const PluginCallTrace({
    required this.op,
    required this.startedAt,
    required this.duration,
    required this.success,
    this.error = '',
    this.detail = '',
  });

  final String op;
  final DateTime startedAt;
  final Duration duration;
  final bool success;
  final String error, detail;
}

class PluginDiagnosticEntry {
  PluginDiagnosticEntry({
    required this.at,
    required this.kind,
    required this.message,
    this.level = '',
    this.event = '',
    this.op = '',
    this.duration,
    this.success,
    this.detail = '',
  });

  DateTime at;
  final PluginDiagnosticKind kind;
  final String level, event, op;
  Duration? duration;
  final bool? success;
  String message, detail;
  int repeat = 1;

  bool sameAs(PluginDiagnosticEntry other) =>
      kind == other.kind &&
      level == other.level &&
      event == other.event &&
      op == other.op &&
      success == other.success &&
      message == other.message &&
      detail == other.detail;

  int get bytes =>
      utf8.encode(message).length +
      utf8.encode(detail).length +
      utf8.encode(level).length +
      utf8.encode(event).length +
      utf8.encode(op).length +
      48;
}

class PluginDiagnostics extends ChangeNotifier {
  PluginDiagnostics({
    this.maxEntries = 300,
    this.maxBytes = 256 << 10,
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;

  final int maxEntries, maxBytes;
  final DateTime Function() _now;
  final List<PluginDiagnosticEntry> _entries = [];
  var _bytes = 0;

  static const maxEntryChars = 16 << 10;

  List<PluginDiagnosticEntry> get entries => List.unmodifiable(_entries);

  static String _clip(String s) =>
      s.length <= maxEntryChars ? s : '${s.substring(0, maxEntryChars)}…';

  void console(String level, String message) {
    _add(
      PluginDiagnosticEntry(
        at: _now(),
        kind: PluginDiagnosticKind.console,
        level: level,
        message: _clip(message),
      ),
    );
  }

  void lifecycle(String event, String message, {String detail = ''}) {
    _add(
      PluginDiagnosticEntry(
        at: _now(),
        kind: PluginDiagnosticKind.lifecycle,
        event: event,
        message: _clip(message),
        detail: _clip(detail),
      ),
    );
  }

  void call(PluginCallTrace trace) {
    _add(
      PluginDiagnosticEntry(
        at: trace.startedAt,
        kind: PluginDiagnosticKind.call,
        op: trace.op,
        duration: trace.duration,
        success: trace.success,
        message: _clip(trace.error),
        detail: _clip(trace.detail),
      ),
    );
  }

  void _add(PluginDiagnosticEntry entry) {
    final last = _entries.isEmpty ? null : _entries.last;
    if (last != null && last.sameAs(entry)) {
      last.repeat++;
      last.at = entry.at;
      last.duration = entry.duration ?? last.duration;
      notifyListeners();
      return;
    }
    _entries.add(entry);
    _bytes += entry.bytes;
    while (_entries.length > maxEntries ||
        (_bytes > maxBytes && _entries.length > 1)) {
      final gone = _entries.removeAt(0);
      _bytes -= gone.bytes;
    }
    notifyListeners();
  }

  void clear() {
    if (_entries.isEmpty) return;
    _entries.clear();
    _bytes = 0;
    notifyListeners();
  }

  /// Formats the buffer as a plain-text log, oldest first.
  ///
  /// Each entry starts with a header line
  /// `[time] kind/subject [ok|failed] [duration] [×repeat]`; its message and
  /// detail (stack) follow on their own lines, indented by two spaces so
  /// multi-line output stays readable and entry boundaries stay unambiguous.
  String asText(String Function(DateTime at) formatTime) {
    final out = StringBuffer();
    for (final e in _entries) {
      out.write(entryText(e, formatTime));
    }
    return out.toString();
  }

  static String entryText(
    PluginDiagnosticEntry e,
    String Function(DateTime at) formatTime,
  ) {
    final out = StringBuffer('[${formatTime(e.at)}] ');
    out.write(switch (e.kind) {
      PluginDiagnosticKind.console => 'console/${e.level}',
      PluginDiagnosticKind.lifecycle => 'lifecycle/${e.event}',
      PluginDiagnosticKind.call =>
        'call/${e.op} ${e.success == true ? 'ok' : 'failed'}',
    });
    final d = e.duration;
    if (d != null) out.write(' ${_ms(d)}');
    if (e.repeat > 1) out.write(' ×${e.repeat}');
    out.write('\n');
    void body(String s) {
      for (final line in const LineSplitter().convert(s)) {
        out.write(line.isEmpty ? '\n' : '  $line\n');
      }
    }

    if (e.message.isNotEmpty) body(e.message);
    if (e.detail.isNotEmpty && e.detail != e.message) body(e.detail);
    return out.toString();
  }

  static String _ms(Duration d) {
    final us = d.inMicroseconds;
    if (us >= 10000 || us % 1000 == 0) return '${d.inMilliseconds}ms';
    return '${(us / 1000).toStringAsFixed(1)}ms';
  }
}

class PluginDiagnosticsStore {
  final Map<String, PluginDiagnostics> _byDir = {};

  PluginDiagnostics operator [](String dir) =>
      _byDir.putIfAbsent(dir, PluginDiagnostics.new);

  PluginDiagnostics? existing(String dir) => _byDir[dir];

  void remove(String dir) {
    _byDir.remove(dir)?.dispose();
  }

  void dispose() {
    for (final d in _byDir.values) {
      d.dispose();
    }
    _byDir.clear();
  }
}
