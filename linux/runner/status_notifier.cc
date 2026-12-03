#include "status_notifier.h"

#include <gdk-pixbuf/gdk-pixbuf.h>

#include <cstring>
#include <utility>

namespace {

constexpr char kWatcherService[] = "org.kde.StatusNotifierWatcher";
constexpr char kWatcherPath[] = "/StatusNotifierWatcher";
constexpr char kWatcherInterface[] = "org.kde.StatusNotifierWatcher";
constexpr char kItemPath[] = "/StatusNotifierItem";
constexpr char kMenuPath[] = "/MenuBar";
constexpr char kItemInterface[] = "org.kde.StatusNotifierItem";
constexpr char kMenuInterface[] = "com.canonical.dbusmenu";

constexpr char kItemIntrospectionXml[] = R"xml(
<node>
  <interface name="org.kde.StatusNotifierItem">
    <method name="Activate">
      <arg type="i" direction="in"/>
      <arg type="i" direction="in"/>
    </method>
    <method name="SecondaryActivate">
      <arg type="i" direction="in"/>
      <arg type="i" direction="in"/>
    </method>
    <method name="ContextMenu">
      <arg type="i" direction="in"/>
      <arg type="i" direction="in"/>
    </method>
    <method name="Scroll">
      <arg type="i" direction="in"/>
      <arg type="s" direction="in"/>
    </method>
    <method name="ProvideXdgActivationToken">
      <arg type="s" direction="in"/>
    </method>
    <signal name="NewTitle"/>
    <signal name="NewIcon"/>
    <signal name="NewAttentionIcon"/>
    <signal name="NewOverlayIcon"/>
    <signal name="NewToolTip"/>
    <signal name="NewStatus">
      <arg type="s"/>
    </signal>
    <property name="Category" type="s" access="read"/>
    <property name="Id" type="s" access="read"/>
    <property name="Title" type="s" access="read"/>
    <property name="Status" type="s" access="read"/>
    <property name="WindowId" type="i" access="read"/>
    <property name="IconThemePath" type="s" access="read"/>
    <property name="IconName" type="s" access="read"/>
    <property name="IconPixmap" type="a(iiay)" access="read"/>
    <property name="OverlayIconName" type="s" access="read"/>
    <property name="OverlayIconPixmap" type="a(iiay)" access="read"/>
    <property name="AttentionIconName" type="s" access="read"/>
    <property name="AttentionIconPixmap" type="a(iiay)" access="read"/>
    <property name="AttentionMovieName" type="s" access="read"/>
    <property name="ToolTip" type="(sa(iiay)ss)" access="read"/>
    <property name="Menu" type="o" access="read"/>
    <property name="ItemIsMenu" type="b" access="read"/>
  </interface>
</node>
)xml";

constexpr char kMenuIntrospectionXml[] = R"xml(
<node>
  <interface name="com.canonical.dbusmenu">
    <method name="GetLayout">
      <arg type="i" direction="in"/>
      <arg type="i" direction="in"/>
      <arg type="as" direction="in"/>
      <arg type="u" direction="out"/>
      <arg type="(ia{sv}av)" direction="out"/>
    </method>
    <method name="GetGroupProperties">
      <arg type="ai" direction="in"/>
      <arg type="as" direction="in"/>
      <arg type="a(ia{sv})" direction="out"/>
    </method>
    <method name="GetProperty">
      <arg type="i" direction="in"/>
      <arg type="s" direction="in"/>
      <arg type="v" direction="out"/>
    </method>
    <method name="Event">
      <arg type="i" direction="in"/>
      <arg type="s" direction="in"/>
      <arg type="v" direction="in"/>
      <arg type="u" direction="in"/>
    </method>
    <method name="AboutToShow">
      <arg type="i" direction="in"/>
      <arg type="b" direction="out"/>
    </method>
    <signal name="ItemsPropertiesUpdated">
      <arg type="a(ia{sv})"/>
      <arg type="a(ias)"/>
    </signal>
    <signal name="LayoutUpdated">
      <arg type="u"/>
      <arg type="i"/>
    </signal>
    <property name="Version" type="u" access="read"/>
    <property name="Status" type="s" access="read"/>
    <property name="TextDirection" type="s" access="read"/>
    <property name="IconThemePath" type="as" access="read"/>
  </interface>
</node>
)xml";

