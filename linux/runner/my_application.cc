#include "my_application.h"

#include <algorithm>

#include <flutter_linux/flutter_linux.h>
#ifdef GDK_WINDOWING_X11
#include <gdk/gdkx.h>
#endif
#ifdef GDK_WINDOWING_WAYLAND
#include <gdk/gdkwayland.h>
#endif
#include <vector>

#include "app_dir_name.h"
#include "flutter/generated_plugin_registrant.h"
#include "mpris_media_session.h"
#include "status_notifier.h"
#include "web_sign_in.h"
#include "window_placement.h"

struct _MyApplication {
  GtkApplication parent_instance;
  char** dart_entrypoint_arguments;
  // "yesplaymusic/window": settings the window needs from Dart.
  FlMethodChannel* window_channel;
  // "yesplaymusic/hotkeys": global hotkey channel (graceful no-op on Linux).
  FlMethodChannel* hotkey_channel;
  // "yesplaymusic/notifications": freedesktop D-Bus desktop notifications.
  FlMethodChannel* notification_channel;
  // "yesplaymusic/websignin": isolated browser sign-in helper process.
  WebSignInController* web_sign_in;
  // MPRIS media-session object at /org/mpris/MediaPlayer2.
  MprisMediaSession* media_session;
  // org.kde.StatusNotifierItem tray icon (issue #2530). Registers only
  // while a StatusNotifierWatcher accepts it.
  StatusNotifier* tray;
  GDBusConnection* session_bus;
  guint32 notification_id;
  // Settings → "keep running after closing the window". With a registered
  // tray icon closing hides the window; without one it minimizes instead.
  gboolean keep_running;
  // Explicit quit (tray menu, MPRIS Quit): bypasses the hide-on-close path
  // if a delete-event ever arrives while tearing down.
  gboolean quitting;
  // The main window, and the pending debounced write of its frame.
  GtkWindow* window;
  guint save_frame_source;
};

G_DEFINE_TYPE(MyApplication, my_application, GTK_TYPE_APPLICATION)

// ── Window frame across launches (issue #2526) ──
// window.json in the app's data folder (AppState.supportDir on the Dart
// side); the rules for fitting it to the monitors are shared with macOS and
// Windows: native/window_placement.h. Coordinates are GDK's logical pixels.

// Moving or resizing sends a stream of configure events; the frame is written
// once they've stopped for this long (and when the window goes away).
constexpr guint kSaveFrameDelayMs = 500;

static gchar* window_frame_path() {
  return g_build_filename(g_get_user_data_dir(), YPM_APP_DIR_NAME,
                          "window.json", nullptr);
}

// Only X11 lets an application place its own window; under Wayland the
// compositor does, and the position GTK reports is meaningless.
static gboolean can_position_windows(GdkDisplay* display) {
#ifdef GDK_WINDOWING_X11
  return GDK_IS_X11_DISPLAY(display);
#else
  return FALSE;
#endif
}

// Sizes (and on X11 positions) |window| as it was last time, fitted to the
// monitors there are now. Called before the window is first shown.
static void restore_window_frame(GtkWindow* window) {
  GdkDisplay* display = gtk_widget_get_display(GTK_WIDGET(window));
  GdkMonitor* primary = gdk_display_get_primary_monitor(display);
  std::vector<ypm_screen> screens;
  int primary_index = 0;
  const int count = gdk_display_get_n_monitors(display);
  for (int i = 0; i < count; i++) {
    GdkMonitor* monitor = gdk_display_get_monitor(display, i);
    if (monitor == nullptr) continue;
    GdkRectangle work;  // without panels and docks
    gdk_monitor_get_workarea(monitor, &work);
    if (monitor == primary) primary_index = static_cast<int>(screens.size());
    ypm_screen screen = {};
    screen.work = ypm_wp_rect(work.x, work.y, work.width, work.height);
    screen.scale = 1;
    screens.push_back(screen);
  }

  ypm_rect saved = ypm_wp_rect(0, 0, 0, 0);
  int flags = 0;
  g_autofree gchar* path = window_frame_path();
  g_autofree gchar* text = nullptr;
  gsize length = 0;
  if (g_file_get_contents(path, &text, &length, nullptr) && length < 4096) {
    flags = ypm_window_parse(text, &saved);
  }
  const gboolean positioned = can_position_windows(display);
  if (!positioned) flags &= ~YPM_WINDOW_HAS_POSITION;

  const ypm_window_limits limits = ypm_window_default_limits();
  ypm_rect out = ypm_wp_rect(0, 0, 0, 0);
  const int placed =
      ypm_window_place(&saved, flags, screens.data(),
                       static_cast<int>(screens.size()), primary_index,
                       &limits, &out);
  if (placed == YPM_PLACE_NONE) return;
  gtk_window_set_default_size(window, static_cast<gint>(lround(out.width)),
                              static_cast<gint>(lround(out.height)));
  // Nothing saved: leave the first position to the window manager, as before.
  if (positioned && placed != YPM_PLACE_DEFAULT) {
    gtk_window_move(window, static_cast<gint>(lround(out.x)),
                    static_cast<gint>(lround(out.y)));
  }
}

