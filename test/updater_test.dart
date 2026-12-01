import 'dart:ffi';

import 'package:flutter_test/flutter_test.dart';
import 'package:yesplaymusic/updater.dart';

void main() {
  test('macOS and Windows architectures use compatible independent feeds', () {
    expect(appcastFileName(Abi.macosX64), 'appcast-macos-x64.xml');
    expect(appcastFileName(Abi.macosArm64), 'appcast-macos.xml');
    expect(appcastFileName(Abi.windowsX64), 'appcast-windows.xml');
    expect(appcastFileName(Abi.windowsArm64), 'appcast-windows-arm64.xml');
  });
}
