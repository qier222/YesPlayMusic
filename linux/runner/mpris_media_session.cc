#include "mpris_media_session.h"

#include <algorithm>
#include <cctype>
#include <cmath>
#include <cstring>

#include "mpris_utils.h"

namespace {

constexpr char kObjectPath[] = "/org/mpris/MediaPlayer2";
constexpr char kRootInterface[] = "org.mpris.MediaPlayer2";
constexpr char kPlayerInterface[] = "org.mpris.MediaPlayer2.Player";
constexpr char kPropertiesInterface[] = "org.freedesktop.DBus.Properties";
constexpr char kBusInterface[] = "org.freedesktop.DBus";
constexpr char kBusPath[] = "/org/freedesktop/DBus";
constexpr char kBaseBusName[] = "org.mpris.MediaPlayer2.YesPlayMusic";
constexpr guint32 kRequestNameDoNotQueue = 4;
constexpr guint32 kRequestNamePrimaryOwner = 1;
constexpr guint32 kRequestNameAlreadyOwner = 4;

constexpr char kIntrospectionXml[] = R"(
<node>
  <interface name="org.mpris.MediaPlayer2">
    <method name="Raise"/>
    <method name="Quit"/>
    <property name="CanQuit" type="b" access="read"/>
    <property name="CanRaise" type="b" access="read"/>
    <property name="HasTrackList" type="b" access="read"/>
    <property name="Identity" type="s" access="read"/>
    <property name="DesktopEntry" type="s" access="read"/>
    <property name="SupportedUriSchemes" type="as" access="read"/>
    <property name="SupportedMimeTypes" type="as" access="read"/>
  </interface>
  <interface name="org.mpris.MediaPlayer2.Player">
    <method name="Next"/>
    <method name="Previous"/>
    <method name="Pause"/>
    <method name="PlayPause"/>
    <method name="Stop"/>
    <method name="Play"/>
    <method name="Seek">
      <arg type="x" direction="in"/>
    </method>
    <method name="SetPosition">
      <arg type="o" direction="in"/>
      <arg type="x" direction="in"/>
    </method>
    <signal name="Seeked">
      <arg type="x"/>
    </signal>
    <property name="PlaybackStatus" type="s" access="read"/>
    <property name="LoopStatus" type="s" access="readwrite"/>
    <property name="Rate" type="d" access="readwrite"/>
    <property name="Shuffle" type="b" access="readwrite"/>
    <property name="Metadata" type="a{sv}" access="read"/>
    <property name="Volume" type="d" access="readwrite"/>
    <property name="Position" type="x" access="read"/>
    <property name="MinimumRate" type="d" access="read"/>
    <property name="MaximumRate" type="d" access="read"/>
    <property name="CanGoNext" type="b" access="read"/>
    <property name="CanGoPrevious" type="b" access="read"/>
    <property name="CanPlay" type="b" access="read"/>
    <property name="CanPause" type="b" access="read"/>
    <property name="CanSeek" type="b" access="read"/>
    <property name="CanControl" type="b" access="read"/>
  </interface>
</node>
)";

FlValue* Lookup(FlValue* map, const char* key) {
  if (map == nullptr || fl_value_get_type(map) != FL_VALUE_TYPE_MAP) {
    return nullptr;
  }
  return fl_value_lookup_string(map, key);
}

const gchar* LookupString(FlValue* map, const char* key) {
  FlValue* value = Lookup(map, key);
  if (value == nullptr || fl_value_get_type(value) != FL_VALUE_TYPE_STRING) {
    return "";
  }
  return fl_value_get_string(value);
}

bool LookupBool(FlValue* map, const char* key, bool fallback = false) {
  FlValue* value = Lookup(map, key);
  if (value == nullptr || fl_value_get_type(value) != FL_VALUE_TYPE_BOOL) {
    return fallback;
  }
  return fl_value_get_bool(value);
}

double LookupDouble(FlValue* map, const char* key, double fallback = 0) {
  FlValue* value = Lookup(map, key);
  if (value == nullptr) return fallback;
  if (fl_value_get_type(value) == FL_VALUE_TYPE_FLOAT) {
    return fl_value_get_float(value);
  }
  if (fl_value_get_type(value) == FL_VALUE_TYPE_INT) {
    return static_cast<double>(fl_value_get_int(value));
  }
  return fallback;
}

