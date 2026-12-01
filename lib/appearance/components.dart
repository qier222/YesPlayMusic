// Phase 2: typed, clamped per-component styling options for built-in widgets.
//
// Unknown keys are recorded as non-fatal warnings so newer skins remain compatible with older apps.

import 'package:flutter/foundation.dart';

enum RailStyle { icons, compact, labeled }

enum PlayerBarStyle { floating, docked }

enum PlayerBarProgress { inline, edge, hidden }

enum CoverShape { rounded, sharp, vinyl }

enum CardShadow { soft, none, strong }

enum NowPlayingLayout { split, centered, lyricsFirst }

enum NowPlayingBackground { coverGradient, coverBlur, solid }

enum LyricsAlign { start, center }

enum Density { compact, normal, comfortable }

enum DiscographyLayout { shelf, grid }

enum LibrarySongsLayout { timeline, list, grid }

enum LibraryAlbumsLayout { shelf, grid }

enum LibraryPlaylistsLayout { cards, grid }

enum LibraryArtistsLayout { cloud, grid }

@immutable
class RailConfig {
  const RailConfig({
    this.width = 72,
    this.style = RailStyle.icons,
    this.showLogo = true,
    this.divider = false,
  });

  final double width;
  final RailStyle style;
  final bool showLogo;
  final bool divider;

  static const defaults = RailConfig();

  factory RailConfig.fromJson(Map<String, Object?> j, List<String> warnings) {
    _warnUnknown(
      j,
      const {'width', 'style', 'showLogo', 'divider'},
      'rail',
      warnings,
    );
    return RailConfig(
      width: _clampNum(j['width'], 56, 220, defaults.width),
      style: _enumOf(
        j['style'],
        const {
          'icons': RailStyle.icons,
          'compact': RailStyle.compact,
          'labeled': RailStyle.labeled,
        },
        defaults.style,
        'rail.style',
        warnings,
      ),
      showLogo: j['showLogo'] is bool
          ? j['showLogo'] as bool
          : defaults.showLogo,
      divider: j['divider'] is bool ? j['divider'] as bool : defaults.divider,
    );
  }
}

@immutable
class PlayerBarConfig {
  const PlayerBarConfig({
    this.style = PlayerBarStyle.floating,
    this.height = 64,
    this.progress = PlayerBarProgress.inline,
    this.coverShape = CoverShape.rounded,
    this.segmentGap = 6,
  });

  final PlayerBarStyle style;
  final double height;
  final PlayerBarProgress progress;
  final CoverShape coverShape;
  final double segmentGap;

  static const defaults = PlayerBarConfig();

  factory PlayerBarConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(
      j,
      const {'style', 'height', 'progress', 'coverShape', 'segmentGap'},
      'playerBar',
      warnings,
    );
    return PlayerBarConfig(
      style: _enumOf(
        j['style'],
        const {
          'floating': PlayerBarStyle.floating,
          'docked': PlayerBarStyle.docked,
        },
        defaults.style,
        'playerBar.style',
        warnings,
      ),
      height: _clampNum(j['height'], 52, 96, defaults.height),
      progress: _enumOf(
        j['progress'],
        const {
          'inline': PlayerBarProgress.inline,
          'edge': PlayerBarProgress.edge,
          'hidden': PlayerBarProgress.hidden,
        },
        defaults.progress,
        'playerBar.progress',
        warnings,
      ),
      coverShape: _enumOf(
        j['coverShape'],
        const {
          'rounded': CoverShape.rounded,
          'sharp': CoverShape.sharp,
          'vinyl': CoverShape.vinyl,
        },
        defaults.coverShape,
        'playerBar.coverShape',
        warnings,
      ),
      segmentGap: _clampNum(j['segmentGap'], 0, 20, defaults.segmentGap),
    );
  }
}

@immutable
class TrackRowConfig {
  const TrackRowConfig({
    this.height = 56,
    this.showCover = true,
    this.zebra = false,
    this.divider = false,
  });

  final double height;
  final bool showCover;
  final bool zebra;
  final bool divider;

  static const defaults = TrackRowConfig();

  factory TrackRowConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(
      j,
      const {'height', 'showCover', 'zebra', 'divider'},
      'trackRow',
      warnings,
    );
    return TrackRowConfig(
      height: _clampNum(j['height'], 40, 80, defaults.height),
      showCover: j['showCover'] is bool
          ? j['showCover'] as bool
          : defaults.showCover,
      zebra: j['zebra'] is bool ? j['zebra'] as bool : defaults.zebra,
      divider: j['divider'] is bool ? j['divider'] as bool : defaults.divider,
    );
  }
}

