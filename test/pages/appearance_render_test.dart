import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:path/path.dart' as p;
import 'package:yesplaymusic/appearance/render.dart';
import 'package:yesplaymusic/data.dart';
import 'package:yesplaymusic/l10n/l10n.dart';
import 'package:yesplaymusic/pages/now_playing.dart';
import 'package:yesplaymusic/pages/settings.dart';
import 'package:yesplaymusic/shell.dart';
import 'package:yesplaymusic/state.dart';
import 'package:yesplaymusic/theme.dart';

Widget _harness(
  AppState app,
  Widget child, {
  Locale locale = const Locale('de'),
}) {
  return WidgetsApp(
    color: const Color(0xFF0B0B0D),
    locale: locale,
    supportedLocales: AppLocalizations.supportedLocales,
    localizationsDelegates: const [
      AppLocalizations.delegate,
      GlobalWidgetsLocalizations.delegate,
    ],
    builder: (context, _) {
      syncGlobalL10n(context);
      return AppScope(state: app, child: child);
    },
  );
}

void main() {
  tearDown(() {
    onGlobalLocaleChanged = null;
    final dir = Directory(AppState.pluginsDir());
    if (dir.existsSync()) dir.deleteSync(recursive: true);
    final prefs = File(p.join(AppState.supportDir(), 'prefs.json'));
    if (prefs.existsSync()) prefs.deleteSync();
    setActiveLook(ActiveLook.builtIn());
  });

  testWidgets(
    'renders templated playerBar, respects window.width condition, falls back on missing surface, and handles long German text without overflow',
    (tester) async {
      final skinDir = Directory(p.join(AppState.pluginsDir(), 'alice.tpl'))
        ..createSync(recursive: true);
      File(p.join(skinDir.path, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': 'alice.tpl',
          'kind': 'appearance',
          'name': 'Templated',
          'version': '1.0.0',
        }),
      );
      File(p.join(skinDir.path, 'player_bar.json')).writeAsStringSync(
        jsonEncode({
          'type': 'row',
          'height': 64,
          'background': '@surface',
          'padding': [0, 12],
          'gap': 8,
          'children': [
            {
              'type': 'text',
              'text': 'Wiedergabesteuerung mit besonders langem deutschen Beschriftungstext',
              'flex': 1,
            },
            {'type': 'control.playPause', 'size': 32},
            {
              'type': 'text',
              'text': 'WIDE_ONLY_MARKER',
              'visible': 'window.width > 1100',
            },
          ],
        }),
      );
      File(p.join(skinDir.path, 'appearance.json')).writeAsStringSync(
        jsonEncode({
          'surfaces': {'playerBar': 'player_bar.json'},
        }),
      );

      final app = AppState();
      await app.loadPlugins();
      await app.setAppearance('alice.tpl', confirm: false, loadFonts: false);

      // Wide viewport -> WIDE_ONLY_MARKER visible
      tester.view.physicalSize = const Size(1280, 800);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.reset);

      await tester.pumpWidget(
        _harness(
          app,
          const Column(
            children: [
              SkinSurface(
                surface: 'playerBar',
                fallback: Text('BUILTIN_PLAYER_BAR'),
              ),
              SkinSurface(
                surface: 'rail',
                fallback: Text('BUILTIN_RAIL_FALLBACK'),
              ),
            ],
          ),
        ),
      );
      expect(find.text('WIDE_ONLY_MARKER'), findsOneWidget);
      expect(find.text('BUILTIN_PLAYER_BAR'), findsNothing);
      // Missing surface falls back cleanly to built-in
      expect(find.text('BUILTIN_RAIL_FALLBACK'), findsOneWidget);
      expect(tester.takeException(), isNull);

      // Narrow viewport -> condition hides WIDE_ONLY_MARKER and long German text ellipsizes without overflow
      tester.view.physicalSize = const Size(640, 800);
      await tester.pumpWidget(
        _harness(
          app,
          const SkinSurface(
            surface: 'playerBar',
            fallback: Text('BUILTIN_PLAYER_BAR'),
          ),
        ),
      );
      expect(find.text('WIDE_ONLY_MARKER'), findsNothing);
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
      app.dispose();
    },
  );

  testWidgets(
    'KeepAppearanceBanner renders Keep and Revert buttons and reverts on tap',
    (tester) async {
      final skinDir = Directory(p.join(AppState.pluginsDir(), 'alice.keep'))
        ..createSync(recursive: true);
      File(p.join(skinDir.path, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': 'alice.keep',
          'kind': 'appearance',
          'name': 'KeepTest',
        }),
      );
      File(p.join(skinDir.path, 'appearance.json')).writeAsStringSync('{}');

      final app = AppState();
      await app.loadPlugins();
      await app.setAppearance(
        'alice.keep',
        confirm: true,
        timeout: const Duration(seconds: 15),
        loadFonts: false,
      );

      await tester.pumpWidget(
        _harness(app, const KeepAppearanceBanner(), locale: const Locale('en')),
      );
      expect(find.text('Keep this appearance?'), findsOneWidget);
      expect(find.text('Revert'), findsOneWidget);
      expect(find.text('Keep'), findsOneWidget);

      await tester.tap(find.text('Keep'));
      await tester.pump();
      expect(app.confirmingAppearance, isFalse);
      expect(app.activeAppearance?.id, 'alice.keep');
      await tester.pumpWidget(const SizedBox());
      app.dispose();
    },
  );

  testWidgets(
    'falls back to built-in when a template slot throws during render',
    (tester) async {
      final skinDir = Directory(p.join(AppState.pluginsDir(), 'alice.err'))
        ..createSync(recursive: true);
      File(p.join(skinDir.path, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': 'alice.err',
          'kind': 'appearance',
          'name': 'ErrSkin',
        }),
      );
      File(p.join(skinDir.path, 'pb.json'))
          .writeAsStringSync(jsonEncode({'type': 'slot.page'}));
      File(p.join(skinDir.path, 'appearance.json')).writeAsStringSync(
        jsonEncode({
          'surfaces': {'playerBar': 'pb.json'},
        }),
      );

      final app = AppState();
      await app.loadPlugins();
      await app.setAppearance('alice.err', confirm: false, loadFonts: false);

      await tester.pumpWidget(
        _harness(
          app,
          SkinSurface(
            surface: 'playerBar',
            slots: {
              'slot.page': (_) =>
                  throw StateError('simulated slot build crash'),
            },
            fallback: const Text('SAFE_FALLBACK_RENDERED'),
          ),
          locale: const Locale('en'),
        ),
      );
      await tester.pump();
      expect(find.text('SAFE_FALLBACK_RENDERED'), findsOneWidget);
      expect(app.brokenSurfaces, contains('playerBar'));
      await tester.pumpWidget(const SizedBox());
      app.dispose();
    },
  );

  testWidgets(
    'renders full Shell, docked classic playerBar, and split nowPlaying without ParentData or layout errors',
    (tester) async {
      final skinDir = Directory(p.join(AppState.pluginsDir(), 'alice.classic'))
        ..createSync(recursive: true);
      File(p.join(skinDir.path, 'plugin.json')).writeAsStringSync(
        jsonEncode({
          'id': 'alice.classic',
          'kind': 'appearance',
          'name': 'Classic',
        }),
      );
      File(p.join(skinDir.path, 'appearance.json')).writeAsStringSync(
        jsonEncode({
          'variants': [
            {
              'id': 'light',
              'name': 'Classic Light',
              'base': 'light',
              'tokens': {
                'colors': {'ground': '#FAFAFB', 'floating': '#EAFFFFFF'},
              },
            },
          ],
          'components': {
            'rail': {'width': 76, 'style': 'compact', 'divider': true},
            'playerBar': {'style': 'docked', 'height': 64, 'progress': 'edge'},
            'nowPlaying': {'layout': 'split', 'background': 'solid'},
          },
          'surfaces': {
            'playerBar': {
              'type': 'box',
              'visible': 'player.hasQueue',
              'height': 64,
              'background': '@floating',
              'blur': 24,
              'border': {
                'top': {'color': '@line', 'width': 1},
              },
              'child': {
                'type': 'stack',
                'align': 'topCenter',
                'children': [
                  {
                    'type': 'column',
                    'height': 63,
                    'crossAlign': 'stretch',
                    'children': [
                      {
                        'type': 'row',
                        'flex': 1,
                        'padding': [4, 24, 0, 24],
                        'crossAlign': 'center',
                        'gap': 16,
                        'children': [
                          {
                            'type': 'row',
                            'flex': 1,
                            'gap': 12,
                            'crossAlign': 'center',
                            'children': [
                              {
                                'type': 'box',
                                'onTap': 'nowPlaying.open',
                                'child': {
                                  'type': 'track.cover',
                                  'size': 44,
                                  'radius': 6,
                                },
                              },
                              {
                                'type': 'box',
                                'flex': 1,
                                'onTap': 'nowPlaying.open',
                                'child': {
                                  'type': 'column',
                                  'gap': 2,
                                  'crossAlign': 'start',
                                  'children': [
                                    {'type': 'track.title', 'fontSize': 14},
                                    {'type': 'track.artists', 'fontSize': 12},
                                  ],
                                },
                              },
                              {'type': 'control.like', 'size': 30},
                            ],
                          },
                          {
                            'type': 'row',
                            'gap': 12,
                            'align': 'center',
                            'children': [
                              {'type': 'control.prev', 'size': 32},
                              {'type': 'control.playPause', 'size': 40},
                              {'type': 'control.next', 'size': 32},
                            ],
                          },
                          {
                            'type': 'row',
                            'flex': 1,
                            'gap': 6,
                            'align': 'end',
                            'children': [
                              {'type': 'control.queue', 'size': 30},
                              {'type': 'control.repeat', 'size': 30},
                              {'type': 'control.shuffle', 'size': 30},
                              {
                                'type': 'control.volume',
                                'width': 112,
                                'visible': 'window.width >= 820',
                              },
                              {
                                'type': 'box',
                                'width': 30,
                                'height': 30,
                                'onTap': 'nowPlaying.open',
                                'child': {
                                  'type': 'align',
                                  'align': 'center',
                                  'child': {
                                    'type': 'icon',
                                    'name': 'chevron-up',
                                    'size': 18,
                                  },
                                },
                              },
                            ],
                          },
                        ],
                      },
                    ],
                  },
                  {
                    'type': 'control.scrubber',
                    'style': 'edge',
                    'color': '@accent',
                  },
                ],
              },
            },
            'nowPlaying': {
              'type': 'box',
              'background': '@ground',
              'child': {
                'type': 'column',
                'crossAlign': 'stretch',
                'children': [
                  {
                    'type': 'row',
                    'height': 52,
                    'padding': [0, 20],
                    'children': [
                      {
                        'type': 'box',
                        'flex': 1,
                        'height': 52,
                        'child': {'type': 'window.dragArea'},
                      },
                      {
                        'type': 'box',
                        'width': 36,
                        'height': 36,
                        'onTap': 'nowPlaying.close',
                        'child': {
                          'type': 'align',
                          'align': 'center',
                          'child': {
                            'type': 'icon',
                            'name': 'chevron-down',
                            'size': 22,
                          },
                        },
                      },
                    ],
                  },
                  {
                    'type': 'row',
                    'flex': 1,
                    'padding': [0, 48, 28, 48],
                    'align': 'center',
                    'crossAlign': 'stretch',
                    'gap': 48,
                    'children': [
                      {
                        'type': 'align',
                        'width': 360,
                        'align': 'center',
                        'child': {
                          'type': 'column',
                          'width': 360,
                          'crossAlign': 'stretch',
                          'children': [
                            {
                              'type': 'align',
                              'align': 'center',
                              'child': {'type': 'track.cover', 'size': 360},
                            },
                            {'type': 'spacer', 'height': 22},
                            {
                              'type': 'row',
                              'gap': 8,
                              'children': [
                                {
                                  'type': 'column',
                                  'flex': 1,
                                  'children': [
                                    {'type': 'track.title', 'fontSize': 19},
                                    {'type': 'track.artists', 'fontSize': 13},
                                  ],
                                },
                                {'type': 'control.volume', 'width': 92},
                                {'type': 'control.like', 'size': 30},
                                {'type': 'control.queue', 'size': 30},
                              ],
                            },
                            {'type': 'spacer', 'height': 14},
                            {
                              'type': 'row',
                              'gap': 10,
                              'children': [
                                {'type': 'time.elapsed'},
                                {
                                  'type': 'box',
                                  'flex': 1,
                                  'child': {'type': 'control.scrubber'},
                                },
                                {'type': 'time.total'},
                              ],
                            },
                          ],
                        },
                      },
                      {
                        'type': 'column',
                        'flex': 1,
                        'visible': 'window.width >= 860',
                        'crossAlign': 'stretch',
                        'children': [
                          {
                            'type': 'box',
                            'flex': 1,
                            'child': {'type': 'slot.lyrics'},
                          },
                        ],
                      },
                    ],
                  },
                ],
              },
            },
          },
        }),
      );

      final app = AppState();
      await tester.runAsync(() => app.loadPlugins());
      await tester.runAsync(
        () => app.setAppearance(
          'alice.classic',
          confirm: false,
          loadFonts: false,
        ),
      );
      app.queue = const [
        Track(title: 'Eden', artist: 'Sabrina', cover: '', seconds: 200),
      ];

      tester.view.physicalSize = const Size(1280, 800);
      tester.view.devicePixelRatio = 1.0;

      await tester.pumpWidget(
        _harness(app, const Shell(), locale: const Locale('en')),
      );
      await tester.pump(const Duration(milliseconds: 50));
      expect(tester.takeException(), isNull);
      expect(app.brokenSurfaces, isEmpty);

      await tester.pumpWidget(
        _harness(app, const NowPlayingPage(), locale: const Locale('en')),
      );
      await tester.pump(const Duration(milliseconds: 50));
      expect(tester.takeException(), isNull);
      expect(app.brokenSurfaces, isEmpty);

      await tester.pumpWidget(const SizedBox());
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
      app.dispose();
    },
  );

  testWidgets(
    'SettingsPage renders all tabs without overflow across 1360px, 1200px, and 900px windows',
    (tester) async {
      final app = AppState();
      tester.view.devicePixelRatio = 1.0;

      for (final size in const [
        Size(1360, 800),
        Size(1200, 760),
        Size(900, 700),
      ]) {
        tester.view.physicalSize = size;
        for (final tab in const [
          'General',
          'Shortcuts',
          'Plugins',
          'MCP',
          'About',
        ]) {
          await tester.pumpWidget(
            _harness(app, const SettingsPage(), locale: const Locale('en')),
          );
          await tester.pump(const Duration(milliseconds: 50));
          if (tab != 'General') {
            await tester.tap(find.text(tab).first);
            await tester.pump(const Duration(milliseconds: 250));
          }
          expect(
            tester.takeException(),
            isNull,
            reason: 'Overflow or error on Settings > $tab at $size',
          );
        }
      }

      await tester.pumpWidget(const SizedBox());
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
      app.dispose();
    },
  );
}
