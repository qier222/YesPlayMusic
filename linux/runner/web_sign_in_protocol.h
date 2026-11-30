#ifndef RUNNER_WEB_SIGN_IN_PROTOCOL_H_
#define RUNNER_WEB_SIGN_IN_PROTOCOL_H_

#include <cstddef>
#include <string>

namespace ypm_web_sign_in {

constexpr char kProtocolMagic[] = "YPWSI1";
constexpr std::size_t kMaxNoiseBytes = 64 * 1024;
constexpr std::size_t kMaxFrameBytes = 1024 * 1024;
constexpr std::size_t kMaxFrameLines = 32;

inline std::string HexEncode(const std::string& value) {
  static constexpr char kDigits[] = "0123456789abcdef";
  std::string out;
  out.reserve(value.size() * 2);
  for (const unsigned char c : value) {
    out.push_back(kDigits[c >> 4]);
    out.push_back(kDigits[c & 0x0f]);
  }
  return out;
}

inline int HexValue(char c) {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}

inline bool HexDecode(const std::string& hex, std::string* out) {
  if (hex.size() % 2 != 0) return false;
  out->clear();
  out->reserve(hex.size() / 2);
  for (std::size_t i = 0; i < hex.size(); i += 2) {
    const int high = HexValue(hex[i]);
    const int low = HexValue(hex[i + 1]);
    if (high < 0 || low < 0) return false;
    out->push_back(static_cast<char>((high << 4) | low));
  }
  return true;
}

enum class FrameParseStatus {
  kIncomplete,
  kComplete,
  kMalformed,
  kTooLarge,
};

struct ResultFrame {
  bool success = false;
  std::string cookie;
  std::string code;
  std::string message;
  std::size_t consumed_bytes = 0;
};

// Parses one complete helper result frame. The helper owns stdout, but WebKit
// auxiliary processes can inherit that pipe; therefore limited noise before
// the magic is skipped and a frame is complete as soon as its explicit end
// line arrives, without waiting for EOF or process exit.
inline FrameParseStatus ParseResultFrame(const std::string& input,
                                         ResultFrame* frame) {
  const std::string magic = std::string(kProtocolMagic) + '\n';
  const std::size_t magic_pos = input.find(magic);
  if (magic_pos == std::string::npos) {
    return input.size() > kMaxNoiseBytes ? FrameParseStatus::kTooLarge
                                         : FrameParseStatus::kIncomplete;
  }
  if (magic_pos > kMaxNoiseBytes) return FrameParseStatus::kTooLarge;

  bool seen_ok = false;
  bool seen_error = false;
  bool seen_code = false;
  std::string cookie;
  std::string message;
  std::string code;
  std::size_t line_count = 0;
  std::size_t pos = magic_pos + magic.size();
  bool ended = false;

  while (true) {
    const std::size_t newline = input.find('\n', pos);
    if (newline == std::string::npos) {
      return input.size() - magic_pos > kMaxFrameBytes
                 ? FrameParseStatus::kTooLarge
                 : FrameParseStatus::kIncomplete;
    }

    std::string line = input.substr(pos, newline - pos);
    pos = newline + 1;
    if (!line.empty() && line.back() == '\r') line.pop_back();
    if (line == "end") {
      ended = true;
      break;
    }

    if (++line_count > kMaxFrameLines) return FrameParseStatus::kMalformed;
    const std::size_t equals = line.find('=');
    if (equals == std::string::npos) return FrameParseStatus::kMalformed;
    const std::string key = line.substr(0, equals);
    const std::string value = line.substr(equals + 1);

    if (key == "ok" && !seen_ok) {
      if (!HexDecode(value, &cookie)) return FrameParseStatus::kMalformed;
      seen_ok = true;
    } else if (key == "error" && !seen_error) {
      if (!HexDecode(value, &message)) return FrameParseStatus::kMalformed;
      seen_error = true;
    } else if (key == "code" && !seen_code) {
      if (!HexDecode(value, &code)) return FrameParseStatus::kMalformed;
      seen_code = true;
    } else {
      return FrameParseStatus::kMalformed;
    }

    if (pos - magic_pos > kMaxFrameBytes) return FrameParseStatus::kTooLarge;
  }

  if (!ended || seen_ok == seen_error || (seen_ok && seen_code)) {
    return FrameParseStatus::kMalformed;
  }

  frame->success = seen_ok;
  frame->cookie = cookie;
  frame->code = code.empty() ? "failed" : code;
  frame->message = message.empty() ? "web sign-in failed" : message;
  frame->consumed_bytes = pos;
  return FrameParseStatus::kComplete;
}

// Cookie change signals can arrive while the asynchronous cookie query is
// still in flight. The gate records that signal as dirty instead of dropping
// it, and Finish() tells the caller whether a fresh query must be started.
class CookieCheckGate {
 public:
  bool Begin() {
    if (in_flight_) {
      dirty_ = true;
      return false;
    }
    in_flight_ = true;
    return true;
  }

  bool Finish() {
    in_flight_ = false;
    if (!dirty_) return false;
    dirty_ = false;
    return true;
  }

 private:
  bool in_flight_ = false;
  bool dirty_ = false;
};

}  // namespace ypm_web_sign_in

#endif  // RUNNER_WEB_SIGN_IN_PROTOCOL_H_
