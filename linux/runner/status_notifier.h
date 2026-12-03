#ifndef RUNNER_STATUS_NOTIFIER_H_
#define RUNNER_STATUS_NOTIFIER_H_

#include <gio/gio.h>

#include <cstdint>
#include <functional>
#include <string>
#include <vector>

#include "status_notifier_utils.h"

// org.kde.StatusNotifierItem + com.canonical.dbusmenu bridge for the Linux
// tray (issue #2530). Pure GIO: exports /StatusNotifierItem and /MenuBar on
// the session bus and registers with org.kde.StatusNotifierWatcher, which is
// implemented by KDE Plasma, the GNOME AppIndicator extension, XFCE,
// Cinnamon and others. If no watcher exists the tray simply never registers;
// callers must keep the iconify fallback alive — tray presence is
// conditional on Linux, and hiding the window with no tray strands the user.
class StatusNotifier {
 public:
  struct Callbacks {
    // Click/activate restore; token is the latest xdg-activation token the
    // host provided ("" when none, e.g. X11 or older hosts).
    std::function<void(const std::string& token)> activate;
    // Menu "Show window".
    std::function<void()> show_window;
    // Menu "Quit": must quit even while close-button hiding is active.
    std::function<void()> quit;
    // The registered tray disappeared (watcher gone, bus lost). If the
    // window is hidden the app must restore it here or the user is stranded.
    std::function<void()> tray_lost;
    // Routes playback menu clicks (toggle/previous/next) to Dart — the same
    // command path MPRIS uses. The bool argument is the current playing
    // state for previous/next, exactly what MPRIS sends.
    std::function<void(const char* method, bool playing)> send_command;
  };

  explicit StatusNotifier(Callbacks callbacks);
  ~StatusNotifier();

  StatusNotifier(const StatusNotifier&) = delete;
  StatusNotifier& operator=(const StatusNotifier&) = delete;

  // Enables/disables owning the bus name and registering with the watcher.
  // Disabled: the icon is gone from every panel; registered() false.
  void SetEnabled(bool enabled);
  bool enabled() const { return enabled_; }

  // True only while a watcher has accepted RegisterStatusNotifierItem. This
  // is the precondition for hiding the window instead of iconifying it.
  bool registered() const { return registered_; }

  // Localized menu labels from the window prefs payload. Empty strings keep
  // the current label.
  void SetLabels(const std::string& show_window, const std::string& quit,
                 const std::string& play, const std::string& pause,
                 const std::string& prev, const std::string& next);

  // Playback state mirrored from MprisMediaSession: feeds the menu's track
  // header and play/pause items plus the tooltip. Emits LayoutUpdated and
  // NewToolTip only when something the tray shows actually changed.
  void SetPlaybackState(bool active, bool playing, const std::string& title,
                        const std::string& artist);

 private:
  static void NameAcquired(GDBusConnection* connection, const gchar* name,
                           gpointer user_data);
  static void NameLost(GDBusConnection* connection, const gchar* name,
                       gpointer user_data);
  static void WatcherAppeared(GDBusConnection* connection, const gchar* name,
                              const gchar* name_owner, gpointer user_data);
  static void WatcherVanished(GDBusConnection* connection, const gchar* name,
                              gpointer user_data);
  static void ItemMethodCall(GDBusConnection* connection, const gchar* sender,
                             const gchar* object_path,
                             const gchar* interface_name,
                             const gchar* method_name, GVariant* parameters,
                             GDBusMethodInvocation* invocation,
                             gpointer user_data);
  static GVariant* ItemGetProperty(GDBusConnection* connection,
                                   const gchar* sender,
                                   const gchar* object_path,
                                   const gchar* interface_name,
                                   const gchar* property_name, GError** error,
                                   gpointer user_data);
  static void MenuMethodCall(GDBusConnection* connection, const gchar* sender,
                             const gchar* object_path,
                             const gchar* interface_name,
                             const gchar* method_name, GVariant* parameters,
                             GDBusMethodInvocation* invocation,
                             gpointer user_data);
  static GVariant* MenuGetProperty(GDBusConnection* connection,
                                   const gchar* sender,
                                   const gchar* object_path,
                                   const gchar* interface_name,
                                   const gchar* property_name, GError** error,
                                   gpointer user_data);

  bool EnsureBus();
  void RegisterObjects();
  void MaybeRegister();
  void TryRegister();
  void DropRegistration(bool notify);
  void TearDownBus();
  void EmitLayoutUpdated();
  void EmitNewToolTip();
  void LoadIcon();

  std::vector<ypm_sni::MenuItem> CurrentMenu() const;
  void AddMenuProperties(GVariantBuilder* builder,
                         const ypm_sni::MenuItem& item,
                         GVariant* property_filter) const;
  void HandleMenuEvent(int id, const gchar* event_id);
  void ItemActivated();

  Callbacks callbacks_;
  GDBusConnection* connection_ = nullptr;
  GDBusNodeInfo* item_info_ = nullptr;
  GDBusNodeInfo* menu_info_ = nullptr;
  guint item_registration_ = 0;
  guint menu_registration_ = 0;
  guint name_owner_id_ = 0;
  guint watcher_watch_id_ = 0;

  bool enabled_ = false;
  bool watcher_present_ = false;
  bool name_owned_ = false;
  bool registered_ = false;

  std::string bus_name_;
  std::string label_show_window_ = "Show window";
  std::string label_quit_ = "Quit";
  std::string label_play_ = "Play";
  std::string label_pause_ = "Pause";
  std::string label_prev_ = "Previous";
  std::string label_next_ = "Next";

  bool playback_active_ = false;
  bool playback_playing_ = false;
  std::string playback_title_;
  std::string playback_artist_;

  std::string activation_token_;
  guint32 layout_revision_ = 1;
  // (iiay): one entry per exported icon size, ARGB32 non-premultiplied in
  // network byte order; empty when no icon file was found.
  GVariant* icon_pixmap_ = nullptr;
};

#endif  // RUNNER_STATUS_NOTIFIER_H_
