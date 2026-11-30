#include "web_sign_in.h"
#include "web_sign_in_profile.h"

#include <flutter/standard_method_codec.h>

#include <objbase.h>

#include <WebView2.h>
#include <wrl.h>

#include <algorithm>
#include <cstdint>
#include <cstring>
#include <cwchar>
#include <cwctype>
#include <filesystem>
#include <process.h>
#include <set>
#include <string>
#include <utility>
#include <vector>

using Microsoft::WRL::Callback;
using Microsoft::WRL::ComPtr;

namespace {

constexpr wchar_t kWindowClassName[] = L"YesPlayMusicWebSignIn";
constexpr UINT_PTR kCookiePollTimer = 1;
constexpr UINT kCookiePollDelayMs = 350;

std::wstring Utf16FromUtf8(const std::string& value) {
  if (value.empty()) return std::wstring();
  const int length = MultiByteToWideChar(
      CP_UTF8, MB_ERR_INVALID_CHARS, value.data(),
      static_cast<int>(value.size()), nullptr, 0);
  if (length <= 0) return std::wstring();
  std::wstring result(static_cast<size_t>(length), L'\0');
  MultiByteToWideChar(CP_UTF8, MB_ERR_INVALID_CHARS, value.data(),
                      static_cast<int>(value.size()), result.data(), length);
  return result;
}

std::string Utf8FromUtf16(const wchar_t* value) {
  if (value == nullptr || *value == L'\0') return std::string();
  const int length = WideCharToMultiByte(CP_UTF8, 0, value, -1, nullptr, 0,
                                         nullptr, nullptr);
  if (length <= 1) return std::string();
  std::string result(static_cast<size_t>(length), '\0');
  WideCharToMultiByte(CP_UTF8, 0, value, -1, result.data(), length, nullptr,
                      nullptr);
  result.resize(static_cast<size_t>(length - 1));
  return result;
}

const flutter::EncodableValue* Lookup(const flutter::EncodableMap& map,
                                      const char* key) {
  const auto it = map.find(flutter::EncodableValue(key));
  return it == map.end() ? nullptr : &it->second;
}

bool LookupString(const flutter::EncodableMap& map, const char* key,
                  std::string* out) {
  const auto* value = Lookup(map, key);
  const auto* text = value == nullptr ? nullptr : std::get_if<std::string>(value);
  if (text == nullptr) return false;
  *out = *text;
  return true;
}

bool HasScheme(const std::wstring& url, const wchar_t* scheme) {
  const size_t length = wcslen(scheme);
  if (url.size() < length) return false;
  for (size_t i = 0; i < length; i++) {
    if (towlower(url[i]) != scheme[i]) return false;
  }
  return true;
}

bool IsHttpUrl(const std::wstring& url) {
  return HasScheme(url, L"https://") || HasScheme(url, L"http://");
}

constexpr char kOwnershipMarkerContents[] =
    "YesPlayMusic host.webSignIn temporary profile\n";
constexpr DWORD kUserDataCleanupInitialDelayMs = 250;
constexpr DWORD kUserDataCleanupRetryDelayMs = 500;
constexpr int kUserDataCleanupAttempts = 20;

bool IsOrdinaryDirectory(const std::wstring& path) {
  const DWORD attributes = GetFileAttributesW(path.c_str());
  return attributes != INVALID_FILE_ATTRIBUTES &&
         (attributes & FILE_ATTRIBUTE_DIRECTORY) != 0 &&
         (attributes & FILE_ATTRIBUTE_REPARSE_POINT) == 0;
}

bool IsOrdinaryFile(const std::wstring& path) {
  const DWORD attributes = GetFileAttributesW(path.c_str());
  return attributes != INVALID_FILE_ATTRIBUTES &&
         (attributes & FILE_ATTRIBUTE_DIRECTORY) == 0 &&
         (attributes & FILE_ATTRIBUTE_REPARSE_POINT) == 0;
}

bool WriteOwnershipMarker(const std::wstring& directory) {
  const std::wstring marker =
      ypm_web_sign_in_profile::OwnershipMarkerPath(directory);
  HANDLE file = CreateFileW(marker.c_str(), GENERIC_WRITE, 0, nullptr,
                            CREATE_NEW, FILE_ATTRIBUTE_HIDDEN, nullptr);
  if (file == INVALID_HANDLE_VALUE) return false;

  constexpr DWORD length =
      static_cast<DWORD>(sizeof(kOwnershipMarkerContents) - 1);
  DWORD written = 0;
  const BOOL ok = WriteFile(file, kOwnershipMarkerContents, length, &written,
                            nullptr) &&
                  written == length;
  CloseHandle(file);
  if (!ok) DeleteFileW(marker.c_str());
  return ok == TRUE;
}

bool HasOwnershipMarker(const std::wstring& directory) {
  const std::wstring marker =
      ypm_web_sign_in_profile::OwnershipMarkerPath(directory);
  if (!IsOrdinaryFile(marker)) return false;

  HANDLE file = CreateFileW(marker.c_str(), GENERIC_READ,
                            FILE_SHARE_READ | FILE_SHARE_WRITE |
                                FILE_SHARE_DELETE,
                            nullptr, OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL,
                            nullptr);
  if (file == INVALID_HANDLE_VALUE) return false;

  LARGE_INTEGER size = {};
  constexpr DWORD length =
      static_cast<DWORD>(sizeof(kOwnershipMarkerContents) - 1);
  char contents[length] = {};
  DWORD read = 0;
  const bool ok = GetFileSizeEx(file, &size) &&
                  size.QuadPart == static_cast<LONGLONG>(length) &&
                  ReadFile(file, contents, length, &read, nullptr) &&
                  read == length &&
                  std::memcmp(contents, kOwnershipMarkerContents, length) == 0;
  CloseHandle(file);
  return ok;
}

bool DeleteOwnershipMarker(const std::wstring& directory) {
  const std::wstring marker =
      ypm_web_sign_in_profile::OwnershipMarkerPath(directory);
  if (DeleteFileW(marker.c_str())) return true;
  const DWORD error = GetLastError();
  return error == ERROR_FILE_NOT_FOUND || error == ERROR_PATH_NOT_FOUND;
}

// Deletes only the exact generated directory shape, only when it is still an
// ordinary directory, and only when the sibling app-owned marker validates.
// The marker is outside the tree so partial deletion cannot remove the proof
// needed by a later retry. Same-user attackers can still replace filesystem
// entries in %TEMP%; this is defense against accidental wrong-target deletion,
// not a security boundary against the owning user.
bool RemoveOwnedUserDataTree(const std::wstring& path) {
  if (path.empty()) return true;
  const std::filesystem::path directory(path);
  std::uint32_t parsed_pid = 0;
  if (!ypm_web_sign_in_profile::ParseUserDataDirName(
          directory.filename().wstring(), &parsed_pid)) {
    return false;
  }

  std::error_code exists_error;
  bool exists = std::filesystem::exists(directory, exists_error);
  if (exists_error) return false;
  if (!exists) return DeleteOwnershipMarker(path);
  if (!IsOrdinaryDirectory(path) || !HasOwnershipMarker(path)) return false;

  std::error_code remove_error;
  std::filesystem::remove_all(directory, remove_error);
  if (remove_error) return false;

  exists_error.clear();
  exists = std::filesystem::exists(directory, exists_error);
  if (exists_error || exists) return false;
  return DeleteOwnershipMarker(path);
}

unsigned __stdcall UserDataCleanupThread(void* parameter) {
  std::unique_ptr<std::wstring> path(static_cast<std::wstring*>(parameter));
  Sleep(kUserDataCleanupInitialDelayMs);
  for (int attempt = 0; attempt < kUserDataCleanupAttempts; attempt++) {
    if (RemoveOwnedUserDataTree(*path)) break;
    if (attempt + 1 < kUserDataCleanupAttempts) {
      Sleep(kUserDataCleanupRetryDelayMs);
    }
  }
  return 0;
}

// Close() is asynchronous inside the WebView2 runtime. A bounded worker retry
// gives the browser processes time to release profile files without blocking
// the UI thread or deleting the directory while creation callbacks are still
// pending. Residue is swept on a later sign-in only after its creator process
// has exited.
void StartDelayedUserDataCleanup(const std::wstring& path) {
  std::wstring* copy = new std::wstring(path);
  const std::uintptr_t thread = _beginthreadex(nullptr, 0, UserDataCleanupThread,
                                               copy, 0, nullptr);
  if (thread == 0) {
    delete copy;
    return;
  }
  CloseHandle(reinterpret_cast<HANDLE>(thread));
}

bool CreateOwnedUserDataDir(const std::wstring& path) {
  if (!CreateDirectoryW(path.c_str(), nullptr)) return false;
  if (WriteOwnershipMarker(path)) return true;

  if (IsOrdinaryDirectory(path)) {
    std::error_code error;
    std::filesystem::remove_all(std::filesystem::path(path), error);
  }
  return false;
}

bool ProcessExists(DWORD pid) {
  if (pid == GetCurrentProcessId()) return true;
  HANDLE process = OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION, FALSE, pid);
  if (process != nullptr) {
    CloseHandle(process);
    return true;
  }
  return GetLastError() == ERROR_ACCESS_DENIED;
}

