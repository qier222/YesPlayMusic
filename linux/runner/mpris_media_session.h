#ifndef RUNNER_MPRIS_MEDIA_SESSION_H_
#define RUNNER_MPRIS_MEDIA_SESSION_H_

#include <flutter_linux/flutter_linux.h>
#include <gtk/gtk.h>

#include <cstdint>
#include <functional>
#include <string>

// org.mpris.MediaPlayer2 bridge for Linux. Dart sends state over
// "yesplaymusic/media"; D-Bus methods and writable properties are sent back
// over the same channel as media commands.
class MprisMediaSession {
 public:
  MprisMediaSession(FlBinaryMessenger* messenger, GtkWindow* window,
                    GApplication* application);
  ~MprisMediaSession();

  MprisMediaSession(const MprisMediaSession&) = delete;
  MprisMediaSession& operator=(const MprisMediaSession&) = delete;

  void SetWindow(GtkWindow* window);

  // Invoked after every state update/clear, for consumers that mirror parts
  // of the playback state (the tray menu/tooltip). Set nullptr in teardown
  // before the consumer is destroyed.
  void SetChangeListener(std::function<void()> listener) {
    change_listener_ = std::move(listener);
  }

  // Invokes a media command on Dart ("toggle", "next", "previous", ...) over
  // the shared channel; other D-Bus consumers (the tray) route through this
  // so the channel is owned in exactly one place.
  void SendCommand(const char* method, FlValue* args = nullptr);

  bool active() const { return active_; }
  bool playing() const { return playing_; }
  const std::string& title() const { return title_; }
  const std::string& artist() const { return artist_; }

 private:
  static void ChannelMethodCall(FlMethodChannel* channel, FlMethodCall* call,
                                gpointer user_data);
  static void RootMethodCall(GDBusConnection* connection, const gchar* sender,
                             const gchar* object_path,
                             const gchar* interface_name,
                             const gchar* method_name, GVariant* parameters,
                             GDBusMethodInvocation* invocation,
                             gpointer user_data);
  static GVariant* RootGetProperty(GDBusConnection* connection,
                                   const gchar* sender,
                                   const gchar* object_path,
                                   const gchar* interface_name,
                                   const gchar* property_name, GError** error,
                                   gpointer user_data);
  static void PlayerMethodCall(GDBusConnection* connection,
                               const gchar* sender, const gchar* object_path,
                               const gchar* interface_name,
                               const gchar* method_name, GVariant* parameters,
                               GDBusMethodInvocation* invocation,
                               gpointer user_data);
  static GVariant* PlayerGetProperty(GDBusConnection* connection,
                                     const gchar* sender,
                                     const gchar* object_path,
                                     const gchar* interface_name,
                                     const gchar* property_name,
                                     GError** error, gpointer user_data);
  static gboolean PlayerSetProperty(GDBusConnection* connection,
                                    const gchar* sender,
                                    const gchar* object_path,
                                    const gchar* interface_name,
                                    const gchar* property_name, GVariant* value,
                                    GError** error, gpointer user_data);
  static const GDBusInterfaceVTable* RootVtable();
  static const GDBusInterfaceVTable* PlayerVtable();

  void Update(FlValue* args);
  void Clear();
  void InitializeBus();
  bool RequestBusName(const std::string& name);
  void AcquireBusName();
  void ReleaseBusName();
  void SendSeek(double seconds);
  void EmitSeeked(int64_t position_us);
  void EmitPlayerProperties(GVariantBuilder* changed);
  GVariant* BuildMetadata();
  const char* PlaybackStatus() const;
  const char* LoopStatus() const;
  bool CanSeek() const;
  double CurrentPositionSeconds() const;
  int64_t CurrentPositionMicroseconds() const;

  FlMethodChannel* channel_ = nullptr;
  GDBusConnection* connection_ = nullptr;
  GDBusNodeInfo* node_info_ = nullptr;
  GtkWindow* window_ = nullptr;
  GApplication* application_ = nullptr;
  guint root_registration_ = 0;
  guint player_registration_ = 0;
  std::string bus_name_;

  bool active_ = false;
  bool playing_ = false;
  bool shuffle_ = false;
  std::string repeat_mode_ = "all";
  double volume_ = 1.0;
  std::string key_;
  std::string title_;
  std::string artist_;
  std::string album_;
  std::string art_;
  double duration_ = 0;
  double position_ = 0;
  int64_t position_at_us_ = 0;
  std::function<void()> change_listener_;
};

#endif  // RUNNER_MPRIS_MEDIA_SESSION_H_
