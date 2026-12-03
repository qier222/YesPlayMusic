cmake_minimum_required(VERSION 3.14)
project(runner LANGUAGES CXX)

# Define the application target. To change its name, change BINARY_NAME in the
# top-level CMakeLists.txt, not the value here, or `flutter run` will no longer
# work.
#
# Any new source files that you add to the application should be added here.
add_executable(${BINARY_NAME} WIN32
  "flutter_window.cpp"
  "main.cpp"
  "media_session.cpp"
  "notifications.cpp"
  "single_instance.cpp"
  "taskbar_controls.cpp"
  "utils.cpp"
  "web_sign_in.cpp"
  "win32_window.cpp"
  "window_frame.cpp"
  "${FLUTTER_MANAGED_DIR}/generated_plugin_registrant.cc"
  "Runner.rc"
  "runner.exe.manifest"
)

# Apply the standard set of build settings. This can be removed for applications
# that need different build settings.
apply_standard_settings(${BINARY_NAME})
target_compile_options(${BINARY_NAME} PRIVATE /utf-8)

# C++/WinRT headers still reference MSVC's pre-standard coroutine types when
# the runner builds as C++17. Visual Studio 18 turned that deprecation into a
# hard STL1011 error on the windows-11-arm runners; suppress it here until the
# runner moves to C++20 coroutines. Kept target-local: plugins compile fine.
target_compile_definitions(${BINARY_NAME} PRIVATE "_SILENCE_EXPERIMENTAL_COROUTINE_DEPRECATION_WARNINGS")

# Add preprocessor definitions for the build version.
target_compile_definitions(${BINARY_NAME} PRIVATE "FLUTTER_VERSION=\"${FLUTTER_VERSION}\"")
target_compile_definitions(${BINARY_NAME} PRIVATE "FLUTTER_VERSION_MAJOR=${FLUTTER_VERSION_MAJOR}")
target_compile_definitions(${BINARY_NAME} PRIVATE "FLUTTER_VERSION_MINOR=${FLUTTER_VERSION_MINOR}")
target_compile_definitions(${BINARY_NAME} PRIVATE "FLUTTER_VERSION_PATCH=${FLUTTER_VERSION_PATCH}")
target_compile_definitions(${BINARY_NAME} PRIVATE "FLUTTER_VERSION_BUILD=${FLUTTER_VERSION_BUILD}")

# Disable Windows macros that collide with C++ standard library functions.
target_compile_definitions(${BINARY_NAME} PRIVATE "NOMINMAX")

# Debug/profile builds keep their data out of the release folder
# (native/app_dir_name.h; AppState._appDirName on the Dart side).
target_compile_definitions(${BINARY_NAME} PRIVATE "$<$<OR:$<CONFIG:Debug>,$<CONFIG:Profile>>:YPM_DEV>")

# Microsoft.Web.WebView2 is pinned and verified so Windows builds are
# reproducible. The package is downloaded once per build tree; the static
# loader avoids shipping a separate WebView2Loader.dll.
set(YPM_WEBVIEW2_VERSION "1.0.2903.40")
set(YPM_WEBVIEW2_SHA256 "ef128016dd1e51c59178c827ed5b8aa3322c57afa8675d930f8109505542ad74")
set(YPM_WEBVIEW2_ROOT "${CMAKE_BINARY_DIR}/webview2")
set(YPM_WEBVIEW2_ARCHIVE "${YPM_WEBVIEW2_ROOT}/Microsoft.Web.WebView2.${YPM_WEBVIEW2_VERSION}.nupkg")
set(YPM_WEBVIEW2_PACKAGE "${YPM_WEBVIEW2_ROOT}/package-${YPM_WEBVIEW2_VERSION}")
# Prefer the compiler's target architecture: with Visual Studio generators
# CMAKE_SYSTEM_PROCESSOR can describe the build host rather than the -A target.
# ARM64EC is intentionally not mapped to the incompatible plain ARM64
# loader; it remains unsupported and fails the explicit architecture check.
set(YPM_WEBVIEW2_ARCH "")
foreach(YPM_ARCH_CANDIDATE IN LISTS CMAKE_CXX_COMPILER_ARCHITECTURE_ID)
  string(TOLOWER "${YPM_ARCH_CANDIDATE}" YPM_ARCH_LOWER)
  if(NOT YPM_WEBVIEW2_ARCH)
    if(YPM_ARCH_LOWER MATCHES "^(arm64|aarch64)$")
      set(YPM_WEBVIEW2_ARCH "arm64")
    elseif(YPM_ARCH_LOWER MATCHES "^(x64|amd64|x86_64)$")
      set(YPM_WEBVIEW2_ARCH "x64")
    elseif(YPM_ARCH_LOWER MATCHES "^(x86|win32|i386|i486|i586|i686)$")
      set(YPM_WEBVIEW2_ARCH "x86")
    endif()
  endif()
