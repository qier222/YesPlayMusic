import 'dart:async';

import 'package:flutter/foundation.dart' show defaultTargetPlatform;
import 'package:flutter/gestures.dart' show PointerDeviceKind;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/music/models.dart' as m;
import 'package:yesplaymusic/music/source.dart';
import 'package:yesplaymusic/pages/common.dart' show SearchFieldBar;
import 'package:yesplaymusic/pages/remote.dart' show resetSearchQueryMemory;
import 'package:yesplaymusic/pages/search_results.dart' show resetSearchTab;
import 'package:yesplaymusic/pages/search_suggestions.dart';
import 'package:yesplaymusic/state.dart';

import 'pages_smoke_test.dart' show appFor, prepareEnv;

class _SuggestSource extends Source {
  _SuggestSource({
    this.id = 'demo',
    this.supportsSuggest = true,
    this.answers = const {},
    this.completers = const {},
    this.suggestError,
  });

  @override
  final String id;
  final bool supportsSuggest;
  final Map<String, List<String>> answers;
  final Map<String, Completer<List<String>>> completers;
  final Object? suggestError;
  final suggestQueries = <String>[];
  final searchQueries = <String>[];

  @override
  m.SourceInfo get info => m.SourceInfo(id: id, name: 'Demo');

  @override
  Set<String> get ops => {Op.search, if (supportsSuggest) Op.suggest};

  @override
  Future<List<String>> suggest(String query) async {
    suggestQueries.add(query);
    final error = suggestError;
    if (error != null) throw error;
    final completer = completers[query];
    if (completer != null) return completer.future;
    return answers[query] ?? const [];
  }

  @override
  Future<m.SearchResult> search(
    String query,
    m.SearchKind kind, {
    int offset = 0,
  }) async {
    if (kind == m.SearchKind.tracks) searchQueries.add(query);
    return const m.SearchResult();
  }
}

