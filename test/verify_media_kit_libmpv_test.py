import hashlib
import importlib.util
import tempfile
import unittest
from pathlib import Path
from unittest import mock

spec = importlib.util.spec_from_file_location(
    "verify_media_kit_libmpv",
    Path(__file__).parents[1] / "scripts" / "verify-media-kit-libmpv.py",
)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class VerifyMediaKitLibmpvTest(unittest.TestCase):
    def test_architecture_archives_are_pinned(self):
        self.assertEqual(
            set(module.ARCHIVES),
            {"x64", "arm64"},
        )
        for archive in module.ARCHIVES.values():
            self.assertEqual(len(archive.sha256), 64)
            self.assertEqual(len(archive.md5), 32)
            self.assertTrue(archive.url.endswith("/" + archive.name))

    def test_override_pin_is_checked(self):
        self.assertEqual(len(module.EXPECTED_MEDIA_KIT_REF), 40)
        module.check_expected_override(Path(__file__).parents[1] / "pubspec.yaml")

    def test_hash_verification(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d) / "archive"
            payload = b"yesplaymusic"
            path.write_bytes(payload)
            archive = module.Archive(
                "archive",
                hashlib.sha256(payload).hexdigest(),
                hashlib.md5(payload).hexdigest(),
            )
            self.assertTrue(module.hashes_match(path, archive))
            path.write_bytes(payload + b"modified")
            self.assertFalse(module.hashes_match(path, archive))

    def test_prepare_libmpv_uses_media_kit_layout(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            archive = root / "archive.7z"
            archive.write_bytes(b"not a real archive")

            def fake_extract(cmd, check, stdout):
                self.assertEqual(cmd[:2], ["7zz", "x"])
                self.assertIn(str(archive), cmd)
                self.assertTrue(check)
                out = Path(cmd[-1].removeprefix("-o"))
                (out / "include" / "mpv").mkdir(parents=True)
                (out / "include" / "mpv" / "client.h").write_text("#pragma once")
                (out / "libmpv-2.dll").write_bytes(b"dll")
                (out / "libmpv.dll.a").write_bytes(b"import")

            build_root = root / "build"
            with mock.patch.object(module.shutil, "which", return_value="/usr/bin/7zz"), mock.patch.object(
                module.subprocess, "run", side_effect=fake_extract
            ):
                src = module.prepare_libmpv(archive, build_root)

            self.assertEqual(src, build_root / "libmpv")
            self.assertEqual((src / "include" / "client.h").read_text(), "#pragma once")
            self.assertEqual((src / "libmpv-2.dll").read_bytes(), b"dll")
            self.assertEqual((src / "libmpv.dll.a").read_bytes(), b"import")
            self.assertFalse((build_root / "libmpv.extract").exists())

    def test_prepare_libmpv_reuses_complete_extraction(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            src = root / "libmpv"
            (src / "include").mkdir(parents=True)
            (src / "include" / "client.h").write_text("#pragma once")
            (src / "libmpv-2.dll").write_bytes(b"dll")

            with mock.patch.object(module.shutil, "which", side_effect=AssertionError("must not extract")):
                self.assertEqual(module.prepare_libmpv(root / "archive.7z", root), src)

    def test_prepare_libmpv_rejects_incomplete_archive(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            archive = root / "archive.7z"
            archive.write_bytes(b"not a real archive")

            def fake_extract(cmd, check, stdout):
                out = Path(cmd[-1].removeprefix("-o"))
                out.mkdir(parents=True, exist_ok=True)
                (out / "libmpv-2.dll").write_bytes(b"dll")

            with mock.patch.object(module.shutil, "which", return_value="/usr/bin/7z"), mock.patch.object(
                module.subprocess, "run", side_effect=fake_extract
            ):
                with self.assertRaisesRegex(RuntimeError, "expected libmpv layout"):
                    module.prepare_libmpv(archive, root)
            self.assertFalse((root / "libmpv.extract").exists())

    def test_prepare_libmpv_requires_7zip(self):
        with tempfile.TemporaryDirectory() as d:
            with mock.patch.object(module.shutil, "which", return_value=None):
                with self.assertRaisesRegex(RuntimeError, "7-Zip is required"):
                    module.prepare_libmpv(Path(d) / "archive.7z", Path(d))


if __name__ == "__main__":
    unittest.main()
