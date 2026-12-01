import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

ImageProvider fileCoverImage(String id) {
  if (id.startsWith('file://')) {
    return FileImage(File(Uri.parse(id).toFilePath()));
  }
  return FileImage(File(id));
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
}) => Image.file(
  file,
  width: width,
  height: height,
  color: color,
  colorBlendMode: colorBlendMode,
  fit: fit,
  filterQuality: filterQuality,
  gaplessPlayback: gaplessPlayback,
  excludeFromSemantics: excludeFromSemantics,
  errorBuilder: errorBuilder,
);

Widget fileSvgPicture(
  File file, {
  double? width,
  double? height,
  ColorFilter? colorFilter,
  bool excludeFromSemantics = true,
  Widget Function(BuildContext, Object, StackTrace?)? errorBuilder,
}) => SvgPicture.file(
  file,
  width: width,
  height: height,
  colorFilter: colorFilter,
  excludeFromSemantics: excludeFromSemantics,
  errorBuilder: errorBuilder,
);

ImageProvider localIconFileImage(File file) => _LocalIconFileImage(file);

/// ImageProvider for a local plugin icon file that invalidates when mtime changes.
class _LocalIconFileImage extends FileImage {
  _LocalIconFileImage(super.file) : modified = _mtime(file);
  final int modified;

  static int _mtime(File f) {
    try {
      return f.statSync().modified.millisecondsSinceEpoch;
    } on FileSystemException {
      return 0;
    }
  }

  @override
  bool operator ==(Object other) =>
      other is _LocalIconFileImage &&
      super == other &&
      modified == other.modified;

  @override
  int get hashCode => Object.hash(super.hashCode, modified);
}