GVariant* EmptyPixmapArray() {
  GVariantBuilder builder;
  g_variant_builder_init(&builder, G_VARIANT_TYPE("a(iiay)"));
  return g_variant_builder_end(&builder);
}

// Inside a Flatpak sandbox the session bus policy denies owning org.kde.*:
// the item lives inside the app's own bus namespace, which flatpak grants
// implicitly. See ypm_sni::MakeBusName for the naming itself.
std::string FlatpakId() {
  g_autoptr(GKeyFile) key_file = g_key_file_new();
  if (!g_key_file_load_from_file(key_file, "/.flatpak-info", G_KEY_FILE_NONE,
                                 nullptr)) {
    return "";
  }
  g_autofree gchar* name =
      g_key_file_get_string(key_file, "Application", "name", nullptr);
  return name != nullptr ? name : "";
}

bool FilterAllows(GVariant* filter, const char* name) {
  // An empty property filter means "all properties" in dbusmenu.
  if (filter == nullptr) return true;
  const gsize count = g_variant_n_children(filter);
  if (count == 0) return true;
  for (gsize i = 0; i < count; i++) {
    g_autoptr(GVariant) child = g_variant_get_child_value(filter, i);
    if (g_variant_is_of_type(child, G_VARIANT_TYPE_STRING) &&
        g_strcmp0(g_variant_get_string(child, nullptr), name) == 0) {
      return true;
    }
  }
  return false;
}

}  // namespace

StatusNotifier::StatusNotifier(Callbacks callbacks)
    : callbacks_(std::move(callbacks)) {
  watcher_watch_id_ =
      g_bus_watch_name(G_BUS_TYPE_SESSION, kWatcherService,
                       G_BUS_NAME_WATCHER_FLAGS_NONE, WatcherAppeared,
                       WatcherVanished, this, nullptr);
  LoadIcon();
}

StatusNotifier::~StatusNotifier() {
  TearDownBus();
  g_clear_pointer(&icon_pixmap_, g_variant_unref);
}

void StatusNotifier::SetEnabled(bool enabled) {
  enabled_ = enabled;
  if (!enabled_) {
    // No tray_lost notify: the app orchestrates keepRunning-off itself and
    // restores the window before calling this.
    DropRegistration(false);
    if (name_owner_id_ != 0) {
      g_bus_unown_name(name_owner_id_);
      name_owner_id_ = 0;
    }
    name_owned_ = false;
    return;
  }
  if (!EnsureBus()) return;
  if (name_owner_id_ == 0) {
    bus_name_ = ypm_sni::MakeBusName(
        FlatpakId(), g_dbus_connection_get_unique_name(connection_));
    // The unique-name suffix makes collisions impossible, so the default
    // (queuing) behavior never engages.
    name_owner_id_ = g_bus_own_name_on_connection(
        connection_, bus_name_.c_str(), G_BUS_NAME_OWNER_FLAGS_NONE,
        NameAcquired, NameLost, this, nullptr);
  }
  MaybeRegister();
}

void StatusNotifier::SetLabels(const std::string& show_window,
                               const std::string& quit,
                               const std::string& play,
                               const std::string& pause,
                               const std::string& prev,
                               const std::string& next) {
  bool changed = false;
  const std::pair<const std::string*, std::string*> entries[] = {
      {&show_window, &label_show_window_}, {&quit, &label_quit_},
      {&play, &label_play_},               {&pause, &label_pause_},
      {&prev, &label_prev_},               {&next, &label_next_},
  };
  for (const auto& entry : entries) {
    if (!entry.first->empty() && *entry.first != *entry.second) {
      *entry.second = *entry.first;
      changed = true;
    }
  }
  if (changed) EmitLayoutUpdated();
}

void StatusNotifier::SetPlaybackState(bool active, bool playing,
                                      const std::string& title,
                                      const std::string& artist) {
  const bool text_changed =
      title != playback_title_ || artist != playback_artist_;
  const bool changed = active != playback_active_ ||
                       playing != playback_playing_ || text_changed;
  if (!changed) return;
  playback_active_ = active;
  playback_playing_ = playing;
  playback_title_ = title;
  playback_artist_ = artist;
  EmitLayoutUpdated();
  if (text_changed) EmitNewToolTip();
}

// ── Bus and registration lifecycle ──