// User-data folders are named websignin-<pid>-<guid>. Sweeping validates the
// complete name, requires an ordinary non-reparse directory and the validated
// app-owned marker, and then removes only folders whose creator process is
// gone. Same-process residue is left alone: a settled earlier request can still
// have asynchronous WebView2 teardown or creation callbacks in flight, so it
// cannot be distinguished safely from an active current-process profile.
void CleanupStaleUserDataDirs() {
  wchar_t temp_buffer[MAX_PATH] = {};
  const DWORD length = GetTempPathW(MAX_PATH, temp_buffer);
  if (length == 0 || length >= MAX_PATH) return;

  std::vector<std::wstring> candidates;
  std::error_code error;
  std::filesystem::directory_iterator entries(
      std::filesystem::path(temp_buffer), error);
  const std::filesystem::directory_iterator end;
  while (!error && entries != end) {
    const std::filesystem::path path = entries->path();
    const std::wstring name = path.filename().wstring();
    std::uint32_t pid = 0;
    if (ypm_web_sign_in_profile::ParseUserDataDirName(name, &pid) &&
        !ProcessExists(pid) && IsOrdinaryDirectory(path.wstring()) &&
        HasOwnershipMarker(path.wstring())) {
      candidates.push_back(path.wstring());
    }
    entries.increment(error);
  }

  for (const std::wstring& path : candidates) {
    RemoveOwnedUserDataTree(path);
  }
}