// Writes the window's frame, unless it's maximized, full screen, minimized or
// tiled: then the last normal frame stays on disk.
static void save_window_frame(MyApplication* self) {
  if (self->save_frame_source != 0) {
    g_source_remove(self->save_frame_source);
    self->save_frame_source = 0;
  }
  GtkWindow* window = self->window;
  if (window == nullptr) return;
  GdkWindow* gdk_window = gtk_widget_get_window(GTK_WIDGET(window));
  if (gdk_window == nullptr) return;
  const GdkWindowState gdk_state = gdk_window_get_state(gdk_window);
  int state = 0;
  if (gdk_state & GDK_WINDOW_STATE_ICONIFIED) state |= YPM_WINDOW_MINIMIZED;
  if (gdk_state & GDK_WINDOW_STATE_MAXIMIZED) state |= YPM_WINDOW_MAXIMIZED;
  if (gdk_state & GDK_WINDOW_STATE_FULLSCREEN) state |= YPM_WINDOW_FULLSCREEN;
  if (gdk_state & GDK_WINDOW_STATE_TILED) state |= YPM_WINDOW_TILED;
  gint x = 0, y = 0, width = 0, height = 0;
  gtk_window_get_position(window, &x, &y);
  gtk_window_get_size(window, &width, &height);
  const gboolean positioned =
      can_position_windows(gtk_widget_get_display(GTK_WIDGET(window)));
  char json[256];
  const int n = ypm_window_save_json(ypm_wp_rect(x, y, width, height), 1,
                                     state, positioned, json, sizeof(json));
  if (n <= 0) return;
  g_autofree gchar* path = window_frame_path();
  g_autofree gchar* dir = g_path_get_dirname(path);
  g_mkdir_with_parents(dir, 0700);
  // Atomic: written to a temporary file, then renamed over the old one.
  g_file_set_contents(path, json, n, nullptr);
}

static gboolean save_window_frame_cb(gpointer user_data) {
  MyApplication* self = MY_APPLICATION(user_data);
  self->save_frame_source = 0;
  save_window_frame(self);
  return G_SOURCE_REMOVE;
}

static gboolean configure_event_cb(GtkWidget* widget, GdkEventConfigure* event,
                                   MyApplication* self) {
  if (self->save_frame_source != 0) g_source_remove(self->save_frame_source);
  self->save_frame_source =
      g_timeout_add(kSaveFrameDelayMs, save_window_frame_cb, self);
  return FALSE;
}

static gboolean window_state_event_cb(GtkWidget* widget,
                                      GdkEventWindowState* event,
                                      MyApplication* self) {
  // Maximizing etc. also sends configure events with the new frame; drop the
  // pending write so it can't catch the window mid-change.
  const GdkWindowState special =
      static_cast<GdkWindowState>(GDK_WINDOW_STATE_ICONIFIED |
                                  GDK_WINDOW_STATE_MAXIMIZED |
                                  GDK_WINDOW_STATE_FULLSCREEN |
                                  GDK_WINDOW_STATE_TILED);
  if ((event->new_window_state & special) && self->save_frame_source != 0) {
    g_source_remove(self->save_frame_source);
    self->save_frame_source = 0;
  }
  return FALSE;
}

static void window_destroy_cb(GtkWidget* widget, MyApplication* self) {
  save_window_frame(self);
  if (self->media_session != nullptr) self->media_session->SetWindow(nullptr);
  self->window = nullptr;
}