@immutable
class CardsConfig {
  const CardsConfig({
    this.coverRadius,
    this.shadow = CardShadow.soft,
    this.titleLines = 1,
  });

  final double? coverRadius;
  final CardShadow shadow;
  final int titleLines;

  static const defaults = CardsConfig();

  factory CardsConfig.fromJson(Map<String, Object?> j, List<String> warnings) {
    _warnUnknown(
      j,
      const {'coverRadius', 'shadow', 'titleLines'},
      'cards',
      warnings,
    );
    final rawRadius = j['coverRadius'];
    final coverRadius = rawRadius is num && rawRadius.isFinite
        ? rawRadius.toDouble().clamp(0.0, 32.0)
        : null;
    return CardsConfig(
      coverRadius: coverRadius,
      shadow: _enumOf(
        j['shadow'],
        const {
          'soft': CardShadow.soft,
          'none': CardShadow.none,
          'strong': CardShadow.strong,
        },
        defaults.shadow,
        'cards.shadow',
        warnings,
      ),
      titleLines: _clampInt(j['titleLines'], 1, 3, defaults.titleLines),
    );
  }
}

@immutable
class NowPlayingConfig {
  const NowPlayingConfig({
    this.layout = NowPlayingLayout.split,
    this.background = NowPlayingBackground.coverGradient,
    this.lyricsAlign = LyricsAlign.start,
    this.inactiveLyricOpacity = 0.35,
  });

  final NowPlayingLayout layout;
  final NowPlayingBackground background;
  final LyricsAlign lyricsAlign;
  final double inactiveLyricOpacity;

  static const defaults = NowPlayingConfig();

  factory NowPlayingConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(
      j,
      const {'layout', 'background', 'lyricsAlign', 'inactiveLyricOpacity'},
      'nowPlaying',
      warnings,
    );
    return NowPlayingConfig(
      layout: _enumOf(
        j['layout'],
        const {
          'split': NowPlayingLayout.split,
          'centered': NowPlayingLayout.centered,
          'lyricsFirst': NowPlayingLayout.lyricsFirst,
        },
        defaults.layout,
        'nowPlaying.layout',
        warnings,
      ),
      background: _enumOf(
        j['background'],
        const {
          'coverGradient': NowPlayingBackground.coverGradient,
          'coverBlur': NowPlayingBackground.coverBlur,
          'solid': NowPlayingBackground.solid,
        },
        defaults.background,
        'nowPlaying.background',
        warnings,
      ),
      lyricsAlign: _enumOf(
        j['lyricsAlign'],
        const {'start': LyricsAlign.start, 'center': LyricsAlign.center},
        defaults.lyricsAlign,
        'nowPlaying.lyricsAlign',
        warnings,
      ),
      inactiveLyricOpacity: _clampNum(
        j['inactiveLyricOpacity'],
        0.1,
        0.8,
        defaults.inactiveLyricOpacity,
      ),
    );
  }
}

@immutable
class ArtistPageConfig {
  const ArtistPageConfig({this.discography = DiscographyLayout.shelf});

  final DiscographyLayout discography;

  static const defaults = ArtistPageConfig();

  factory ArtistPageConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(j, const {'discography'}, 'artistPage', warnings);
    return ArtistPageConfig(
      discography: _enumOf(
        j['discography'],
        const {
          'shelf': DiscographyLayout.shelf,
          'grid': DiscographyLayout.grid,
        },
        defaults.discography,
        'artistPage.discography',
        warnings,
      ),
    );
  }
}

@immutable
class LibraryConfig {
  const LibraryConfig({
    this.songs = LibrarySongsLayout.timeline,
    this.albums = LibraryAlbumsLayout.shelf,
    this.playlists = LibraryPlaylistsLayout.cards,
    this.artists = LibraryArtistsLayout.cloud,
  });

  final LibrarySongsLayout songs;
  final LibraryAlbumsLayout albums;
  final LibraryPlaylistsLayout playlists;
  final LibraryArtistsLayout artists;

  static const defaults = LibraryConfig();

