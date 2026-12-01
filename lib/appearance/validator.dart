// Security validator for data-only Appearance packages.
//
// Runs at both install time and load time (defense in depth):
// - Enforces strict file extension allowlist (rejects JS, native binaries, scripts, etc.)
// - Rejects symlinks and path escapes
// - Enforces total package size, file count, and directory depth limits
// - Parses raster headers (PNG/JPEG/WebP) before decoding to bound dimensions (<= 4096x4096)
// - Sanitizes SVGs via XML parsing (no DOCTYPE, ENTITY, script, foreignObject, on* attrs, external refs)
// - Validates TTF/OTF sfnt structure and table bounds without decoding glyphs into the OS font engine

import 'dart:convert';
import '../platform/io.dart';
import 'dart:typed_data';

import 'package:path/path.dart' as p;
import 'package:xml/xml.dart';

import '../l10n/l10n.dart';
import '../plugin/manifest.dart';

/// Hard package-level and asset-level security caps.
const int maxAppearanceBytes = 20 * 1024 * 1024;
const int maxAppearanceFiles = 500;
const int maxAppearanceDepth = 8;
const int maxJsonBytes = 1 * 1024 * 1024;
const int maxRasterBytes = 4 * 1024 * 1024;
const int maxRasterDim = 4096;
const int maxSvgBytes = 512 * 1024;
const int maxSvgElements = 256;
const int maxFontBytes = 4 * 1024 * 1024;
const int maxFontFiles = 8;
const int maxDocBytes = 256 * 1024;

const _rasterExts = {'.png', '.jpg', '.jpeg', '.webp'};
const _fontExts = {'.ttf', '.otf'};
const _docExts = {'.md', '.txt'};

/// Strict allowlist of static geometric SVG tags (no script, foreignObject, use, filter, style, animation).
const _allowedSvgTags = {
  'svg',
  'g',
  'path',
  'circle',
  'ellipse',
  'rect',
  'line',
  'polyline',
  'polygon',
  'defs',
  'lineargradient',
  'radialgradient',
  'stop',
  'clippath',
  'mask',
  'title',
  'desc',
};

/// OpenType tables that embed raw SVG or raster bitmaps outside the outline rasterizer.
const _disallowedSfntTables = {'SVG ', 'CBDT', 'CBLC', 'sbix'};

class AppearanceError implements Exception {
  AppearanceError(this.message);
  final String message;

  @override
  String toString() => message;
}

/// Summary extracted by [AppearanceValidator.check] without decoding any visual assets.
class AppearanceSummary {
  const AppearanceSummary({
    required this.fontCount,
    required this.iconCount,
    required this.imageCount,
    required this.surfaceNames,
    required this.variantNames,
  });

  final int fontCount;
  final int iconCount;
  final int imageCount;
  final List<String> surfaceNames;
  final List<String> variantNames;
}

class AppearanceValidator {
  const AppearanceValidator._();

