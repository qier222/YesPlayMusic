// Small transformations for cached playlist JSON. Copies are made instead of
// changing the cached object in place so the previous raw value can be restored
// when the source operation fails.

import 'swr.dart';

/// Returns the playlist detail JSON with its display name changed.
Object? rawPlaylistRenamed(Object? raw, String name) {
  if (raw is! Map) return raw;
  return {...raw, 'name': name};
}

/// Returns the playlist-list JSON with one playlist's display name changed.
Object? rawPlaylistInListRenamed(Object? raw, String id, String name) {
  if (raw is! List) return raw;
  return [
    for (final item in raw)
      item is Map && '${item['id']}' == id ? {...item, 'name': name} : item,
  ];
}

/// Returns the playlist-list JSON without the given playlist.
Object? rawPlaylistInListRemoved(Object? raw, String id) {
  if (raw is! List) return raw;
  return [
    for (final item in raw)
      if (!(item is Map && '${item['id']}' == id)) item,
  ];
}

/// Returns playlist detail JSON with the track at [from] moved to its final
/// zero-based position [to] after removal, matching movePlaylistTrack.
Object? rawPlaylistTrackMoved(Object? raw, int from, int to) {
  if (raw is! Map) return raw;
  final tracks = raw['tracks'];
  if (tracks is! List ||
      from < 0 ||
      to < 0 ||
      from >= tracks.length ||
      to >= tracks.length) {
    return raw;
  }
  final moved = List<Object?>.of(tracks);
  final track = moved.removeAt(from);
  moved.insert(to, track);
  return {...raw, 'tracks': moved};
}

/// A stable identity for the raw track at [index], used to recognize whether
/// the optimistic move is already present in cached JSON.
String? rawPlaylistTrackToken(Object? raw, int index) {
  if (raw is! Map) return null;
  final tracks = raw['tracks'];
  if (tracks is! List || index < 0 || index >= tracks.length) return null;
  final track = tracks[index];
  if (track is! Map) return null;
  return '${track['source']}:${track['id']}';
}

/// Applies the move to cached playlist detail unless the expected track
/// already sits at [to], which makes post-success reapplication idempotent.
void mutateCachedPlaylistTrack(
  SwrStore cache,
  String key,
  CachePolicy policy,
  int from,
  int to, {
  String? expectedTrack,
}) {
  final entry = cache.peek(key, policy);
  if (entry == null) return;
  if (expectedTrack != null &&
      rawPlaylistTrackToken(entry.data, to) == expectedTrack) {
    return;
  }
  cache.mutate(key, policy, (raw) => rawPlaylistTrackMoved(raw, from, to));
}