// Called when first Flutter frame received.
static void first_frame_cb(MyApplication* self, FlView* view) {
  gtk_widget_show(gtk_widget_get_toplevel(GTK_WIDGET(view)));
}

// ── Wayland scale changes (issue #2573) ──
// Flutter 3.50's Wayland renderer sets the wl_surface buffer scale only when
// its subsurface is created. FlView sends the engine the new pixel ratio
// on notify::scale-factor, but the subsurface keeps using the old scale, so
// the frame is shown half or double size after the window crosses monitors
// (flutter/flutter#196476). There is no public control for that subsurface,
// so find the renderer and realize it again, which makes a new subsurface at
// the current scale. Remove this when the oldest supported Flutter version
// has the upstream fix.
static void find_wayland_renderer(GtkWidget* widget, gpointer user_data) {
  GtkWidget** found = static_cast<GtkWidget**>(user_data);
  if (*found != nullptr) return;
  if (g_strcmp0(G_OBJECT_TYPE_NAME(widget), "FlViewRendererSubsurface") == 0) {
    *found = widget;
    return;
  }
  if (GTK_IS_CONTAINER(widget)) {
    gtk_container_forall(GTK_CONTAINER(widget), find_wayland_renderer,
                         user_data);
  }
}

static void view_scale_factor_changed_cb(GObject* object, GParamSpec*,
                                         gpointer) {
  FlView* view = FL_VIEW(object);
  GtkWidget* renderer = nullptr;
  find_wayland_renderer(GTK_WIDGET(view), &renderer);
  if (renderer == nullptr || !gtk_widget_get_realized(renderer)) return;

  // Realizing the renderer normally makes FlView start the engine. This is
  // the same renderer re-realizing, not a new engine view, so block that one
  // handler while GTK re-creates the renderer resources. If Flutter's
  // internal wiring changes and no such handler is present, leave the renderer
  // alone rather than risking an engine restart.
  const GSignalMatchType match =
      static_cast<GSignalMatchType>(G_SIGNAL_MATCH_ID | G_SIGNAL_MATCH_DATA);
  const guint realize = g_signal_lookup("realize", GTK_TYPE_WIDGET);
  if (g_signal_handlers_block_matched(renderer, match, realize, 0, nullptr,
                                      nullptr, view) == 0) {
    return;
  }
  const gboolean mapped = gtk_widget_get_mapped(renderer);
  gtk_widget_unrealize(renderer);
  gtk_widget_realize(renderer);
  g_signal_handlers_unblock_matched(renderer, match, realize, 0, nullptr,
                                    nullptr, view);
  if (mapped) gtk_widget_map(renderer);

  // Hidden unless G_MESSAGES_DEBUG is set: one line per scale change, useful
  // when triaging upstream compositor bugs without noisy production logs.
  g_debug("Recreated Flutter Wayland subsurface at scale factor %d",
          gtk_widget_get_scale_factor(GTK_WIDGET(view)));
}

static const gchar* lookup_string(FlValue* map, const gchar* key) {
  if (map == nullptr || fl_value_get_type(map) != FL_VALUE_TYPE_MAP) {
    return "";
  }
  FlValue* v = fl_value_lookup_string(map, key);
  if (v == nullptr || fl_value_get_type(v) != FL_VALUE_TYPE_STRING) {
    return "";
  }
  return fl_value_get_string(v);
}

static void restore_main_window(MyApplication* self, const gchar* token,
                                gboolean present);

