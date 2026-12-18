#!/bin/sh
# Builds the audio tap, the C library of native/tap, for Apple silicon and
# Intel. Needs the Xcode command line tools.
#
#   scripts/tap.sh [out-file]
#
# Without a file it goes where `go run .` in mygo/ finds it. ARCHS names other
# architectures than both.
set -eu

here=$(cd "$(dirname "$0")/.." && pwd)
out=${1:-$here/native/tap/build/libypmtap.dylib}
mkdir -p "$(dirname "$out")"

flags=
for arch in ${ARCHS:-arm64 x86_64}; do flags="$flags -arch $arch"; done
# flags is a list.
xcrun clang -dynamiclib -O2 -Wall $flags -mmacosx-version-min=12.0 \
	-install_name @rpath/libypmtap.dylib -framework AudioToolbox -framework CoreAudio \
	-o "$out" "$here/native/tap/tap.c" "$here/native/tap/spectrum.c"
codesign --force --sign - "$out" 2>/dev/null
echo "$out"
