#!/usr/bin/env bash
# Fails unless libgcc_s.so.1 is the Linux executable's first DT_NEEDED, so
# LuaJIT (via system libmpv) can't bind part of the _Unwind_* API to the copy
# libflutter_linux_gtk.so exports. See linux/runner/CMakeLists.txt, issue #2532.
set -euo pipefail
exe="${1:?usage: $0 <path to bundle/yesplaymusic>}"
first=$(readelf -dW "$exe" | sed -n 's/.*(NEEDED).*\[\(.*\)\]/\1/p' | head -n1)
if [ "$first" != "libgcc_s.so.1" ]; then
  echo "error: first DT_NEEDED of $exe is '$first', expected libgcc_s.so.1" >&2
  exit 1
fi
echo "ok: $exe loads libgcc_s.so.1 first"
