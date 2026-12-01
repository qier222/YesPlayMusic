// Appearance specification: color tokens, fonts, typography, shape, motion, cover tinting,
// variants, components, and surface templates.
//
// All fields are optional and merge cleanly on top of the built-in dark or light base.

import 'dart:convert';

import '../platform/io.dart';

import 'package:flutter/widgets.dart';

import '../l10n/l10n.dart';
import '../plugin/manifest.dart';
import 'components.dart';
import 'template.dart';
import 'validator.dart';

/// Color tokens for the entire app ("Color Tokens · dark / light").
@immutable
class Palette {
  const Palette({
    required this.dark,
    required this.ground,
    required this.surface,
    required this.raised,
    required this.hover,
    required this.line,
    required this.ink,
    required this.muted,
    required this.faint,
    required this.thumb,
    required this.floating,
    required this.tip,
  });

  final bool dark;
  final Color ground; // page background
  final Color surface; // cards, list hover
  final Color raised; // buttons, inputs, tracks
  final Color hover; // button hover
  final Color line; // dividers
  final Color ink; // primary text, icons
  final Color muted; // secondary text
  final Color faint; // tertiary text
  final Color thumb; // segment selection / switch knob
  final Color floating; // mini player bar
  final Color tip; // tooltip pill

  static const darkPalette = Palette(
    dark: true,
    ground: Color(0xFF0B0B0D),
    surface: Color(0xFF18181B),
    raised: Color(0xFF242428),
    hover: Color(0xFF303036),
    line: Color(0x0FFFFFFF),
    ink: Color(0xFFF7F7F8),
    muted: Color(0xFFA1A1AA),
    faint: Color(0xFF85858F),
    thumb: Color(0xFFF7F7F8),
    floating: Color(0xFF18181B),
    tip: Color(0xFF2E2E33),
  );

  static const lightPalette = Palette(
    dark: false,
    ground: Color(0xFFFFFFFF),
    surface: Color(0xFFF4F4F5),
    raised: Color(0xFFE4E4E7),
    hover: Color(0xFFD9D9DE),
    line: Color(0x0A0B0B0D),
    ink: Color(0xFF0B0B0D),
    muted: Color(0xFF52525B),
    faint: Color(0xFF71717A),
    thumb: Color(0xFFFFFFFF),
    floating: Color(0xFFFFFFFF),
    tip: Color(0xFF2E2E33),
  );

  Palette copyWith({
    bool? dark,
    Color? ground,
    Color? surface,
    Color? raised,
    Color? hover,
    Color? line,
    Color? ink,
    Color? muted,
    Color? faint,
    Color? thumb,
    Color? floating,
    Color? tip,
  }) => Palette(
    dark: dark ?? this.dark,
    ground: ground ?? this.ground,
    surface: surface ?? this.surface,
    raised: raised ?? this.raised,
    hover: hover ?? this.hover,
    line: line ?? this.line,
    ink: ink ?? this.ink,
    muted: muted ?? this.muted,
    faint: faint ?? this.faint,
    thumb: thumb ?? this.thumb,
    floating: floating ?? this.floating,
    tip: tip ?? this.tip,
  );

  static Palette lerp(Palette a, Palette b, double t) => Palette(
    dark: t < 0.5 ? a.dark : b.dark,
    ground: Color.lerp(a.ground, b.ground, t) ?? b.ground,
    surface: Color.lerp(a.surface, b.surface, t) ?? b.surface,
    raised: Color.lerp(a.raised, b.raised, t) ?? b.raised,
    hover: Color.lerp(a.hover, b.hover, t) ?? b.hover,
    line: Color.lerp(a.line, b.line, t) ?? b.line,
    ink: Color.lerp(a.ink, b.ink, t) ?? b.ink,
    muted: Color.lerp(a.muted, b.muted, t) ?? b.muted,
    faint: Color.lerp(a.faint, b.faint, t) ?? b.faint,
    thumb: Color.lerp(a.thumb, b.thumb, t) ?? b.thumb,
    floating: Color.lerp(a.floating, b.floating, t) ?? b.floating,
    tip: Color.lerp(a.tip, b.tip, t) ?? b.tip,
  );
}

