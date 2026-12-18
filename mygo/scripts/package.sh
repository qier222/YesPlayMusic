#!/bin/sh
# Packages a release build of the Go version for one platform, with the file
# names of the 3.1 releases, so that links, Homebrew and winget stay as they
# are.
#
#   scripts/package.sh <target> [out-dir]
#
# macos-arm64, macos-x64 (macos: this Mac's)
#               YesPlayMusic-<v>-macos[-x64].zip and .dmg, from out-dir/macos-<arch>/YesPlayMusic.app,
#               with media_kit's libmpv frameworks (the 3.1 app's, macOS 11+),
#               the Dynamic Island and the audio tap. Runs on a Mac with the
#               Xcode command line tools; both architectures build on either.
# windows-x64, windows-arm64
#               YesPlayMusic-<v>-windows-<arch>/ and -portable.zip, with the exe,
#               media_kit's libmpv-2.dll (SHA-256 pins, the 3.1 release's) and,
#               with the updater's key, WinSparkle.dll. scripts/winres puts the
#               icon and the version in the exe. ISCC (Inno Setup's compiler,
#               on Windows) set makes -setup.exe from packaging/windows/installer.iss.
# linux-x64, linux-arm64 (linux-amd64 too)
#               YesPlayMusic-<v>-linux-<arch>.tar.gz with the binary, the
#               .desktop entry and the icon; libmpv.so.2 and GTK 4 come from
#               the system.
#
# The environment may set:
#   SPARKLE_PUBLIC_KEY       the EdDSA key of Sparkle (macOS): the app updates itself
#   WINDOWS_DSA_PUBLIC_KEY   the PEM of WinSparkle's DSA key (Windows): the same
#   MACOS_SIGNING_IDENTITY   a Developer ID to sign with, hardened; else ad hoc
#   APPLE_API_KEY_PATH, APPLE_API_KEY_ID, APPLE_API_ISSUER_ID
#                            notarize and staple the app and the dmg (with the identity)
#   MPV_XCFRAMEWORKS, MPV_7Z, SPARKLE_TAR, WINSPARKLE_ZIP
#                            archives already downloaded, checked against the same pins
#   BUILD_NUMBER             CFBundleVersion and the exe's +build; major*10000+minor*100+patch
#   EXTRA_LDFLAGS            more for the linker, as -X main.updateFeed=<a test appcast>
#
# Nothing is uploaded.
set -eu

target=${1:?usage: package.sh macos|macos-arm64|macos-x64|windows-x64|windows-arm64|linux-x64|linux-arm64 [out-dir]}
here=$(cd "$(dirname "$0")/.." && pwd)
out=${2:-/tmp/ypm-dist}
version=$(sed -n 's/^const appVersion = "\(.*\)"$/\1/p' "$here/system.go")
# Sparkle and WinSparkle compare these: 3.1.1 was 30101.
build_number=${BUILD_NUMBER:-$(echo "$version" | awk -F. '{print $1 * 10000 + $2 * 100 + $3}')}
work=$(mktemp -d /tmp/ypm-package.XXXXXX)
trap 'rm -rf "$work"' EXIT
mkdir -p "$out"
out=$(cd "$out" && pwd)

build() { # GOOS GOARCH output [extra ldflags]
	(cd "$here" && CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath \
		-ldflags "-s -w -X main.release=1 ${4:-} ${EXTRA_LDFLAGS:-}" -o "$3" .)
}

# fetch downloads url to the file named by the variable given, unless it names
# one already, and checks it against sum.
fetch() { # variable url sum
	eval "file=\${$1:-}"
	if [ -z "$file" ]; then
		file="$work/$(basename "$2")"
		curl -fsSL -o "$file" "$2"
	fi
	echo "$3  $file" | shasum -a 256 -c - >/dev/null || { echo "package.sh: $file fails its SHA-256 pin" >&2; exit 1; }
	echo "$file"
}

