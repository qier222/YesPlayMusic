// Common widgets: icons, covers.

import '../platform/file_image.dart';
import '../platform/io.dart';

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../data.dart';
import '../theme.dart';

// ───────────── Icons / covers ─────────────

/// AnimatedSwitcher's default transition puts the child's key on the FadeTransition,
/// so when switching back and forth quickly (e.g. sweeping over list rows while scrolling) the fading-out old widget and the new one share a key
/// and throw Duplicate keys. Always use this keyless version instead.
Widget fadeOnly(Widget child, Animation<double> animation) =>
    FadeTransition(opacity: animation, child: child);

/// Icons come in only three sizes, 24 / 20 / 16, each with an SVG set pixel-aligned to its own grid.
/// （assets/icons、assets/icons/20、assets/icons/16）。
///
/// Active appearance plugins can override any icon by name via `icons/<size>/<name>.png|svg` or `icons/<name>.svg`;
/// uncovered icons fall back automatically to the built-in assets.
class Ico extends StatelessWidget {
  const Ico(this.name, {super.key, this.size = 20, this.color});
  final String name;
  final double size;
  final Color? color;

  static File? _overrideFile(String name, double size) {
    final map = activeLook.iconFiles;
    if (map.isEmpty) return null;
    final bucket = size <= 16 ? '16' : (size <= 20 ? '20' : '24');
    return map['$bucket/$name'] ?? map[name];
  }

  @override
  Widget build(BuildContext context) {
    final c = color ?? P.ink;
    Widget builtIn() {
      if (size == 16 || size == 20 || size == 24) {
        return Image.asset(
          'assets/icons/png/${size.toInt()}/$name.png',
          width: size,
          height: size,
          color: c,
          colorBlendMode: BlendMode.srcIn,
          filterQuality: FilterQuality.medium,
          gaplessPlayback: true,
          excludeFromSemantics: true,
        );
      }
      return SvgPicture.asset(
        size <= 16
            ? 'assets/icons/16/$name.svg'
            : size <= 20
            ? 'assets/icons/20/$name.svg'
            : 'assets/icons/$name.svg',
        width: size,
        height: size,
        colorFilter: ColorFilter.mode(c, BlendMode.srcIn),
        // Icons are decorative: button names come from the tooltip or nearby text
        excludeFromSemantics: true,
      );
    }

    final custom = _overrideFile(name, size);
    if (custom != null) {
      final tint = activeLook.iconTint;
      if (custom.path.toLowerCase().endsWith('.svg')) {
        return fileSvgPicture(
          custom,
          width: size,
          height: size,
          colorFilter: tint ? ColorFilter.mode(c, BlendMode.srcIn) : null,
          errorBuilder: (_, _, _) => builtIn(),
          excludeFromSemantics: true,
        );
      }
      return fileIconImage(
        custom,
        width: size,
        height: size,
        color: tint ? c : null,
        colorBlendMode: tint ? BlendMode.srcIn : null,
        filterQuality: FilterQuality.medium,
        gaplessPlayback: true,
        errorBuilder: (_, _, _) => builtIn(),
        excludeFromSemantics: true,
      );
    }
    return builtIn();
  }
}

/// A cover clipped with rounded corners (honors active appearance corner style).
class Cover extends StatelessWidget {
  const Cover(
    this.id, {
    super.key,
    this.w,
    this.h,
    this.r = 8,
    this.scale = 1,
    this.circular = false,
  });
  final String id;
  final double? w, h;
  final double r;
  final double scale;
  final bool circular;

  @override
  Widget build(BuildContext context) {
    // Local/network covers can be thousands of pixels; decode at display size so lists don't decode full-size images.
    final dpr = MediaQuery.maybeDevicePixelRatioOf(context) ?? 2;
    final px = w == null ? null : (w! * scale * dpr).ceil();
    Widget img = Image(
      image: ResizeImage.resizeIfNeeded(px, null, coverImage(id)),
      width: w,
      height: h,
      fit: BoxFit.cover,
      filterQuality: FilterQuality.medium,
      gaplessPlayback: true,
      errorBuilder: (_, _, _) =>
          Container(width: w, height: h, color: P.raised),
    );
    if (scale != 1) img = Transform.scale(scale: scale, child: img);
    final child = SizedBox(width: w, height: h, child: img);
    return clipShape(r, circular: circular, child: child);
  }
}
