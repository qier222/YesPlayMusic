import 'package:flutter/widgets.dart';

import 'io_web.dart';

ImageProvider fileCoverImage(String id) {
  if (id.isEmpty) {
    return const NetworkImage('');
  }
  if (id.startsWith('/api/cover')) {
    return NetworkImage(id);
  }
  return NetworkImage('/api/cover?url=${Uri.encodeQueryComponent(id)}');
}

Widget fileIconImage(
  File file, {
  double? width,
  double? height,
  Color? color,
  BlendMode? colorBlendMode,
  BoxFit? fit,
  FilterQuality filterQuality = FilterQuality.medium,
  bool gaplessPlayback = true,
  bool excludeFromSemantics = true,
  Widget Function(BuildContext, Object, StackTrace?)? errorBuilder,
}) => SizedBox(width: width, height: height);

Widget fileSvgPicture(
  File file, {
  double? width,
  double? height,
  ColorFilter? colorFilter,
  bool excludeFromSemantics = true,
  Widget Function(BuildContext, Object, StackTrace?)? errorBuilder,
}) => SizedBox(width: width, height: height);

ImageProvider localIconFileImage(File file) => fileCoverImage(file.path);
