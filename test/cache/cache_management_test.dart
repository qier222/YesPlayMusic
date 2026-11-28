import 'dart:convert';
import 'dart:io';

import 'package:flutter/painting.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/cache/image_cache.dart';
import 'package:yesplaymusic/cache/swr.dart';
import 'package:yesplaymusic/cover_color.dart';
import 'package:yesplaymusic/state.dart';

File _prefsFile() => File(p.join(AppState.supportDir(), 'prefs.json'));

Future<void> _resetEnv() async {
  final prefs = _prefsFile();
  if (prefs.existsSync()) prefs.deleteSync();
  await AppState.clearManagedCacheDir(AppState.defaultCacheRoot());
  CoverColors.instance.resetForTest();
  ImageDiskCache.instance.setDir(null);
  ImageDiskCache.instance.maxBytes = AppState.defaultCacheLimitBytes;
}

File _writeFile(String path, List<int> bytes, {DateTime? modified}) {
  final f = File(path);
  f.parent.createSync(recursive: true);
  f.writeAsBytesSync(bytes, flush: true);
  if (modified != null) f.setLastModifiedSync(modified);
  return f;
}

File _writeAudioEntry(
  String audioDir,
  String stem,
  List<int> audioBytes, {
  required DateTime modified,
}) {
  final ns = p.join(audioDir, 'src@u1');
  final audio = _writeFile(
    p.join(ns, '$stem.mp3'),
    audioBytes,
    modified: modified,
  );
  _writeFile(
    p.join(ns, '$stem.json'),
    utf8.encode(
      jsonEncode({
        'v': 1,
        'key': 'src@u1/$stem',
        'at': DateTime.now().millisecondsSinceEpoch,
        'file': '$stem.mp3',
        'type': 'mp3',
        'quality': 'high',
        'bitRate': 320000,
        'size': audioBytes.length,
      }),
    ),
    modified: modified,
  );
  return audio;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUp(_resetEnv);
  tearDown(_resetEnv);

  group('Cache limit', () {
    test('defaults to 5 GB and persists across restarts', () async {
      final app1 = AppState();
      addTearDown(app1.dispose);

      expect(app1.cacheLimitBytes, 5 << 30);
      expect(app1.cache.maxBytes, 5 << 30);
      expect(ImageDiskCache.instance.maxBytes, 5 << 30);
      expect(app1.audioCache.maxBytes, 5 << 30);

      await app1.setCacheLimitBytes(10 << 30);
      expect(app1.cacheLimitBytes, 10 << 30);
      expect(app1.cache.maxBytes, 10 << 30);
      expect(ImageDiskCache.instance.maxBytes, 10 << 30);
      expect(app1.audioCache.maxBytes, 10 << 30);

      final raw = jsonDecode(_prefsFile().readAsStringSync()) as Map;
      expect(raw['cacheLimitBytes'], 10 << 30);

      // Restart: new AppState loads persisted limit
      final app2 = AppState();
      addTearDown(app2.dispose);
      expect(app2.cacheLimitBytes, 10 << 30);

      // Unlimited (0) persists too
      await app2.setCacheLimitBytes(0);
      final app3 = AppState();
      addTearDown(app3.dispose);
      expect(app3.cacheLimitBytes, 0);
    });

    test(
      'lowering cache limit immediately trims oldest files across caches',
      () async {
        final app = AppState();
        addTearDown(app.dispose);

        final oldImg = _writeFile(
          p.join(app.cacheRoot, 'images', 'aa', 'old.img'),
          List.filled(4000, 1),
          modified: DateTime(2025, 1, 1, 0, 0),
        );
        final midAudio = _writeAudioEntry(
          p.join(app.cacheRoot, 'audio'),
          'mid',
          List.filled(4000, 2),
          modified: DateTime(2025, 1, 2, 0, 0),
        );
        final newImg = _writeFile(
          p.join(app.cacheRoot, 'images', 'bb', 'new.img'),
          List.filled(4000, 3),
          modified: DateTime(2025, 1, 3, 0, 0),
        );

        final before = await app.cacheSizes();
        expect(before.images + before.audio, greaterThan(12000));

        // Lower total cap to 6000 bytes: oldest image & mid audio should be evicted, newest image kept
        await app.setCacheLimitBytes(6000);

        final after = await app.cacheSizes();
        expect(after.api + after.images + after.audio, lessThanOrEqualTo(6000));
        expect(oldImg.existsSync(), isFalse);
        expect(midAudio.existsSync(), isFalse);
        expect(newImg.existsSync(), isTrue);
      },
    );
  });

  group('Selective cache clearing', () {
    test('clears only selected categories and preserves others', () async {
      final app = AppState();
      addTearDown(app.dispose);

      // Populate all 4 cache categories
      const pol = CachePolicy(
        fresh: Duration(minutes: 5),
        maxAge: Duration(days: 1),
      );
      app.cache.put('src@u1/home', pol, {'ok': true});
      await app.cache.flush();

      final imgFile = _writeFile(
        p.join(app.cacheRoot, 'images', '00', 'cover.img'),
        List.filled(1024, 7),
      );
      final audioFile = _writeAudioEntry(
        p.join(app.cacheRoot, 'audio'),
        'song1',
        List.filled(2048, 9),
        modified: DateTime(2025, 6, 1),
      );
      CoverColors.instance.initDiskCache(
        p.join(app.cacheRoot, 'cover_colors.json'),
      );
      CoverColors.instance.debugPut(
        'cover-1',
        CoverPalette.fromColor(const Color(0xFFCC3344)),
      );
      await CoverColors.instance.flush();

      final before = await app.cacheSizes();
      expect(before.api, greaterThan(0));
      expect(before.images, greaterThan(0));
      expect(before.audio, greaterThan(0));
      expect(before.coverColors, greaterThan(0));

      // Clear only images & audio (the default selection)
      await app.clearCache(
        categories: {CacheCategory.images, CacheCategory.audio},
      );

      expect(imgFile.existsSync(), isFalse);
      expect(audioFile.existsSync(), isFalse);
      expect(app.cache.peek('src@u1/home', pol), isNotNull);
      expect(CoverColors.instance.peek('cover-1'), isNotNull);

      final mid = await app.cacheSizes();
      expect(mid.images, 0);
      expect(mid.audio, 0);
      expect(mid.api, greaterThan(0));
      expect(mid.coverColors, greaterThan(0));

      // Clear cover colors only
      await app.clearCache(categories: {CacheCategory.coverColors});
      expect(CoverColors.instance.peek('cover-1'), isNull);
      expect((await app.cacheSizes()).coverColors, 0);
      expect((await app.cacheSizes()).api, greaterThan(0));

      // Clear API only
      await app.clearCache(categories: {CacheCategory.api});
      expect(app.cache.peek('src@u1/home', pol), isNull);
      expect((await app.cacheSizes()).api, 0);
    });

    test('empty category set is a no-op', () async {
      final app = AppState();
      addTearDown(app.dispose);

      final imgFile = _writeFile(
        p.join(app.cacheRoot, 'images', '01', 'keep.img'),
        List.filled(512, 4),
      );
      await app.clearCache(categories: const {});
      expect(imgFile.existsSync(), isTrue);
    });
  });

  group('Custom cache directory', () {
    test(
      'switches directory, clears only managed cache in old dir, and persists',
      () async {
        final dirA = Directory.systemTemp.createTempSync('ypm_cache_a_');
        final dirB = Directory.systemTemp.createTempSync('ypm_cache_b_');
        addTearDown(() {
          if (dirA.existsSync()) dirA.deleteSync(recursive: true);
          if (dirB.existsSync()) dirB.deleteSync(recursive: true);
        });

        final app = AppState();
        addTearDown(app.dispose);

        // First move to dirA and seed both managed caches and unrelated user files
        expect(await app.setCacheDir(dirA.path), isTrue);
        expect(app.cacheRoot, p.normalize(dirA.path));
        expect(app.hasCustomCacheDir, isTrue);

        const pol = CachePolicy(
          fresh: Duration(minutes: 5),
          maxAge: Duration(days: 1),
        );
        app.cache.put('src@u1/test', pol, {'v': 1});
        await app.cache.flush();
        final oldImg = _writeFile(
          p.join(dirA.path, 'images', 'aa', 'a.img'),
          List.filled(256, 1),
        );
        final oldAudio = _writeAudioEntry(
          p.join(dirA.path, 'audio'),
          'track',
          List.filled(512, 2),
          modified: DateTime(2025, 5, 1),
        );
        CoverColors.instance.debugPut(
          'c1',
          CoverPalette.fromColor(const Color(0xFF1166CC)),
        );
        await CoverColors.instance.flush();

        // Unrelated user files in dirA MUST survive switching away
        final userFile = _writeFile(
          p.join(dirA.path, 'important.txt'),
          utf8.encode('do not delete'),
        );
        final userSubFile = _writeFile(
          p.join(dirA.path, 'my_docs', 'keep.md'),
          utf8.encode('precious'),
        );

        // Switch from dirA -> dirB
        expect(await app.setCacheDir(dirB.path), isTrue);

        // Managed caches in dirA were deleted
        expect(Directory(p.join(dirA.path, 'api')).existsSync(), isFalse);
        expect(oldImg.existsSync(), isFalse);
        expect(oldAudio.existsSync(), isFalse);
        expect(
          File(p.join(dirA.path, 'cover_colors.json')).existsSync(),
          isFalse,
        );

        // Unrelated files in dirA are untouched
        expect(userFile.existsSync(), isTrue);
        expect(userFile.readAsStringSync(), 'do not delete');
        expect(userSubFile.existsSync(), isTrue);
        expect(userSubFile.readAsStringSync(), 'precious');

        // All cache writers now point to dirB
        expect(app.cache.dir, p.join(p.normalize(dirB.path), 'api'));
        expect(
          ImageDiskCache.instance.dir,
          p.join(p.normalize(dirB.path), 'images'),
        );
        expect(app.audioCache.dir, p.join(p.normalize(dirB.path), 'audio'));
        expect(
          CoverColors.instance.diskPath,
          p.join(p.normalize(dirB.path), 'cover_colors.json'),
        );

        // New writes go into dirB
        app.cache.put('src@u1/new', pol, {'v': 2});
        await app.cache.flush();
        expect(Directory(p.join(dirB.path, 'api')).existsSync(), isTrue);

        // Restart preserves dirB
        final app2 = AppState();
        addTearDown(app2.dispose);
        expect(app2.cacheRoot, p.normalize(dirB.path));
        expect(app2.hasCustomCacheDir, isTrue);

        // Reset restores defaultCacheRoot and clears dirB's managed cache
        expect(await app2.resetCacheDir(), isTrue);
        expect(app2.cacheRoot, AppState.defaultCacheRoot());
        expect(app2.hasCustomCacheDir, isFalse);
        expect(Directory(p.join(dirB.path, 'api')).existsSync(), isFalse);
      },
    );

    test(
      'switching to the same normalized path does not delete any cache',
      () async {
        final dir = Directory.systemTemp.createTempSync('ypm_cache_same_');
        addTearDown(() {
          if (dir.existsSync()) dir.deleteSync(recursive: true);
        });

        final app = AppState();
        addTearDown(app.dispose);

        expect(await app.setCacheDir(dir.path), isTrue);
        final img = _writeFile(
          p.join(dir.path, 'images', 'ff', 'stay.img'),
          List.filled(256, 5),
        );

        // Same path with trailing separator / redundant segment
        final sameWithDot =
            '${dir.path}${Platform.pathSeparator}.${Platform.pathSeparator}';
        expect(await app.setCacheDir(sameWithDot), isFalse);
        expect(img.existsSync(), isTrue);

        // Case-insensitive match (Windows semantics)
        expect(
          await app.setCacheDir(dir.path.toUpperCase(), caseInsensitive: true),
          isFalse,
        );
        expect(img.existsSync(), isTrue);
      },
    );
  });
}
