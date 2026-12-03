// Smoke/regression test for the StatusNotifierItem tray (issue #2530). Runs
// under dbus-run-session (no display or Flutter engine needed).
//
// Topology note: a synchronous D-Bus call can never be answered by an object
// exported on the same connection and main context — dispatch needs the
// context the caller is blocking. The real watcher is another process, so
// the test puts the fake watcher (and its name ownership) in a thread with
// its own main context, and issues all client calls asynchronously, letting
// one main loop interleave dispatch and replies — the single-threaded GDBus
// pattern.

#include <atomic>
#include <cassert>
#include <cstdio>
#include <cstring>
#include <string>
#include <functional>
#include <thread>

#include "../runner/status_notifier.h"

namespace {

constexpr char kWatcherService[] = "org.kde.StatusNotifierWatcher";
constexpr char kWatcherPath[] = "/StatusNotifierWatcher";
constexpr char kWatcherInterface[] = "org.kde.StatusNotifierWatcher";
constexpr char kBusInterface[] = "org.freedesktop.DBus";
constexpr char kBusPath[] = "/org/freedesktop/DBus";

constexpr char kWatcherXml[] = R"xml(
<node>
  <interface name="org.kde.StatusNotifierWatcher">
    <method name="RegisterStatusNotifierItem">
      <arg type="s" direction="in"/>
    </method>
    <method name="RegisterStatusNotifierHost">
      <arg type="s" direction="in"/>
    </method>
    <property name="IsStatusNotifierHostRegistered" type="b" access="read"/>
    <property name="ProtocolVersion" type="i" access="read"/>
    <property name="RegisteredStatusNotifierItems" type="as" access="read"/>
  </interface>
</node>
)xml";

struct TestState {
  bool activated = false;
  bool show_window = false;
  bool quit = false;
  bool tray_lost = false;
  bool command_toggle = false;
  std::string activation_token = "unset";
};

// Runs the default main context until |done| is set or ~3s pass. Everything
// the tray touches happens in this context, so flag reads after this are
// race-free.
bool PumpUntil(std::atomic<bool>& done, int iterations = 3000) {
  GMainContext* context = g_main_context_default();
  for (int i = 0; i < iterations && !done.load(); i++) {
    while (g_main_context_pending(context)) {
      g_main_context_iteration(context, FALSE);
    }
    g_usleep(1000);
  }
  return done.load();
}

void Pump(int iterations = 200) {
  GMainContext* context = g_main_context_default();
  for (int i = 0; i < iterations; i++) {
    while (g_main_context_pending(context)) {
      g_main_context_iteration(context, FALSE);
    }
    g_usleep(1000);
  }
}

// ── Fake watcher, running in its own thread and main context ──

struct FakeWatcher {
  std::thread thread;
  std::atomic<bool> ready{false};
  std::atomic<bool> stop{false};
  GMainContext* context = nullptr;  // written by the thread before ready

  void Start() {
    thread = std::thread([this] { Run(); });
  }

  void Run() {
    context = g_main_context_new();
    g_main_context_push_thread_default(context);

    g_autoptr(GError) error = nullptr;
    GDBusConnection* bus = g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, &error);
    if (bus == nullptr) {
      g_main_context_pop_thread_default(context);
      g_main_context_unref(context);
      ready.store(true);  // unblock the test; assertions will fail loudly
      return;
    }

    GDBusNodeInfo* info = g_dbus_node_info_new_for_xml(kWatcherXml, &error);
    GDBusInterfaceInfo* interface =
        g_dbus_node_info_lookup_interface(info, kWatcherInterface);
    static const GDBusInterfaceVTable vtable = {WatcherMethodCall,
                                                WatcherGetProperty, nullptr};
    const guint registration = g_dbus_connection_register_object(
        bus, kWatcherPath, interface, &vtable, nullptr, nullptr, &error);
    g_dbus_node_info_unref(info);

