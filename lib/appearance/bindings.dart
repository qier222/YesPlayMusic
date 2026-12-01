// Single auditable authority for what declarative surface templates may read and invoke.
//
// Any addition to [allowedSkinKeys] or [allowedSkinActions] is guarded by snapshot unit tests
// in `test/appearance/bindings_test.dart` so privilege expansion is always visible in review.

import '../platform/io.dart';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../pages/source_switcher.dart';
import '../state.dart';
import '../theme.dart';
import 'expr.dart';
import 'template.dart';

export 'expr.dart' show SkinContext, allowedSkinKeys;
export 'template.dart' show allowedSkinActions;

const _windowChannel = MethodChannel('yesplaymusic/window');

/// Builds an immutable [SkinContext] snapshot from [app] and viewport [size].
SkinContext skinContextOf(AppState app, Size size) => SkinContext(
  playing: app.playing,
  hasQueue: app.hasQueue,
  shuffle: app.shuffle,
  repeat: app.repeat,
  liked: app.isLiked,
  hasLyrics: app.hasLyrics,
  lyricsLoading: app.lyricsLoading,
  muted: app.muted,
  volume: app.volume,
  trackMv: app.track.mv,
  nowPlayingOpen: app.npOpen,
  nowPlayingTab: app.npTab.name,
  hasComments: app.canComments,
  hasSimilar: app.canSimilar,
  navRoute: app.path,
  navHasHome: app.hasHome,
  navHasDiscover: app.hasDiscover,
  navCanBack: app.canBack,
  navCanForward: app.canForward,
  railShowLogo: app.showSidebarLogo,
  windowWidth: size.width,
  windowHeight: size.height,
  platform: Platform.operatingSystem,
  sourceLocal: !app.remote,
  themeDark: P.dark,
);

/// Executes an allowlisted skin `onTap` [action].
/// Unlisted actions are ignored; no privileged, plugin, network, URL, or file actions exist here.
void runSkinAction(BuildContext context, AppState app, String action) {
  if (!allowedSkinActions.contains(action)) return;
  switch (action) {
    case 'player.togglePlay':
      app.togglePlay();
    case 'player.next':
      app.next();
    case 'player.prev':
      app.prev();
    case 'player.toggleShuffle':
      app.toggleShuffle();
    case 'player.toggleRepeat':
      app.toggleRepeat();
    case 'player.toggleLike':
      app.toggleLike();
    case 'player.toggleMute':
      app.toggleMute();
    case 'nowPlaying.open':
      app.openNowPlaying();
    case 'nowPlaying.open(lyrics)':
      app.openNowPlaying(NpTab.lyrics);
    case 'nowPlaying.open(queue)':
      app.openNowPlaying(NpTab.queue);
    case 'nowPlaying.open(comments)':
      app.openNowPlaying(NpTab.comments);
    case 'nowPlaying.open(similar)':
      app.openNowPlaying(NpTab.similar);
    case 'nowPlaying.close':
      app.closeNowPlaying();
    case 'nav.go(home)':
      app.goTab(0);
    case 'nav.go(discover)':
      app.goTab(1);
    case 'nav.go(library)':
      app.goTab(2);
    case 'nav.go(library/albums)':
      app.open('/library/albums');
    case 'nav.go(library/songs)':
      app.open('/library/songs');
    case 'nav.go(library/playlists)':
      app.open('/library/playlists');
    case 'nav.go(library/artists)':
      app.open('/library/artists');
    case 'nav.go(search)':
      app.goTab(3);
    case 'nav.go(coverflow)':
      app.open('/coverflow');
    case 'nav.go(profile)':
      app.open('/profile');
    case 'nav.go(settings)':
      app.open('/settings');
    case 'nav.back':
      app.back();
    case 'nav.forward':
      app.forward();
    case 'nav.currentAlbum':
      final route = app.albumRouteOf(app.track);
      if (route != null) app.open(route);
    case 'nav.currentArtist':
      final r = app.track.ref;
      if (r != null && r.artists.isNotEmpty) {
        final route = app.artistRouteFor(r.source, r.artists.first.id);
        if (route != null) app.open(route);
      }
    case 'source.switcher':
      showSourceSwitcher(context);
    case 'window.minimize':
      _windowChannel.invokeMethod<void>('minimize').catchError((_) {});
    case 'window.zoom':
      _windowChannel.invokeMethod<void>('zoom').catchError((_) {});
    case 'window.close':
      _windowChannel.invokeMethod<void>('close').catchError((_) {});
  }
}