enum CornerStyle { squircle, rounded, sharp }

enum PageTransitionStyle { slide, fade, none }

enum CjkWeightMode { auto, off }

@immutable
class CoverTintTokens {
  const CoverTintTokens({
    this.enabled = true,
    this.saturation = 1.0,
    this.strength = 1.0,
  });

  final bool enabled;
  final double saturation; // 0..1 multiplier on cover saturation
  final double strength; // 0..1 blend weight over P.ground

  static const defaults = CoverTintTokens();
}

@immutable
class TypeTokens {
  const TypeTokens({
    this.weightDelta = 0,
    this.sizeScale = 1.0,
    this.letterSpacing = 0.0,
    this.cjkWeight = CjkWeightMode.auto,
  });

  final int weightDelta; // -300..+300
  final double sizeScale; // 0.85..1.25
  final double letterSpacing; // -1..2
  final CjkWeightMode cjkWeight;

  static const defaults = TypeTokens();
}

@immutable
class ShapeTokens {
  const ShapeTokens({
    this.corner = CornerStyle.squircle,
    this.radiusScale = 1.0,
    this.borderWidth = 0.0,
  });

  final CornerStyle corner;
  final double radiusScale; // 0..1.5
  final double borderWidth; // 0..3

  static const defaults = ShapeTokens();
}

@immutable
class MotionTokens {
  const MotionTokens({
    this.durationScale = 1.0,
    this.bounce = 0.3,
    this.pageTransition = PageTransitionStyle.slide,
  });

  final double durationScale; // 0..2
  final double bounce; // 0..0.6
  final PageTransitionStyle pageTransition;

  static const defaults = MotionTokens();
}

/// Complete resolved token set for a variant.
@immutable
class AppearanceTokens {
  const AppearanceTokens({
    required this.palette,
    this.accent,
    this.heart = const Color(0xFFFF5C7A),
    this.swatches,
    this.cover = CoverTintTokens.defaults,
    this.type = TypeTokens.defaults,
    this.shape = ShapeTokens.defaults,
    this.motion = MotionTokens.defaults,
  });

  final Palette palette;
  final Color? accent;
  final Color heart;
  final List<Color>? swatches;
  final CoverTintTokens cover;
  final TypeTokens type;
  final ShapeTokens shape;
  final MotionTokens motion;

  static const builtInDark = AppearanceTokens(palette: Palette.darkPalette);
  static const builtInLight = AppearanceTokens(palette: Palette.lightPalette);

