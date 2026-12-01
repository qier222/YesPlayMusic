// JSON encoders for music models sent from the desktop WebUI server to the browser.
// Shapes match the corresponding *.fromJson factories in lib/music/models.dart.

import '../music/models.dart';

Map<String, Object?> playlistToJson(Playlist p) => {
  'id': p.id,
  'name': p.name,
  if (p.imageUrl.isNotEmpty) 'imageUrl': p.imageUrl,
  if (p.description.isNotEmpty) 'description': p.description,
  if (p.owner.isNotEmpty) 'owner': p.owner,
  if (p.subtitle.isNotEmpty) 'subtitle': p.subtitle,
  if (p.trackCount != 0) 'trackCount': p.trackCount,
  if (p.mine) 'mine': true,
  if (p.saved) 'saved': true,
  if (p.fixed) 'fixed': true,
  if (p.tracks.isNotEmpty) 'tracks': [for (final t in p.tracks) t.toJson()],
  if (p.plays != 0) 'plays': p.plays,
};

Map<String, Object?> albumPageToJson(AlbumPage p) => {
  'album': p.album.toJson(),
  'tracks': [for (final t in p.tracks) t.toJson()],
};

Map<String, Object?> artistPageToJson(ArtistPage p) => {
  'artist': p.artist.toJson(),
  'tracks': [for (final t in p.tracks) t.toJson()],
  'albums': [for (final a in p.albums) a.toJson()],
  'related': [for (final r in p.related) r.toJson()],
};

Map<String, Object?> accountToJson(Account a) => {
  'id': a.id,
  'name': a.name,
  if (a.imageUrl.isNotEmpty) 'imageUrl': a.imageUrl,
  if (a.page.isNotEmpty) 'page': a.page,
};

Map<String, Object?> profileToJson(Profile p) => {
  'name': p.name,
  if (p.imageUrl.isNotEmpty) 'imageUrl': p.imageUrl,
  if (p.signature.isNotEmpty) 'signature': p.signature,
  'badges': p.badges,
  'facts': [
    for (final f in p.facts) {'label': f.label, 'value': f.value},
  ],
  'stats': [
    for (final s in p.stats)
      {
        'label': s.label,
        'value': s.value,
        if (s.unit.isNotEmpty) 'unit': s.unit,
        if (s.link.isNotEmpty) 'link': s.link,
      },
  ],
  'topArtists': [
    for (final a in p.topArtists)
      {'artist': a.artist.toJson(), 'plays': a.plays},
  ],
  'topTracks': {
    'title': p.topTitle,
    'tracks': [
      for (final t in p.topTracks) {...t.track.toJson(), 'plays': t.plays},
    ],
  },
  'playlists': [for (final pl in p.playlists) playlistToJson(pl)],
};

Map<String, Object?> searchResultToJson(SearchResult r) => {
  'tracks': [for (final t in r.tracks) t.toJson()],
  'albums': [for (final a in r.albums) a.toJson()],
  'artists': [for (final a in r.artists) a.toJson()],
  'playlists': [for (final p in r.playlists) playlistToJson(p)],
  'more': r.more,
  'total': r.total,
};

Map<String, Object?> trackPageToJson(TrackPage p) => {
  'tracks': [for (final t in p.tracks) t.toJson()],
  'more': p.more,
};

Map<String, Object?> commentToJson(Comment c) => {
  'id': c.id,
  'text': c.text,
  'user': {'id': c.userId, 'name': c.userName, 'imageUrl': c.userImageUrl},
  'time': c.time,
  'likes': c.likes,
  'liked': c.liked,
  if (c.replyTo != null)
    'replyTo': {
      'id': c.replyTo!.id,
      'userName': c.replyTo!.userName,
      'text': c.replyTo!.text,
    },
};

Map<String, Object?> commentPageToJson(CommentPage p) => {
  'comments': [for (final c in p.comments) commentToJson(c)],
  'total': p.total,
  'more': p.more,
};

Map<String, Object?> choiceToJson(Choice c) => {
  'title': c.title,
  if (c.page.isNotEmpty) 'page': c.page,
  if (c.selected) 'selected': true,
  if (c.groups.isNotEmpty)
    'groups': [
      for (final g in c.groups)
        {
          'title': g.title,
          'options': [for (final o in g.options) choiceToJson(o)],
        },
    ],
  if (c.images.isNotEmpty) 'images': c.images,
};

Map<String, Object?> modeToJson(Mode m) => {
  'title': m.title,
  if (m.subtitle.isNotEmpty) 'subtitle': m.subtitle,
  if (m.note.isNotEmpty) 'note': m.note,
  if (m.imageUrl.isNotEmpty) 'imageUrl': m.imageUrl,
  if (m.tracks.isNotEmpty) 'tracks': [for (final t in m.tracks) t.toJson()],
  if (m.playlist.isNotEmpty) 'playlist': m.playlist,
  if (m.station.isNotEmpty) 'station': m.station,
};

