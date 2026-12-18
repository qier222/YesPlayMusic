#!/bin/sh
# Downloads Sparkle and builds the library of native/updater against it, for
# Apple silicon and Intel. Needs the Xcode command line tools.
#
#   scripts/updater.sh [out-dir]
#
# out-dir (default native/updater/build) gets libypmupdater.dylib,
# Sparkle.framework and Sparkle's bin/ (sign_update, generate_keys).
set -eu

version=2.11.0
sum=34940e60a4f8a0b1c3bcbb8a6ecc15a0708b55d0b667e9a3bfc732df354bb89e

here=$(cd "$(dirname "$0")/.." && pwd)
src="$here/native/updater"
out=${1:-$src/build}
work=$(mktemp -d /tmp/ypm-updater.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir -p "$out"

archive=${SPARKLE_TAR:-$src/build/Sparkle-$version.tar.xz}
if [ ! -e "$archive" ]; then
	mkdir -p "$(dirname "$archive")"
	curl -fsSL -o "$archive.tmp" "https://github.com/sparkle-project/Sparkle/releases/download/$version/Sparkle-$version.tar.xz"
	mv "$archive.tmp" "$archive"
fi
echo "$sum  $archive" | shasum -a 256 -c - >/dev/null || { echo "updater.sh: $archive fails its SHA-256 pin" >&2; exit 1; }
tar -xf "$archive" -C "$work"
rm -rf "$out/Sparkle.framework" "$out/bin"
ditto "$work/Sparkle.framework" "$out/Sparkle.framework"
ditto "$work/bin" "$out/bin"

for arch in ${ARCHS:-arm64 x86_64}; do
	xcrun swiftc -emit-library -O -swift-version 5 -target "$arch-apple-macos12.0" \
		-module-name YPMUpdater -F "$out" -framework Sparkle \
		-Xlinker -install_name -Xlinker @rpath/libypmupdater.dylib -Xlinker -rpath -Xlinker @loader_path \
		-o "$work/$arch.dylib" "$src/Updater.swift"
done
lipo -create "$work/"*.dylib -output "$out/libypmupdater.dylib"
codesign --force --sign - "$out/libypmupdater.dylib" 2>/dev/null
echo "$out/libypmupdater.dylib"
