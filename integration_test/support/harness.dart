// Shared harness for the UI-driven e2e tests (integration_test/).
//
// Boots the same widget tree as main() — WidgetsApp → AppScope → Overlay →
// Shell — with the production AppState and its real routing, scanning and
// queue logic. Only the playback engine is swapped for FakePlaybackEngine,
// so nothing touches libmpv, the sound card, the network or any account.
//
// Deliberately NOT started: global shortcuts, MediaSession, the updater,
// analytics and MCP. In main() those live in _YesPlayMusicState.initState and
// are app-process singletons; the e2e tree leaves them unattached instead of
// muting them, which is why no E2E dart-define is needed.
//
// Why not testWidgets: on macOS the desktop embedder enables the platform
// semantics handle whenever an accessibility client probes the window, at a
// time the test cannot control, so the end-of-test check "A SemanticsHandle
// was active at the end of the test" fails nondeterministically — regardless
// of testWidgets' semanticsEnabled parameter (verified in ui_smoke_test).
// These tests therefore run with plain test() and drive the live binding
// directly: runTest with an empty invariant checker, plus a WidgetController
// subclass for taps/drags/text, exactly like WidgetTester routes them.
import 'dart:io';

import 'package:flutter/gestures.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:yesplaymusic/shortcuts.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';

import 'fake_engine.dart';

/// One-time environment setup, mirroring what main() does for the UI:
/// date formatting data and the bundled Archivo fonts (the default Ahem test
/// font draws every glyph as a box, much wider than real Latin glyphs,
/// producing fake overflows). CJK stays Ahem, close to real glyph widths.
Future<void> prepareE2E() async {
  await initializeDateFormatting();
  final families = <String, List<String>>{};
  for (final f in Directory('assets/fonts').listSync().whereType<File>()) {
    final name = f.uri.pathSegments.last;
    final family = name.startsWith('ArchivoSemiExpanded')
        ? 'ArchivoSemi'
        : name.startsWith('ArchivoExpanded')
        ? 'ArchivoWide'
        : 'Archivo';
    (families[family] ??= []).add(f.path);
  }
  for (final e in families.entries) {
    final loader = FontLoader(e.key);
    for (final path in e.value) {
      loader.addFont(
        Future.value(ByteData.sublistView(File(path).readAsBytesSync())),
      );
    }
    await loader.load();
  }
}

/// The live binding all e2e tests share.
IntegrationTestWidgetsFlutterBinding get e2eBinding =>
    IntegrationTestWidgetsFlutterBinding.ensureInitialized();

/// Drives the live binding with taps, drags and text input.
///
/// WidgetController supplies the whole gesture API; the two overrides make it
/// behave like WidgetTester: simulated events are sent as test-source events
/// (they actually reach the widgets), and physical device events are ignored.
class E2EDriver extends LiveWidgetController implements HitTestDispatcher {
  E2EDriver(super.binding) {
    binding.deviceEventDispatcher = this;
  }

  @override
  IntegrationTestWidgetsFlutterBinding get binding =>
      super.binding as IntegrationTestWidgetsFlutterBinding;

  @override
  void dispatchEvent(PointerEvent event, HitTestResult result) {
    // Real device events are not part of the scripted test; drop them.
  }

  @override
  Future<void> sendEventToBinding(PointerEvent event) async {
    binding.handlePointerEventForSource(
      event,
      source: TestBindingEventSource.test,
    );
  }

  /// The live binding's pump: waits for an actually rendered frame.
  @override
  Future<void> pump([Duration? duration]) => binding.pump(duration);

  /// View size for the test window.
  void setViewSize(double width, double height) {
    view.physicalSize = Size(width, height);
    view.devicePixelRatio = 1;
  }

  /// Types [text] into the focused editable, like WidgetTester.enterText:
  /// focuses the field through the binding's test text input, then updates it.
  Future<void> enterText(Finder finder, String text) async {
    final editable = state<EditableTextState>(
      find.descendant(
        of: finder,
        matching: find.byType(EditableText),
        matchRoot: true,
      ),
    );
    binding.focusedEditable = editable;
    await pump();
    binding.testTextInput.enterText(text);
    await pump();
  }

  void resetView() => view.reset();
}

/// Runs [body] inside the binding's runTest, with invariant verification
/// skipped (it is what rejects the embedder's platform semantics handle).
/// Widgets are unmounted between tests by runTest's own cleanup.
Future<void> e2eTest(
  String description,
  Future<void> Function(E2EDriver t) body,
) async {
  test(description, () async {
    final binding = e2eBinding;
    final driver = E2EDriver(binding);
    try {
      await binding.runTest(() => body(driver), () {});
    } finally {
      // runTest leaves inTest true; postTest resets the binding for the next
      // test (focus manager, zones, pending exceptions) like testWidgets does.
      try {
        binding.postTest();
      } catch (_) {}
    }
  });
}

/// The app root used by the e2e tests: identical to YesPlayMusic.build, minus
/// the process-level integrations (menu bar, global shortcuts, media session).
class E2EApp extends StatefulWidget {
  const E2EApp({
    super.key,
    required this.state,
    this.locale = const Locale('zh'),
  });
  final AppState state;
  final Locale locale;

