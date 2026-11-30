// Coarse modal coordination for keyboard focus.
//
// The app uses raw OverlayEntry dialogs rather than ModalRoutes. Plugin dialogs
// live underneath those entries in the Shell, so they must not keep keyboard
// focus while one of them is open. Overlay implementations acquire a lease for
// as long as they are visible; PluginDialogLayer listens to this count.

import 'package:flutter/foundation.dart';

final appModalDepth = ValueNotifier(0);

class AppModalLease {
  var _held = false;

  void acquire() {
    if (_held) return;
    _held = true;
    appModalDepth.value++;
  }

  void release() {
    if (!_held) return;
    _held = false;
    appModalDepth.value--;
  }
}