std::wstring UniqueUserDataDir() {
  wchar_t temp_buffer[MAX_PATH] = {};
  const DWORD length = GetTempPathW(MAX_PATH, temp_buffer);
  if (length == 0 || length >= MAX_PATH) return std::wstring();

  GUID guid = {};
  if (FAILED(CoCreateGuid(&guid))) return std::wstring();
  wchar_t guid_text[40] = {};
  if (StringFromGUID2(guid, guid_text, 40) == 0) {
    return std::wstring();
  }

  std::wstring path(temp_buffer);
  if (!path.empty() && path.back() != L'\\') path.push_back(L'\\');
  path += L"websignin-" + std::to_wstring(GetCurrentProcessId()) + L"-" + guid_text;
  return path;
}

std::string ReadCookieString(ICoreWebView2Cookie* cookie, bool name) {
  LPWSTR raw = nullptr;
  const HRESULT hr = name ? cookie->get_Name(&raw) : cookie->get_Value(&raw);
  if (FAILED(hr) || raw == nullptr) return std::string();
  std::string result = Utf8FromUtf16(raw);
  CoTaskMemFree(raw);
  return result;
}

bool RegisterSignInWindowClass(HINSTANCE instance);

}  // namespace

class WebSignInSession : public std::enable_shared_from_this<WebSignInSession> {
 public:
  WebSignInSession(
      HWND parent_window, std::wstring url, std::wstring cookies_of,
      std::set<std::wstring> until, std::wstring user_agent,
      std::wstring title,
      std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result)
      : parent_window_(parent_window),
        url_(std::move(url)),
        cookies_of_(std::move(cookies_of)),
        until_(std::move(until)),
        user_agent_(std::move(user_agent)),
        title_(std::move(title)),
        result_(std::move(result)) {}

