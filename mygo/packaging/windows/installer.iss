; Windows installer of the Go version (Inno Setup 6.3 or later). The AppId,
; the install directory and the AppUserModelID are the 3.1 (Flutter)
; installer's, so that it installs over 3.1 as an upgrade, and so does
; WinSparkle, which runs it with /SILENT /SP- /NOICONS.
;
;   scripts/package.sh windows-x64|windows-arm64 with ISCC set runs:
;   iscc /DAppVersion=3.2.0 /DAppArch=x64 /DSourceDir=<the app's folder> \
;     /DOutputDir=<dir> /DOutputBaseFilename=<name> mygo\packaging\windows\installer.iss

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef AppArch
  #define AppArch "x64"
#endif
#ifndef SourceDir
  #error SourceDir is required: the folder package.sh made, with YesPlayMusic.exe
#endif
#ifndef OutputDir
  #define OutputDir "..\..\..\dist"
#endif
#define AppUserModelId "0xTangerine.YesPlayMusic"

[Setup]
AppId={{6F2C3E2A-6E1B-4C55-9C2A-3D2B0E9A7B10}
AppName=YesPlayMusic
AppVersion={#AppVersion}
AppPublisher=0xTangerine
AppPublisherURL=https://github.com/qier222/YesPlayMusic
AppSupportURL=https://github.com/qier222/YesPlayMusic/issues
AppUpdatesURL=https://github.com/qier222/YesPlayMusic/releases
DefaultDirName={autopf}\YesPlayMusic-3
DefaultGroupName=YesPlayMusic
DisableProgramGroupPage=yes
LicenseFile=..\..\..\LICENSE
OutputDir={#OutputDir}
#ifdef OutputBaseFilename
OutputBaseFilename={#OutputBaseFilename}
#else
OutputBaseFilename=YesPlayMusic-{#AppVersion}-windows-{#AppArch}-setup
#endif
SetupIconFile=app_icon.ico
UninstallDisplayIcon={app}\YesPlayMusic.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
#if AppArch == "arm64"
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#elif AppArch == "x64"
; x64compatible also lets x64 run emulated on Arm64 Windows, as 3.1's did.
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#else
  #error Unsupported AppArch; expected x64 or arm64
#endif
PrivilegesRequiredOverridesAllowed=dialog
CloseApplications=yes

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[InstallDelete]
; What the Flutter app (3.0, 3.1) left in the folder: its engine, plugins and
; assets. The DLLs the Go version carries are installed again below.
Type: filesandordirs; Name: "{app}\data"
Type: files; Name: "{app}\*.dll"

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{autoprograms}\YesPlayMusic"; Filename: "{app}\YesPlayMusic.exe"; AppUserModelID: "{#AppUserModelId}"
Name: "{autodesktop}\YesPlayMusic"; Filename: "{app}\YesPlayMusic.exe"; AppUserModelID: "{#AppUserModelId}"; Tasks: desktopicon

[Registry]
; The app registers its icon (IconUri) itself, in its data folder, at start.
Root: HKCU; Subkey: "Software\Classes\AppUserModelId\{#AppUserModelId}"; ValueType: string; ValueName: "DisplayName"; ValueData: "YesPlayMusic"; Flags: uninsdeletekey
Root: HKCU; Subkey: "Software\Classes\AppUserModelId\{#AppUserModelId}"; ValueType: none; ValueName: "IconUri"; Flags: deletevalue

[Run]
Filename: "{app}\YesPlayMusic.exe"; Description: "{cm:LaunchProgram,YesPlayMusic}"; Flags: nowait postinstall skipifsilent
