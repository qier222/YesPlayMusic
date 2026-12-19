#!/bin/sh
# Build the audio engine for one app bundle. Build tools run on the host;
# every target object uses the same architecture, macOS SDK and 13.0 floor.
set -eu
arch=${1:?arm64 or x86_64}; work=${2:?empty working directory}; app=${3:?app bundle}; sources=${4:?source tar output}
case "$arch" in arm64) cpu=aarch64 ;; x86_64) cpu=x86_64 ;; *) exit 2 ;; esac
[ "$(uname -s)" = Darwin ] || { echo 'Xcode and the macOS SDK are required' >&2; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$work"
cd "$work"
work=$(pwd)
prefix=$work/prefix
notices="$app/Contents/Resources/libmpv"
mkdir -p "$prefix" "$notices" "$work/source-bundle/archives"
cp "$here/build.sh" "$here/sources.lock" "$here/README.md" "$here/coreaudio-without-cocoa.patch" "$work/source-bundle/"
# MPV_SOURCES can point to the archives/ directory from a matching source
# bundle. Nothing in the cache, including an offline build, bypasses the pins.
while read -r name digest url; do
    file="$work/source-bundle/archives/$name.tar"
    if [ -n "${MPV_SOURCES:-}" ]; then
        cp "$MPV_SOURCES/$name.tar" "$file"
    else
        curl --proto '=https' --proto-redir '=https' -fLsS --retry 3 -o "$file" "$url"
    fi
    actual=$(shasum -a 256 "$file" | cut -d' ' -f1)
    [ "$actual" = "$digest" ] || { echo "Bad SHA-256 for $name" >&2; exit 1; }
    mkdir "$name"
    tar -xf "$file" -C "$name" --strip-components 1
done < "$here/sources.lock"
# In mpv 0.42.0 these CoreAudio helpers are incorrectly gated on Cocoa,
# which would bring in the GUI clipboard and Swift. Only adjust the file list.
(cd mpv && patch -p1 < "$here/coreaudio-without-cocoa.patch")
# These are libplacebo's own pinned submodules; no Meson dependency downloads.
# Vulkan is disabled, but libplacebo's API stubs still include its headers.
for name in fast_float jinja markupsafe Vulkan-Headers; do
    cp -R "$name/." "libplacebo/3rdparty/$name/"
done
tar -cf "$sources" -C "$work" source-bundle

sdk=$(xcrun --sdk macosx --show-sdk-path)
export MACOSX_DEPLOYMENT_TARGET=13.0
export PKG_CONFIG_PATH=
export PKG_CONFIG_LIBDIR="$prefix/lib/pkgconfig:$prefix/share/pkgconfig"
flags="-arch $arch -isysroot $sdk -mmacosx-version-min=$MACOSX_DEPLOYMENT_TARGET"
# Private target dependencies are static. Apple provides iconv as a dynamic SDK
# stub; make it visible to Meson's link probe and to the final dylib link.
cat > target.ini <<CROSS
[binaries]
c = '$(xcrun -f clang)'
cpp = '$(xcrun -f clang++)'
objc = '$(xcrun -f clang)'
objcpp = '$(xcrun -f clang++)'
ar = '$(xcrun -f ar)'
strip = '$(xcrun -f strip)'
pkg-config = '$(command -v pkg-config)'
[host_machine]
system = 'darwin'
cpu_family = '$cpu'
cpu = '$cpu'
endian = 'little'
[properties]
needs_exe_wrapper = true
pkg_config_libdir = ['$prefix/lib/pkgconfig', '$prefix/share/pkgconfig']
[built-in options]
c_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0' ]
cpp_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0' ]
objc_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0' ]
c_link_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0', '-lc++', '-liconv' ]
cpp_link_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0', '-liconv' ]
objc_link_args = [ '-arch', '$arch', '-isysroot', '$sdk', '-mmacosx-version-min=13.0', '-lc++', '-liconv' ]
CROSS
build_meson() {
    src=$1; shift
    kind=static; [ "$src" != mpv ] || kind=shared
    meson setup "build-$src" "$src" --prefix="$prefix" --libdir=lib --buildtype=release \
        --cross-file "$work/target.ini" --wrap-mode=nodownload --default-library="$kind" \
        -Dauto_features=disabled -Dprefer_static=true "$@"
    meson compile -C "build-$src"
    meson install -C "build-$src" --no-rebuild
}
build_meson freetype -Dharfbuzz=disabled -Dzlib=internal
build_meson fribidi -Ddocs=false -Dbin=false -Dtests=false
build_meson harfbuzz -Dfreetype=enabled -Dtests=disabled -Dutilities=disabled
build_meson libass -Dcoretext=enabled
build_meson libplacebo -Ddemos=false

# Keep the previous audio build's decoder repertoire, equalizer, networking
# and lossless formats. Use Apple's TLS implementation and trust store. Don't
# pick up optional libraries from the packaging worker's Homebrew prefix.
(
    cd ffmpeg
    ./configure --prefix="$prefix" --enable-static --disable-shared --enable-pic \
        --disable-doc --disable-debug --disable-programs --disable-autodetect \
        --disable-everything --enable-network --enable-pthreads --enable-securetransport \
        '--enable-protocol=async,cache,crypto,data,ffrtmphttp,file,ftp,hls,http,httpproxy,https,pipe,rtmp,rtmps,rtmpt,rtmpts,rtp,subfile,tcp,tls,udp' \
        '--enable-parser=aac*,ac3,cook,dca,flac,gsm,mpegaudio,tak,vorbis,opus' \
        '--enable-demuxer=aac,ac3,aiff,ape,asf,au,avi,flac,flv,matroska,mov,m4v,mp3,mpc*,ogg,pcm*,rm,shorten,tak,tta,wav,wv,xwma,dsf,dts,truehd,hls,mpegts' \
        --enable-audiotoolbox --enable-zlib --disable-x86asm \
        '--enable-decoder=aac*,ac3,alac,als,ape,atrac*,eac3,flac,gsm*,mp1*,mp2*,mp3*,mpc*,opus,ra*,ralf,shorten,tak,tta,vorbis,wavpack,wma*,pcm*,dsd*,dca' \
        '--enable-filter=abuffer,abuffersink,aresample,aformat,asplit,pan,amerge,asetnsamples,astats,highpass,lowpass,equalizer,volume,atempo,anull,overlay' \
        --enable-cross-compile --target-os=darwin --arch="$cpu" \
        --cc="$(xcrun -f clang)" --cxx="$(xcrun -f clang++)" --objcc="$(xcrun -f clang)" \
        --extra-cflags="$flags" --extra-cxxflags="$flags" --extra-objcflags="$flags" --extra-ldflags="$flags"
    # configure can silently disable features (e.g. a missing TLS provider).
    grep -qx '#define CONFIG_HTTPS_PROTOCOL 1' config_components.h
    grep -qx '#define CONFIG_EQUALIZER_FILTER 1' config_components.h
    grep -qx '#define CONFIG_PCM_S16LE_DECODER 1' config_components.h
    make -j"$(sysctl -n hw.logicalcpu)" && make install
)
build_meson mpv -Db_lundef=true -Dlibmpv=true -Dcplayer=false \
    -Dgpl=false -Dbuild-date=false -Dlua=disabled -Dgl=disabled -Dcocoa=disabled -Dcoreaudio=enabled -Diconv=enabled

lib="$app/Contents/Frameworks/libmpv.2.dylib"
cp -L "$prefix/lib/libmpv.2.dylib" "$lib"
install_name_tool -id '@rpath/libmpv.2.dylib' "$lib"
lipo "$lib" -verify_arch "$arch"
# No build directory, Homebrew, or undeclared third-party libraries at runtime.
otool -L "$lib" | tail -n +2 | awk '
  $1 != "@rpath/libmpv.2.dylib" && $1 !~ /^\/usr\/lib\// && $1 !~ /^\/System\/Library\// {
    print "Unexpected libmpv dependency: " $1 > "/dev/stderr"; bad=1
  } END { exit bad }'

cp "$here/README.md" "$here/sources.lock" "$here/coreaudio-without-cocoa.patch" "$notices/"
for f in mpv/Copyright mpv/LICENSE.LGPL ffmpeg/LICENSE.md ffmpeg/COPYING.LGPLv2.1 \
    libass/COPYING libplacebo/LICENSE freetype/LICENSE.TXT freetype/docs/FTL.TXT \
    fribidi/COPYING harfbuzz/COPYING fast_float/LICENSE-MIT jinja/LICENSE.txt \
    markupsafe/LICENSE.txt Vulkan-Headers/LICENSE.md Vulkan-Headers/LICENSES/Apache-2.0.txt \
    Vulkan-Headers/LICENSES/MIT.txt; do
    cp "$f" "$notices/$(echo "$f" | tr / -)"
done
