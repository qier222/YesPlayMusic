// Regression test for issue #2622: destroying an MprisMediaSession must not
// crash. v3.1.0 passed the boxed GDBusNodeInfo to g_object_unref, which reads
// its atomic ref_count as a class pointer and segfaults on teardown; every
// application quit crashed after the window was gone. Run under
// dbus-run-session so InitializeBus reaches the registrations and the
// destructor exercises the full teardown path.

#include <cassert>
#include <cstdio>

#include "../runner/mpris_media_session.h"

int main() {
  g_autoptr(FlDartProject) project = fl_dart_project_new();
  FlEngine* engine = fl_engine_new(project);
  FlBinaryMessenger* messenger = fl_engine_get_binary_messenger(engine);
  assert(messenger != nullptr);

  GtkApplication* app = gtk_application_new("dev.ypm.mpris_teardown_test",
                                            G_APPLICATION_NON_UNIQUE);
  auto* session =
      new MprisMediaSession(messenger, nullptr, G_APPLICATION(app));
  delete session;
  printf("MprisMediaSession teardown survived\n");

  g_object_unref(engine);
  g_object_unref(app);
  return 0;
}
