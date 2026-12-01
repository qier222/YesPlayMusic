import 'platform/io.dart';

import 'package:flutter/foundation.dart' show mapEquals;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'l10n/l10n.dart';

/// Whether a shortcut applies inside the app window or system-wide.
enum ShortcutScope { app, global }

/// High-frequency customizable shortcut actions shown in Settings → Shortcuts.
enum ShortcutAction {
  playPause('playPause', repeatable: false),
  next('next', repeatable: false),
  prev('prev', repeatable: false),
  volumeUp('volumeUp', repeatable: true),
  volumeDown('volumeDown', repeatable: true),
  mute('mute', repeatable: false),
  likeCurrent('likeCurrent', repeatable: false),
  search('search', repeatable: false, whileTyping: true);

  const ShortcutAction(
    this.id, {
    required this.repeatable,
    this.whileTyping = false,
  });

  final String id;
  final bool repeatable;
  final bool whileTyping;

  String label(AppLocalizations l) => switch (this) {
    ShortcutAction.playPause => l.shortcutPlayPause,
    ShortcutAction.next => l.actionNext,
    ShortcutAction.prev => l.actionPrev,
    ShortcutAction.volumeUp => l.shortcutVolumeUp,
    ShortcutAction.volumeDown => l.shortcutVolumeDown,
    ShortcutAction.mute => l.shortcutMute,
    ShortcutAction.likeCurrent => l.shortcutLikeCurrent,
    ShortcutAction.search => l.shortcutOpenSearch,
  };

  static ShortcutAction? byId(String id) {
    for (final a in values) {
      if (a.id == id) return a;
    }
    return null;
  }
}

/// Modifier keys in canonical display order.
enum KeyModifier { ctrl, alt, shift, meta }

/// Canonical key definition shared by the mini keyboard picker, serialization,
/// in-app matching, and native global hotkey channels.
class ShortcutKeyDef {
  const ShortcutKeyDef(
    this.id,
    this.label,
    this.logicalKey, {
    this.inMoreKeys = false,
  });

  final String id;
  final String label;
  final LogicalKeyboardKey logicalKey;
  final bool inMoreKeys;
}

