import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/pages/common.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.pump(const Duration(milliseconds: 80));
  }
}

Future<bool> _dialog(
  AppState app, {
  String confirm = 'Yes',
  String cancel = 'No',
}) => app.pluginUi.dialog(
  owner: Object(),
  pluginId: 'plug',
  pluginName: 'Plugin Name',
  title: 'Plugin question',
  message: 'Plugin message',
  confirmText: confirm,
  cancelText: cancel,
  danger: false,
);

void main() {
  late AppState app;

  setUpAll(prepareEnv);
  setUp(() {
    app = AppState();
    app.clearQueue();
  });
  tearDown(() => app.dispose());

  Future<void> boot(WidgetTester t) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(
      appFor(app, child: const Shell(), locale: const Locale('en')),
    );
    await _frames(t);
  }

  testWidgets('shows attribution, title, message and both buttons', (t) async {
    await boot(t);
    final answer = _dialog(app);
    await _frames(t);

    expect(find.text('From Plugin Name'), findsOneWidget);
    expect(find.text('Plugin question'), findsOneWidget);
    expect(find.text('Plugin message'), findsOneWidget);
    expect(find.text('No'), findsOneWidget);
    expect(find.text('Yes'), findsOneWidget);

    await t.tap(find.text('Yes'));
    await _frames(t);
    expect(await answer, true);
    expect(app.pluginUi.active, isNull);
  });

  testWidgets(
    'cancel button, backdrop, Escape and Enter have approved semantics',
    (t) async {
      await boot(t);

      var answer = _dialog(app);
      await _frames(t);
      await t.tap(find.text('No'));
      await _frames(t);
      expect(await answer, false);

      answer = _dialog(app);
      await _frames(t);
      await t.tapAt(const Offset(8, 8));
      await _frames(t);
      expect(await answer, false);

      answer = _dialog(app);
      await _frames(t);
      await t.sendKeyEvent(LogicalKeyboardKey.escape);
      await _frames(t);
      expect(await answer, false);

      answer = _dialog(app);
      await _frames(t);
      await t.sendKeyEvent(LogicalKeyboardKey.enter);
      await _frames(t);
      expect(await answer, true);
    },
  );

  testWidgets('maximum-length wide button labels fit without overflow', (
    t,
  ) async {
    await boot(t);
    final wide = 'W' * 24;
    final answer = _dialog(app, confirm: wide, cancel: wide);
    await _frames(t);

    expect(find.text(wide), findsNWidgets(2));
    expect(t.takeException(), isNull);

    app.pluginUi.completeActive(false);
    await _frames(t);
    expect(await answer, false);
  });

  testWidgets('an app dialog above it keeps keyboard focus until dismissed', (
    t,
  ) async {
    await boot(t);
    final shellContext = t.element(find.byType(Shell));
    final appAnswer = confirmAction(
      shellContext,
      icon: 'info',
      title: 'App question',
      action: 'App yes',
    );
    await _frames(t);

    final pluginAnswer = _dialog(app, confirm: 'Plugin yes');
    await _frames(t);
    expect(find.text('App question'), findsOneWidget);
    expect(find.text('Plugin question'), findsOneWidget);

    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await _frames(t);
    expect(await appAnswer, true);
    expect(app.pluginUi.active, isNotNull);

    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await _frames(t);
    expect(await pluginAnswer, true);
  });
}
