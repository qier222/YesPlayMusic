import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'l10n/l10n.dart';
import 'shortcut_config.dart';
import 'state.dart';

export 'shortcut_config.dart';

/// In-app shortcuts and macOS menu bar integration.
/// Customizable high-frequency actions read dynamically from [AppState.shortcuts];
/// remaining built-in in-app shortcuts stay active as fallbacks.
/// While typing, only safe [whileTyping] shortcuts (search with modifier, Esc, close window) work.

final bool _mac = Platform.isMacOS;

/// Window controls (drag, zoom, close): the channel the runners implement
/// and the Windows caption buttons (shell.dart) already use.
const _window = MethodChannel('yesplaymusic/window');

enum ShortcutGroup { playback, ui }

class AppShortcut {
  const AppShortcut({
    required this.id,
    required this.group,
    required this.label,
    required this.keys,
    required this.activators,
    required this.run,
    this.whileTyping = false,
    this.inMenu = true,
    this.repeatable = false,
  });

  final String id;
  final ShortcutGroup group;
  final String Function(AppLocalizations l) label;
  final List<String?> keys;
  final List<SingleActivator> activators;

  /// Returning false means it wasn't handled this time (e.g. Esc with Now Playing closed), so the key keeps propagating.
  final bool Function(AppState app) run;
  final bool whileTyping;
  final bool inMenu;
  final bool repeatable;
}

/// Primary modifier: ⌘ on mac, Ctrl on Windows/Linux.
SingleActivator _cmd(LogicalKeyboardKey k, {bool alt = false}) =>
    SingleActivator(k, meta: _mac, control: !_mac, alt: alt);

bool _do(void Function() f) {
  f();
  return true;
}

/// Built-in non-customizable shortcuts that remain active alongside
/// user-customizable [ShortcutAction] bindings.
final List<AppShortcut> builtInShortcuts = [
  // ───── Playback ─────
  AppShortcut(
    id: 'seekForward',
    group: ShortcutGroup.playback,
    label: (l) => l.shortcutSeekForward,
    keys: const ['⇧', '→'],
    activators: const [
      SingleActivator(LogicalKeyboardKey.arrowRight, shift: true),
    ],
    run: (a) => _do(() => a.seekBy(5)),
    inMenu: false,
    repeatable: true,
  ),
  AppShortcut(
    id: 'seekBackward',
    group: ShortcutGroup.playback,
    label: (l) => l.shortcutSeekBackward,
    keys: const ['⇧', '←'],
    activators: const [
      SingleActivator(LogicalKeyboardKey.arrowLeft, shift: true),
    ],
    run: (a) => _do(() => a.seekBy(-5)),
    inMenu: false,
    repeatable: true,
  ),
  AppShortcut(
    id: 'shuffle',
    group: ShortcutGroup.playback,
    label: (l) => l.actionShuffle,
    keys: const ['⌘', 'S'],
    activators: [_cmd(LogicalKeyboardKey.keyS)],
    run: (a) => _do(a.toggleShuffle),
  ),
  AppShortcut(
    id: 'repeat',
    group: ShortcutGroup.playback,
    label: (l) => l.shortcutRepeat,
    keys: const ['⌘', 'R'],
    activators: [_cmd(LogicalKeyboardKey.keyR)],
    run: (a) => _do(a.toggleRepeat),
  ),
  // ───── Interface ─────
  AppShortcut(
    id: 'nowPlaying',
    group: ShortcutGroup.ui,
    label: (l) => l.miniOpenNowPlaying,
    keys: const ['⌘', 'P'],
    activators: [_cmd(LogicalKeyboardKey.keyP)],
    run: (a) => _do(() => a.npOpen ? a.closeNowPlaying() : a.openNowPlaying()),
  ),
  AppShortcut(
    id: 'dismiss',
    group: ShortcutGroup.ui,
    label: (l) => l.shortcutDismissOverlay,
    keys: const ['Esc'],
    activators: const [SingleActivator(LogicalKeyboardKey.escape)],
    // Only handles Now Playing; dialogs take Esc themselves (passed on to them when unhandled)
    run: (a) {
      if (!a.npOpen) return false;
      a.closeNowPlaying();
      return true;
    },
    whileTyping: true,
    inMenu: false,
  ),
  AppShortcut(
    id: 'back',
    group: ShortcutGroup.ui,
    label: (l) => l.shortcutBack,
    keys: const ['⌘', '['],
    activators: [_cmd(LogicalKeyboardKey.bracketLeft)],
    run: (a) => _do(a.back),
  ),
  AppShortcut(
    id: 'forward',
    group: ShortcutGroup.ui,
    label: (l) => l.shortcutForward,
    keys: const ['⌘', ']'],
    activators: [_cmd(LogicalKeyboardKey.bracketRight)],
    run: (a) => _do(a.forward),
  ),
  AppShortcut(
    id: 'settings',
    group: ShortcutGroup.ui,
    label: (l) => l.navSettings,
    keys: const ['⌘', ','],
    activators: [_cmd(LogicalKeyboardKey.comma)],
    run: (a) => _do(() {
      a.closeNowPlaying();
      a.go('/settings');
    }),
  ),
  AppShortcut(
    id: 'closeWindow',
    group: ShortcutGroup.ui,
    label: (l) => l.actionClose,
    keys: const ['⌘', 'W'],
    activators: [_cmd(LogicalKeyboardKey.keyW)],
    // The same close() as the red button, which hides the window when
    // keep-running is on (MainFlutterWindow). Works while typing, as ⌘W
    // does in every macOS app.
    run: (a) =>
        _do(() => _window.invokeMethod('close').catchError((_) => null)),
    whileTyping: true,
  ),
  AppShortcut(
    id: 'switchTab',
    group: ShortcutGroup.ui,
    label: (l) => l.shortcutSwitchTab,
    keys: const ['⌘', '1', null, '4'],
    activators: [
      _cmd(LogicalKeyboardKey.digit1),
      _cmd(LogicalKeyboardKey.digit2),
      _cmd(LogicalKeyboardKey.digit3),
      _cmd(LogicalKeyboardKey.digit4),
    ],
    // Which page to go to is computed from the key in [_onKey]
    run: (_) => true,
    inMenu: false,
  ),
];