  factory AppearanceTokens.fromJson(
    Map<String, Object?> j, {
    required bool darkBase,
    required List<String> warnings,
  }) {
    final base = darkBase ? Palette.darkPalette : Palette.lightPalette;
    _warnUnknownKeys(
      j,
      const {'colors', 'swatches', 'cover', 'type', 'shape', 'motion'},
      'tokens',
      warnings,
    );

    Color? colorOf(Map<String, Object?> m, String k) {
      if (!m.containsKey(k)) return null;
      final v = m[k];
      if (v is! String) throw FormatException('Invalid color for "$k"');
      final c = parseHexColor(v);
      if (c == null) throw FormatException('Invalid hex color "$v" for "$k"');
      return c;
    }

    var pal = base;
    Color? accent;
    var heart = const Color(0xFFFF5C7A);
    if (j['colors'] is Map<String, Object?>) {
      final cm = j['colors'] as Map<String, Object?>;
      _warnUnknownKeys(
        cm,
        const {
          'ground',
          'surface',
          'raised',
          'hover',
          'line',
          'ink',
          'muted',
          'faint',
          'thumb',
          'floating',
          'tip',
          'accent',
          'heart',
        },
        'colors',
        warnings,
      );
      pal = base.copyWith(
        ground: colorOf(cm, 'ground'),
        surface: colorOf(cm, 'surface'),
        raised: colorOf(cm, 'raised'),
        hover: colorOf(cm, 'hover'),
        line: colorOf(cm, 'line'),
        ink: colorOf(cm, 'ink'),
        muted: colorOf(cm, 'muted'),
        faint: colorOf(cm, 'faint'),
        thumb: colorOf(cm, 'thumb'),
        floating: colorOf(cm, 'floating'),
        tip: colorOf(cm, 'tip'),
      );
      accent = colorOf(cm, 'accent');
      heart = colorOf(cm, 'heart') ?? heart;
    }

    List<Color>? swatches;
    if (j['swatches'] is List) {
      final list = <Color>[];
      for (final x in j['swatches'] as List) {
        if (x is! String) throw const FormatException('Invalid swatch entry');
        final c = parseHexColor(x);
        if (c == null) throw FormatException('Invalid hex swatch "$x"');
        list.add(c);
        if (list.length >= 12) break;
      }
      if (list.isNotEmpty) swatches = list;
    }

    var cover = CoverTintTokens.defaults;
    if (j['cover'] is Map<String, Object?>) {
      final m = j['cover'] as Map<String, Object?>;
      _warnUnknownKeys(
        m,
        const {'enabled', 'saturation', 'strength'},
        'cover',
        warnings,
      );
      cover = CoverTintTokens(
        enabled: m['enabled'] is bool ? m['enabled'] as bool : true,
        saturation: _clampD(m['saturation'], 0, 1, 1.0),
        strength: _clampD(m['strength'], 0, 1, 1.0),
      );
    }

    var type = TypeTokens.defaults;
    if (j['type'] is Map<String, Object?>) {
      final m = j['type'] as Map<String, Object?>;
      _warnUnknownKeys(
        m,
        const {'weightDelta', 'sizeScale', 'letterSpacing', 'cjkWeight'},
        'type',
        warnings,
      );
      type = TypeTokens(
        weightDelta: _clampI(m['weightDelta'], -300, 300, 0),
        sizeScale: _clampD(m['sizeScale'], 0.85, 1.25, 1.0),
        letterSpacing: _clampD(m['letterSpacing'], -1.0, 2.0, 0.0),
        cjkWeight: m['cjkWeight'] == 'off'
            ? CjkWeightMode.off
            : CjkWeightMode.auto,
      );
    }

    var shape = ShapeTokens.defaults;
    if (j['shape'] is Map<String, Object?>) {
      final m = j['shape'] as Map<String, Object?>;
      _warnUnknownKeys(
        m,
        const {'corner', 'radiusScale', 'borderWidth'},
        'shape',
        warnings,
      );
      shape = ShapeTokens(
        corner: switch (m['corner']) {
          'rounded' => CornerStyle.rounded,
          'sharp' => CornerStyle.sharp,
          'squircle' || null => CornerStyle.squircle,
          final other => () {
            warnings.add('Invalid shape.corner "$other"');
            return CornerStyle.squircle;
          }(),
        },
        radiusScale: _clampD(m['radiusScale'], 0.0, 1.5, 1.0),
        borderWidth: _clampD(m['borderWidth'], 0.0, 3.0, 0.0),
      );
    }

    var motion = MotionTokens.defaults;
    if (j['motion'] is Map<String, Object?>) {
      final m = j['motion'] as Map<String, Object?>;
      _warnUnknownKeys(
        m,
        const {'durationScale', 'bounce', 'pageTransition'},
        'motion',
        warnings,
      );
      motion = MotionTokens(
        durationScale: _clampD(m['durationScale'], 0.0, 2.0, 1.0),
        bounce: _clampD(m['bounce'], 0.0, 0.6, 0.3),
        pageTransition: switch (m['pageTransition']) {
          'fade' => PageTransitionStyle.fade,
          'none' => PageTransitionStyle.none,
          'slide' || null => PageTransitionStyle.slide,
          final other => () {
            warnings.add('Invalid motion.pageTransition "$other"');
            return PageTransitionStyle.slide;
          }(),
        },
      );
    }

    return AppearanceTokens(
      palette: pal,
      accent: accent,
      heart: heart,
      swatches: swatches,
      cover: cover,
      type: type,
      shape: shape,
      motion: motion,
    );
  }
}