  /// Validates the entire package rooted at [dir] and returns its summary.
  /// Throws [AppearanceError] on any security, format, or cap violation.
  static AppearanceSummary check(String dir, PluginManifest manifest) {
    if (!manifest.isAppearance) {
      throw AppearanceError(L.pluginErrManifestKind(manifest.kind.name));
    }
    final rootDir = Directory(dir);
    if (!rootDir.existsSync()) {
      throw AppearanceError(L.pluginErrNoManifestDir(p.basename(dir)));
    }
    final realRoot = rootDir.resolveSymbolicLinksSync();

    var totalBytes = 0;
    var totalFiles = 0;
    var fontFiles = 0;
    final rasterPaths = <String>{};
    final svgPaths = <String>{};
    final fontPaths = <String>{};

    void walk(Directory current, int depth) {
      if (depth > maxAppearanceDepth) {
        throw AppearanceError(L.appearanceErrTooLarge);
      }
      final entries = current.listSync(followLinks: false);
      for (final e in entries) {
        final name = p.basename(e.path);
        // Ignore OS metadata junk files like .DS_Store; reject other hidden executables.
        if (name == '.DS_Store' || name == 'Thumbs.db') continue;
        final rel = p.posix.normalize(
          p.relative(e.path, from: dir).replaceAll(r'\', '/'),
        );
        if (e is Link) {
          throw AppearanceError(L.appearanceErrSymlink(rel));
        }
        if (e is Directory) {
          walk(e, depth + 1);
          continue;
        }
        if (e is! File) continue;

        final realFile = e.resolveSymbolicLinksSync();
        if (!p.isWithin(realRoot, realFile)) {
          throw AppearanceError(L.appearanceErrSymlink(rel));
        }
        // Harmless plain-text git metadata files included in GitHub source zipballs.
        if (depth == 0 &&
            (name == '.gitattributes' || name == '.gitignore') &&
            e.lengthSync() <= maxDocBytes) {
          continue;
        }

        totalFiles++;
        if (totalFiles > maxAppearanceFiles) {
          throw AppearanceError(L.appearanceErrTooLarge);
        }

        final size = e.lengthSync();
        totalBytes += size;
        if (totalBytes > maxAppearanceBytes) {
          throw AppearanceError(L.appearanceErrTooLarge);
        }

        final ext = p.extension(name).toLowerCase();
        final isLicense =
            ext.isEmpty && name.toUpperCase().startsWith('LICENSE');

        if (ext == '.json') {
          if (size > maxJsonBytes) {
            throw AppearanceError(L.appearanceErrTooLarge);
          }
        } else if (_rasterExts.contains(ext)) {
          if (size > maxRasterBytes) {
            throw AppearanceError(L.appearanceErrImage(rel));
          }
          final bytes = e.readAsBytesSync();
          if (!validateRasterHeader(bytes, ext)) {
            throw AppearanceError(L.appearanceErrImage(rel));
          }
          rasterPaths.add(rel);
        } else if (ext == '.svg') {
          if (size > maxSvgBytes) {
            throw AppearanceError(L.appearanceErrSvg(rel));
          }
          final bytes = e.readAsBytesSync();
          if (!validateSvgBytes(bytes)) {
            throw AppearanceError(L.appearanceErrSvg(rel));
          }
          svgPaths.add(rel);
        } else if (_fontExts.contains(ext)) {
          fontFiles++;
          if (fontFiles > maxFontFiles || size > maxFontBytes) {
            throw AppearanceError(L.appearanceErrFont(rel));
          }
          final bytes = e.readAsBytesSync();
          if (!validateSfntFont(bytes)) {
            throw AppearanceError(L.appearanceErrFont(rel));
          }
          fontPaths.add(rel);
        } else if (_docExts.contains(ext) || isLicense) {
          if (size > maxDocBytes) {
            throw AppearanceError(L.appearanceErrTooLarge);
          }
        } else {
          throw AppearanceError(L.appearanceErrFile(rel));
        }
      }
    }

    walk(rootDir, 0);

    // Inspect appearance.json for summary metadata (variant names, declared surfaces/icons/images)
    final appFile = safeFileInside(dir, manifest.appearance);
    if (appFile == null) {
      throw AppearanceError(L.appearanceErrFile(manifest.appearance));
    }
    final variantNames = <String>[];
    final surfaceNames = <String>[];
    var iconCount = 0;
    var imageCount = 0;

    final Object? raw;
    try {
      raw = jsonDecode(appFile.readAsStringSync());
    } on FormatException catch (e) {
      throw AppearanceError(
        L.appearanceErrJson(manifest.appearance, e.message),
      );
    }
    if (raw is! Map<String, Object?>) {
      throw AppearanceError(
        L.appearanceErrJson(manifest.appearance, 'root must be an object'),
      );
    }
    if (raw['variants'] is List) {
      for (final v in raw['variants'] as List) {
        if (v is Map &&
            v['name'] is String &&
            (v['name'] as String).isNotEmpty) {
          variantNames.add(v['name'] as String);
        }
      }
    }
    if (raw['surfaces'] is Map) {
      for (final e in (raw['surfaces'] as Map).entries) {
        if (e.key is! String) continue;
        if (e.value is String) {
          final rel = e.value as String;
          if (!PluginManifest.safeRelative(rel)) {
            throw AppearanceError(L.appearanceErrFile(rel));
          }
          surfaceNames.add(e.key as String);
        } else if (e.value is Map) {
          surfaceNames.add(e.key as String);
        }
      }
    }
    if (raw['icons'] is Map && (raw['icons'] as Map)['dir'] is String) {
      final iconDir = p.posix.normalize(
        ((raw['icons'] as Map)['dir'] as String).replaceAll(r'\', '/'),
      );
      final prefix = iconDir.endsWith('/') ? iconDir : '$iconDir/';
      for (final path in [...svgPaths, ...rasterPaths]) {
        if (path.startsWith(prefix)) iconCount++;
      }
    } else {
      iconCount = svgPaths.length;
    }
    if (raw['images'] is Map) {
      imageCount = (raw['images'] as Map).length;
    } else {
      imageCount = rasterPaths.length;
      if (manifest.icon.isNotEmpty && rasterPaths.contains(manifest.icon)) {
        imageCount = (imageCount - 1).clamp(0, rasterPaths.length);
      }
    }

    return AppearanceSummary(
      fontCount: fontPaths.length,
      iconCount: iconCount,
      imageCount: imageCount,
      surfaceNames: surfaceNames..sort(),
      variantNames: variantNames,
    );
  }

  /// Resolves [rel] inside [dir] and ensures the canonical path stays within [dir] without symlinks.
  static File? safeFileInside(String dir, String rel) {
    if (!PluginManifest.safeRelative(rel)) return null;
    final clean = p.posix.normalize(rel.replaceAll(r'\', '/'));
    final candidate = p.normalize(p.join(dir, clean));
    if (!p.isWithin(dir, candidate)) return null;
    if (FileSystemEntity.isLinkSync(candidate)) return null;
    final f = File(candidate);
    if (!f.existsSync()) return null;
    try {
      final realRoot = Directory(dir).resolveSymbolicLinksSync();
      final realFile = f.resolveSymbolicLinksSync();
      return p.isWithin(realRoot, realFile) ? f : null;
    } on FileSystemException {
      return null;
    }
  }

  /// Validates SVG bytes: rejects DTD/entities, scripts, foreignObject, event handlers,
  /// external href/xlink:href references, and external url() references.
  static bool validateSvgBytes(Uint8List bytes) {
    if (bytes.isEmpty || bytes.length > maxSvgBytes) return false;
    final String text;
    try {
      text = utf8.decode(bytes);
    } catch (_) {
      return false;
    }
    final lower = text.toLowerCase();
    // Reject DTD / entity declarations before XML parsing to prevent XXE / billion laughs.
    if (lower.contains('<!doctype') || lower.contains('<!entity')) {
      return false;
    }
    final XmlDocument doc;
    try {
      doc = XmlDocument.parse(text);
    } catch (_) {
      return false;
    }
    final root = doc.rootElement;
    if (root.name.local.toLowerCase() != 'svg') return false;

    final urlRe = RegExp(r'''url\(\s*['"]?([^)'"\s]+)''', caseSensitive: false);
    final importRe = RegExp(r'@import\b', caseSensitive: false);
    final cssEscapeRe = RegExp(r'\\[0-9a-fA-F]');

    var elementCount = 0;
    for (final node in doc.descendants) {
      if (node is XmlDoctype || node is XmlProcessing) {
        if (node is XmlDoctype) return false;
        if (node is XmlProcessing && node.target.toLowerCase() != 'xml') {
          return false;
        }
      }
      if (node is XmlElement) {
        elementCount++;
        if (elementCount > maxSvgElements) return false;
        final tag = node.name.local.toLowerCase();
        if (!_allowedSvgTags.contains(tag)) return false;
        for (final attr in node.attributes) {
          final name = attr.name.local.toLowerCase();
          final val = attr.value.trim();
          final valLower = val.toLowerCase();
          if (name.startsWith('on')) return false;
          if (name == 'href') {
            if (!val.startsWith('#')) return false;
          }
          if (name == 'style' &&
              (importRe.hasMatch(val) || cssEscapeRe.hasMatch(val))) {
            return false;
          }
          for (final m in urlRe.allMatches(val)) {
            if (!(m[1] ?? '').startsWith('#')) return false;
          }
          if (valLower.startsWith('javascript:') ||
              valLower.startsWith('data:')) {
            return false;
          }
        }
      }
    }
    return true;
  }

  /// Parses PNG, JPEG, or WebP header dimensions and validates them against [maxRasterDim].
  static bool validateRasterHeader(Uint8List bytes, String ext) {
    final dims = readRasterDimensions(bytes, ext);
    if (dims == null) return false;
    final (w, h) = dims;
    return w > 0 && h > 0 && w <= maxRasterDim && h <= maxRasterDim;
  }

  /// Reads `(width, height)` from a PNG, JPEG, or WebP header without decoding pixels.
  static (int, int)? readRasterDimensions(Uint8List b, String ext) {
    final e = ext.toLowerCase();
    if (e == '.png') return _pngDims(b);
    if (e == '.jpg' || e == '.jpeg') return _jpegDims(b);
    if (e == '.webp') return _webpDims(b);
    return null;
  }

  static (int, int)? _pngDims(Uint8List b) {
    if (b.length < 24) return null;
    const sig = [0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A];
    for (var i = 0; i < 8; i++) {
      if (b[i] != sig[i]) return null;
    }
    // Chunk 0 must be IHDR
    if (b[12] != 0x49 || b[13] != 0x48 || b[14] != 0x44 || b[15] != 0x52) {
      return null;
    }
    final bd = ByteData.sublistView(b);
    return (bd.getUint32(16, Endian.big), bd.getUint32(20, Endian.big));
  }

  static (int, int)? _jpegDims(Uint8List b) {
    if (b.length < 4 || b[0] != 0xFF || b[1] != 0xD8) return null;
    var i = 2;
    while (i + 3 < b.length) {
      if (b[i] != 0xFF) return null;
      while (i < b.length && b[i] == 0xFF) {
        i++;
      }
      if (i >= b.length) return null;
      final marker = b[i++];
      if (marker == 0xD9 || marker == 0xDA) break;
      if (marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7)) continue;
      if (i + 1 >= b.length) return null;
      final len = (b[i] << 8) | b[i + 1];
      if (len < 2 || i + len > b.length) return null;
      // SOF0..SOF3, SOF5..SOF7, SOF9..SOF11, SOF13..SOF15
      final isSof =
          (marker >= 0xC0 && marker <= 0xC3) ||
          (marker >= 0xC5 && marker <= 0xC7) ||
          (marker >= 0xC9 && marker <= 0xCB) ||
          (marker >= 0xCD && marker <= 0xCF);
      if (isSof) {
        if (len < 7 || i + 7 > b.length) return null;
        final h = (b[i + 3] << 8) | b[i + 4];
        final w = (b[i + 5] << 8) | b[i + 6];
        return (w, h);
      }
      i += len;
    }
    return null;
  }

  static (int, int)? _webpDims(Uint8List b) {
    if (b.length < 30) return null;
    if (b[0] != 0x52 ||
        b[1] != 0x49 ||
        b[2] != 0x46 ||
        b[3] != 0x46 ||
        b[8] != 0x57 ||
        b[9] != 0x45 ||
        b[10] != 0x42 ||
        b[11] != 0x50) {
      return null;
    }
    final fourcc = String.fromCharCodes(b.sublist(12, 16));
    if (fourcc == 'VP8 ' && b.length >= 30) {
      if (b[23] != 0x9D || b[24] != 0x01 || b[25] != 0x2A) return null;
      final w = (b[26] | (b[27] << 8)) & 0x3FFF;
      final h = (b[28] | (b[29] << 8)) & 0x3FFF;
      return (w, h);
    }
    if (fourcc == 'VP8L' && b.length >= 25) {
      if (b[20] != 0x2F) return null;
      final bits = b[21] | (b[22] << 8) | (b[23] << 16) | (b[24] << 24);
      final w = (bits & 0x3FFF) + 1;
      final h = ((bits >> 14) & 0x3FFF) + 1;
      return (w, h);
    }
    if (fourcc == 'VP8X' && b.length >= 30) {
      final w = (b[24] | (b[25] << 8) | (b[26] << 16)) + 1;
      final h = (b[27] | (b[28] << 8) | (b[29] << 16)) + 1;
      return (w, h);
    }
    return null;
  }

  /// Structural validation for standalone TTF/OTF sfnt fonts (no collections or WOFF):
  /// checks sfnt signature, table count <= 64, table offset/length bounds within file,
  /// and presence of required OpenType/TrueType tables.
  static bool validateSfntFont(Uint8List b) {
    if (b.length < 12 || b.length > maxFontBytes) return false;
    final bd = ByteData.sublistView(b);
    final sfnt = bd.getUint32(0, Endian.big);
    // TrueType (0x00010000 or 'true') or OpenType CFF ('OTTO'). Rejects 'ttcf', 'wOFF', 'wOF2'.
    const isTtf = 0x00010000;
    const isTrue = 0x74727565; // 'true'
    const isOtto = 0x4F54544F; // 'OTTO'
    if (sfnt != isTtf && sfnt != isTrue && sfnt != isOtto) return false;

    final numTables = bd.getUint16(4, Endian.big);
    if (numTables == 0 || numTables > 64) return false;
    final dirEnd = 12 + numTables * 16;
    if (dirEnd > b.length) return false;

    final tags = <String>{};
    for (var i = 0; i < numTables; i++) {
      final rec = 12 + i * 16;
      final tag = String.fromCharCodes(b.sublist(rec, rec + 4));
      if (_disallowedSfntTables.contains(tag)) return false;
      final offset = bd.getUint32(rec + 8, Endian.big);
      final length = bd.getUint32(rec + 12, Endian.big);
      if (length == 0 || offset < dirEnd || offset + length > b.length) {
        return false;
      }
      tags.add(tag);
    }
    const required = {'cmap', 'head', 'hhea', 'hmtx', 'maxp', 'name', 'post'};
    if (!required.every(tags.contains)) return false;
    final hasTrueType = tags.contains('glyf') && tags.contains('loca');
    final hasCff = tags.contains('CFF ') || tags.contains('CFF2');
    return hasTrueType || hasCff;
  }
}
