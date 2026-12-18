#!/bin/sh
# Signs YesPlayMusic.app from the inside out: Sparkle's parts as its
# documentation says, the other frameworks and libraries, then the app with
# packaging/macos/YesPlayMusic.entitlements.
#
#   scripts/macos-sign.sh <YesPlayMusic.app> [identity]
#
# An identity, as "Developer ID Application: Name (TEAMID)", signs with the
# hardened runtime and a secure timestamp, as notarization needs; "-", the
# default, signs ad hoc (HARDENED=1 adds the hardened runtime, to try it).
set -eu

app=${1:?usage: macos-sign.sh <YesPlayMusic.app> [identity]}
identity=${2:--}
entitlements="$(cd "$(dirname "$0")/.." && pwd)/packaging/macos/YesPlayMusic.entitlements"

sign() {
	if [ "$identity" = - ]; then
		if [ -n "${HARDENED:-}" ]; then
			codesign --force --options runtime --sign - "$@"
		else
			codesign --force --sign - "$@"
		fi
	else
		codesign --force --timestamp --options runtime --sign "$identity" "$@"
	fi
}

frameworks="$app/Contents/Frameworks"
sparkle="$frameworks/Sparkle.framework"
if [ -d "$sparkle" ]; then
	# https://sparkle-project.org/documentation/sandboxing/#code-signing
	sign "$sparkle/Versions/B/XPCServices/Installer.xpc"
	sign --preserve-metadata=entitlements "$sparkle/Versions/B/XPCServices/Downloader.xpc"
	sign "$sparkle/Versions/B/Autoupdate"
	sign "$sparkle/Versions/B/Updater.app"
	sign "$sparkle"
fi
for f in "$frameworks"/*.framework "$frameworks"/*.dylib; do
	[ -e "$f" ] || continue
	[ "$f" = "$sparkle" ] && continue
	sign "$f"
done
sign --entitlements "$entitlements" "$app"
codesign --verify --deep --strict "$app"
