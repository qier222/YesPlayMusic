#include "mpris_utils.h"

#include <cassert>
#include <cmath>
#include <cstdint>
#include <cstdio>
#include <limits>
#include <string>

namespace {

bool ValidObjectPath(const std::string& path) {
  if (path.empty() || path[0] != '/' || path.back() == '/') return false;
  bool segment = false;
  for (const char ch : path.substr(1)) {
    if (ch == '/') {
      if (!segment) return false;
      segment = false;
      continue;
    }
    const bool valid = (ch >= 'a' && ch <= 'z') ||
                       (ch >= 'A' && ch <= 'Z') ||
                       (ch >= '0' && ch <= '9') || ch == '_';
    if (!valid) return false;
    segment = true;
  }
  return segment;
}

}  // namespace

int main() {
  using namespace ypm_mpris;

  assert(SecondsToMicroseconds(1.5) == 1500000);
  assert(SecondsToMicroseconds(0) == 0);
  assert(SecondsToMicroseconds(-4) == 0);
  assert(SecondsToMicroseconds(NAN) == 0);
  assert(SecondsToMicroseconds(INFINITY) == 0);
  assert(SecondsToMicroseconds(1e100) ==
         std::numeric_limits<int64_t>::max());
  assert(MicrosecondsToSeconds(1500000) == 1.5);

  const std::string id = TrackIdForKey("local:1");
  assert(id == "/org/mpris/MediaPlayer2/Track/t6c6f63616c3a31");
  assert(ValidObjectPath(id));
  assert(ValidObjectPath(TrackIdForKey("unicode/中文?")));
  assert(TrackIdForKey("a") != TrackIdForKey("b"));

  assert(std::string(LoopStatusForRepeatMode("off")) == "None");
  assert(std::string(LoopStatusForRepeatMode("one")) == "Track");
  assert(std::string(LoopStatusForRepeatMode("all")) == "Playlist");
  assert(std::string(LoopStatusForRepeatMode("unknown")) == "Playlist");
  assert(std::string(RepeatModeForLoopStatus("None")) == "off");
  assert(std::string(RepeatModeForLoopStatus("Track")) == "one");
  assert(std::string(RepeatModeForLoopStatus("Playlist")) == "all");
  assert(std::string(RepeatModeForLoopStatus("invalid")).empty());

  std::puts("mpris_utils_test: ok");
  return 0;
}