bool StatusNotifier::EnsureBus() {
  if (connection_ != nullptr) return item_registration_ != 0;
  g_autoptr(GError) error = nullptr;
  connection_ = g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, &error);
  if (connection_ == nullptr) {
    g_debug("StatusNotifier: session bus unavailable: %s",
            error != nullptr ? error->message : "unknown error");
    return false;
  }
  RegisterObjects();
  return item_registration_ != 0 && menu_registration_ != 0;
}

void StatusNotifier::RegisterObjects() {
  if (connection_ == nullptr) return;
  g_autoptr(GError) error = nullptr;
  item_info_ = g_dbus_node_info_new_for_xml(kItemIntrospectionXml, &error);
  if (item_info_ == nullptr) {
    g_warning("StatusNotifier item introspection failed: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }
  menu_info_ = g_dbus_node_info_new_for_xml(kMenuIntrospectionXml, &error);
  if (menu_info_ == nullptr) {
    g_warning("StatusNotifier menu introspection failed: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }

  static const GDBusInterfaceVTable item_vtable = {
      ItemMethodCall, ItemGetProperty, nullptr,
  };
  static const GDBusInterfaceVTable menu_vtable = {
      MenuMethodCall, MenuGetProperty, nullptr,
  };

  GDBusInterfaceInfo* item_interface =
      g_dbus_node_info_lookup_interface(item_info_, kItemInterface);
  item_registration_ = g_dbus_connection_register_object(
      connection_, kItemPath, item_interface, &item_vtable, this, nullptr,
      &error);
  if (item_registration_ == 0) {
    g_warning("StatusNotifier item object registration failed: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }

  GDBusInterfaceInfo* menu_interface =
      g_dbus_node_info_lookup_interface(menu_info_, kMenuInterface);
  menu_registration_ = g_dbus_connection_register_object(
      connection_, kMenuPath, menu_interface, &menu_vtable, this, nullptr,
      &error);
  if (menu_registration_ == 0) {
    g_warning("StatusNotifier menu object registration failed: %s",
              error != nullptr ? error->message : "unknown error");
    g_dbus_connection_unregister_object(connection_, item_registration_);
    item_registration_ = 0;
  }
}

void StatusNotifier::MaybeRegister() {
  if (!enabled_ || registered_ || !watcher_present_ || !name_owned_ ||
      connection_ == nullptr) {
    return;
  }
  TryRegister();
}

void StatusNotifier::TryRegister() {
  // Synchronous with a short timeout, like MPRIS's bus name request: the
  // watcher is a host service on the same bus and answers immediately when
  // healthy. Sync also keeps registration state exact, which hiding the
  // window depends on; an async race could hide with the icon never shown.
  g_autoptr(GError) error = nullptr;
  g_autoptr(GVariant) reply = g_dbus_connection_call_sync(
      connection_, kWatcherService, kWatcherPath, kWatcherInterface,
      "RegisterStatusNotifierItem", g_variant_new("(s)", bus_name_.c_str()),
      nullptr, G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, &error);
  if (reply == nullptr) {
    // A normal configuration: no host (or a broken one). g_debug, not
    // g_warning — vanilla GNOME has no tray at all by design.
    g_debug("StatusNotifier registration not accepted: %s",
            error != nullptr ? error->message : "unknown error");
    return;
  }
  registered_ = true;
}

void StatusNotifier::DropRegistration(bool notify) {
  if (!registered_) return;
  registered_ = false;
  if (notify && callbacks_.tray_lost) callbacks_.tray_lost();
}

void StatusNotifier::TearDownBus() {
  DropRegistration(false);
  if (watcher_watch_id_ != 0) {
    g_bus_unwatch_name(watcher_watch_id_);
    watcher_watch_id_ = 0;
  }
  if (name_owner_id_ != 0) {
    g_bus_unown_name(name_owner_id_);
    name_owner_id_ = 0;
  }
  if (item_registration_ != 0 && connection_ != nullptr) {
    g_dbus_connection_unregister_object(connection_, item_registration_);
    item_registration_ = 0;
  }
  if (menu_registration_ != 0 && connection_ != nullptr) {
    g_dbus_connection_unregister_object(connection_, menu_registration_);
    menu_registration_ = 0;
  }
  // GDBusNodeInfo is boxed, not a GObject (see issue #2622).
  g_clear_pointer(&item_info_, g_dbus_node_info_unref);
  g_clear_pointer(&menu_info_, g_dbus_node_info_unref);
  g_clear_object(&connection_);
}

// ── Watcher and name ownership callbacks ──

void StatusNotifier::WatcherAppeared(GDBusConnection* connection,
                                     const gchar* name,
                                     const gchar* name_owner,
                                     gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  self->watcher_present_ = true;
  self->MaybeRegister();
}

void StatusNotifier::WatcherVanished(GDBusConnection* connection,
                                     const gchar* name, gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  self->watcher_present_ = false;
  // The icon just disappeared from every panel. When it comes back (panel
  // restart, GNOME extension toggled) MaybeRegister re-registers.
  self->DropRegistration(true);
}

void StatusNotifier::NameAcquired(GDBusConnection* connection,
                                  const gchar* name, gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  self->name_owned_ = true;
  self->MaybeRegister();
}

void StatusNotifier::NameLost(GDBusConnection* connection, const gchar* name,
                              gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  self->name_owned_ = false;
  // A lost connection means the objects are unreachable either way: same
  // user-visible effect as the watcher vanishing.
  self->DropRegistration(true);
}

// ── StatusNotifierItem methods and properties ──

void StatusNotifier::ItemActivated() {
  if (callbacks_.activate) callbacks_.activate(activation_token_);
  // Tokens are one-shot: a stale token must never be reused for a later
  // activation.
  activation_token_.clear();
}

void StatusNotifier::ItemMethodCall(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* method_name,
    GVariant* parameters, GDBusMethodInvocation* invocation,
    gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  if (g_strcmp0(method_name, "Activate") == 0) {
    self->ItemActivated();
  } else if (g_strcmp0(method_name, "SecondaryActivate") == 0) {
    // Middle click toggles playback, mirroring the most useful tray shortcut
    // that needs no menu.
    if (self->callbacks_.send_command) {
      self->callbacks_.send_command("toggle", self->playback_playing_);
    }
  } else if (g_strcmp0(method_name, "ProvideXdgActivationToken") == 0) {
    // De-facto extension implemented by KDE and the GNOME AppIndicator
    // extension, essential for focus on Wayland. Treat as untrusted input:
    // only stored and handed back to GDK, never interpreted.
    const gchar* token = nullptr;
    g_variant_get(parameters, "(&s)", &token);
    if (token != nullptr && std::strlen(token) < 256) {
      self->activation_token_ = token;
    }
  }
  // ContextMenu and Scroll intentionally do nothing: the exported dbusmenu
  // is rendered by the host itself.
  g_dbus_method_invocation_return_value(invocation, nullptr);
}

GVariant* StatusNotifier::ItemGetProperty(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* property_name, GError** error,
    gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  if (g_strcmp0(property_name, "Category") == 0) {
    return g_variant_new_string("ApplicationStatus");
  }
  if (g_strcmp0(property_name, "Id") == 0) {
    return g_variant_new_string("YesPlayMusic");
  }
  if (g_strcmp0(property_name, "Title") == 0) {
    return g_variant_new_string("YesPlayMusic");
  }
  if (g_strcmp0(property_name, "Status") == 0) {
    return g_variant_new_string("Active");
  }
  if (g_strcmp0(property_name, "WindowId") == 0) {
    return g_variant_new_int32(0);
  }
  if (g_strcmp0(property_name, "IconName") == 0) {
    return g_variant_new_string("yesplaymusic");
  }
  if (g_strcmp0(property_name, "IconPixmap") == 0) {
    return self->icon_pixmap_ != nullptr ? g_variant_ref(self->icon_pixmap_)
                                         : EmptyPixmapArray();
  }
  if (g_strcmp0(property_name, "ToolTip") == 0) {
    std::string text = "YesPlayMusic";
    if (self->playback_active_ && !self->playback_title_.empty()) {
      text = self->playback_title_;
      if (!self->playback_artist_.empty()) {
        text += " - " + self->playback_artist_;
      }
    }
    GVariant* pixmap = self->icon_pixmap_ != nullptr
                           ? g_variant_ref(self->icon_pixmap_)
                           : EmptyPixmapArray();
    return g_variant_new("(s@a(iiay)ss)", "yesplaymusic", pixmap,
                         text.c_str(), "");
  }
  if (g_strcmp0(property_name, "Menu") == 0) {
    return g_variant_new_object_path(kMenuPath);
  }
  if (g_strcmp0(property_name, "ItemIsMenu") == 0) {
    // false so KDE restores on a single left click (Activate). GNOME's
    // extension opens the menu on single click regardless; that is host
    // policy the app cannot and should not override.
    return g_variant_new_boolean(FALSE);
  }
  if (g_strcmp0(property_name, "IconThemePath") == 0 ||
      g_strcmp0(property_name, "OverlayIconName") == 0 ||
      g_strcmp0(property_name, "AttentionIconName") == 0 ||
      g_strcmp0(property_name, "AttentionMovieName") == 0) {
    return g_variant_new_string("");
  }
  if (g_strcmp0(property_name, "OverlayIconPixmap") == 0 ||
      g_strcmp0(property_name, "AttentionIconPixmap") == 0) {
    return EmptyPixmapArray();
  }
  return nullptr;
}

// ── com.canonical.dbusmenu ──

std::vector<ypm_sni::MenuItem> StatusNotifier::CurrentMenu() const {
  return ypm_sni::BuildMenu(playback_active_, playback_playing_,
                            playback_title_, playback_artist_, label_prev_,
                            label_play_, label_pause_, label_next_,
                            label_show_window_, label_quit_);
}

void StatusNotifier::AddMenuProperties(GVariantBuilder* builder,
                                       const ypm_sni::MenuItem& item,
                                       GVariant* property_filter) const {
  if (!item.type.empty() && FilterAllows(property_filter, "type")) {
    g_variant_builder_add(builder, "{sv}", "type",
                          g_variant_new_string(item.type.c_str()));
  }
  if (!item.label.empty() && FilterAllows(property_filter, "label")) {
    const std::string label = ypm_sni::EscapeMnemonic(item.label);
    g_variant_builder_add(builder, "{sv}", "label",
                          g_variant_new_string(label.c_str()));
  }
  if (FilterAllows(property_filter, "enabled")) {
    g_variant_builder_add(builder, "{sv}", "enabled",
                          g_variant_new_boolean(item.enabled));
  }
  if (FilterAllows(property_filter, "visible")) {
    g_variant_builder_add(builder, "{sv}", "visible",
                          g_variant_new_boolean(item.visible));
  }
}

void StatusNotifier::HandleMenuEvent(int id, const gchar* event_id) {
  if (g_strcmp0(event_id, "clicked") != 0) return;
  // Validate the id before acting: anything on the session bus can send
  // events, and unknown ids must be inert.
  if (!ypm_sni::IsActionableMenuId(id)) return;
  constexpr int kIdPrevious = 2;
  constexpr int kIdPlayPause = 3;
  constexpr int kIdNext = 4;
  constexpr int kIdShowWindow = 6;
  constexpr int kIdQuit = 8;
  switch (id) {
    case kIdShowWindow:
      if (callbacks_.show_window) callbacks_.show_window();
      break;
    case kIdQuit:
      if (callbacks_.quit) callbacks_.quit();
      break;
    case kIdPrevious:
      if (callbacks_.send_command) {
        callbacks_.send_command("previous", playback_playing_);
      }
      break;
    case kIdNext:
      if (callbacks_.send_command) {
        callbacks_.send_command("next", playback_playing_);
      }
      break;
    case kIdPlayPause:
      if (callbacks_.send_command) {
        callbacks_.send_command("toggle", playback_playing_);
      }
      break;
  }
}

void StatusNotifier::MenuMethodCall(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* method_name,
    GVariant* parameters, GDBusMethodInvocation* invocation,
    gpointer user_data) {
  StatusNotifier* self = static_cast<StatusNotifier*>(user_data);
  if (g_strcmp0(method_name, "GetLayout") == 0) {
    int parent_id = 0;
    int depth = 0;
    g_autoptr(GVariant) filter = nullptr;
    g_variant_get(parameters, "(ii@as)", &parent_id, &depth, &filter);
    const std::vector<ypm_sni::MenuItem> items = self->CurrentMenu();
    GVariant* node = nullptr;
    if (parent_id == 0) {
      const ypm_sni::MenuItem root = {0, "", "", true, true};
      node = ypm_sni::BuildLayoutNode(root, items, depth);
    } else {
      for (const auto& item : items) {
        if (item.id == parent_id) {
          node = ypm_sni::BuildLayoutNode(item, items, depth);
          break;
        }
      }
    }
    if (node == nullptr) {
      // Unknown parent: an invisible inert node keeps hosts from failing on
      // layout races (the menu changed between LayoutUpdated and GetLayout).
      const ypm_sni::MenuItem empty = {parent_id, "", "", false, false};
      const std::vector<ypm_sni::MenuItem> none;
      node = ypm_sni::BuildLayoutNode(empty, none, 0);
    }
    g_dbus_method_invocation_return_value(
        invocation, g_variant_new("(u@(ia{sv}av))", self->layout_revision_,
                                  node));
    return;
  }
  if (g_strcmp0(method_name, "GetGroupProperties") == 0) {
    g_autoptr(GVariant) ids = nullptr;
    g_autoptr(GVariant) filter = nullptr;
    g_variant_get(parameters, "(@ai@as)", &ids, &filter);
    const std::vector<ypm_sni::MenuItem> items = self->CurrentMenu();
    GVariantBuilder out;
    g_variant_builder_init(&out, G_VARIANT_TYPE("a(ia{sv})"));
    const gsize count = ids != nullptr ? g_variant_n_children(ids) : 0;
    for (gsize i = 0; i < count; i++) {
      g_autoptr(GVariant) id_value = g_variant_get_child_value(ids, i);
      const int id = g_variant_get_int32(id_value);
      for (const auto& item : items) {
        if (item.id != id) continue;
        GVariantBuilder properties;
        g_variant_builder_init(&properties, G_VARIANT_TYPE("a{sv}"));
        self->AddMenuProperties(&properties, item, filter);
        g_variant_builder_add(&out, "(i@a{sv})", id,
                              g_variant_builder_end(&properties));
        break;
      }
    }
    g_dbus_method_invocation_return_value(
        invocation,
        g_variant_new("(@a(ia{sv}))", g_variant_builder_end(&out)));
    return;
  }
  if (g_strcmp0(method_name, "GetProperty") == 0) {
    int id = 0;
    const gchar* name = nullptr;
    g_variant_get(parameters, "(i&s)", &id, &name);
    const std::vector<ypm_sni::MenuItem> items = self->CurrentMenu();
    for (const auto& item : items) {
      if (item.id != id) continue;
      GVariantBuilder properties;
      g_variant_builder_init(&properties, G_VARIANT_TYPE("a{sv}"));
      self->AddMenuProperties(&properties, item, nullptr);
      g_autoptr(GVariant) dict =
          g_variant_ref_sink(g_variant_builder_end(&properties));
      g_autoptr(GVariant) inner = g_variant_lookup_value(dict, name, nullptr);
      if (inner != nullptr) {
        // The reply argument is the bare property value wrapped in the
        // method's variant: exactly one wrapping layer.
        g_dbus_method_invocation_return_value(
            invocation, g_variant_new("(v)", inner));
      } else {
        g_dbus_method_invocation_return_error_literal(
            invocation, G_DBUS_ERROR, G_DBUS_ERROR_INVALID_ARGS,
            "Unknown dbusmenu property");
      }
      return;
    }
    g_dbus_method_invocation_return_error_literal(
        invocation, G_DBUS_ERROR, G_DBUS_ERROR_INVALID_ARGS,
        "Unknown dbusmenu item");
    return;
  }
  if (g_strcmp0(method_name, "Event") == 0) {
    int id = 0;
    const gchar* event_id = nullptr;
    g_autoptr(GVariant) data = nullptr;
    guint32 timestamp = 0;
    g_variant_get(parameters, "(i&svu)", &id, &event_id, &data, &timestamp);
    self->HandleMenuEvent(id, event_id);
    g_dbus_method_invocation_return_value(invocation, nullptr);
    return;
  }
  if (g_strcmp0(method_name, "AboutToShow") == 0) {
    // The layout is always current (LayoutUpdated is emitted on every
    // change), so the host never needs a refresh because of this call.
    g_dbus_method_invocation_return_value(invocation,
                                          g_variant_new("(b)", FALSE));
    return;
  }
  g_dbus_method_invocation_return_error_literal(
      invocation, G_DBUS_ERROR, G_DBUS_ERROR_UNKNOWN_METHOD,
      "Unknown dbusmenu method");
}

GVariant* StatusNotifier::MenuGetProperty(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* property_name, GError** error,
    gpointer user_data) {
  if (g_strcmp0(property_name, "Version") == 0) {
    // The long-implemented dbusmenu protocol revision; both KDE and the
    // GNOME extension accept it.
    return g_variant_new_uint32(3);
  }
  if (g_strcmp0(property_name, "Status") == 0) {
    return g_variant_new_string("normal");
  }
  if (g_strcmp0(property_name, "TextDirection") == 0) {
    return g_variant_new_string("ltr");
  }
  if (g_strcmp0(property_name, "IconThemePath") == 0) {
    GVariantBuilder builder;
    g_variant_builder_init(&builder, G_VARIANT_TYPE("as"));
    return g_variant_builder_end(&builder);
  }
  return nullptr;
}

// ── Signals ──

void StatusNotifier::EmitLayoutUpdated() {
  if (connection_ == nullptr || menu_registration_ == 0) return;
  layout_revision_++;
  g_autoptr(GError) error = nullptr;
  g_dbus_connection_emit_signal(
      connection_, nullptr, kMenuPath, kMenuInterface, "LayoutUpdated",
      g_variant_new("(ui)", layout_revision_, 0), &error);
  if (error != nullptr) {
    g_debug("StatusNotifier LayoutUpdated failed: %s", error->message);
  }
}

void StatusNotifier::EmitNewToolTip() {
  if (connection_ == nullptr || item_registration_ == 0) return;
  g_autoptr(GError) error = nullptr;
  g_dbus_connection_emit_signal(connection_, nullptr, kItemPath,
                                kItemInterface, "NewToolTip", nullptr, &error);
  if (error != nullptr) {
    g_debug("StatusNotifier NewToolTip failed: %s", error->message);
  }
}

// ── Icon pixmap ──

void StatusNotifier::LoadIcon() {
  // Same resolution as the window icon: the bundled data/yesplaymusic.png
  // next to the executable. IconName remains as the themed fallback either
  // way; the pixmap matters for hosts that don't resolve icon names.
  g_autofree gchar* exe = g_file_read_link("/proc/self/exe", nullptr);
  g_autofree gchar* dir = exe != nullptr ? g_path_get_dirname(exe) : nullptr;
  if (dir == nullptr) return;
  g_autofree gchar* path =
      g_build_filename(dir, "data", "yesplaymusic.png", nullptr);
  g_autoptr(GdkPixbuf) loaded = gdk_pixbuf_new_from_file(path, nullptr);
  if (loaded == nullptr) return;
  GdkPixbuf* source = loaded;
  if (!gdk_pixbuf_get_has_alpha(source)) {
    source = gdk_pixbuf_add_alpha(loaded, FALSE, 0, 0, 0);
    if (source == nullptr) return;
  }

  static constexpr int kSizes[] = {48, 32, 24};
  GVariantBuilder entries;
  g_variant_builder_init(&entries, G_VARIANT_TYPE("a(iiay)"));
  for (int size : kSizes) {
    g_autoptr(GdkPixbuf) scaled =
        gdk_pixbuf_scale_simple(source, size, size, GDK_INTERP_BILINEAR);
    if (scaled == nullptr) continue;
    const int width = gdk_pixbuf_get_width(scaled);
    const int height = gdk_pixbuf_get_height(scaled);
    const int stride = gdk_pixbuf_get_rowstride(scaled);
    const int channels = gdk_pixbuf_get_n_channels(scaled);
    const guchar* pixels = gdk_pixbuf_get_pixels(scaled);

    // The spec's ARGB32 is Qt's non-premultiplied format serialized in
    // network byte order: alpha first, then red, green, blue.
    GVariantBuilder bytes;
    g_variant_builder_init(&bytes, G_VARIANT_TYPE("ay"));
    for (int y = 0; y < height; y++) {
      const guchar* row = pixels + y * stride;
      for (int x = 0; x < width; x++) {
        const guchar* px = row + x * channels;
        const guchar alpha = channels == 4 ? px[3] : 0xFF;
        g_variant_builder_add(&bytes, "y", alpha);
        g_variant_builder_add(&bytes, "y", px[0]);
        g_variant_builder_add(&bytes, "y", px[1]);
        g_variant_builder_add(&bytes, "y", px[2]);
      }
    }
    g_variant_builder_add(&entries, "(ii@ay)", width, height,
                          g_variant_builder_end(&bytes));
  }
  if (source != loaded) g_object_unref(source);
  icon_pixmap_ = g_variant_ref_sink(g_variant_builder_end(&entries));
}