/// Font mapping for one slot (`body`, `semi`, `wide`).
@immutable
class FontSlotSpec {
  const FontSlotSpec({
    this.systemFamily,
    this.aliasOf,
    this.filesByWeight = const {},
  });

  final String? systemFamily;
  final String? aliasOf; // 'body' | 'semi' | 'wide'
  final Map<int, String> filesByWeight; // weight -> relative file path
}

@immutable
class IconPackSpec {
  const IconPackSpec({this.dir = '', this.tint = true});
  final String dir;
  final bool tint;
}

@immutable
class VariantSpec {
  const VariantSpec({
    required this.id,
    required this.name,
    required this.darkBase,
    required this.tokens,
  });

  final String id;
  final String name;
  final bool darkBase;
  final AppearanceTokens tokens;
}

@immutable
class AppearanceOptionChoice {
  const AppearanceOptionChoice({required this.value, required this.label});
  final String value;
  final String label;
}

/// A data-only user-configurable option declared by an appearance plugin in `appearance.json`.
/// Bound to a `components.<...>` path so user choices override component layout/styling without code.
@immutable
class AppearanceOption {
  const AppearanceOption({
    required this.key,
    required this.target,
    required this.label,
    this.help = '',
    this.type = 'select',
    this.defaultValue = '',
    this.choices = const [],
  });

  final String key;
  final String target;
  final String label;
  final String help;

  /// `'select'` or `'boolean'`.
  final String type;
  final String defaultValue;
  final List<AppearanceOptionChoice> choices;
}

/// Fully parsed appearance package specification (before decoding fonts/icons).
@immutable
class AppearanceSpec {
  const AppearanceSpec({
    required this.variants,
    this.fonts = const {},
    this.icons = const IconPackSpec(),
    this.images = const {},
    this.components = ComponentsConfig.defaults,
    this.rawComponents = const {},
    this.options = const [],
    this.surfaces = const {},
    this.localesDir = '',
    this.warnings = const [],
  });

  final List<VariantSpec> variants;
  final Map<String, FontSlotSpec> fonts; // keys: body, semi, wide
  final IconPackSpec icons;
  final Map<String, String> images; // key -> relative file path
  final ComponentsConfig components;
  final Map<String, Object?> rawComponents;
  final List<AppearanceOption> options;
  final Map<String, SurfaceTemplate> surfaces;
  final String localesDir;
  final List<String> warnings;

  /// Resolves [ComponentsConfig] by merging user-chosen [optionValues] onto [rawComponents].
  ComponentsConfig resolveComponents(Map<String, String> optionValues) {
    if (options.isEmpty) return components;
    final merged = _deepCopyMap(rawComponents);
    var changed = false;
    for (final opt in options) {
      final raw = optionValues[opt.key] ?? opt.defaultValue;
      if (raw.isEmpty && opt.type != 'boolean') continue;
      final Object? value;
      if (opt.type == 'boolean') {
        value = raw == 'true';
      } else {
        final valid = opt.choices.any((c) => c.value == raw);
        final resolved = valid ? raw : opt.defaultValue;
        if (resolved.isEmpty) continue;
        value = resolved;
      }
      if (_setComponentPath(merged, opt.target, value)) {
        changed = true;
      }
    }
    if (!changed) return components;
    return ComponentsConfig.fromJson(merged, <String>[]);
  }

  VariantSpec variantById(String? id, {bool? preferDark}) {
    if (variants.isEmpty) {
      return const VariantSpec(
        id: 'default',
        name: 'Default',
        darkBase: true,
        tokens: AppearanceTokens.builtInDark,
      );
    }
    if (id != null && id.isNotEmpty) {
      for (final v in variants) {
        if (v.id == id) return v;
      }
    }
    if (preferDark != null) {
      for (final v in variants) {
        if (v.darkBase == preferDark) return v;
      }
    }
    return variants.first;
  }

  bool get hasDarkAndLight =>
      variants.any((v) => v.darkBase) && variants.any((v) => !v.darkBase);

