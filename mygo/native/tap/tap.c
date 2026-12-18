// The audio tap of the Flutter version, native/audio_tap.c, for Go. Only where
// it finds libmpv differs: Flutter's is the Mpv.framework, Go's is the library
// it opened, of any name.

#include "../../../native/audio_tap.c"

#include <dlfcn.h>

/// ypm_tap_install for the library that has the function in_mpv. Call it
/// before the first song plays. 1 = hooked; 0 = not available.
YPM_EXPORT int32_t ypm_tap_install_in(const void *in_mpv) {
  if (atomic_load(&installed)) return 1;
  Dl_info info;
  if (!dladdr(in_mpv, &info)) return 0;
  const uint32_t n = _dyld_image_count();
  for (uint32_t i = 0; i < n; i++) {
    const struct mach_header *mh = _dyld_get_image_header(i);
    if ((const void *)mh != info.dli_fbase || mh->magic != MH_MAGIC_64) continue;
    if (rebind_image((const struct mach_header_64 *)mh,
                     _dyld_get_image_vmaddr_slide(i)) == 0)
      return 0;
    atomic_store(&installed, 1);
    return 1;
  }
  return 0;
}
