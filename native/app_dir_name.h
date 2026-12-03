// App data directory name ("YesPlayMusic" in release, "YesPlayMusic-dev" in
// debug/profile builds), shared by the native runners. Debug and profile
// builds compile with YPM_DEV defined — on macOS through SWIFT_ACTIVE_
// COMPILATION_CONDITIONS in the Xcode project (used only by Swift, which does
// not include this header), on Linux and Windows through the `$<CONFIG:...>`
// definitions in the runner CMakeLists. The Dart side mirrors this in
// AppState._appDirName (lib/state.dart): a dev binary never reads or writes
// the installed release's prefs, caches or window state.
#ifndef YPM_APP_DIR_NAME_H
#define YPM_APP_DIR_NAME_H

#ifdef YPM_DEV
#define YPM_APP_DIR_NAME "YesPlayMusic-dev"
#define YPM_APP_DIR_NAME_W L"YesPlayMusic-dev"
#else
#define YPM_APP_DIR_NAME "YesPlayMusic"
#define YPM_APP_DIR_NAME_W L"YesPlayMusic"
#endif

#endif  // YPM_APP_DIR_NAME_H
