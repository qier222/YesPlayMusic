#ifndef RUNNER_SINGLE_INSTANCE_H_
#define RUNNER_SINGLE_INSTANCE_H_

#include <windows.h>

#include "single_instance_loop.h"

namespace ypm_single_instance {

// The one protocol constant shared by the second instance (sent as wParam)
// and the primary window (echoed as LRESULT to confirm the handshake). It is
// defined exactly once here so the two sides cannot diverge. 'YPM\x01'.
inline constexpr UINT_PTR kActivationToken = 0x59504D01;

// Registered-window-message id, or 0 if registration failed. Callers must
// treat 0 as "no activation protocol": comparing a message against 0 would
// match WM_NULL and cause spurious restores.
UINT ActivationMessage();

// Marks |hwnd| as this app's single-instance activation target. The mark is
// a window property that EnumWindows can see even while the window is hidden
// in the tray, unlike the generic FLUTTER_RUNNER_WIN32_WINDOW class which is
// shared with every other Flutter application on the system.
void MarkAsInstanceWindow(HWND hwnd);

// Removes the mark added by MarkAsInstanceWindow. SetPropW entries must be
// removed before the window finishes destruction; call this from the
// WM_DESTROY path while the HWND is still valid.
void UnmarkInstanceWindow(HWND hwnd);

// Call once at the very start of wWinMain, before any Flutter engine, audio,
// plugin or database initialization. When this is the first instance the
// returned guard holds the named mutex for the process lifetime and the role
// is kPrimary; otherwise the existing instance has been asked to activate
// itself and this process must exit without touching shared app data.
struct StartupDecision {
  StartupRole role;
  // Owning handle; only meaningful when role == kPrimary.
  HANDLE lock;
};
StartupDecision ResolveStartup();

// Releases the mutex handle from StartupDecision at process shutdown. Kernel
// cleanup would do this anyway; explicit close keeps handle leak tools quiet.
void CloseStartupLock(HANDLE lock);

}  // namespace ypm_single_instance

#endif  // RUNNER_SINGLE_INSTANCE_H_