endforeach()
if(NOT YPM_WEBVIEW2_ARCH)
  foreach(YPM_ARCH_CANDIDATE IN ITEMS
      "${CMAKE_VS_PLATFORM_NAME}"
      "${CMAKE_GENERATOR_PLATFORM}")
    string(TOLOWER "${YPM_ARCH_CANDIDATE}" YPM_ARCH_LOWER)
    if(NOT YPM_WEBVIEW2_ARCH)
      if(YPM_ARCH_LOWER MATCHES "^(arm64|aarch64)(,|$)")
        set(YPM_WEBVIEW2_ARCH "arm64")
      elseif(YPM_ARCH_LOWER MATCHES "^(x64|amd64|x86_64|win64)(,|$)")
        set(YPM_WEBVIEW2_ARCH "x64")
      elseif(YPM_ARCH_LOWER MATCHES "^(x86|win32|i386|i486|i586|i686)(,|$)")
        set(YPM_WEBVIEW2_ARCH "x86")
      endif()
    endif()
  endforeach()
endif()
if(NOT YPM_WEBVIEW2_ARCH)
  if(CMAKE_CXX_COMPILER_ARCHITECTURE_ID OR CMAKE_VS_PLATFORM_NAME OR CMAKE_GENERATOR_PLATFORM)
    message(FATAL_ERROR "Unsupported Windows target architecture for WebView2")
  endif()
  string(TOLOWER "${CMAKE_SYSTEM_PROCESSOR}" YPM_ARCH_LOWER)
  if(YPM_ARCH_LOWER MATCHES "^(arm64|aarch64)(,|$)")
    set(YPM_WEBVIEW2_ARCH "arm64")
  elseif(YPM_ARCH_LOWER MATCHES "^(x64|amd64|x86_64|win64)(,|$)")
    set(YPM_WEBVIEW2_ARCH "x64")
  elseif(YPM_ARCH_LOWER MATCHES "^(x86|win32|i386|i486|i586|i686)(,|$)")
    set(YPM_WEBVIEW2_ARCH "x86")
  endif()
endif()
if(NOT YPM_WEBVIEW2_ARCH)
  message(FATAL_ERROR "Could not determine the Windows target architecture for WebView2")
endif()
set(YPM_WEBVIEW2_STATIC_LIB
  "${YPM_WEBVIEW2_PACKAGE}/build/native/${YPM_WEBVIEW2_ARCH}/WebView2LoaderStatic.lib")
if(NOT EXISTS "${YPM_WEBVIEW2_STATIC_LIB}")
  file(MAKE_DIRECTORY "${YPM_WEBVIEW2_ROOT}")
  if(EXISTS "${YPM_WEBVIEW2_ARCHIVE}")
    file(SHA256 "${YPM_WEBVIEW2_ARCHIVE}" YPM_WEBVIEW2_EXISTING_SHA256)
  else()
    set(YPM_WEBVIEW2_EXISTING_SHA256 "")
  endif()
  if(NOT YPM_WEBVIEW2_EXISTING_SHA256 STREQUAL YPM_WEBVIEW2_SHA256)
    message(STATUS "Downloading Microsoft.Web.WebView2 ${YPM_WEBVIEW2_VERSION}")
    file(DOWNLOAD
      "https://www.nuget.org/api/v2/package/Microsoft.Web.WebView2/${YPM_WEBVIEW2_VERSION}"
      "${YPM_WEBVIEW2_ARCHIVE}"
      EXPECTED_HASH "SHA256=${YPM_WEBVIEW2_SHA256}"
      TLS_VERIFY ON
      SHOW_PROGRESS)
  endif()
  file(REMOVE_RECURSE "${YPM_WEBVIEW2_PACKAGE}")
  file(MAKE_DIRECTORY "${YPM_WEBVIEW2_PACKAGE}")
  execute_process(
    COMMAND "${CMAKE_COMMAND}" -E tar xf "${YPM_WEBVIEW2_ARCHIVE}"
    WORKING_DIRECTORY "${YPM_WEBVIEW2_PACKAGE}"
    RESULT_VARIABLE YPM_WEBVIEW2_EXTRACT_RESULT)
  if(NOT YPM_WEBVIEW2_EXTRACT_RESULT EQUAL 0)
    message(FATAL_ERROR "Could not extract the pinned Microsoft.Web.WebView2 SDK")
  endif()
  if(NOT EXISTS "${YPM_WEBVIEW2_STATIC_LIB}")
    message(FATAL_ERROR "The pinned Microsoft.Web.WebView2 SDK is incomplete")
  endif()
endif()

# Add dependency libraries and include directories. Add any application-specific
# dependencies here.
target_link_libraries(${BINARY_NAME} PRIVATE flutter flutter_wrapper_app)
target_link_libraries(${BINARY_NAME} PRIVATE
  "dwmapi.lib" "comctl32.lib" "d2d1.lib" "windowsapp.lib" "shcore.lib" "shlwapi.lib"
  "ole32.lib" "oleaut32.lib" "version.lib" "${YPM_WEBVIEW2_STATIC_LIB}")
target_include_directories(${BINARY_NAME} PRIVATE "${YPM_WEBVIEW2_PACKAGE}/build/native/include")
target_include_directories(${BINARY_NAME} PRIVATE "${CMAKE_SOURCE_DIR}")
# native/window_placement.h, shared with the other runners.
target_include_directories(${BINARY_NAME} PRIVATE "${CMAKE_SOURCE_DIR}/../native")

# Run the Flutter tool portions of the build. This must not be removed.
add_dependencies(${BINARY_NAME} flutter_assemble)