  @override
  State<E2EApp> createState() => _E2EAppState();
}

class _E2EAppState extends State<E2EApp> {
  AppState get state => widget.state;
  late final _keys = ShortcutHandler(state);

  @override
  void initState() {
    super.initState();
    // In-app shortcuts (⌘[ back, ⌘] forward, Space play/pause…) are pure
    // Dart and part of the shipped UI behavior, so the e2e app attaches them
    // like _YesPlayMusicState does. Global hotkeys/MediaSession/Updater/MCP
    // stay off: they are process-level integrations, not UI behavior.
    _keys.attach();
  }

  @override
  void dispose() {
    _keys.detach();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return WidgetsApp(
      title: 'YesPlayMusic',
      color: const Color(0xFF0B0B0D),
      debugShowCheckedModeBanner: false,
      locale: widget.locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localeListResolutionCallback: resolveAppLocale,
      localizationsDelegates: const [
        AppLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ],
      builder: (context, _) {
        syncGlobalL10n(context);
        return ListenableBuilder(
          listenable: state,
          builder: (context, _) {
            state.applyTheme();
            return AppScope(
              state: state,
              child: DefaultTextStyle(
                style: ts(14),
                child: Overlay(
                  initialEntries: [OverlayEntry(builder: (_) => const Shell())],
                ),
              ),
            );
          },
        );
      },
    );
  }
}

/// A booted app under test.
class E2ERig {
  E2ERig(this.app, this.engine);

  final AppState app;
  final FakePlaybackEngine engine;
}

/// Pages have spinners and entrance animations that pumpAndSettle never
/// finishes, so pump a fixed number of frames instead. The live binding pumps
/// in real time: each frame actually elapses [step] wall-clock time.
Future<void> frames(E2EDriver t, [int n = 10]) async {
  for (var i = 0; i < n; i++) {
    await t.pump(const Duration(milliseconds: 100));
  }
}

/// Boots the Shell into the test: production routing, fake engine, no
/// startup side effects. The default is the smallest window the app allows.
Future<E2ERig> bootE2E(
  E2EDriver t, {
  double width = 1280,
  double height = 800,
  Locale locale = const Locale('zh'),
}) async {
  // Wipe the per-process test support dir so prefs/player state never leak
  // from one test into the next (AppState reads them in its constructor).
  try {
    final dir = Directory(AppState.supportDir());
    if (dir.existsSync()) dir.deleteSync(recursive: true);
  } catch (_) {}

  final engine = FakePlaybackEngine();
  final prevFactory = AppState.engineFactory;
  AppState.engineFactory = () => engine;

  final app = AppState();
  // Never scan the developer's real ~/Music: tests opt into folders explicitly.
  app.musicFolders = [];

  t.setViewSize(width, height);
  t.binding.attachRootWidget(
    t.binding.wrapWithDefaultView(E2EApp(state: app, locale: locale)),
  );
  await frames(t);

  // Restore after the test's widgets are unmounted.
  void cleanup() {
    AppState.engineFactory = prevFactory;
    app.dispose();
    t.resetView();
  }

  _cleanups.add(cleanup);
  return E2ERig(app, engine);
}

final _cleanups = <void Function()>[];

/// Runs the boot cleanups; every test file must call this in tearDown.
void cleanupE2E() {
  for (final c in _cleanups.reversed) {
    try {
      c();
    } catch (_) {}
  }
  _cleanups.clear();
}

/// Adds [dir] as a music folder, waits for the scan to finish, and pumps
/// until the library UI reflects the result.
Future<void> scanMusicFolder(E2EDriver t, AppState app, String dir) async {
  final scan = app.addMusicFolder(dir);
  await frames(t, 2);
  await scan;
  await frames(t);
}

/// Taps the center of [finder], then pumps a few frames for the reaction.
Future<void> tapAndSettle(E2EDriver t, Finder finder) async {
  await t.tap(finder, warnIfMissed: false);
  await frames(t, 6);
}

/// Taps twice quickly (double tap), then pumps for the reaction.
Future<void> doubleTapAndSettle(E2EDriver t, Finder finder) async {
  final c = t.getCenter(finder);
  await t.tapAt(c);
  await t.pump(const Duration(milliseconds: 60));
  await t.tapAt(c);
  await frames(t, 6);
}

/// Secondary-clicks (right click) [finder], opening a context menu.
Future<void> rightClickAndSettle(E2EDriver t, Finder finder) async {
  await t.tap(finder, buttons: kSecondaryButton, warnIfMissed: false);
  await frames(t, 6);
}

/// The first song row in the library list (row number 1). The library sorts
/// fixture songs in an order the test doesn't control, so rows are picked by
/// position, and the titles are read back from the queue afterwards.
Finder get firstSongRow => find.byWidgetPredicate(
  (w) =>
      w.key is ValueKey<String> &&
      (w.key! as ValueKey<String>).value.startsWith('song-row-1-'),
);
