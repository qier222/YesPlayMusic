// Main window geometry that survives a restart (issue #2526): where the window
// was and how big it was, and where to put it on the screens that exist now.
//
// Header-only and pure (no OS calls), so every runner uses the same rules:
// macOS through Runner-Bridging-Header.h, Windows and Linux by including it
// directly. native/window_placement.c exports test wrappers so
// test/app/window_placement_test.dart checks exactly this code.
//
// Coordinates: one space for all screens, origin top-left, y pointing down,
// negative values allowed (a screen left of or above the primary one).
// Windows passes physical pixels with each monitor's scale; macOS (flipped
// points) and Linux (GDK logical pixels) pass scale 1.
//
// The saved file (window.json) holds the window's top-left in those screen
// coordinates and its size in logical pixels, as integers:
//   {"version": 1, "x": -1600, "y": 120, "width": 1440, "height": 900}
// "x"/"y" are left out where the platform can't place windows (Wayland).

#ifndef YPM_WINDOW_PLACEMENT_H
#define YPM_WINDOW_PLACEMENT_H

#include <math.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// Design size and the smallest size the layout supports, in logical pixels.
#define YPM_WINDOW_DEFAULT_WIDTH 1440
#define YPM_WINDOW_DEFAULT_HEIGHT 900
#define YPM_WINDOW_MIN_WIDTH 1280
#define YPM_WINDOW_MIN_HEIGHT 800

// What ypm_window_parse found.
#define YPM_WINDOW_HAS_SIZE 1
#define YPM_WINDOW_HAS_POSITION 2

// How ypm_window_place placed the window.
#define YPM_PLACE_NONE (-1)    // no usable screen: keep the platform default
#define YPM_PLACE_DEFAULT 0    // nothing saved: default size, centered
#define YPM_PLACE_RESTORED 1   // exactly as saved
#define YPM_PLACE_ADJUSTED 2   // resized and/or pulled into its screen
#define YPM_PLACE_MOVED 3      // its screen is gone: centered on the primary

typedef struct {
  double x, y, width, height;
} ypm_rect;

typedef struct {
  ypm_rect work;  // visible area: without taskbar, Dock and menu bar
  double scale;   // screen units per logical pixel (Windows DPI / 96)
} ypm_screen;

typedef struct {
  double min_width, min_height;          // logical
  double default_width, default_height;  // logical
  // The strip along the top that drags the window, and how much of its width
  // must be on a screen for the window to count as reachable. Logical.
  double title_height, min_title_visible;
  // Below this share of its area on screens, a window is pulled back in.
  double min_visible_fraction;
} ypm_window_limits;

static inline ypm_window_limits ypm_window_default_limits(void) {
  ypm_window_limits l;
  l.min_width = YPM_WINDOW_MIN_WIDTH;
  l.min_height = YPM_WINDOW_MIN_HEIGHT;
  l.default_width = YPM_WINDOW_DEFAULT_WIDTH;
  l.default_height = YPM_WINDOW_DEFAULT_HEIGHT;
  l.title_height = 32;
  l.min_title_visible = 120;
  l.min_visible_fraction = 0.9;
  return l;
}

static inline ypm_rect ypm_wp_rect(double x, double y, double w, double h) {
  ypm_rect r;
  r.x = x;
  r.y = y;
  r.width = w;
  r.height = h;
  return r;
}

static inline int ypm_wp_finite(double v) { return isfinite(v) && fabs(v) < 1e7; }

static inline int ypm_wp_screen_ok(const ypm_screen* s) {
  return ypm_wp_finite(s->work.x) && ypm_wp_finite(s->work.y) &&
         ypm_wp_finite(s->work.width) && ypm_wp_finite(s->work.height) &&
         s->work.width > 0 && s->work.height > 0;
}

static inline double ypm_wp_scale(const ypm_screen* s) {
  return ypm_wp_finite(s->scale) && s->scale > 0 ? s->scale : 1;
}

static inline double ypm_wp_span(double a0, double a1, double b0, double b1) {
  const double lo = a0 > b0 ? a0 : b0;
  const double hi = a1 < b1 ? a1 : b1;
  return hi > lo ? hi - lo : 0;
}

static inline double ypm_wp_overlap(ypm_rect a, ypm_rect b) {
  return ypm_wp_span(a.x, a.x + a.width, b.x, b.x + b.width) *
         ypm_wp_span(a.y, a.y + a.height, b.y, b.y + b.height);
}

// Clamps [size] (screen units) to [min, the work area].
static inline double ypm_wp_clamp_size(double size, double min, double max) {
  if (size < min) size = min;
  if (size > max) size = max;
  return size;
}