Future<void> _frames(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

Future<void> _pumpSuggestions(WidgetTester t) async {
  await t.pump(const Duration(milliseconds: 300));
  await t.pump();
}

Future<void> _type(WidgetTester t, String text) async {
  await t.enterText(find.byType(EditableText), text);
  await _pumpSuggestions(t);
}

EditableText _editable(WidgetTester t) =>
    t.widget<EditableText>(find.byType(EditableText));

SearchSuggestionsPanel _panel(WidgetTester t) =>
    t.widget<SearchSuggestionsPanel>(find.byType(SearchSuggestionsPanel));

void main() {
  setUpAll(prepareEnv);
  setUp(() {
    resetSearchQueryMemory();
    resetSearchTab();
  });

  Future<AppState> boot(WidgetTester t, List<_SuggestSource> sources) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);

    final app = AppState()..clearQueue();
    addTearDown(app.dispose);
    app.searchQueries = [];
    app.searchHits = [];
    app.clearSearchQueries();
    for (final s in sources) {
      app.sources.add(s);
    }
    app.setSource(sources.first.id);

    await t.pumpWidget(appFor(app));
    app.open('/search');
    await _frames(t);
    return app;
  }

  testWidgets('dragging with a mouse selects part of the search query', (
    t,
  ) async {
    final source = _SuggestSource();
    await boot(t, [source]);
    const query = 'yellow submarine';
    await _type(t, query);
    await _frames(t);
    final editable = t.state<EditableTextState>(find.byType(EditableText));
    final render = editable.renderEditable;
    Offset position(int offset) => render.localToGlobal(
      render.getLocalRectForCaret(TextPosition(offset: offset)).centerLeft,
    );
    final searches = source.searchQueries.length;

    await t.dragFrom(
      position(7),
      position(query.length) - position(7),
      kind: PointerDeviceKind.mouse,
    );
    await _frames(t);

    final controller = editable.widget.controller;
    expect(controller.text, query);
    expect(controller.selection.textInside(query), 'submarine');
    expect(source.searchQueries, hasLength(searches));
  }, variant: TargetPlatformVariant.desktop());

  testWidgets(
    'the platform select-all shortcut selects the existing search query',
    (t) async {
      final source = _SuggestSource();
      await boot(t, [source]);
      const query = 'yellow submarine';
      await _type(t, query);
      await _frames(t);
      expect(_editable(t).controller.selection.isCollapsed, isTrue);

      final meta = defaultTargetPlatform == TargetPlatform.macOS;
      final modifier = meta
          ? LogicalKeyboardKey.metaLeft
          : LogicalKeyboardKey.controlLeft;
      await t.sendKeyDownEvent(modifier);
      await t.sendKeyDownEvent(LogicalKeyboardKey.keyA);
      await t.sendKeyUpEvent(LogicalKeyboardKey.keyA);
      await t.sendKeyUpEvent(modifier);
      await _frames(t);

      final controller = _editable(t).controller;
      expect(controller.text, query);
      expect(controller.selection.isCollapsed, isFalse);
      expect(controller.selection.textInside(query), query);
    },
    variant: TargetPlatformVariant.desktop(),
  );

  testWidgets('debounced suggestions appear for a supported source', (t) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello', 'helium'],
      },
    );
    await boot(t, [source]);

    await t.enterText(find.byType(EditableText), 'he');
    await t.pump(const Duration(milliseconds: 100));
    expect(source.suggestQueries, isEmpty);

    await t.pump(const Duration(milliseconds: 200));
    await t.pump();
    expect(source.suggestQueries, ['he']);
    expect(find.byType(SearchSuggestionsPanel), findsOneWidget);
    expect(find.text('hello'), findsOneWidget);
    expect(find.text('helium'), findsOneWidget);

    final field = t.getRect(find.byType(SearchFieldBar));
    final panel = t.getRect(find.byType(SearchSuggestionsPanel));
    expect(panel.top - field.bottom, 8);
    expect(panel.left, field.left);
    expect(panel.right, field.right);
    expect(t.takeException(), isNull);
  });

  testWidgets('clicking a suggestion fills, submits, and records history', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello', 'helium'],
      },
    );
    final app = await boot(t, [source]);
    await _type(t, 'he');

    await t.tap(find.text('hello'));
    await _frames(t);

    expect(_editable(t).controller.text, 'hello');
    expect(app.searchQueries.first, 'hello');
    expect(source.searchQueries, ['hello']);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('arrow keys move the active suggestion and Enter selects it', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello', 'helium'],
      },
    );
    final app = await boot(t, [source]);
    await _type(t, 'he');

    expect(_panel(t).activeIndex, -1);
    await t.sendKeyEvent(LogicalKeyboardKey.arrowUp);
    await t.pump();
    expect(_panel(t).activeIndex, 1);
    await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await t.pump();
    expect(_panel(t).activeIndex, 0);
    await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await t.pump();
    expect(_panel(t).activeIndex, 1);
    await t.sendKeyEvent(LogicalKeyboardKey.arrowUp);
    await t.pump();
    expect(_panel(t).activeIndex, 0);

    await t.sendKeyEvent(LogicalKeyboardKey.enter);
    await _frames(t);

    expect(_editable(t).controller.text, 'hello');
    expect(app.searchQueries.first, 'hello');
    expect(source.searchQueries, ['hello']);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('modified arrows are left to editing and existing shortcuts', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello', 'helium'],
      },
    );
    await boot(t, [source]);
    await _type(t, 'he');

    await t.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
    await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await t.pump();
    expect(_panel(t).activeIndex, -1);
    await t.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);

    await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await t.pump();
    expect(_panel(t).activeIndex, 0);
    expect(t.takeException(), isNull);
  });

  testWidgets('Escape closes suggestions and ordinary Enter still searches', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello'],
      },
    );
    final app = await boot(t, [source]);
    await _type(t, 'he');

    await t.sendKeyEvent(LogicalKeyboardKey.escape);
    await t.pump();
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(_editable(t).controller.text, 'he');
    expect(app.searchQueries, isEmpty);

    await t.testTextInput.receiveAction(TextInputAction.done);
    await _frames(t);
    expect(source.searchQueries, ['he']);
    expect(app.searchQueries, ['he']);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets(
    'new input hides previous suggestions while the next load is pending',
    (t) async {
      final completer = Completer<List<String>>();
      final source = _SuggestSource(
        answers: const {
          'he': ['helium'],
        },
        completers: {'h': completer},
      );
      await boot(t, [source]);

      await _type(t, 'h');
      completer.complete(['hazel']);
      await t.pump();
      await t.pump();
      expect(find.text('hazel'), findsOneWidget);

      await t.enterText(find.byType(EditableText), 'he');
      await t.pump();
      expect(find.byType(SearchSuggestionsPanel), findsNothing);
      expect(find.text('hazel'), findsNothing);

      await _pumpSuggestions(t);
      expect(find.text('helium'), findsOneWidget);
      expect(t.takeException(), isNull);
    },
  );

  testWidgets('stale responses do not overwrite newer query suggestions', (
    t,
  ) async {
    final completers = {
      'h': Completer<List<String>>(),
      'he': Completer<List<String>>(),
    };
    final source = _SuggestSource(completers: completers);
    await boot(t, [source]);

    await _type(t, 'h');
    expect(source.suggestQueries, ['h']);
    await _type(t, 'he');
    expect(source.suggestQueries, ['h', 'he']);

    completers['he']!.complete(['helium']);
    await t.pump();
    await t.pump();
    expect(find.text('helium'), findsOneWidget);

    completers['h']!.complete(['hazel']);
    await t.pump();
    await t.pump();
    expect(find.text('hazel'), findsNothing);
    expect(find.text('helium'), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  testWidgets('unsupported suggest degrades and ordinary search still works', (
    t,
  ) async {
    final source = _SuggestSource(supportsSuggest: false);
    final app = await boot(t, [source]);
    await _type(t, 'he');

    expect(source.suggestQueries, isEmpty);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);

    await t.testTextInput.receiveAction(TextInputAction.done);
    await _frames(t);
    expect(source.searchQueries, ['he']);
    expect(app.searchQueries, ['he']);
    expect(t.takeException(), isNull);
  });

  testWidgets('failing suggest degrades and ordinary search still works', (
    t,
  ) async {
    final source = _SuggestSource(suggestError: StateError('offline'));
    final app = await boot(t, [source]);
    await _type(t, 'he');

    expect(source.suggestQueries, ['he']);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);

    await t.testTextInput.receiveAction(TextInputAction.done);
    await _frames(t);
    expect(source.searchQueries, ['he']);
    expect(app.searchQueries, ['he']);
    expect(t.takeException(), isNull);
  });

  testWidgets('IME composition does not trigger premature suggestions', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        '你': ['你好'],
      },
    );
    await boot(t, [source]);
    await t.showKeyboard(find.byType(EditableText));
    await t.pump();

    t.testTextInput.updateEditingValue(
      const TextEditingValue(
        text: 'ni',
        selection: TextSelection.collapsed(offset: 2),
        composing: TextRange(start: 0, end: 2),
      ),
    );
    await t.pump();
    await _pumpSuggestions(t);
    expect(source.suggestQueries, isEmpty);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);

    t.testTextInput.updateEditingValue(
      const TextEditingValue(
        text: '你',
        selection: TextSelection.collapsed(offset: 1),
      ),
    );
    await t.pump();
    await _pumpSuggestions(t);
    expect(source.suggestQueries, ['你']);
    expect(find.text('你好'), findsOneWidget);
    expect(t.takeException(), isNull);
  });

  testWidgets('whitespace-only input does not request suggestions', (t) async {
    final source = _SuggestSource();
    await boot(t, [source]);
    await _type(t, '   ');

    expect(source.suggestQueries, isEmpty);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('an empty suggestion list stays hidden', (t) async {
    final source = _SuggestSource(answers: const {'he': <String>[]});
    await boot(t, [source]);
    await _type(t, 'he');

    expect(source.suggestQueries, ['he']);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('suggestions are trimmed, deduplicated, capped, and ellipsized', (
    t,
  ) async {
    final long = 'long suggestion ${'x' * 240}';
    final source = _SuggestSource(
      answers: {
        'he': [
          ' alpha ',
          'alpha',
          '',
          '   ',
          'beta',
          'gamma',
          'delta',
          'epsilon',
          'zeta',
          long,
          'theta',
          'iota',
        ],
      },
    );
    await boot(t, [source]);
    await _type(t, 'he');

    expect(_panel(t).suggestions, [
      'alpha',
      'beta',
      'gamma',
      'delta',
      'epsilon',
      'zeta',
      long,
      'theta',
    ]);
    expect(t.takeException(), isNull);

    await t.enterText(find.byType(EditableText), 'empty');
    await _pumpSuggestions(t);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(source.suggestQueries, ['he', 'empty']);

    await t.enterText(find.byType(EditableText), '   ');
    await _pumpSuggestions(t);
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(source.suggestQueries, ['he', 'empty']);
  });

  testWidgets('clicking outside closes suggestions without submitting', (
    t,
  ) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello'],
      },
    );
    final app = await boot(t, [source]);
    await _type(t, 'he');
    expect(find.byType(SearchSuggestionsPanel), findsOneWidget);

    await t.tapAt(const Offset(640, 300));
    await t.pump();
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(_editable(t).controller.text, 'he');
    expect(app.searchQueries, isEmpty);
    expect(t.takeException(), isNull);
  });

  testWidgets('losing focus hides open suggestions', (t) async {
    final source = _SuggestSource(
      answers: const {
        'he': ['hello'],
      },
    );
    await boot(t, [source]);
    await _type(t, 'he');
    expect(find.byType(SearchSuggestionsPanel), findsOneWidget);

    FocusManager.instance.primaryFocus?.unfocus();
    await t.pump();
    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });

  testWidgets('switching sources drops an in-flight suggestion response', (
    t,
  ) async {
    final completer = Completer<List<String>>();
    final first = _SuggestSource(id: 'first', completers: {'h': completer});
    final second = _SuggestSource(id: 'second');
    final app = await boot(t, [first, second]);

    await _type(t, 'h');
    expect(first.suggestQueries, ['h']);

    app.setSource('second');
    await _frames(t);
    completer.complete(['stale']);
    await _frames(t);

    expect(find.byType(SearchSuggestionsPanel), findsNothing);
    expect(t.takeException(), isNull);
  });
}
