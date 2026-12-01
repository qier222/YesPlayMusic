import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/appearance/components.dart';
import 'package:yesplaymusic/appearance/spec.dart';
import 'package:yesplaymusic/appearance/validator.dart';
import 'package:yesplaymusic/plugin/manifest.dart';

void main() {
  test(
    'merges partial tokens over base, clamps numbers, warns on unknown keys',
    () {
      final warnings = <String>[];
      final toks = AppearanceTokens.fromJson(
        {
          'colors': {
            'ground': '#121316',
            'accent': '#7AA2F7',
            'extraColor': '#FFFFFF',
          },
          'shape': {
            'corner': 'rounded',
            'radiusScale': 99.0,
            'borderWidth': -5,
          },
          'motion': {
            'durationScale': 5.0,
            'bounce': -1.0,
            'pageTransition': 'fade',
          },
          'type': {'sizeScale': 3.0, 'weightDelta': -900, 'cjkWeight': 'off'},
          'unknownTop': 123,
        },
        darkBase: true,
        warnings: warnings,
      );

      expect(toks.palette.ground, const Color(0xFF121316));
      expect(
        toks.palette.surface,
        Palette.darkPalette.surface,
      ); // inherited from base
      expect(toks.accent, const Color(0xFF7AA2F7));
      expect(toks.shape.corner, CornerStyle.rounded);
      expect(toks.shape.radiusScale, 1.5); // clamped
      expect(toks.shape.borderWidth, 0.0); // clamped
      expect(toks.motion.durationScale, 2.0); // clamped
      expect(toks.motion.bounce, 0.0); // clamped
      expect(toks.motion.pageTransition, PageTransitionStyle.fade);
      expect(toks.type.sizeScale, 1.25); // clamped
      expect(toks.type.weightDelta, -300); // clamped
      expect(toks.type.cjkWeight, CjkWeightMode.off);
      expect(warnings.length, greaterThanOrEqualTo(2));
    },
  );

  test('rejects invalid hex color strings', () {
    expect(
      () => AppearanceTokens.fromJson(
        {
          'colors': {'ground': 'not-a-color'},
        },
        darkBase: true,
        warnings: [],
      ),
      throwsFormatException,
    );
  });

  test('parses dual light/dark variants from directory', () {
    final dir = Directory.systemTemp.createTempSync('ypm-spec-');
    addTearDown(() => dir.deleteSync(recursive: true));
    const mfRaw = '{"id":"alice.dual","kind":"appearance","name":"Dual"}';
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(mfRaw);
    File(p.join(dir.path, 'appearance.json')).writeAsStringSync(
      jsonEncode({
        'variants': [
          {
            'id': 'ink',
            'name': 'Ink',
            'base': 'dark',
            'tokens': {
              'colors': {'ground': '#111111'},
            },
          },
          {
            'id': 'paper',
            'name': 'Paper',
            'base': 'light',
            'tokens': {
              'colors': {'ground': '#F4EFE6'},
            },
          },
        ],
      }),
    );
    final mf = PluginManifest.parse(mfRaw);
    final spec = AppearanceSpec.parseFromDir(dir.path, mf);
    expect(spec.hasDarkAndLight, isTrue);
    expect(spec.variantById(null, preferDark: false).id, 'paper');
    expect(
      spec.variantById('ink').tokens.palette.ground,
      const Color(0xFF111111),
    );
  });

  test('rejects missing referenced tokens file', () {
    final dir = Directory.systemTemp.createTempSync('ypm-spec-missing-');
    addTearDown(() => dir.deleteSync(recursive: true));
    const mfRaw = '{"id":"alice.bad","kind":"appearance","name":"Bad"}';
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(mfRaw);
    File(p.join(dir.path, 'appearance.json'))
        .writeAsStringSync(jsonEncode({'tokens': 'missing.json'}));
    final mf = PluginManifest.parse(mfRaw);
    expect(
      () => AppearanceSpec.parseFromDir(dir.path, mf),
      throwsA(isA<AppearanceError>()),
    );
  });

  test('parses artistPage/library layouts and resolves user options', () {
    final dir = Directory.systemTemp.createTempSync('ypm-spec-options-');
    addTearDown(() => dir.deleteSync(recursive: true));
    const mfRaw = '{"id":"alice.opts","kind":"appearance","name":"Opts"}';
    File(p.join(dir.path, 'plugin.json')).writeAsStringSync(mfRaw);
    File(p.join(dir.path, 'appearance.json')).writeAsStringSync(
      jsonEncode({
        'components': {
          'artistPage': {'discography': 'grid'},
          'library': {
            'songs': 'list',
            'albums': 'grid',
            'playlists': 'grid',
            'artists': 'grid',
          },
          'trackRow': {'zebra': false},
        },
        'options': [
          {
            'key': 'discography',
            'target': 'components.artistPage.discography',
            'label': 'Discography',
            'type': 'select',
            'default': 'grid',
            'choices': [
              {'value': 'grid', 'label': 'Grid'},
              {'value': 'shelf', 'label': 'Shelf'},
            ],
          },
          {
            'key': 'songs',
            'target': 'components.library.songs',
            'label': 'Songs',
            'type': 'select',
            'default': 'list',
            'choices': [
              {'value': 'list', 'label': 'List'},
              {'value': 'grid', 'label': 'Grid'},
              {'value': 'timeline', 'label': 'Timeline'},
            ],
          },
          {
            'key': 'albums',
            'target': 'components.library.albums',
            'label': 'Albums',
            'type': 'select',
            'default': 'grid',
            'choices': [
              {'value': 'grid', 'label': 'Grid'},
              {'value': 'shelf', 'label': 'Shelf'},
            ],
          },
          {
            'key': 'playlists',
            'target': 'components.library.playlists',
            'label': 'Playlists',
            'type': 'select',
            'default': 'grid',
            'choices': [
              {'value': 'grid', 'label': 'Grid'},
              {'value': 'cards', 'label': 'Cards'},
            ],
          },
          {
            'key': 'artists',
            'target': 'components.library.artists',
            'label': 'Artists',
            'type': 'select',
            'default': 'grid',
            'choices': [
              {'value': 'grid', 'label': 'Grid'},
              {'value': 'cloud', 'label': 'Cloud'},
            ],
          },
          {
            'key': 'zebra',
            'target': 'components.trackRow.zebra',
            'label': 'Zebra rows',
            'type': 'boolean',
            'default': 'false',
          },
          // Invalid target outside components.* should be ignored with a warning
          {
            'key': 'bad',
            'target': 'tokens.colors.ground',
            'label': 'Bad',
            'type': 'boolean',
          },
        ],
      }),
    );

    final mf = PluginManifest.parse(mfRaw);
    final spec = AppearanceSpec.parseFromDir(dir.path, mf);

    // Defaults from appearance.json
    expect(spec.components.artistPage.discography, DiscographyLayout.grid);
    expect(spec.components.library.songs, LibrarySongsLayout.list);
    expect(spec.components.library.albums, LibraryAlbumsLayout.grid);
    expect(spec.components.library.playlists, LibraryPlaylistsLayout.grid);
    expect(spec.components.library.artists, LibraryArtistsLayout.grid);
    expect(spec.components.trackRow.zebra, isFalse);
    expect(spec.options.length, 6);
    expect(spec.warnings, isNotEmpty);

    // Built-in default remains unchanged
    expect(
      const ComponentsConfig().artistPage.discography,
      DiscographyLayout.shelf,
    );
    expect(const ComponentsConfig().library.songs, LibrarySongsLayout.timeline);
    expect(const ComponentsConfig().library.albums, LibraryAlbumsLayout.shelf);
    expect(
      const ComponentsConfig().library.playlists,
      LibraryPlaylistsLayout.cards,
    );
    expect(
      const ComponentsConfig().library.artists,
      LibraryArtistsLayout.cloud,
    );

    // User overrides applied via resolveComponents
    final resolved = spec.resolveComponents({
      'discography': 'shelf',
      'songs': 'grid',
      'albums': 'shelf',
      'playlists': 'cards',
      'artists': 'cloud',
      'zebra': 'true',
    });
    expect(resolved.artistPage.discography, DiscographyLayout.shelf);
    expect(resolved.library.songs, LibrarySongsLayout.grid);
    expect(resolved.library.albums, LibraryAlbumsLayout.shelf);
    expect(resolved.library.playlists, LibraryPlaylistsLayout.cards);
    expect(resolved.library.artists, LibraryArtistsLayout.cloud);
    expect(resolved.trackRow.zebra, isTrue);

    // Disallowed select value falls back to base component value
    final invalid = spec.resolveComponents({'discography': 'unknown'});
    expect(invalid.artistPage.discography, DiscographyLayout.grid);
  });
}