  ~WebSignInSession() { Cancel(); }

  static LRESULT CALLBACK WindowProc(HWND hwnd, UINT message, WPARAM wparam,
                                     LPARAM lparam) {
    if (message == WM_NCCREATE) {
      const auto* create = reinterpret_cast<CREATESTRUCTW*>(lparam);
      SetWindowLongPtrW(hwnd, GWLP_USERDATA,
                        reinterpret_cast<LONG_PTR>(create->lpCreateParams));
      return DefWindowProcW(hwnd, message, wparam, lparam);
    }
    auto* session = reinterpret_cast<WebSignInSession*>(
        GetWindowLongPtrW(hwnd, GWLP_USERDATA));
    if (session == nullptr) {
      return DefWindowProcW(hwnd, message, wparam, lparam);
    }

    switch (message) {
      case WM_SIZE:
        session->ResizeWebView();
        return 0;
      case WM_TIMER:
        if (wparam == kCookiePollTimer) {
          session->CheckCookies();
          return 0;
        }
        break;
      case WM_CLOSE:
        session->Cancel();
        return 0;
      case WM_DESTROY:
        session->HandleWindowDestroyed();
        return 0;
    }
    return DefWindowProcW(hwnd, message, wparam, lparam);
  }

  bool settled() const { return settled_; }

  void Start() {
    LPWSTR version = nullptr;
    const HRESULT version_hr =
        GetAvailableCoreWebView2BrowserVersionString(nullptr, &version);
    const bool runtime_available = SUCCEEDED(version_hr) && version != nullptr;
    if (version != nullptr) CoTaskMemFree(version);
    if (!runtime_available) {
      FinishError("webview2_unavailable",
                  "WebView2 Runtime is required for web sign-in");
      return;
    }

    CleanupStaleUserDataDirs();
    user_data_dir_ = UniqueUserDataDir();
    if (user_data_dir_.empty()) {
      FinishError("webview2_error", "could not create an isolated WebView2 profile");
      return;
    }
    if (!CreateOwnedUserDataDir(user_data_dir_)) {
      FinishError("webview2_error", "could not create an isolated WebView2 profile");
      return;
    }

    if (!CreateSignInWindow()) {
      FinishError("window_error", "could not create the sign-in window");
      return;
    }

    std::shared_ptr<WebSignInSession> self = shared_from_this();
    auto handler = Callback<ICoreWebView2CreateCoreWebView2EnvironmentCompletedHandler>(
        [self](HRESULT result, ICoreWebView2Environment* environment) -> HRESULT {
          self->OnEnvironmentReady(result, environment);
          return S_OK;
        });
    ++pending_webview2_operations_;
    const HRESULT hr = CreateCoreWebView2EnvironmentWithOptions(
        nullptr, user_data_dir_.c_str(), nullptr, handler.Get());
    if (FAILED(hr)) {
      if (pending_webview2_operations_ > 0) --pending_webview2_operations_;
      FinishError("webview2_unavailable",
                  "WebView2 Runtime could not be started; install or update WebView2 Runtime");
    }
  }

