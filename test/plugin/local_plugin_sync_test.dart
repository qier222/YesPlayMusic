import 'dart:convert';
import 'dart:io';

import 'package:archive/archive.dart';
import 'package:file_selector_platform_interface/file_selector_platform_interface.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/plugin_install.dart';
import 'package:yesplaymusic/pages/plugin_settings.dart';
import 'package:yesplaymusic/plugin/installer.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/ui/buttons.dart';

import '../pages/pages_smoke_test.dart' show appFor, prepareEnv;

List<int> _zip(Map<String, List<int>> entries) {
  final a = Archive();
  for (final e in entries.entries) {
    a.addFile(ArchiveFile(e.key, e.value.length, e.value));
  }
  return ZipEncoder().encode(a);
}

/// Fake picker so the local install actions can be tapped without a native dialog.
class _NullFileSelector extends FileSelectorPlatform {
  @override
  Future<String?> getDirectoryPath({
    String? initialDirectory,
    String? confirmButtonText,
  }) async => null;

  @override
  Future<XFile?> openFile({
    List<XTypeGroup>? acceptedTypeGroups,
    String? initialDirectory,
    String? confirmButtonText,
  }) async => null;
}

void _writePlugin(
  String dir, {
  required String id,
  String name = 'Demo',
  String version = '1.0.0',
  String repository = '',
  List<String> network = const [],
  String minAppVersion = '',
  String body = 'export async function search() { return { tracks: [] }; }',
}) {
  Directory(dir).createSync(recursive: true);
  final manifest = <String, Object?>{
    'id': id,
    'name': name,
    'version': version,
    'main': 'index.js',
    if (repository.isNotEmpty) 'repository': repository,
    if (minAppVersion.isNotEmpty) 'minAppVersion': minAppVersion,
    if (network.isNotEmpty) 'permissions': {'network': network},
  };
  File(p.join(dir, 'plugin.json')).writeAsStringSync(jsonEncode(manifest));
  File(p.join(dir, 'index.js')).writeAsStringSync(body);
}

void _cleanSupport() {
  final support = Directory(AppState.supportDir());
  if (support.existsSync()) {
    for (final e in support.listSync(followLinks: false)) {
      if (e is Link) {
        e.deleteSync();
      } else {
        e.deleteSync(recursive: true);
      }
    }
  }
}

Future<void> _pumpFrames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
}

Future<void> _waitUntil(WidgetTester t, bool Function() cond) async {
  for (var i = 0; i < 60; i++) {
    if (cond()) return;
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 25)),
    );
    await t.pump(const Duration(milliseconds: 50));
  }
}

