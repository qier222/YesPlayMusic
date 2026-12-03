#ifndef RUNNER_STATUS_NOTIFIER_UTILS_H_
#define RUNNER_STATUS_NOTIFIER_UTILS_H_

#include <gio/gio.h>

#include <string>
#include <vector>

namespace ypm_sni {

struct MenuItem {
  int id;
  std::string type;
  std::string label;
  bool enabled;
  bool visible;
};

// The dbusmenu spec uses '_' for mnemonics; doubling escapes it. Host
// implementations disagree on the details, but a doubled underscore renders
// as a literal one everywhere that implements the spec.
inline std::string EscapeMnemonic(const std::string& label) {
  std::string escaped;
  escaped.reserve(label.size());
  for (char c : label) {
    escaped.push_back(c);
    if (c == '_') escaped.push_back('_');
  }
  return escaped;
}

// A well-known bus name must consist of dot-separated elements starting
// with a letter or underscore, containing only [A-Za-z0-9_-], must not
// begin with a digit, and is limited to 255 bytes.
inline bool ValidBusName(const std::string& name) {
  if (name.empty() || name.size() > 255) return false;
  bool element_start = true;
  bool element_seen = false;
  for (const char ch : name) {
    if (ch == '.') {
      if (element_start) return false;  // empty element
      element_start = true;
      element_seen = true;
      continue;
    }
    const bool alpha = (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z');
    const bool digit = ch >= '0' && ch <= '9';
    if (!alpha && !digit && ch != '_' && ch != '-') return false;
    if (element_start && digit) return false;
    element_start = false;
  }
  return element_seen && !element_start;
}

// The StatusNotifierItem service name. Inside Flatpak the session bus policy
// denies org.kde.*, so the item lives inside the app's own namespace (which
// flatpak grants implicitly); watchers accept any service name, the
// org.kde.StatusNotifierItem-PID-ID shape is only a convention. PIDs collide
// inside sandboxes, so the suffix derives from the unique connection name,
// which cannot collide on one bus.
inline std::string MakeBusName(const std::string& flatpak_id,
                               const char* unique_name) {
  const std::string base = flatpak_id.empty()
                               ? "org.kde.StatusNotifierItem"
                               : flatpak_id + ".StatusNotifierItem";
  std::string suffix = "i";
  for (const char* p = unique_name; p != nullptr && *p != '\0'; p++) {
    const unsigned char c = static_cast<unsigned char>(*p);
    const bool alnum = (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
                       (c >= '0' && c <= '9');
    suffix.push_back(alnum ? static_cast<char>(c) : '_');
  }
  return base + "." + suffix;
}

// The flat menu shared by the dbusmenu layout and the item lookups. Playback
// items only exist while playback is active, matching the Windows tray,
// which hides what cannot do anything.
inline std::vector<MenuItem> BuildMenu(bool playback_active,
                                       bool playback_playing,
                                       const std::string& title,
                                       const std::string& artist,
                                       const std::string& label_prev,
                                       const std::string& label_play,
                                       const std::string& label_pause,
                                       const std::string& label_next,
                                       const std::string& label_show,
                                       const std::string& label_quit) {
  std::vector<MenuItem> items;
  if (playback_active) {
    if (!title.empty()) {
      std::string header = title;
      if (!artist.empty()) header += " - " + artist;
      items.push_back({1, "", header, false, true});   // kIdTrack
    }
    items.push_back({5, "separator", "", false, true});  // playback separator
    items.push_back({2, "", label_prev, true, true});
    items.push_back({3, "", playback_playing ? label_pause : label_play, true,
                     true});
    items.push_back({4, "", label_next, true, true});
    items.push_back({7, "separator", "", false, true});  // bottom separator
  }
  items.push_back({6, "", label_show, true, true});  // kIdShowWindow
  items.push_back({8, "", label_quit, true, true});  // kIdQuit
  return items;
}

// Menu ids dbusmenu Event clicks may act on. Everything else (track header,
// separators, unknown ids) is inert: anything on the session bus can send
// events.
inline bool IsActionableMenuId(int id) {
  return id == 2 || id == 3 || id == 4 || id == 6 || id == 8;
}

// Serializes one dbusmenu layout node as (ia{sv}av). Children of the root
// are full recursive nodes inside variants, matching what KDE and the GNOME
// extension parse; depth -1 is unlimited, 0 stops recursion.
inline GVariant* BuildLayoutNode(const MenuItem& item,
                                 const std::vector<MenuItem>& items,
                                 int depth) {
  GVariantBuilder properties;
  g_variant_builder_init(&properties, G_VARIANT_TYPE("a{sv}"));
  if (!item.type.empty()) {
    g_variant_builder_add(&properties, "{sv}", "type",
                          g_variant_new_string(item.type.c_str()));
  }
  if (!item.label.empty()) {
    const std::string label = EscapeMnemonic(item.label);
    g_variant_builder_add(&properties, "{sv}", "label",
                          g_variant_new_string(label.c_str()));
  }
  g_variant_builder_add(&properties, "{sv}", "enabled",
                        g_variant_new_boolean(item.enabled));
  g_variant_builder_add(&properties, "{sv}", "visible",
                        g_variant_new_boolean(item.visible));

  GVariantBuilder children;
  g_variant_builder_init(&children, G_VARIANT_TYPE("av"));
  if (item.id == 0 && depth != 0) {
    const int child_depth = depth < 0 ? depth : depth - 1;
    for (const auto& child : items) {
      // "v" wraps the value in a variant itself; passing the node bare
      // yields exactly one variant layer per child.
      g_variant_builder_add(&children, "v",
                            BuildLayoutNode(child, items, child_depth));
    }
  }
  return g_variant_new("(i@a{sv}@av)", item.id,
                       g_variant_builder_end(&properties),
                       g_variant_builder_end(&children));
}

}  // namespace ypm_sni

#endif  // RUNNER_STATUS_NOTIFIER_UTILS_H_