  void Focus() {
    if (window_ != nullptr) {
      if (IsIconic(window_)) ShowWindow(window_, SW_RESTORE);
      SetForegroundWindow(window_);
    }
  }

  void Cancel() {
    FinishError("cancelled", "the sign-in window was closed");
  }

 private:
  bool CreateSignInWindow() {
    HINSTANCE instance = GetModuleHandleW(nullptr);
    if (!RegisterSignInWindowClass(instance)) return false;

    const UINT dpi = parent_window_ != nullptr ? GetDpiForWindow(parent_window_) : 96;
    const int width = MulDiv(480, dpi, 96);
    const int height = MulDiv(700, dpi, 96);
    int x = CW_USEDEFAULT;
    int y = CW_USEDEFAULT;
    if (parent_window_ != nullptr) {
      RECT parent = {};
      if (GetWindowRect(parent_window_, &parent)) {
        x = parent.left + ((parent.right - parent.left) - width) / 2;
        y = parent.top + ((parent.bottom - parent.top) - height) / 2;
      }
    }

    std::wstring title = title_.empty() ? L"登录" : L"登录 " + title_;
    window_ = CreateWindowExW(
        0, kWindowClassName, title.c_str(),
        WS_OVERLAPPED | WS_CAPTION | WS_SYSMENU | WS_THICKFRAME, x, y, width,
        height, parent_window_, nullptr, instance, this);
    if (window_ == nullptr) return false;
    ShowWindow(window_, SW_SHOW);
    UpdateWindow(window_);
    return true;
  }

  void OnEnvironmentReady(HRESULT result, ICoreWebView2Environment* environment) {
    if (pending_webview2_operations_ > 0) --pending_webview2_operations_;
    if (settled_) {
      MaybeScheduleUserDataCleanup();
      return;
    }
    if (FAILED(result) || environment == nullptr) {
      FinishError("webview2_unavailable",
                  "WebView2 Runtime could not be started; install or update WebView2 Runtime");
      return;
    }
    environment_ = environment;

    ComPtr<ICoreWebView2Environment10> environment10;
    if (FAILED(environment_->QueryInterface(IID_PPV_ARGS(&environment10))) ||
        environment10 == nullptr) {
      FinishError("webview2_unavailable",
                  "WebView2 Runtime is too old for isolated InPrivate sign-in; update WebView2 Runtime");
      return;
    }

    ComPtr<ICoreWebView2ControllerOptions> options;
    if (FAILED(environment10->CreateCoreWebView2ControllerOptions(&options)) ||
        options == nullptr || FAILED(options->put_IsInPrivateModeEnabled(TRUE))) {
      FinishError("webview2_unavailable",
                  "WebView2 Runtime is too old for isolated InPrivate sign-in; update WebView2 Runtime");
      return;
    }

    std::shared_ptr<WebSignInSession> self = shared_from_this();
    auto handler = Callback<ICoreWebView2CreateCoreWebView2ControllerCompletedHandler>(
        [self](HRESULT result, ICoreWebView2Controller* controller) -> HRESULT {
          self->OnControllerReady(result, controller);
          return S_OK;
        });
    ++pending_webview2_operations_;
    if (FAILED(environment10->CreateCoreWebView2ControllerWithOptions(
            window_, options.Get(), handler.Get()))) {
      if (pending_webview2_operations_ > 0) --pending_webview2_operations_;
      FinishError("webview2_error", "could not create the WebView2 sign-in browser");
    }
  }

