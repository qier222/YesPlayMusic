#ifndef RUNNER_WEB_SIGN_IN_PROFILE_H_
#define RUNNER_WEB_SIGN_IN_PROFILE_H_

#include <cstddef>
#include <cstdint>
#include <limits>
#include <string>

namespace ypm_web_sign_in_profile {

constexpr wchar_t kUserDataDirPrefix[] = L"websignin-";
constexpr wchar_t kOwnershipMarkerSuffix[] = L".yesplaymusic-signin";

inline bool IsHexDigit(wchar_t c) {
  return (c >= L'0' && c <= L'9') || (c >= L'a' && c <= L'f') ||
         (c >= L'A' && c <= L'F');
}

// Accepts exactly the generated directory shape:
// websignin-<decimal pid>-{XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX}
// Prefix matching or trailing characters are deliberately not accepted.
inline bool ParseUserDataDirName(const std::wstring& name, std::uint32_t* pid) {
  constexpr std::size_t kPrefixLength = sizeof(kUserDataDirPrefix) / sizeof(wchar_t) - 1;
  if (name.compare(0, kPrefixLength, kUserDataDirPrefix) != 0) return false;

  std::size_t pos = kPrefixLength;
  if (pos >= name.size() || name[pos] < L'0' || name[pos] > L'9') return false;
  const std::size_t pid_start = pos;
  std::uint64_t parsed_pid = 0;
  while (pos < name.size() && name[pos] >= L'0' && name[pos] <= L'9') {
    const unsigned digit = static_cast<unsigned>(name[pos] - L'0');
    if (parsed_pid >
        (std::numeric_limits<std::uint32_t>::max() - digit) / 10) {
      return false;
    }
    parsed_pid = parsed_pid * 10 + digit;
    ++pos;
  }
  if (pos - pid_start > 1 && name[pid_start] == L'0') return false;
  if (parsed_pid == 0 || pos >= name.size() || name[pos] != L'-') return false;
  ++pos;

  const std::size_t guid_length = name.size() - pos;
  if (guid_length != 38) return false;
  if (name[pos] != L'{' || name.back() != L'}') return false;
  constexpr int kHyphenOffsets[] = {9, 14, 19, 24};
  for (std::size_t i = 1; i < 37; i++) {
    bool hyphen = false;
    for (const int offset : kHyphenOffsets) {
      if (static_cast<int>(i) == offset) {
        hyphen = true;
        break;
      }
    }
    const wchar_t c = name[pos + i];
    if (hyphen) {
      if (c != L'-') return false;
    } else if (!IsHexDigit(c)) {
      return false;
    }
  }

  if (pid != nullptr) *pid = static_cast<uint32_t>(parsed_pid);
  return true;
}

inline std::wstring OwnershipMarkerPath(const std::wstring& directory) {
  return directory + kOwnershipMarkerSuffix;
}

}  // namespace ypm_web_sign_in_profile

#endif  // RUNNER_WEB_SIGN_IN_PROFILE_H_
