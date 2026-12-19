#!/bin/sh
# Hosted Macs already have pkg-config. Don't upgrade the host's toolchain:
# on Intel this can rebuild Python, OpenSSL and CMake from source on every PR.
set -eu
command -v pkg-config >/dev/null
bin="${RUNNER_TEMP:?}/mpv-tools"
python3 -m venv "$bin"
"$bin/bin/python" -m pip install --disable-pip-version-check --only-binary=:all: --require-hashes -r /dev/stdin <<'WHEELS'
meson==1.12.1 --hash=sha256:930bc7542cbd9f57009e182fd014eba48cf1a0180a7b9006d2d32d8f168d8b02
ninja==1.13.2 --hash=sha256:fd82e26c0706ad4ab88e5fdd26f3fab0a987a90f810160f6c322e752c6af298b
WHEELS
echo "$bin/bin" >> "${GITHUB_PATH:?}"