// Moves [r] (already no bigger than [work]) fully inside [work].
static inline ypm_rect ypm_wp_inside(ypm_rect r, ypm_rect work) {
  if (r.x + r.width > work.x + work.width) r.x = work.x + work.width - r.width;
  if (r.x < work.x) r.x = work.x;
  if (r.y + r.height > work.y + work.height) {
    r.y = work.y + work.height - r.height;
  }
  if (r.y < work.y) r.y = work.y;
  return r;
}

// A window of [width] × [height] logical pixels, sized for [s] and centered
// on its work area.
static inline ypm_rect ypm_wp_center(double width, double height,
                                     const ypm_screen* s,
                                     const ypm_window_limits* l) {
  const double k = ypm_wp_scale(s);
  const ypm_rect w = s->work;
  const double cw = ypm_wp_clamp_size(width * k, l->min_width * k, w.width);
  const double ch = ypm_wp_clamp_size(height * k, l->min_height * k, w.height);
  return ypm_wp_rect(w.x + (w.width - cw) / 2, w.y + (w.height - ch) / 2, cw,
                     ch);
}

// Whether [r] can be used where it is: enough of it is on screens, and the
// strip along its top is on one screen top to bottom and wide enough to grab.
static inline int ypm_wp_reachable(ypm_rect r, const ypm_screen* screens,
                                   int count, double scale,
                                   const ypm_window_limits* l) {
  const double strip = l->title_height * scale;
  double visible = 0, grab = 0;
  for (int i = 0; i < count; i++) {
    if (!ypm_wp_screen_ok(&screens[i])) continue;
    const ypm_rect w = screens[i].work;
    visible += ypm_wp_overlap(r, w);
    if (r.y >= w.y && r.y + strip <= w.y + w.height) {
      grab += ypm_wp_span(r.x, r.x + r.width, w.x, w.x + w.width);
    }
  }
  const double need = l->min_title_visible * scale;
  return visible >= r.width * r.height * l->min_visible_fraction &&
         grab >= (need < r.width ? need : r.width);
}

// Where to put the window. [saved] is what ypm_window_parse read ([flags] says
// which parts are there; NULL or 0 means nothing saved). [primary] indexes
// [screens]: the fallback screen. Writes the frame in screen coordinates to
// [out] and returns a YPM_PLACE_* value.
static inline int ypm_window_place(const ypm_rect* saved, int flags,
                                   const ypm_screen* screens, int count,
                                   int primary, const ypm_window_limits* l,
                                   ypm_rect* out) {
  if (!screens || count <= 0 || !l || !out) return YPM_PLACE_NONE;
  if (primary < 0 || primary >= count || !ypm_wp_screen_ok(&screens[primary])) {
    primary = -1;
    for (int i = 0; i < count && primary < 0; i++) {
      if (ypm_wp_screen_ok(&screens[i])) primary = i;
    }
    if (primary < 0) return YPM_PLACE_NONE;
  }
  const ypm_screen* home = &screens[primary];

  const int has_size = saved && (flags & YPM_WINDOW_HAS_SIZE) &&
                       ypm_wp_finite(saved->width) &&
                       ypm_wp_finite(saved->height) && saved->width > 0 &&
                       saved->height > 0;
  if (!has_size) {
    *out = ypm_wp_center(l->default_width, l->default_height, home, l);
    return YPM_PLACE_DEFAULT;
  }
  const int has_position = (flags & YPM_WINDOW_HAS_POSITION) &&
                           ypm_wp_finite(saved->x) && ypm_wp_finite(saved->y);
  if (!has_position) {
    // Size only (Wayland): the compositor picks the position.
    *out = ypm_wp_center(saved->width, saved->height, home, l);
    const double k = ypm_wp_scale(home);
    return fabs(out->width - saved->width * k) < 0.5 &&
                   fabs(out->height - saved->height * k) < 0.5
               ? YPM_PLACE_RESTORED
               : YPM_PLACE_ADJUSTED;
  }

  // The screen it was on: the one it overlaps most, each sized at its own
  // scale. The primary screen wins ties.
  int best = -1;
  double best_area = 0;
  for (int n = 0; n < count; n++) {
    const int i = n == 0 ? primary : (n <= primary ? n - 1 : n);
    if (!ypm_wp_screen_ok(&screens[i])) continue;
    const double k = ypm_wp_scale(&screens[i]);
    const double a = ypm_wp_overlap(
        ypm_wp_rect(saved->x, saved->y, saved->width * k, saved->height * k),
        screens[i].work);
    if (a > best_area) {
      best_area = a;
      best = i;
    }
  }
  if (best < 0) {
    // Entirely off every screen (e.g. on a monitor that's been unplugged).
    *out = ypm_wp_center(saved->width, saved->height, home, l);
    return YPM_PLACE_MOVED;
  }

  const ypm_screen* target = &screens[best];
  const double k = ypm_wp_scale(target);
  const ypm_rect wanted =
      ypm_wp_rect(saved->x, saved->y, saved->width * k, saved->height * k);
  ypm_rect r = wanted;
  r.width = ypm_wp_clamp_size(r.width, l->min_width * k, target->work.width);
  r.height = ypm_wp_clamp_size(r.height, l->min_height * k, target->work.height);
  if (r.width == wanted.width && r.height == wanted.height &&
      ypm_wp_reachable(r, screens, count, k, l)) {
    *out = r;
    return YPM_PLACE_RESTORED;
  }
  *out = ypm_wp_inside(r, target->work);
  return YPM_PLACE_ADJUSTED;
}

