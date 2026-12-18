#!/bin/sh
# Packages a release build of the Go version for one platform, locally.
#
#   scripts/package.sh macos|windows-x64|windows-arm64|linux-amd64|linux-arm64 [out-dir]
#
# macos         YesPlayMusic.app with Homebrew's libmpv and what it needs in
#               Contents/Frameworks, signed ad hoc (a placeholder for a real
#               Developer ID); run on a Mac with `brew install mpv`. The app is
#               for this Mac's architecture, as Homebrew's libraries are; the
#               Dynamic Island (scripts/island.sh) and the audio tap
#               (scripts/tap.sh) are for both.
# windows-*     a folder and a .zip with the exe and media_kit's libmpv-2.dll,
#               checked against the SHA-256 pins of
#               scripts/verify-media-kit-libmpv.py. MPV_7Z may name an archive
#               already downloaded. scripts/winres puts the Flutter version's
#               icon and the version information in the exe.
# linux-*       a .tar.gz with the binary, yesplaymusic.desktop and the icon;
#               libmpv.so.2 comes from the system (libmpv2 / mpv-libs).
#
# Nothing is uploaded or signed with a real certificate.
set -eu

target=${1:?usage: package.sh macos|windows-x64|windows-arm64|linux-amd64|linux-arm64 [out-dir]}
here=$(cd "$(dirname "$0")/.." && pwd)
repo=$(cd "$here/.." && pwd)
out=${2:-/tmp/ypm-dist}
version=$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' "$here/system.go")
work=$(mktemp -d /tmp/ypm-package.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir -p "$out"

build() { # GOOS GOARCH output [extra ldflags]
	(cd "$here" && CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath \
		-ldflags "-s -w -X main.release=1 ${4:-}" -o "$3" .)
}

# copy_dylib copies a Mach-O library and, through it, every non-system
# library it links, pointing their links at @loader_path.
# It runs in a subshell, so the recursion keeps each call's variables apart.
copy_dylib() ( # path frameworks-dir
	name=$(basename "$1")
	[ -e "$2/$name" ] && return 0
	cp -L "$1" "$2/$name"
	chmod u+w "$2/$name"
	install_name_tool -id "@loader_path/$name" "$2/$name" 2>/dev/null
	real=$(dirname "$(realpath "$1")")
	for dep in $(otool -L "$1" | tail -n +2 | awk '{print $1}'); do
		case $dep in
		/usr/lib/* | /System/*) continue ;;
		@rpath/*) src=$(resolve_rpath "${dep#@rpath/}") ;;
		@loader_path/*) src="$real/${dep#@loader_path/}" ;;
		*) src=$dep ;;
		esac
		[ "$(basename "$src")" = "$name" ] && continue
		install_name_tool -change "$dep" "@loader_path/$(basename "$src")" "$2/$name" 2>/dev/null
		copy_dylib "$src" "$2"
	done
)

resolve_rpath() {
	for d in "$(brew --prefix)/lib" /usr/local/lib; do
		[ -e "$d/$1" ] && { echo "$d/$1"; return; }
	done
	echo "package.sh: cannot find @rpath/$1" >&2
	exit 1
}

case $target in
macos)
	app="$out/YesPlayMusic.app"
	rm -rf "$app"
	mkdir -p "$app/Contents/MacOS" "$app/Contents/Frameworks" "$app/Contents/Resources"
	build darwin "$(go env GOARCH)" "$app/Contents/MacOS/YesPlayMusic"
	copy_dylib "$(brew --prefix)/lib/libmpv.2.dylib" "$app/Contents/Frameworks"
	"$here/scripts/island.sh" "$app/Contents/Frameworks/libypmisland.dylib" >/dev/null
	"$here/scripts/tap.sh" "$app/Contents/Frameworks/libypmtap.dylib" >/dev/null
	icons="$work/AppIcon.iconset"
	mkdir -p "$icons"
	src="$repo/macos/Runner/Assets.xcassets/AppIcon.appiconset"
	for s in 16 32 128 256 512; do
		cp "$src/app_icon_$s.png" "$icons/icon_${s}x${s}.png"
		d=$((s * 2))
		cp "$src/app_icon_$d.png" "$icons/icon_${s}x${s}@2x.png" 2>/dev/null || true
	done
	iconutil -c icns "$icons" -o "$app/Contents/Resources/AppIcon.icns"
	cat >"$app/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>YesPlayMusic</string>
	<key>CFBundleDisplayName</key><string>YesPlayMusic</string>
	<key>CFBundleIdentifier</key><string>com.0xtangerine.yesplaymusic</string>
	<key>CFBundleExecutable</key><string>YesPlayMusic</string>
	<key>CFBundleIconFile</key><string>AppIcon</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>$version</string>
	<key>CFBundleVersion</key><string>$version</string>
	<key>LSMinimumSystemVersion</key><string>12.0</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSPrincipalClass</key><string>NSApplication</string>
</dict>
</plist>
EOF
	# Ad hoc: a placeholder for the Developer ID signature and notarization.
	codesign --force --sign - "$app/Contents/Frameworks/"*.dylib
	codesign --force --sign - "$app"
	(cd "$out" && rm -f "YesPlayMusic-$version-macos.zip" && ditto -c -k --keepParent YesPlayMusic.app "YesPlayMusic-$version-macos.zip")
	echo "$app"
	;;
windows-x64 | windows-arm64)
	arch=${target#windows-}
	case $arch in
	x64) goarch=amd64 name=mpv-dev-x86_64-20251213-git-140ec21.7z sum=a4d4e82a7bf218ef939e4090e0c19e11a0f660aae9d9297a2973c1582c2239a0 ;;
	arm64) goarch=arm64 name=mpv-dev-aarch64-20251213-git-140ec21.7z sum=904062ce25811025af5c96b02fc90612eff9567659378caf30cc13a1953eb654 ;;
	esac
	archive=${MPV_7Z:-$work/$name}
	[ -e "$archive" ] || curl -fsSL -o "$archive" "https://github.com/media-kit/libmpv-win32-audio-cmake/releases/download/20251213/$name"
	echo "$sum  $archive" | shasum -a 256 -c - >/dev/null || { echo "package.sh: $archive fails its SHA-256 pin" >&2; exit 1; }
	dir="$out/YesPlayMusic-$version-windows-$arch"
	rm -rf "$dir"
	mkdir -p "$dir" "$work/mpv"
	bsdtar -xf "$archive" -C "$work/mpv" libmpv-2.dll
	cp "$work/mpv/libmpv-2.dll" "$dir/"
	# The linker takes resources only from the package's own directory.
	syso="$here/rsrc_windows_$goarch.syso"
	trap 'rm -rf "$work" "$syso"' EXIT
	(cd "$here" && go run ./scripts/winres -ico "$repo/windows/runner/resources/app_icon.ico" \
		-version "$version" -arch "$goarch" -o "$syso")
	build windows "$goarch" "$dir/YesPlayMusic.exe" "-H=windowsgui"
	rm -f "$syso"
	(cd "$out" && rm -f "$(basename "$dir").zip" && bsdtar -a -cf "$(basename "$dir").zip" "$(basename "$dir")")
	echo "$dir"
	;;
linux-amd64 | linux-arm64)
	arch=${target#linux-}
	dir="$work/yesplaymusic-$version-linux-$arch"
	mkdir -p "$dir/share/applications" "$dir/share/icons/hicolor/512x512/apps"
	build linux "$arch" "$dir/yesplaymusic"
	cp "$repo/linux/packaging/yesplaymusic.desktop" "$dir/share/applications/yesplaymusic.desktop"
	cp "$repo/linux/packaging/yesplaymusic.png" "$dir/share/icons/hicolor/512x512/apps/yesplaymusic.png"
	cat >"$dir/README" <<EOF
YesPlayMusic $version (Go) for Linux $arch.
Needs libmpv.so.2 (Debian/Ubuntu: libmpv2; Fedora: mpv-libs).
Install for this user:
  install -Dm755 yesplaymusic ~/.local/bin/yesplaymusic
  cp -r share/. ~/.local/share/
  sed -i "s|^Exec=yesplaymusic|Exec=\$HOME/.local/bin/yesplaymusic|" ~/.local/share/applications/yesplaymusic.desktop
(GNOME skips an entry whose program isn't on the session's PATH, and
~/.local/bin is only there when it existed at login.)
EOF
	COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -C "$work" -czf "$out/yesplaymusic-$version-linux-$arch.tar.gz" "$(basename "$dir")"
	echo "$out/yesplaymusic-$version-linux-$arch.tar.gz"
	;;
*)
	echo "package.sh: unknown target $target" >&2
	exit 2
	;;
esac