    OwnName(bus);
    GMainLoop* loop = g_main_loop_new(context, FALSE);
    ready.store(true);
    while (!stop.load()) {
      g_main_context_iteration(context, TRUE);
    }
    g_main_loop_unref(loop);
    if (registration != 0) {
      g_dbus_connection_unregister_object(bus, registration);
    }
    g_object_unref(bus);
    g_main_context_pop_thread_default(context);
    g_main_context_unref(context);
  }

  static void OwnName(GDBusConnection* bus) {
    g_autoptr(GVariant) reply = g_dbus_connection_call_sync(
        bus, kBusInterface, kBusPath, kBusInterface, "RequestName",
        g_variant_new("(su)", kWatcherService, 4u), G_VARIANT_TYPE("(u)"),
        G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, nullptr);
  }

  static void WatcherMethodCall(GDBusConnection* connection,
                                const gchar* sender, const gchar* object_path,
                                const gchar* interface_name,
                                const gchar* method_name, GVariant* parameters,
                                GDBusMethodInvocation* invocation,
                                gpointer user_data) {
    g_dbus_method_invocation_return_value(invocation, nullptr);
  }

  static GVariant* WatcherGetProperty(GDBusConnection* connection,
                                      const gchar* sender,
                                      const gchar* object_path,
                                      const gchar* interface_name,
                                      const gchar* property_name,
                                      GError** error, gpointer user_data) {
    if (g_strcmp0(property_name, "IsStatusNotifierHostRegistered") == 0) {
      return g_variant_new_boolean(TRUE);
    }
    if (g_strcmp0(property_name, "ProtocolVersion") == 0) {
      return g_variant_new_int32(0);
    }
    if (g_strcmp0(property_name, "RegisteredStatusNotifierItems") == 0) {
      GVariantBuilder builder;
      g_variant_builder_init(&builder, G_VARIANT_TYPE("as"));
      return g_variant_builder_end(&builder);
    }
    return nullptr;
  }

  // Runs |what| against the watcher name inside the watcher thread, so the
  // bus sees the owner come and go exactly like a panel restart.
  void InWatcherThread(std::function<void(GDBusConnection*)> what,
                       std::atomic<bool>& done) {
    struct Data {
      std::function<void(GDBusConnection*)> what;
      std::atomic<bool>* done;
    };
    auto* data = new Data{std::move(what), &done};
    g_main_context_invoke(
        context,
        [](gpointer user_data) -> gboolean {
          auto* d = static_cast<Data*>(user_data);
          g_autoptr(GError) error = nullptr;
          GDBusConnection* bus =
              g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, &error);
          if (bus != nullptr) {
            d->what(bus);
            g_object_unref(bus);
          }
          d->done->store(true);
          delete d;
          return G_SOURCE_REMOVE;
        },
        data);
  }

  void Vanish() {
    std::atomic<bool> done{false};
    InWatcherThread(
        [](GDBusConnection* bus) {
          g_dbus_connection_call_sync(
              bus, kBusInterface, kBusPath, kBusInterface, "ReleaseName",
              g_variant_new("(s)", kWatcherService), nullptr,
              G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, nullptr);
        },
        done);
    for (int i = 0; i < 3000 && !done.load(); i++) g_usleep(1000);
  }

  void Appear() {
    std::atomic<bool> done{false};
    InWatcherThread([](GDBusConnection* bus) { OwnName(bus); }, done);
    for (int i = 0; i < 3000 && !done.load(); i++) g_usleep(1000);
  }

  void Stop() {
    stop.store(true);
    if (context != nullptr) g_main_context_wakeup(context);
    if (thread.joinable()) thread.join();
  }
};

// ── Async client call helper ──

GVariant* EmptyStringArray() {
  GVariantBuilder builder;
  g_variant_builder_init(&builder, G_VARIANT_TYPE("as"));
  return g_variant_builder_end(&builder);
}

struct AsyncCall {
  std::atomic<bool> done{false};
  GVariant* reply = nullptr;
};

void CallFinished(GObject* source, GAsyncResult* res, gpointer user_data) {
  auto* call = static_cast<AsyncCall*>(user_data);
  call->reply = g_dbus_connection_call_finish(G_DBUS_CONNECTION(source), res,
                                              nullptr);
  call->done.store(true);
}

// Async client call from the main context: the reply completes while the
// loop keeps dispatching the tray's own handlers.
GVariant* CallMenu(GDBusConnection* connection, const char* item_service,
                   const char* method, GVariant* parameters) {
  AsyncCall call;
  g_dbus_connection_call(connection, item_service, "/MenuBar",
                         "com.canonical.dbusmenu", method, parameters, nullptr,
                         G_DBUS_CALL_FLAGS_NONE, 2000, nullptr, CallFinished,
                         &call);
  PumpUntil(call.done);
  return call.reply;
}

GVariant* CallItem(GDBusConnection* connection, const char* item_service,
                   const char* interface, const char* method,
                   GVariant* parameters) {
  AsyncCall call;
  g_dbus_connection_call(connection, item_service, "/StatusNotifierItem",
                         interface, method, parameters, nullptr,
                         G_DBUS_CALL_FLAGS_NONE, 2000, nullptr, CallFinished,
                         &call);
  PumpUntil(call.done);
  return call.reply;
}