  void OnControllerReady(HRESULT result, ICoreWebView2Controller* controller) {
    if (pending_webview2_operations_ > 0) --pending_webview2_operations_;
    if (controller != nullptr && settled_) {
      controller->Close();
      MaybeScheduleUserDataCleanup();
      return;
    }
    if (settled_) {
      MaybeScheduleUserDataCleanup();
      return;
    }
    if (FAILED(result) || controller == nullptr) {
      FinishError("webview2_error", "could not create the WebView2 sign-in browser");
      return;
    }
    controller_ = controller;
    if (FAILED(controller_->get_CoreWebView2(&webview_)) || webview_ == nullptr) {
      FinishError("webview2_error", "could not create the WebView2 sign-in browser");
      return;
    }

    if (!user_agent_.empty()) {
      ComPtr<ICoreWebView2Settings> settings;
      ComPtr<ICoreWebView2Settings2> settings2;
      if (FAILED(webview_->get_Settings(&settings)) || settings == nullptr ||
          FAILED(settings->QueryInterface(IID_PPV_ARGS(&settings2))) ||
          settings2 == nullptr ||
          FAILED(settings2->put_UserAgent(user_agent_.c_str()))) {
        FinishError("webview2_error", "could not apply the requested user agent");
        return;
      }
    }

    ComPtr<ICoreWebView2_2> webview2;
    if (FAILED(webview_->QueryInterface(IID_PPV_ARGS(&webview2))) ||
        webview2 == nullptr || FAILED(webview2->get_CookieManager(&cookies_)) ||
        cookies_ == nullptr) {
      FinishError("webview2_unavailable",
                  "WebView2 Runtime is too old for cookie-based sign-in; update WebView2 Runtime");
      return;
    }

    std::weak_ptr<WebSignInSession> weak = shared_from_this();
    navigation_handler_ = Callback<ICoreWebView2NavigationCompletedEventHandler>(
        [weak](ICoreWebView2*, ICoreWebView2NavigationCompletedEventArgs* args) -> HRESULT {
          if (std::shared_ptr<WebSignInSession> self = weak.lock()) {
            BOOL success = TRUE;
            COREWEBVIEW2_WEB_ERROR_STATUS status =
                COREWEBVIEW2_WEB_ERROR_STATUS_UNKNOWN;
            if (args != nullptr && SUCCEEDED(args->get_IsSuccess(&success)) &&
                !success) {
              if (FAILED(args->get_WebErrorStatus(&status)) ||
                  status != COREWEBVIEW2_WEB_ERROR_STATUS_OPERATION_CANCELED) {
                self->FinishError("navigation_error",
                                  "could not load the sign-in page");
              }
            } else {
              self->CheckCookies();
            }
          }
          return S_OK;
        });
    if (FAILED(webview_->add_NavigationCompleted(navigation_handler_.Get(),
                                                 &navigation_token_))) {
      FinishError("webview2_error", "could not monitor the sign-in navigation");
      return;
    }

    ResizeWebView();
    if (window_ == nullptr ||
        SetTimer(window_, kCookiePollTimer, kCookiePollDelayMs, nullptr) == 0) {
      FinishError("webview2_error", "could not monitor the sign-in cookies");
      return;
    }
    if (FAILED(webview_->Navigate(url_.c_str()))) {
      FinishError("webview2_error", "could not open the sign-in page");
    }
  }

  void ResizeWebView() {
    if (window_ == nullptr || controller_ == nullptr) return;
    RECT bounds = {};
    GetClientRect(window_, &bounds);
    controller_->put_Bounds(bounds);
  }

  void CheckCookies() {
    if (settled_ || checking_cookies_ || cookies_ == nullptr) return;
    checking_cookies_ = true;
    std::shared_ptr<WebSignInSession> self = shared_from_this();
    auto handler = Callback<ICoreWebView2GetCookiesCompletedHandler>(
        [self](HRESULT result, ICoreWebView2CookieList* cookies) -> HRESULT {
          self->checking_cookies_ = false;
          self->OnCookies(result, cookies);
          return S_OK;
        });
    if (FAILED(cookies_->GetCookies(cookies_of_.c_str(), handler.Get()))) {
      checking_cookies_ = false;
    }
  }

