import 'platform/io.dart';
import 'dart:ui' show AppExitResponse;

import 'package:flutter/foundation.dart' show kIsWeb;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:path/path.dart' as p;

import 'analytics.dart';
import 'binding.dart';
import 'cover_color.dart';
import 'global_shortcuts.dart';
import 'l10n/l10n.dart';
import 'log.dart';
import 'music/player.dart';
import 'media_session.dart';
import 'net/proxy.dart';
import 'shell.dart';
import 'shortcuts.dart';
import 'state.dart';
import 'track_notification.dart';
import 'updater.dart';
import 'version.dart';
import 'theme.dart';

Future<void> main(List<String> args) async {
  AppBinding.init();
  final safeMode = args.contains('--safe-mode');
  // Open the log first so errors during later initialization are recorded too
  AppLog.init(p.join(AppState.supportDir(), 'logs'));
  AppLog.captureErrors();
  AppLog.write(
    'I',
    'YesPlayMusicNext $appVersion starting (${Platform.operatingSystem} '
        '${Platform.operatingSystemVersion}）',
  );
  // Network covers etc. also use the system proxy (HttpClient doesn't read macOS proxy settings itself).
  HttpOverrides.global = _AppHttpOverrides(systemProxy());
  AudioEngine.init();
  // The home page date line is formatted with DateFormat for the UI language, so load date data for all locales first
  await initializeDateFormatting();
  // Hydrate previously extracted cover colors from disk so cached covers hit synchronously on launch.
  CoverColors.instance.initDiskCache(
    p.join(AppState.supportDir(), 'cache', 'cover_colors.json'),
  );
  // Precompute the dominant color of every cover (48×48 thumbnails, tens of ms) so pages get colors synchronously without flicker
  final manifest = await AssetManifest.loadFromAssetBundle(rootBundle);
  await CoverColors.instance.preload(
    manifest
        .listAssets()
        .where((a) => a.startsWith('assets/covers/') && a.endsWith('.jpg'))
        .map((a) => a.substring('assets/covers/'.length, a.length - 4)),
  );
  runApp(YesPlayMusic(safeMode: safeMode));
}

class _AppHttpOverrides extends HttpOverrides {
  _AppHttpOverrides(this.proxy);
  final HttpProxy? proxy;

  // Some image hosts reject requests with "Dart" in the UA and return 403. Adding
  // User-Agent in the headers only appends to the default value, so replace the client's userAgent instead.
  @override
  HttpClient createHttpClient(SecurityContext? context) {
    final c = super.createHttpClient(context)..userAgent = 'YesPlayMusic';
    if (proxy != null) c.findProxy = proxy!.findProxy;
    return c;
  }
}

class YesPlayMusic extends StatefulWidget {
  const YesPlayMusic({super.key, this.safeMode = false});
  final bool safeMode;

  @override
  State<YesPlayMusic> createState() => _YesPlayMusicState();
}