void main() {
  setUpAll(prepareEnv);

  late Directory tmp;

  setUp(() async {
    _cleanSupport();
    tmp = await Directory.systemTemp.createTemp('ypm_local_sync_');
  });

  tearDown(() async {
    if (tmp.existsSync()) await tmp.delete(recursive: true);
    _cleanSupport();
  });

  test('all new local sync & zip l10n keys are present without ·', () {
    expect(AppLocalizations.supportedLocales, hasLength(17));
    for (final loc in AppLocalizations.supportedLocales) {
      final l = lookupAppLocalizations(loc);
      final values = [
        l.pluginInstallFromZip,
        l.pluginLocalZip,
        l.pluginSyncLocal,
        l.actionSync,
        l.pluginSyncing,
        l.pluginSyncedToast('Demo'),
        l.pluginLocalSourceMissingTitle,
        l.pluginLocalSourceMissingMessage,
        l.pluginChooseFolder,
        l.pluginErrSyncSymlink,
        l.pluginErrSyncOverlap,
        l.pluginErrSyncIdMismatch('a', 'b'),
      ];
      for (final v in values) {
        expect(v, isNotEmpty, reason: 'locale $loc');
        expect(v, isNot(contains('·')), reason: 'locale $loc: $v');
      }
    }
  });

  test('local reinstall with manifest.repository & remote origin preserves plugin-data and allows downgrade', () async {
    final app = AppState();
    addTearDown(() async {
      for (final s in app.plugins) {
        await s.close();
      }
      app.dispose();
    });

    final src = p.join(tmp.path, 'repo-plugin');
    _writePlugin(
      src,
      id: 'repo.demo',
      name: 'Repo Demo',
      version: '2.0.0',
      repository: 'https://github.com/alice/ypm-repo-demo',
    );

    final pkg1 = await app.fetchPluginFolder(src);
    await app.installPluginPackage(pkg1);

    // Simulate plugin previously installed from GitHub with user data & prefs
    final prefsFile = File(p.join(AppState.supportDir(), 'prefs.json'));
    final prefs =
        jsonDecode(prefsFile.readAsStringSync()) as Map<String, Object?>;
    prefs['pluginOrigins'] = {
      'repo.demo': 'https://github.com/alice/ypm-repo-demo',
    };
    prefs['autoUpdatePlugins'] = ['repo.demo'];
    prefsFile.writeAsStringSync(jsonEncode(prefs));

    final dataDir = Directory(
      p.join(AppState.supportDir(), 'plugin-data', 'repo.demo'),
    )..createSync(recursive: true);
    File(p.join(dataDir.path, 'settings.json'))
        .writeAsStringSync('{"token":"keep-me"}');
    File(p.join(dataDir.path, 'storage.json'))
        .writeAsStringSync('{"cookie":"session-123"}');

    // Reinstall a lower version from local folder: no conflict, data preserved
    _writePlugin(
      src,
      id: 'repo.demo',
      name: 'Repo Demo',
      version: '1.5.0',
      repository: 'https://github.com/alice/ypm-repo-demo',
    );
    final pkg2 = await app.fetchPluginFolder(src);
    expect(app.pluginIdConflict(pkg2), isNull);
    await app.installPluginPackage(pkg2);

    expect(
      app.plugins.where((s) => s.id == 'repo.demo').single.info.version,
      '1.5.0',
    );
    expect(
      File(p.join(dataDir.path, 'settings.json')).readAsStringSync(),
      '{"token":"keep-me"}',
    );
    expect(
      File(p.join(dataDir.path, 'storage.json')).readAsStringSync(),
      '{"cookie":"session-123"}',
    );
    expect(app.autoUpdatePlugins, contains('repo.demo'));
    expect(app.pluginLocalSources['repo.demo'], p.normalize(src));

    // Upgrade via local .zip also preserves plugin-data
    final zipPath = p.join(tmp.path, 'repo-demo-2.1.0.zip');
    File(zipPath).writeAsBytesSync(
      _zip({
        'repo-demo/plugin.json': utf8.encode(
          jsonEncode({
            'id': 'repo.demo',
            'name': 'Repo Demo',
            'version': '2.1.0',
            'main': 'index.js',
            'repository': 'https://github.com/alice/ypm-repo-demo',
          }),
        ),
        'repo-demo/index.js': utf8.encode(
          'export async function search() { return { tracks: [] }; }',
        ),
      }),
    );
    final pkg3 = await app.fetchPluginZip(zipPath);
    expect(app.pluginIdConflict(pkg3), isNull);
    await app.installPluginPackage(pkg3);

    expect(
      app.plugins.where((s) => s.id == 'repo.demo').single.info.version,
      '2.1.0',
    );
    expect(
      File(p.join(dataDir.path, 'storage.json')).readAsStringSync(),
      '{"cookie":"session-123"}',
    );
  });

  test('syncLocalPlugin upgrades in-place, blocks id mismatch, overlap, missing source, and permission growth', () async {
    final app = AppState();
    addTearDown(() async {
      for (final s in app.plugins) {
        await s.close();
      }
      app.dispose();
    });

    final src = p.join(tmp.path, 'sync-demo');
    _writePlugin(
      src,
      id: 'sync.demo',
      name: 'Sync Demo',
      version: '1.0.0',
      network: ['api.example.com'],
    );

    final pkg = await app.fetchPluginFolder(src);
    await app.installPluginPackage(pkg);
    expect(app.pluginLocalSources['sync.demo'], p.normalize(src));

    // 1. Direct sync without permission growth
    _writePlugin(
      src,
      id: 'sync.demo',
      name: 'Sync Demo',
      version: '1.1.0',
      network: ['api.example.com'],
    );
    final res1 = await app.syncLocalPlugin('sync.demo');
    expect(res1.status, LocalSyncStatus.synced);
    expect(res1.version, '1.1.0');
    expect(
      app.plugins.where((s) => s.id == 'sync.demo').single.info.version,
      '1.1.0',
    );

    // 2. Permission growth returns needsReview instead of silently installing
    _writePlugin(
      src,
      id: 'sync.demo',
      name: 'Sync Demo',
      version: '1.2.0',
      network: ['api.example.com', 'extra.example.com'],
    );
    final res2 = await app.syncLocalPlugin('sync.demo');
    expect(res2.status, LocalSyncStatus.needsReview);
    expect(res2.package, isNotNull);
    expect(res2.package!.manifest.info.version, '1.2.0');
    await res2.package!.discard();
    expect(
      app.plugins.where((s) => s.id == 'sync.demo').single.info.version,
      '1.1.0',
    );

    // 3. minAppVersion blocked also returns needsReview
    _writePlugin(
      src,
      id: 'sync.demo',
      name: 'Sync Demo',
      version: '1.3.0',
      network: ['api.example.com'],
      minAppVersion: '99.0.0',
    );
    final res3 = await app.syncLocalPlugin('sync.demo');
    expect(res3.status, LocalSyncStatus.needsReview);
    expect(res3.package!.blocked, isNotNull);
    await res3.package!.discard();

    // 4. manifest.id mismatch aborts with InstallError
    _writePlugin(src, id: 'other.plugin', name: 'Other', version: '1.0.0');
    await expectLater(
      app.syncLocalPlugin('sync.demo'),
      throwsA(isA<InstallError>()),
    );

    // 5. Overlap with installed plugins/<id> aborts with InstallError
    await expectLater(
      app.syncLocalPlugin(
        'sync.demo',
        sourceDir: p.join(AppState.pluginsDir(), 'sync.demo'),
      ),
      throwsA(isA<InstallError>()),
    );

    // 6. Missing source directory returns missingSource
    await Directory(src).delete(recursive: true);
    final resMissing = await app.syncLocalPlugin('sync.demo');
    expect(resMissing.status, LocalSyncStatus.missingSource);

    // 7. Uninstall clears pluginLocalSources
    await app.uninstallPlugin(
      'sync.demo',
      p.join(AppState.pluginsDir(), 'sync.demo'),
    );
    expect(app.pluginLocalSources.containsKey('sync.demo'), isFalse);
  });

  test(
    'symlinked plugin is detected and protected from overwrite sync',
    () async {
      final app = AppState();
      addTearDown(() async {
        for (final s in app.plugins) {
          await s.close();
        }
        app.dispose();
      });

      final repoDir = p.join(tmp.path, 'dev-symlink');
      _writePlugin(repoDir, id: 'sym.demo', name: 'Sym Demo', version: '1.0.0');
      Directory(AppState.pluginsDir()).createSync(recursive: true);
      Link(p.join(AppState.pluginsDir(), 'sym.demo')).createSync(repoDir);

      await app.loadPlugins();
      expect(app.isSymlinkPlugin('sym.demo'), isTrue);
      await expectLater(
        app.syncLocalPlugin('sym.demo', sourceDir: repoDir),
        throwsA(isA<InstallError>()),
      );
      expect(
        FileSystemEntity.isLinkSync(p.join(AppState.pluginsDir(), 'sym.demo')),
        isTrue,
      );
    },
    skip: Platform.isWindows ? 'creating symlinks needs privileges' : false,
  );

  testWidgets(
    'install dialog shows local folder and .zip rows above the footer',
    (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = AppState();
      addTearDown(app.dispose);

      final platform = FileSelectorPlatform.instance;
      FileSelectorPlatform.instance = _NullFileSelector();
      addTearDown(() => FileSelectorPlatform.instance = platform);

      await t.pumpWidget(
        appFor(
          app,
          locale: const Locale('zh'),
          child: Builder(
            builder: (ctx) => GestureDetector(
              onTap: () => showInstallPlugin(ctx),
              child: const Text('open'),
            ),
          ),
        ),
      );
      await t.tap(find.text('open'));
      await _pumpFrames(t);

      // Both local install actions are visible.
      final folder = find.text('从本地文件夹安装…');
      final zip = find.text('从 .zip 文件安装…');
      expect(folder, findsOneWidget);
      expect(zip, findsOneWidget);

      // Grouped between the support hint and the primary Cancel/Next footer.
      final hintY = t
          .getTopLeft(
            find.text('支持 GitHub 仓库、Release，以及 plugin.json 和 .zip 链接'),
          )
          .dy;
      final cancelY = t.getTopLeft(find.text('取消')).dy;
      final folderY = t.getTopLeft(folder).dy;
      expect(folderY, greaterThan(hintY));
      expect(folderY, lessThan(cancelY));
      // Settings-style rows, not buttons: the .zip row sits directly below the
      // folder row, both above the footer, neither inside the capsule Btn
      // treatment of the footer.
      expect(
        find.ancestor(of: folder, matching: find.byType(Btn)),
        findsNothing,
      );
      expect(find.ancestor(of: zip, matching: find.byType(Btn)), findsNothing);
      final zipY = t.getTopLeft(zip).dy;
      expect(zipY, greaterThan(folderY));
      expect(zipY, lessThan(cancelY));
      expect(zipY - folderY, lessThan(48));

      // Tapping them invokes the platform file picker (cancelled here: no
      // navigation away from step one, no errors).
      await t.tap(folder);
      await _pumpFrames(t);
      expect(t.takeException(), isNull);
      await t.tap(zip);
      await _pumpFrames(t);
      expect(t.takeException(), isNull);

      await t.tap(find.text('取消'));
      await _pumpFrames(t);
    },
  );

  testWidgets(
    'syncLocalPluginFlow opens Step 2 review on permission growth and handles missing source re-selection',
    (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = AppState();
      addTearDown(() async {
        await t.runAsync(() async {
          for (final s in app.plugins) {
            await s.close();
          }
        });
        app.dispose();
      });

      final src = p.join(tmp.path, 'widget-sync');
      _writePlugin(
        src,
        id: 'widget.sync',
        name: 'Widget Sync',
        version: '1.0.0',
        network: ['a.example.com'],
      );
      await t.runAsync(() async {
        await app.installPluginPackage(await app.fetchPluginFolder(src));
      });

      // Grow permissions so syncLocalPluginFlow opens Step 2 review
      _writePlugin(
        src,
        id: 'widget.sync',
        name: 'Widget Sync',
        version: '1.1.0',
        network: ['a.example.com', 'b.example.com'],
      );

      final replacement = p.join(tmp.path, 'widget-sync-moved');
      _writePlugin(
        replacement,
        id: 'widget.sync',
        name: 'Widget Sync',
        version: '1.2.0',
        network: ['a.example.com', 'b.example.com'],
      );

      await t.pumpWidget(
        appFor(
          app,
          locale: const Locale('zh'),
          child: Builder(
            builder: (ctx) => Column(
              children: [
                GestureDetector(
                  onTap: () =>
                      syncLocalPluginFlow(ctx, 'widget.sync', 'Widget Sync'),
                  child: const Text('sync-now'),
                ),
                GestureDetector(
                  onTap: () => syncLocalPluginFlow(
                    ctx,
                    'widget.sync',
                    'Widget Sync',
                    pickDirectory: () async => replacement,
                  ),
                  child: const Text('sync-repick'),
                ),
              ],
            ),
          ),
        ),
      );

      // Tap sync-now -> opens Step 2 review because permissions grew
      await t.tap(find.text('sync-now'));
      await _waitUntil(t, () => find.text('v1.1.0').evaluate().isNotEmpty);
      await _pumpFrames(t);
      expect(find.text('v1.1.0'), findsOneWidget);
      expect(find.text('更新'), findsOneWidget);

      await t.tap(find.text('更新'));
      await _waitUntil(
        t,
        () => app.plugins.any(
          (s) => s.id == 'widget.sync' && s.info.version == '1.1.0',
        ),
      );
      await _pumpFrames(t);
      expect(
        app.plugins.where((s) => s.id == 'widget.sync').single.info.version,
        '1.1.0',
      );

      // Remove original source -> missingSource dialog -> confirm re-select -> syncs to 1.2.0
      await t.runAsync(() => Directory(src).delete(recursive: true));
      await t.tap(find.text('sync-repick'));
      await _waitUntil(t, () => find.text('找不到本地源目录').evaluate().isNotEmpty);
      await _pumpFrames(t);
      expect(find.text('找不到本地源目录'), findsOneWidget);
      expect(find.text('重新选择'), findsOneWidget);

      await t.tap(find.text('重新选择'));
      await _waitUntil(
        t,
        () => app.plugins.any(
          (s) => s.id == 'widget.sync' && s.info.version == '1.2.0',
        ),
      );
      await _pumpFrames(t);
      expect(
        app.plugins.where((s) => s.id == 'widget.sync').single.info.version,
        '1.2.0',
      );
      expect(app.pluginLocalSources['widget.sync'], p.normalize(replacement));
      // Drain the 1.8s toast dismiss timer created by showToast
      await t.pump(const Duration(seconds: 2));
    },
  );

  testWidgets(
    'plugin settings dialog shows local sync for copied plugins and hides it for symlinks',
    (t) async {
      t.view.physicalSize = const Size(1440, 900);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);

      final app = AppState();
      addTearDown(() async {
        await t.runAsync(() async {
          for (final s in app.plugins) {
            await s.close();
          }
        });
        app.dispose();
      });

      final copiedSrc = p.join(tmp.path, 'copied-src');
      _writePlugin(copiedSrc, id: 'copied.p', name: 'Copied', version: '1.0.0');
      await t.runAsync(() async {
        await app.installPluginPackage(await app.fetchPluginFolder(copiedSrc));
      });

      final symSrc = p.join(tmp.path, 'sym-src');
      _writePlugin(symSrc, id: 'sym.p', name: 'Symlinked', version: '1.0.0');
      if (!Platform.isWindows) {
        Link(p.join(AppState.pluginsDir(), 'sym.p')).createSync(symSrc);
        await t.runAsync(() => app.loadPlugins());
      }

      final copied = app.plugins.where((s) => s.id == 'copied.p').single;
      final sym = Platform.isWindows
          ? null
          : app.plugins.where((s) => s.id == 'sym.p').single;

      await t.pumpWidget(
        appFor(
          app,
          locale: const Locale('zh'),
          child: Builder(
            builder: (ctx) => Column(
              children: [
                GestureDetector(
                  onTap: () => showPluginSettings(
                    ctx,
                    copied.manifest,
                    copied.dir,
                    running: copied,
                  ),
                  child: const Text('open-copied'),
                ),
                if (sym != null)
                  GestureDetector(
                    onTap: () => showPluginSettings(
                      ctx,
                      sym.manifest,
                      sym.dir,
                      running: sym,
                    ),
                    child: const Text('open-sym'),
                  ),
              ],
            ),
          ),
        ),
      );

      await t.tap(find.text('open-copied'));
      await _pumpFrames(t);
      expect(find.text('从本地同步'), findsOneWidget);
      expect(find.text(p.normalize(copiedSrc)), findsOneWidget);

      if (sym != null) {
        await t.tap(find.text('完成'));
        await _pumpFrames(t);
        await t.tap(find.text('open-sym'));
        await _pumpFrames(t);
        expect(find.text('从本地同步'), findsNothing);
      }
      await t.tap(find.text('完成'));
      await _pumpFrames(t);
    },
  );
}
