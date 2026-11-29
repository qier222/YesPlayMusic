import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/cache/requests.dart';
import 'package:yesplaymusic/library_pagination.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/plugin/plugin_source.dart';
import 'package:yesplaymusic/state.dart';

class _PagedSource extends Source {
  @override
  final info = const m.SourceInfo(id: 'paged', name: 'Paged');

  @override
  final ops = {Op.liked, Op.savedAlbums};

  var failAfterFirstPage = false;

  @override
  Future<m.TrackPage> liked({int offset = 0}) async {
    if (failAfterFirstPage && offset > 0) {
      throw SourceError(SourceErrorKind.failed, 'offline');
    }
    const ids = ['1', '2', '3', '4', '5'];
    final end = (offset + 2).clamp(0, ids.length);
    final page = [
      for (var i = offset; i < end; i++)
        m.Track(id: ids[i], name: 'Song ${ids[i]}', duration: 180000),
    ];
    return m.TrackPage(tracks: page, more: end < ids.length);
  }

  @override
  Future<List<m.Album>> savedAlbums({int offset = 0}) async => const [];
}

String _writeStaleErrorPlugin(String root) {
  final dir = p.join(root, 'stale-error-plugin');
  void write(String rel, String text) => (File(
    p.join(dir, rel),
  )..parent.createSync(recursive: true)).writeAsStringSync(text);
  write(
    'plugin.json',
    jsonEncode({
      'id': 'stale-error-plugin',
      'name': 'Stale Error Plugin',
      'version': '1.0.0',
      'main': 'index.js',
    }),
  );
  write('index.js', r'''
function tracks(offset) {
  return {
    tracks: [0, 1].map((i) => ({
      id: `${offset + i + 1}`,
      name: `Plugin song ${offset + i + 1}`,
      duration: 180000,
    })),
    more: true,
  };
}

export function release() { host.storage.set("release", "yes"); }

export function library({ kind, offset }) {
  if (kind === "albums") return { albums: [], more: false };
  if (kind === "artists") return { artists: [], more: false };
  if (offset === 0) return tracks(0);
  if (offset === 2) return tracks(2);
  host.storage.set("third-page", "yes");
  return new Promise((resolve, reject) => {
    const check = () => {
      if (host.storage.get("release") === "yes") reject(new Error("offline"));
      else setTimeout(check, 5);
    };
    check();
  });
}
''');
  return dir;
}