  /// Parses `appearance.json` and all referenced JSON files under [dir].
  /// Throws [AppearanceError] on invalid JSON, bad paths, or invalid surface templates.
  static AppearanceSpec parseFromDir(String dir, PluginManifest manifest) {
    final warnings = <String>[];
    final appFile = AppearanceValidator.safeFileInside(
      dir,
      manifest.appearance,
    );
    if (appFile == null) {
      throw AppearanceError(L.appearanceErrFile(manifest.appearance));
    }
    final raw = _readJsonObj(appFile, manifest.appearance);
    _warnUnknownKeys(
      raw,
      const {
        'schema',
        'base',
        'tokens',
        'variants',
        'fonts',
        'icons',
        'images',
        'components',
        'options',
        'surfaces',
        'locales',
      },
      'appearance',
      warnings,
    );

    // 1. Variants / tokens
    final variants = <VariantSpec>[];
    if (raw['variants'] is List && (raw['variants'] as List).isNotEmpty) {
      final seenIds = <String>{};
      for (final item in raw['variants'] as List) {
        if (item is! Map<String, Object?>) continue;
        final id = item['id'] is String ? (item['id'] as String).trim() : '';
        final name = item['name'] is String
            ? (item['name'] as String).trim()
            : id;
        if (id.isEmpty || !seenIds.add(id)) continue;
        final darkBase = item['base'] != 'light';
        final tokObj = _resolveObjectOrFile(
          dir,
          item['tokens'],
          'variants.$id.tokens',
        );
        try {
          final tokens = tokObj != null
              ? AppearanceTokens.fromJson(
                  tokObj,
                  darkBase: darkBase,
                  warnings: warnings,
                )
              : (darkBase
                    ? AppearanceTokens.builtInDark
                    : AppearanceTokens.builtInLight);
          variants.add(
            VariantSpec(id: id, name: name, darkBase: darkBase, tokens: tokens),
          );
        } on FormatException catch (e) {
          throw AppearanceError(L.appearanceErrJson('variants.$id', e.message));
        }
      }
    }
    if (variants.isEmpty) {
      final darkBase = raw['base'] != 'light';
      final tokObj = _resolveObjectOrFile(dir, raw['tokens'], 'tokens');
      try {
        final tokens = tokObj != null
            ? AppearanceTokens.fromJson(
                tokObj,
                darkBase: darkBase,
                warnings: warnings,
              )
            : (darkBase
                  ? AppearanceTokens.builtInDark
                  : AppearanceTokens.builtInLight);
        variants.add(
          VariantSpec(
            id: darkBase ? 'dark' : 'light',
            name: manifest.info.name,
            darkBase: darkBase,
            tokens: tokens,
          ),
        );
      } on FormatException catch (e) {
        throw AppearanceError(L.appearanceErrJson('tokens', e.message));
      }
    }

    // 2. Fonts
    final fonts = <String, FontSlotSpec>{};
    if (raw['fonts'] is Map<String, Object?>) {
      final fm = raw['fonts'] as Map<String, Object?>;
      for (final slot in const ['body', 'semi', 'wide']) {
        final v = fm[slot];
        if (v == null) continue;
        if (v is String) {
          if (const {'body', 'semi', 'wide'}.contains(v)) {
            fonts[slot] = FontSlotSpec(aliasOf: v);
          } else {
            fonts[slot] = FontSlotSpec(systemFamily: v);
          }
        } else if (v is Map<String, Object?>) {
          if (v['system'] is String) {
            fonts[slot] = FontSlotSpec(systemFamily: v['system'] as String);
          } else {
            final files = <int, String>{};
            void addFontFile(int weight, String rel) {
              if (!RegExp(
                    r'\.(ttf|otf)$',
                    caseSensitive: false,
                  ).hasMatch(rel) ||
                  AppearanceValidator.safeFileInside(dir, rel) == null) {
                throw AppearanceError(L.appearanceErrFont(rel));
              }
              files[weight] = rel;
            }

            for (final e in v.entries) {
              if (e.key == 'file' && e.value is String) {
                addFontFile(400, e.value as String);
              } else if (e.key == 'weights' && e.value is Map) {
                for (final we in (e.value as Map).entries) {
                  final w = int.tryParse('${we.key}');
                  if (w != null && we.value is String) {
                    addFontFile(w, we.value as String);
                  }
                }
              } else {
                final w = int.tryParse(e.key);
                if (w != null && e.value is String) {
                  addFontFile(w, e.value as String);
                }
              }
            }
            if (files.isNotEmpty) {
              fonts[slot] = FontSlotSpec(filesByWeight: files);
            }
          }
        }
      }
    }

    // 3. Icons
    var icons = const IconPackSpec();
    if (raw['icons'] is Map<String, Object?>) {
      final im = raw['icons'] as Map<String, Object?>;
      final iconDir = im['dir'] is String ? (im['dir'] as String).trim() : '';
      if (iconDir.isNotEmpty && !PluginManifest.safeRelative(iconDir)) {
        throw AppearanceError(L.appearanceErrFile(iconDir));
      }
      icons = IconPackSpec(
        dir: iconDir,
        tint: im['tint'] is bool ? im['tint'] as bool : true,
      );
    }

    // 4. Declared images
    final images = <String, String>{};
    if (raw['images'] is Map<String, Object?>) {
      for (final e in (raw['images'] as Map<String, Object?>).entries) {
        if (e.value is! String) continue;
        final rel = e.value as String;
        if (!RegExp(
              r'\.(png|jpe?g|webp)$',
              caseSensitive: false,
            ).hasMatch(rel) ||
            AppearanceValidator.safeFileInside(dir, rel) == null) {
          throw AppearanceError(L.appearanceErrImage(rel));
        }
        images[e.key] = rel;
      }
    }

    // 5. Components
    var components = ComponentsConfig.defaults;
    final compObj = _resolveObjectOrFile(dir, raw['components'], 'components');
    final rawComponents = compObj != null
        ? _deepCopyMap(compObj)
        : const <String, Object?>{};
    if (compObj != null) {
      components = ComponentsConfig.fromJson(compObj, warnings);
    }

    // 5b. Data-only user options bound to components.* paths
    final options = _parseOptions(raw['options'], warnings);

    // 6. Surfaces
    final surfaces = <String, SurfaceTemplate>{};
    if (raw['surfaces'] is Map<String, Object?>) {
      for (final e in (raw['surfaces'] as Map<String, Object?>).entries) {
        final name = e.key;
        final obj = _resolveObjectOrFile(dir, e.value, 'surfaces.$name');
        if (obj == null) continue;
        try {
          surfaces[name] = SurfaceTemplate.parse(
            name,
            obj,
            declaredImages: images.keys.toSet(),
          );
        } on FormatException catch (err) {
          throw AppearanceError(L.appearanceErrSurface(name, err.message));
        }
      }
    }

    final localesDir = raw['locales'] is String
        ? (raw['locales'] as String).trim()
        : 'locales';
    if (localesDir.isNotEmpty && !PluginManifest.safeRelative(localesDir)) {
      throw AppearanceError(L.appearanceErrFile(localesDir));
    }

    return AppearanceSpec(
      variants: variants,
      fonts: fonts,
      icons: icons,
      images: images,
      components: components,
      rawComponents: rawComponents,
      options: options,
      surfaces: surfaces,
      localesDir: localesDir,
      warnings: warnings,
    );
  }

