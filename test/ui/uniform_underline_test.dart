import 'dart:ui' show PointerDeviceKind;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/links.dart';
import 'package:yesplaymusic/theme.dart';

void main() {
  testWidgets(
    'LinkText draws a single continuous underline for mixed CJK/Latin',
    (tester) async {
      await tester.pumpWidget(
        Directionality(
          textDirection: TextDirection.ltr,
          child: Center(
            child: LinkText(const [
              (text: '風 feat. 理芽', route: '/album/1'),
            ], style: ts(28, w: w800)),
          ),
        ),
      );

      final gesture = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await gesture.addPointer(location: Offset.zero);
      addTearDown(gesture.removePointer);

      final center = tester.getCenter(find.byType(LinkText));
      await gesture.moveTo(center);
      await tester.pump();

      expect(find.byType(UniformUnderline), paints..line());
    },
  );
}
