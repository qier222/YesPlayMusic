import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/plugin/manifest.dart';

void main() {
  String manifest(Object? player) => jsonEncode({
    'id': 'bridge.test',
    'name': 'Bridge',
    'permissions': {'player': player},
  });

  test('parses player permissions and deduplicates them', () {
    final m = PluginManifest.parse(manifest(['state', 'lyrics', 'state']));
    expect(m.player, ['state', 'lyrics']);

    expect(PluginManifest.parse(manifest(const [])).player, isEmpty);
    expect(
      PluginManifest.parse(jsonEncode({'id': 'bridge.test', 'name': 'Bridge'}))
          .player,
      isEmpty,
    );
  });

  test('rejects unknown or wrongly typed player permissions', () {
    for (final value in ['statee', 'control', '', 1, null]) {
      expect(
        () => PluginManifest.parse(manifest([value])),
        throwsFormatException,
        reason: '$value',
      );
    }
    for (final value in ['state', true, 1]) {
      expect(
        () => PluginManifest.parse(manifest(value)),
        throwsFormatException,
        reason: '$value',
      );
    }
  });
}
