#!/usr/bin/env python3
"""Download, verify and extract the libmpv archive used by media_kit on Windows.

The pinned media_kit_libs_windows_audio commit verifies this download with MD5
only, and extracts it with `cmake -E tar xzf`. The CMake bundled with Visual
Studio on the windows-11-arm runners cannot decompress the LZMA payload of the
aarch64 archive ("Lzma library error: Invalid options"), so this script also
extracts the archive with 7-Zip into the layout media_kit's CMake expects.
CMake then sees a populated libmpv directory and skips its broken extract step.
"""

import argparse
import hashlib
import os
import shutil
import subprocess
import urllib.request
from dataclasses import dataclass
from pathlib import Path

RELEASE = "https://github.com/media-kit/libmpv-win32-audio-cmake/releases/download/20251213"
EXPECTED_MEDIA_KIT_REF = "e9abf3b9114fdb565b13a4c194d776c70e416e7d"


@dataclass(frozen=True)
class Archive:
    name: str
    sha256: str
    md5: str

    @property
    def url(self) -> str:
        return f"{RELEASE}/{self.name}"


ARCHIVES = {
    "x64": Archive(
        "mpv-dev-x86_64-20251213-git-140ec21.7z",
        "a4d4e82a7bf218ef939e4090e0c19e11a0f660aae9d9297a2973c1582c2239a0",
        "bf77216724f0f290dd14d2b1bc9826df",
    ),
    "arm64": Archive(
        "mpv-dev-aarch64-20251213-git-140ec21.7z",
        "904062ce25811025af5c96b02fc90612eff9567659378caf30cc13a1953eb654",
        "fc3c09cd5bed08db58f888460da9059f",
    ),
}


def digest(path: Path, algorithm: str) -> str:
    h = hashlib.new(algorithm)
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def hashes_match(path: Path, archive: Archive) -> bool:
    return digest(path, "sha256") == archive.sha256 and digest(path, "md5") == archive.md5


def ensure_archive(arch: str, build_root: Path) -> Path:
    archive = ARCHIVES[arch]
    build_root.mkdir(parents=True, exist_ok=True)
    dest = build_root / archive.name
    if dest.exists() and hashes_match(dest, archive):
        print(f"verified existing {dest}")
        return dest

    tmp = build_root / f"{archive.name}.download"
    print(f"downloading {archive.url}")
    with urllib.request.urlopen(archive.url, timeout=60) as response, tmp.open("wb") as out:
        while chunk := response.read(1024 * 1024):
            out.write(chunk)
    if not hashes_match(tmp, archive):
        tmp.unlink(missing_ok=True)
        raise RuntimeError(f"integrity check failed for {archive.name}")
    os.replace(tmp, dest)
    print(f"verified {dest}")
    return dest


def prepare_libmpv(archive_path: Path, build_root: Path) -> Path:
    """Extract libmpv into build_root/libmpv in the layout media_kit expects."""
    src = build_root / "libmpv"
    dll = src / "libmpv-2.dll"
    include = src / "include"
    if dll.is_file() and include.is_dir() and any(include.iterdir()):
        print(f"using existing {src}")
        return src

    seven_zip = next((tool for tool in ("7zz", "7z", "7za") if shutil.which(tool)), None)
    if seven_zip is None:
        raise RuntimeError(
            "7-Zip is required to extract the libmpv archive; "
            "CMake's built-in extraction cannot decode it on Windows ARM64"
        )

    tmp = build_root / "libmpv.extract"
    shutil.rmtree(tmp, ignore_errors=True)
    tmp.mkdir(parents=True)
    try:
        subprocess.run(
            [seven_zip, "x", "-y", str(archive_path), f"-o{tmp}"],
            check=True,
            stdout=subprocess.DEVNULL,
        )
        extracted_dll = tmp / "libmpv-2.dll"
        extracted_include = tmp / "include" / "mpv"
        if not extracted_dll.is_file() or not extracted_include.is_dir():
            raise RuntimeError(f"{archive_path.name} does not contain the expected libmpv layout")

        shutil.rmtree(src, ignore_errors=True)
        src.mkdir(parents=True)
        extracted_include.replace(include)
        for artifact in tmp.iterdir():
            if artifact.is_file():
                artifact.replace(src / artifact.name)
    finally:
        shutil.rmtree(tmp, ignore_errors=True)

    if not dll.is_file() or not include.is_dir() or not any(include.iterdir()):
        raise RuntimeError(f"failed to prepare {src}")
    print(f"extracted {src}")
    return src


def check_expected_override(pubspec: Path) -> None:
    text = pubspec.read_text()
    if f"ref: {EXPECTED_MEDIA_KIT_REF}" not in text:
        raise RuntimeError(
            "media_kit_libs_windows_audio override changed; update or remove "
            "the matching libmpv SHA-256 pins in this script"
        )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("arch", choices=sorted(ARCHIVES))
    parser.add_argument(
        "--build-root",
        type=Path,
        help="CMake binary directory; defaults to build/windows/<arch>",
    )
    args = parser.parse_args()
    check_expected_override(Path(__file__).parents[1] / "pubspec.yaml")
    root = args.build_root or Path("build") / "windows" / args.arch
    archive_path = ensure_archive(args.arch, root)
    prepare_libmpv(archive_path, root)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