static void window_method_cb(FlMethodChannel* channel, FlMethodCall* call,
                             gpointer user_data) {
  MyApplication* self = MY_APPLICATION(user_data);
  const gchar* method = fl_method_call_get_name(call);
  if (g_strcmp0(method, "close") == 0) {
    // Ctrl+W over the same channel as the Windows close button: the close
    // button's path, so the keep-running delete-event interceptor applies.
    gtk_window_close(self->window);
    fl_method_call_respond_success(call, nullptr, nullptr);
    return;
  }
  if (g_strcmp0(method, "prefs") != 0) {
    fl_method_call_respond_not_implemented(call, nullptr);
    return;
  }
  FlValue* args = fl_method_call_get_args(call);
  FlValue* keep = fl_value_get_type(args) == FL_VALUE_TYPE_MAP
                      ? fl_value_lookup_string(args, "keepRunning")
                      : nullptr;
  const gboolean was_running = self->keep_running;
  self->keep_running = keep != nullptr &&
                       fl_value_get_type(keep) == FL_VALUE_TYPE_BOOL &&
                       fl_value_get_bool(keep);
  if (self->tray != nullptr) {
    self->tray->SetLabels(lookup_string(args, "show"), lookup_string(args, "quit"),
                          lookup_string(args, "play"), lookup_string(args, "pause"),
                          lookup_string(args, "prev"), lookup_string(args, "next"));
    if (was_running && !self->keep_running) {
      // The tray may be the only way back to a hidden window: restore it
      // before the icon disappears (Windows parity).
      GtkWidget* window = GTK_WIDGET(self->window);
      if (window != nullptr && !gtk_widget_get_visible(window)) {
        restore_main_window(self, "", TRUE);
      }
    }
    self->tray->SetEnabled(self->keep_running);
  }
  fl_method_call_respond_success(call, nullptr, nullptr);
}

static void hotkey_method_cb(FlMethodChannel* channel, FlMethodCall* call,
                             gpointer user_data) {
  const gchar* method = fl_method_call_get_name(call);
  if (g_strcmp0(method, "register") == 0) {
    g_autoptr(FlValue) empty = fl_value_new_list();
    fl_method_call_respond_success(call, empty, nullptr);
  } else if (g_strcmp0(method, "unregisterAll") == 0) {
    fl_method_call_respond_success(call, nullptr, nullptr);
  } else {
    fl_method_call_respond_not_implemented(call, nullptr);
  }
}


static void notification_notify_cb(GObject* source, GAsyncResult* res,
                                   gpointer user_data) {
  MyApplication* self = MY_APPLICATION(user_data);
  g_autoptr(GVariant) reply = g_dbus_connection_call_finish(
      G_DBUS_CONNECTION(source), res, nullptr);
  if (reply != nullptr && g_variant_is_of_type(reply, G_VARIANT_TYPE("(u)"))) {
    guint32 id = 0;
    g_variant_get(reply, "(u)", &id);
    if (id != 0) self->notification_id = id;
  }
  g_object_unref(self);
}

static void notification_method_cb(FlMethodChannel* channel, FlMethodCall* call,
                                   gpointer user_data) {
  MyApplication* self = MY_APPLICATION(user_data);
  if (g_strcmp0(fl_method_call_get_name(call), "show") != 0) {
    fl_method_call_respond_not_implemented(call, nullptr);
    return;
  }
  FlValue* args = fl_method_call_get_args(call);
  const gchar* title = lookup_string(args, "title");
  if (title[0] != '\0') {
    const gchar* body = lookup_string(args, "body");
    const gchar* artwork = lookup_string(args, "artworkPath");
    const gchar* icon = artwork[0] != '\0' ? artwork : "yesplaymusic";
    if (self->session_bus == nullptr) {
      self->session_bus = g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, nullptr);
    }
    if (self->session_bus != nullptr) {
      GVariantBuilder actions;
      g_variant_builder_init(&actions, G_VARIANT_TYPE("as"));
      GVariantBuilder hints;
      g_variant_builder_init(&hints, G_VARIANT_TYPE("a{sv}"));
      g_variant_builder_add(&hints, "{sv}", "suppress-sound",
                            g_variant_new_boolean(TRUE));
      g_variant_builder_add(&hints, "{sv}", "transient",
                            g_variant_new_boolean(TRUE));
      g_variant_builder_add(&hints, "{sv}", "category",
                            g_variant_new_string("x-gnome.music"));
      g_dbus_connection_call(
          self->session_bus, "org.freedesktop.Notifications",
          "/org/freedesktop/Notifications", "org.freedesktop.Notifications",
          "Notify",
          g_variant_new("(susss@as@a{sv}i)", "YesPlayMusic",
                        self->notification_id, icon, title, body,
                        g_variant_builder_end(&actions),
                        g_variant_builder_end(&hints), -1),
          G_VARIANT_TYPE("(u)"), G_DBUS_CALL_FLAGS_NONE, 3000, nullptr,
          notification_notify_cb, g_object_ref(self));
    }
  }
  fl_method_call_respond_success(call, nullptr, nullptr);
}