Map<String, Object?> linkToJson(Link l) => {
  'title': l.title,
  'page': l.page,
  if (l.subtitle.isNotEmpty) 'subtitle': l.subtitle,
  if (l.imageUrl.isNotEmpty) 'imageUrl': l.imageUrl,
};

Map<String, Object?> sectionToJson(Section s) => {
  if (s.title.isNotEmpty) 'title': s.title,
  if (s.style.isNotEmpty) 'style': s.style,
  if (s.modes.isNotEmpty) 'modes': [for (final m in s.modes) modeToJson(m)],
  if (s.tracks.isNotEmpty) 'tracks': [for (final t in s.tracks) t.toJson()],
  if (s.albums.isNotEmpty) 'albums': [for (final a in s.albums) a.toJson()],
  if (s.artists.isNotEmpty) 'artists': [for (final a in s.artists) a.toJson()],
  if (s.playlists.isNotEmpty)
    'playlists': [for (final p in s.playlists) playlistToJson(p)],
  if (s.links.isNotEmpty) 'links': [for (final l in s.links) linkToJson(l)],
  if (s.morePage.isNotEmpty) 'morePage': s.morePage,
  if (s.empty.isNotEmpty) 'empty': s.empty,
  if (s.pageTitle.isNotEmpty) 'pageTitle': s.pageTitle,
  if (s.subtitle.isNotEmpty) 'subtitle': s.subtitle,
};

Map<String, Object?> browseToJson(Browse b) => {
  if (b.title.isNotEmpty) 'title': b.title,
  if (b.subtitle.isNotEmpty) 'subtitle': b.subtitle,
  if (b.imageUrl.isNotEmpty) 'imageUrl': b.imageUrl,
  if (b.description.isNotEmpty) 'description': b.description,
  'sections': [for (final s in b.sections) sectionToJson(s)],
  if (b.tabs.isNotEmpty) 'tabs': [for (final t in b.tabs) choiceToJson(t)],
  if (b.filters.isNotEmpty)
    'filters': [
      for (final row in b.filters) [for (final c in row) choiceToJson(c)],
    ],
};

Map<String, Object?> lyricsToJson(Lyrics l) => {
  if (l.lrc.isNotEmpty) 'lrc': l.lrc,
  if (l.translation.isNotEmpty) 'translation': l.translation,
  if (l.lines.isNotEmpty)
    'lines': [
      for (final ln in l.lines)
        {
          'start': ln.start,
          if (ln.end != 0) 'end': ln.end,
          if (ln.text.isNotEmpty) 'text': ln.text,
          if (ln.translation.isNotEmpty) 'translation': ln.translation,
          if (ln.words.isNotEmpty)
            'words': [
              for (final w in ln.words)
                {'start': w.start, 'end': w.end, 'text': w.text},
            ],
        },
    ],
};

Map<String, Object?> sourceInfoToJson(SourceInfo info) => {
  'id': info.id,
  'name': info.name,
  if (info.version.isNotEmpty) 'version': info.version,
  'playback': info.playback.name,
  if (info.navigation.isNotEmpty)
    'navigation': [
      for (final n in info.navigation)
        {
          if (n.title.isNotEmpty) 'title': n.title,
          if (n.page.isNotEmpty) 'page': n.page,
          if (n.builtin.isNotEmpty) 'builtin': n.builtin,
          if (n.icon.isNotEmpty) 'icon': n.icon,
        },
    ],
  if (info.searchKinds.isNotEmpty)
    'searchKinds': [for (final k in info.searchKinds) k.name],
};

Map<String, Object?> hotSearchToJson(HotSearch h) => {
  'word': h.word,
  if (h.hint.isNotEmpty) 'hint': h.hint,
};

Map<String, Object?> trackMenuToJson(TrackMenu m) => {
  'items': [
    for (final e in m.items)
      {
        'id': e.id,
        'title': e.title,
        if (e.icon.isNotEmpty) 'icon': e.icon,
        if (e.danger) 'danger': true,
      },
  ],
  'hide': m.hide.toList(),
};

Map<String, Object?> menuResultToJson(MenuResult r) => {
  if (r.toast.isNotEmpty) 'toast': r.toast,
  if (r.copy.isNotEmpty) 'copy': r.copy,
  if (r.openKind.isNotEmpty) 'open': {'kind': r.openKind, 'id': r.openId},
  if (r.tracks.isNotEmpty)
    'play': {
      'tracks': [for (final t in r.tracks) t.toJson()],
      if (r.name.isNotEmpty) 'name': r.name,
    },
  if (r.station.isNotEmpty)
    'station': {
      'id': r.station,
      if (r.seed.isNotEmpty) 'seed': r.seed,
      if (r.name.isNotEmpty) 'name': r.name,
    },
};
