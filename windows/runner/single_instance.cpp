#include "single_instance.h"

#include <limits>

namespace {

// "Local\" scopes the mutex to the interactive session. App data lives in
// the per-user %APPDATA%, but activation can only target a window in the
// same session anyway; cross-user single instance is neither possible (no
// window to message) nor desirable on a multi-user machine.
constexpr wchar_t kMutexName[] =
    L"Local\\YesPlayMusic-0xTangerine-SingleInstance";
constexpr wchar_t kMessageName[] =
    L"YesPlayMusic-0xTangerine-ActivateInstance";
constexpr wchar_t kWindowPropertyName[] =
    L"YesPlayMusic-0xTangerine-InstanceWindow";

// Time to wait for the primary instance's window to appear and answer. The
// window only pumps messages once Flutter startup finishes, which can take
// several seconds on a cold machine.
constexpr unsigned kActivationTimeoutMs = 10000;
constexpr unsigned kActivationPollMs = 100;
constexpr DWORD kHandshakeTimeoutMs = 2000;

UINT g_activation_message = 0;

BOOL CALLBACK FindInstanceWindow(HWND hwnd, LPARAM lparam) {
  if (::GetPropW(hwnd, kWindowPropertyName) != nullptr) {
    *reinterpret_cast<HWND*>(lparam) = hwnd;
    return FALSE;
  }
  return TRUE;
}

HWND InstanceWindow() {
  HWND result = nullptr;
  ::EnumWindows(FindInstanceWindow, reinterpret_cast<LPARAM>(&result));
  return result;
}

// One lock-check + activation round for ypm_single_instance::ResolveStartupRole.
class Win32Probe {
 public:
  explicit Win32Probe(HANDLE mutex) : mutex_(mutex), start_(::GetTickCount64()) {}

  ypm_single_instance::ProbeResult Attempt() {
    // If the primary instance died before creating (or finishing) its
    // window, the mutex is acquirable: continue as the new primary instead
    // of exiting. WAIT_ABANDONED also means we now own it.
    const DWORD wait = ::WaitForSingleObject(mutex_, 0);
    if (wait == WAIT_OBJECT_0 || wait == WAIT_ABANDONED) {
      return ypm_single_instance::ProbeResult::kLockAcquired;
    }

    const HWND hwnd = InstanceWindow();
    if (hwnd == nullptr) {
      return ypm_single_instance::ProbeResult::kNotYet;
    }

    // The second instance was launched by the user and usually holds
    // foreground rights; the hidden primary never does. Hand the rights
    // over before asking it to call SetForegroundWindow on itself.
    DWORD owner_pid = 0;
    ::GetWindowThreadProcessId(hwnd, &owner_pid);
    if (owner_pid != 0) {
      ::AllowSetForegroundWindow(owner_pid);
    }

    DWORD_PTR response = 0;
    const LRESULT sent = ::SendMessageTimeoutW(
        hwnd, ypm_single_instance::ActivationMessage(),
        static_cast<WPARAM>(ypm_single_instance::kActivationToken), 0,
        SMTO_ABORTIFHUNG, kHandshakeTimeoutMs, &response);
    if (sent != 0 &&
        response ==
            static_cast<DWORD_PTR>(ypm_single_instance::kActivationToken)) {
      return ypm_single_instance::ProbeResult::kActivated;
    }
    return ypm_single_instance::ProbeResult::kNotYet;
  }

  unsigned ElapsedMs() const {
    const ULONGLONG elapsed = ::GetTickCount64() - start_;
    return elapsed > std::numeric_limits<unsigned>::max()
           ? std::numeric_limits<unsigned>::max()
           : static_cast<unsigned>(elapsed);
  }

  void Sleep(unsigned ms) { ::Sleep(ms); }

 private:
  HANDLE mutex_;
  ULONGLONG start_;
};

}  // namespace

namespace ypm_single_instance {

UINT ActivationMessage() {
  if (g_activation_message == 0) {
    g_activation_message = ::RegisterWindowMessageW(kMessageName);
  }
  return g_activation_message;
}

void MarkAsInstanceWindow(HWND hwnd) {
  ::SetPropW(hwnd, kWindowPropertyName,
             reinterpret_cast<HANDLE>(static_cast<UINT_PTR>(1)));
}

void UnmarkInstanceWindow(HWND hwnd) {
  ::RemovePropW(hwnd, kWindowPropertyName);
}

StartupDecision ResolveStartup() {
  StartupDecision decision{StartupRole::kPrimary, nullptr};

  // Without a mutex there is no safe way to detect a running instance.
  // Starting up is the lesser evil: a failure here means the object
  // namespace itself is broken, in which case the app could barely run
  // anyway, and exiting would make YesPlayMusic unusable for everyone hit
  // by it. Documented as a deliberate fail-open.
  const HANDLE mutex =
      ::CreateMutexW(nullptr, TRUE, kMutexName);
  if (mutex == nullptr) {
    return decision;
  }

  if (::GetLastError() == ERROR_ALREADY_EXISTS) {
    // Another instance owns the lock. Handshake with its window; the loop
    // covers the startup race where the mutex exists but the primary's
    // window (or its message pump) is not up yet.
    Win32Probe probe(mutex);
    decision.role =
        ResolveStartupRole(&probe, kActivationTimeoutMs, kActivationPollMs);
    if (decision.role == StartupRole::kPrimary) {
      // The previous owner exited; the probe acquired the mutex for this
      // thread, which keeps it owned for the process lifetime.
      decision.lock = mutex;
    } else {
      ::CloseHandle(mutex);
    }
    return decision;
  }

  decision.lock = mutex;
  return decision;
}

void CloseStartupLock(HANDLE lock) {
  if (lock != nullptr) {
    ::ReleaseMutex(lock);
    ::CloseHandle(lock);
  }
}

}  // namespace ypm_single_instance
