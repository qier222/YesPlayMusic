#!/bin/sh
# Run the UI-driven e2e tests on the local desktop.
#
#   integration_test/run-ui-e2e.sh [device]
#
# device: macos (default) or linux. On a headless Linux, prefix with xvfb-run:
#   xvfb-run -a -s "-screen 0 1600x1000x24" integration_test/run-ui-e2e.sh linux
#
# Only the UI e2e files are run: playback_test.dart and plugin_test.dart are
# the engine-level tests with real libmpv/QuickJS and stay separate.
set -e
cd "$(dirname "$0")/.."

device="${1:-macos}"

flutter test \
  integration_test/ui_smoke_test.dart \
  integration_test/shell_navigation_test.dart \
  integration_test/local_library_test.dart \
  integration_test/now_playing_test.dart \
  integration_test/search_states_test.dart \
  integration_test/menus_test.dart \
  -d "$device"