// Brings the main window back from either of the two close states: hidden
// (tray active) or iconified (no tray). On Wayland the compositor requires
// an xdg-activation token before it will focus a window; hosts hand one to
// the item right before activating it. A token is consumed by GDK on the
// next activation request, so only install it when presenting now.
static void restore_main_window(MyApplication* self, const gchar* token,
                                gboolean present) {
  GtkWidget* window = GTK_WIDGET(self->window);
  if (window == nullptr) return;
#ifdef GDK_WINDOWING_WAYLAND
  GdkDisplay* display = gtk_widget_get_display(window);
  if (present && token != nullptr && token[0] != '\0' &&
      GDK_IS_WAYLAND_DISPLAY(display)) {
    gdk_wayland_display_set_startup_notification_id(display, token);
  }
#endif
  gtk_widget_show(window);
  gtk_window_deiconify(GTK_WINDOW(window));
  if (present) gtk_window_present(GTK_WINDOW(window));
}

static gboolean delete_event_cb(GtkWidget* window, GdkEvent* event,
                                MyApplication* self) {
  // The frame it has now, before it's hidden or destroyed.
  save_window_frame(self);
  if (self->quitting || !self->keep_running) return FALSE;
  // Only hide when the tray is actually on the panel; otherwise closing
  // keeps the old behavior and minimizes, so the window is never stranded.
  if (self->tray != nullptr && self->tray->registered()) {
    gtk_widget_hide(window);
  } else {
    gtk_window_iconify(GTK_WINDOW(window));
  }
  return TRUE;
}

static void set_window_size(GtkWindow* window) {
  int height = 900;
  GdkDisplay* display = gtk_widget_get_display(GTK_WIDGET(window));
  GdkMonitor* monitor = gdk_display_get_primary_monitor(display);
  if (monitor == nullptr) {
    monitor = gdk_display_get_monitor(display, 0);
  }
  if (monitor != nullptr) {
    GdkRectangle workarea;
    gdk_monitor_get_workarea(monitor, &workarea);
    // The hints constrain the client, so leave room for window manager
    // decorations, whose exact size is not known before the window is mapped.
    height = std::min(height, std::max(1, workarea.height - 64));
  }
  gtk_window_set_default_size(window, 1440, height);
  GdkGeometry hints = {};
  hints.min_width = 1280;
  hints.min_height = std::min(800, height);
  gtk_window_set_geometry_hints(window, nullptr, &hints, GDK_HINT_MIN_SIZE);
}