const _digits = [
  LogicalKeyboardKey.digit1,
  LogicalKeyboardKey.digit2,
  LogicalKeyboardKey.digit3,
  LogicalKeyboardKey.digit4,
];

/// Focus is in a text field (the user is typing).
bool get _typing {
  final c = FocusManager.instance.primaryFocus?.context;
  if (c == null) return false;
  return c.widget is EditableText ||
      c.findAncestorWidgetOfExactType<EditableText>() != null;
}

/// Installs a global handler on [HardwareKeyboard]: it gets keys before focus handling in pages,
/// so space in the shelf or Coverflow isn't handled twice.
class ShortcutHandler {
  ShortcutHandler(this.app);
  final AppState app;

  void attach() => HardwareKeyboard.instance.addHandler(_onKey);
  void detach() => HardwareKeyboard.instance.removeHandler(_onKey);

  bool _onKey(KeyEvent e) {
    if (e is KeyUpEvent) return false;
    // Never fire app shortcuts while the user is editing a binding in the popover.
    if (app.editingShortcut) return false;
    final typing = _typing;

    // 1. User-customizable in-app bindings take priority.
    for (final action in ShortcutAction.values) {
      final binding = app.shortcuts.appBindings[action];
      if (binding == null) continue;
      if (typing && !(action.whileTyping && binding.hasCommandModifier)) {
        continue;
      }
      final activator = binding.toActivator();
      if (activator == null ||
          !activator.accepts(e, HardwareKeyboard.instance)) {
        continue;
      }
      if (e is KeyRepeatEvent && !action.repeatable) {
        return true;
      }
      app.runShortcutAction(action);
      return true;
    }

    // 2. Remaining built-in in-app shortcuts.
    for (final s in builtInShortcuts) {
      if (typing && !s.whileTyping) continue;
      for (final a in s.activators) {
        if (!a.accepts(e, HardwareKeyboard.instance)) continue;
        if (e is KeyRepeatEvent && !s.repeatable) {
          return true;
        }
        if (_digits.contains(a.trigger)) {
          final tabs = app.visibleTabs;
          final i = _digits.indexOf(a.trigger);
          if (i < tabs.length) {
            app.closeNowPlaying();
            app.goTab(tabs[i]);
          }
          return true;
        }
        return s.run(app);
      }
    }
    return false;
  }
}

/// macOS menu bar: app, playback, view, window. Items with shortcuts fire only once when pressed —
/// if keyboard handling gets the key first the menu doesn't run; menu items also don't run while typing (except search and close).
class AppMenuBar extends StatelessWidget {
  const AppMenuBar({super.key, required this.app, required this.child});
  final AppState app;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (!_mac) return child;
    return PlatformMenuBar(
      menus: buildAppMenus(app, context.l10n),
      child: child,
    );
  }
}