/// All supported main keys.
const List<ShortcutKeyDef> shortcutKeyDefs = [
  // Row 1: digits
  ShortcutKeyDef('1', '1', LogicalKeyboardKey.digit1),
  ShortcutKeyDef('2', '2', LogicalKeyboardKey.digit2),
  ShortcutKeyDef('3', '3', LogicalKeyboardKey.digit3),
  ShortcutKeyDef('4', '4', LogicalKeyboardKey.digit4),
  ShortcutKeyDef('5', '5', LogicalKeyboardKey.digit5),
  ShortcutKeyDef('6', '6', LogicalKeyboardKey.digit6),
  ShortcutKeyDef('7', '7', LogicalKeyboardKey.digit7),
  ShortcutKeyDef('8', '8', LogicalKeyboardKey.digit8),
  ShortcutKeyDef('9', '9', LogicalKeyboardKey.digit9),
  ShortcutKeyDef('0', '0', LogicalKeyboardKey.digit0),
  // Row 2: Q–P
  ShortcutKeyDef('Q', 'Q', LogicalKeyboardKey.keyQ),
  ShortcutKeyDef('W', 'W', LogicalKeyboardKey.keyW),
  ShortcutKeyDef('E', 'E', LogicalKeyboardKey.keyE),
  ShortcutKeyDef('R', 'R', LogicalKeyboardKey.keyR),
  ShortcutKeyDef('T', 'T', LogicalKeyboardKey.keyT),
  ShortcutKeyDef('Y', 'Y', LogicalKeyboardKey.keyY),
  ShortcutKeyDef('U', 'U', LogicalKeyboardKey.keyU),
  ShortcutKeyDef('I', 'I', LogicalKeyboardKey.keyI),
  ShortcutKeyDef('O', 'O', LogicalKeyboardKey.keyO),
  ShortcutKeyDef('P', 'P', LogicalKeyboardKey.keyP),
  // Row 3: A–L
  ShortcutKeyDef('A', 'A', LogicalKeyboardKey.keyA),
  ShortcutKeyDef('S', 'S', LogicalKeyboardKey.keyS),
  ShortcutKeyDef('D', 'D', LogicalKeyboardKey.keyD),
  ShortcutKeyDef('F', 'F', LogicalKeyboardKey.keyF),
  ShortcutKeyDef('G', 'G', LogicalKeyboardKey.keyG),
  ShortcutKeyDef('H', 'H', LogicalKeyboardKey.keyH),
  ShortcutKeyDef('J', 'J', LogicalKeyboardKey.keyJ),
  ShortcutKeyDef('K', 'K', LogicalKeyboardKey.keyK),
  ShortcutKeyDef('L', 'L', LogicalKeyboardKey.keyL),
  // Row 4: Z–M
  ShortcutKeyDef('Z', 'Z', LogicalKeyboardKey.keyZ),
  ShortcutKeyDef('X', 'X', LogicalKeyboardKey.keyX),
  ShortcutKeyDef('C', 'C', LogicalKeyboardKey.keyC),
  ShortcutKeyDef('V', 'V', LogicalKeyboardKey.keyV),
  ShortcutKeyDef('B', 'B', LogicalKeyboardKey.keyB),
  ShortcutKeyDef('N', 'N', LogicalKeyboardKey.keyN),
  ShortcutKeyDef('M', 'M', LogicalKeyboardKey.keyM),
  // Arrows + Space
  ShortcutKeyDef('ArrowUp', '↑', LogicalKeyboardKey.arrowUp),
  ShortcutKeyDef('ArrowLeft', '←', LogicalKeyboardKey.arrowLeft),
  ShortcutKeyDef('ArrowDown', '↓', LogicalKeyboardKey.arrowDown),
  ShortcutKeyDef('ArrowRight', '→', LogicalKeyboardKey.arrowRight),
  ShortcutKeyDef('Space', 'SPACE', LogicalKeyboardKey.space),
  // More keys: F1–F12
  ShortcutKeyDef('F1', 'F1', LogicalKeyboardKey.f1, inMoreKeys: true),
  ShortcutKeyDef('F2', 'F2', LogicalKeyboardKey.f2, inMoreKeys: true),
  ShortcutKeyDef('F3', 'F3', LogicalKeyboardKey.f3, inMoreKeys: true),
  ShortcutKeyDef('F4', 'F4', LogicalKeyboardKey.f4, inMoreKeys: true),
  ShortcutKeyDef('F5', 'F5', LogicalKeyboardKey.f5, inMoreKeys: true),
  ShortcutKeyDef('F6', 'F6', LogicalKeyboardKey.f6, inMoreKeys: true),
  ShortcutKeyDef('F7', 'F7', LogicalKeyboardKey.f7, inMoreKeys: true),
  ShortcutKeyDef('F8', 'F8', LogicalKeyboardKey.f8, inMoreKeys: true),
  ShortcutKeyDef('F9', 'F9', LogicalKeyboardKey.f9, inMoreKeys: true),
  ShortcutKeyDef('F10', 'F10', LogicalKeyboardKey.f10, inMoreKeys: true),
  ShortcutKeyDef('F11', 'F11', LogicalKeyboardKey.f11, inMoreKeys: true),
  ShortcutKeyDef('F12', 'F12', LogicalKeyboardKey.f12, inMoreKeys: true),
  // More keys: common symbols
  ShortcutKeyDef('Minus', '-', LogicalKeyboardKey.minus, inMoreKeys: true),
  ShortcutKeyDef('Equal', '=', LogicalKeyboardKey.equal, inMoreKeys: true),
  ShortcutKeyDef(
    'BracketLeft',
    '[',
    LogicalKeyboardKey.bracketLeft,
    inMoreKeys: true,
  ),
  ShortcutKeyDef(
    'BracketRight',
    ']',
    LogicalKeyboardKey.bracketRight,
    inMoreKeys: true,
  ),
  ShortcutKeyDef(
    'Semicolon',
    ';',
    LogicalKeyboardKey.semicolon,
    inMoreKeys: true,
  ),
  ShortcutKeyDef(
    'Quote',
    "'",
    LogicalKeyboardKey.quoteSingle,
    inMoreKeys: true,
  ),
  ShortcutKeyDef('Comma', ',', LogicalKeyboardKey.comma, inMoreKeys: true),
  ShortcutKeyDef('Period', '.', LogicalKeyboardKey.period, inMoreKeys: true),
  ShortcutKeyDef('Slash', '/', LogicalKeyboardKey.slash, inMoreKeys: true),
];

