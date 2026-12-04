// SelectionGestures wraps a bare EditableText in the standard
// TextSelectionGestureDetectorBuilder pattern. These tests mirror the three
// user-facing surfaces that were bare before: the multiline comment composer,
// the single-line plugin setting fields, and the read-only diagnostics detail.
import 'package:flutter/gestures.dart' show PointerDeviceKind;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/theme.dart';
import 'package:yesplaymusic/ui.dart';

Widget _harness(Widget child) => WidgetsApp(
  color: const Color(0xFF0B0B0D),
  builder: (_, _) => Center(child: SizedBox(width: 400, child: child)),
);

Widget _editable({
  required TextEditingController controller,
  bool readOnly = false,
  bool obscureText = false,
  int? maxLines = 1,
}) => SelectionGestures(
  builder: (_, key) => EditableText(
    key: key,
    rendererIgnoresPointer: true,
    controller: controller,
    focusNode: FocusNode(),
    readOnly: readOnly,
    obscureText: obscureText,
    style: ts(20, w: w500, c: white, h: 1.5),
    cursorColor: accent,
    backgroundCursorColor: wa(0.3),
    selectionColor: accent.withValues(alpha: 0.35),
    maxLines: maxLines,
    keyboardType: maxLines == null
        ? TextInputType.multiline
        : TextInputType.text,
  ),
);

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 5; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Offset _caret(WidgetTester t, int offset) {
  final editable = t.state<EditableTextState>(find.byType(EditableText));
  final render = editable.renderEditable;
  return render.localToGlobal(
    render.getLocalRectForCaret(TextPosition(offset: offset)).centerLeft,
  );
}

TextEditingController _controllerOf(WidgetTester t) =>
    t.state<EditableTextState>(find.byType(EditableText)).widget.controller;

void main() {
  testWidgets(
    'dragging with a mouse selects across lines of a multiline composer field',
    (t) async {
      final controller = TextEditingController(
        text: 'alpha beta\ngamma delta\nepsilon',
      );
      addTearDown(controller.dispose);
      await t.pumpWidget(
        _harness(_editable(controller: controller, maxLines: null)),
      );
      await _frames(t);

      await t.dragFrom(
        _caret(t, 3),
        _caret(t, 20) - _caret(t, 3),
        kind: PointerDeviceKind.mouse,
      );
      await _frames(t);

      expect(
        controller.selection.textInside(controller.text),
        controller.text.substring(3, 20),
      );
      expect(controller.selection.isCollapsed, isFalse);
    },
    variant: const TargetPlatformVariant({
      TargetPlatform.macOS,
      TargetPlatform.windows,
      TargetPlatform.linux,
    }),
  );

  testWidgets('double-clicking a word selects it', (t) async {
    final controller = TextEditingController(text: 'alpha beta gamma');
    addTearDown(controller.dispose);
    await t.pumpWidget(_harness(_editable(controller: controller)));
    await _frames(t);

    final tapTarget = _caret(t, 7);
    final gesture = await t.startGesture(
      tapTarget,
      kind: PointerDeviceKind.mouse,
    );
    await gesture.up();
    await t.pump();
    await gesture.down(tapTarget);
    await t.pump();
    await gesture.up();
    await _frames(t);

    expect(controller.selection.textInside(controller.text), 'beta');
  }, variant: TargetPlatformVariant.desktop());

  testWidgets('dragging selects text in a read-only detail field', (t) async {
    final controller = TextEditingController(
      text: 'diagnostic output line one\nline two here',
    );
    addTearDown(controller.dispose);
    await t.pumpWidget(
      _harness(
        _editable(controller: controller, readOnly: true, maxLines: null),
      ),
    );
    await _frames(t);

    await t.dragFrom(
      _caret(t, 2),
      _caret(t, 12) - _caret(t, 2),
      kind: PointerDeviceKind.mouse,
    );
    await _frames(t);

    expect(
      _controllerOf(t).selection.textInside(controller.text),
      'agnostic o',
    );
    // Read-only: selection changed, text did not.
    expect(controller.text, 'diagnostic output line one\nline two here');
  }, variant: TargetPlatformVariant.desktop());

  testWidgets('dragging selects part of a single-line setting field', (
    t,
  ) async {
    final controller = TextEditingController(text: 'user@example.com');
    addTearDown(controller.dispose);
    await t.pumpWidget(_harness(_editable(controller: controller)));
    await _frames(t);

    await t.dragFrom(
      _caret(t, 0),
      _caret(t, 4) - _caret(t, 0),
      kind: PointerDeviceKind.mouse,
    );
    await _frames(t);

    expect(controller.selection.textInside(controller.text), 'user');
  }, variant: TargetPlatformVariant.desktop());
}
