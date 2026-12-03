#ifndef RUNNER_SINGLE_INSTANCE_LOOP_H_
#define RUNNER_SINGLE_INSTANCE_LOOP_H_

// Platform-independent retry policy for the single-instance startup
// handshake. The Win32 probe in single_instance.cpp and the scripted fake in
// windows/test/single_instance_loop_test.cc both drive this loop, so the
// decision ordering is testable without Windows.
//
// Ordering rules:
//   1. Acquiring the instance lock wins over everything: the previous owner
//      is gone (or never finished startup), so this process must continue as
//      the primary instance instead of exiting.
//   2. A confirmed activation handshake means the primary instance handled
//      the request, so this process exits.
//   3. Anything else retries until the deadline. When the deadline expires
//      the process still exits rather than launching: a second full instance
//      would corrupt the shared per-user app data (prefs.json, window.json,
//      LevelDB), which is worse than a no-op launch.

namespace ypm_single_instance {

enum class StartupRole {
  // This process owns the instance lock and continues startup.
  kPrimary,
  // The existing instance confirmed activation; exit immediately.
  kExitAfterActivation,
  // The lock stayed owned but no window ever answered; exit without
  // activating anything rather than starting a conflicting instance.
  kExitUnactivated,
};

enum class ProbeResult {
  // The instance lock was just acquired (previous owner exited).
  kLockAcquired,
  // The primary window confirmed the activation handshake.
  kActivated,
  // Neither; retry until the deadline.
  kNotYet,
};

// Probe requirements:
//   ProbeResult Attempt()      - one lock-check + activation round
//   unsigned ElapsedMs() const - milliseconds since the first attempt
//   void Sleep(unsigned ms)    - wait between attempts
template <typename Probe>
StartupRole ResolveStartupRole(Probe* probe, unsigned timeout_ms,
                               unsigned poll_ms) {
  for (;;) {
    const ProbeResult result = probe->Attempt();
    if (result == ProbeResult::kLockAcquired) return StartupRole::kPrimary;
    if (result == ProbeResult::kActivated)
      return StartupRole::kExitAfterActivation;
    if (probe->ElapsedMs() >= timeout_ms) return StartupRole::kExitUnactivated;
    probe->Sleep(poll_ms);
  }
}

}  // namespace ypm_single_instance

#endif  // RUNNER_SINGLE_INSTANCE_LOOP_H_
