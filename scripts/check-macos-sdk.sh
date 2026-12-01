#!/usr/bin/env bash
# Fail unless the app's main executable was linked against macOS SDK 26+
# with deployment target 12.0. Usage: scripts/check-macos-sdk.sh <YesPlayMusic.app>
set -euo pipefail

exe="${1:-}/Contents/MacOS/YesPlayMusic"
if [ ! -f "$exe" ]; then
  echo "Executable not found: $exe" >&2
  exit 1
fi

build_version=$(vtool -show-build-version "$exe")
echo "$build_version"

sdk=$(echo "$build_version" | sed -n 's/^ *sdk \([0-9][0-9.]*\).*/\1/p' | head -1)
minos=$(echo "$build_version" | sed -n 's/^ *minos \([0-9][0-9.]*\).*/\1/p' | head -1)
if [ -z "$sdk" ]; then
  echo "No sdk version found in build version output" >&2
  exit 1
fi

sdk_major=${sdk%%.*}
if [ "$sdk_major" -lt 27 ]; then
  echo "Linked macOS SDK $sdk is older than 27" >&2
  exit 1
fi

if [ "$minos" != "12.0" ]; then
  echo "Expected deployment target minos 12.0, got ${minos:-<missing>}" >&2
  exit 1
fi

echo "OK: linked macOS SDK $sdk, deployment target $minos"