  factory LibraryConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(
      j,
      const {'songs', 'albums', 'playlists', 'artists'},
      'library',
      warnings,
    );
    return LibraryConfig(
      songs: _enumOf(
        j['songs'],
        const {
          'timeline': LibrarySongsLayout.timeline,
          'list': LibrarySongsLayout.list,
          'grid': LibrarySongsLayout.grid,
        },
        defaults.songs,
        'library.songs',
        warnings,
      ),
      albums: _enumOf(
        j['albums'],
        const {
          'shelf': LibraryAlbumsLayout.shelf,
          'grid': LibraryAlbumsLayout.grid,
        },
        defaults.albums,
        'library.albums',
        warnings,
      ),
      playlists: _enumOf(
        j['playlists'],
        const {
          'cards': LibraryPlaylistsLayout.cards,
          'grid': LibraryPlaylistsLayout.grid,
        },
        defaults.playlists,
        'library.playlists',
        warnings,
      ),
      artists: _enumOf(
        j['artists'],
        const {
          'cloud': LibraryArtistsLayout.cloud,
          'grid': LibraryArtistsLayout.grid,
        },
        defaults.artists,
        'library.artists',
        warnings,
      ),
    );
  }
}

@immutable
class ComponentsConfig {
  const ComponentsConfig({
    this.rail = RailConfig.defaults,
    this.playerBar = PlayerBarConfig.defaults,
    this.trackRow = TrackRowConfig.defaults,
    this.cards = CardsConfig.defaults,
    this.nowPlaying = NowPlayingConfig.defaults,
    this.artistPage = ArtistPageConfig.defaults,
    this.library = LibraryConfig.defaults,
    this.density = Density.normal,
  });

  final RailConfig rail;
  final PlayerBarConfig playerBar;
  final TrackRowConfig trackRow;
  final CardsConfig cards;
  final NowPlayingConfig nowPlaying;
  final ArtistPageConfig artistPage;
  final LibraryConfig library;
  final Density density;

  static const defaults = ComponentsConfig();

  double get densityScale => switch (density) {
    Density.compact => 0.85,
    Density.normal => 1.0,
    Density.comfortable => 1.15,
  };

  factory ComponentsConfig.fromJson(
    Map<String, Object?> j,
    List<String> warnings,
  ) {
    _warnUnknown(
      j,
      const {
        'rail',
        'playerBar',
        'trackRow',
        'cards',
        'nowPlaying',
        'artistPage',
        'library',
        'density',
      },
      'components',
      warnings,
    );
    Map<String, Object?>? sub(String k) =>
        j[k] is Map<String, Object?> ? j[k] as Map<String, Object?> : null;
    return ComponentsConfig(
      rail: sub('rail') != null
          ? RailConfig.fromJson(sub('rail')!, warnings)
          : RailConfig.defaults,
      playerBar: sub('playerBar') != null
          ? PlayerBarConfig.fromJson(sub('playerBar')!, warnings)
          : PlayerBarConfig.defaults,
      trackRow: sub('trackRow') != null
          ? TrackRowConfig.fromJson(sub('trackRow')!, warnings)
          : TrackRowConfig.defaults,
      cards: sub('cards') != null
          ? CardsConfig.fromJson(sub('cards')!, warnings)
          : CardsConfig.defaults,
      nowPlaying: sub('nowPlaying') != null
          ? NowPlayingConfig.fromJson(sub('nowPlaying')!, warnings)
          : NowPlayingConfig.defaults,
      artistPage: sub('artistPage') != null
          ? ArtistPageConfig.fromJson(sub('artistPage')!, warnings)
          : ArtistPageConfig.defaults,
      library: sub('library') != null
          ? LibraryConfig.fromJson(sub('library')!, warnings)
          : LibraryConfig.defaults,
      density: _enumOf(
        j['density'],
        const {
          'compact': Density.compact,
          'default': Density.normal,
          'normal': Density.normal,
          'comfortable': Density.comfortable,
        },
        Density.normal,
        'components.density',
        warnings,
      ),
    );
  }
}

void _warnUnknown(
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

double _clampNum(Object? v, double min, double max, double fallback) {
  if (v is num && v.isFinite) return v.toDouble().clamp(min, max);
  return fallback;
}

int _clampInt(Object? v, int min, int max, int fallback) {
  if (v is num && v.isFinite) return v.round().clamp(min, max);
  return fallback;
}

T _enumOf<T>(
  Object? v,
  Map<String, T> map,
  T fallback,
  String field,
  List<String> warnings,
) {
  if (v == null) return fallback;
  if (v is String && map.containsKey(v)) return map[v] as T;
  warnings.add('Invalid value "$v" for $field');
  return fallback;
}