final Map<String, ShortcutKeyDef> _keyDefById = {
  for (final d in shortcutKeyDefs) d.id: d,
};

final Map<LogicalKeyboardKey, ShortcutKeyDef> _keyDefByLogical = {
  for (final d in shortcutKeyDefs) d.logicalKey: d,
};

/// Looks up a [ShortcutKeyDef] by canonical key id.
ShortcutKeyDef? shortcutKeyById(String id) => _keyDefById[id];

/// Looks up a [ShortcutKeyDef] from a pressed [LogicalKeyboardKey].
/// Returns null for modifier keys or keys outside the supported set.
ShortcutKeyDef? shortcutKeyFromLogical(LogicalKeyboardKey key) {
  final direct = _keyDefByLogical[key];
  if (direct != null) return direct;
  // Handle numpad digits or alternate quote key if pressed.
  return switch (key) {
    LogicalKeyboardKey.quote => _keyDefById['Quote'],
    _ => null,
  };
}

/// A cross-platform keyboard shortcut binding: canonical main key + modifier flags.
class KeyBinding {
  const KeyBinding({
    required this.key,
    this.ctrl = false,
    this.alt = false,
    this.shift = false,
    this.meta = false,
  });

  final String key;
  final bool ctrl;
  final bool alt;
  final bool shift;
  final bool meta;

  bool get hasModifier => ctrl || alt || shift || meta;

  bool get hasCommandModifier => ctrl || alt || meta;

  /// Keys that would interfere with text cursor movement or typing if attached
  /// directly to the macOS menu bar.
  bool get isTextEditingKey =>
      key == 'Space' ||
      key == 'ArrowUp' ||
      key == 'ArrowDown' ||
      key == 'ArrowLeft' ||
      key == 'ArrowRight';

  /// Safe to attach to a [PlatformMenuItem] on macOS.
  bool get safeInMenu => hasCommandModifier && !isTextEditingKey;

  SingleActivator? toActivator() {
    final def = _keyDefById[key];
    if (def == null) return null;
    return SingleActivator(
      def.logicalKey,
      control: ctrl,
      alt: alt,
      shift: shift,
      meta: meta,
    );
  }

  /// Keycap display labels for the given platform.
  List<String> keycapLabels(AppLocalizations l, {required bool mac}) {
    final out = <String>[];
    if (mac) {
      if (ctrl) out.add('⌃');
      if (alt) out.add('⌥');
      if (shift) out.add('⇧');
      if (meta) out.add('⌘');
    } else {
      if (ctrl) out.add('Ctrl');
      if (alt) out.add('Alt');
      if (shift) out.add('Shift');
      if (meta) out.add('Win');
    }
    final def = _keyDefById[key];
    if (def != null) {
      out.add(def.label == 'SPACE' ? l.shortcutSpaceKey : def.label);
    } else {
      out.add(key);
    }
    return out;
  }

  /// Serializes to a canonical string such as `alt+meta+ArrowLeft` or `Space`.
  String toSpec() {
    final parts = <String>[
      if (ctrl) 'ctrl',
      if (alt) 'alt',
      if (shift) 'shift',
      if (meta) 'meta',
      key,
    ];
    return parts.join('+');
  }

