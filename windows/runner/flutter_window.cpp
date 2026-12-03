#include "flutter_window.h"

#include <commctrl.h>
#include <flutter/standard_method_codec.h>
#include <flutter_windows.h>
#include <shellapi.h>
#include <windowsx.h>

#include <algorithm>
#include <cwchar>
#include <optional>

#include "flutter/generated_plugin_registrant.h"
#include "resource.h"
#include "single_instance.h"
#include "window_frame.h"

namespace {

// Callback message and id of the tray icon.
constexpr UINT kTrayMessage = WM_APP + 1;
constexpr UINT kTrayId = 1;

// Moving or resizing sends a stream of messages; the frame is written to disk
// once they've stopped for this long (and when the window is destroyed).
constexpr UINT_PTR kSaveFrameTimer = 1;
constexpr UINT kSaveFrameDelayMs = 500;

// Sent to top-level windows when Explorer restarts; tray icons must be re-added.
const UINT kTaskbarCreated = RegisterWindowMessage(L"TaskbarCreated");

std::wstring Utf16FromUtf8(const std::string& s) {
  if (s.empty()) return std::wstring();
  const int n = MultiByteToWideChar(CP_UTF8, 0, s.data(),
                                    static_cast<int>(s.size()), nullptr, 0);
  std::wstring out(n, L'\0');
  MultiByteToWideChar(CP_UTF8, 0, s.data(), static_cast<int>(s.size()),
                      out.data(), n);
  return out;
}

const flutter::EncodableValue* Lookup(const flutter::EncodableMap& map,
                                      const char* key) {
  auto it = map.find(flutter::EncodableValue(key));
  return it == map.end() ? nullptr : &it->second;
}

UINT VirtualKeyForId(const std::string& key) {
  if (key.size() == 1) {
    char c = key[0];
    if ((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
      return static_cast<UINT>(c);
    }
  }
  if (key == "Space") return VK_SPACE;
  if (key == "ArrowUp") return VK_UP;
  if (key == "ArrowDown") return VK_DOWN;
  if (key == "ArrowLeft") return VK_LEFT;
  if (key == "ArrowRight") return VK_RIGHT;
  if (key == "F1") return VK_F1;
  if (key == "F2") return VK_F2;
  if (key == "F3") return VK_F3;
  if (key == "F4") return VK_F4;
  if (key == "F5") return VK_F5;
  if (key == "F6") return VK_F6;
  if (key == "F7") return VK_F7;
  if (key == "F8") return VK_F8;
  if (key == "F9") return VK_F9;
  if (key == "F10") return VK_F10;
  if (key == "F11") return VK_F11;
  if (key == "F12") return VK_F12;
  if (key == "Minus") return VK_OEM_MINUS;
  if (key == "Equal") return VK_OEM_PLUS;
  if (key == "BracketLeft") return VK_OEM_4;
  if (key == "BracketRight") return VK_OEM_6;
  if (key == "Semicolon") return VK_OEM_1;
  if (key == "Quote") return VK_OEM_7;
  if (key == "Comma") return VK_OEM_COMMA;
  if (key == "Period") return VK_OEM_PERIOD;
  if (key == "Slash") return VK_OEM_2;
  return 0;
}

void AssignString(const flutter::EncodableMap& map, const char* key,
                  std::wstring& out) {
  if (const auto* v = Lookup(map, key)) {
    if (const auto* str = std::get_if<std::string>(v)) {
      out = Utf16FromUtf8(*str);
    }
  }
}

std::wstring TruncateUtf16(std::wstring text, size_t max_chars) {
  if (text.size() <= max_chars) return text;
  if (max_chars <= 3) {
    size_t len = max_chars;
    if (len > 0 && IS_HIGH_SURROGATE(text[len - 1])) len--;
    return text.substr(0, len);
  }
  size_t len = max_chars - 3;
  if (len > 0 && IS_HIGH_SURROGATE(text[len - 1])) len--;
  text.resize(len);
  text.append(L"...");
  return text;
}

std::wstring FormatTrackText(const MediaPlaybackState& state,
                             size_t max_chars) {
  if (!state.active || state.title.empty()) return L"YesPlayMusic";
  std::wstring full = state.artist.empty()
                          ? state.title
                          : state.title + L" - " + state.artist;
  return TruncateUtf16(std::move(full), max_chars);
}

// Win32 menu strings treat a single '&' as an accelerator prefix.
std::wstring EscapeMenuText(const std::wstring& text) {
  std::wstring out;
  out.reserve(text.size());
  for (wchar_t ch : text) {
    if (ch == L'&') out.push_back(L'&');
    out.push_back(ch);
  }
  return out;
}

// Thickness of the resize frame, in physical pixels. With the title bar
// removed the window keeps this frame on the left, right and bottom; along the
// top it's emulated in WM_NCHITTEST.
int FrameThickness(HWND hwnd) {
  const UINT dpi = GetDpiForWindow(hwnd);
  return GetSystemMetricsForDpi(SM_CYFRAME, dpi) +
         GetSystemMetricsForDpi(SM_CXPADDEDBORDER, dpi);
}

// The Flutter view covers the whole client area, so it gets hit tests first.
// Along the top edge it passes them through to the top-level window, which
// answers HTTOP and friends so the edge resizes like a normal title bar.
LRESULT CALLBACK ViewProc(HWND hwnd, UINT message, WPARAM wparam,
                          LPARAM lparam, UINT_PTR, DWORD_PTR) {
  if (message == WM_NCHITTEST) {
    HWND top = GetAncestor(hwnd, GA_ROOT);
    if (!IsZoomed(top)) {
      POINT pt{GET_X_LPARAM(lparam), GET_Y_LPARAM(lparam)};
      ScreenToClient(top, &pt);
      if (pt.y < FrameThickness(top)) return HTTRANSPARENT;
    }
  }
  return DefSubclassProc(hwnd, message, wparam, lparam);
}

}  // namespace

FlutterWindow::FlutterWindow(const flutter::DartProject& project)
    : project_(project) {}

FlutterWindow::~FlutterWindow() {}

bool FlutterWindow::OnCreate() {
  if (!Win32Window::OnCreate()) {
    return false;
  }
  // Mark the window as the single-instance activation target before the
  // Flutter engine starts: a concurrent second launch can already be probing
  // for it. The property is visible to EnumWindows even while hidden.
  ypm_single_instance::MarkAsInstanceWindow(GetHandle());

  RECT frame = GetClientArea();

  // The size here must match the window dimensions to avoid unnecessary surface
  // creation / destruction in the startup path.
  flutter_controller_ = std::make_unique<flutter::FlutterViewController>(
      frame.right - frame.left, frame.bottom - frame.top, project_);
  // Ensure that basic setup of the controller was successful.
  if (!flutter_controller_->engine() || !flutter_controller_->view()) {
    return false;
  }
  RegisterPlugins(flutter_controller_->engine());
  HWND view = flutter_controller_->view()->GetNativeWindow();
  SetChildContent(view);
  SetWindowSubclass(view, ViewProc, 1, 0);
  taskbar_controls_ = std::make_unique<TaskbarControls>(GetHandle());
  media_session_ = std::make_unique<WindowsMediaSession>(
      GetHandle(), flutter_controller_->engine()->messenger(),
      [this](const MediaPlaybackState& state) { OnPlaybackStateChanged(state); });
  notifications_ = std::make_unique<WindowsNotifications>(
      flutter_controller_->engine()->messenger());
  web_sign_in_ = std::make_unique<WebSignInHost>(
      flutter_controller_->engine()->messenger(), GetHandle());

  window_channel_ =
      std::make_unique<flutter::MethodChannel<flutter::EncodableValue>>(
          flutter_controller_->engine()->messenger(), "yesplaymusic/window",
          &flutter::StandardMethodCodec::GetInstance());
  window_channel_->SetMethodCallHandler(
      [this](const flutter::MethodCall<flutter::EncodableValue>& call,
             std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>>
                 result) {
        HWND hwnd = GetHandle();
        const std::string& method = call.method_name();
        if (method == "startDrag") {
          // Hands the drag to Windows, which also does Aero Snap.
          ReleaseCapture();
          SendMessage(hwnd, WM_SYSCOMMAND, SC_MOVE | HTCAPTION, 0);
        } else if (method == "zoom") {
          ShowWindow(hwnd, IsZoomed(hwnd) ? SW_RESTORE : SW_MAXIMIZE);
        } else if (method == "minimize") {
          ShowWindow(hwnd, SW_MINIMIZE);
        } else if (method == "close") {
          // Same path as Alt+F4, so minimize-to-tray etc. still apply.
          PostMessage(hwnd, WM_CLOSE, 0, 0);
        } else if (method == "prefs") {
          if (const auto* args =
                  std::get_if<flutter::EncodableMap>(call.arguments())) {
            AssignString(*args, "show", tray_show_label_);
            AssignString(*args, "quit", tray_quit_label_);
            AssignString(*args, "play", tray_play_label_);
            AssignString(*args, "pause", tray_pause_label_);
            AssignString(*args, "prev", tray_prev_label_);
            AssignString(*args, "next", tray_next_label_);
            AssignString(*args, "like", tray_like_label_);
            AssignString(*args, "unlike", tray_unlike_label_);
            AssignString(*args, "shuffle", tray_shuffle_label_);
            AssignString(*args, "repeat", tray_repeat_label_);
            AssignString(*args, "repeatOne", tray_repeat_one_label_);
            if (taskbar_controls_) {
              taskbar_controls_->UpdateLabels(TaskbarLabels{
                  tray_prev_label_, tray_play_label_, tray_pause_label_,
                  tray_next_label_, tray_like_label_, tray_unlike_label_,
              });
            }
            const auto* keep = Lookup(*args, "keepRunning");
            const auto* on = keep ? std::get_if<bool>(keep) : nullptr;
            SetKeepRunning(on && *on);
          }
        } else if (method == "state") {
          result->Success(flutter::EncodableValue(flutter::EncodableMap{
              {flutter::EncodableValue("maximized"),
               flutter::EncodableValue(maximized_)},
              {flutter::EncodableValue("active"),
               flutter::EncodableValue(active_)},
          }));
          return;
        } else {
          result->NotImplemented();
          return;
        }
        result->Success();
      });

  hotkey_channel_ =
      std::make_unique<flutter::MethodChannel<flutter::EncodableValue>>(
          flutter_controller_->engine()->messenger(), "yesplaymusic/hotkeys",
          &flutter::StandardMethodCodec::GetInstance());
  hotkey_channel_->SetMethodCallHandler(
      [this](const flutter::MethodCall<flutter::EncodableValue>& call,
             std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>>
                 result) {
        const std::string& method = call.method_name();
        if (method == "register") {
          bool enabled = false;
          flutter::EncodableList bindings;
          if (const auto* args =
                  std::get_if<flutter::EncodableMap>(call.arguments())) {
            if (const auto* e = Lookup(*args, "enabled")) {
              if (const auto* b = std::get_if<bool>(e)) enabled = *b;
            }
            if (const auto* list = Lookup(*args, "bindings")) {
              if (const auto* items =
                      std::get_if<flutter::EncodableList>(list)) {
                bindings = *items;
              }
            }
          }
          auto failed = RegisterGlobalHotkeys(enabled, bindings);
          result->Success(flutter::EncodableValue(failed));
        } else if (method == "unregisterAll") {
          UnregisterAllHotkeys();
          result->Success();
        } else {
          result->NotImplemented();
        }
      });

  // Recalculate the frame now that WM_NCCALCSIZE drops the title bar.
  SetWindowPos(GetHandle(), nullptr, 0, 0, 0, 0,
               SWP_NOMOVE | SWP_NOSIZE | SWP_NOZORDER | SWP_FRAMECHANGED);

  flutter_controller_->engine()->SetNextFrameCallback([&]() {
    this->Show();
  });

  // Flutter can complete the first frame before the "show window" callback is
  // registered. The following call ensures a frame is pending to ensure the
  // window is shown. It is a no-op if the first frame hasn't completed yet.
  flutter_controller_->ForceRedraw();

  return true;
}

void FlutterWindow::SendWindowState(bool active) {
  HWND hwnd = GetHandle();
  if (!window_channel_ || !hwnd) return;
  const bool maximized = IsZoomed(hwnd) != 0;
  if (maximized == maximized_ && active == active_) return;
  maximized_ = maximized;
  active_ = active;
  window_channel_->InvokeMethod(
      "state", std::make_unique<flutter::EncodableValue>(flutter::EncodableMap{
                   {flutter::EncodableValue("maximized"),
                    flutter::EncodableValue(maximized_)},
                   {flutter::EncodableValue("active"),
                    flutter::EncodableValue(active_)},
               }));
}

void FlutterWindow::OnPlaybackStateChanged(const MediaPlaybackState& state) {
  playback_state_ = state;
  UpdateTrayTooltip();
  if (taskbar_controls_) {
    taskbar_controls_->UpdateState(state);
  }
}

void FlutterWindow::SetKeepRunning(bool keep_running) {
  const bool was = keep_running_;
  keep_running_ = keep_running;
  if (keep_running_) {
    AddTrayIcon();
  } else if (was) {
    RemoveTrayIcon();
    // The tray icon was the only way back to a hidden window.
    HWND hwnd = GetHandle();
    if (hwnd && !IsWindowVisible(hwnd)) RestoreWindow();
  }
}

void FlutterWindow::AddTrayIcon() {
  HWND hwnd = GetHandle();
  if (tray_added_ || !hwnd) return;
  tray_tip_ = FormatTrackText(playback_state_, 127);
  NOTIFYICONDATA nid = {sizeof(nid)};
  nid.hWnd = hwnd;
  nid.uID = kTrayId;
  nid.uFlags = NIF_ICON | NIF_MESSAGE | NIF_TIP | NIF_SHOWTIP;
  nid.uCallbackMessage = kTrayMessage;
  nid.hIcon = static_cast<HICON>(
      LoadImage(GetModuleHandle(nullptr), MAKEINTRESOURCE(IDI_APP_ICON),
                IMAGE_ICON, GetSystemMetrics(SM_CXSMICON),
                GetSystemMetrics(SM_CYSMICON), LR_SHARED));
  wcsncpy_s(nid.szTip, tray_tip_.c_str(), _TRUNCATE);
  if (!Shell_NotifyIcon(NIM_ADD, &nid)) return;
  nid.uVersion = NOTIFYICON_VERSION_4;
  Shell_NotifyIcon(NIM_SETVERSION, &nid);
  tray_added_ = true;
}

void FlutterWindow::RemoveTrayIcon() {
  HWND hwnd = GetHandle();
  if (!tray_added_ || !hwnd) return;
  NOTIFYICONDATA nid = {sizeof(nid)};
  nid.hWnd = hwnd;
  nid.uID = kTrayId;
  Shell_NotifyIcon(NIM_DELETE, &nid);
  tray_added_ = false;
}

void FlutterWindow::UpdateTrayTooltip() {
  const std::wstring next = FormatTrackText(playback_state_, 127);
  if (next == tray_tip_) return;
  tray_tip_ = next;
  HWND hwnd = GetHandle();
  if (!tray_added_ || !hwnd) return;
  NOTIFYICONDATA nid = {sizeof(nid)};
  nid.hWnd = hwnd;
  nid.uID = kTrayId;
  nid.uFlags = NIF_TIP | NIF_SHOWTIP;
  wcsncpy_s(nid.szTip, tray_tip_.c_str(), _TRUNCATE);
  Shell_NotifyIcon(NIM_MODIFY, &nid);
}

void FlutterWindow::RestoreWindow() {
  HWND hwnd = GetHandle();
  if (!hwnd) return;
  if (!IsWindowVisible(hwnd)) ShowWindow(hwnd, SW_SHOW);
  if (IsIconic(hwnd)) ShowWindow(hwnd, SW_RESTORE);
  SetForegroundWindow(hwnd);
}

void FlutterWindow::ShowTrayMenu(POINT at) {
  HWND hwnd = GetHandle();
  HMENU menu = CreatePopupMenu();
  if (!menu) return;
  enum : UINT {
    kPlayPause = 1,
    kPrev = 2,
    kNext = 3,
    kLike = 4,
    kShuffle = 5,
    kRepeat = 6,
    kShow = 7,
    kQuit = 8,
  };
  if (playback_state_.active) {
    if (!playback_state_.title.empty()) {
      const std::wstring header =
          EscapeMenuText(FormatTrackText(playback_state_, 64));
      AppendMenu(menu, MF_STRING | MF_DISABLED | MF_GRAYED, 0, header.c_str());
      AppendMenu(menu, MF_SEPARATOR, 0, nullptr);
    }
    AppendMenu(menu, MF_STRING, kPlayPause,
               (playback_state_.playing ? tray_pause_label_ : tray_play_label_)
                   .c_str());
    AppendMenu(menu, MF_STRING, kPrev, tray_prev_label_.c_str());
    AppendMenu(menu, MF_STRING, kNext, tray_next_label_.c_str());
    AppendMenu(menu, MF_STRING, kLike,
               (playback_state_.liked ? tray_unlike_label_ : tray_like_label_)
                   .c_str());
    AppendMenu(menu, MF_SEPARATOR, 0, nullptr);
    AppendMenu(menu,
               MF_STRING | (playback_state_.shuffle ? MF_CHECKED : MF_UNCHECKED),
               kShuffle, tray_shuffle_label_.c_str());
    const std::wstring& repeat_label =
        playback_state_.repeat_mode == MediaRepeatMode::kOne &&
                !tray_repeat_one_label_.empty()
            ? tray_repeat_one_label_
            : tray_repeat_label_;
    AppendMenu(menu,
               MF_STRING | (playback_state_.repeat_mode != MediaRepeatMode::kOff
                                ? MF_CHECKED
                                : MF_UNCHECKED),
               kRepeat, repeat_label.c_str());
    AppendMenu(menu, MF_SEPARATOR, 0, nullptr);
  }
  AppendMenu(menu, MF_STRING, kShow, tray_show_label_.c_str());
  AppendMenu(menu, MF_SEPARATOR, 0, nullptr);
  AppendMenu(menu, MF_STRING, kQuit, tray_quit_label_.c_str());
  SetMenuDefaultItem(menu, kShow, FALSE);
  // Without this the menu doesn't close when clicking elsewhere.
  SetForegroundWindow(hwnd);
  const UINT cmd = TrackPopupMenu(
      menu, TPM_RETURNCMD | TPM_RIGHTBUTTON | TPM_NONOTIFY, at.x, at.y, 0,
      hwnd, nullptr);
  DestroyMenu(menu);
  PostMessage(hwnd, WM_NULL, 0, 0);
  switch (cmd) {
    case kPlayPause:
      if (media_session_) media_session_->SendCommand("toggle");
      break;
    case kPrev:
      if (media_session_) media_session_->SendCommand("previous");
      break;
    case kNext:
      if (media_session_) media_session_->SendCommand("next");
      break;
    case kLike:
      if (media_session_) media_session_->SendCommand("like");
      break;
    case kShuffle:
      if (media_session_) media_session_->SendCommand("shuffle");
      break;
    case kRepeat:
      if (media_session_) media_session_->SendCommand("repeat");
      break;
    case kShow:
      RestoreWindow();
      break;
    case kQuit:
      DestroyWindow(hwnd);
      break;
  }
}

void FlutterWindow::UnregisterAllHotkeys() {
  HWND hwnd = GetHandle();
  if (hwnd) {
    for (const auto& entry : hotkeys_) {
      UnregisterHotKey(hwnd, entry.first);
    }
  }
  hotkeys_.clear();
}

flutter::EncodableList FlutterWindow::RegisterGlobalHotkeys(
    bool enabled, const flutter::EncodableList& bindings) {
  UnregisterAllHotkeys();
  flutter::EncodableList failed;
  if (!enabled) return failed;
  HWND hwnd = GetHandle();
  if (!hwnd) return failed;

  for (const auto& item : bindings) {
    const auto* map = std::get_if<flutter::EncodableMap>(&item);
    if (!map) continue;
    const auto* id_val = Lookup(*map, "id");
    const auto* key_val = Lookup(*map, "key");
    const auto* action_id =
        id_val ? std::get_if<std::string>(id_val) : nullptr;
    const auto* key_name =
        key_val ? std::get_if<std::string>(key_val) : nullptr;
    if (!action_id || !key_name) continue;

    const UINT vk = VirtualKeyForId(*key_name);
    UINT mods = 0;
    auto flag = [&](const char* k) {
      const auto* v = Lookup(*map, k);
      const auto* b = v ? std::get_if<bool>(v) : nullptr;
      return b && *b;
    };
    if (flag("ctrl")) mods |= MOD_CONTROL;
    if (flag("alt")) mods |= MOD_ALT;
    if (flag("shift")) mods |= MOD_SHIFT;
    if (flag("meta")) mods |= MOD_WIN;

    if (vk == 0 || mods == 0) {
      failed.emplace_back(*action_id);
      continue;
    }
    if (*action_id != "volumeUp" && *action_id != "volumeDown") {
      mods |= MOD_NOREPEAT;
    }

    const int id = next_hotkey_id_++;
    if (next_hotkey_id_ > 0xBFFF) next_hotkey_id_ = 1;
    if (RegisterHotKey(hwnd, id, mods, vk)) {
      hotkeys_[id] = *action_id;
    } else {
      failed.emplace_back(*action_id);
    }
  }
  return failed;
}

void FlutterWindow::OnDestroy() {
  UnregisterAllHotkeys();
  hotkey_channel_ = nullptr;
  taskbar_controls_.reset();
  notifications_.reset();
  web_sign_in_.reset();
  media_session_.reset();
  window_channel_ = nullptr;
  if (flutter_controller_) {
    flutter_controller_ = nullptr;
  }

  Win32Window::OnDestroy();
}

LRESULT
FlutterWindow::MessageHandler(HWND hwnd, UINT const message,
                              WPARAM const wparam,
                              LPARAM const lparam) noexcept {
  if (message == WindowsMediaSession::kCommandMessage) {
    if (media_session_) media_session_->DispatchCommand();
    return 0;
  }

  // Compare only when registration succeeded: a failed registration is 0,
  // which would match WM_NULL and restore the window on every null message.
  const UINT activation_message = ypm_single_instance::ActivationMessage();
  if (activation_message != 0 && message == activation_message) {
    // A second instance asked us to surface the one real window. Cover every
    // state it can be in: visible but unfocused, minimized, or hidden to the
    // tray by close-to-tray. RestoreWindow already implements exactly this;
    // the echo result tells the second instance it may exit.
    RestoreWindow();
    return static_cast<LRESULT>(ypm_single_instance::kActivationToken);
  }

  if (taskbar_controls_ &&
      message == taskbar_controls_->TaskbarButtonCreatedMessage()) {
    taskbar_controls_->OnTaskbarButtonCreated();
    return 0;
  }

  if (message == WM_COMMAND && taskbar_controls_) {
    if (const char* cmd = taskbar_controls_->HandleCommand(wparam)) {
      if (media_session_) media_session_->SendCommand(cmd);
      return 0;
    }
  }

  if (taskbar_controls_) {
    if (message == WM_DPICHANGED) {
      taskbar_controls_->OnThemeOrDpiChanged(HIWORD(wparam));
    } else if (message == WM_THEMECHANGED ||
               (message == WM_SETTINGCHANGE && lparam &&
                std::wcscmp(reinterpret_cast<const wchar_t*>(lparam),
                            L"ImmersiveColorSet") == 0)) {
      taskbar_controls_->OnThemeOrDpiChanged();
    }
  }

  // Flutter may request an application exit when its last window receives
  // WM_CLOSE. Intercept it first when the tray owns the window lifetime.
  if (message == WM_CLOSE && keep_running_ && tray_added_) {
    ShowWindow(hwnd, SW_HIDE);
    return 0;
  }

  // Give Flutter, including plugins, an opportunity to handle window messages.
  if (flutter_controller_) {
    std::optional<LRESULT> result =
        flutter_controller_->HandleTopLevelWindowProc(hwnd, message, wparam,
                                                      lparam);
    if (result) {
      return *result;
    }
  }

  if (message == kTaskbarCreated && tray_added_) {
    tray_added_ = false;
    AddTrayIcon();
    return 0;
  }

  switch (message) {
    case kTrayMessage:
      switch (LOWORD(lparam)) {
        case NIN_SELECT:
        case NIN_KEYSELECT:
          RestoreWindow();
          break;
        case WM_CONTEXTMENU:
          ShowTrayMenu({GET_X_LPARAM(wparam), GET_Y_LPARAM(wparam)});
          break;
      }
      return 0;
    case WM_HOTKEY: {
      auto it = hotkeys_.find(static_cast<int>(wparam));
      if (it != hotkeys_.end() && hotkey_channel_) {
        if (it->second == "search") {
          RestoreWindow();
        }
        hotkey_channel_->InvokeMethod(
            "trigger", std::make_unique<flutter::EncodableValue>(it->second));
        return 0;
      }
      break;
    }
    case WM_DESTROY:
      // Quitting, from the tray or with the window closed: still the frame it
      // had when visible, unless it was minimized or maximized.
      KillTimer(hwnd, kSaveFrameTimer);
      SaveWindowFrame(hwnd);
      UnregisterAllHotkeys();
      RemoveTrayIcon();
      // SetPropW entries must be removed before window destruction finishes;
      // this WM_DESTROY runs while the handle is still valid.
      ypm_single_instance::UnmarkInstanceWindow(hwnd);
      break;
    case WM_MOVE:
    case WM_EXITSIZEMOVE:
      // Restarts the timer; SaveWindowFrame skips minimized and maximized.
      SetTimer(hwnd, kSaveFrameTimer, kSaveFrameDelayMs, nullptr);
      break;
    case WM_TIMER:
      if (wparam == kSaveFrameTimer) {
        KillTimer(hwnd, kSaveFrameTimer);
        SaveWindowFrame(hwnd);
        return 0;
      }
      break;
    case WM_NCCALCSIZE: {
      // Drop the title bar but keep the frame on the other three sides, so the
      // window keeps its resize edges, shadow and rounded corners.
      if (!wparam) break;
      auto* params = reinterpret_cast<NCCALCSIZE_PARAMS*>(lparam);
      const LONG top = params->rgrc[0].top;
      DefWindowProc(hwnd, message, wparam, lparam);
      params->rgrc[0].top = top;
      // A maximized window hangs over the screen edge by its frame.
      if (IsZoomed(hwnd)) params->rgrc[0].top += FrameThickness(hwnd);
      return 0;
    }
    case WM_NCHITTEST: {
      LRESULT hit = DefWindowProc(hwnd, message, wparam, lparam);
      if (hit != HTCLIENT || IsZoomed(hwnd)) return hit;
      POINT pt{GET_X_LPARAM(lparam), GET_Y_LPARAM(lparam)};
      ScreenToClient(hwnd, &pt);
      const int frame = FrameThickness(hwnd);
      if (pt.y >= frame) return hit;
      RECT rc;
      GetClientRect(hwnd, &rc);
      if (pt.x < frame) return HTTOPLEFT;
      if (pt.x >= rc.right - frame) return HTTOPRIGHT;
      return HTTOP;
    }
    case WM_SIZE:
      SendWindowState(active_);
      SetTimer(hwnd, kSaveFrameTimer, kSaveFrameDelayMs, nullptr);
      break;
    case WM_ACTIVATE:
      SendWindowState(LOWORD(wparam) != WA_INACTIVE);
      break;
    case WM_FONTCHANGE:
      flutter_controller_->engine()->ReloadSystemFonts();
      break;
    case WM_GETMINMAXINFO: {
      // 界面至少要 1280 × 800（逻辑像素），按窗口所在屏幕的缩放换算
      const UINT dpi = FlutterDesktopGetDpiForMonitor(
          MonitorFromWindow(hwnd, MONITOR_DEFAULTTONEAREST));
      auto* info = reinterpret_cast<MINMAXINFO*>(lparam);
      info->ptMinTrackSize.x = MulDiv(1280, dpi, 96);
      info->ptMinTrackSize.y = MulDiv(800, dpi, 96);
      return 0;
    }
  }

  return Win32Window::MessageHandler(hwnd, message, wparam, lparam);
}
