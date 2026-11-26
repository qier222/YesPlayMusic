#ifndef RUNNER_WINDOW_FRAME_H_
#define RUNNER_WINDOW_FRAME_H_

#include <windows.h>

// Remembers the main window's frame across launches (issue #2526) in
// %APPDATA%\YesPlayMusic\window.json, next to the app's other settings. The
// rules for fitting it to the monitors are shared with macOS and Linux:
// native/window_placement.h.

// The frame to create the window with, in physical pixels: the saved one
// fitted to the monitors there are now, or the design size centered on the
// primary monitor.
RECT InitialWindowFrame();

// Writes |hwnd|'s frame, unless it's minimized, maximized or snapped: then the
// last normal frame stays on disk.
void SaveWindowFrame(HWND hwnd);

#endif  // RUNNER_WINDOW_FRAME_H_
