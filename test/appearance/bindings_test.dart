// Security snapshot test: any addition to allowed skin state keys or onTap actions
// must explicitly update this test so privilege expansion is visible in code review.

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/appearance/bindings.dart';

void main() {
  test('allowedSkinKeys matches exact security allowlist', () {
    expect(
      allowedSkinKeys,
      equals({
        'player.playing',
        'player.hasQueue',
        'player.shuffle',
        'player.repeat',
        'player.liked',
        'player.hasLyrics',
        'player.lyricsLoading',
        'player.muted',
        'player.volume',
        'track.mv',
        'nowPlaying.open',
        'nowPlaying.tab',
        'nowPlaying.hasComments',
        'nowPlaying.hasSimilar',
        'nav.route',
        'nav.hasHome',
        'nav.hasDiscover',
        'nav.canBack',
        'nav.canForward',
        'rail.showLogo',
        'window.width',
        'window.height',
        'platform',
        'source.local',
        'theme.dark',
      }),
    );
  });

  test('allowedSkinActions matches exact security allowlist', () {
    expect(
      allowedSkinActions,
      equals({
        'player.togglePlay',
        'player.next',
        'player.prev',
        'player.toggleShuffle',
        'player.toggleRepeat',
        'player.toggleLike',
        'player.toggleMute',
        'nowPlaying.open',
        'nowPlaying.open(lyrics)',
        'nowPlaying.open(queue)',
        'nowPlaying.open(comments)',
        'nowPlaying.open(similar)',
        'nowPlaying.close',
        'nav.go(home)',
        'nav.go(discover)',
        'nav.go(library)',
        'nav.go(library/albums)',
        'nav.go(library/songs)',
        'nav.go(library/playlists)',
        'nav.go(library/artists)',
        'nav.go(search)',
        'nav.go(coverflow)',
        'nav.go(profile)',
        'nav.go(settings)',
        'nav.back',
        'nav.forward',
        'nav.currentAlbum',
        'nav.currentArtist',
        'source.switcher',
        'window.minimize',
        'window.zoom',
        'window.close',
      }),
    );
  });
}
