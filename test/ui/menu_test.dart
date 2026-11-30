import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/ui/menu.dart';

void main() {
  testWidgets('long artist submenu stays within viewport and scrolls', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 720);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    String? tapped;
    final artists = [
      for (var i = 1; i <= 30; i++)
        MenuItem('user', 'Artist $i', onTap: () => tapped = 'Artist $i'),
    ];

    late BuildContext rootCtx;
    await tester.pumpWidget(
      WidgetsApp(
        color: const Color(0xFF0B0B0D),
        locale: const Locale('en'),
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: const [
          AppLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
        ],
        builder: (context, _) {
          syncGlobalL10n(context);
          return Overlay(
            initialEntries: [
              OverlayEntry(
                builder: (ctx) {
                  rootCtx = ctx;
                  return const SizedBox.expand();
                },
              ),
            ],
          );
        },
      ),
    );
    addTearDown(closeMenu);

    showMenu(
      rootCtx,
      const Offset(200, 360),
      MenuSpec(
        title: 'Compilation Track',
        subtitle: artists.map((a) => a.label).join(', '),
        groups: [
          [MenuItem('user', 'View artist', subSplit: false, sub: artists)],
        ],
      ),
    );
    await tester.pumpAndSettle();

    final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: Offset.zero);
    addTearDown(mouse.removePointer);
    await mouse.moveTo(tester.getCenter(find.text('View artist')));
    await tester.pumpAndSettle();

    expect(tester.takeException(), isNull);
    expect(find.text('Artist 1'), findsOneWidget);

    final subScroll = find.byType(SingleChildScrollView).last;
    final rect = tester.getRect(subScroll);
    expect(rect.top, greaterThanOrEqualTo(0));
    expect(rect.bottom, lessThanOrEqualTo(720));

    final scrollable = tester.state<ScrollableState>(
      find.descendant(of: subScroll, matching: find.byType(Scrollable)),
    );
    expect(scrollable.position.maxScrollExtent, greaterThan(0));

    scrollable.position.jumpTo(scrollable.position.maxScrollExtent);
    await tester.pump();
    await tester.tap(find.text('Artist 30'));
    await tester.pump();
    expect(tapped, 'Artist 30');
    expect(tester.takeException(), isNull);
  });
}