// Reads an integer member of a flat JSON object. Integers only: strtod would
// follow the C locale's decimal separator, which GTK sets from the desktop.
static inline int ypm_wp_read(const char* json, const char* key, double* out) {
  char pattern[32];
  snprintf(pattern, sizeof pattern, "\"%s\"", key);
  // The first occurrence followed by a colon: a key, not a string value.
  const char* p = json;
  for (;;) {
    p = strstr(p, pattern);
    if (!p) return 0;
    p += strlen(pattern);
    while (*p == ' ' || *p == '\t' || *p == '\r' || *p == '\n') p++;
    if (*p == ':') break;
  }
  p++;
  while (*p == ' ' || *p == '\t' || *p == '\r' || *p == '\n') p++;
  char* end = NULL;
  const long v = strtol(p, &end, 10);
  if (end == p || v < -10000000L || v > 10000000L) return 0;
  // A fraction is fine (rounded away); anything else after the number is not.
  if (*end == '.') {
    end++;
    while (*end >= '0' && *end <= '9') end++;
  }
  while (*end == ' ' || *end == '\t' || *end == '\r' || *end == '\n') end++;
  if (*end != ',' && *end != '}') return 0;
  *out = (double)v;
  return 1;
}

// Parses window.json. Returns YPM_WINDOW_HAS_* flags; 0 when there's no usable
// size (missing, empty or damaged file), in which case [out] is untouched.
static inline int ypm_window_parse(const char* json, ypm_rect* out) {
  if (!json || !out) return 0;
  double x = 0, y = 0, w = 0, h = 0;
  if (!ypm_wp_read(json, "width", &w) || !ypm_wp_read(json, "height", &h) ||
      w <= 0 || h <= 0) {
    return 0;
  }
  int flags = YPM_WINDOW_HAS_SIZE;
  if (ypm_wp_read(json, "x", &x) && ypm_wp_read(json, "y", &y)) {
    flags |= YPM_WINDOW_HAS_POSITION;
  } else {
    x = y = 0;
  }
  *out = ypm_wp_rect(x, y, w, h);
  return flags;
}

// Window states whose frame is not the user's normal frame. Saving never
// happens in them, so a maximized, full-screen, minimized or snapped window
// leaves the last normal frame on disk.
#define YPM_WINDOW_MINIMIZED 1
#define YPM_WINDOW_MAXIMIZED 2
#define YPM_WINDOW_FULLSCREEN 4
#define YPM_WINDOW_TILED 8

// Writes window.json for the window's current [frame] (screen units; [scale]
// as in ypm_screen, for the screen it's on) into [buf]. Returns the length, or
// 0 when nothing should be written: [state] isn't normal, the frame isn't a
// usable size, or [buf] is too small.
static inline int ypm_window_save_json(ypm_rect frame, double scale, int state,
                                       int has_position, char* buf,
                                       size_t size) {
  if (state != 0 || !buf || size == 0) return 0;
  if (!ypm_wp_finite(scale) || scale <= 0) scale = 1;
  const double w = frame.width / scale, h = frame.height / scale;
  if (!ypm_wp_finite(w) || !ypm_wp_finite(h) || w < 1 || h < 1) return 0;
  int n;
  if (has_position && ypm_wp_finite(frame.x) && ypm_wp_finite(frame.y)) {
    n = snprintf(buf, size,
                 "{\"version\": 1, \"x\": %ld, \"y\": %ld, \"width\": %ld, "
                 "\"height\": %ld}\n",
                 lround(frame.x), lround(frame.y), lround(w), lround(h));
  } else {
    n = snprintf(buf, size, "{\"version\": 1, \"width\": %ld, \"height\": %ld}\n",
                 lround(w), lround(h));
  }
  return n > 0 && (size_t)n < size ? n : 0;
}

#endif
