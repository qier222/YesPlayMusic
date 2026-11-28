import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/state.dart';

class _Remote extends Source {
  _Remote(String id, this.ops) : info = m.SourceInfo(id: id, name: id);

  @override
  final m.SourceInfo info;

  @override
  final Set<String> ops;
}

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

void _clearPrefs() {
  final f = _prefsFile();
  if (f.existsSync()) f.deleteSync();
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(_clearPrefs);
  tearDown(_clearPrefs);

  test('defaults to albums when unconfigured or invalid in prefs', () {
    final app1 = AppState();
    addTearDown(app1.dispose);
    expect(app1.libraryDefaultTab, LibraryDefaultTab.albums);
    expect(app1.defaultLibraryPath, '/library/albums');
    expect(app1.path, '/library/albums');

    _prefsFile()
      ..parent.createSync(recursive: true)
      ..writeAsStringSync(jsonEncode({'libraryDefaultTab': 'unknown'}));
    final app2 = AppState();
    addTearDown(app2.dispose);
    expect(app2.libraryDefaultTab, LibraryDefaultTab.albums);
    expect(app2.path, '/library/albums');
  });

  test('persists selection and uses it on next launch', () {
    final app1 = AppState();
    addTearDown(app1.dispose);
    app1.setLibraryDefaultTab(LibraryDefaultTab.songs);
    expect(app1.libraryDefaultTab, LibraryDefaultTab.songs);
    expect(app1.defaultLibraryPath, '/library/songs');

    final app2 = AppState();
    addTearDown(app2.dispose);
    expect(app2.libraryDefaultTab, LibraryDefaultTab.songs);
    expect(app2.path, '/library/songs');
  });

  test('updates saved library start path on next launch', () {
    _prefsFile()
      ..parent.createSync(recursive: true)
      ..writeAsStringSync(jsonEncode({'start': '/library/albums'}));

    final app1 = AppState();
    addTearDown(app1.dispose);
    app1.setLibraryDefaultTab(LibraryDefaultTab.playlists);

    final app2 = AppState();
    addTearDown(app2.dispose);
    expect(app2.libraryDefaultTab, LibraryDefaultTab.playlists);
    expect(app2.path, '/library/playlists');
  });

  test('goTab and source switching respect configured default library tab', () {
    final app = AppState();
    addTearDown(app.dispose);
    app.sources.add(_Remote('remote', {Op.home, Op.browse}));
    app.sources.add(_Remote('bare', {}));
    app.pluginsLoaded = true;

    app.setLibraryDefaultTab(LibraryDefaultTab.playlists);

    // Remote source with home: goTab(2) enters configured library tab.
    app.setSource('remote');
    expect(app.path, '/home');
    app.goTab(2);
    expect(app.path, '/library/playlists');

    // Switching to a source without home/discover lands on configured tab.
    app.setSource('bare');
    expect(app.path, '/library/playlists');

    // Local mode fallback for missing home/discover tabs uses configured tab.
    app.setSource('local');
    app.goTab(0);
    expect(app.path, '/library/playlists');
    app.goTab(1);
    expect(app.path, '/library/playlists');
  });

  test('manual tab switching in current session is not overridden', () {
    final app = AppState();
    addTearDown(app.dispose);
    app.setLibraryDefaultTab(LibraryDefaultTab.songs);

    app.goTab(2);
    expect(app.path, '/library/songs');

    app.replace('/library/albums');
    expect(app.path, '/library/albums');

    app.replace('/library/playlists');
    expect(app.path, '/library/playlists');

    app.replace('/library/artists');
    expect(app.path, '/library/artists');

    // Navigating deeper and back preserves the manually chosen tab.
    app.go('/album/a1');
    expect(app.path, '/album/a1');
    app.back();
    expect(app.path, '/library/artists');
  });
}
