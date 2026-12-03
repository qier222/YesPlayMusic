cmake_minimum_required(VERSION 3.13)
project(runner LANGUAGES CXX)

# Define the application target. To change its name, change BINARY_NAME in the
# top-level CMakeLists.txt, not the value here, or `flutter run` will no longer
# work.
#
# Any new source files that you add to the application should be added here.
add_executable(${BINARY_NAME}
  "main.cc"
  "my_application.cc"
  "mpris_media_session.cc"
  "status_notifier.cc"
  "web_sign_in.cc"
  "${FLUTTER_MANAGED_DIR}/generated_plugin_registrant.cc"
)

# Apply the standard set of build settings. This can be removed for applications
# that need different build settings.
apply_standard_settings(${BINARY_NAME})

# Debug/profile builds keep their data out of the release folder
# (native/app_dir_name.h; AppState._appDirName on the Dart side).
target_compile_definitions(${BINARY_NAME} PRIVATE "$<$<OR:$<CONFIG:Debug>,$<CONFIG:Profile>>:YPM_DEV>")

# Add preprocessor definitions for the application ID.
add_definitions(-DAPPLICATION_ID="${APPLICATION_ID}")

# Add dependency libraries. Add any application-specific dependencies here.
target_link_libraries(${BINARY_NAME} PRIVATE flutter)
target_link_libraries(${BINARY_NAME} PRIVATE PkgConfig::GTK)

target_include_directories(${BINARY_NAME} PRIVATE "${CMAKE_SOURCE_DIR}")
# native/window_placement.h, shared with the other runners.
target_include_directories(${BINARY_NAME} PRIVATE "${CMAKE_SOURCE_DIR}/../native")

# The WebKitGTK dependency is isolated to this helper. The main executable
# deliberately does not link WebKitGTK, so users without it can still run the
# app and only host.webSignIn reports the missing runtime.
add_executable(yesplaymusic-web-sign-in
  "web_sign_in_helper.cc"
)
apply_standard_settings(yesplaymusic-web-sign-in)
target_link_libraries(yesplaymusic-web-sign-in PRIVATE PkgConfig::WEBKIT)

# Issue #2532 (flutter/flutter#196402): Flutter 3.50's libflutter_linux_gtk.so
# exports an unversioned subset of the _Unwind_* API (LLVM libunwind) but not
# _Unwind_GetCFA. libmpv's LuaJIT is loaded later and asks for the GCC_3.x
# versions; with libflutter ahead of libgcc_s in the global lookup scope,
# _Unwind_RaiseException & co. bind to libflutter while _Unwind_GetCFA binds to
# libgcc_s, mixing two unwinders and crashing mpv's Lua script threads. Make
# libgcc_s.so.1 the first DT_NEEDED so every _Unwind_* lookup through the global
# scope reaches one unwinder. Remove this once the supported Flutter versions
# include flutter/flutter#196451. Checked in CI by scripts/check-linux-unwind.sh.
include(CheckCXXSourceCompiles)
set(_ypm_saved_required_flags "${CMAKE_REQUIRED_FLAGS}")
set(CMAKE_REQUIRED_FLAGS
  "${CMAKE_REQUIRED_FLAGS} -Wl,--push-state,--no-as-needed,-lgcc_s,--pop-state")
check_cxx_source_compiles("int main() { return 0; }" YPM_CAN_LINK_LIBGCC_S_FIRST)
set(CMAKE_REQUIRED_FLAGS "${_ypm_saved_required_flags}")
unset(_ypm_saved_required_flags)
if(YPM_CAN_LINK_LIBGCC_S_FIRST)
  target_link_options(${BINARY_NAME} PRIVATE
    "LINKER:--push-state,--no-as-needed,-lgcc_s,--pop-state")
else()
  message(WARNING "Cannot link libgcc_s first; Linux builds remain affected by issue #2532")
endif()