  void OnCookies(HRESULT result, ICoreWebView2CookieList* cookies) {
    if (settled_ || FAILED(result) || cookies == nullptr) return;
    UINT32 count = 0;
    if (FAILED(cookies->get_Count(&count))) return;

    std::set<std::wstring> names;
    std::string header;
    for (UINT32 i = 0; i < count; i++) {
      ComPtr<ICoreWebView2Cookie> cookie;
      if (FAILED(cookies->GetValueAtIndex(i, &cookie)) || cookie == nullptr) {
        continue;
      }
      LPWSTR raw_name = nullptr;
      if (FAILED(cookie->get_Name(&raw_name)) || raw_name == nullptr) continue;
      names.insert(raw_name);
      const std::string name = Utf8FromUtf16(raw_name);
      CoTaskMemFree(raw_name);
      const std::string value = ReadCookieString(cookie.Get(), false);
      if (!header.empty()) header += "; ";
      header += name + "=" + value;
    }

    bool complete = true;
    for (const std::wstring& name : until_) {
      if (names.find(name) == names.end()) {
        complete = false;
        break;
      }
    }
    if (complete) FinishSuccess(header);
  }

  void FinishSuccess(const std::string& cookie) {
    if (settled_) return;
    settled_ = true;
    if (result_ != nullptr) {
      result_->Success(flutter::EncodableValue(cookie));
      result_.reset();
    }
    Shutdown();
  }

  void FinishError(const std::string& code, const std::string& message) {
    if (settled_) return;
    settled_ = true;
    if (result_ != nullptr) {
      result_->Error(code, message);
      result_.reset();
    }
    Shutdown();
  }

  void Shutdown() {
    if (window_ != nullptr) {
      KillTimer(window_, kCookiePollTimer);
    }
    if (webview_ != nullptr && navigation_token_.value != 0) {
      webview_->remove_NavigationCompleted(navigation_token_);
      navigation_token_.value = 0;
    }
    navigation_handler_.Reset();
    checking_cookies_ = false;

    if (controller_ != nullptr) {
      controller_->Close();
    }
    cookies_.Reset();
    webview_.Reset();
    controller_.Reset();
    environment_.Reset();

    HWND window = window_;
    window_ = nullptr;
    if (window != nullptr) {
      SetWindowLongPtrW(window, GWLP_USERDATA, 0);
      DestroyWindow(window);
    }

    MaybeScheduleUserDataCleanup();
  }

  void MaybeScheduleUserDataCleanup() {
    if (!settled_ || cleanup_started_ || pending_webview2_operations_ != 0 ||
        user_data_dir_.empty()) {
      return;
    }
    cleanup_started_ = true;

    // Cleanup is intentionally delayed and bounded rather than synchronous.
    // If an asynchronous environment/controller creation callback never
    // arrives, no deletion is attempted in this run; the exact-shape,
    // marker-validated stale sweep after the creating process exits is the
    // residual best-effort path. Cookies remain in the InPrivate store either
    // way.
    StartDelayedUserDataCleanup(user_data_dir_);
  }

  void HandleWindowDestroyed() {
    window_ = nullptr;
    Cancel();
  }

  HWND parent_window_;
  std::wstring url_;
  std::wstring cookies_of_;
  std::set<std::wstring> until_;
  std::wstring user_agent_;
  std::wstring title_;
  std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result_;

  HWND window_ = nullptr;
  bool settled_ = false;
  bool checking_cookies_ = false;
  int pending_webview2_operations_ = 0;
  bool cleanup_started_ = false;
  std::wstring user_data_dir_;

  ComPtr<ICoreWebView2Environment> environment_;
  ComPtr<ICoreWebView2Controller> controller_;
  ComPtr<ICoreWebView2> webview_;
  ComPtr<ICoreWebView2CookieManager> cookies_;
  ComPtr<ICoreWebView2NavigationCompletedEventHandler> navigation_handler_;
  EventRegistrationToken navigation_token_ = {};

  friend class WebSignInHost;
};

