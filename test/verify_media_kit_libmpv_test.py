import hashlib
import importlib.util
import tempfile
import unittest
from pathlib import Path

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


if __name__ == "__main__":
    unittest.main()
