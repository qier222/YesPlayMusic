import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/ui/scroll_edge_fade.dart';

void main() {
  group('ScrollEdgeFade.computeEdges', () {
    test('returns 0 at start and 1 at end when at top of overflowing list', () {
      final edges = ScrollEdgeFade.computeEdges(
        extentBefore: 0,
        extentAfter: 200,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(edges.start, 0.0);
      expect(edges.end, 1.0);
    });

    test('returns 1 on both edges when scrolled in middle', () {
      final edges = ScrollEdgeFade.computeEdges(
        extentBefore: 120,
        extentAfter: 120,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(edges.start, 1.0);
      expect(edges.end, 1.0);
    });

    test('returns 1 at start and 0 at end when scrolled to bottom', () {
      final edges = ScrollEdgeFade.computeEdges(
        extentBefore: 200,
        extentAfter: 0,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(edges.start, 1.0);
      expect(edges.end, 0.0);
    });

    test('ramps smoothly and clamps negative overscroll', () {
      final partial = ScrollEdgeFade.computeEdges(
        extentBefore: 12,
        extentAfter: 6,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(partial.start, closeTo(0.5, 1e-6));
      expect(partial.end, closeTo(0.25, 1e-6));

      final negative = ScrollEdgeFade.computeEdges(
        extentBefore: -10,
        extentAfter: -5,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(negative.start, 0.0);
      expect(negative.end, 0.0);
    });

    test('respects fadeStart/fadeEnd flags and non-positive fadeSize', () {
      final noStart = ScrollEdgeFade.computeEdges(
        extentBefore: 100,
        extentAfter: 100,
        fadeSize: 24,
        fadeStart: false,
        fadeEnd: true,
      );
      expect(noStart.start, 0.0);
      expect(noStart.end, 1.0);

      final noEnd = ScrollEdgeFade.computeEdges(
        extentBefore: 100,
        extentAfter: 100,
        fadeSize: 24,
        fadeStart: true,
        fadeEnd: false,
      );
      expect(noEnd.start, 1.0);
      expect(noEnd.end, 0.0);

      final zeroSize = ScrollEdgeFade.computeEdges(
        extentBefore: 100,
        extentAfter: 100,
        fadeSize: 0,
        fadeStart: true,
        fadeEnd: true,
      );
      expect(zeroSize.start, 0.0);
      expect(zeroSize.end, 0.0);
    });
  });

  group('ScrollEdgeFade.buildGradient', () {
    test('returns solid opaque gradient when inactive or empty bounds', () {
      final inactive = ScrollEdgeFade.buildGradient(
        axis: Axis.vertical,
        bounds: const Rect.fromLTWH(0, 0, 200, 400),
        fadeSize: 24,
        start: 0,
        end: 0,
      );
      expect(inactive.colors, hasLength(2));
      expect(inactive.colors.every((c) => c.a == 1.0), isTrue);

      final empty = ScrollEdgeFade.buildGradient(
        axis: Axis.horizontal,
        bounds: Rect.zero,
        fadeSize: 24,
        start: 1,
        end: 1,
      );
      expect(empty.colors, hasLength(2));
    });

    test(
      'builds vertical and horizontal 4-stop gradients with clamped stops',
      () {
        final vertical = ScrollEdgeFade.buildGradient(
          axis: Axis.vertical,
          bounds: const Rect.fromLTWH(0, 0, 200, 200),
          fadeSize: 20,
          start: 1.0,
          end: 0.0,
        );
        expect(vertical.begin, Alignment.topCenter);
        expect(vertical.end, Alignment.bottomCenter);
        expect(vertical.colors.first.a, 0.0);
        expect(vertical.colors.last.a, 1.0);
        expect(vertical.stops, [0.0, 0.1, 0.9, 1.0]);

        final tinyHorizontal = ScrollEdgeFade.buildGradient(
          axis: Axis.horizontal,
          bounds: const Rect.fromLTWH(0, 0, 20, 100),
          fadeSize: 24,
          start: 1.0,
          end: 1.0,
        );
        expect(tinyHorizontal.begin, Alignment.centerLeft);
        expect(tinyHorizontal.end, Alignment.centerRight);
        expect(tinyHorizontal.stops, [0.0, 0.5, 0.5, 1.0]);
      },
    );
  });

  group('ScrollEdgeFade widget', () {
    Widget wrap(Widget child) => Directionality(
      textDirection: TextDirection.ltr,
      child: MediaQuery(
        data: const MediaQueryData(size: Size(400, 300)),
        child: Center(child: child),
      ),
    );

    testWidgets('updates edge fades at top, partial, middle, and bottom', (
      tester,
    ) async {
      final controller = ScrollController();
      addTearDown(controller.dispose);

      await tester.pumpWidget(
        wrap(
          SizedBox(
            width: 300,
            height: 200,
            child: ScrollEdgeFade(
              fadeSize: 24,
              child: ListView.builder(
                controller: controller,
                itemCount: 20,
                itemExtent: 40,
                itemBuilder: (_, i) => Text('Item $i'),
              ),
            ),
          ),
        ),
      );
      await tester.pump();

      final mask = tester.widget<ShaderMask>(find.byType(ShaderMask));
      expect(mask.blendMode, BlendMode.dstIn);

      final state = tester.state<ScrollEdgeFadeState>(
        find.byType(ScrollEdgeFade),
      );
      expect(state.effectiveEdges.start, 0.0);
      expect(state.effectiveEdges.end, 1.0);

      controller.jumpTo(12);
      await tester.pump();
      expect(state.effectiveEdges.start, closeTo(0.5, 1e-6));
      expect(state.effectiveEdges.end, 1.0);

      controller.jumpTo(200);
      await tester.pump();
      expect(state.effectiveEdges.start, 1.0);
      expect(state.effectiveEdges.end, 1.0);

      controller.jumpTo(controller.position.maxScrollExtent);
      await tester.pump();
      expect(state.effectiveEdges.start, 1.0);
      expect(state.effectiveEdges.end, 0.0);
    });

    testWidgets('keeps both edges at 0 when content does not overflow', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          SizedBox(
            width: 300,
            height: 200,
            child: ScrollEdgeFade(
              child: ListView(
                children: const [SizedBox(height: 40), SizedBox(height: 40)],
              ),
            ),
          ),
        ),
      );
      await tester.pump();

      final state = tester.state<ScrollEdgeFadeState>(
        find.byType(ScrollEdgeFade),
      );
      expect(state.effectiveEdges.start, 0.0);
      expect(state.effectiveEdges.end, 0.0);
      expect(find.byType(ShaderMask), findsNothing);
    });

    testWidgets('omits ShaderMask only while both edge fades are zero', (
      tester,
    ) async {
      final controller = ScrollController();
      addTearDown(controller.dispose);
      var fadeSize = 0.0;
      late StateSetter setHostState;

      await tester.pumpWidget(
        wrap(
          StatefulBuilder(
            builder: (_, setState) {
              setHostState = setState;
              return SizedBox(
                width: 300,
                height: 200,
                child: ScrollEdgeFade(
                  fadeSize: fadeSize,
                  child: ListView.builder(
                    controller: controller,
                    itemCount: 20,
                    itemExtent: 40,
                    itemBuilder: (_, i) => Text('Item $i'),
                  ),
                ),
              );
            },
          ),
        ),
      );
      await tester.pump();
      expect(find.byType(ShaderMask), findsNothing);

      setHostState(() => fadeSize = 24);
      await tester.pump();
      await tester.pump();
      expect(find.byType(ShaderMask), findsOneWidget);

      setHostState(() => fadeSize = 0);
      await tester.pump();
      await tester.pump();
      expect(find.byType(ShaderMask), findsNothing);
    });

    testWidgets('disables individual edges and reacts to prop toggles', (
      tester,
    ) async {
      final controller = ScrollController();
      addTearDown(controller.dispose);
      var fadeStart = false;
      var fadeEnd = true;
      late StateSetter setHostState;

      await tester.pumpWidget(
        wrap(
          StatefulBuilder(
            builder: (_, setState) {
              setHostState = setState;
              return SizedBox(
                width: 300,
                height: 200,
                child: ScrollEdgeFade(
                  fadeStart: fadeStart,
                  fadeEnd: fadeEnd,
                  child: ListView.builder(
                    controller: controller,
                    itemCount: 20,
                    itemExtent: 40,
                    itemBuilder: (_, i) => Text('Item $i'),
                  ),
                ),
              );
            },
          ),
        ),
      );
      await tester.pump();

      controller.jumpTo(200);
      await tester.pump();

      final state = tester.state<ScrollEdgeFadeState>(
        find.byType(ScrollEdgeFade),
      );
      expect(state.effectiveEdges.start, 0.0);
      expect(state.effectiveEdges.end, 1.0);

      setHostState(() {
        fadeStart = true;
        fadeEnd = false;
      });
      await tester.pump();
      expect(state.effectiveEdges.start, 1.0);
      expect(state.effectiveEdges.end, 0.0);
    });

    testWidgets('supports horizontal scrolling and ignores nested axis', (
      tester,
    ) async {
      final outer = ScrollController();
      final inner = ScrollController();
      addTearDown(outer.dispose);
      addTearDown(inner.dispose);

      await tester.pumpWidget(
        wrap(
          SizedBox(
            width: 300,
            height: 200,
            child: ScrollEdgeFade(
              key: const ValueKey('outer'),
              child: SingleChildScrollView(
                controller: outer,
                child: Column(
                  children: [
                    SizedBox(
                      height: 80,
                      child: ScrollEdgeFade(
                        key: const ValueKey('inner'),
                        axis: Axis.horizontal,
                        child: ListView.builder(
                          controller: inner,
                          scrollDirection: Axis.horizontal,
                          itemCount: 15,
                          itemExtent: 60,
                          itemBuilder: (_, i) => Text('H$i'),
                        ),
                      ),
                    ),
                    const SizedBox(height: 500),
                  ],
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pump();

      final outerState = tester.state<ScrollEdgeFadeState>(
        find.byKey(const ValueKey('outer')),
      );
      final innerState = tester.state<ScrollEdgeFadeState>(
        find.byKey(const ValueKey('inner')),
      );

      expect(outerState.effectiveEdges.start, 0.0);
      expect(outerState.effectiveEdges.end, 1.0);
      expect(innerState.effectiveEdges.start, 0.0);
      expect(innerState.effectiveEdges.end, 1.0);

      // Scrolling the inner horizontal list must not alter the outer vertical fade.
      inner.jumpTo(200);
      await tester.pump();
      expect(innerState.effectiveEdges.start, 1.0);
      expect(innerState.effectiveEdges.end, 1.0);
      expect(outerState.effectiveEdges.start, 0.0);
      expect(outerState.effectiveEdges.end, 1.0);

      inner.jumpTo(inner.position.maxScrollExtent);
      await tester.pump();
      expect(innerState.effectiveEdges.start, 1.0);
      expect(innerState.effectiveEdges.end, 0.0);
      expect(outerState.effectiveEdges.start, 0.0);
    });
  });
}