GVariant* GetItemProperty(GDBusConnection* connection,
                          const char* item_service, const char* property) {
  g_autoptr(GVariant) reply = CallItem(
      connection, item_service, "org.freedesktop.DBus.Properties", "Get",
      g_variant_new("(ss)", "org.kde.StatusNotifierItem", property));
  if (reply == nullptr) return nullptr;
  g_autoptr(GVariant) boxed = g_variant_get_child_value(reply, 0);
  return g_variant_get_variant(boxed);
}

// The tray derives its service name from the unique connection suffix, so
// discover it on the bus instead of reconstructing it.
std::string FindItemService(GDBusConnection* connection) {
  AsyncCall call;
  g_dbus_connection_call(connection, kBusInterface, kBusPath, kBusInterface,
                         "ListNames", nullptr, G_VARIANT_TYPE("(as)"),
                         G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, CallFinished,
                         &call);
  if (!PumpUntil(call.done) || call.reply == nullptr) return "";
  g_autoptr(GVariant) reply = call.reply;
  g_autoptr(GVariant) names = g_variant_get_child_value(reply, 0);
  const gsize count = g_variant_n_children(names);
  for (gsize i = 0; i < count; i++) {
    g_autoptr(GVariant) name = g_variant_get_child_value(names, i);
    const gchar* text = g_variant_get_string(name, nullptr);
    if (g_str_has_prefix(text, "org.kde.StatusNotifierItem.")) return text;
  }
  return "";
}

}  // namespace

