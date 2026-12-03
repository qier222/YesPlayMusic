// Unit tests for the StatusNotifierItem helpers: mnemonic escaping, bus name
// validity, menu construction and dbusmenu layout serialization. Pure
// logic/GLib — no bus, display or engine needed.

#include "status_notifier_utils.h"

#include <cassert>
#include <cstdio>

namespace {

void TestEscapeMnemonic() {
  using ypm_sni::EscapeMnemonic;
  assert(EscapeMnemonic("Show window") == "Show window");
  assert(EscapeMnemonic("A_B") == "A__B");
  assert(EscapeMnemonic("__") == "____");
  assert(EscapeMnemonic("") == "");
  // Chinese labels have no mnemonics to escape.
  assert(EscapeMnemonic("显示窗口") == "显示窗口");
}

void TestValidBusName() {
  using ypm_sni::ValidBusName;
  assert(ValidBusName("org.kde.StatusNotifierItem.i1_2"));
  assert(ValidBusName("io.github.qier222.YesPlayMusic.StatusNotifierItem.i1"));
  assert(ValidBusName("org.kde.StatusNotifierItem-1234-1"));
  assert(!ValidBusName(""));
  assert(!ValidBusName("1org.kde.Item"));       // digit element start
  assert(!ValidBusName("org..kde"));            // empty element
  assert(!ValidBusName("org.kde."));            // trailing empty element
  assert(!ValidBusName(".org.kde"));            // leading empty element
  assert(!ValidBusName("org"));                 // single element
  assert(!ValidBusName("org.kde item"));        // invalid character
}

void TestMakeBusName() {
  using ypm_sni::MakeBusName;
  // Outside Flatpak: conventional org.kde prefix; the unique name suffix
  // keeps it collision-free and valid (":" and "." become "_" boundaries
  // are impossible inside the suffix because the leading "i" keeps the
  // element starting with a letter).
  const std::string plain = MakeBusName("", ":1.42");
  assert(plain == "org.kde.StatusNotifierItem.i_1_42");
  assert(ypm_sni::ValidBusName(plain));
  // Inside Flatpak: namespaced inside the app id, no org.kde ownership.
  const std::string flatpak = MakeBusName("io.github.qier222.YesPlayMusic", ":1.7");
  assert(flatpak == "io.github.qier222.YesPlayMusic.StatusNotifierItem.i_1_7");
  assert(ypm_sni::ValidBusName(flatpak));
  assert(flatpak.find("org.kde") == std::string::npos);
}

void TestBuildMenu() {
  using ypm_sni::BuildMenu;
  // No playback: only Show/Quit.
  const auto idle = BuildMenu(false, false, "", "", "Prev", "Play", "Pause",
                              "Next", "Show window", "Quit");
  assert(idle.size() == 2);
  assert(idle[0].id == 6);
  assert(idle[1].id == 8);
  // Playing: header, separator, prev, pause-label item, next, separator.
  const auto playing = BuildMenu(true, true, "Track", "Artist", "Prev",
                                 "Play", "Pause", "Next", "Show window",
                                 "Quit");
  assert(playing.size() == 8);
  assert(playing[0].id == 1 && !playing[0].enabled);
  assert(playing[0].label == "Track - Artist");
  assert(playing[2].label == "Prev");
  assert(playing[3].label == "Pause");
  assert(playing[4].label == "Next");
  // Paused: the same item shows the play label.
  const auto paused = BuildMenu(true, false, "Track", "Artist", "Prev",
                                "Play", "Pause", "Next", "Show window",
                                "Quit");
  assert(paused[3].label == "Play");
  // Empty title: no header row, separators adjacent is intentional (the
  // layout stays valid and hosts collapse empty sections visually).
  const auto untitled = BuildMenu(true, false, "", "Artist", "Prev", "Play",
                                  "Pause", "Next", "Show window", "Quit");
  assert(untitled.size() == 7);
  // Actionable ids: clicks only do something for controls, Show and Quit.
  using ypm_sni::IsActionableMenuId;
  assert(IsActionableMenuId(2) && IsActionableMenuId(3) &&
         IsActionableMenuId(4) && IsActionableMenuId(6) &&
         IsActionableMenuId(8));
  assert(!IsActionableMenuId(1) && !IsActionableMenuId(5) &&
         !IsActionableMenuId(7) && !IsActionableMenuId(0) &&
         !IsActionableMenuId(999) && !IsActionableMenuId(-3));
}

void TestLayoutSerialization() {
  using ypm_sni::BuildLayoutNode;
  using ypm_sni::BuildMenu;
  const auto items = BuildMenu(false, false, "", "", "Prev", "Play", "Pause",
                               "Next", "Show window", "Quit");
  const ypm_sni::MenuItem root = {0, "", "", true, true};
  g_autoptr(GVariant) node = BuildLayoutNode(root, items, -1);
  assert(node != nullptr);
  assert(g_variant_is_of_type(node, G_VARIANT_TYPE("(ia{sv}av)")));
  gint32 root_id = -1;
  g_variant_get_child(node, 0, "i", &root_id);
  assert(root_id == 0);
  g_autoptr(GVariant) children = g_variant_get_child_value(node, 2);
  assert(g_variant_n_children(children) == 2);
  // Children are variant-wrapped full nodes, not bare ids.
  g_autoptr(GVariant) first = g_variant_get_child_value(children, 0);
  g_autoptr(GVariant) first_node = g_variant_get_variant(first);
  assert(g_variant_is_of_type(first_node, G_VARIANT_TYPE("(ia{sv}av)")));
  g_autoptr(GVariant) first_props = g_variant_get_child_value(first_node, 1);
  g_autoptr(GVariant) label = g_variant_lookup_value(first_props, "label",
                                                     G_VARIANT_TYPE_STRING);
  assert(label != nullptr);
  assert(g_strcmp0(g_variant_get_string(label, nullptr), "Show window") == 0);
  // depth 0: no children at all.
  g_autoptr(GVariant) shallow = BuildLayoutNode(root, items, 0);
  g_autoptr(GVariant) shallow_children = g_variant_get_child_value(shallow, 2);
  assert(g_variant_n_children(shallow_children) == 0);
  // Mnemonic escaping lands in serialized labels.
  const auto underscored = BuildMenu(false, false, "", "", "Prev", "Play",
                                     "Pause", "Next", "_Show", "_Quit");
  g_autoptr(GVariant) node2 = BuildLayoutNode(root, underscored, -1);
  g_autoptr(GVariant) children2 = g_variant_get_child_value(node2, 2);
  g_autoptr(GVariant) first2 = g_variant_get_child_value(children2, 0);
  g_autoptr(GVariant) first_node2 = g_variant_get_variant(first2);
  g_autoptr(GVariant) props2 = g_variant_get_child_value(first_node2, 1);
  g_autoptr(GVariant) label2 = g_variant_lookup_value(props2, "label",
                                                      G_VARIANT_TYPE_STRING);
  assert(label2 != nullptr);
  assert(g_strcmp0(g_variant_get_string(label2, nullptr), "__Show") == 0);
}

}  // namespace

int main() {
  TestEscapeMnemonic();
  TestValidBusName();
  TestMakeBusName();
  TestBuildMenu();
  TestLayoutSerialization();
  printf("status_notifier_utils tests passed\n");
  return 0;
}
