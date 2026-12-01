import unittest
from pathlib import Path

WORKFLOW = (Path(__file__).parents[1] / ".github" / "workflows" / "release.yml").read_text()
CI = (Path(__file__).parents[1] / ".github" / "workflows" / "ci.yml").read_text()


class WindowsReleaseWorkflowTest(unittest.TestCase):
    def test_windows_release_matrix_uses_native_runners_and_compatible_feeds(self):
        self.assertIn("- arch: x64\n            runner: windows-2022\n            appcast: appcast-windows.xml", WORKFLOW)
        self.assertIn("- arch: arm64\n            runner: windows-11-arm\n            appcast: appcast-windows-arm64.xml", WORKFLOW)
        self.assertIn("name: windows-${{ matrix.arch }}", WORKFLOW)

    def test_macos_release_matrix_keeps_architecture_suffixes(self):
        self.assertIn('- arch: arm64\n            runner: xcode-27\n            suffix: ""', WORKFLOW)
        self.assertIn("- arch: x64\n            runner: xcode-27\n            suffix: -x64", WORKFLOW)
        self.assertIn("MACOS_SUFFIX: ${{ matrix.suffix }}", WORKFLOW)

    def test_windows_packaging_uses_architecture_paths_and_asset_names(self):
        self.assertIn('BUILD_DIR="build/windows/$ARCH/runner/Release"', WORKFLOW)
        self.assertIn('"//DAppArch=$ARCH"', WORKFLOW)
        self.assertIn("YesPlayMusic-$VERSION-windows-$ARCH-setup", WORKFLOW)
        self.assertIn("YesPlayMusic-$VERSION-windows-$ARCH-portable.zip", WORKFLOW)
        self.assertIn('> "dist/$APPCAST"', WORKFLOW)

    def test_ci_builds_windows_x64_and_arm64_on_native_runners(self):
        self.assertIn("name: windows-x64", CI)
        self.assertIn("runner: windows-2022", CI)
        self.assertIn("name: windows-arm64", CI)
        self.assertIn("runner: windows-11-arm", CI)
        self.assertIn('run: python scripts/verify-media-kit-libmpv.py "${{ matrix.arch }}"', CI)


if __name__ == "__main__":
    unittest.main()
