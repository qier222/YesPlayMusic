import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/plugin/diagnostics.dart';

void main() {
  test('ring buffer caps entries and collapses consecutive duplicates', () {
    var now = DateTime.utc(2026, 1, 1, 12);
    final d = PluginDiagnostics(
      maxEntries: 3,
      maxBytes: 1 << 20,
      now: () => now,
    );

    d.console('log', 'same');
    d.console('log', 'same');
    expect(d.entries, hasLength(1));
    expect(d.entries.single.repeat, 2);

    d.lifecycle('loaded', 'Loaded');
    d.call(
      PluginCallTrace(
        op: 'search',
        startedAt: now,
        duration: const Duration(milliseconds: 12),
        success: true,
      ),
    );
    now = now.add(const Duration(seconds: 1));
    d.console('debug', 'newest');

    expect(d.entries, hasLength(3));
    expect(d.entries.first.kind, PluginDiagnosticKind.lifecycle);
    expect(d.entries.last.message, 'newest');
  });

  test('byte cap evicts older entries', () {
    final d = PluginDiagnostics(
      maxEntries: 100,
      maxBytes: 512,
      now: DateTime.now,
    );
    for (var i = 0; i < 20; i++) {
      d.console('log', 'entry-$i-${List.filled(100, 'x').join()}');
    }
    expect(d.entries.length, lessThan(20));
    expect(d.entries.first.message, isNot(contains('entry-0')));
    expect(d.entries.last.message, contains('entry-19'));
  });

  test('call entries carry only operation metadata, errors, and duration', () {
    final d = PluginDiagnostics(now: DateTime.now);
    d.call(
      PluginCallTrace(
        op: 'testConnection',
        startedAt: DateTime.utc(2026),
        duration: const Duration(milliseconds: 8),
        success: false,
        error: 'diagnostic boom',
        detail: 'at pluginFunction (index.js:1)',
      ),
    );
    final e = d.entries.single;
    expect(e.op, 'testConnection');
    expect(e.duration, const Duration(milliseconds: 8));
    expect(e.success, isFalse);
    final text = d.asText((at) => 'time');
    expect(text, contains('call/testConnection failed 8ms'));
    expect(text, contains('diagnostic boom'));
    expect(text, contains('at pluginFunction'));

    d.clear();
    expect(d.entries, isEmpty);
    expect(d.asText((at) => 'time'), isEmpty);
  });

  test('asText is a plain-text log with inline metadata and full bodies', () {
    var now = DateTime.utc(2026, 1, 1, 12);
    final d = PluginDiagnostics(now: () => now);
    d.console('log', 'first line\nsecond line');
    d.console('log', 'first line\nsecond line');
    d.lifecycle('loadFailed', 'Load failed', detail: 'Error: bad\n  at x.js:1');
    d.call(
      PluginCallTrace(
        op: 'search',
        startedAt: now,
        duration: const Duration(microseconds: 2500),
        success: false,
        error: 'boom',
        detail: 'Error: boom\n    at search (index.js:10)',
      ),
    );
    d.call(
      PluginCallTrace(
        op: 'album',
        startedAt: now,
        duration: const Duration(milliseconds: 40),
        success: true,
      ),
    );

    expect(
      d.asText((at) => 'T'),
      '[T] console/log ×2\n'
      '  first line\n'
      '  second line\n'
      '[T] lifecycle/loadFailed\n'
      '  Load failed\n'
      '  Error: bad\n'
      '    at x.js:1\n'
      '[T] call/search failed 2.5ms\n'
      '  boom\n'
      '  Error: boom\n'
      '      at search (index.js:10)\n'
      '[T] call/album ok 40ms\n',
    );
  });

  test('store is session memory only and removal drops state', () {
    final store = PluginDiagnosticsStore();
    addTearDown(store.dispose);
    store['one'].console('log', 'message');
    expect(store['one'].entries, hasLength(1));

    store.remove('one');
    expect(store.existing('one'), isNull);
    expect(store['one'].entries, isEmpty);
  });
}