  static Map<String, Object?> _readJsonObj(File f, String label) {
    final Object? decoded;
    try {
      decoded = jsonDecode(f.readAsStringSync());
    } on FormatException catch (e) {
      throw AppearanceError(L.appearanceErrJson(label, e.message));
    } on FileSystemException catch (e) {
      throw AppearanceError(L.appearanceErrJson(label, e.message));
    }
    if (decoded is! Map<String, Object?>) {
      throw AppearanceError(L.appearanceErrJson(label, 'must be an object'));
    }
    return decoded;
  }

  static Map<String, Object?>? _resolveObjectOrFile(
    String dir,
    Object? raw,
    String label,
  ) {
    if (raw == null) return null;
    if (raw is Map<String, Object?>) return raw;
    if (raw is String) {
      final f = AppearanceValidator.safeFileInside(dir, raw);
      if (f == null) {
        throw AppearanceError(L.appearanceErrFile(raw));
      }
      return _readJsonObj(f, raw);
    }
    throw AppearanceError(
      L.appearanceErrJson(label, 'expected object or path'),
    );
  }
}

void _warnUnknownKeys(
  Map<String, Object?> j,
  Set<String> allowed,
  String scope,
  List<String> warnings,
) {
  for (final k in j.keys) {
    if (!allowed.contains(k)) {
      warnings.add('Unknown key "$scope.$k" ignored');
    }
  }
}

