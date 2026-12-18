#!/bin/sh
# Builds the Dynamic Island, the Swift library of native/island, for Apple
# silicon and Intel. Needs the Xcode command line tools.
#
#   scripts/island.sh [--testing] [out-file]
#
# Without a file it goes where `go run .` in mygo/ finds it. A development build
# runs without it too: it logs that it is missing and shows no island.
# --testing adds what the tests of internal/platform use. ARCHS names other
# architectures than both.
set -eu

here=$(cd "$(dirname "$0")/.." && pwd)
src="$here/native/island"
testing=
[ "${1:-}" = --testing ] && { testing="$src/Testing.swift"; shift; }
out=${1:-$src/build/libypmisland.dylib}
work=$(mktemp -d /tmp/ypm-island.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir -p "$(dirname "$out")"

for arch in ${ARCHS:-arm64 x86_64}; do
	# testing is one path or nothing.
	xcrun swiftc -emit-library -O -swift-version 5 -target "$arch-apple-macos12.0" \
		-module-name YPMIsland -Xlinker -install_name -Xlinker @rpath/libypmisland.dylib \
		-o "$work/$arch.dylib" \
		"$src/DynamicIsland.swift" "$src/Spectrum.swift" "$src/Bridge.swift" ${testing:+"$testing"}
done
lipo -create "$work/"*.dylib -output "$out"
codesign --force --sign - "$out" 2>/dev/null
echo "$out"
