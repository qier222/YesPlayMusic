// Scene-aware image sizes for plugin data.
//
// A plugin can give an image-bearing object an optional
// `images: { small, medium, large }` next to the legacy `imageUrl`. The models
// keep the legacy field as the canonical URL (what queues, the media session
// and sharing see) and register the variants here. Renderers that know their
// pixel width call [ImageVariants.resolve] to pick the smallest suitable tier.

/// Small / medium / large URLs of one image. Any of them may be empty.
class ImageSet {
  const ImageSet({this.small = '', this.medium = '', this.large = ''});

  final String small, medium, large;

  /// The largest rendered width (device pixels) each tier is meant to serve.
  /// Large serves everything above medium. Recommended source sizes:
  /// small 256 px, medium 512 px, large 1024 px or more.
  static const smallPx = 256, mediumPx = 512;

  static const empty = ImageSet();

  bool get isEmpty => small.isEmpty && medium.isEmpty && large.isEmpty;

  /// The largest URL present; empty when there is none.
  String get largest => large.isNotEmpty
      ? large
      : medium.isNotEmpty
      ? medium
      : small;

  /// Parses `images`; anything that isn't an object gives [empty].
  factory ImageSet.fromJson(Object? v) {
    if (v is! Map) return empty;
    String s(Object? x) => x is String ? x : '';
    return ImageSet(
      small: s(v['small']),
      medium: s(v['medium']),
      large: s(v['large']),
    );
  }

  /// Null when empty, so callers can omit the field.
  Map<String, dynamic>? toJson() => isEmpty
      ? null
      : {
          if (small.isNotEmpty) 'small': small,
          if (medium.isNotEmpty) 'medium': medium,
          if (large.isNotEmpty) 'large': large,
        };

  /// The URL to load for an image drawn [px] device pixels wide.
  ///
  /// [original] is the legacy `imageUrl` (size unknown, treated as the largest).
  /// Order: the tier sized for [px], then larger tiers, then [original], then
  /// the largest smaller tier. Unknown [px] gives [original] or [largest].
  String pick(int? px, {String original = ''}) {
    if (px != null) {
      final from = px <= smallPx
          ? 0
          : px <= mediumPx
          ? 1
          : 2;
      final tiers = [small, medium, large];
      for (var i = from; i < tiers.length; i++) {
        if (tiers[i].isNotEmpty) return tiers[i];
      }
    }
    return original.isNotEmpty ? original : largest;
  }

  @override
  bool operator ==(Object other) =>
      other is ImageSet &&
      other.small == small &&
      other.medium == medium &&
      other.large == large;

  @override
  int get hashCode => Object.hash(small, medium, large);
}

/// Reads `imageUrl` and `images` from [j]: the canonical URL (the legacy field,
/// or the largest variant when it's missing) and the variants. Registers the
/// variants under the canonical URL so renderers can find them.
({String url, ImageSet images}) parseImage(Map<String, dynamic> j) {
  final legacy = j['imageUrl'] == null ? '' : '${j['imageUrl']}';
  final images = ImageSet.fromJson(j['images']);
  final url = legacy.isNotEmpty ? legacy : images.largest;
  ImageVariants.register(url, images);
  return (url: url, images: images);
}

/// Process-wide lookup from a canonical image URL to its size variants.
///
/// UI view models only carry the canonical URL string, so the variants are
/// looked up at render time. Every parse of plugin JSON (fresh or from the
/// request cache) registers again, so evicted entries come back.
abstract final class ImageVariants {
  static const maxEntries = 20000;
  static final _sets = <String, ImageSet>{};

  static void register(String url, ImageSet images) {
    if (url.isEmpty || images.isEmpty) return;
    // Re-insert so the most recently seen entries survive trimming.
    _sets.remove(url);
    _sets[url] = images;
    if (_sets.length > maxEntries) _sets.remove(_sets.keys.first);
  }

  /// The URL to load for [url] drawn [px] device pixels wide; [url] itself
  /// when it has no registered variants or [px] is unknown.
  static String resolve(String url, int? px) {
    if (px == null) return url;
    final set = _sets[url];
    return set == null ? url : set.pick(px, original: url);
  }

  static ImageSet? lookup(String url) => _sets[url];

  static void clear() => _sets.clear();
}