namespace {

bool RegisterSignInWindowClass(HINSTANCE instance) {
  WNDCLASSEXW window_class = {};
  window_class.cbSize = sizeof(window_class);
  window_class.style = CS_HREDRAW | CS_VREDRAW;
  window_class.lpfnWndProc = WebSignInSession::WindowProc;
  window_class.hInstance = instance;
  window_class.hCursor = LoadCursor(nullptr, IDC_ARROW);
  window_class.hbrBackground =
      reinterpret_cast<HBRUSH>(static_cast<INT_PTR>(COLOR_WINDOW + 1));
  window_class.lpszClassName = kWindowClassName;
  return RegisterClassExW(&window_class) != 0 ||
         GetLastError() == ERROR_CLASS_ALREADY_EXISTS;
}

}  // namespace

WebSignInHost::WebSignInHost(flutter::BinaryMessenger* messenger,
                             HWND parent_window)
    : parent_window_(parent_window) {
  channel_ = std::make_unique<flutter::MethodChannel<flutter::EncodableValue>>(
      messenger, "yesplaymusic/websignin",
      &flutter::StandardMethodCodec::GetInstance());
  channel_->SetMethodCallHandler(
      [this](const flutter::MethodCall<flutter::EncodableValue>& call,
             std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result) {
        HandleMethodCall(call, std::move(result));
      });
}

WebSignInHost::~WebSignInHost() {
  if (active_ != nullptr && !active_->settled()) {
    active_->Cancel();
  }
  active_.reset();
  if (channel_ != nullptr) channel_->SetMethodCallHandler(nullptr);
  channel_.reset();
}

void WebSignInHost::HandleMethodCall(
    const flutter::MethodCall<flutter::EncodableValue>& call,
    std::unique_ptr<flutter::MethodResult<flutter::EncodableValue>> result) {
  if (call.method_name() != "open") {
    result->NotImplemented();
    return;
  }
  if (active_ != nullptr) {
    if (!active_->settled()) {
      active_->Focus();
      result->Error("busy", "another sign-in window is open");
      return;
    }
    active_.reset();
  }

  const auto* args = call.arguments() == nullptr
                         ? nullptr
                         : std::get_if<flutter::EncodableMap>(call.arguments());
  std::string url;
  std::string cookies_of;
  std::string user_agent;
  std::string title;
  std::set<std::wstring> until;
  bool valid = args != nullptr && LookupString(*args, "url", &url) &&
               LookupString(*args, "cookiesOf", &cookies_of);
  if (valid) {
    const auto* until_value = Lookup(*args, "until");
    const auto* names = until_value == nullptr
                            ? nullptr
                            : std::get_if<flutter::EncodableList>(until_value);
    valid = names != nullptr && !names->empty();
    if (valid) {
      for (const auto& item : *names) {
        const auto* name = std::get_if<std::string>(&item);
        if (name == nullptr || name->empty()) {
          valid = false;
          break;
        }
        until.insert(Utf16FromUtf8(*name));
      }
    }
  }
  if (args != nullptr) {
    LookupString(*args, "userAgent", &user_agent);
    LookupString(*args, "title", &title);
  }

  const std::wstring wide_url = Utf16FromUtf8(url);
  const std::wstring wide_cookies_of = Utf16FromUtf8(cookies_of);
  valid = valid && IsHttpUrl(wide_url) && IsHttpUrl(wide_cookies_of) &&
          !until.empty() &&
          std::find_if(until.begin(), until.end(), [](const std::wstring& s) {
            return s.empty();
          }) == until.end();
  if (!valid) {
    result->Error("invalid_args", "invalid web sign-in arguments");
    return;
  }

  active_ = std::make_shared<WebSignInSession>(
      parent_window_, wide_url, wide_cookies_of, std::move(until),
      Utf16FromUtf8(user_agent), Utf16FromUtf8(title), std::move(result));
  active_->Start();
}