int main() {
  g_autoptr(GError) error = nullptr;
  GDBusConnection* bus = g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, &error);
  assert(bus != nullptr);

  FakeWatcher watcher;
  watcher.Start();
  for (int i = 0; i < 3000 && !watcher.ready.load(); i++) g_usleep(1000);
  assert(watcher.ready.load());

  // First: registration without any watcher must fail cleanly, so the app
  // keeps its iconify fallback. The watcher thread starts unnamed: vanish it
  // before the tray ever sees it.
  watcher.Vanish();

  TestState state;
  StatusNotifier::Callbacks callbacks;
  callbacks.activate = [&state](const std::string& token) {
    state.activated = true;
    state.activation_token = token;
  };
  callbacks.show_window = [&state] { state.show_window = true; };
  callbacks.quit = [&state] { state.quit = true; };
  callbacks.tray_lost = [&state] { state.tray_lost = true; };
  callbacks.send_command = [&state](const char* method, bool) {
    if (g_strcmp0(method, "toggle") == 0) state.command_toggle = true;
  };

  auto* notifier = new StatusNotifier(callbacks);
  notifier->SetEnabled(true);
  Pump();
  assert(!notifier->registered());

  // Watcher appears: the tray must register without further input.
  watcher.Appear();
  Pump();
  assert(notifier->registered());

  const std::string service = FindItemService(bus);
  assert(!service.empty());

  // Item properties: the contract every host reads before showing anything.
  g_autoptr(GVariant) category =
      GetItemProperty(bus, service.c_str(), "Category");
  assert(category != nullptr &&
         g_strcmp0(g_variant_get_string(category, nullptr),
                   "ApplicationStatus") == 0);
  g_autoptr(GVariant) menu_path = GetItemProperty(bus, service.c_str(), "Menu");
  assert(menu_path != nullptr &&
         g_strcmp0(g_variant_get_string(menu_path, nullptr), "/MenuBar") == 0);
  g_autoptr(GVariant) is_menu =
      GetItemProperty(bus, service.c_str(), "ItemIsMenu");
  assert(is_menu != nullptr && !g_variant_get_boolean(is_menu));

  // Static menu: root with exactly "Show window" and "Quit" children,
  // serialized as recursive nodes inside variants.
  g_autoptr(GVariant) layout = CallMenu(bus, service.c_str(), "GetLayout",
                                        g_variant_new("(ii@as)", 0, -1,
                                                      EmptyStringArray()));
  assert(layout != nullptr);
  {
    guint32 revision = 0;
    g_variant_get_child(layout, 0, "u", &revision);
    assert(revision >= 1);
    g_autoptr(GVariant) root = g_variant_get_child_value(layout, 1);
    g_autoptr(GVariant) children = g_variant_get_child_value(root, 2);
    assert(g_variant_n_children(children) == 2);
    g_autoptr(GVariant) first = g_variant_get_child_value(children, 0);
    g_autoptr(GVariant) first_node = g_variant_get_variant(first);
    assert(g_variant_is_of_type(first_node, G_VARIANT_TYPE("(ia{sv}av)")));
    gint32 first_id = 0;
    g_variant_get_child(first_node, 0, "i", &first_id);
    assert(first_id == 6);  // kIdShowWindow
  }

  // Playback state adds the track header, controls and separators.
  notifier->SetPlaybackState(true, true, "Track", "Artist");
  g_autoptr(GVariant) layout2 = CallMenu(bus, service.c_str(), "GetLayout",
                                         g_variant_new("(ii@as)", 0, -1,
                                                       EmptyStringArray()));
  assert(layout2 != nullptr);
  {
    g_autoptr(GVariant) root = g_variant_get_child_value(layout2, 1);
    g_autoptr(GVariant) children = g_variant_get_child_value(root, 2);
    assert(g_variant_n_children(children) == 8);
  }

  // Clicking "Show window" (id 6) and "Quit" (id 8) reaches the callbacks;
  // unknown ids are validated away and must be inert. The inert track header
  // (id 1) likewise does nothing.
  g_autoptr(GVariant) click = CallMenu(
      bus, service.c_str(), "Event",
      g_variant_new("(isvu)", 6, "clicked", g_variant_new_string(""), 0u));
  assert(click != nullptr);
  assert(state.show_window);
  assert(!state.quit);
  g_autoptr(GVariant) bogus = CallMenu(
      bus, service.c_str(), "Event",
      g_variant_new("(isvu)", 999, "clicked", g_variant_new_string(""), 0u));
  assert(bogus != nullptr);
  assert(!state.quit);
  g_autoptr(GVariant) inert = CallMenu(
      bus, service.c_str(), "Event",
      g_variant_new("(isvu)", 1, "clicked", g_variant_new_string(""), 0u));
  assert(inert != nullptr);
  assert(!state.quit);
  // Play/pause routes through the command callback, not the app callbacks.
  g_autoptr(GVariant) toggle = CallMenu(
      bus, service.c_str(), "Event",
      g_variant_new("(isvu)", 3, "clicked", g_variant_new_string(""), 0u));
  assert(toggle != nullptr);
  assert(state.command_toggle);
  g_autoptr(GVariant) quit_click = CallMenu(
      bus, service.c_str(), "Event",
      g_variant_new("(isvu)", 8, "clicked", g_variant_new_string(""), 0u));
  assert(quit_click != nullptr);
  assert(state.quit);

  // Xdg activation tokens are stored and handed to Activate exactly once.
  g_autoptr(GVariant) token_reply = CallItem(
      bus, service.c_str(), "org.kde.StatusNotifierItem",
      "ProvideXdgActivationToken", g_variant_new("(s)", "wayland-token-1"));
  assert(token_reply != nullptr);
  g_autoptr(GVariant) activate_reply = CallItem(
      bus, service.c_str(), "org.kde.StatusNotifierItem", "Activate",
      g_variant_new("(ii)", 0, 0));
  assert(activate_reply != nullptr);
  assert(state.activated);
  assert(state.activation_token == "wayland-token-1");
  // Consumed: a second activation gets no stale token.
  state.activated = false;
  g_autoptr(GVariant) activate_reply2 = CallItem(
      bus, service.c_str(), "org.kde.StatusNotifierItem", "Activate",
      g_variant_new("(ii)", 0, 0));
  assert(activate_reply2 != nullptr);
  assert(state.activated);
  assert(state.activation_token.empty());

  // The watcher vanishing while registered drops registration and notifies,
  // so the app can restore a hidden window.
  watcher.Vanish();
  Pump();
  assert(!notifier->registered());
  assert(state.tray_lost);

  // A reappearing watcher re-registers the item on its own.
  state.tray_lost = false;
  watcher.Appear();
  Pump();
  assert(notifier->registered());
  assert(!state.tray_lost);

  // Disabling unexports: the name leaves the bus and registration ends
  // without a tray_lost notification (the app orchestrates that itself).
  notifier->SetEnabled(false);
  Pump();
  assert(!notifier->registered());
  assert(!state.tray_lost);
  assert(FindItemService(bus).empty());

  // Re-enabling while the watcher is up registers again.
  notifier->SetEnabled(true);
  Pump();
  assert(notifier->registered());

  // Teardown with a live registration must be clean: no crash, and the name
  // leaves the bus, so panels drop the icon instead of showing a stale one.
  delete notifier;
  Pump();
  assert(FindItemService(bus).empty());
  printf("StatusNotifier smoke test passed\n");

  watcher.Stop();
  g_object_unref(bus);
  return 0;
}
