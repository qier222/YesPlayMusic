import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/plugin/manifest.dart';

void main() {
  Map<String, Object?> base({String? kind}) => {
    'id': 'alice.test',
    'name': 'Test',
    'kind': ?kind,
  };

  test('defaults to PluginKind.code when kind is omitted or "code"', () {
    final m1 = PluginManifest.parse(jsonEncode(base()));
    expect(m1.kind, PluginKind.code);
    expect(m1.isAppearance, isFalse);
    expect(m1.main, 'index.js');

    final m2 = PluginManifest.parse(jsonEncode(base(kind: 'code')));
    expect(m2.kind, PluginKind.code);
  });

  test('parses kind: appearance with default appearance.json path', () {
    final m = PluginManifest.parse(jsonEncode(base(kind: 'appearance')));
    expect(m.kind, PluginKind.appearance);
    expect(m.isAppearance, isTrue);
    expect(m.main, isEmpty);
    expect(m.appearance, 'appearance.json');
    expect(m.network, isEmpty);
    expect(m.process, isEmpty);
    expect(m.ipc, isEmpty);
  });

  test('rejects unknown plugin kind', () {
    expect(
      () => PluginManifest.parse(jsonEncode(base(kind: 'hybrid'))),
      throwsFormatException,
    );
  });

  test('rejects code-only fields and permissions on appearance plugins', () {
    for (final field in ['main', 'settings', 'navigation', 'playback']) {
      final j = base(kind: 'appearance')..[field] = 'x';
      expect(
        () => PluginManifest.parse(jsonEncode(j)),
        throwsFormatException,
        reason: 'appearance must reject "$field"',
      );
    }

    for (final perms in [
      <String, Object?>{},
      {
        'network': ['example.com'],
      },
      {
        'process': ['yt-dlp'],
      },
      {
        'ipc': ['discord-ipc-0'],
      },
      'invalid',
    ]) {
      final j = base(kind: 'appearance')..['permissions'] = perms;
      expect(
        () => PluginManifest.parse(jsonEncode(j)),
        throwsFormatException,
        reason: 'appearance must reject permissions: $perms',
      );
    }
  });

  test('rejects unsafe or non-json appearance paths', () {
    for (final bad in [
      '../outside.json',
      '/etc/passwd.json',
      r'C:\foo.json',
      'skin.js',
      '',
    ]) {
      final j = base(kind: 'appearance')..['appearance'] = bad;
      expect(
        () => PluginManifest.parse(jsonEncode(j)),
        throwsFormatException,
        reason: 'must reject appearance path "$bad"',
      );
    }
  });
}
