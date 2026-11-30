// Test entry points for window_placement.h (test/app/window_placement_test.dart).
// The runners include the header themselves; this file only makes the same
// code reachable from Dart through the plugin library.

#include "window_placement.h"

#include <stdint.h>

#if defined(_WIN32)
#define YPM_EXPORT __declspec(dllexport)
#else
#define YPM_EXPORT __attribute__((visibility("default")))
#endif

/// [saved]: x, y, width, height. [screens]: x, y, width, height, scale per
/// screen. [limits]: the ypm_window_limits fields in order. [out]: x, y,
/// width, height. Returns a YPM_PLACE_* value.
YPM_EXPORT int32_t ypm_window_place_test(const double *saved, int32_t flags,
                                         const double *screens, int32_t count,
                                         int32_t primary, const double *limits,
                                         double *out) {
  ypm_screen list[16];
  if (count > 16) count = 16;
  for (int32_t i = 0; i < count; i++) {
    const double *s = screens + i * 5;
    list[i].work = ypm_wp_rect(s[0], s[1], s[2], s[3]);
    list[i].scale = s[4];
  }
  ypm_window_limits l = ypm_window_default_limits();
  if (limits) {
    l.min_width = limits[0];
    l.min_height = limits[1];
    l.default_width = limits[2];
    l.default_height = limits[3];
    l.title_height = limits[4];
    l.min_title_visible = limits[5];
    l.min_visible_fraction = limits[6];
  }
  ypm_rect s = ypm_wp_rect(0, 0, 0, 0), r = s;
  if (saved) s = ypm_wp_rect(saved[0], saved[1], saved[2], saved[3]);
  const int result =
      ypm_window_place(saved ? &s : NULL, flags, count > 0 ? list : NULL,
                       count, primary, &l, &r);
  out[0] = r.x;
  out[1] = r.y;
  out[2] = r.width;
  out[3] = r.height;
  return result;
}

/// Parses [json]; writes x, y, width, height to [out]. Returns the flags.
YPM_EXPORT int32_t ypm_window_parse_test(const char *json, double *out) {
  ypm_rect r = ypm_wp_rect(0, 0, 0, 0);
  const int flags = ypm_window_parse(json, &r);
  out[0] = r.x;
  out[1] = r.y;
  out[2] = r.width;
  out[3] = r.height;
  return flags;
}

/// ypm_window_save_json for [rect] (x, y, width, height); returns the length.
YPM_EXPORT int32_t ypm_window_save_json_test(const double *rect, double scale,
                                             int32_t state, int32_t position,
                                             char *buf, int32_t size) {
  return ypm_window_save_json(ypm_wp_rect(rect[0], rect[1], rect[2], rect[3]),
                              scale, state, position, buf,
                              size > 0 ? (size_t)size : 0);
}