double FiniteNonNegative(double value) {
  return std::isfinite(value) ? std::max(0.0, value) : 0.0;
}

bool StartsWith(const std::string& value, const char* prefix) {
  const std::size_t length = std::strlen(prefix);
  return value.size() >= length && value.compare(0, length, prefix) == 0;
}

std::string ArtUrl(const std::string& art) {
  if (art.empty()) return "";
  if (StartsWith(art, "https://") || StartsWith(art, "http://") ||
      StartsWith(art, "file://")) {
    return art;
  }
  if (art[0] != '/') return "";
  g_autofree gchar* uri = g_filename_to_uri(art.c_str(), nullptr, nullptr);
  return uri == nullptr ? "" : uri;
}

GVariant* EmptyStringArray() {
  GVariantBuilder builder;
  g_variant_builder_init(&builder, G_VARIANT_TYPE("as"));
  return g_variant_builder_end(&builder);
}

void AddProperty(GVariantBuilder* changed, const char* name,
                 GVariant* value) {
  g_variant_builder_add(changed, "{sv}", name, value);
}

}  // namespace

MprisMediaSession::MprisMediaSession(FlBinaryMessenger* messenger,
                                     GtkWindow* window,
                                     GApplication* application)
    : application_(application) {
  g_autoptr(FlStandardMethodCodec) codec = fl_standard_method_codec_new();
  channel_ = fl_method_channel_new(messenger, "yesplaymusic/media",
                                   FL_METHOD_CODEC(codec));
  fl_method_channel_set_method_call_handler(
      channel_, ChannelMethodCall, this, nullptr);
  SetWindow(window);
  InitializeBus();
}

void MprisMediaSession::SetWindow(GtkWindow* window) {
  if (window_ != nullptr) {
    g_object_remove_weak_pointer(G_OBJECT(window_),
                                 reinterpret_cast<gpointer*>(&window_));
  }
  window_ = window;
  if (window_ != nullptr) {
    g_object_add_weak_pointer(G_OBJECT(window_),
                              reinterpret_cast<gpointer*>(&window_));
  }
}

MprisMediaSession::~MprisMediaSession() {
  SetWindow(nullptr);
  if (root_registration_ != 0 && connection_ != nullptr) {
    g_dbus_connection_unregister_object(connection_, root_registration_);
    root_registration_ = 0;
  }
  if (player_registration_ != 0 && connection_ != nullptr) {
    g_dbus_connection_unregister_object(connection_, player_registration_);
    player_registration_ = 0;
  }
  ReleaseBusName();
  // node_info_ is a boxed type, not a GObject: g_object_unref on it reads the
  // atomic ref_count as a class pointer and segfaults (issue #2622).
  g_clear_pointer(&node_info_, g_dbus_node_info_unref);
  g_clear_object(&connection_);
  g_clear_object(&channel_);
}

const GDBusInterfaceVTable* MprisMediaSession::RootVtable() {
  static const GDBusInterfaceVTable vtable = {
      RootMethodCall, RootGetProperty, nullptr,
  };
  return &vtable;
}

const GDBusInterfaceVTable* MprisMediaSession::PlayerVtable() {
  static const GDBusInterfaceVTable vtable = {
      PlayerMethodCall, PlayerGetProperty, PlayerSetProperty,
  };
  return &vtable;
}