/// The menu bar's menus, separated from [AppMenuBar] so tests can inspect the
/// structure and select items on any platform.
List<PlatformMenu> buildAppMenus(AppState app, AppLocalizations l) {
  AppShortcut by(String id) => builtInShortcuts.firstWhere((s) => s.id == id);

  PlatformMenuItem builtInItem(String id, {String? title}) {
    final s = by(id);
    return PlatformMenuItem(
      label: title ?? s.label(l),
      shortcut: s.inMenu ? s.activators.first : null,
      onSelected: () {
        if (_typing && !s.whileTyping) return;
        s.run(app);
      },
    );
  }

  PlatformMenuItem actionItem(ShortcutAction action, {String? title}) {
    final binding = app.shortcuts.appBindings[action];
    final activator = binding != null && binding.safeInMenu
        ? binding.toActivator()
        : null;
    return PlatformMenuItem(
      label: title ?? action.label(l),
      shortcut: activator,
      onSelected: () {
        if (_typing &&
            !(action.whileTyping && (binding?.hasCommandModifier ?? false))) {
          return;
        }
        app.runShortcutAction(action);
      },
    );
  }

  PlatformMenuItem tab(int i, String label) => PlatformMenuItem(
    label: label,
    onSelected: () {
      if (_typing) return;
      app.closeNowPlaying();
      app.goTab(i);
    },
  );

  return [
    PlatformMenu(
      label: 'YesPlayMusic',
      menus: [
        const PlatformMenuItemGroup(
          members: [
            PlatformProvidedMenuItem(type: PlatformProvidedMenuItemType.about),
          ],
        ),
        PlatformMenuItemGroup(
          members: [builtInItem('settings', title: l.menuBarSettings)],
        ),
        const PlatformMenuItemGroup(
          members: [
            PlatformProvidedMenuItem(type: PlatformProvidedMenuItemType.hide),
            PlatformProvidedMenuItem(
              type: PlatformProvidedMenuItemType.hideOtherApplications,
            ),
            PlatformProvidedMenuItem(
              type: PlatformProvidedMenuItemType.showAllApplications,
            ),
          ],
        ),
        const PlatformMenuItemGroup(
          members: [
            PlatformProvidedMenuItem(type: PlatformProvidedMenuItemType.quit),
          ],
        ),
      ],
    ),
    PlatformMenu(
      label: l.shortcutGroupPlayback,
      menus: [
        PlatformMenuItemGroup(
          members: [
            actionItem(ShortcutAction.playPause),
            actionItem(ShortcutAction.next),
            actionItem(ShortcutAction.prev),
          ],
        ),
        PlatformMenuItemGroup(
          members: [builtInItem('seekForward'), builtInItem('seekBackward')],
        ),
        PlatformMenuItemGroup(
          members: [
            actionItem(ShortcutAction.volumeUp),
            actionItem(ShortcutAction.volumeDown),
            actionItem(ShortcutAction.mute),
          ],
        ),
        PlatformMenuItemGroup(
          members: [
            builtInItem('shuffle'),
            builtInItem('repeat'),
            actionItem(ShortcutAction.likeCurrent),
          ],
        ),
      ],
    ),
    PlatformMenu(
      label: l.menuBarView,
      menus: [
        PlatformMenuItemGroup(
          members: [
            builtInItem('nowPlaying', title: l.npTitle),
            actionItem(ShortcutAction.search, title: l.navSearch),
          ],
        ),
        PlatformMenuItemGroup(
          members: [builtInItem('back'), builtInItem('forward')],
        ),
        PlatformMenuItemGroup(
          members: [
            if (app.hasHome) tab(0, l.navHome),
            if (app.hasDiscover) tab(1, l.navDiscover),
            tab(2, l.navLibrary),
            tab(3, l.navSearchPage),
          ],
        ),
      ],
    ),
    PlatformMenu(
      label: l.menuBarWindow,
      menus: [
        PlatformMenuItemGroup(members: [builtInItem('closeWindow')]),
        const PlatformMenuItemGroup(
          members: [
            PlatformProvidedMenuItem(
              type: PlatformProvidedMenuItemType.minimizeWindow,
            ),
            PlatformProvidedMenuItem(
              type: PlatformProvidedMenuItemType.zoomWindow,
            ),
            PlatformProvidedMenuItem(
              type: PlatformProvidedMenuItemType.toggleFullScreen,
            ),
          ],
        ),
      ],
    ),
  ];
}
