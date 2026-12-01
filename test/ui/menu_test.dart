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

  group('submenu safe triangle geometry', () {
    test(
      'pointInTriangle handles interior, edge, exterior, and degenerate',
      () {
        const a = Offset(0, 0);
        const b = Offset(100, -50);
        const c = Offset(100, 150);

        expect(pointInTriangle(const Offset(50, 20), a, b, c), isTrue);
        expect(pointInTriangle(const Offset(100, 0), a, b, c), isTrue);
        expect(pointInTriangle(const Offset(-1, 0), a, b, c), isFalse);
        expect(pointInTriangle(const Offset(50, 100), a, b, c), isFalse);

        // Collinear (degenerate) triangle returns false.
        expect(
          pointInTriangle(
            const Offset(50, 50),
            const Offset(0, 0),
            const Offset(50, 50),
            const Offset(100, 100),
          ),
          isFalse,
        );
      },
    );

    test('right-opening downward-aligned submenu', () {
      const anchor = Offset(150, 100);
      const subRect = Rect.fromLTWH(258, 94, 248, 200);

      // Diagonal move toward submenu is inside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(195, 140),
          subRect: subRect,
          opensLeft: false,
        ),
        isTrue,
      );
      // Pure vertical move is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(150, 140),
          subRect: subRect,
          opensLeft: false,
        ),
        isFalse,
      );
      // Moving away (left) is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(130, 120),
          subRect: subRect,
          opensLeft: false,
        ),
        isFalse,
      );
      // Edge padding absorbs slight overshoot above/below submenu corners.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(256, 90),
          subRect: subRect,
          opensLeft: false,
        ),
        isTrue,
      );
      // Anchor already past submenu edge returns false.
      expect(
        isInSubmenuSafeTriangle(
          anchor: const Offset(260, 100),
          point: const Offset(270, 120),
          subRect: subRect,
          opensLeft: false,
        ),
        isFalse,
      );
      // Empty submenu rect returns false.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(195, 140),
          subRect: Rect.zero,
          opensLeft: false,
        ),
        isFalse,
      );
    });

    test('right-opening upward-aligned submenu', () {
      const anchor = Offset(150, 400);
      const subRect = Rect.fromLTWH(258, 200, 248, 206);

      // Diagonal move up-right toward upward-aligned submenu is inside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(200, 340),
          subRect: subRect,
          opensLeft: false,
        ),
        isTrue,
      );
      // Pure vertical upward move is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(150, 340),
          subRect: subRect,
          opensLeft: false,
        ),
        isFalse,
      );
      // Moving steeply downward below the submenu is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchor,
          point: const Offset(180, 440),
          subRect: subRect,
          opensLeft: false,
        ),
        isFalse,
      );
    });

    test('left-opening downward-aligned and upward-aligned submenus', () {
      const subDown = Rect.fromLTWH(542, 94, 248, 200);
      const anchorDown = Offset(900, 100);

      // Diagonal down-left toward left submenu is inside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchorDown,
          point: const Offset(840, 140),
          subRect: subDown,
          opensLeft: true,
        ),
        isTrue,
      );
      // Pure vertical move is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchorDown,
          point: const Offset(900, 140),
          subRect: subDown,
          opensLeft: true,
        ),
        isFalse,
      );
      // Moving right (away from left submenu) is outside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchorDown,
          point: const Offset(920, 120),
          subRect: subDown,
          opensLeft: true,
        ),
        isFalse,
      );

      const subUp = Rect.fromLTWH(542, 200, 248, 206);
      const anchorUp = Offset(900, 400);
      // Diagonal up-left toward upward-aligned left submenu is inside.
      expect(
        isInSubmenuSafeTriangle(
          anchor: anchorUp,
          point: const Offset(840, 340),
          subRect: subUp,
          opensLeft: true,
        ),
        isTrue,
      );
    });

    test('isProgressingTowardSubmenu detects retreat and vertical drift', () {
      // Right-opening submenu.
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(210, 130),
          furthestX: 200,
          lastProgressPos: const Offset(200, 120),
          opensLeft: false,
        ),
        isTrue,
      );
      // Small vertical staircase step is tolerated.
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(200, 124),
          furthestX: 200,
          lastProgressPos: const Offset(200, 120),
          opensLeft: false,
        ),
        isTrue,
      );
      // Horizontal retreat cancels immediately.
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(190, 122),
          furthestX: 200,
          lastProgressPos: const Offset(200, 120),
          opensLeft: false,
        ),
        isFalse,
      );
      // Large vertical drift without horizontal progress cancels immediately.
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(200, 145),
          furthestX: 200,
          lastProgressPos: const Offset(200, 120),
          opensLeft: false,
        ),
        isFalse,
      );

      // Left-opening submenu.
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(830, 130),
          furthestX: 840,
          lastProgressPos: const Offset(840, 120),
          opensLeft: true,
        ),
        isTrue,
      );
      expect(
        isProgressingTowardSubmenu(
          point: const Offset(850, 122),
          furthestX: 840,
          lastProgressPos: const Offset(840, 120),
          opensLeft: true,
        ),
        isFalse,
      );
    });
  });

  group('mouse clicks', () {
    Future<BuildContext> pumpHost(WidgetTester tester) async {
      tester.view.physicalSize = const Size(1280, 720);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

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
      return rootCtx;
    }

    Future<TestGesture> mouseAt(WidgetTester tester) async {
      final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);
      return mouse;
    }

    // Real mouse input: frames elapse between the button press and release.
    // Regression test: the full-size backdrop Listener also receives the down
    // event and must not close the menu before the row's tap gesture completes.
    Future<void> realisticClick(
      WidgetTester tester,
      TestGesture mouse,
      Offset at,
    ) async {
      await mouse.moveTo(at);
      await tester.pump();
      await mouse.down(at);
      await tester.pump(const Duration(milliseconds: 120));
      await mouse.up();
      await tester.pump();
    }

    testWidgets('clicking a menu item with real mouse timing runs its tap', (
      tester,
    ) async {
      final ctx = await pumpHost(tester);
      var tapped = '';
      showMenu(
        ctx,
        const Offset(200, 200),
        MenuSpec(
          groups: [
            [
              MenuItem('music', 'Alpha', onTap: () => tapped = 'alpha'),
              MenuItem('music', 'Beta', onTap: () => tapped = 'beta'),
            ],
          ],
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Alpha'), findsOneWidget);

      final mouse = await mouseAt(tester);
      await realisticClick(tester, mouse, tester.getCenter(find.text('Alpha')));
      await tester.pumpAndSettle();

      expect(tapped, 'alpha');
      expect(find.text('Alpha'), findsNothing);
    });

    testWidgets(
      'pressing inside a panel but outside rows keeps the menu open',
      (tester) async {
        final ctx = await pumpHost(tester);
        showMenu(
          ctx,
          const Offset(200, 200),
          MenuSpec(
            groups: [
              [
                MenuItem('music', 'Alpha', onTap: () {}),
                MenuItem('music', 'Beta', onTap: () {}),
              ],
            ],
          ),
        );
        await tester.pumpAndSettle();

        final mouse = await mouseAt(tester);
        // The panel has 6px vertical padding: 3px above the first row is inside
        // the panel but outside every row.
        final textCenter = tester.getCenter(find.text('Alpha'));
        await realisticClick(
          tester,
          mouse,
          Offset(textCenter.dx, textCenter.dy - 20),
        );
        await tester.pumpAndSettle();

        expect(find.text('Alpha'), findsOneWidget);
      },
    );

    testWidgets('clicking outside the panel closes the menu', (tester) async {
      final ctx = await pumpHost(tester);
      showMenu(
        ctx,
        const Offset(200, 200),
        MenuSpec(
          groups: [
            [MenuItem('music', 'Alpha', onTap: () {})],
          ],
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Alpha'), findsOneWidget);

      final mouse = await mouseAt(tester);
      await realisticClick(tester, mouse, const Offset(1000, 600));
      await tester.pumpAndSettle();

      expect(find.text('Alpha'), findsNothing);
    });

    testWidgets('clicking a submenu item with real mouse timing runs its tap', (
      tester,
    ) async {
      final ctx = await pumpHost(tester);
      var tapped = '';
      showMenu(
        ctx,
        const Offset(100, 100),
        MenuSpec(
          groups: [
            [
              MenuItem(
                'user',
                'Parent',
                subSplit: false,
                sub: [
                  MenuItem('user', 'Child 1', onTap: () => tapped = 'child1'),
                  MenuItem('user', 'Child 2', onTap: () => tapped = 'child2'),
                ],
              ),
            ],
          ],
        ),
      );
      await tester.pumpAndSettle();

      final mouse = await mouseAt(tester);
      await mouse.moveTo(tester.getCenter(find.text('Parent')));
      await tester.pumpAndSettle();
      expect(find.text('Child 1'), findsOneWidget);

      await realisticClick(
        tester,
        mouse,
        tester.getCenter(find.text('Child 2')),
      );
      await tester.pumpAndSettle();

      expect(tapped, 'child2');
      expect(find.text('Parent'), findsNothing);
    });
  });

  group('context menu safe triangle interaction', () {
    Future<BuildContext> pumpHost(WidgetTester tester) async {
      tester.view.physicalSize = const Size(1280, 720);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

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
      return rootCtx;
    }

    MenuSpec buildSpec() => MenuSpec(
      groups: [
        [
          const MenuItem('user', 'Top item'),
          MenuItem(
            'user',
            'First sub',
            subSplit: false,
            sub: [
              for (var i = 1; i <= 6; i++) MenuItem('user', 'First sub $i'),
            ],
          ),
          MenuItem(
            'user',
            'Second sub',
            subSplit: false,
            sub: [
              for (var i = 1; i <= 4; i++) MenuItem('user', 'Second sub $i'),
            ],
          ),
          const MenuItem('user', 'Bottom item'),
        ],
      ],
    );

    testWidgets(
      'diagonal move across adjacent row keeps submenu open and entering submenu cancels pending switch',
      (tester) async {
        final ctx = await pumpHost(tester);
        showMenu(ctx, const Offset(100, 100), buildSpec());
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final firstRect = tester.getRect(find.text('First sub'));
        final secondRect = tester.getRect(find.text('Second sub'));

        // Hover the first submenu row near its left-middle.
        await mouse.moveTo(Offset(firstRect.left + 20, firstRect.center.dy));
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);

        // Move diagonally down-right across the second row toward the open submenu.
        await mouse.moveTo(Offset(secondRect.right + 10, secondRect.center.dy));
        await tester.pump();
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);

        // Enter the open submenu before the fallback timeout expires.
        final subItemCenter = tester.getCenter(find.text('First sub 4'));
        await mouse.moveTo(subItemCenter);
        await tester.pump(const Duration(milliseconds: 500));
        await tester.pumpAndSettle();

        // Pending switch was cancelled: first submenu stays open.
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);
      },
    );

    testWidgets(
      'pausing inside the safe triangle switches after fallback timeout',
      (tester) async {
        final ctx = await pumpHost(tester);
        showMenu(ctx, const Offset(100, 100), buildSpec());
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final firstRect = tester.getRect(find.text('First sub'));
        final secondRect = tester.getRect(find.text('Second sub'));

        await mouse.moveTo(Offset(firstRect.left + 20, firstRect.center.dy));
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsOneWidget);

        // Move diagonally into the second row (inside safe triangle) and stop.
        await mouse.moveTo(Offset(secondRect.right + 10, secondRect.center.dy));
        await tester.pump(const Duration(milliseconds: 100));
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);

        // After the fallback timeout, the second submenu opens.
        await tester.pump(kSubmenuSafeTriangleTimeout);
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsNothing);
        expect(find.text('Second sub 1'), findsOneWidget);
      },
    );

    testWidgets('pure vertical movement switches immediately without delay', (
      tester,
    ) async {
      final ctx = await pumpHost(tester);
      showMenu(ctx, const Offset(100, 100), buildSpec());
      await tester.pumpAndSettle();

      final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
      await mouse.addPointer(location: Offset.zero);
      addTearDown(mouse.removePointer);

      final firstCenter = tester.getCenter(find.text('First sub'));
      final secondCenter = tester.getCenter(find.text('Second sub'));
      final bottomCenter = tester.getCenter(find.text('Bottom item'));

      await mouse.moveTo(firstCenter);
      await tester.pumpAndSettle();
      expect(find.text('First sub 1'), findsOneWidget);

      // Pure vertical move down to the second submenu row switches immediately.
      await mouse.moveTo(Offset(firstCenter.dx, secondCenter.dy));
      await tester.pump();
      await tester.pump();
      expect(find.text('Second sub 1'), findsOneWidget);
      expect(find.text('First sub 1'), findsNothing);

      // Pure vertical move down to a non-submenu row closes the submenu immediately.
      await mouse.moveTo(Offset(firstCenter.dx, bottomCenter.dy));
      await tester.pump();
      await tester.pump();
      expect(find.text('Second sub 1'), findsNothing);
    });

    testWidgets(
      'retreating away from submenu inside triangle switches immediately',
      (tester) async {
        final ctx = await pumpHost(tester);
        showMenu(ctx, const Offset(100, 100), buildSpec());
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final firstRect = tester.getRect(find.text('First sub'));
        final secondRect = tester.getRect(find.text('Second sub'));

        await mouse.moveTo(Offset(firstRect.left + 20, firstRect.center.dy));
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsOneWidget);

        // Move diagonally into the second row (protected).
        final diagPos = Offset(secondRect.right + 10, secondRect.center.dy);
        await mouse.moveTo(diagPos);
        await tester.pump();
        expect(find.text('First sub 1'), findsOneWidget);

        // Retreat horizontally away from the submenu (> retreat threshold).
        await mouse.moveTo(Offset(diagPos.dx - 20, diagPos.dy));
        await tester.pump();
        await tester.pump();
        expect(find.text('First sub 1'), findsNothing);
        expect(find.text('Second sub 1'), findsOneWidget);
      },
    );

    testWidgets(
      'left-opening submenu protects diagonal move left and cancels on enter',
      (tester) async {
        final ctx = await pumpHost(tester);
        // Open near the right edge so submenus open to the left (_left == true).
        showMenu(ctx, const Offset(1150, 100), buildSpec());
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final firstRect = tester.getRect(find.text('First sub'));
        final secondRect = tester.getRect(find.text('Second sub'));

        // Hover near the right side of the first submenu row.
        await mouse.moveTo(Offset(firstRect.right + 10, firstRect.center.dy));
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsOneWidget);

        // Verify the submenu actually opened to the left of the main menu.
        final subRect = tester.getRect(find.text('First sub 1'));
        expect(subRect.right, lessThan(firstRect.left));

        // Move diagonally down-left across the second row toward the left submenu.
        await mouse.moveTo(Offset(secondRect.left - 10, secondRect.center.dy));
        await tester.pump();
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);

        // Enter the left submenu before timeout.
        await mouse.moveTo(tester.getCenter(find.text('First sub 4')));
        await tester.pump(const Duration(milliseconds: 500));
        await tester.pumpAndSettle();
        expect(find.text('First sub 1'), findsOneWidget);
        expect(find.text('Second sub 1'), findsNothing);
      },
    );

    testWidgets(
      'upward-aligned submenu protects diagonal move up across row above',
      (tester) async {
        final ctx = await pumpHost(tester);
        // Open near the bottom edge so the tall submenu aligns upwards (_up == true).
        showMenu(
          ctx,
          const Offset(100, 620),
          MenuSpec(
            groups: [
              [
                const MenuItem('user', 'Row above'),
                MenuItem(
                  'user',
                  'Tall sub',
                  subSplit: false,
                  sub: [
                    for (var i = 1; i <= 10; i++)
                      MenuItem('user', 'Tall sub $i'),
                  ],
                ),
              ],
            ],
          ),
        );
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final tallRect = tester.getRect(find.text('Tall sub'));
        final aboveRect = tester.getRect(find.text('Row above'));

        await mouse.moveTo(Offset(tallRect.left + 20, tallRect.center.dy));
        await tester.pumpAndSettle();
        expect(find.text('Tall sub 1'), findsOneWidget);

        // Verify the submenu actually aligned upwards.
        final topSubItem = tester.getRect(find.text('Tall sub 1'));
        expect(topSubItem.top, lessThan(aboveRect.top));

        // Move diagonally up-right across the row above toward the upward submenu.
        await mouse.moveTo(Offset(aboveRect.right + 10, aboveRect.center.dy));
        await tester.pump();
        expect(find.text('Tall sub 1'), findsOneWidget);

        // Enter the upward submenu before timeout.
        await mouse.moveTo(tester.getCenter(find.text('Tall sub 3')));
        await tester.pump(const Duration(milliseconds: 500));
        await tester.pumpAndSettle();
        expect(find.text('Tall sub 1'), findsOneWidget);
      },
    );

    testWidgets(
      'closing menu while safe-triangle timer is active leaks no timers',
      (tester) async {
        final ctx = await pumpHost(tester);
        showMenu(ctx, const Offset(100, 100), buildSpec());
        await tester.pumpAndSettle();

        final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
        await mouse.addPointer(location: Offset.zero);
        addTearDown(mouse.removePointer);

        final firstRect = tester.getRect(find.text('First sub'));
        final secondRect = tester.getRect(find.text('Second sub'));

        await mouse.moveTo(Offset(firstRect.left + 20, firstRect.center.dy));
        await tester.pumpAndSettle();

        // Trigger pending safe-triangle timer.
        await mouse.moveTo(Offset(secondRect.right + 10, secondRect.center.dy));
        await tester.pump();
        expect(find.text('First sub 1'), findsOneWidget);

        // Close menu immediately while timer is active; dispose must cancel timer cleanly.
        closeMenu();
        await tester.pump();
        expect(find.text('First sub 1'), findsNothing);
        expect(tester.takeException(), isNull);
      },
    );
  });
}