// Implements GApplication::activate.
static void my_application_activate(GApplication* application) {
  MyApplication* self = MY_APPLICATION(application);

  // Same default as Dart's keepRunning until the first prefs sync lands.
  self->keep_running = TRUE;

  // The UI is always dark, so ask the GTK theme for its dark variant too: the
  // titlebar and native dialogs (e.g. the folder picker) then match the app.
  g_object_set(gtk_settings_get_default(), "gtk-application-prefer-dark-theme",
               TRUE, nullptr);

  GtkWindow* window =
      GTK_WINDOW(gtk_application_window_new(GTK_APPLICATION(application)));
  set_window_size(window);
  // Where it was last time; the window is shown on Flutter's first frame.
  restore_window_frame(window);
  self->window = window;
  g_signal_connect(window, "configure-event", G_CALLBACK(configure_event_cb),
                   self);
  g_signal_connect(window, "window-state-event",
                   G_CALLBACK(window_state_event_cb), self);
  g_signal_connect(window, "destroy", G_CALLBACK(window_destroy_cb), self);
  // GTK invokes delete-event handlers in connection order. Connect before
  // FlView is realized so the runner's keep-running close interceptor is first.
  g_signal_connect(window, "delete-event", G_CALLBACK(delete_event_cb), self);

  // If you want to use a header bar, uncomment the following lines.
  // Header bars are commonly used in GNOME based desktop environments and
  // allow additional widgets to be added to the title bar.
  // See https://docs.gtk.org/gtk3/class.HeaderBar.html
  // GtkHeaderBar* header_bar = GTK_HEADER_BAR(gtk_header_bar_new());
  // gtk_widget_show(GTK_WIDGET(header_bar));
  // gtk_header_bar_set_show_close_button(header_bar, TRUE);
  // gtk_window_set_titlebar(window, GTK_WIDGET(header_bar));

  gtk_window_set_title(window, "YesPlayMusic");
  // 打包时图标装在 <可执行文件目录>/data/yesplaymusic.png；装进系统的话用主题图标
  g_autofree gchar* exe = g_file_read_link("/proc/self/exe", nullptr);
  g_autofree gchar* dir = exe ? g_path_get_dirname(exe) : nullptr;
  g_autofree gchar* icon =
      dir ? g_build_filename(dir, "data", "yesplaymusic.png", nullptr) : nullptr;
  if (icon == nullptr || !gtk_window_set_icon_from_file(window, icon, nullptr)) {
    gtk_window_set_icon_name(window, "yesplaymusic");
  }

  g_autoptr(FlDartProject) project = fl_dart_project_new();
  fl_dart_project_set_dart_entrypoint_arguments(
      project, self->dart_entrypoint_arguments);

  FlView* view = fl_view_new(project);
  GdkRGBA background_color;
  // Background defaults to black, override it here if necessary, e.g. #00000000
  // for transparent.
  gdk_rgba_parse(&background_color, "#0B0B0D");
  fl_view_set_background_color(view, &background_color);
  gtk_widget_show(GTK_WIDGET(view));
  gtk_container_add(GTK_CONTAINER(window), GTK_WIDGET(view));

  // Show the window when Flutter renders.
  // Requires the view to be realized so we can start rendering.
  g_signal_connect_swapped(view, "first-frame", G_CALLBACK(first_frame_cb),
                           self);
  g_signal_connect_after(view, "notify::scale-factor",
                         G_CALLBACK(view_scale_factor_changed_cb), nullptr);
  gtk_widget_realize(GTK_WIDGET(view));

  fl_register_plugins(FL_PLUGIN_REGISTRY(view));

  g_autoptr(FlStandardMethodCodec) codec = fl_standard_method_codec_new();
  g_clear_object(&self->window_channel);
  self->window_channel = fl_method_channel_new(
      fl_engine_get_binary_messenger(fl_view_get_engine(view)),
      "yesplaymusic/window", FL_METHOD_CODEC(codec));
  fl_method_channel_set_method_call_handler(self->window_channel,
                                            window_method_cb, self, nullptr);
  g_clear_object(&self->hotkey_channel);
  self->hotkey_channel = fl_method_channel_new(
      fl_engine_get_binary_messenger(fl_view_get_engine(view)),
      "yesplaymusic/hotkeys", FL_METHOD_CODEC(codec));
  fl_method_channel_set_method_call_handler(self->hotkey_channel,
                                            hotkey_method_cb, self, nullptr);
  g_clear_object(&self->notification_channel);
  self->notification_channel = fl_method_channel_new(
      fl_engine_get_binary_messenger(fl_view_get_engine(view)),
      "yesplaymusic/notifications", FL_METHOD_CODEC(codec));
  fl_method_channel_set_method_call_handler(
      self->notification_channel, notification_method_cb, self, nullptr);
  if (self->web_sign_in == nullptr) {
    self->web_sign_in = new WebSignInController(
        fl_engine_get_binary_messenger(fl_view_get_engine(view)));
  }
  FlBinaryMessenger* messenger = fl_engine_get_binary_messenger(fl_view_get_engine(view));
  if (self->media_session == nullptr) {
    self->media_session = new MprisMediaSession(messenger, window, application);
  } else {
    self->media_session->SetWindow(window);
  }
  if (self->tray == nullptr) {
    StatusNotifier::Callbacks callbacks;
    callbacks.activate = [self](const std::string& token) {
      restore_main_window(self, token.c_str(), TRUE);
    };
    callbacks.show_window = [self] { restore_main_window(self, "", TRUE); };
    callbacks.quit = [self] {
      self->quitting = TRUE;
      g_application_quit(G_APPLICATION(self));
    };
    callbacks.tray_lost = [self] {
      // Hiding is only safe while the tray is a way back: when the
      // registered tray vanishes, unhide the window or the user is stranded.
      // An iconified window is left alone — it still has a taskbar presence.
      GtkWidget* main = GTK_WIDGET(self->window);
      if (main != nullptr && !gtk_widget_get_visible(main)) {
        restore_main_window(self, "", TRUE);
      }
    };
    callbacks.send_command = [self](const char* method, bool playing) {
      if (self->media_session == nullptr) return;
      g_autoptr(FlValue) play = fl_value_new_bool(playing);
      self->media_session->SendCommand(method, play);
    };
    self->tray = new StatusNotifier(callbacks);
    self->tray->SetEnabled(self->keep_running);
    // The menu and tooltip mirror the MPRIS playback state; tray lifetimes
    // are managed here and the listener is cleared first in teardown.
    self->media_session->SetChangeListener([self] {
      if (self->tray == nullptr || self->media_session == nullptr) return;
      self->tray->SetPlaybackState(
          self->media_session->active(), self->media_session->playing(),
          self->media_session->title(), self->media_session->artist());
    });
  }

  gtk_widget_grab_focus(GTK_WIDGET(view));
}