double _clampD(Object? v, double min, double max, double fallback) =>
    v is num && v.isFinite ? v.toDouble().clamp(min, max) : fallback;

int _clampI(Object? v, int min, int max, int fallback) =>
    v is num && v.isFinite ? v.round().clamp(min, max) : fallback;

final _optionTargetRe = RegExp(r'^components(?:\.[a-zA-Z][a-zA-Z0-9_]*)+$');

List<AppearanceOption> _parseOptions(Object? raw, List<String> warnings) {
  if (raw is! List) return const [];
  final out = <AppearanceOption>[];
  final seen = <String>{};
  for (final item in raw) {
    if (item is! Map<String, Object?>) continue;
    final key = item['key'] is String ? (item['key'] as String).trim() : '';
    final target = item['target'] is String
        ? (item['target'] as String).trim()
        : '';
    final label = item['label'] is String
        ? (item['label'] as String).trim()
        : '';
    if (key.isEmpty || label.isEmpty || !_optionTargetRe.hasMatch(target)) {
      warnings.add('Invalid appearance option "$key" ignored');
      continue;
    }
    if (!seen.add(key)) continue;
    final type = item['type'] == 'boolean' ? 'boolean' : 'select';
    final help = item['help'] is String ? (item['help'] as String).trim() : '';
    final defaultRaw = item['default'];
    final defaultValue = defaultRaw is bool
        ? (defaultRaw ? 'true' : 'false')
        : (defaultRaw is String ? defaultRaw : '');
    final choices = <AppearanceOptionChoice>[];
    if (type == 'select') {
      final rawChoices = item['choices'] ?? item['options'];
      if (rawChoices is List) {
        for (final c in rawChoices) {
          if (c is! Map<String, Object?>) continue;
          final v = c['value'] is String ? c['value'] as String : '';
          final l = c['label'] is String ? (c['label'] as String).trim() : '';
          if (v.isEmpty || l.isEmpty) continue;
          choices.add(AppearanceOptionChoice(value: v, label: l));
        }
      }
      if (choices.isEmpty) {
        warnings.add('Select appearance option "$key" has no choices');
        continue;
      }
    }
    out.add(
      AppearanceOption(
        key: key,
        target: target,
        label: label,
        help: help,
        type: type,
        defaultValue: defaultValue.isNotEmpty
            ? defaultValue
            : (type == 'boolean' ? 'false' : choices.first.value),
        choices: choices,
      ),
    );
  }
  return out;
}

Map<String, Object?> _deepCopyMap(Map<String, Object?> src) => {
  for (final e in src.entries)
    e.key: e.value is Map<String, Object?>
        ? _deepCopyMap(e.value as Map<String, Object?>)
        : e.value,
};

bool _setComponentPath(
  Map<String, Object?> root,
  String target,
  Object? value,
) {
  if (!target.startsWith('components.')) return false;
  final segs = target.substring('components.'.length).split('.');
  if (segs.isEmpty || segs.any((s) => s.isEmpty)) return false;
  var cur = root;
  for (var i = 0; i < segs.length - 1; i++) {
    final k = segs[i];
    final next = cur[k];
    if (next is Map<String, Object?>) {
      cur = next;
    } else {
      final created = <String, Object?>{};
      cur[k] = created;
      cur = created;
    }
  }
  cur[segs.last] = value;
  return true;
}
