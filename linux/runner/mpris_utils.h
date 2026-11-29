#ifndef RUNNER_MPRIS_UTILS_H_
#define RUNNER_MPRIS_UTILS_H_

#include <cmath>
#include <cstdint>
#include <limits>
#include <string>

namespace ypm_mpris {

inline int64_t SecondsToMicroseconds(double seconds) {
  if (!std::isfinite(seconds) || seconds <= 0) return 0;
  constexpr double kMicroseconds = 1000000.0;
  const double max_seconds =
      static_cast<double>(std::numeric_limits<int64_t>::max()) /
      kMicroseconds;
  if (seconds >= max_seconds) return std::numeric_limits<int64_t>::max();
  return static_cast<int64_t>(seconds * kMicroseconds + 0.5);
}

inline double MicrosecondsToSeconds(int64_t microseconds) {
  return static_cast<double>(microseconds) / 1000000.0;
}

// MPRIS track ids are D-Bus object paths. Hex-encoding keeps arbitrary source
// ids valid and stable while preserving uniqueness.
inline std::string TrackIdForKey(const std::string& key) {
  static constexpr char kPrefix[] = "/org/mpris/MediaPlayer2/Track/t";
  static constexpr char kHex[] = "0123456789abcdef";
  std::string out(kPrefix);
  if (key.empty()) return out + "none";
  out.reserve(out.size() + key.size() * 2);
  for (const unsigned char c : key) {
    out.push_back(kHex[c >> 4]);
    out.push_back(kHex[c & 0x0f]);
  }
  return out;
}

inline const char* LoopStatusForRepeatMode(const std::string& repeat_mode) {
  if (repeat_mode == "off") return "None";
  if (repeat_mode == "one") return "Track";
  return "Playlist";
}

inline const char* RepeatModeForLoopStatus(const std::string& loop_status) {
  if (loop_status == "None") return "off";
  if (loop_status == "Track") return "one";
  if (loop_status == "Playlist") return "all";
  return "";
}

}  // namespace ypm_mpris

#endif  // RUNNER_MPRIS_UTILS_H_