  /// Parses a serialized string or JSON map. Returns null if invalid.
  static KeyBinding? tryParse(Object? raw) {
    if (raw == null) return null;
    if (raw is String) {
      final s = raw.trim();
      if (s.isEmpty) return null;
      final parts = s.split('+');
      var ctrl = false, alt = false, shift = false, meta = false;
      String? key;
      for (var i = 0; i < parts.length; i++) {
        final token = parts[i].trim();
        if (i < parts.length - 1) {
          switch (token.toLowerCase()) {
            case 'ctrl' || 'control':
              ctrl = true;
            case 'alt' || 'option':
              alt = true;
            case 'shift':
              shift = true;
            case 'meta' || 'cmd' || 'command' || 'win' || 'super':
              meta = true;
            default:
              return null;
          }
        } else {
          if (!_keyDefById.containsKey(token)) return null;
          key = token;
        }
      }
      if (key == null) return null;
      return KeyBinding(
        key: key,
        ctrl: ctrl,
        alt: alt,
        shift: shift,
        meta: meta,
      );
    }
    if (raw is Map) {
      final k = raw['key'];
      if (k is! String || !_keyDefById.containsKey(k)) return null;
      return KeyBinding(
        key: k,
        ctrl: raw['ctrl'] == true,
        alt: raw['alt'] == true,
        shift: raw['shift'] == true,
        meta: raw['meta'] == true,
      );
    }
    return null;
  }

  Map<String, Object?> toNativeMap(String actionId) => {
    'id': actionId,
    'key': key,
    'ctrl': ctrl,
    'alt': alt,
    'shift': shift,
    'meta': meta,
  };

  @override
  bool operator ==(Object other) =>
      other is KeyBinding &&
      other.key == key &&
      other.ctrl == ctrl &&
      other.alt == alt &&
      other.shift == shift &&
      other.meta == meta;

  @override
  int get hashCode => Object.hash(key, ctrl, alt, shift, meta);

  @override
  String toString() => 'KeyBinding(${toSpec()})';
}

/// Complete user shortcut configuration persisted in prefs.json.
class ShortcutConfig {
  ShortcutConfig({
    required this.globalEnabled,
    required Map<ShortcutAction, KeyBinding?> appBindings,
    required Map<ShortcutAction, KeyBinding?> globalBindings,
  }) : appBindings = Map.unmodifiable(appBindings),
       globalBindings = Map.unmodifiable(globalBindings);

  static const int currentVersion = 1;

  final bool globalEnabled;
  final Map<ShortcutAction, KeyBinding?> appBindings;
  final Map<ShortcutAction, KeyBinding?> globalBindings;

  factory ShortcutConfig.defaults({bool? mac}) {
    final isMac = mac ?? Platform.isMacOS;
    KeyBinding primary(String key, {bool alt = false}) =>
        KeyBinding(key: key, meta: isMac, ctrl: !isMac, alt: alt);
    KeyBinding globalMod(String key) =>
        KeyBinding(key: key, alt: true, meta: isMac, ctrl: !isMac);

    return ShortcutConfig(
      globalEnabled: true,
      appBindings: {
        ShortcutAction.playPause: const KeyBinding(key: 'Space'),
        ShortcutAction.next: primary('ArrowRight'),
        ShortcutAction.prev: primary('ArrowLeft'),
        ShortcutAction.volumeUp: primary('ArrowUp'),
        ShortcutAction.volumeDown: primary('ArrowDown'),
        ShortcutAction.mute: primary('ArrowDown', alt: true),
        ShortcutAction.likeCurrent: primary('L'),
        ShortcutAction.search: primary('F'),
      },
      globalBindings: {
        ShortcutAction.playPause: globalMod('P'),
        ShortcutAction.next: globalMod('ArrowRight'),
        ShortcutAction.prev: globalMod('ArrowLeft'),
        ShortcutAction.volumeUp: globalMod('ArrowUp'),
        ShortcutAction.volumeDown: globalMod('ArrowDown'),
        ShortcutAction.mute: null,
        ShortcutAction.likeCurrent: null,
        ShortcutAction.search: null,
      },
    );
  }

