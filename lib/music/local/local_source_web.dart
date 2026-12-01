import '../models.dart';
import '../source.dart';

String fold(String s) => s.toLowerCase().trim().replaceAll(RegExp(r'\s+'), ' ');

class LocalEntry {
  LocalEntry({
    required this.path,
    required this.title,
    required this.artists,
    required this.album,
    required this.albumArtist,
    required this.year,
    required this.disc,
    required this.number,
    required this.durationMs,
    required this.cover,
    required this.modified,
    this.size = 0,
    String? tagAlbumArtist,
  }) : tagAlbumArtist = tagAlbumArtist ?? albumArtist;

  final String path, title, album, cover;
  final String tagAlbumArtist;
  String albumArtist;
  final List<String> artists;
  final int year, disc, number, durationMs, size;
  final DateTime modified;
}

class ScanCancelled implements Exception {}

class LocalSource extends Source {
  LocalSource({required this.folders, required this.cacheDir});

  final List<String> folders;
  final String cacheDir;

  @override
  SourceInfo get info => const SourceInfo(id: 'local', name: 'Local');

  @override
  Set<String> get ops => const {};

  List<LocalEntry> get entries => const [];
  List<Track> get tracks => const [];
  List<Album> get albums => const [];
  List<Artist> get artists => const [];
  int get trackCount => 0;
  List<String> get unreadable => const [];

  void hydrate(List<LocalEntry> cached) {}
  List<Track> tracksOfAlbum(String id) => const [];
  void cancelScan() {}

  Future<void> scan({
    List<LocalEntry> cached = const [],
    void Function(int done)? onProgress,
    bool force = false,
    bool forceFull = false,
  }) async {}
}
