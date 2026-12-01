import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/state.dart';

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

void _clearPrefs() {
  final f = _prefsFile();
  if (f.existsSync()) f.deleteSync();
}

void _writePrefs(Map<String, Object?> prefs) {
  _prefsFile()
    ..parent.createSync(recursive: true)
    ..writeAsStringSync(jsonEncode(prefs));
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  tearDown(_clearPrefs);

  test('keepRunning defaults on without a stored preference', () {
    _clearPrefs();
    final app = AppState();
    addTearDown(app.dispose);

    expect(app.keepRunning, isTrue);
  });

  test('keepRunning honors an explicitly stored false', () {
    _writePrefs({'keepRunning': false});
    final app = AppState();
    addTearDown(app.dispose);

    expect(app.keepRunning, isFalse);
  });

  test('keepRunning honors an explicitly stored true', () {
    _writePrefs({'keepRunning': true});
    final app = AppState();
    addTearDown(app.dispose);

    expect(app.keepRunning, isTrue);
  });
}
