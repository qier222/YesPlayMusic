#include "web_sign_in_child.h"

#include <glib.h>

#include <signal.h>
#include <unistd.h>

#include <cassert>
#include <cstdio>
#include <string>

namespace {

using ypm_web_sign_in::HelperChildProcess;

bool ProcessPathExists(GPid pid) {
  const std::string path = "/proc/" + std::to_string(static_cast<long long>(pid));
  return access(path.c_str(), F_OK) == 0;
}

bool RunUntil(bool (*condition)(void*), void* data, int timeout_ms) {
  GMainContext* context = g_main_context_default();
  const gint64 deadline = g_get_monotonic_time() + timeout_ms * 1000;
  while (g_get_monotonic_time() < deadline) {
    while (g_main_context_pending(context)) {
      g_main_context_iteration(context, false);
    }
    if (condition(data)) return true;
    g_usleep(10000);
  }
  while (g_main_context_pending(context)) {
    g_main_context_iteration(context, false);
  }
  return condition(data);
}

bool CallbackFired(void* data) {
  return *static_cast<bool*>(data);
}

bool ProcessGone(void* data) {
  return !ProcessPathExists(*static_cast<GPid*>(data));
}

GPid SpawnSelf(const char* mode) {
  gchar* argv[] = {const_cast<gchar*>("/proc/self/exe"), const_cast<gchar*>(mode),
                   nullptr};
  GPid pid = 0;
  GError* error = nullptr;
  const gboolean spawned = g_spawn_async(
      nullptr, argv, nullptr, G_SPAWN_DO_NOT_REAP_CHILD, nullptr, nullptr,
      &pid, &error);
  if (!spawned) {
    if (error != nullptr) g_error_free(error);
    return 0;
  }
  return pid;
}

}  // namespace

int main(int argc, char** argv) {
  if (argc > 1) {
    if (std::string(argv[1]) == "--exit") return 0;
    if (std::string(argv[1]) == "--ignore-term") {
      signal(SIGTERM, SIG_IGN);
    }
    while (true) pause();
  }

  g_print("glib=%u.%u.%u\n", glib_major_version, glib_minor_version,
          glib_micro_version);

  {
    const GPid pid = SpawnSelf("--exit");
    assert(pid > 0);
    auto process = HelperChildProcess::Adopt(pid, 100);
    assert(process != nullptr);
    g_print("natural-child-pidfd=%s\n", process->has_pidfd() ? "yes" : "no");
    bool callback_fired = false;
    process->SetExitCallback([&callback_fired]() { callback_fired = true; });
    assert(RunUntil(CallbackFired, &callback_fired, 3000));
    assert(process->exited());
    GPid probe = pid;
    assert(RunUntil(ProcessGone, &probe, 1000));
    process.reset();
  }

  {
    const GPid pid = SpawnSelf("--term-quickly");
    assert(pid > 0);
    auto process = HelperChildProcess::Adopt(pid, 100);
    assert(process != nullptr);
    g_print("terminated-child-pidfd=%s\n", process->has_pidfd() ? "yes" : "no");
    bool callback_fired = false;
    process->SetExitCallback([&callback_fired]() { callback_fired = true; });
    process->TerminateAndDetach();
    process.reset();
    GPid probe = pid;
    assert(RunUntil(ProcessGone, &probe, 3000));
    assert(!callback_fired);
  }

  {
    const GPid pid = SpawnSelf("--ignore-term");
    assert(pid > 0);
    auto process = HelperChildProcess::Adopt(pid, 100);
    assert(process != nullptr);
    process->TerminateAndDetach();
    process.reset();
    GPid probe = pid;
    assert(RunUntil(ProcessGone, &probe, 3000));
  }

  std::puts("web_sign_in_child_test: ok");
  return 0;
}