case $target in
macos) case $(uname -m) in arm64) target=macos-arm64 ;; *) target=macos-x64 ;; esac ;;
linux-amd64) target=linux-x64 ;;
esac

case $target in
macos-arm64 | macos-x64)
	arch=${target#macos-}
	case $arch in
	arm64) goarch=arm64 march=arm64 suffix= ;;
	x64) goarch=amd64 march=x86_64 suffix=-x64 ;;
	esac
	min_os=13.0 # Go's own: its linker writes minos 13.0
	dir="$out/macos-$arch"
	app="$dir/YesPlayMusic.app"
	rm -rf "$dir"
	mkdir -p "$app/Contents/MacOS" "$app/Contents/Frameworks" "$app/Contents/Resources"
	ldflags=
	[ -n "${SPARKLE_PUBLIC_KEY:-}" ] && ldflags="-X main.updates=sparkle"
	build darwin "$goarch" "$app/Contents/MacOS/YesPlayMusic" "$ldflags"

	# libmpv: the frameworks the 3.1 app had, from media_kit_libs_macos_audio.
	mpv=$(fetch MPV_XCFRAMEWORKS https://github.com/media-kit/libmpv-darwin-build/releases/download/v0.6.0/libmpv-xcframeworks_v0.6.0_macos-universal-audio-default.tar.gz \
		916220b7b4fe9209de41264382966ac90a2de2ac11956a4b6041cf66a8110732)
	mkdir -p "$work/mpv"
	tar -xzf "$mpv" -C "$work/mpv" --strip-components 1
	for x in "$work/mpv/"*.xcframework; do
		name=$(basename "$x" .xcframework)
		fw="$app/Contents/Frameworks/$name.framework"
		ditto --arch "$march" "$x/macos-arm64_x86_64/$name.framework" "$fw"
		rm -rf "$fw/Versions/A/Headers" "$fw/Headers" "$fw/Versions/A/Modules" "$fw/Modules"
	done
	# The Go binary has no rpath: Mpv finds the others beside it by its own.
	install_name_tool -add_rpath @loader_path/../../.. "$app/Contents/Frameworks/Mpv.framework/Versions/A/Mpv" 2>/dev/null

	ARCHS=$march "$here/scripts/island.sh" "$app/Contents/Frameworks/libypmisland.dylib" >/dev/null
	ARCHS=$march "$here/scripts/tap.sh" "$app/Contents/Frameworks/libypmtap.dylib" >/dev/null
	sparkle_key=
	if [ -n "${SPARKLE_PUBLIC_KEY:-}" ]; then
		ARCHS=$march "$here/scripts/updater.sh" "$work/updater" >/dev/null
		ditto --arch "$march" "$work/updater/Sparkle.framework" "$app/Contents/Frameworks/Sparkle.framework"
		cp "$work/updater/libypmupdater.dylib" "$app/Contents/Frameworks/"
		sparkle_key="<key>SUPublicEDKey</key><string>$SPARKLE_PUBLIC_KEY</string>"
		mkdir -p "$out/sparkle-bin" && cp "$work/updater/bin/sign_update" "$out/sparkle-bin/"
	fi

	icons="$work/AppIcon.iconset"
	mkdir -p "$icons"
	src="$here/packaging/macos"
	for s in 16 32 128 256 512; do
		cp "$src/app_icon_$s.png" "$icons/icon_${s}x${s}.png"
		d=$((s * 2))
		cp "$src/app_icon_$d.png" "$icons/icon_${s}x${s}@2x.png" 2>/dev/null || true
	done
	iconutil -c icns "$icons" -o "$app/Contents/Resources/AppIcon.icns"
	# The bundle identifier and the build number are the Flutter app's, so
	# that Sparkle takes one for the other's update.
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
	<key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>$version</string>
	<key>CFBundleVersion</key><string>$build_number</string>
	<key>LSMinimumSystemVersion</key><string>$min_os</string>
	<key>NSHumanReadableCopyright</key><string>Copyright © 2026 0xTangerine</string>
	<key>NSHighResolutionCapable</key><true/>
	<key>NSPrincipalClass</key><string>NSApplication</string>
	$sparkle_key