class _YesPlayMusicState extends State<YesPlayMusic>
    with WidgetsBindingObserver, SingleTickerProviderStateMixin {
  late final state = AppState(safeMode: widget.safeMode);
  late int _swatch = state.swatch;
  late String _lang = state.lang;
  late int _appearanceRev = state.appearanceRevision;
  late final _keys = ShortcutHandler(state);
  late final _globalKeys = GlobalShortcutService(state);
  late final _media = MediaSession(state);
  late final _notifications = TrackNotificationService(state);
  late final AppLifecycleListener _lifecycle;
  late final AnimationController _themeAnim = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 360),
  )..addListener(_onThemeTick);
  ActiveLook? _animFrom, _animTo;
  ActiveLook _lastLook = activeLook;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _syncBrightness();
    state.addListener(_onState);
    _keys.attach();
    if (!kIsWeb) {
      _globalKeys.attach();
      _media.attach();
      _notifications.attach();
    }
    // Refetch the library when the window comes back to the front (a song may have just been liked in the official client)
    _lifecycle = AppLifecycleListener(
      onResume: state.onAppResume,
      onExitRequested: () async {
        await state.stopForExit().timeout(
          const Duration(milliseconds: 250),
          onTimeout: () {},
        );
        await _globalKeys.detach();
        await Analytics.instance.flush(timeout: const Duration(seconds: 2));
        return AppExitResponse.exit;
      },
    );
    if (kIsWeb) {
      state.initWebClient();
    } else {
      state.initLocalLibrary();
      state.loadPlugins();
      state.startMcpIfEnabled();
      state.startWebUiIfEnabled();
      Updater.instance.start();
      Analytics.instance.start(snapshot: state.analyticsSnapshot);
    }
  }

  void _syncBrightness() {
    final b = WidgetsBinding.instance.platformDispatcher.platformBrightness;
    state.setSystemBrightness(b == Brightness.dark);
  }

  @override
  void didChangePlatformBrightness() {
    _syncBrightness();
  }

  void _markAllNeedsBuild() {
    if (!mounted) return;
    void mark(Element e) {
      e.markNeedsBuild();
      e.visitChildren(mark);
    }

    (context as Element).visitChildren(mark);
  }

  void _onThemeTick() {
    final from = _animFrom;
    final to = _animTo;
    if (from == null || to == null) return;
    final t = Curves.easeInOutCubic.transform(_themeAnim.value);
    setActiveLook(ActiveLook.lerp(from, to, t));
    if (_themeAnim.isCompleted) {
      _animFrom = null;
      _animTo = null;
    }
    _markAllNeedsBuild();
  }

  /// Theme colors are globals; const widgets don't rebuild on their own.
  /// We used to remount the whole tree with a key, which replayed the pages' entrance animations;
  /// now every element is marked for rebuild in place, keeping state and animations.
  void _onState() {
    final swatchChanged = state.swatch != _swatch;
    final langChanged = state.lang != _lang;
    final appearanceChanged = state.appearanceRevision != _appearanceRev;
    if (!swatchChanged && !langChanged && !appearanceChanged) return;
    _swatch = state.swatch;
    _lang = state.lang;
    _appearanceRev = state.appearanceRevision;
    if (swatchChanged || appearanceChanged) {
      final prev = _themeAnim.isAnimating ? activeLook : _lastLook;
      state.applyTheme();
      final next = activeLook;
      _lastLook = next;
      final sameSkinVariantSwap =
          appearanceChanged &&
          state.appearanceSmoothTransition &&
          !prev.trusted &&
          !next.trusted &&
          prev.appearance != null &&
          next.appearance != null &&
          prev.appearance!.id == next.appearance!.id &&
          prev.appearance!.variantId != next.appearance!.variantId;
      if (sameSkinVariantSwap) {
        _animFrom = prev;
        _animTo = next;
        setActiveLook(prev);
        _themeAnim.forward(from: 0);
      } else {
        _themeAnim.stop();
        _animFrom = null;
        _animTo = null;
      }
    }
    if (langChanged) setState(() {});
    _markAllNeedsBuild();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _themeAnim.dispose();
    state.removeListener(_onState);
    _keys.detach();
    _globalKeys.detach();
    _media.detach();
    _notifications.detach();
    _lifecycle.dispose();
    state.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return WidgetsApp(
      title: 'YesPlayMusicNext',
      color: const Color(0xFF0B0B0D),
      debugShowCheckedModeBanner: false,
      locale: state.locale,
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
            if (!_themeAnim.isAnimating) state.applyTheme();
            return KeyedSubtree(
              child: AppScope(
                state: state,
                child: DefaultTextStyle(
                  style: ts(14),
                  child: AppMenuBar(
                    app: state,
                    child: Overlay(
                      initialEntries: [
                        OverlayEntry(builder: (_) => const _AppRoot()),
                      ],
                    ),
                  ),
                ),
              ),
            );
          },
        );
      },
    );
  }
}

class _AppRoot extends StatelessWidget {
  const _AppRoot();

  @override
  Widget build(BuildContext context) {
    final loading = context.app.awaitingInitialAppearance;
    return AnimatedSwitcher(
      duration: const Duration(milliseconds: 220),
      switchInCurve: Curves.easeOut,
      switchOutCurve: Curves.easeIn,
      child: loading
          ? const _StartupSplash(key: ValueKey('startup-splash'))
          : const Shell(key: ValueKey('shell')),
    );
  }
}

class _StartupSplash extends StatefulWidget {
  const _StartupSplash({super.key});

  @override
  State<_StartupSplash> createState() => _StartupSplashState();
}

class _StartupSplashState extends State<_StartupSplash>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 900),
    lowerBound: 0.55,
    upperBound: 1.0,
  )..repeat(reverse: true);

  @override
  void dispose() {
    _pulse.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ColoredBox(
      color: P.ground,
      child: Center(
        child: FadeTransition(
          opacity: _pulse,
          child: ClipRRect(
            borderRadius: BorderRadius.circular(20),
            child: Image.asset('assets/app_icon.png', width: 72, height: 72),
          ),
        ),
      ),
    );
  }
}
