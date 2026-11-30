#ifndef RUNNER_WEB_SIGN_IN_CHILD_H_
#define RUNNER_WEB_SIGN_IN_CHILD_H_

#include <errno.h>
#include <signal.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <unistd.h>

#include <glib.h>

#include <functional>
#include <memory>
#include <utility>

namespace ypm_web_sign_in {

// Owns the reaping lifecycle of one spawned helper process. GLib child-watch
// sources are never removed before they fire; instead, each source holds a
// shared reference to this object. That lets a request detach during shutdown
// while the active child watch remains responsible for reaping the process
// exactly once. Signals use a pidfd when available, so a reaped PID can never
// be confused with a later reused PID. The raw-PID fallback is used only with
// the GLib 2.78+ main-context synchronization that makes watched-pid signals
// race-free. Public methods are used on the thread that iterates the
// global-default main context, matching the method-channel lifecycle.
class HelperChildProcess : public std::enable_shared_from_this<HelperChildProcess> {
 public:
  using ExitCallback = std::function<void()>;
  static constexpr guint kKillEscalationDelayMs = 500;

  // Takes ownership of a positively-numbered child PID produced with
  // G_SPAWN_DO_NOT_REAP_CHILD. The returned object reaps it through GLib.
  static std::shared_ptr<HelperChildProcess> Adopt(
      GPid pid, guint kill_escalation_delay_ms = kKillEscalationDelayMs) {
    std::shared_ptr<HelperChildProcess> process(
        new HelperChildProcess(pid, kill_escalation_delay_ms));
    if (!process->StartChildWatch()) {
      process->KillAndReapUnwatchedChild();
      return nullptr;
    }
    return process;
  }

  ~HelperChildProcess() { ClosePidFd(); }

  HelperChildProcess(const HelperChildProcess&) = delete;
  HelperChildProcess& operator=(const HelperChildProcess&) = delete;

  void SetExitCallback(ExitCallback callback) {
    exit_callback_ = std::move(callback);
  }

  // Detaches the owner callback and asks the helper to exit. Reaping remains
  // owned by the already-active GLib child watch even if the caller drops its
  // last shared reference immediately after this call.
  void TerminateAndDetach() {
    exit_callback_ = nullptr;
    if (exited_) return;
    SendSignal(SIGTERM);
    ArmKillEscalation();
  }

  bool exited() const { return exited_; }
  bool has_pidfd() const { return pidfd_ >= 0; }

 private:
  using Holder = std::shared_ptr<HelperChildProcess>;

  HelperChildProcess(GPid pid, guint kill_escalation_delay_ms)
      : pid_(pid), kill_escalation_delay_ms_(kill_escalation_delay_ms) {
    pidfd_ = OpenPidFd(pid);
  }

  static void DestroyHolder(gpointer data) {
    delete static_cast<Holder*>(data);
  }

  static HelperChildProcess* Self(gpointer data) {
    return static_cast<Holder*>(data)->get();
  }

  bool StartChildWatch() {
    Holder* holder = new Holder(shared_from_this());
    child_watch_ = g_child_watch_add_full(G_PRIORITY_DEFAULT, pid_, ChildExited,
                                          holder, DestroyHolder);
    if (child_watch_ == 0) {
      delete holder;
      return false;
    }
    return true;
  }

  void ArmKillEscalation() {
    if (exited_ || escalation_watch_ != 0) return;
    Holder* holder = new Holder(shared_from_this());
    escalation_watch_ = g_timeout_add_full(
        G_PRIORITY_DEFAULT, kill_escalation_delay_ms_, KillEscalation, holder,
        DestroyHolder);
    if (escalation_watch_ == 0) delete holder;
  }

  static void ChildExited(GPid, gint, gpointer data) {
    Self(data)->HandleChildExit();
  }

  static gboolean KillEscalation(gpointer data) {
    HelperChildProcess* self = Self(data);
    self->escalation_watch_ = 0;
    if (!self->exited_) self->SendSignal(SIGKILL);
    return G_SOURCE_REMOVE;
  }

  void HandleChildExit() {
    child_watch_ = 0;
    exited_ = true;
    if (pid_ != 0) {
      g_spawn_close_pid(pid_);
      pid_ = 0;
    }
    ClosePidFd();

    if (escalation_watch_ != 0) {
      const guint source = escalation_watch_;
      escalation_watch_ = 0;
      g_source_remove(source);
    }

    ExitCallback callback = std::move(exit_callback_);
    exit_callback_ = nullptr;
    if (callback) callback();
  }

  void SendSignal(int signal_number) {
    if (exited_ || pid_ == 0) return;

    if (pidfd_ >= 0) {
      const PidfdSignalResult pidfd_result = SendSignalWithPidFd(signal_number);
      if (pidfd_result != PidfdSignalResult::kUnsupported) return;
    }

    // Without a pidfd, raw kill() is used only when the runtime GLib provides
    // the 2.78 child-watch synchronization contract. On older GLib there is no
    // race-free raw-PID signal path, so the child is left to exit normally or
    // through its parent-death watchdog rather than risking a reused PID.
    if (glib_check_version(2, 78, 0) != nullptr) return;

    GMainContext* context = g_main_context_default();
    if (!g_main_context_acquire(context)) return;
    kill(pid_, signal_number);
    g_main_context_release(context);
  }

  enum class PidfdSignalResult {
    kHandled,
    kUnsupported,
  };

  PidfdSignalResult SendSignalWithPidFd(int signal_number) const {
    (void)signal_number;
#if defined(SYS_pidfd_send_signal) && !defined(YPM_WEB_SIGN_IN_DISABLE_PIDFD)
    errno = 0;
    const long result = syscall(SYS_pidfd_send_signal, pidfd_, signal_number,
                                nullptr, 0);
    if (result == 0 || errno == ESRCH) return PidfdSignalResult::kHandled;
    if (errno != ENOSYS) return PidfdSignalResult::kHandled;
#endif
    return PidfdSignalResult::kUnsupported;
  }

  static int OpenPidFd(GPid pid) {
    (void)pid;
#if defined(SYS_pidfd_open) && !defined(YPM_WEB_SIGN_IN_DISABLE_PIDFD)
    if (pid > 0) {
      return static_cast<int>(syscall(SYS_pidfd_open, pid, 0));
    }
#endif
    return -1;
  }

  void ClosePidFd() {
    if (pidfd_ >= 0) {
      close(pidfd_);
      pidfd_ = -1;
    }
  }

  // This path is only for failure before the first child watch exists. Since
  // GLib has not assumed reaping ownership and the child cannot be reaped by
  // anyone else, blocking waitpid cannot confuse a reused PID here.
  void KillAndReapUnwatchedChild() {
    if (pid_ == 0) return;
    kill(pid_, SIGKILL);
    int status = 0;
    while (waitpid(pid_, &status, 0) < 0 && errno == EINTR) {
    }
    g_spawn_close_pid(pid_);
    pid_ = 0;
  }

  GPid pid_ = 0;
  int pidfd_ = -1;
  guint child_watch_ = 0;
  guint escalation_watch_ = 0;
  guint kill_escalation_delay_ms_ = kKillEscalationDelayMs;
  bool exited_ = false;
  ExitCallback exit_callback_;
};

}  // namespace ypm_web_sign_in

#endif  // RUNNER_WEB_SIGN_IN_CHILD_H_