</dict>
</plist>
EOF
	plutil -lint "$app/Contents/Info.plist" >/dev/null

	# Every binary must run on the oldest macOS the app says it runs on.
	find "$app" -type f -perm -u+x -o -type f -name '*.dylib' | while read -r f; do
		file "$f" | grep -q Mach-O || continue
		for m in $(otool -l "$f" | awk '/LC_BUILD_VERSION/{b=1} b&&/minos/{print $2; b=0} /LC_VERSION_MIN_MACOSX/{v=1} v&&/version/{print $2; v=0}'); do
			if [ "$(printf '%s\n%s\n' "$m" "$min_os" | sort -t. -k1,1n -k2,2n | tail -1)" != "$min_os" ]; then
				echo "package.sh: $f needs macOS $m, the app says $min_os" >&2
				exit 1
			fi
		done
	done

	"$here/scripts/macos-sign.sh" "$app" "${MACOS_SIGNING_IDENTITY:--}"
	notarize() {
		[ -n "${APPLE_API_KEY_PATH:-}" ] || return 0
		xcrun notarytool submit "$1" --key "$APPLE_API_KEY_PATH" --key-id "$APPLE_API_KEY_ID" \
			--issuer "$APPLE_API_ISSUER_ID" --wait
	}
	if [ -n "${APPLE_API_KEY_PATH:-}" ]; then
		ditto -c -k --keepParent "$app" "$work/notarize.zip"
		notarize "$work/notarize.zip"
		xcrun stapler staple "$app"
	fi

	base="YesPlayMusic-$version-macos$suffix"
	rm -f "$out/$base.zip" "$out/$base.dmg"
	# The archive Sparkle installs.
	ditto -c -k --sequesterRsrc --keepParent "$app" "$out/$base.zip"
	# The disk image people download, with a link to Applications.
	mkdir -p "$work/dmg"
	ditto "$app" "$work/dmg/YesPlayMusic.app"
	ln -s /Applications "$work/dmg/Applications"
	hdiutil create -quiet -volname YesPlayMusic -srcfolder "$work/dmg" -ov -format UDZO "$out/$base.dmg"
	if [ -n "${MACOS_SIGNING_IDENTITY:-}" ]; then
		codesign --force --timestamp --sign "$MACOS_SIGNING_IDENTITY" "$out/$base.dmg"
		if [ -n "${APPLE_API_KEY_PATH:-}" ]; then
			notarize "$out/$base.dmg"
			xcrun stapler staple "$out/$base.dmg"
		fi
	fi
	echo "$out/$base.zip"
	echo "$out/$base.dmg"
	;;
