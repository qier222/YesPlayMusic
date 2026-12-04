import 'package:flutter/widgets.dart';

/// Adds the platform-standard selection gestures (mouse drag, double-click
/// word selection) to a bare [EditableText], which has none of them on its own.
/// Uses the same [TextSelectionGestureDetectorBuilder] pattern as the
/// framework's text fields: gestures are handled outside the text, so the
/// editable must be built with `rendererIgnoresPointer: true` and the key it
/// is handed.
class SelectionGestures extends StatefulWidget {
  const SelectionGestures({super.key, required this.builder});

  /// Builds the [EditableText]. It must be given [key] and
  /// `rendererIgnoresPointer: true`.
  final Widget Function(BuildContext context, Key key) builder;

  @override
  State<SelectionGestures> createState() => _SelectionGesturesState();
}

class _SelectionGesturesState extends State<SelectionGestures>
    implements TextSelectionGestureDetectorBuilderDelegate {
  @override
  final editableTextKey = GlobalKey<EditableTextState>();

  @override
  bool get forcePressEnabled => false;

  @override
  bool get selectionEnabled => true;

  late final _gestures = TextSelectionGestureDetectorBuilder(delegate: this);

  @override
  Widget build(BuildContext context) => _gestures.buildGestureDetector(
    behavior: HitTestBehavior.translucent,
    child: widget.builder(context, editableTextKey),
  );
}