  /// Parses persisted config from `prefs.json`. Missing or malformed data
  /// smoothly falls back to [ShortcutConfig.defaults]. Missing individual
  /// action keys inherit their default binding; explicit `null` means unbound.
  factory ShortcutConfig.fromJson(Object? raw, {bool? mac}) {
    final def = ShortcutConfig.defaults(mac: mac);
    if (raw is! Map) return def;

    final enabled = raw['globalEnabled'] is bool
        ? raw['globalEnabled'] as bool
        : def.globalEnabled;

    Map<ShortcutAction, KeyBinding?> parseScope(
      Object? mapRaw,
      Map<ShortcutAction, KeyBinding?> defaults, {
      required bool requireModifier,
    }) {
      final out = Map<ShortcutAction, KeyBinding?>.from(defaults);
      if (mapRaw is! Map) return out;
      for (final action in ShortcutAction.values) {
        if (!mapRaw.containsKey(action.id)) continue;
        final val = mapRaw[action.id];
        if (val == null) {
          out[action] = null;
          continue;
        }
        final parsed = KeyBinding.tryParse(val);
        if (parsed != null && (!requireModifier || parsed.hasModifier)) {
          out[action] = parsed;
        }
      }
      return out;
    }

    return ShortcutConfig(
      globalEnabled: enabled,
      appBindings: parseScope(
        raw['app'],
        def.appBindings,
        requireModifier: false,
      ),
      globalBindings: parseScope(
        raw['global'],
        def.globalBindings,
        requireModifier: true,
      ),
    );
  }

  Map<String, Object?> toJson() => {
    'version': currentVersion,
    'globalEnabled': globalEnabled,
    'app': {
      for (final a in ShortcutAction.values) a.id: appBindings[a]?.toSpec(),
    },
    'global': {
      for (final a in ShortcutAction.values) a.id: globalBindings[a]?.toSpec(),
    },
  };

  KeyBinding? bindingFor(ShortcutScope scope, ShortcutAction action) =>
      scope == ShortcutScope.app ? appBindings[action] : globalBindings[action];

  /// Returns another action in the same [scope] that already uses [binding],
  /// or null if there is no conflict.
  ShortcutAction? findConflict(
    ShortcutScope scope,
    KeyBinding binding, {
    required ShortcutAction excluding,
  }) {
    final map = scope == ShortcutScope.app ? appBindings : globalBindings;
    for (final a in ShortcutAction.values) {
      if (a == excluding) continue;
      if (map[a] == binding) return a;
    }
    return null;
  }

  ShortcutConfig withGlobalEnabled(bool enabled) => ShortcutConfig(
    globalEnabled: enabled,
    appBindings: appBindings,
    globalBindings: globalBindings,
  );

  ShortcutConfig withBinding(
    ShortcutScope scope,
    ShortcutAction action,
    KeyBinding? binding, {
    bool replaceConflict = false,
  }) {
    final nextApp = Map<ShortcutAction, KeyBinding?>.from(appBindings);
    final nextGlobal = Map<ShortcutAction, KeyBinding?>.from(globalBindings);
    final target = scope == ShortcutScope.app ? nextApp : nextGlobal;
    if (replaceConflict && binding != null) {
      for (final a in ShortcutAction.values) {
        if (a != action && target[a] == binding) {
          target[a] = null;
        }
      }
    }
    target[action] = binding;
    return ShortcutConfig(
      globalEnabled: globalEnabled,
      appBindings: nextApp,
      globalBindings: nextGlobal,
    );
  }

  bool globalEquals(ShortcutConfig other) =>
      globalEnabled == other.globalEnabled &&
      mapEquals(globalBindings, other.globalBindings);

  @override
  bool operator ==(Object other) =>
      other is ShortcutConfig &&
      other.globalEnabled == globalEnabled &&
      mapEquals(other.appBindings, appBindings) &&
      mapEquals(other.globalBindings, globalBindings);

  @override
  int get hashCode => Object.hash(
    globalEnabled,
    Object.hashAll(
      ShortcutAction.values.map((a) => Object.hash(a, appBindings[a])),
    ),
    Object.hashAll(
      ShortcutAction.values.map((a) => Object.hash(a, globalBindings[a])),
    ),
  );
}
