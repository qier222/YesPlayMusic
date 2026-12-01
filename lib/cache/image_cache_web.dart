import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:http/http.dart' as http;

String _proxyCoverUrl(String url) {
  if (url.isEmpty || url.startsWith('/api/cover')) return url;
  return '/api/cover?url=${Uri.encodeQueryComponent(url)}';
}

class ImageDiskCache {
  ImageDiskCache._();
  static final instance = ImageDiskCache._();

  String? dir;
  int maxBytes = 200 << 20;

  Future<Uint8List> bytes(String url) async {
    if (url.isEmpty) throw StateError('Empty image url');
    final res = await http.get(Uri.parse(_proxyCoverUrl(url)));
    if (res.statusCode == 200 && res.bodyBytes.isNotEmpty) {
      return res.bodyBytes;
    }
    throw StateError('Image HTTP ${res.statusCode}');
  }

  Future<void> evict(String url) async {}
  Future<void> trim() async {}
  Future<int> size() async => 0;
  Future<void> clear() async {}
}

class DiskCachedImage extends ImageProvider<DiskCachedImage> {
  const DiskCachedImage(this.url);
  final String url;

  @override
  Future<DiskCachedImage> obtainKey(ImageConfiguration configuration) =>
      SynchronousFuture(this);

  @override
  ImageStreamCompleter loadImage(
    DiskCachedImage key,
    ImageDecoderCallback decode,
  ) => MultiFrameImageStreamCompleter(codec: _load(decode), scale: 1.0);

  Future<ui.Codec> _load(ImageDecoderCallback decode) async {
    final b = await ImageDiskCache.instance.bytes(url);
    return decode(await ui.ImmutableBuffer.fromUint8List(b));
  }

  @override
  bool operator ==(Object other) =>
      other is DiskCachedImage && other.url == url;

  @override
  int get hashCode => url.hashCode;
}
