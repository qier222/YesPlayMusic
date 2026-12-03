#include "single_instance_loop.h"

#include <cassert>
#include <cstdio>
#include <deque>
#include <utility>

namespace {

// Scripted probe: each Attempt() pops the next scripted result and advances
// the clock by |attempt_cost_ms| (modeling a blocking SendMessageTimeout);
// Sleep() advances it too.
class FakeProbe {
 public:
  FakeProbe(std::deque<ypm_single_instance::ProbeResult> script,
            unsigned attempt_cost_ms)
      : script_(std::move(script)), attempt_cost_ms_(attempt_cost_ms) {}

  ypm_single_instance::ProbeResult Attempt() {
    ++attempts_;
    elapsed_ms_ += attempt_cost_ms_;
    if (script_.empty()) return ypm_single_instance::ProbeResult::kNotYet;
    const ypm_single_instance::ProbeResult result = script_.front();
    script_.pop_front();
    return result;
  }

  unsigned ElapsedMs() const { return elapsed_ms_; }

  void Sleep(unsigned ms) { elapsed_ms_ += ms; }

  unsigned attempts() const { return attempts_; }
  unsigned elapsed_ms() const { return elapsed_ms_; }

 private:
  std::deque<ypm_single_instance::ProbeResult> script_;
  unsigned attempt_cost_ms_;
  unsigned attempts_ = 0;
  unsigned elapsed_ms_ = 0;
};

using ypm_single_instance::ProbeResult;
using ypm_single_instance::StartupRole;

constexpr unsigned kTimeout = 1000;
constexpr unsigned kPoll = 100;

}  // namespace

int main() {
  // Lock acquisition wins immediately: the previous owner is gone, so this
  // process must continue as primary instead of waiting for a window that
  // will never answer.
  {
    FakeProbe probe({ProbeResult::kLockAcquired}, 0);
    const StartupRole role =
        ypm_single_instance::ResolveStartupRole(&probe, kTimeout, kPoll);
    assert(role == StartupRole::kPrimary);
    assert(probe.attempts() == 1);
  }

  // Confirmed activation exits after the successful round.
  {
    FakeProbe probe({ProbeResult::kNotYet, ProbeResult::kActivated}, 0);
    const StartupRole role =
        ypm_single_instance::ResolveStartupRole(&probe, kTimeout, kPoll);
    assert(role == StartupRole::kExitAfterActivation);
    assert(probe.attempts() == 2);
  }

  // Deadline expiry exits unactivated. The deadline is checked after each
  // round, so the rounds at t=0 through t=1000 all run: at least one real
  // handshake attempt is guaranteed regardless of the timeout value.
  {
    FakeProbe probe({}, 0);
    const StartupRole role =
        ypm_single_instance::ResolveStartupRole(&probe, kTimeout, kPoll);
    assert(role == StartupRole::kExitUnactivated);
    assert(probe.attempts() == 11);
    assert(probe.elapsed_ms() == kTimeout);
  }

  // Attempts themselves consume time (the handshake timeout); the deadline
  // must account for it instead of letting attempts run far past it.
  {
    FakeProbe probe({}, 900);
    const StartupRole role =
        ypm_single_instance::ResolveStartupRole(&probe, kTimeout, kPoll);
    assert(role == StartupRole::kExitUnactivated);
    // t=0: attempt (ends t=900), retry; t=1000: attempt (ends t=1900),
    // deadline hit, exit. No third attempt.
    assert(probe.attempts() == 2);
  }

  // Late activation within the deadline is still honored.
  {
    FakeProbe probe({ProbeResult::kNotYet, ProbeResult::kNotYet,
                     ProbeResult::kNotYet, ProbeResult::kActivated},
                    50);
    const StartupRole role =
        ypm_single_instance::ResolveStartupRole(&probe, kTimeout, kPoll);
    assert(role == StartupRole::kExitAfterActivation);
    assert(probe.attempts() == 4);
  }

  std::puts("single_instance_loop_test: ok");
  return 0;
}
