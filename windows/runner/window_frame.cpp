#include "window_frame.h"

#include <flutter_windows.h>

#include <filesystem>
#include <fstream>
#include <iterator>
#include <string>
#include <system_error>
#include <vector>

#include "app_dir_name.h"
#include "window_placement.h"

namespace {

struct Monitors {
  std::vector<ypm_screen> screens;
  int primary = 0;
};

// Collects each monitor's work area (without the taskbar) in physical pixels,
// with its scale. Coordinates are the virtual screen's: a monitor left of or
// above the primary one has negative ones.
BOOL CALLBACK CollectMonitor(HMONITOR monitor, HDC, LPRECT, LPARAM data) {
  auto* monitors = reinterpret_cast<Monitors*>(data);
  MONITORINFO info{};
  info.cbSize = sizeof(info);
  if (!GetMonitorInfoW(monitor, &info)) return TRUE;
  const RECT& work = info.rcWork;
  ypm_screen screen{};
  screen.work = ypm_wp_rect(work.left, work.top, work.right - work.left,
                            work.bottom - work.top);
  screen.scale = FlutterDesktopGetDpiForMonitor(monitor) / 96.0;
  if (info.dwFlags & MONITORINFOF_PRIMARY) {
    monitors->primary = static_cast<int>(monitors->screens.size());
  }
  monitors->screens.push_back(screen);
  return TRUE;
}

std::filesystem::path FramePath() {
  // Same folder as AppState.supportDir() on the Dart side.
  wchar_t appdata[MAX_PATH];
  const DWORD n = GetEnvironmentVariableW(L"APPDATA", appdata, MAX_PATH);
  if (n == 0 || n >= MAX_PATH) return {};
  return std::filesystem::path(appdata) / YPM_APP_DIR_NAME_W / L"window.json";
}

LONG Round(double v) { return static_cast<LONG>(lround(v)); }

}  // namespace

RECT InitialWindowFrame() {
  Monitors monitors;
  EnumDisplayMonitors(nullptr, nullptr, CollectMonitor,
                      reinterpret_cast<LPARAM>(&monitors));

  ypm_rect saved = ypm_wp_rect(0, 0, 0, 0);
  int flags = 0;
  const std::filesystem::path path = FramePath();
  if (!path.empty()) {
    std::ifstream file(path, std::ios::binary);
    if (file) {
      std::string text((std::istreambuf_iterator<char>(file)),
                       std::istreambuf_iterator<char>());
      if (text.size() < 4096) flags = ypm_window_parse(text.c_str(), &saved);
    }
  }

  const ypm_window_limits limits = ypm_window_default_limits();
  ypm_rect out = ypm_wp_rect(0, 0, 0, 0);
  const int placed = ypm_window_place(
      &saved, flags, monitors.screens.data(),
      static_cast<int>(monitors.screens.size()), monitors.primary, &limits,
      &out);
  if (placed == YPM_PLACE_NONE) {
    // No monitor information: the old default, at the system DPI.
    const UINT dpi = GetDpiForSystem();
    return RECT{10, 10, 10 + MulDiv(YPM_WINDOW_DEFAULT_WIDTH, dpi, 96),
                10 + MulDiv(YPM_WINDOW_DEFAULT_HEIGHT, dpi, 96)};
  }
  return RECT{Round(out.x), Round(out.y), Round(out.x + out.width),
              Round(out.y + out.height)};
}

void SaveWindowFrame(HWND hwnd) {
  if (!hwnd) return;
  int state = 0;
  if (IsIconic(hwnd)) state |= YPM_WINDOW_MINIMIZED;
  if (IsZoomed(hwnd)) state |= YPM_WINDOW_MAXIMIZED;
  RECT rc;
  if (!GetWindowRect(hwnd, &rc)) return;
  // Aero Snap: the window isn't maximized, but the size it restores to differs
  // from the one it has. (rcNormalPosition is in workspace coordinates, offset
  // by the taskbar, so only its size is compared.)
  WINDOWPLACEMENT placement{};
  placement.length = sizeof(placement);
  if (state == 0 && GetWindowPlacement(hwnd, &placement)) {
    const RECT& normal = placement.rcNormalPosition;
    if (normal.right - normal.left != rc.right - rc.left ||
        normal.bottom - normal.top != rc.bottom - rc.top) {
      state |= YPM_WINDOW_TILED;
    }
  }
  const ypm_rect frame = ypm_wp_rect(rc.left, rc.top, rc.right - rc.left,
                                     rc.bottom - rc.top);
  char json[256];
  const int n = ypm_window_save_json(frame, GetDpiForWindow(hwnd) / 96.0,
                                     state, 1, json, sizeof(json));
  if (n <= 0) return;

  const std::filesystem::path path = FramePath();
  if (path.empty()) return;
  std::error_code error;
  std::filesystem::create_directories(path.parent_path(), error);
  // Write a temporary file and rename it over the old one, so a crash
  // mid-write can't leave a half-written file behind.
  std::filesystem::path temp = path;
  temp += L".tmp";
  {
    std::ofstream file(temp, std::ios::binary | std::ios::trunc);
    if (!file) return;
    file.write(json, n);
    if (!file) return;
  }
  std::filesystem::rename(temp, path, error);
}