// Implements GApplication::local_command_line.
static gboolean my_application_local_command_line(GApplication* application,
                                                  gchar*** arguments,
                                                  int* exit_status) {
  MyApplication* self = MY_APPLICATION(application);
  // Strip out the first argument as it is the binary name.
  self->dart_entrypoint_arguments = g_strdupv(*arguments + 1);

  g_autoptr(GError) error = nullptr;
  if (!g_application_register(application, nullptr, &error)) {
    g_warning("Failed to register: %s", error->message);
    *exit_status = 1;
    return TRUE;
  }

  g_application_activate(application);
  *exit_status = 0;

  return TRUE;
}

// Implements GApplication::startup.
static void my_application_startup(GApplication* application) {
  // MyApplication* self = MY_APPLICATION(object);

  // Perform any actions required at application startup.

  G_APPLICATION_CLASS(my_application_parent_class)->startup(application);
}

// Implements GApplication::shutdown.
static void my_application_shutdown(GApplication* application) {
  MyApplication* self = MY_APPLICATION(application);

  // Answer any pending sign-in method call and stop its helper before the
  // Flutter engine disappears with the application windows.
  delete self->web_sign_in;
  self->web_sign_in = nullptr;

  G_APPLICATION_CLASS(my_application_parent_class)->shutdown(application);
}

// Implements GObject::dispose.
static void my_application_dispose(GObject* object) {
  MyApplication* self = MY_APPLICATION(object);
  g_clear_pointer(&self->dart_entrypoint_arguments, g_strfreev);
  g_clear_object(&self->window_channel);
  g_clear_object(&self->hotkey_channel);
  g_clear_object(&self->notification_channel);
  delete self->web_sign_in;
  self->web_sign_in = nullptr;
  // The tray's callbacks capture this application and the media session's
  // change listener writes into the tray; clear the listener before either
  // side can outlive the other, then tear the tray's D-Bus objects down.
  if (self->media_session != nullptr) {
    self->media_session->SetChangeListener(nullptr);
  }
  // The tray's destruction can run D-Bus callbacks that reach back into the
  // media session (send_command), so it must not outlive it.
  delete self->tray;
  self->tray = nullptr;
  delete self->media_session;
  self->media_session = nullptr;
  g_clear_object(&self->session_bus);
  if (self->save_frame_source != 0) {
    g_source_remove(self->save_frame_source);
    self->save_frame_source = 0;
  }
  G_OBJECT_CLASS(my_application_parent_class)->dispose(object);
}

static void my_application_class_init(MyApplicationClass* klass) {
  G_APPLICATION_CLASS(klass)->activate = my_application_activate;
  G_APPLICATION_CLASS(klass)->local_command_line =
      my_application_local_command_line;
  G_APPLICATION_CLASS(klass)->startup = my_application_startup;
  G_APPLICATION_CLASS(klass)->shutdown = my_application_shutdown;
  G_OBJECT_CLASS(klass)->dispose = my_application_dispose;
}

static void my_application_init(MyApplication* self) {}

MyApplication* my_application_new() {
  // Set the program name to the application ID, which helps various systems
  // like GTK and desktop environments map this running application to its
  // corresponding .desktop file. This ensures better integration by allowing
  // the application to be recognized beyond its binary name.
  g_set_prgname(APPLICATION_ID);

  return MY_APPLICATION(g_object_new(my_application_get_type(),
                                     "application-id", APPLICATION_ID, "flags",
                                     G_APPLICATION_NON_UNIQUE, nullptr));
}
