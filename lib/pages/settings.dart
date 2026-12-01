import '../platform/io.dart';

import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:file_selector/file_selector.dart';
import 'package:path/path.dart' as p;
import 'package:qr_flutter/qr_flutter.dart';

import '../analytics.dart';
import '../appearance/loader.dart';
import '../cache/image_cache.dart';
import '../l10n/l10n.dart';
import '../log.dart';
import '../mcp/config.dart';
import '../media_session.dart';
import '../music/eq.dart';
import '../music/replay_gain.dart';
import '../music/source.dart';
import '../plugin/installer.dart';
import '../plugin/manifest.dart';
import '../plugin/plugin_source.dart';
import 'shortcuts_tab.dart';
import '../state.dart';
import '../system.dart';
import '../updater.dart';
import '../version.dart';
import '../webui/config.dart';
import '../theme.dart';
import '../ui.dart';
import 'appearance_picker.dart';
import 'common.dart';
import 'plugin_install.dart';
import 'plugin_settings.dart';
import 'plugin_ui.dart';

// Changing the theme rebuilds the whole tree, so the selected category lives outside
int _nav = 0;

/// Opens the "Plugins" category of Settings (used by "Add music source" in the empty library).
void openPluginSettings(AppState app) {
  _nav = 2;
  app.go('/settings');
}

class SettingsPage extends StatefulWidget {
  const SettingsPage({super.key}) : _supportsMediaKeys = null;

  @visibleForTesting
  const SettingsPage.withMediaKeysSupport({super.key, required bool supported})
    : _supportsMediaKeys = supported;

  final bool? _supportsMediaKeys;

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  final _scroll = ScrollController();

  void _selectNav(int i) {
    if (_nav == i) return;
    setState(() => _nav = i);
    if (_scroll.hasClients) _scroll.jumpTo(0);
  }

  @override
  void dispose() {
    _scroll.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final nav = [
      ('gear', l.settingsGeneral),
      ('keyboard', l.settingsShortcuts),
      ('plugin', l.settingsPlugins),
      ('mcp', 'MCP'),
      ('globe', l.settingsWebUi),
      ('info', l.settingsAbout),
    ];
    final currentNav = _nav.clamp(0, nav.length - 1);
    return Stack(
      children: [
        Positioned(left: 40, top: 20, child: BackBtn(onTap: app.back)),
        Positioned(
          left: 38,
          top: 72,
          // Line height fixed to Archivo: CJK fallback fonts like PingFang have different line heights, so titles would jump when switching languages
          child: CjkText(
            l.navSettings,
            maxLines: 1,
            softWrap: false,
            style: ts(44, w: w800, f: F.wide),
            strutStyle: StrutStyle(
              fontFamily: fontFamilyOf(F.wide),
              fontSize: 44,
              forceStrutHeight: true,
            ),
          ),
        ),
        Positioned(
          left: 40,
          top: 148,
          width: 200,
          child: Column(
            children: [
              for (final (i, it) in nav.indexed)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Tap(
                    onTap: () => _selectNav(i),
                    builder: (_, h, _) {
                      final sel = currentNav == i;
                      final fg = sel || h ? P.ink : P.muted;
                      return AnimatedContainer(
                        duration: fast,
                        height: 40,
                        padding: const EdgeInsets.symmetric(horizontal: 14),
                        decoration: squircle(
                          20,
                          color: sel
                              ? P.raised
                              : (h
                                    ? P.surface
                                    : P.surface.withValues(alpha: 0)),
                        ),
                        child: Row(
                          children: [
                            SizedBox(
                              width: 20,
                              height: 20,
                              child: Center(
                                child: Ico(it.$1, size: 20, color: fg),
                              ),
                            ),
                            const SizedBox(width: 10),
                            // Long labels (e.g. Russian) ellipsize instead of overflowing
                            Flexible(
                              child: tx(it.$2, 15, w: w500, f: F.semi, c: fg),
                            ),
                          ],
                        ),
                      );
                    },
                  ),
                ),
            ],
          ),
        ),
        Positioned(
          left: 280,
          right: 0,
          top: 140,
          bottom: 0,
          child: ScrollEdgeFade(
            child: SingleChildScrollView(
              controller: _scroll,
              padding: const EdgeInsets.fromLTRB(0, 8, 40, 140),
              child: AnimatedSwitcher(
                duration: const Duration(milliseconds: 200),
                transitionBuilder: fadeOnly,
                layoutBuilder: (cur, prev) => Stack(
                  alignment: Alignment.topLeft,
                  children: [...prev, ?cur],
                ),
                child: switch (currentNav) {
                  0 => _GeneralTab(
                    key: const ValueKey('general'),
                    onOpenPlugins: () => _selectNav(2),
                  ),
                  1 => ShortcutsTab(
                    key: const ValueKey('shortcuts'),
                    supportsMediaKeys:
                        widget._supportsMediaKeys ??
                        MediaSession.supportsMediaKeys,
                  ),
                  2 => const _PluginsTab(key: ValueKey('plugins')),
                  3 => const _McpTab(key: ValueKey('mcp')),
                  4 => const _WebUiTab(key: ValueKey('webui')),
                  _ => const _AboutTab(key: ValueKey('about')),
                },
              ),
            ),
          ),
        ),
      ],
    );
  }
}

/// Responsive two-column layout for Settings tabs:
/// side-by-side (up to 1048 px total, 24 px gap) when wide enough, stacked single column when narrower.
class _TwoColumn extends StatelessWidget {
  const _TwoColumn({required this.left, required this.right});
  final Widget left, right;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (_, box) {
        if (box.maxWidth < 820) {
          return ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [left, const SizedBox(height: 24), right],
            ),
          );
        }
        return ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 1048),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: left),
              const SizedBox(width: 24),
              Expanded(child: right),
            ],
          ),
        );
      },
    );
  }
}

class _GeneralTab extends StatelessWidget {
  const _GeneralTab({super.key, required this.onOpenPlugins});

  final VoidCallback onOpenPlugins;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return _TwoColumn(
      left: Column(
        children: [
          _Section(
            title: l.settingsAppearance,
            child: _Appearance(onOpenPlugins: onOpenPlugins),
          ),
          const SizedBox(height: 24),
          _Section(title: l.settingsLyrics, child: const _LyricsCard()),
          const SizedBox(height: 24),
          _Section(title: l.settingsStorage, child: const _Storage()),
        ],
      ),
      right: Column(
        children: [
          _Section(
            title: l.sourceMusicSource,
            child: const _SourcePickerCard(),
          ),
          const SizedBox(height: 24),
          _Section(title: l.settingsPlayback, child: const _Playback()),
          const SizedBox(height: 24),
          _Section(title: l.settingsEqualizer, child: const _Equalizer()),
        ],
      ),
    );
  }
}

class _Section extends StatelessWidget {
  const _Section({required this.title, required this.child});
  final String title;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return FadeIn(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          tx(title, 20, w: w700, f: F.semi),
          const SizedBox(height: 10),
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(24),
            decoration: squircle(24, color: P.surface),
            child: child,
          ),
        ],
      ),
    );
  }
}

Widget _rule() => Container(height: 1, color: P.line);

Widget _divider([double v = 18]) => Padding(
  padding: EdgeInsets.symmetric(vertical: v),
  child: _rule(),
);

Widget _row(
  double minH,
  String label,
  Widget right, {
  String hint = '',
  VoidCallback? onInfo,
}) => ConstrainedBox(
  constraints: BoxConstraints(minHeight: minH),
  child: Row(
    children: [
      Expanded(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (onInfo == null)
              tx(label, 15, w: w700)
            else
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Flexible(child: tx(label, 15, w: w700)),
                  const SizedBox(width: 6),
                  _InfoDot(onTap: onInfo),
                ],
              ),
            if (hint.isNotEmpty) ...[
              const SizedBox(height: 4),
              tx(hint, 12, w: w500, c: P.faint),
            ],
          ],
        ),
      ),
      const SizedBox(width: 12),
      right,
    ],
  ),
);

/// Small info icon next to a title; opens an explanation dialog.
class _InfoDot extends StatelessWidget {
  const _InfoDot({required this.onTap});
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Tap(
    semanticLabel: context.l10n.settingsReplayGain,
    onTap: onTap,
    builder: (_, h, _) => Ico('info', size: 16, color: h ? P.ink : P.faint),
  );
}

/// Explains the volume normalization modes.
void _showGainInfo(BuildContext context) {
  final l = context.l10n;
  final rows = [
    (GainMode.smart, l.gainModeSmartInfo),
    (GainMode.track, l.gainModeTrackInfo),
    (GainMode.album, l.gainModeAlbumInfo),
    (GainMode.off, l.gainModeOffInfo),
  ];
  showDialogCard(
    context,
    title: l.settingsReplayGain,
    body: (_) => ScrollEdgeFade(
      child: SingleChildScrollView(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            tx(l.settingsReplayGainHint, 14, w: w500, c: P.muted),
            for (final (m, info) in rows) ...[
              const SizedBox(height: 18),
              tx(_gainModeName(l, m), 14, w: w700),
              const SizedBox(height: 4),
              Text(
                info,
                style: ts(14, w: w500, c: P.muted, h: 22 / 14),
              ),
            ],
            const SizedBox(height: 20),
            Text(
              l.gainModeNote,
              style: ts(12, w: w500, c: P.faint, h: 18 / 12),
            ),
          ],
        ),
      ),
    ),
  );
}

class _Appearance extends StatelessWidget {
  const _Appearance({required this.onOpenPlugins});

