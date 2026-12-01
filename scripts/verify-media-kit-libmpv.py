#!/usr/bin/env python3
"""Download and verify the libmpv archive used by media_kit on Windows.

The pinned media_kit_libs_windows_audio commit verifies this download with MD5
only. CI places a SHA-256-verified archive where CMake expects it, so the
plugin reuses this file instead of downloading an unverified copy itself.
"""

import argparse
import hashlib
import os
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
    ensure_archive(args.arch, root)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