windows-x64 | windows-arm64)
	arch=${target#windows-}
	case $arch in
	x64) goarch=amd64 name=mpv-dev-x86_64-20251213-git-140ec21.7z sum=a4d4e82a7bf218ef939e4090e0c19e11a0f660aae9d9297a2973c1582c2239a0 sparkle=x64/Release ;;
	arm64) goarch=arm64 name=mpv-dev-aarch64-20251213-git-140ec21.7z sum=904062ce25811025af5c96b02fc90612eff9567659378caf30cc13a1953eb654 sparkle=ARM64/Release ;;
	esac
	archive=$(fetch MPV_7Z "https://github.com/media-kit/libmpv-win32-audio-cmake/releases/download/20251213/$name" "$sum")
	base="YesPlayMusic-$version-windows-$arch"
	dir="$out/$base"
	rm -rf "$dir"
	mkdir -p "$dir" "$work/mpv"
	bsdtar -xf "$archive" -C "$work/mpv" libmpv-2.dll
	cp "$work/mpv/libmpv-2.dll" "$dir/"
	ldflags=
	if [ -n "${WINDOWS_DSA_PUBLIC_KEY:-}" ]; then
		# WinSparkle 0.8.1, as the Flutter app's auto_updater had.
		zip=$(fetch WINSPARKLE_ZIP https://github.com/vslavik/winsparkle/releases/download/v0.8.1/WinSparkle-0.8.1.zip \
			491612b0e817373ffcde03ad0d923f1e1885a231316e9e9c257e57b4e9dab4c5)
		bsdtar -xf "$zip" -C "$work" "WinSparkle-0.8.1/$sparkle/WinSparkle.dll"
		cp "$work/WinSparkle-0.8.1/$sparkle/WinSparkle.dll" "$dir/"
		ldflags="-X main.updates=sparkle -X main.winSparkleDSA=$(printf '%s\n' "$WINDOWS_DSA_PUBLIC_KEY" | base64 | tr -d '\n')"
	fi
	# The linker takes resources only from the package's own directory.
	syso="$here/rsrc_windows_$goarch.syso"
	trap 'rm -rf "$work" "$syso"' EXIT
	(cd "$here" && go run ./scripts/winres -ico "$here/packaging/windows/app_icon.ico" \
		-version "$version+$build_number" -arch "$goarch" -o "$syso")
	build windows "$goarch" "$dir/YesPlayMusic.exe" "-H=windowsgui $ldflags"
	rm -f "$syso"
	(cd "$dir" && rm -f "$out/$base-portable.zip" && bsdtar -a -cf "$out/$base-portable.zip" *)
	echo "$out/$base-portable.zip"
	if [ -n "${ISCC:-}" ]; then
		"$ISCC" "/DAppVersion=$version" "/DAppArch=$arch" "/DSourceDir=$(cygpath -w "$dir" 2>/dev/null || echo "$dir")" \
			"/DOutputDir=$(cygpath -w "$out" 2>/dev/null || echo "$out")" "/DOutputBaseFilename=$base-setup" \
			"$(cygpath -w "$here/packaging/windows/installer.iss" 2>/dev/null || echo "$here/packaging/windows/installer.iss")" >&2
		echo "$out/$base-setup.exe"
	fi
	;;
linux-x64 | linux-arm64)
	arch=${target#linux-}
	case $arch in
	x64) goarch=amd64 ;;
	arm64) goarch=arm64 ;;
	esac
	base="YesPlayMusic-$version-linux-$arch"
	dir="$work/$base"
	mkdir -p "$dir"
	build linux "$goarch" "$dir/yesplaymusic"
	cp "$here/packaging/linux/yesplaymusic.desktop" "$here/packaging/linux/yesplaymusic.png" "$dir/"
	cat >"$dir/README" <<EOF
YesPlayMusic $version for Linux $arch.
Needs libmpv.so.2 (Debian/Ubuntu: libmpv2; Fedora: mpv-libs) and GTK 4.14 or
later; web sign-in needs WebKitGTK 6.0 (Debian/Ubuntu: libwebkitgtk-6.0-4).
Install for this user:
  install -Dm755 yesplaymusic ~/.local/bin/yesplaymusic
  install -Dm644 yesplaymusic.desktop ~/.local/share/applications/yesplaymusic.desktop
  install -Dm644 yesplaymusic.png ~/.local/share/icons/hicolor/512x512/apps/yesplaymusic.png
  sed -i "s|^Exec=yesplaymusic|Exec=\$HOME/.local/bin/yesplaymusic|" ~/.local/share/applications/yesplaymusic.desktop
(GNOME skips an entry whose program isn't on the session's PATH, and
~/.local/bin is only there when it existed at login.)
EOF
	COPYFILE_DISABLE=1 tar --no-xattrs --no-mac-metadata -C "$work" -czf "$out/$base.tar.gz" "$base" 2>/dev/null ||
		tar -C "$work" -czf "$out/$base.tar.gz" "$base"
	echo "$out/$base.tar.gz"
	;;
*)
	echo "package.sh: unknown target $target" >&2
	exit 2
	;;
esac
