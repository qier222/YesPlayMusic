// Discovery and activation for data-only Appearance plugins.
//
// Security invariant:
// - `scanAppearances` validates and parses JSON only; it NEVER decodes fonts or raster pixels.
// - `activateAppearance` registers bundled TTF/OTF fonts via Flutter's FontLoader only when
//   the user explicitly activates an appearance.

import '../platform/io.dart';

import 'dart:typed_data';

import 'package:crypto/crypto.dart' as crypto;
import 'package:flutter/services.dart';
import 'package:path/path.dart' as p;

import '../l10n/l10n.dart';
import '../plugin/manifest.dart';
import '../version.dart';
import 'components.dart';
import 'spec.dart';
import 'template.dart';
import 'validator.dart';

/// An installed, validated appearance package (assets not yet decoded).
class InstalledAppearance {
  const InstalledAppearance({
    required this.dir,
    required this.manifest,
    required this.summary,
    required this.spec,
  });

  final String dir;
  final PluginManifest manifest;
  final AppearanceSummary summary;
  final AppearanceSpec spec;

  String get id => manifest.id;
}

/// An activated appearance ready for rendering by `theme.dart`, `icons.dart`, and `render.dart`.
class ActiveAppearance {
  const ActiveAppearance({
    required this.installed,
    required this.variant,
    required this.components,
    required this.fontFamilies,
    required this.iconFiles,
    required this.iconTint,
    required this.imageFiles,
  });

  final InstalledAppearance installed;
  final VariantSpec variant;
  final ComponentsConfig components;

  /// Resolved font family names for slots `body`, `semi`, `wide` (null = built-in Archivo).
  final Map<String, String> fontFamilies;

  /// Map of `"<size>/<name>"` or `"<name>"` -> local [File] inside the package.
  final Map<String, File> iconFiles;
  final bool iconTint;

  /// Map of declared image key -> local [File] inside the package.
  final Map<String, File> imageFiles;

  AppearanceTokens get tokens => variant.tokens;
  Map<String, SurfaceTemplate> get surfaces => installed.spec.surfaces;
  String get id => installed.id;
  String get variantId => variant.id;
}

/// Scans [appearanceDirs] (identified before `PluginSource.start`), running full validation
/// and spec parsing without decoding any binary assets or starting any JS isolate.
({List<InstalledAppearance> loaded, Map<String, String> failed})
scanAppearances(
  List<String> appearanceDirs, {
  Set<String> disabled = const {},
  Map<String, PluginManifest>? skipped,
  Set<String>? takenIds,
}) {
  final loaded = <InstalledAppearance>[];
  final failed = <String, String>{};
  final ids = takenIds ?? <String>{};

  for (final dir in appearanceDirs) {
    final PluginManifest mf;
    try {
      mf = PluginManifest.parse(
        File(p.join(dir, 'plugin.json')).readAsStringSync(),
      );
    } on FormatException catch (e) {
      failed[dir] = '${p.basename(dir)}：${e.message}';
      continue;
    } on FileSystemException {
      failed[dir] = L.pluginErrNoManifestDir(p.basename(dir));
      continue;
    }

    if (!mf.isAppearance) continue;

    if (disabled.contains(mf.id)) {
      if (ids.add(mf.id)) {
        skipped?[dir] = mf;
      } else {
        failed[dir] = L.pluginErrDuplicateId(mf.id);
      }
      continue;
    }

    if (mf.minAppVersion.isNotEmpty &&
        compareVersions(appVersion, mf.minAppVersion) < 0) {
      failed[dir] = L.pluginErrMinVersionSimple(mf.info.name, mf.minAppVersion);
      continue;
    }

    if (!ids.add(mf.id)) {
      failed[dir] = L.pluginErrDuplicateId(mf.id);
      continue;
    }

    try {
      final summary = AppearanceValidator.check(dir, mf);
      final spec = AppearanceSpec.parseFromDir(dir, mf);
      loaded.add(
        InstalledAppearance(
          dir: dir,
          manifest: mf,
          summary: summary,
          spec: spec,
        ),
      );
    } on AppearanceError catch (e) {
      failed[dir] = e.message;
    } catch (e) {
      failed[dir] = '$e';
    }
  }
  return (loaded: loaded, failed: failed);
}

