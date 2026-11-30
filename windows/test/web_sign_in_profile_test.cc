#include "web_sign_in_profile.h"

#include <cassert>
#include <cstdint>
#include <cstdio>
#include <string>

int main() {
  using ypm_web_sign_in_profile::OwnershipMarkerPath;
  using ypm_web_sign_in_profile::ParseUserDataDirName;

  std::uint32_t pid = 0;
  assert(ParseUserDataDirName(
      L"websignin-1234-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(pid == 1234);
  assert(ParseUserDataDirName(
      L"websignin-1-{01234567-89ab-cdef-0123-456789abcdef}", &pid));
  assert(pid == 1);

  assert(!ParseUserDataDirName(
      L"websignin-1234-{01234567-89AB-CDEF-0123-456789ABCDEF}-extra", &pid));
  assert(!ParseUserDataDirName(
      L"xwebsignin-1234-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-0-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-001234-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-4294967296-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-99999999999999999999999999999999999999-{01234567-89AB-CDEF-0123-456789ABCDEF}",
      &pid));
  assert(!ParseUserDataDirName(
      L"websignin-12x-{01234567-89AB-CDEF-0123-456789ABCDEF}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-1234-01234567-89AB-CDEF-0123-456789ABCDEF", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-1234-{01234567-89AB-CDEF-0123-456789ABCDE}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-1234-{01234567-89AB-CDEF-0123-456789ABCDEG}", &pid));
  assert(!ParseUserDataDirName(
      L"websignin-1234-{0123456789AB-CDEF-0123-456789ABCDEF}", &pid));

  assert(OwnershipMarkerPath(L"C:\\Temp\\websignin-1-{01234567-89AB-CDEF-0123-456789ABCDEF}") ==
         L"C:\\Temp\\websignin-1-{01234567-89AB-CDEF-0123-456789ABCDEF}.yesplaymusic-signin");

  std::puts("web_sign_in_profile_test: ok");
  return 0;
}
