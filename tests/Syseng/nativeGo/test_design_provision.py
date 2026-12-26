"""Verify the opt-in native design build pins the signed image."""
import hashlib
from pathlib import Path
import runpy
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

provision = runpy.run_path(str(Path(__file__).resolve().parents[3]/"scripts/prepare-codex-examination.py"))["provision"]


class DesignProvisioning(unittest.TestCase):
    def test_sign_only_opt_in_before_recording_image_pin(self):
        for enabled in (False, True):
            with self.subTest(enabled=enabled), tempfile.TemporaryDirectory() as root:
                dest=Path(root)/"install"
                args=SimpleNamespace(output=dest,go="go",sysml="sysml",git_dir="repo",project="test",
                                     commit="abc",scope="cli",design_review=enabled)
                def command(argv, **kwargs):
                    self.assertTrue(kwargs["check"])
                    if argv[0]=="go":
                        (dest/"syseng").write_bytes(b"binary")
                    elif "--verify" in argv:
                        self.assertEqual((dest/"syseng").read_bytes(),b"signed")
                    else:
                        self.assertIn("local.syseng.uc01.design",argv)
                        (dest/"syseng").write_bytes(b"signed")
                with patch("subprocess.run",side_effect=command) as run:
                    provision(args,{})
                self.assertEqual(run.call_count,3 if enabled else 1)
                pin=hashlib.sha256(b"signed" if enabled else b"binary").hexdigest()
                self.assertEqual((dest/"SHA256SUMS").read_text().split()[0],pin)

if __name__=="__main__":
    unittest.main()