void MprisMediaSession::InitializeBus() {
  g_autoptr(GError) error = nullptr;
  connection_ = g_bus_get_sync(G_BUS_TYPE_SESSION, nullptr, &error);
  if (connection_ == nullptr) {
    g_warning("MPRIS session bus unavailable: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }

  node_info_ = g_dbus_node_info_new_for_xml(kIntrospectionXml, &error);
  if (node_info_ == nullptr) {
    g_warning("MPRIS introspection failed: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }

  GDBusInterfaceInfo* root =
      g_dbus_node_info_lookup_interface(node_info_, kRootInterface);
  root_registration_ = g_dbus_connection_register_object(
      connection_, kObjectPath, root, RootVtable(), this, nullptr, &error);
  if (root_registration_ == 0) {
    g_warning("MPRIS root object registration failed: %s",
              error != nullptr ? error->message : "unknown error");
    return;
  }

  GDBusInterfaceInfo* player =
      g_dbus_node_info_lookup_interface(node_info_, kPlayerInterface);
  player_registration_ = g_dbus_connection_register_object(
      connection_, kObjectPath, player, PlayerVtable(), this, nullptr,
      &error);
  if (player_registration_ == 0) {
    g_warning("MPRIS player object registration failed: %s",
              error != nullptr ? error->message : "unknown error");
    g_dbus_connection_unregister_object(connection_, root_registration_);
    root_registration_ = 0;
    return;
  }

  AcquireBusName();
}

bool MprisMediaSession::RequestBusName(const std::string& name) {
  if (connection_ == nullptr) return false;
  g_autoptr(GError) error = nullptr;
  g_autoptr(GVariant) reply = g_dbus_connection_call_sync(
      connection_, kBusInterface, kBusPath, kBusInterface, "RequestName",
      g_variant_new("(su)", name.c_str(), kRequestNameDoNotQueue),
      G_VARIANT_TYPE("(u)"), G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, &error);
  if (reply == nullptr) {
    g_warning("MPRIS bus name request failed: %s",
              error != nullptr ? error->message : "unknown error");
    return false;
  }
  guint32 result = 0;
  g_variant_get(reply, "(u)", &result);
  if (result == kRequestNamePrimaryOwner ||
      result == kRequestNameAlreadyOwner) {
    bus_name_ = name;
    return true;
  }
  return false;
}

void MprisMediaSession::AcquireBusName() {
  if (RequestBusName(kBaseBusName)) return;

  std::string suffix;
  const gchar* unique = connection_ == nullptr
                            ? nullptr
                            : g_dbus_connection_get_unique_name(connection_);
  for (const gchar* p = unique; p != nullptr && *p != '\0'; p++) {
    const unsigned char c = static_cast<unsigned char>(*p);
    suffix.push_back(std::isalnum(c) != 0 ? static_cast<char>(c) : '_');
  }
  if (suffix.empty()) suffix = "instance";
  const std::string instance_name =
      std::string(kBaseBusName) + ".instance" + suffix;
  if (!RequestBusName(instance_name)) {
    g_warning("MPRIS bus name unavailable; another instance may own it");
  }
}

void MprisMediaSession::ReleaseBusName() {
  if (connection_ == nullptr || bus_name_.empty()) return;
  g_dbus_connection_call(connection_, kBusInterface, kBusPath, kBusInterface,
                         "ReleaseName",
                         g_variant_new("(s)", bus_name_.c_str()), nullptr,
                         G_DBUS_CALL_FLAGS_NONE, 1000, nullptr, nullptr,
                         nullptr);
  bus_name_.clear();
}

void MprisMediaSession::ChannelMethodCall(FlMethodChannel* channel,
                                          FlMethodCall* call,
                                          gpointer user_data) {
  MprisMediaSession* self = static_cast<MprisMediaSession*>(user_data);
  const gchar* method = fl_method_call_get_name(call);
  if (g_strcmp0(method, "update") == 0) {
    self->Update(fl_method_call_get_args(call));
    fl_method_call_respond_success(call, nullptr, nullptr);
  } else if (g_strcmp0(method, "clear") == 0) {
    self->Clear();
    fl_method_call_respond_success(call, nullptr, nullptr);
  } else {
    fl_method_call_respond_not_implemented(call, nullptr);
  }
}

void MprisMediaSession::Update(FlValue* args) {
  if (args == nullptr || fl_value_get_type(args) != FL_VALUE_TYPE_MAP) return;

  const bool was_active = active_;
  const double expected_position = CurrentPositionSeconds();
  const std::string previous_key = key_;

  std::string key = LookupString(args, "key");
  const std::string title = LookupString(args, "title");
  const std::string artist = LookupString(args, "artist");
  const std::string album = LookupString(args, "album");
  if (key.empty()) key = title + "|" + artist;

  FlValue* art_value = Lookup(args, "art");
  const bool art_present =
      art_value != nullptr &&
      fl_value_get_type(art_value) == FL_VALUE_TYPE_STRING;
  const std::string art =
      art_present ? fl_value_get_string(art_value) : (key == key_ ? art_ : "");

  const double duration = FiniteNonNegative(LookupDouble(args, "duration"));
  double position = FiniteNonNegative(LookupDouble(args, "position"));
  if (duration > 0) position = std::min(position, duration);
  const bool playing = LookupBool(args, "playing");
  const bool shuffle = LookupBool(args, "shuffle");

  std::string repeat_mode = repeat_mode_;
  FlValue* repeat_mode_value = Lookup(args, "repeatMode");
  if (repeat_mode_value != nullptr &&
      fl_value_get_type(repeat_mode_value) == FL_VALUE_TYPE_STRING) {
    const std::string value = fl_value_get_string(repeat_mode_value);
    if (value == "off" || value == "all" || value == "one") {
      repeat_mode = value;
    }
  } else {
    repeat_mode = LookupBool(args, "repeat", true) ? "all" : "off";
  }

  double volume = volume_;
  FlValue* volume_value = Lookup(args, "volume");
  if (volume_value != nullptr) {
    volume = std::min(1.0, FiniteNonNegative(LookupDouble(args, "volume", 1)));
  }

  const bool metadata_changed =
      !was_active || key != key_ || title != title_ || artist != artist_ ||
      album != album_ || art != art_ || duration != duration_;
  const bool playback_changed = !was_active || playing != playing_;
  const bool shuffle_changed = !was_active || shuffle != shuffle_;
  const bool loop_changed = !was_active || repeat_mode != repeat_mode_;
  const bool volume_changed = !was_active || volume != volume_;
  const bool next_can_seek = duration > 0;
  const bool capabilities_changed = !was_active || next_can_seek != CanSeek();
  const bool position_jump =
      was_active && key == previous_key &&
      std::fabs(position - expected_position) > 2.0;

  active_ = true;
  playing_ = playing;
  shuffle_ = shuffle;
  repeat_mode_ = repeat_mode;
  volume_ = volume;
  key_ = key;
  title_ = title;
  artist_ = artist;
  album_ = album;
  art_ = art;
  duration_ = duration;
  position_ = position;
  position_at_us_ = g_get_monotonic_time();

  const bool any_changed = playback_changed || shuffle_changed ||
                           loop_changed || volume_changed ||
                           metadata_changed || capabilities_changed;
  if (any_changed) {
    GVariantBuilder changed;
    g_variant_builder_init(&changed, G_VARIANT_TYPE("a{sv}"));
    if (playback_changed) {
      AddProperty(&changed, "PlaybackStatus",
                  g_variant_new_string(PlaybackStatus()));
    }
    if (loop_changed) {
      AddProperty(&changed, "LoopStatus",
                  g_variant_new_string(LoopStatus()));
    }
    if (shuffle_changed) {
      AddProperty(&changed, "Shuffle", g_variant_new_boolean(shuffle_));
    }
    if (metadata_changed) {
      AddProperty(&changed, "Metadata", BuildMetadata());
    }
    if (volume_changed) {
      AddProperty(&changed, "Volume", g_variant_new_double(volume_));
    }
    if (capabilities_changed) {
      AddProperty(&changed, "CanGoNext", g_variant_new_boolean(active_));
      AddProperty(&changed, "CanGoPrevious",
                  g_variant_new_boolean(active_));
      AddProperty(&changed, "CanPlay", g_variant_new_boolean(active_));
      AddProperty(&changed, "CanPause", g_variant_new_boolean(active_));
      AddProperty(&changed, "CanSeek", g_variant_new_boolean(CanSeek()));
    }
    EmitPlayerProperties(&changed);
  }
  if (position_jump) {
    EmitSeeked(ypm_mpris::SecondsToMicroseconds(position_));
  }
  if (change_listener_) change_listener_();
}

void MprisMediaSession::Clear() {
  if (!active_) return;
  active_ = false;
  playing_ = false;
  key_.clear();
  title_.clear();
  artist_.clear();
  album_.clear();
  art_.clear();
  duration_ = 0;
  position_ = 0;
  position_at_us_ = g_get_monotonic_time();

  GVariantBuilder changed;
  g_variant_builder_init(&changed, G_VARIANT_TYPE("a{sv}"));
  AddProperty(&changed, "PlaybackStatus", g_variant_new_string("Stopped"));
  AddProperty(&changed, "Metadata", BuildMetadata());
  AddProperty(&changed, "CanGoNext", g_variant_new_boolean(FALSE));
  AddProperty(&changed, "CanGoPrevious", g_variant_new_boolean(FALSE));
  AddProperty(&changed, "CanPlay", g_variant_new_boolean(FALSE));
  AddProperty(&changed, "CanPause", g_variant_new_boolean(FALSE));
  AddProperty(&changed, "CanSeek", g_variant_new_boolean(FALSE));
  EmitPlayerProperties(&changed);
  if (change_listener_) change_listener_();
}

void MprisMediaSession::SendCommand(const char* method, FlValue* args) {
  if (channel_ == nullptr) return;
  fl_method_channel_invoke_method(channel_, method, args, nullptr, nullptr,
                                  nullptr);
}

void MprisMediaSession::SendSeek(double seconds) {
  g_autoptr(FlValue) position = fl_value_new_float(seconds);
  SendCommand("seek", position);
}

void MprisMediaSession::RootMethodCall(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* method_name,
    GVariant* parameters, GDBusMethodInvocation* invocation,
    gpointer user_data) {
  MprisMediaSession* self = static_cast<MprisMediaSession*>(user_data);
  if (g_strcmp0(method_name, "Raise") == 0) {
    if (self->window_ != nullptr) gtk_window_present(self->window_);
  } else if (g_strcmp0(method_name, "Quit") == 0) {
    if (self->application_ != nullptr) {
      g_application_quit(self->application_);
    }
  }
  g_dbus_method_invocation_return_value(invocation, nullptr);
}

GVariant* MprisMediaSession::RootGetProperty(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* property_name, GError** error,
    gpointer user_data) {
  if (g_strcmp0(property_name, "CanQuit") == 0 ||
      g_strcmp0(property_name, "CanRaise") == 0) {
    return g_variant_new_boolean(TRUE);
  }
  if (g_strcmp0(property_name, "HasTrackList") == 0) {
    return g_variant_new_boolean(FALSE);
  }
  if (g_strcmp0(property_name, "Identity") == 0) {
    return g_variant_new_string("YesPlayMusic");
  }
  if (g_strcmp0(property_name, "DesktopEntry") == 0) {
    return g_variant_new_string("yesplaymusic");
  }
  if (g_strcmp0(property_name, "SupportedUriSchemes") == 0 ||
      g_strcmp0(property_name, "SupportedMimeTypes") == 0) {
    return EmptyStringArray();
  }
  return nullptr;
}

void MprisMediaSession::PlayerMethodCall(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* method_name,
    GVariant* parameters, GDBusMethodInvocation* invocation,
    gpointer user_data) {
  MprisMediaSession* self = static_cast<MprisMediaSession*>(user_data);
  if (g_strcmp0(method_name, "Next") == 0) {
    g_autoptr(FlValue) play = fl_value_new_bool(self->playing_);
    self->SendCommand("next", play);
  } else if (g_strcmp0(method_name, "Previous") == 0) {
    g_autoptr(FlValue) play = fl_value_new_bool(self->playing_);
    self->SendCommand("previous", play);
  } else if (g_strcmp0(method_name, "Pause") == 0) {
    self->SendCommand("pause");
  } else if (g_strcmp0(method_name, "PlayPause") == 0) {
    self->SendCommand("toggle");
  } else if (g_strcmp0(method_name, "Stop") == 0) {
    self->SendCommand("stop");
  } else if (g_strcmp0(method_name, "Play") == 0) {
    self->SendCommand("play");
  } else if (g_strcmp0(method_name, "Seek") == 0) {
    gint64 offset_us = 0;
    g_variant_get(parameters, "(x)", &offset_us);
    if (self->CanSeek()) {
      const double target = self->CurrentPositionSeconds() +
                            ypm_mpris::MicrosecondsToSeconds(offset_us);
      if (self->duration_ > 0 && target >= self->duration_) {
        self->SendCommand("next");
      } else {
        const double clamped = std::max(0.0, target);
        self->SendSeek(clamped);
        self->EmitSeeked(ypm_mpris::SecondsToMicroseconds(clamped));
      }
    }
  } else if (g_strcmp0(method_name, "SetPosition") == 0) {
    g_autoptr(GVariant) track_value = g_variant_get_child_value(parameters, 0);
    g_autoptr(GVariant) position_value =
        g_variant_get_child_value(parameters, 1);
    const gchar* track_id = g_variant_get_string(track_value, nullptr);
    const gint64 position_us = g_variant_get_int64(position_value);
    const int64_t duration_us =
        ypm_mpris::SecondsToMicroseconds(self->duration_);
    const std::string current_track_id =
        ypm_mpris::TrackIdForKey(self->key_);
    if (self->CanSeek() &&
        g_strcmp0(track_id, current_track_id.c_str()) == 0 &&
        position_us >= 0 && position_us < duration_us) {
      const double seconds = ypm_mpris::MicrosecondsToSeconds(position_us);
      self->SendSeek(seconds);
      self->EmitSeeked(position_us);
    }
  }
  g_dbus_method_invocation_return_value(invocation, nullptr);
}

GVariant* MprisMediaSession::PlayerGetProperty(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* property_name, GError** error,
    gpointer user_data) {
  MprisMediaSession* self = static_cast<MprisMediaSession*>(user_data);
  if (g_strcmp0(property_name, "PlaybackStatus") == 0) {
    return g_variant_new_string(self->PlaybackStatus());
  }
  if (g_strcmp0(property_name, "LoopStatus") == 0) {
    return g_variant_new_string(self->LoopStatus());
  }
  if (g_strcmp0(property_name, "Rate") == 0 ||
      g_strcmp0(property_name, "MinimumRate") == 0 ||
      g_strcmp0(property_name, "MaximumRate") == 0) {
    return g_variant_new_double(1.0);
  }
  if (g_strcmp0(property_name, "Shuffle") == 0) {
    return g_variant_new_boolean(self->shuffle_);
  }
  if (g_strcmp0(property_name, "Metadata") == 0) {
    return self->BuildMetadata();
  }
  if (g_strcmp0(property_name, "Volume") == 0) {
    return g_variant_new_double(self->volume_);
  }
  if (g_strcmp0(property_name, "Position") == 0) {
    return g_variant_new_int64(self->CurrentPositionMicroseconds());
  }
  if (g_strcmp0(property_name, "CanGoNext") == 0 ||
      g_strcmp0(property_name, "CanGoPrevious") == 0 ||
      g_strcmp0(property_name, "CanPlay") == 0 ||
      g_strcmp0(property_name, "CanPause") == 0) {
    return g_variant_new_boolean(self->active_);
  }
  if (g_strcmp0(property_name, "CanSeek") == 0) {
    return g_variant_new_boolean(self->CanSeek());
  }
  if (g_strcmp0(property_name, "CanControl") == 0) {
    return g_variant_new_boolean(TRUE);
  }
  return nullptr;
}

gboolean MprisMediaSession::PlayerSetProperty(
    GDBusConnection* connection, const gchar* sender, const gchar* object_path,
    const gchar* interface_name, const gchar* property_name, GVariant* value,
    GError** error, gpointer user_data) {
  MprisMediaSession* self = static_cast<MprisMediaSession*>(user_data);
  if (g_strcmp0(property_name, "LoopStatus") == 0) {
    const gchar* status = g_variant_get_string(value, nullptr);
    const std::string repeat_mode =
        ypm_mpris::RepeatModeForLoopStatus(status == nullptr ? "" : status);
    if (repeat_mode.empty()) {
      g_set_error(error, G_IO_ERROR, G_IO_ERROR_INVALID_ARGUMENT,
                  "Unknown MPRIS LoopStatus '%s'",
                  status == nullptr ? "" : status);
      return FALSE;
    }
    g_autoptr(FlValue) mode = fl_value_new_string(repeat_mode.c_str());
    self->SendCommand("repeat", mode);
    return TRUE;
  }
  if (g_strcmp0(property_name, "Shuffle") == 0) {
    g_autoptr(FlValue) shuffle =
        fl_value_new_bool(g_variant_get_boolean(value));
    self->SendCommand("shuffle", shuffle);
    return TRUE;
  }
  if (g_strcmp0(property_name, "Volume") == 0) {
    const double volume = std::max(0.0, g_variant_get_double(value));
    g_autoptr(FlValue) target = fl_value_new_float(volume);
    self->SendCommand("volume", target);
    return TRUE;
  }
  if (g_strcmp0(property_name, "Rate") == 0) {
    if (g_variant_get_double(value) == 0.0) self->SendCommand("pause");
    return TRUE;
  }
  g_set_error(error, G_IO_ERROR, G_IO_ERROR_INVALID_ARGUMENT,
              "MPRIS property '%s' is not writable", property_name);
  return FALSE;
}

void MprisMediaSession::EmitPlayerProperties(GVariantBuilder* changed) {
  if (connection_ == nullptr) return;
  GVariantBuilder invalidated;
  g_variant_builder_init(&invalidated, G_VARIANT_TYPE("as"));
  g_autoptr(GError) error = nullptr;
  g_dbus_connection_emit_signal(
      connection_, nullptr, kObjectPath, kPropertiesInterface,
      "PropertiesChanged",
      g_variant_new("(sa{sv}as)", kPlayerInterface, changed, &invalidated),
      &error);
  if (error != nullptr) {
    g_warning("MPRIS PropertiesChanged failed: %s", error->message);
  }
}

void MprisMediaSession::EmitSeeked(int64_t position_us) {
  if (connection_ == nullptr) return;
  g_autoptr(GError) error = nullptr;
  g_dbus_connection_emit_signal(connection_, nullptr, kObjectPath,
                                kPlayerInterface, "Seeked",
                                g_variant_new("(x)", position_us), &error);
  if (error != nullptr) {
    g_warning("MPRIS Seeked failed: %s", error->message);
  }
}

GVariant* MprisMediaSession::BuildMetadata() {
  GVariantBuilder metadata;
  g_variant_builder_init(&metadata, G_VARIANT_TYPE("a{sv}"));
  if (!active_) return g_variant_builder_end(&metadata);

  const std::string track_id = ypm_mpris::TrackIdForKey(key_);
  AddProperty(&metadata, "mpris:trackid",
              g_variant_new_object_path(track_id.c_str()));
  const int64_t length_us = ypm_mpris::SecondsToMicroseconds(duration_);
  if (length_us > 0) {
    AddProperty(&metadata, "mpris:length", g_variant_new_int64(length_us));
  }
  if (!title_.empty()) {
    AddProperty(&metadata, "xesam:title", g_variant_new_string(title_.c_str()));
  }
  if (!album_.empty()) {
    AddProperty(&metadata, "xesam:album", g_variant_new_string(album_.c_str()));
  }
  if (!artist_.empty()) {
    GVariantBuilder artists;
    g_variant_builder_init(&artists, G_VARIANT_TYPE("as"));
    g_variant_builder_add(&artists, "s", artist_.c_str());
    AddProperty(&metadata, "xesam:artist", g_variant_builder_end(&artists));
  }
  const std::string art_url = ArtUrl(art_);
  if (!art_url.empty()) {
    AddProperty(&metadata, "mpris:artUrl",
                g_variant_new_string(art_url.c_str()));
  }
  return g_variant_builder_end(&metadata);
}

const char* MprisMediaSession::PlaybackStatus() const {
  if (!active_) return "Stopped";
  return playing_ ? "Playing" : "Paused";
}

const char* MprisMediaSession::LoopStatus() const {
  return ypm_mpris::LoopStatusForRepeatMode(repeat_mode_);
}

bool MprisMediaSession::CanSeek() const {
  return active_ && duration_ > 0;
}

double MprisMediaSession::CurrentPositionSeconds() const {
  double position = position_;
  if (active_ && playing_ && position_at_us_ > 0) {
    position += (g_get_monotonic_time() - position_at_us_) / 1000000.0;
  }
  if (duration_ > 0) position = std::min(position, duration_);
  return std::max(0.0, position);
}

int64_t MprisMediaSession::CurrentPositionMicroseconds() const {
  return ypm_mpris::SecondsToMicroseconds(CurrentPositionSeconds());
}