String _writePagedPlugin(String root) {
  final dir = p.join(root, 'paged-plugin');
  void write(String rel, String text) => (File(
    p.join(dir, rel),
  )..parent.createSync(recursive: true)).writeAsStringSync(text);
  write(
    'plugin.json',
    jsonEncode({
      'id': 'paged-plugin',
      'name': 'Paged Plugin',
      'version': '1.0.0',
      'main': 'index.js',
    }),
  );
  write('index.js', r'''
export function library({ kind, offset }) {
  if (kind === "albums") return { albums: [], more: false };
  if (kind === "artists") return { artists: [], more: false };
  const total = 5;
  const end = Math.min(offset + 2, total);
  const tracks = [];
  for (let i = offset; i < end; i++) {
    tracks.push({ id: `${i + 1}`, name: `Plugin song ${i + 1}`, duration: 180000 });
  }
  return { tracks, more: end < total };
}
''');
  return dir;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('LibraryPagePublisher', () {
    test(
      'batches rapid pages after the first and flushes the final result',
      () {
        final published = <List<int>>[];
        var notifications = 0;
        final publisher = LibraryPagePublisher<int>(
          publish: published.add,
          notify: () => notifications++,
        );

        publisher.addAll([1, 2]);
        publisher.addAll([3]);
        publisher.addAll([4]);
        expect(published, [
          [1, 2],
        ]);
        publisher.finish(publish: true);

        expect(published, [
          [1, 2],
          [1, 2, 3, 4],
        ]);
        expect(notifications, 2);
        expect(() => published.last.add(5), throwsA(isA<UnsupportedError>()));
      },
    );

    test('publishes a trailing batch when the throttle timer fires', () async {
      final published = <List<int>>[];
      final publisher = LibraryPagePublisher<int>(
        interval: const Duration(milliseconds: 20),
        publish: published.add,
        notify: () {},
      );

      publisher.addAll([1]);
      publisher.addAll([2]);
      await Future<void>.delayed(const Duration(milliseconds: 50));
      expect(published, [
        [1],
        [1, 2],
      ]);
      publisher.finish(publish: true);
    });

    test('non-progressive publication swaps in only the final result', () {
      final published = <List<int>>[];
      final publisher = LibraryPagePublisher<int>(
        progressive: false,
        publish: published.add,
        notify: () {},
      );

      publisher.addAll([1]);
      publisher.addAll([2]);
      expect(published, isEmpty);
      publisher.finish(publish: true);
      expect(published, [
        [1, 2],
      ]);
    });

    test('finish without publication cancels a pending batch', () {
      final published = <List<int>>[];
      final publisher = LibraryPagePublisher<int>(
        publish: published.add,
        notify: () {},
      );

      publisher.addAll([1]);
      publisher.addAll([2]);
      publisher.finish(publish: false);
      expect(published, [
        [1],
      ]);
    });
  });

  group('AppState library pagination', () {
    late AppState app;

    tearDown(() {
      app.dispose();
    });

    test(
      'flushes all pages in order, batches notifications and clears loading',
      () async {
        app = AppState();
        app.clearQueue();
        app.sources.add(_PagedSource());
        app.setSource('paged');

        final lib = app.library!;
        final lengths = <int>[];
        app.addListener(() {
          if (lengths.isEmpty || lengths.last != lib.tracks.length) {
            lengths.add(lib.tracks.length);
          }
        });
        await pumpEventQueue();

        expect(lib.tracks.map((t) => t.ref!.id), ['1', '2', '3', '4', '5']);
        expect(lib.loading, isEmpty);
        expect(lib.errors, isEmpty);
        expect(lengths, [0, 2, 5]);
      },
    );

    test(
      'a pagination error flushes received pages and clears loading',
      () async {
        app = AppState();
        app.clearQueue();
        final source = _PagedSource()..failAfterFirstPage = true;
        app.sources.add(source);
        app.setSource('paged');

        final lib = app.library!;
        await pumpEventQueue();

        expect(lib.tracks.map((t) => t.ref!.id), ['1', '2']);
        expect(lib.errors.keys, contains('tracks'));
        expect(lib.loading, isEmpty);
      },
    );

    test('plugin library pagination reaches its final page in order', () async {
      final tmp = Directory.systemTemp.createTempSync('ypm_paged_plugin_');
      addTearDown(() {
        if (tmp.existsSync()) tmp.deleteSync(recursive: true);
      });
      final source = await PluginSource.start(
        _writePagedPlugin(tmp.path),
        dataRoot: p.join(tmp.path, 'plugin-data'),
      );
      app = AppState();
      app.clearQueue();
      app.sources.add(source);
      app.setSource('paged-plugin');

      final lib = app.library!;
      for (
        var i = 0;
        i < 400 && (lib.loading.isNotEmpty || lib.tracks.length < 5);
        i++
      ) {
        await Future<void>.delayed(const Duration(milliseconds: 5));
      }

      expect(lib.tracks.map((t) => t.ref!.id), ['1', '2', '3', '4', '5']);
      expect(lib.tracks.map((t) => t.ref!.source).toSet(), {'paged-plugin'});
      expect(lib.loading, isEmpty);
      expect(lib.errors, isEmpty);
    });

    test('an error after the library becomes stale does not publish trailing pages', () async {
      final tmp = Directory.systemTemp.createTempSync('ypm_stale_plugin_');
      addTearDown(() {
        if (tmp.existsSync()) tmp.deleteSync(recursive: true);
      });
      final dataRoot = p.join(tmp.path, 'plugin-data');
      final source = await PluginSource.start(
        _writeStaleErrorPlugin(tmp.path),
        dataRoot: dataRoot,
      );
      app = AppState();
      app.clearQueue();
      app.sources.add(source);
      app.setSource('stale-error-plugin');

      final lib = app.library!;
      final storage = File(
        p.join(dataRoot, 'stale-error-plugin', 'storage.json'),
      );
      for (var i = 0; i < 400; i++) {
        if (storage.existsSync() &&
            storage.readAsStringSync().contains('third-page')) {
          break;
        }
        await Future<void>.delayed(const Duration(milliseconds: 5));
      }
      expect(storage.readAsStringSync(), contains('third-page'));
      expect(lib.tracks.map((t) => t.ref!.id), ['1', '2']);

      app.reloadLibrary();
      await source.invoke('release');
      for (var i = 0; i < 400 && lib.loading.contains('tracks'); i++) {
        await Future<void>.delayed(const Duration(milliseconds: 5));
      }

      expect(lib.loading, isNot(contains('tracks')));
      expect(lib.tracks.map((t) => t.ref!.id), ['1', '2']);
    });

    test(
      'cached plugin library stays whole while the refetch is in flight',
      () async {
        final tmp = Directory.systemTemp.createTempSync('ypm_paged_plugin_');
        addTearDown(() {
          if (tmp.existsSync()) tmp.deleteSync(recursive: true);
        });
        final source = await PluginSource.start(
          _writePagedPlugin(tmp.path),
          dataRoot: p.join(tmp.path, 'plugin-data'),
        );
        app = AppState();
        app.clearQueue();
        app.cache.put('paged-plugin@guest/library/tracks', Policies.mine, [
          {'id': 'cached', 'name': 'Cached song', 'duration': 180000},
        ]);
        app.sources.add(source);
        app.setSource('paged-plugin');

        final lib = app.library!;
        final lengths = <int>[];
        app.addListener(() {
          if (lengths.isEmpty || lengths.last != lib.tracks.length) {
            lengths.add(lib.tracks.length);
          }
        });
        for (
          var i = 0;
          i < 400 && (lib.loading.isNotEmpty || lib.tracks.length < 5);
          i++
        ) {
          await Future<void>.delayed(const Duration(milliseconds: 5));
        }

        expect(lib.tracks.map((t) => t.ref!.id), ['1', '2', '3', '4', '5']);
        expect(lengths.indexOf(1), greaterThanOrEqualTo(0));
        expect(lengths.indexOf(1), lessThan(lengths.indexOf(5)));
        expect(lengths, isNot(anyElement([2, 3, 4].contains)));
        expect(lib.loading, isEmpty);
        expect(lib.errors, isEmpty);
      },
    );
  });
}