final _loadedFonts = <String>{};

/// Activates [installed] at [variantId], registering bundled fonts via [FontLoader]
/// under content-hashed family names so reloads never collide with cached fonts.
Future<ActiveAppearance> activateAppearance(
  InstalledAppearance installed, {
  String? variantId,
  bool? preferDark,
  bool loadFonts = true,
  Map<String, String> optionValues = const {},
}) async {
  final spec = installed.spec;
  final variant = spec.variantById(variantId, preferDark: preferDark);
  final components = spec.resolveComponents(optionValues);

  // 1. Resolve & register font slots
  final resolvedFamilies = <String, String>{};
  for (final slot in const ['body', 'semi', 'wide']) {
    final fs = spec.fonts[slot];
    if (fs == null || fs.aliasOf != null) continue;
    if (fs.systemFamily != null && fs.systemFamily!.isNotEmpty) {
      resolvedFamilies[slot] = fs.systemFamily!;
      continue;
    }
    if (fs.filesByWeight.isEmpty) continue;
    final bytesList = <Uint8List>[];
    final hashInput = BytesBuilder(copy: false);
    for (final entry
        in fs.filesByWeight.entries.toList()
          ..sort((a, b) => a.key.compareTo(b.key))) {
      final f = AppearanceValidator.safeFileInside(installed.dir, entry.value);
      if (f == null) continue;
      final b = f.readAsBytesSync();
      if (!AppearanceValidator.validateSfntFont(b)) continue;
      bytesList.add(b);
      hashInput.add(b);
    }
    if (bytesList.isEmpty) continue;
    final digest = crypto.sha1
        .convert(hashInput.takeBytes())
        .toString()
        .substring(0, 10);
    final family = 'ypm-skin/${installed.id}/$slot/$digest';
    if (loadFonts && _loadedFonts.add(family)) {
      final loader = FontLoader(family);
      for (final b in bytesList) {
        loader.addFont(Future.value(ByteData.sublistView(b)));
      }
      await loader.load();
    }
    resolvedFamilies[slot] = family;
  }
  // Resolve aliases (e.g. "semi": "body")
  for (final slot in const ['body', 'semi', 'wide']) {
    final alias = spec.fonts[slot]?.aliasOf;
    if (alias != null && resolvedFamilies.containsKey(alias)) {
      resolvedFamilies[slot] = resolvedFamilies[alias]!;
    }
  }

  // 2. Index local icon files (no decoding yet)
  final iconFiles = <String, File>{};
  if (spec.icons.dir.isNotEmpty) {
    final baseDir = p.normalize(p.join(installed.dir, spec.icons.dir));
    final dirObj = Directory(baseDir);
    if (p.isWithin(installed.dir, baseDir) && dirObj.existsSync()) {
      for (final e in dirObj.listSync(recursive: true, followLinks: false)) {
        if (e is! File) continue;
        final relFromRoot = p.posix.normalize(
          p.relative(e.path, from: installed.dir).replaceAll(r'\', '/'),
        );
        final safe = AppearanceValidator.safeFileInside(
          installed.dir,
          relFromRoot,
        );
        if (safe == null) continue;
        final relFromIcons = p.posix.normalize(
          p.relative(e.path, from: baseDir).replaceAll(r'\', '/'),
        );
        final ext = p.extension(relFromIcons).toLowerCase();
        if (ext != '.svg' && ext != '.png') continue;
        final withoutExt = relFromIcons.substring(
          0,
          relFromIcons.length - ext.length,
        );
        // Prefer PNG over SVG for exact size buckets, SVG otherwise
        if (ext == '.png' || !iconFiles.containsKey(withoutExt)) {
          iconFiles[withoutExt] = safe;
        }
      }
    }
  }

  // 3. Resolve declared image files
  final imageFiles = <String, File>{};
  for (final e in spec.images.entries) {
    final f = AppearanceValidator.safeFileInside(installed.dir, e.value);
    if (f != null) imageFiles[e.key] = f;
  }

  return ActiveAppearance(
    installed: installed,
    variant: variant,
    components: components,
    fontFamilies: resolvedFamilies,
    iconFiles: iconFiles,
    iconTint: spec.icons.tint,
    imageFiles: imageFiles,
  );
}