  final VoidCallback onOpenPlugins;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final swatchNames = swatchNamesOf(l);
    final currentLang = AppLanguage.byCode(app.lang);
    return Column(
      children: [
        AppearancePicker(onOpenPlugins: onOpenPlugins),
        _divider(),
        Row(
          children: [
            tx(l.settingsAccentColor, 15, w: w700),
            const SizedBox(width: 16),
            Expanded(
              child: Align(
                alignment: Alignment.centerRight,
                child: Wrap(
                  alignment: WrapAlignment.end,
                  spacing: 4,
                  runSpacing: 4,
                  children: [
                    for (final (i, col) in app.activeSwatches.indexed)
                      Tap(
                        tip: i < swatchNames.length ? swatchNames[i] : '',
                        onTap: () => app.setSwatch(i),
                        builder: (_, h, _) => AnimatedContainer(
                          duration: const Duration(milliseconds: 150),
                          width: 28,
                          height: 28,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            shape: BoxShape.circle,
                            border: Border.all(
                              width: 2,
                              color:
                                  app.swatch.clamp(
                                        0,
                                        app.activeSwatches.length - 1,
                                      ) ==
                                      i
                                  ? P.ink
                                  : P.ink.withValues(alpha: 0),
                            ),
                          ),
                          child: AnimatedScale(
                            scale: h && app.swatch != i ? 1.12 : 1,
                            duration: const Duration(milliseconds: 260),
                            curve: bouncy,
                            child: Container(
                              width: 20,
                              height: 20,
                              decoration: BoxDecoration(
                                color: col,
                                shape: BoxShape.circle,
                              ),
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ],
        ),
        _divider(),
        _row(
          36,
          l.settingsShowSidebarLogo,
          Toggle(value: app.showSidebarLogo, onChanged: app.setShowSidebarLogo),
        ),
        _divider(),
        _row(
          40,
          l.settingsLanguage,
          Builder(
            builder: (ctx) => Tap(
              onTap: () => menuBelow(
                ctx,
                MenuSpec(
                  groups: [
                    [
                      for (final lang in AppLanguage.values)
                        MenuItem(
                          '',
                          lang.displayName(l),
                          checked: currentLang.code == lang.code,
                          onTap: () => app.setLang(lang.code),
                        ),
                    ],
                  ],
                ),
              ),
              builder: (_, h, _) => AnimatedContainer(
                duration: fast,
                width: 172,
                height: 40,
                padding: const EdgeInsets.symmetric(horizontal: 16),
                decoration: squircle(
                  20,
                  color: P.dark
                      ? (h ? wa(0.12) : wa(0.08))
                      : (h ? ba(0.10) : ba(0.06)),
                ),
                child: Row(
                  children: [
                    Expanded(
                      child: tx(
                        currentLang.displayName(l),
                        13,
                        w: w700,
                        f: F.semi,
                      ),
                    ),
                    Ico('chevron-down', size: 16, color: P.muted),
                  ],
                ),
              ),
            ),
          ),
        ),
        _divider(),
        _row(
          40,
          l.settingsLibraryDefaultPage,
          _Pick(
            label: _libraryDefaultTabName(l, app.libraryDefaultTab),
            items: [
              for (final tab in LibraryDefaultTab.values)
                MenuItem(
                  '',
                  _libraryDefaultTabName(l, tab),
                  checked: app.libraryDefaultTab == tab,
                  onTap: () => app.setLibraryDefaultTab(tab),
                ),
            ],
          ),
        ),
      ],
    );
  }
}

String _libraryDefaultTabName(AppLocalizations l, LibraryDefaultTab tab) =>
    switch (tab) {
      LibraryDefaultTab.songs => l.tabSongs,
      LibraryDefaultTab.albums => l.tabAlbums,
      LibraryDefaultTab.playlists => l.tabPlaylists,
    };

class _LyricsCard extends StatelessWidget {
  const _LyricsCard();

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    return _row(
      28,
      context.l10n.settingsMiniLyric,
      Toggle(
        value: app.miniLyric,
        onChanged: (v) => app.update(() => app.miniLyric = v),
      ),
    );
  }
}

class _Playback extends StatelessWidget {
  const _Playback();

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    return Column(
      children: [
        // Audio quality is decided by each plugin in its own settings, so it's no longer here
        _row(
          28,
          context.l10n.settingsKeepRunning,
          Toggle(
            value: app.keepRunning,
            onChanged: (v) => app.update(() => app.keepRunning = v),
          ),
        ),
        _divider(),
        _row(
          28,
          l.settingsTrackChangeNotification,
          Toggle(
            value: app.trackChangeNotification,
            onChanged: app.setTrackChangeNotification,
          ),
        ),
        if (Platform.isMacOS) ...[
          _divider(),
          _row(
            28,
            context.l10n.settingsDynamicIsland,
            Toggle(value: app.island, onChanged: app.setIsland),
            hint: context.l10n.settingsDynamicIslandHint,
          ),
        ],
        _divider(),
        _row(
          40,
          l.settingsReplayGain,
          onInfo: () => _showGainInfo(context),
          _Pick(
            label: _gainModeName(l, app.gainMode),
            items: [
              for (final m in GainMode.values)
                MenuItem(
                  '',
                  _gainModeName(l, m),
                  checked: app.gainMode == m,
                  onTap: () => app.setGainMode(m),
                ),
            ],
          ),
        ),
      ],
    );
  }
}

String _gainModeName(AppLocalizations l, GainMode m) => switch (m) {
  GainMode.off => l.gainModeOff,
  GainMode.track => l.gainModeTrack,
  GainMode.album => l.gainModeAlbum,
  GainMode.smart => l.gainModeSmart,
};

String _eqPresetName(AppLocalizations l, EqPreset p) => switch (p) {
  EqPreset.flat => l.eqPresetFlat,
  EqPreset.pop => l.eqPresetPop,
  EqPreset.rock => l.eqPresetRock,
  EqPreset.vocal => l.eqPresetVocal,
  EqPreset.bassBoost => l.eqPresetBassBoost,
  EqPreset.trebleBoost => l.eqPresetTrebleBoost,
  EqPreset.classical => l.eqPresetClassical,
  EqPreset.jazz => l.eqPresetJazz,
  EqPreset.electronic => l.eqPresetElectronic,
  EqPreset.custom => l.eqPresetCustom,
};

/// Pill dropdown (styled like the language picker) that opens the [items] menu.
/// Long names (German, Russian) are truncated.
class _Pick extends StatelessWidget {
  const _Pick({required this.label, required this.items});
  final String label;
  final List<MenuItem> items;

  @override
  Widget build(BuildContext context) {
    return Builder(
      builder: (ctx) => Tap(
        onTap: () => menuBelow(ctx, MenuSpec(groups: [items])),
        builder: (_, h, _) => AnimatedContainer(
          duration: fast,
          width: 172,
          height: 40,
          padding: const EdgeInsets.symmetric(horizontal: 16),
          decoration: squircle(
            20,
            color: P.dark
                ? (h ? wa(0.12) : wa(0.08))
                : (h ? ba(0.10) : ba(0.06)),
          ),
          child: Row(
            children: [
              Expanded(
                child: tx(label, 13, w: w700, f: F.semi),
              ),
              Ico('chevron-down', size: 16, color: P.muted),
            ],
          ),
        ),
      ),
    );
  }
}

/// Equalizer: preset and toggle, then 10 vertical sliders (dragging shows the 2px
/// accent edge line, like the volume bar). Faded and locked when off.
class _Equalizer extends StatelessWidget {
  const _Equalizer();

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final eq = app.eq;
    final canReset = eq.enabled && eq.gains.any((g) => g != 0);
    return Column(
      children: [
        Row(
          children: [
            _Pick(
              label: _eqPresetName(l, eq.preset),
              items: [
                for (final p in EqPreset.values)
                  MenuItem(
                    '',
                    _eqPresetName(l, p),
                    checked: eq.preset == p,
                    onTap: () =>
                        app.setEq(eq.copyWith(preset: p, enabled: true)),
                  ),
              ],
            ),
            const Spacer(),
            if (canReset) ...[
              Tap(
                onTap: () => app.setEq(
                  eq.copyWith(
                    preset: EqPreset.flat,
                    custom: eqPresetGains[EqPreset.flat],
                  ),
                ),
                builder: (_, h, _) => AnimatedContainer(
                  duration: fast,
                  height: 32,
                  padding: const EdgeInsets.symmetric(horizontal: 12),
                  alignment: Alignment.center,
                  decoration: squircle(
                    16,
                    color: h ? P.hover : const Color(0x00000000),
                  ),
                  child: tx(l.actionReset, 13, w: w700, c: P.muted),
                ),
              ),
              const SizedBox(width: 12),
            ],
            Toggle(
              value: eq.enabled,
              onChanged: (v) => app.setEq(eq.copyWith(enabled: v)),
            ),
          ],
        ),
        _divider(),
        AnimatedOpacity(
          duration: fast,
          opacity: eq.enabled ? 1 : 0.4,
          child: IgnorePointer(
            ignoring: !eq.enabled,
            child: Row(
              children: [
                for (var i = 0; i < eqBands.length; i++)
                  Expanded(
                    child: _EqBand(
                      freq: eqBands[i],
                      db: eq.gains[i],
                      onChanged: (v) {
                        // A band changed: switch to custom, starting from the current preset
                        final g = [...app.eq.gains];
                        g[i] = v;
                        app.setEq(
                          app.eq.copyWith(preset: EqPreset.custom, custom: g),
                        );
                      },
                    ),
                  ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}

/// One equalizer band: the bar fills up or down from the 0 dB midline. Adjust by
/// dragging, tapping or scrolling; double-tap resets to 0. Steps of 0.5 dB.
class _EqBand extends StatefulWidget {
  const _EqBand({
    required this.freq,
    required this.db,
    required this.onChanged,
  });
  final int freq;
  final double db;
  final ValueChanged<double> onChanged;

  @override
  State<_EqBand> createState() => _EqBandState();
}

class _EqBandState extends State<_EqBand> {
  bool _drag = false;
  static const _h = 160.0, _w = 28.0;

  /// Trackpad travel, in logical pixels, for one 0.5 dB step.
  static const _trackpadStepPx = 20.0;

  /// Unspent trackpad travel; positive means "up" (raise the gain).
  double _trackpad = 0;

  /// The last value sent to [_EqBand.onChanged], until the parent rebuilds
  /// with it, so several steps within one frame add up.
  double? _sent;

  @override
  void didUpdateWidget(_EqBand old) {
    super.didUpdateWidget(old);
    _sent = null;
  }

  void _step(int steps) {
    final v = clampEqDb((_sent ?? widget.db) + steps * 0.5);
    if (v == (_sent ?? widget.db)) return;
    _sent = v;
    widget.onChanged(v);
  }

  /// Adds trackpad travel ([up] > 0 raises the gain) and steps once per
  /// [_trackpadStepPx]. Reversing direction drops the unspent travel.
  void _addTrackpad(double up) {
    if (up == 0) return;
    if (_trackpad != 0 && up.sign != _trackpad.sign) _trackpad = 0;
    _trackpad += up;
    final steps = (_trackpad / _trackpadStepPx).truncate();
    if (steps == 0) return;
    _trackpad -= steps * _trackpadStepPx;
    _step(steps);
  }

  void _onPointerSignal(PointerSignalEvent e) {
    // Horizontal-only scrolling (Shift+wheel, sideways swipe) isn't ours:
    // leave it to the page.
    if (e is! PointerScrollEvent || e.scrollDelta.dy == 0) return;
    GestureBinding.instance.pointerSignalResolver.register(e, (e) {
      final dy = (e as PointerScrollEvent).scrollDelta.dy;
      if (e.kind == PointerDeviceKind.trackpad) {
        _addTrackpad(-dy);
      } else {
        _step(dy < 0 ? 1 : -1);
      }
    });
  }

  void _setFrom(double dy) {
    final v = (1 - dy / _h) * 2 * eqMaxDb - eqMaxDb;
    final snapped = clampEqDb((v * 2).round() / 2);
    if (snapped != widget.db) widget.onChanged(snapped);
  }

  @override
  Widget build(BuildContext context) {
    final db = widget.db;
    final f = widget.freq;
    final label = db == 0
        ? '0'
        : '${db > 0 ? '+' : ''}${db == db.roundToDouble() ? db.toInt() : db}';
    // 0 dB is in the middle; higher values raise the top of the fill
    final mid = _h / 2;
    final edge = mid - db / eqMaxDb * mid;
    final top = db >= 0 ? edge : mid;
    final height = (edge - mid).abs();
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        tx(
          label,
          12,
          w: w700,
          tnum: true,
          align: TextAlign.center,
          c: _drag ? P.ink : P.muted,
        ),
        const SizedBox(height: 8),
        MouseRegion(
          cursor: SystemMouseCursors.click,
          child: Listener(
            onPointerSignal: _onPointerSignal,
            // Two-finger trackpad swipes arrive as pan-zoom gestures on
            // macOS and others; claim them so the page doesn't scroll too.
            child: RawGestureDetector(
              behavior: HitTestBehavior.opaque,
              gestures: {
                _TrackpadPanRecognizer:
                    GestureRecognizerFactoryWithHandlers<
                      _TrackpadPanRecognizer
                    >(_TrackpadPanRecognizer.new, (r) {
                      r.onStart = () => _trackpad = 0;
                      // Content follows the fingers, so a downward pan is
                      // what scrolls the page up: raise the gain.
                      r.onUpdate = _addTrackpad;
                    }),
              },
              child: GestureDetector(
                behavior: HitTestBehavior.opaque,
                // Trackpad pans are handled above, by step, not by position.
                supportedDevices: const {
                  PointerDeviceKind.touch,
                  PointerDeviceKind.mouse,
                  PointerDeviceKind.stylus,
                  PointerDeviceKind.invertedStylus,
                  PointerDeviceKind.unknown,
                },
                onTapUp: (d) => _setFrom(d.localPosition.dy),
                onDoubleTap: () => widget.onChanged(0),
                onVerticalDragStart: (d) {
                  setState(() => _drag = true);
                  _setFrom(d.localPosition.dy);
                },
                onVerticalDragUpdate: (d) => _setFrom(d.localPosition.dy),
                onVerticalDragEnd: (_) => setState(() => _drag = false),
                onVerticalDragCancel: () => setState(() => _drag = false),
                child: Container(
                  width: _w,
                  height: _h,
                  decoration: squircle(12, color: P.dark ? wa(0.06) : ba(0.05)),
                  clipBehavior: Clip.antiAlias,
                  child: Stack(
                    children: [
                      // 0 dB midline
                      Positioned(
                        left: 0,
                        right: 0,
                        top: mid - 0.5,
                        height: 1,
                        child: Container(color: P.line),
                      ),
                      Positioned(
                        left: 0,
                        right: 0,
                        top: top,
                        height: height,
                        child: AnimatedContainer(
                          duration: const Duration(milliseconds: 90),
                          color: P.dark ? wa(0.18) : ba(0.1),
                        ),
                      ),
                      if (_drag)
                        Positioned(
                          left: 6,
                          right: 6,
                          top: edge - 1,
                          height: 2,
                          child: Container(
                            decoration: squircle(1, color: accent),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: 8),
        tx(
          f >= 1000 ? '${f ~/ 1000}k' : '$f',
          12,
          w: w600,
          tnum: true,
          c: P.faint,
        ),
      ],
    );
  }
}

/// Claims two-finger trackpad pans (pan-zoom events) as soon as they start,
/// so an enclosing scroll view doesn't also scroll. Reports the vertical
/// pan movement since the last update.
class _TrackpadPanRecognizer extends OneSequenceGestureRecognizer {
  _TrackpadPanRecognizer()
    : super(supportedDevices: const {PointerDeviceKind.trackpad});

  VoidCallback? onStart;
  ValueChanged<double>? onUpdate;

  @override
  void addAllowedPointerPanZoom(PointerPanZoomStartEvent event) {
    startTrackingPointer(event.pointer, event.transform);
    resolve(GestureDisposition.accepted);
    invokeCallback('onStart', () => onStart?.call());
  }

  @override
  void handleEvent(PointerEvent event) {
    if (event is PointerPanZoomUpdateEvent) {
      final dy = event.localPanDelta.dy;
      invokeCallback('onUpdate', () => onUpdate?.call(dy));
    } else if (event is PointerPanZoomEndEvent) {
      stopTrackingPointer(event.pointer);
    }
  }

  @override
  void didStopTrackingLastPointer(int pointer) {}

  @override
  String get debugDescription => 'trackpad pan';
}

class _AboutTab extends StatelessWidget {
  const _AboutTab({super.key});

  @override
  Widget build(BuildContext context) {
    // Logo and name sit outside the card, centered horizontally as a whole
    return SizedBox(
      width: double.infinity,
      child: FadeIn(
        child: Column(
          children: [
            Image.asset('assets/app_icon.png', width: 96, height: 96),
            const SizedBox(height: 12),
            tx('YesPlayMusicNext', 24, w: w800, f: F.wide),
            const SizedBox(height: 6),
            tx('©2026 ThomasB', 13, w: w500, c: P.faint),
            const SizedBox(height: 40),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 512),
              child: const _About(),
            ),
          ],
        ),
      ),
    );
  }
}

/// Version, update check, anonymous stats, project links and log files, in one card.
class _About extends StatelessWidget {
  const _About();

  // 18 between rows and dividers
  static const _gap = SizedBox(height: 18);

  static Widget _line(String label, Widget right, {String hint = ''}) => Row(
    children: [
      Expanded(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            tx(label, 15, w: w700),
            if (hint.isNotEmpty) ...[
              const SizedBox(height: 4),
              tx(hint, 12, w: w500, c: P.faint),
            ],
          ],
        ),
      ),
      right,
    ],
  );

  @override
  Widget build(BuildContext context) {
    final u = Updater.instance;
    final a = Analytics.instance;
    final l = context.l10n;
    return Container(
      padding: const EdgeInsets.all(24),
      decoration: squircle(24, color: P.surface),
      child: ListenableBuilder(
        listenable: Listenable.merge([u, a]),
        builder: (context, _) => Column(
          children: [
            _line(
              l.aboutVersion(appVersion),
              u.latest != null
                  ? Btn(
                      label: l.aboutDownloadVersion(u.latest!),
                      size: BtnSize.m,
                      kind: BtnKind.primary,
                      onTap: u.openDownload,
                    )
                  : Btn(
                      label: u.checking ? l.aboutChecking : l.aboutCheckUpdate,
                      size: BtnSize.m,
                      kind: BtnKind.secondary,
                      onTap: u.checking ? null : () => u.check(manual: true),
                    ),
              hint: u.statusText(l),
            ),
            _gap,
            _rule(),
            _gap,
            _line(
              l.aboutAutoCheck,
              Toggle(value: u.autoCheck, onChanged: u.setAutoCheck),
            ),
            _gap,
            _rule(),
            _gap,
            _line(
              l.aboutAnalytics,
              Toggle(value: a.enabled, onChanged: a.setEnabled),
            ),
            _gap,
            _rule(),
            _gap,
            _line(
              'GitHub',
              Btn(
                label: l.aboutOpen,
                size: BtnSize.m,
                kind: BtnKind.secondary,
                onTap: () => openExternal(Updater.repoPage),
              ),
              hint: l.aboutSourceAndFeedback,
            ),
            _gap,
            _rule(),
            _gap,
            _line(
              l.aboutLogs,
              Btn(
                label: l.aboutOpenFolder,
                size: BtnSize.m,
                kind: BtnKind.secondary,
                onTap: AppLog.dir == null ? null : AppLog.openFolder,
              ),
              hint: l.aboutLogsHint,
            ),
          ],
        ),
      ),
    );
  }
}

String _mb(int bytes) => formatBytes(bytes, currentLocale);

// Three colors in the cache bar: API, audio, images
const _cacheApi = Color(0xFF2F7DE1);
const _cacheImg = Color(0xFF6E56CF);
const _cacheAudio = Color(0xFFE0892B);

class _Storage extends StatefulWidget {
  const _Storage();

  @override
  State<_Storage> createState() => _StorageState();
}

class _StorageState extends State<_Storage> {
  int? _api, _img, _audio;
  bool _clearing = false;

  @override
  void initState() {
    super.initState();
    _measure();
  }

  Future<void> _measure() async {
    final (a, i, m) = await context.appRead.cacheSizes();
    if (!mounted) return;
    setState(() {
      _api = a;
      _img = i;
      _audio = m;
    });
  }

  Future<void> _clear() async {
    final l = context.l10n;
    final total = (_api ?? 0) + (_img ?? 0) + (_audio ?? 0);
    final ok = await confirmAction(
      context,
      icon: 'close',
      title: l.storageClearTitle(_mb(total)),
      message: l.storageClearMessage,
      action: l.actionClear,
      danger: true,
    );
    if (!ok || !mounted) return;
    setState(() => _clearing = true);
    await context.appRead.clearCache();
    if (!mounted) return;
    showToast(L.storageCleared(_mb(total)));
    setState(() => _clearing = false);
    await _measure();
  }

  @override
  Widget build(BuildContext context) {
    final app = context.appRead;
    final l = context.l10n;
    final totalCap =
        app.cache.maxBytes +
        ImageDiskCache.instance.maxBytes +
        app.audioCache.maxBytes;
    final a = _api ?? 0, i = _img ?? 0, m = _audio ?? 0;
    final total = a + i + m;
    final segs = <(double, Color)>[
      if (a / totalCap > 0.002) (a / totalCap, _cacheApi),
      if (m / totalCap > 0.002) (m / totalCap, _cacheAudio),
      if (i / totalCap > 0.002) (i / totalCap, _cacheImg),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.baseline,
          textBaseline: TextBaseline.alphabetic,
          children: [
            tx(
              _api == null ? '—' : _mb(total),
              32,
              w: w900,
              f: F.wide,
              tnum: true,
            ),
            const SizedBox(width: 10),
            Flexible(
              child: tx(l.storageLimit(_mb(totalCap)), 13, w: w600, c: P.faint),
            ),
          ],
        ),
        const SizedBox(height: 20),
        // A plain progress bar: segments butt end to end, only the two ends of the whole bar are rounded
        clipShape(
          5,
          child: Container(
            height: 10,
            color: P.raised,
            child: LayoutBuilder(
              builder: (context, c) {
                final sum = segs.fold<double>(0, (s, e) => s + e.$1);
                final scale = sum > 1.0 ? 1.0 / sum : 1.0;
                return Row(
                  children: [
                    for (final seg in segs)
                      AnimatedContainer(
                        duration: const Duration(milliseconds: 600),
                        curve: smooth,
                        width: c.maxWidth * (seg.$1 * scale).clamp(0.0, 1.0),
                        color: seg.$2,
                      ),
                  ],
                );
              },
            ),
          ),
        ),
        const SizedBox(height: 15),
        Wrap(
          spacing: 16,
          runSpacing: 8,
          children: [
            _legend(_cacheApi, l.storageApi(_mb(a))),
            _legend(_cacheAudio, l.storageAudio(_mb(m))),
            _legend(_cacheImg, l.storageImage(_mb(i))),
          ],
        ),
        const SizedBox(height: 16),
        Btn(
          label: _clearing ? l.storageClearing : l.storageClearCache,
          size: BtnSize.m,
          kind: BtnKind.secondary,
          enabled: !_clearing && total > 0,
          onTap: _clear,
        ),
      ],
    );
  }

  Widget _legend(Color c, String label) => Row(
    mainAxisSize: MainAxisSize.min,
    children: [
      Container(
        width: 10,
        height: 10,
        decoration: BoxDecoration(color: c, shape: BoxShape.circle),
      ),
      const SizedBox(width: 6),
      tx(label, 12, w: w600, c: P.muted),
    ],
  );
}

// ───────────── Plugin settings page (Sketch final "v31 / 设置 · 插件（卡片）") ─────────────

const _docsUrl =
    'https://github.com/MaHaoxuantb/YesPlayMusic-Next/blob/main/docs/plugins.md';
const _findPluginsUrl =
    'https://github.com/search?q=topic%3Ayesplaymusic-plugin&type=repositories';

void _openPluginsDir() {
  final dir = AppState.pluginsDir();
  Directory(dir).createSync(recursive: true);
  openExternal(dir);
}

/// "Check for updates" in a plugin's menu: reports the result in a toast; a new version shows on the card.
Future<void> _checkPluginUpdate(AppState app, String id, String name) async {
  try {
    final v = await app.checkPluginUpdate(id);
    showToast(
      v == null
          ? L.pluginUpToDate(name)
          : L.pluginUpdateFoundToast(name, versionLabel(v)),
    );
  } on InstallError catch (e) {
    showToast(L.pluginUpdateCheckFailed(e.message));
  }
}

Future<void> _reloadPlugins(AppState app) async {
  await app.loadPlugins();
  showToast(L.pluginsLoadedToast(app.plugins.length + app.appearances.length));
}

Future<void> _uninstall(
  BuildContext context,
  String id,
  String name,
  String dir,
) async {
  final app = context.appRead;
  final l = context.l10n;
  final ok = await confirmAction(
    context,
    icon: 'trash',
    title: l.pluginUninstallTitle(name),
    message: l.pluginUninstallMessage,
    action: l.actionUninstall,
    danger: true,
  );
  if (!ok) return;
  await app.uninstallPlugin(id, dir);
  showToast(L.pluginUninstalled(name));
}

enum _PluginFilter {
  all,
  musicProvider,
  appearance,
  integration,
  active,
  disabled,
  failed,
}

class _PluginsTab extends StatefulWidget {
  const _PluginsTab({super.key});

  @override
  State<_PluginsTab> createState() => _PluginsTabState();
}

class _PluginsTabState extends State<_PluginsTab> {
  _PluginFilter _filter = _PluginFilter.all;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) context.appRead.checkPluginUpdates();
    });
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final entries = <({Widget card, Set<_PluginFilter> tags})>[
      (
        card: const _LocalCard(),
        tags: {
          _PluginFilter.musicProvider,
          if (app.sourceId == 'local') _PluginFilter.active,
        },
      ),
      for (final s in app.plugins)
        (
          card: _RunningCard(plugin: s),
          tags: {
            if (isMusicSource(s)) ...{
              _PluginFilter.musicProvider,
              if (app.sourceId == s.id) _PluginFilter.active,
            } else ...{
              _PluginFilter.integration,
              _PluginFilter.active,
            },
          },
        ),
      for (final a in app.appearances)
        (
          card: _AppearanceCard(appearance: a),
          tags: {
            _PluginFilter.appearance,
            if (app.activeAppearance?.id == a.id) _PluginFilter.active,
          },
        ),
      for (final e in app.disabledPlugins.entries)
        (
          card: _DisabledCard(dir: e.key, manifest: e.value),
          tags: {
            if (e.value.isAppearance) _PluginFilter.appearance,
            _PluginFilter.disabled,
          },
        ),
      for (final e in app.pluginErrors.entries)
        (
          card: _FailedCard(dir: e.key, reason: e.value),
          tags: {_PluginFilter.failed},
        ),
    ];

    int countOf(_PluginFilter f) => f == _PluginFilter.all
        ? entries.length
        : entries.where((e) => e.tags.contains(f)).length;

    final hasIntegration = countOf(_PluginFilter.integration) > 0;
    final hasFailed = countOf(_PluginFilter.failed) > 0;
    final effectiveFilter =
        (_filter == _PluginFilter.integration && !hasIntegration) ||
            (_filter == _PluginFilter.failed && !hasFailed)
        ? _PluginFilter.all
        : _filter;

    final filteredCards = [
      for (final e in entries)
        if (effectiveFilter == _PluginFilter.all ||
            e.tags.contains(effectiveFilter))
          e.card,
    ];
    final cards = <Widget>[
      ...filteredCards,
      if (effectiveFilter == _PluginFilter.all &&
          app.plugins.isEmpty &&
          app.appearances.isEmpty &&
          app.disabledPlugins.isEmpty &&
          app.pluginErrors.isEmpty)
        const _EmptyCard(),
    ];
    final filterChips = <(_PluginFilter, String)>[
      (_PluginFilter.all, l.pluginFilterAll),
      (_PluginFilter.musicProvider, l.pluginFilterMusicProvider),
      (_PluginFilter.appearance, l.pluginFilterAppearance),
      if (hasIntegration)
        (_PluginFilter.integration, l.pluginFilterIntegration),
      (_PluginFilter.active, l.pluginFilterActive),
      (_PluginFilter.disabled, l.pluginFilterDisabled),
      if (hasFailed) (_PluginFilter.failed, l.pluginFilterFailed),
    ];

    return ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: 1048),
      child: FadeIn(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              width: double.infinity,
              child: Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: 12,
                runSpacing: 12,
                children: [
                  tx(l.settingsPlugins, 20, w: w700, f: F.semi),
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      Btn(
                        label: l.actionReload,
                        icon: 'refresh',
                        size: BtnSize.m,
                        onTap: () => _reloadPlugins(app),
                      ),
                      Btn(
                        label: l.pluginFind,
                        icon: 'search',
                        size: BtnSize.m,
                        onTap: () => _showOfficialPluginsDialog(context),
                      ),
                      Btn(
                        label: l.pluginInstallTitle,
                        size: BtnSize.m,
                        kind: BtnKind.primary,
                        onTap: () => showInstallPlugin(context),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            const SizedBox(height: 18),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: [
                for (final (f, label) in filterChips)
                  _FilterTag(
                    label: label,
                    count: countOf(f),
                    selected: effectiveFilter == f,
                    onTap: () => setState(
                      () => _filter = effectiveFilter == f
                          ? _PluginFilter.all
                          : f,
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 20),
            if (cards.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 32),
                child: tx(l.pluginFilterEmpty, 14, w: w500, c: P.muted),
              )
            else
              LayoutBuilder(
                builder: (_, box) {
                  if (box.maxWidth < 700) {
                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (var i = 0; i < cards.length; i++) ...[
                          if (i > 0) const SizedBox(height: 16),
                          IntrinsicHeight(child: cards[i]),
                        ],
                      ],
                    );
                  }
                  return Column(
                    children: [
                      for (var i = 0; i < cards.length; i += 2) ...[
                        if (i > 0) const SizedBox(height: 16),
                        IntrinsicHeight(
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              Expanded(child: cards[i]),
                              const SizedBox(width: 16),
                              Expanded(
                                child: i + 1 < cards.length
                                    ? cards[i + 1]
                                    : const SizedBox.shrink(),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ],
                  );
                },
              ),
            const SizedBox(height: 24),
            Wrap(
              spacing: 16,
              runSpacing: 8,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                tx(l.pluginThirdPartyHint, 13, w: w500, c: P.faint),
                Tap(
                  onTap: () => openExternal(_docsUrl),
                  builder: (_, h, _) =>
                      tx(l.pluginDevDocs, 13, w: w600, c: h ? P.ink : accent),
                ),
                Tap(
                  onTap: _openPluginsDir,
                  builder: (_, h, _) => Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Ico('folder', size: 14, color: h ? P.ink : accent),
                      const SizedBox(width: 5),
                      tx(l.pluginOpenDir, 13, w: w600, c: h ? P.ink : accent),
                    ],
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _FilterTag extends StatelessWidget {
  const _FilterTag({
    required this.label,
    required this.count,
    required this.selected,
    required this.onTap,
  });

  final String label;
  final int count;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tap(
      onTap: onTap,
      builder: (_, h, p) => PressScale(
        pressed: p,
        down: 0.96,
        child: AnimatedContainer(
          duration: fast,
          height: 32,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: squircle(
            16,
            color: selected
                ? accent.withValues(alpha: 0.16)
                : (h ? P.hover : P.surface),
            side: BorderSide(
              color: selected ? accent.withValues(alpha: 0.45) : P.line,
            ),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              tx(
                label,
                13,
                w: selected ? w700 : w500,
                c: selected ? accent : P.ink,
              ),
              const SizedBox(width: 6),
              tx(
                '$count',
                11,
                w: w600,
                c: selected ? accent : P.faint,
                tnum: true,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Popup showing official plugins with one-click install and a button to browse more on GitHub.
void _showOfficialPluginsDialog(BuildContext context) {
  final l = context.l10n;
  showDialogCard(
    context,
    title: l.pluginTabOfficial,
    width: 760,
    flushBottom: true,
    headerAction: (close) => Btn(
      label: l.pluginFindMoreGithub,
      icon: 'globe',
      size: BtnSize.s,
      onTap: () {
        close();
        openExternal(_findPluginsUrl);
      },
    ),
    body: (close) => _OfficialDialogBody(
      onInstall: (link) {
        close();
        showInstallPlugin(context, link: link);
      },
    ),
  );
}

class _OfficialDialogBody extends StatefulWidget {
  const _OfficialDialogBody({required this.onInstall});

  final ValueChanged<String> onInstall;

  @override
  State<_OfficialDialogBody> createState() => _OfficialDialogBodyState();
}

class _OfficialDialogBodyState extends State<_OfficialDialogBody> {
  OfficialPluginType? _filter;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final ids = {
      for (final s in app.plugins) s.id,
      for (final a in app.appearances) a.id,
      for (final m in app.disabledPlugins.values) m.id,
    };
    final musicCount = officialPlugins
        .where((o) => o.type == OfficialPluginType.musicProvider)
        .length;
    final appearanceCount = officialPlugins
        .where((o) => o.type == OfficialPluginType.appearance)
        .length;
    final integrationCount = officialPlugins
        .where((o) => o.type == OfficialPluginType.integration)
        .length;
    final visible = _filter == null
        ? officialPlugins
        : officialPlugins.where((o) => o.type == _filter).toList();
    final cards = <Widget>[
      for (final o in visible)
        _OfficialCard(
          plugin: o,
          installed: ids.contains(o.id),
          onInstall: () => widget.onInstall(o.link),
        ),
    ];
    final bg = P.dark ? P.surface : P.ground;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            _FilterTag(
              label: l.pluginFilterAll,
              count: officialPlugins.length,
              selected: _filter == null,
              onTap: () => setState(() => _filter = null),
            ),
            if (musicCount > 0)
              _FilterTag(
                label: l.pluginFilterMusicProvider,
                count: musicCount,
                selected: _filter == OfficialPluginType.musicProvider,
                onTap: () =>
                    setState(() => _filter = OfficialPluginType.musicProvider),
              ),
            if (appearanceCount > 0)
              _FilterTag(
                label: l.pluginFilterAppearance,
                count: appearanceCount,
                selected: _filter == OfficialPluginType.appearance,
                onTap: () =>
                    setState(() => _filter = OfficialPluginType.appearance),
              ),
            if (integrationCount > 0)
              _FilterTag(
                label: l.pluginFilterIntegration,
                count: integrationCount,
                selected: _filter == OfficialPluginType.integration,
                onTap: () =>
                    setState(() => _filter = OfficialPluginType.integration),
              ),
          ],
        ),
        const SizedBox(height: 16),
        Flexible(
          child: Stack(
            children: [
              SingleChildScrollView(
                padding: const EdgeInsets.only(bottom: 28),
                child: Column(
                  children: [
                    for (var i = 0; i < cards.length; i += 2) ...[
                      if (i > 0) const SizedBox(height: 12),
                      IntrinsicHeight(
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Expanded(child: cards[i]),
                            const SizedBox(width: 12),
                            Expanded(
                              child: i + 1 < cards.length
                                  ? cards[i + 1]
                                  : const SizedBox.shrink(),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              Positioned(
                left: 0,
                right: 0,
                bottom: 0,
                height: 28,
                child: IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      gradient: LinearGradient(
                        begin: Alignment.topCenter,
                        end: Alignment.bottomCenter,
                        colors: [bg.withValues(alpha: 0), bg],
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _OfficialCard extends StatelessWidget {
  const _OfficialCard({
    required this.plugin,
    required this.installed,
    required this.onInstall,
  });
  final OfficialPlugin plugin;
  final bool installed;
  final VoidCallback onInstall;

  @override
  Widget build(BuildContext context) {
    final o = plugin;
    return Container(
      padding: const EdgeInsets.all(20),
      decoration: squircle(
        20,
        color: P.dark ? P.raised.withValues(alpha: 0.45) : P.surface,
        side: BorderSide(color: P.line),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              PluginIcon(id: o.id, name: o.name, bundled: true),
              const Spacer(),
              if (installed)
                SizedBox(
                  height: 32,
                  child: Row(
                    children: [
                      Ico('check', size: 16, color: P.faint),
                      const SizedBox(width: 4),
                      tx(
                        context.l10n.pluginTabInstalled,
                        13,
                        w: w500,
                        c: P.faint,
                      ),
                    ],
                  ),
                )
              else
                Btn(
                  label: context.l10n.actionInstall,
                  size: BtnSize.s,
                  kind: BtnKind.primary,
                  enabled: o.link.isNotEmpty,
                  tip: o.link.isEmpty ? context.l10n.pluginComingSoon : null,
                  onTap: onInstall,
                ),
            ],
          ),
          const SizedBox(height: 16),
          tx(o.name, 16, w: w600),
          const SizedBox(height: 4),
          tx(o.descOf(context.l10n), 13, w: w500, c: P.faint, lines: 2),
        ],
      ),
    );
  }
}

/// Music source selector card shown in Settings → General.
class _SourcePickerCard extends StatelessWidget {
  const _SourcePickerCard();

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    return Wrap(
      spacing: 10,
      runSpacing: 10,
      children: [
        for (final s in musicSources(app))
          _SourcePill(
            id: s.id,
            name: s.name,
            selected: app.sourceId == s.id,
            onTap: () => useSource(app, s.id, s.name),
          ),
      ],
    );
  }
}

class _SourcePill extends StatelessWidget {
  const _SourcePill({
    required this.id,
    required this.name,
    required this.selected,
    required this.onTap,
  });
  final String id, name;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final line = sourceLine(context.app, id);
    return Tap(
      onTap: onTap,
      tip: line.text.isEmpty ? null : line.text,
      builder: (_, h, p) => PressScale(
        pressed: p,
        child: AnimatedContainer(
          duration: fast,
          height: 44,
          padding: const EdgeInsets.only(left: 13, right: 18),
          decoration: squircle(
            22,
            color: selected || h
                ? (P.dark ? wa(0.12) : ba(0.08))
                : (P.dark ? wa(0.06) : ba(0.04)),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              AnimatedContainer(
                duration: fast,
                width: 18,
                height: 18,
                alignment: Alignment.center,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: selected ? P.ink : null,
                  border: selected
                      ? null
                      : Border.all(
                          color: P.dark ? wa(0.3) : ba(0.3),
                          width: 1.5,
                        ),
                ),
                child: selected
                    ? Ico('check', size: 16, color: P.ground)
                    : null,
              ),
              const SizedBox(width: 10),
              SourceIcon(id: id, name: name, size: 24),
              const SizedBox(width: 8),
              tx(name, 14, w: selected ? w600 : w500),
              if (line.color != null) ...[
                const SizedBox(width: 8),
                Ico('warning', size: 16, color: line.color),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

/// A status line at the bottom left of the card.
typedef _Status = ({String icon, String text, Color? color});

/// Plugin card (option A info card): icon, name, badges, author, switch; description and capabilities;
/// status at the bottom, "Settings" and a more menu. Two cards in the same row have the same height.
class _PluginCard extends StatelessWidget {
  const _PluginCard({
    required this.icon,
    required this.name,
    required this.author,
    required this.status,
    this.badges = const [],
    this.dim = false,
    this.description = '',
    this.error,
    this.actions = const [],
    this.onSettings,
    this.menu,
  });
  final Widget icon;
  final String name, author, description;
  final List<Widget> badges;
  final bool dim;
  final String? error;
  final _Status status;
  final List<Widget> actions;
  final VoidCallback? onSettings;
  final MenuSpec Function()? menu;

  @override
  Widget build(BuildContext context) {
    final sc = status.color ?? P.faint;
    return Container(
      decoration: squircle(24, color: P.surface),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(24, 24, 24, 20),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    icon,
                    const SizedBox(width: 16),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Flexible(
                                child: tx(
                                  name,
                                  16,
                                  w: w700,
                                  c: dim ? P.muted : P.ink,
                                ),
                              ),
                              for (final b in badges) ...[
                                const SizedBox(width: 6),
                                b,
                              ],
                            ],
                          ),
                          const SizedBox(height: 4),
                          tx(author, 13, w: w500, c: P.faint),
                        ],
                      ),
                    ),
                  ],
                ),
                if (description.isNotEmpty) ...[
                  const SizedBox(height: 16),
                  CjkText(
                    description,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: ts(13, w: w500, c: P.muted, h: 20 / 13),
                  ),
                ],
                if (error != null) ...[
                  const SizedBox(height: 16),
                  CjkText(
                    error!,
                    maxLines: 3,
                    overflow: TextOverflow.ellipsis,
                    style: ts(13, w: w500, c: errorColor, h: 20 / 13),
                  ),
                ],
              ],
            ),
          ),
          const Spacer(),
          Container(height: 1, color: P.dark ? wa(0.06) : P.line),
          SizedBox(
            height: 56,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 24),
              child: Row(
                children: [
                  Ico(status.icon, size: 16, color: sc),
                  const SizedBox(width: 8),
                  Expanded(
                    child: tx(status.text, 13, w: w500, c: sc),
                  ),
                  for (final a in actions) ...[a, const SizedBox(width: 8)],
                  if (onSettings != null) ...[
                    Btn(
                      label: context.l10n.navSettings,
                      icon: 'gear',
                      size: BtnSize.s,
                      onTap: onSettings,
                    ),
                    const SizedBox(width: 8),
                  ],
                  if (menu != null)
                    Builder(
                      builder: (ctx) => IconBtn(
                        'more',
                        size: BtnSize.s,
                        tip: context.l10n.actionMore,
                        onTap: () => menuBelow(ctx, menu!()),
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// Local music: the built-in music source, can't be disabled.
class _LocalCard extends StatelessWidget {
  const _LocalCard();

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final isCurrent = app.sourceId == 'local';
    final albums = app.libraryAlbums.length;

    return _PluginCard(
      icon: SourceIcon(id: 'local', name: l.sourceLocal, size: 48),
      name: l.sourceLocal,
      badges: [
        UiBadge(l.sourceBuiltIn),
        if (isCurrent) UiBadge(l.sourceInUse, accented: true),
      ],
      author: 'YesPlayMusic',
      description: l.sourceLocalDesc,
      status: (
        icon: 'folder',
        text: app.scanning
            ? scanningLabel(app)
            : app.musicFolders.isEmpty
            ? l.sourceNoFolders
            : l.sourceFolderAlbums(app.musicFolders.length, albums),
        color: null,
      ),
      onSettings: () => _showLocalSettings(context),
      menu: () => MenuSpec(
        groups: [
          [
            MenuItem(
              'plus',
              l.sourceAddFolderEllipsis,
              onTap: () => _addFolder(app),
            ),
            if (app.scanning)
              MenuItem('close', l.sourceCancelScan, onTap: app.cancelScan)
            else
              MenuItem('repeat', l.sourceRescan, onTap: app.rescanLibrary),
          ],
        ],
      ),
    );
  }
}

Future<void> _addFolder(AppState app) async {
  final dir = await getDirectoryPath(confirmButtonText: L.actionAdd);
  if (dir != null) await app.addMusicFolder(dir);
}

/// Local music settings: folders to scan.
void _showLocalSettings(BuildContext context) {
  final l = context.l10n;
  showDialogCard(
    context,
    title: l.sourceLocal,
    width: 520,
    body: (_) => ListenableBuilder(
      listenable: context.appRead,
      builder: (ctx, _) {
        final app = context.appRead;
        final l = ctx.l10n;
        return Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            sectionLabel(l.sourceMusicFolders),
            const SizedBox(height: 8),
            if (app.musicFolders.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 12),
                child: tx(l.sourceNoFoldersAdded, 13, w: w500, c: P.muted),
              ),
            Flexible(
              child: ScrollEdgeFade(
                child: SingleChildScrollView(
                  child: Column(
                    children: [
                      for (final f in app.musicFolders)
                        SizedBox(
                          height: 44,
                          child: Row(
                            children: [
                              Ico('folder', size: 16, color: P.faint),
                              const SizedBox(width: 10),
                              Expanded(
                                child: Tap(
                                  tip: l.sourceOpenInFileManager,
                                  onTap: () => openExternal(f),
                                  builder: (_, h, _) => tx(
                                    f,
                                    13,
                                    w: w500,
                                    c: h ? P.ink : P.muted,
                                  ),
                                ),
                              ),
                              if (!app.scanning &&
                                  app.unreadableFolders.contains(f)) ...[
                                const SizedBox(width: 12),
                                Flexible(
                                  child: tx(
                                    l.sourceFolderUnreadable,
                                    12,
                                    w: w500,
                                    c: warnColor,
                                  ),
                                ),
                              ],
                              const SizedBox(width: 12),
                              IconBtn(
                                'close',
                                size: BtnSize.s,
                                tip: l.sourceStopScanningFolder,
                                onTap: () => app.removeMusicFolder(f),
                              ),
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ),
            const SizedBox(height: 20),
            Row(
              children: [
                Btn(
                  label: l.sourceAddFolder,
                  icon: 'plus',
                  size: BtnSize.s,
                  onTap: () => _addFolder(app),
                ),
                const SizedBox(width: 8),
                Btn(
                  label: app.scanning ? l.sourceScanning : l.sourceRescan,
                  icon: 'refresh',
                  size: BtnSize.s,
                  enabled: !app.scanning,
                  onTap: app.rescanLibrary,
                ),
                if (app.scanning) ...[
                  const SizedBox(width: 8),
                  Btn(
                    label: l.sourceCancelScan,
                    size: BtnSize.s,
                    onTap: app.cancelScan,
                  ),
                ],
              ],
            ),
          ],
        );
      },
    ),
  );
}

/// A running plugin.
class _RunningCard extends StatelessWidget {
  const _RunningCard({required this.plugin});
  final PluginSource plugin;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final s = plugin;
    final mf = s.manifest;
    final name = s.tr(s.info.name);
    final isCurrent = app.sourceId == s.id;
    final account = app.accounts[s.id];
    final update = app.pluginUpdates[s.id];
    final origin = app.pluginUpdateOrigin(s.id);
    final ver = versionLabel(s.info.version);
    final missing = missingServer(mf, s.setting);
    final _Status status = update != null
        ? (
            icon: 'download',
            text: l.pluginUpdateAvailable(versionLabel(update)),
            color: null,
          )
        : missing != null
        ? (
            icon: 'warning',
            text: l.pluginNeedSetting(
              missing.label.isEmpty ? missing.key : s.tr(missing.label),
            ),
            color: warnColor,
          )
        : account != null
        ? (icon: 'user', text: l.pluginSignedInAs(account.name), color: null)
        : s.can(Op.signIn)
        ? (icon: 'user', text: l.stateNotSignedIn, color: null)
        : (
            icon: 'globe',
            text: hostsText(mf, short: true, l10n: l),
            color: null,
          );
    void settings() => showPluginSettings(context, mf, s.dir, running: s);
    Future<void> disable() async {
      await app.setPluginEnabled(s.id, false);
      showToast(L.pluginDisabledToast(name));
    }

    return _PluginCard(
      icon: PluginIcon(id: s.id, name: name, image: pluginIconPath(mf, s.dir)),
      name: name,
      badges: [
        if (ver.isNotEmpty) UiBadge(ver),
        if (isCurrent) UiBadge(l.sourceInUse, accented: true),
        if (update != null) UiBadge(l.pluginHasUpdate, accented: true),
      ],
      author: mf.author.isEmpty ? s.id : mf.author,
      description: s.tr(mf.description),
      status: status,
      actions: [
        if (update != null && origin != null)
          Btn(
            label: l.actionUpdate,
            size: BtnSize.s,
            onTap: () => showInstallPlugin(context, link: origin),
          ),
      ],
      onSettings: settings,
      menu: () => MenuSpec(
        groups: [
          [
            if (s.can(Op.signIn))
              MenuItem(
                'user',
                account == null ? l.pluginSignInAccount : l.actionSignOut,
                onTap: () => account == null
                    ? app.signIn(s)
                    : confirmSignOut(context, s),
              ),
            MenuItem('gear', l.pluginSettingsEllipsis, onTap: settings),
          ],
          [
            MenuItem('pause', l.pluginDisable, onTap: disable),
            MenuItem(
              'download',
              l.pluginCheckUpdate,
              enabled: app.canCheckPluginUpdate(s.id),
              onTap: () => _checkPluginUpdate(app, s.id, name),
            ),
            MenuItem(
              'folder',
              l.sourceShowInFileManager,
              onTap: () => openExternal(s.dir),
            ),
            MenuItem(
              'refresh',
              l.pluginReload,
              onTap: () => _reloadPlugins(app),
            ),
          ],
          [
            MenuItem(
              'trash',
              l.pluginUninstallEllipsis,
              danger: true,
              onTap: () => _uninstall(context, s.id, name, s.dir),
            ),
          ],
        ],
      ),
    );
  }
}

/// An installed data-only Appearance plugin.
class _AppearanceCard extends StatelessWidget {
  const _AppearanceCard({required this.appearance});
  final InstalledAppearance appearance;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final a = appearance;
    final mf = a.manifest;
    final name = pluginTr(a.dir, mf.info.name);
    final isCurrent = app.activeAppearance?.id == a.id;
    final update = app.pluginUpdates[a.id];
    final origin = app.pluginUpdateOrigin(a.id);
    final ver = versionLabel(mf.info.version);
    final broken = isCurrent && app.brokenSurfaces.isNotEmpty;
    final _Status status = broken
        ? (
            icon: 'warning',
            text: l.appearanceSurfaceFallback(app.brokenSurfaces.join(', ')),
            color: warnColor,
          )
        : update != null
        ? (
            icon: 'download',
            text: l.pluginUpdateAvailable(versionLabel(update)),
            color: null,
          )
        : (
            icon: 'check-circle',
            text: l.appearanceNoCodeNoNetwork,
            color: null,
          );

    Future<void> activate() async {
      await app.setAppearance(a.id, confirm: true);
    }

    Future<void> disable() async {
      await app.setPluginEnabled(a.id, false);
      showToast(L.pluginDisabledToast(name));
    }

    void settings() => showAppearanceSettings(context, a);

    return _PluginCard(
      icon: PluginIcon(id: a.id, name: name, image: pluginIconPath(mf, a.dir)),
      name: name,
      badges: [
        if (ver.isNotEmpty) UiBadge(ver),
        UiBadge(l.appearanceKind),
        if (isCurrent) UiBadge(l.appearanceInUse, accented: true),
        if (update != null) UiBadge(l.pluginHasUpdate, accented: true),
      ],
      author: mf.author.isEmpty ? a.id : mf.author,
      description: pluginTr(a.dir, mf.description),
      status: status,
      actions: [
        if (update != null && origin != null)
          Btn(
            label: l.actionUpdate,
            size: BtnSize.s,
            onTap: () => showInstallPlugin(context, link: origin),
          ),
        if (!isCurrent)
          Btn(label: l.appearanceManage, size: BtnSize.s, onTap: activate),
      ],
      onSettings: a.spec.options.isEmpty ? null : settings,
      menu: () => MenuSpec(
        groups: [
          if (a.spec.options.isNotEmpty)
            [MenuItem('gear', l.pluginSettingsEllipsis, onTap: settings)],
          [
            MenuItem('pause', l.pluginDisable, onTap: disable),
            MenuItem(
              'download',
              l.pluginCheckUpdate,
              enabled: app.canCheckPluginUpdate(a.id),
              onTap: () => _checkPluginUpdate(app, a.id, name),
            ),
            MenuItem(
              'refresh',
              l.pluginAutoUpdate,
              checked: app.autoUpdatePlugins.contains(a.id),
              enabled: app.canCheckPluginUpdate(a.id),
              onTap: () => app.setAutoUpdatePlugin(
                a.id,
                !app.autoUpdatePlugins.contains(a.id),
              ),
            ),
            MenuItem(
              'folder',
              l.sourceShowInFileManager,
              onTap: () => openExternal(a.dir),
            ),
            MenuItem(
              'refresh',
              l.pluginReload,
              onTap: () => _reloadPlugins(app),
            ),
          ],
          [
            MenuItem(
              'trash',
              l.pluginUninstallEllipsis,
              danger: true,
              onTap: () => _uninstall(context, a.id, name, a.dir),
            ),
          ],
        ],
      ),
    );
  }
}

/// A plugin the user disabled: not running; can only be enabled, configured or uninstalled.
class _DisabledCard extends StatelessWidget {
  const _DisabledCard({required this.dir, required this.manifest});
  final String dir;
  final PluginManifest manifest;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final mf = manifest;
    final name = pluginTr(dir, mf.info.name);
    final update = app.pluginUpdates[mf.id];
    final origin = app.pluginUpdateOrigin(mf.id);
    final ver = versionLabel(mf.info.version);
    return _PluginCard(
      icon: PluginIcon(
        id: mf.id,
        name: name,
        dim: true,
        image: pluginIconPath(mf, dir),
      ),
      name: name,
      dim: true,
      badges: [
        if (ver.isNotEmpty) UiBadge(ver),
        UiBadge(l.pluginDisabledBadge),
      ],
      author: mf.author.isEmpty ? mf.id : mf.author,
      description: pluginTr(dir, mf.description),
      status: update != null
          ? (
              icon: 'download',
              text: l.pluginUpdateAvailable(versionLabel(update)),
              color: null,
            )
          : (icon: 'pause', text: l.pluginDisabledBadge, color: null),
      actions: [
        if (update != null && origin != null)
          Btn(
            label: l.actionUpdate,
            size: BtnSize.s,
            onTap: () => showInstallPlugin(context, link: origin),
          ),
        Btn(
          label: l.actionEnable,
          size: BtnSize.s,
          onTap: () async {
            await app.setPluginEnabled(mf.id, true);
            showToast(L.pluginEnabledToast(name));
          },
        ),
      ],
      onSettings: () => showPluginSettings(context, mf, dir),
      menu: () => MenuSpec(
        groups: [
          [
            MenuItem(
              'download',
              l.pluginCheckUpdate,
              enabled: app.canCheckPluginUpdate(mf.id),
              onTap: () => _checkPluginUpdate(app, mf.id, name),
            ),
            MenuItem(
              'folder',
              l.sourceShowInFileManager,
              onTap: () => openExternal(dir),
            ),
          ],
          [
            MenuItem(
              'trash',
              l.pluginUninstallEllipsis,
              danger: true,
              onTap: () => _uninstall(context, mf.id, name, dir),
            ),
          ],
        ],
      ),
    );
  }
}

/// A plugin that failed to load: shows the reason.
class _FailedCard extends StatelessWidget {
  const _FailedCard({required this.dir, required this.reason});
  final String dir, reason;

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final name = p.basename(dir);
    return _PluginCard(
      icon: PluginIcon(id: name, name: name, dim: true),
      name: name,
      dim: true,
      badges: [UiBadge(l.pluginNotLoadedBadge)],
      author: dir,
      error: reason,
      status: (
        icon: 'warning',
        text: l.pluginNotLoadedStatus,
        color: errorColor,
      ),
      actions: [
        Btn(
          label: l.actionReload,
          size: BtnSize.s,
          onTap: () => _reloadPlugins(app),
        ),
      ],
      menu: () => MenuSpec(
        groups: [
          [
            MenuItem(
              'folder',
              l.sourceShowInFileManager,
              onTap: () => openExternal(dir),
            ),
          ],
          [
            MenuItem(
              'trash',
              l.pluginDeleteEllipsis,
              danger: true,
              onTap: () => _uninstall(context, '', name, dir),
            ),
          ],
        ],
      ),
    );
  }
}

/// Placeholder next to local music when no plugins are installed.
class _EmptyCard extends StatelessWidget {
  const _EmptyCard();

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    return Container(
      padding: const EdgeInsets.all(24),
      decoration: squircle(
        24,
        side: BorderSide(color: P.dark ? wa(0.08) : ba(0.08)),
      ),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Ico('plugin', size: 24, color: P.faint),
          const SizedBox(height: 12),
          tx(l.pluginEmptyTitle, 15, w: w700),
          const SizedBox(height: 6),
          tx(l.pluginEmptyHint, 13, w: w500, c: P.faint),
          const SizedBox(height: 16),
          Btn(
            label: l.pluginInstallTitle,
            size: BtnSize.s,
            onTap: () => showInstallPlugin(context),
          ),
        ],
      ),
    );
  }
}

// ───────────── MCP server settings page ─────────────

class _McpTab extends StatefulWidget {
  const _McpTab({super.key});

  @override
  State<_McpTab> createState() => _McpTabState();
}

class _McpTabState extends State<_McpTab> {
  final _portCtrl = TextEditingController();
  final _portFocus = FocusNode();
  int? _syncedPort;

  @override
  void dispose() {
    _portCtrl.dispose();
    _portFocus.dispose();
    super.dispose();
  }

  Future<void> _applyPort(AppState app) async {
    final parsed = int.tryParse(_portCtrl.text.trim());
    if (parsed == null || parsed < 1024 || parsed > 65535) {
      showToast(L.mcpPortRangeError);
      _portCtrl.text = '${app.mcpConfig.port}';
      return;
    }
    if (parsed == app.mcpConfig.port) return;
    await app.updateMcpConfig(app.mcpConfig.copyWith(port: parsed));
    showToast(L.mcpPortUpdated(parsed));
  }

  Future<void> _copy(String text, String label) async {
    await Clipboard.setData(ClipboardData(text: text));
    showToast(L.mcpCopiedLabel(label));
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final cfg = app.mcpConfig;
    final srv = app.mcp;
    final counts = srv.toolCounts;

    if (!_portFocus.hasFocus && _syncedPort != cfg.port) {
      _syncedPort = cfg.port;
      _portCtrl.text = '${cfg.port}';
    }

    final statusColor = srv.error != null
        ? const Color(0xFFE5484D)
        : srv.running
        ? const Color(0xFF30A46C)
        : P.faint;
    final statusText = srv.error != null
        ? srv.error!
        : srv.running
        ? l.mcpRunning(cfg.endpointUrl)
        : l.mcpStopped;

    final httpJson = cfg.httpClientConfigJson();
    final stdioJson = cfg.stdioBridgeConfigJson();

    return _TwoColumn(
      left: Column(
        children: [
          _Section(
            title: 'MCP Server',
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _row(
                  36,
                  l.mcpEnableLocal,
                  Toggle(
                    value: cfg.enabled,
                    onChanged: (v) =>
                        app.updateMcpConfig(cfg.copyWith(enabled: v)),
                  ),
                  hint: l.mcpEnableHint,
                ),
                _divider(),
                Row(
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        color: statusColor,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: tx(statusText, 13, w: w600, c: P.muted),
                    ),
                    if (srv.running)
                      tx(
                        l.mcpSessions(srv.sessionCount),
                        12,
                        w: w600,
                        c: P.faint,
                        tnum: true,
                      ),
                  ],
                ),
                _divider(),
                _row(
                  36,
                  l.mcpListenPort,
                  Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Container(
                        width: 96,
                        height: 36,
                        padding: const EdgeInsets.symmetric(horizontal: 12),
                        alignment: Alignment.center,
                        decoration: squircle(
                          18,
                          color: P.dark ? wa(0.08) : ba(0.06),
                        ),
                        child: InputBox(
                          controller: _portCtrl,
                          focusNode: _portFocus,
                          placeholder: '18888',
                          size: 13,
                          weight: w600,
                          onSubmitted: (_) => _applyPort(app),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Btn(
                        label: l.actionApply,
                        size: BtnSize.s,
                        kind: BtnKind.secondary,
                        onTap: () => _applyPort(app),
                      ),
                    ],
                  ),
                  hint: l.mcpPortHint,
                ),
                _divider(),
                _row(
                  36,
                  l.mcpLazyMode,
                  Toggle(
                    value: cfg.lazyLoading,
                    onChanged: (v) =>
                        app.updateMcpConfig(cfg.copyWith(lazyLoading: v)),
                  ),
                  hint: cfg.lazyLoading
                      ? l.mcpLazyHintOn(counts.core, counts.lazy)
                      : l.mcpLazyHintOff(counts.total),
                ),
                _divider(),
                _row(
                  36,
                  l.mcpReadOnly,
                  Toggle(
                    value: cfg.readOnly,
                    onChanged: (v) =>
                        app.updateMcpConfig(cfg.copyWith(readOnly: v)),
                  ),
                  hint: l.mcpReadOnlyHint,
                ),
              ],
            ),
          ),
          const SizedBox(height: 24),
          _Section(
            title: l.mcpAuthSection,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _row(
                  36,
                  l.mcpRequireToken,
                  Toggle(
                    value: cfg.requireAuth,
                    onChanged: (v) =>
                        app.updateMcpConfig(cfg.copyWith(requireAuth: v)),
                  ),
                  hint: l.mcpRequireTokenHint,
                ),
                if (cfg.requireAuth && cfg.token.isNotEmpty) ...[
                  _divider(),
                  Row(
                    children: [
                      Expanded(
                        child: tx(
                          '${cfg.token.substring(0, 8)}••••••••${cfg.token.substring(cfg.token.length - 4)}',
                          13,
                          w: w600,
                          c: P.muted,
                          tnum: true,
                        ),
                      ),
                      Btn(
                        label: l.actionCopy,
                        size: BtnSize.s,
                        kind: BtnKind.secondary,
                        onTap: () => _copy(cfg.token, 'Bearer Token'),
                      ),
                      const SizedBox(width: 8),
                      Btn(
                        label: l.actionReset,
                        size: BtnSize.s,
                        kind: BtnKind.secondary,
                        onTap: () => app.updateMcpConfig(
                          cfg.copyWith(token: McpConfig.generateToken()),
                        ),
                      ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
      right: Column(
        children: [
          _Section(
            title: l.mcpHttpConfigTitle,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                tx(l.mcpHttpConfigDesc, 13, w: w500, c: P.muted, lines: 2),
                const SizedBox(height: 12),
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.all(14),
                  decoration: squircle(12, color: P.dark ? wa(0.05) : ba(0.04)),
                  child: tx(
                    httpJson,
                    12,
                    w: w500,
                    c: P.ink,
                    lines: 12,
                    h: 1.45,
                  ),
                ),
                const SizedBox(height: 14),
                Btn(
                  label: l.mcpCopyHttpConfig,
                  size: BtnSize.m,
                  kind: BtnKind.primary,
                  onTap: () => _copy(httpJson, l.mcpHttpConfigLabel),
                ),
              ],
            ),
          ),
          const SizedBox(height: 24),
          _Section(
            title: l.mcpStdioConfigTitle,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                tx(l.mcpStdioConfigDesc, 13, w: w500, c: P.muted, lines: 2),
                const SizedBox(height: 12),
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.all(14),
                  decoration: squircle(12, color: P.dark ? wa(0.05) : ba(0.04)),
                  child: tx(
                    stdioJson,
                    12,
                    w: w500,
                    c: P.ink,
                    lines: 14,
                    h: 1.45,
                  ),
                ),
                const SizedBox(height: 14),
                Btn(
                  label: l.mcpCopyStdioConfig,
                  size: BtnSize.m,
                  kind: BtnKind.secondary,
                  onTap: () => _copy(stdioJson, l.mcpStdioConfigLabel),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _WebUiTab extends StatefulWidget {
  const _WebUiTab({super.key});

  @override
  State<_WebUiTab> createState() => _WebUiTabState();
}

class _WebUiTabState extends State<_WebUiTab> {
  final _portCtrl = TextEditingController();
  final _portFocus = FocusNode();
  int? _syncedPort;

  @override
  void dispose() {
    _portCtrl.dispose();
    _portFocus.dispose();
    super.dispose();
  }

  Future<void> _applyPort(AppState app) async {
    final parsed = int.tryParse(_portCtrl.text.trim());
    if (parsed == null || parsed < 1024 || parsed > 65535) {
      showToast(L.mcpPortRangeError);
      _portCtrl.text = '${app.webUiConfig.port}';
      return;
    }
    if (parsed == app.webUiConfig.port) return;
    await app.updateWebUiConfig(app.webUiConfig.copyWith(port: parsed));
    showToast(L.mcpPortUpdated(parsed));
  }

  Future<void> _copy(String text, String label) async {
    await Clipboard.setData(ClipboardData(text: text));
    showToast(L.mcpCopiedLabel(label));
  }

  @override
  Widget build(BuildContext context) {
    final app = context.app;
    final l = context.l10n;
    final cfg = app.webUiConfig;
    final srv = app.webUi;

    if (!_portFocus.hasFocus && _syncedPort != cfg.port) {
      _syncedPort = cfg.port;
      _portCtrl.text = '${cfg.port}';
    }

    final statusColor = srv.error != null
        ? const Color(0xFFE5484D)
        : srv.running
        ? const Color(0xFF30A46C)
        : P.faint;
    final statusText = srv.error != null
        ? srv.error!
        : srv.running
        ? l.webUiRunning(cfg.localUrl)
        : l.webUiStopped;

    final lanIps = srv.lanAddresses;
    final primaryLanUrl = lanIps.isNotEmpty ? cfg.lanUrl(lanIps.first) : '';

    return _TwoColumn(
      left: Column(
        children: [
          _Section(
            title: l.settingsWebUi,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                _row(
                  36,
                  l.webUiEnable,
                  Toggle(
                    value: cfg.enabled,
                    onChanged: (v) =>
                        app.updateWebUiConfig(cfg.copyWith(enabled: v)),
                  ),
                  hint: l.webUiEnableHint,
                ),
                _divider(),
                Row(
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        color: statusColor,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: tx(statusText, 13, w: w600, c: P.muted),
                    ),
                    if (srv.running)
                      tx(
                        l.webUiClients(srv.clientCount),
                        12,
                        w: w600,
                        c: P.faint,
                        tnum: true,
                      ),
                  ],
                ),
                if (srv.running && !srv.hasWebBundle) ...[
                  const SizedBox(height: 10),
                  tx(
                    l.webUiBundleMissing,
                    12,
                    w: w500,
                    c: const Color(0xFFE5484D),
                    lines: 3,
                  ),
                ],
                if (srv.running) ...[
                  const SizedBox(height: 12),
                  Wrap(
                    spacing: 10,
                    runSpacing: 8,
                    children: [
                      Btn(
                        label: l.webUiOpenBrowser,
                        size: BtnSize.s,
                        kind: BtnKind.primary,
                        onTap: () => openExternal(cfg.localUrl),
                      ),
                      Btn(
                        label: l.webUiCopyUrl,
                        size: BtnSize.s,
                        kind: BtnKind.secondary,
                        onTap: () => _copy(cfg.localUrl, l.settingsWebUi),
                      ),
                    ],
                  ),
                ],
                _divider(),
                _row(
                  36,
                  l.webUiListenPort,
                  Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Container(
                        width: 96,
                        height: 36,
                        padding: const EdgeInsets.symmetric(horizontal: 12),
                        alignment: Alignment.center,
                        decoration: squircle(
                          18,
                          color: P.dark ? wa(0.08) : ba(0.06),
                        ),
                        child: InputBox(
                          controller: _portCtrl,
                          focusNode: _portFocus,
                          placeholder: '${WebUiConfig.defaultPort}',
                          size: 13,
                          weight: w600,
                          onSubmitted: (_) => _applyPort(app),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Btn(
                        label: l.actionApply,
                        size: BtnSize.s,
                        kind: BtnKind.secondary,
                        onTap: () => _applyPort(app),
                      ),
                    ],
                  ),
                  hint: l.webUiPortHint,
                ),
                _divider(),
                _row(
                  36,
                  l.webUiAllowLan,
                  Toggle(
                    value: cfg.allowLan,
                    onChanged: (v) =>
                        app.updateWebUiConfig(cfg.copyWith(allowLan: v)),
                  ),
                  hint: l.webUiAllowLanHint,
                ),
                if (cfg.allowLan) ...[
                  _divider(),
                  _row(
                    36,
                    l.webUiToken,
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Btn(
                          label: l.webUiRegenerate,
                          size: BtnSize.s,
                          kind: BtnKind.secondary,
                          onTap: () => app.updateWebUiConfig(
                            cfg.copyWith(token: WebUiConfig.generateToken()),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Btn(
                          label: l.actionCopy,
                          size: BtnSize.s,
                          kind: BtnKind.secondary,
                          onTap: () => _copy(cfg.token, l.webUiToken),
                        ),
                      ],
                    ),
                    hint: cfg.token.isEmpty
                        ? l.webUiTokenHint
                        : '${l.webUiTokenHint} · ${cfg.token}',
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
      right: Column(
        children: [
          _Section(
            title: l.webUiLanAccess,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (!cfg.allowLan || !srv.running || primaryLanUrl.isEmpty)
                  tx(l.webUiLanDisabledHint, 13, w: w500, c: P.muted, lines: 4)
                else ...[
                  Center(
                    child: Container(
                      padding: const EdgeInsets.all(14),
                      decoration: squircle(16, color: white),
                      child: QrImageView(
                        data: primaryLanUrl,
                        version: QrVersions.auto,
                        size: 180,
                        backgroundColor: white,
                      ),
                    ),
                  ),
                  const SizedBox(height: 14),
                  for (final ip in lanIps) ...[
                    Container(
                      width: double.infinity,
                      margin: const EdgeInsets.only(bottom: 8),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 10,
                      ),
                      decoration: squircle(
                        12,
                        color: P.dark ? wa(0.05) : ba(0.04),
                      ),
                      child: Row(
                        children: [
                          Expanded(
                            child: tx(
                              cfg.lanUrl(ip),
                              12,
                              w: w500,
                              c: P.ink,
                              lines: 2,
                            ),
                          ),
                          const SizedBox(width: 8),
                          Btn(
                            label: l.actionCopy,
                            size: BtnSize.s,
                            kind: BtnKind.secondary,
                            onTap: () => _copy(cfg.lanUrl(ip), ip),
                          ),
                        ],
                      ),
                    ),
                  ],
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}
