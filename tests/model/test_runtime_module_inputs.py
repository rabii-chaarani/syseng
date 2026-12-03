"""Keep runtime pins attached to reviewed model and module inputs."""

import hashlib
import json
from pathlib import Path
import shutil
import sys
from tempfile import TemporaryDirectory
import unittest

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "planning"))

import go_compiler_binding_check as verifier
import check_traceability


CURRENT_MODEL_SHA256 = "974bae9c3cb94f3d276fcdd6b6d7dbb02fbbcd7125cb1dcf1024fbec73923901"
PR1_MODEL_SHA256 = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
CURRENT_RUNTIME_SHA256 = "19dbf7d6aea879f76edb926166e9deb6e4793f85527c2ed716a990b64ca10432"
PR1_RUNTIME_SHA256 = "9961d40bf14f40d739771e6445a11f3307c2cea0151abe06a8b391e8fc7f6a1b"


def runtime_fingerprint(root):
    paths = [root / "go.mod"]
    sums = root / "go.sum"
    if sums.exists() or sums.is_symlink():
        paths.append(sums)
    for name in verifier.RUNTIME_DIRECTORIES:
        paths.extend(path for path in (root / name).rglob("*") if path.is_file())
    fingerprint = hashlib.sha256()
    for path in sorted(paths):
        name = path.relative_to(root).as_posix()
        fingerprint.update(name.encode() + b"\0" + hashlib.sha256(path.read_bytes()).digest())
    return fingerprint.hexdigest()


def copy_runtime_inputs(source, target):
    shutil.copyfile(source / "go.mod", target / "go.mod")
    if (source / "go.sum").is_file():
        shutil.copyfile(source / "go.sum", target / "go.sum")
    for name in verifier.RUNTIME_DIRECTORIES:
        shutil.copytree(source / name, target / name)


class ReviewedRuntimeInputsTest(unittest.TestCase):
    def test_current_runtime_matches_the_published_model_identity_and_pin(self):
        model_sources = sorted((ROOT / "model").rglob("*.sysml"))
        model_sha256 = check_traceability.model_digest(ROOT, model_sources)
        manifest = json.loads((ROOT / verifier.MANIFEST).read_text(encoding="utf-8"))
        self.assertEqual(model_sha256, CURRENT_MODEL_SHA256)
        self.assertEqual(manifest["model"], model_sha256)
        self.assertEqual(runtime_fingerprint(ROOT), CURRENT_RUNTIME_SHA256)
        self.assertIn("go.mod", verifier._reviewed_runtime(ROOT, model_sha256))

    def test_module_and_runtime_byte_changes_fail_the_reviewed_pin(self):
        mutations = ["go.mod", "src/Syseng/modelruntime/run.go"]
        if (ROOT / "go.sum").is_file():
            mutations.append("go.sum")
        for relative in mutations:
            with self.subTest(relative=relative), TemporaryDirectory() as directory:
                copied = Path(directory)
                copy_runtime_inputs(ROOT, copied)
                self.assertIn("go.mod", verifier._reviewed_runtime(copied, CURRENT_MODEL_SHA256))
                target = copied / relative
                target.write_bytes(target.read_bytes() + b"\n")
                with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                    verifier._reviewed_runtime(copied, CURRENT_MODEL_SHA256)

    def test_runtime_pin_uses_the_legacy_hash_only_for_its_exact_model(self):
        self.assertEqual(verifier._runtime_fingerprint_for_model(PR1_MODEL_SHA256), PR1_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(CURRENT_MODEL_SHA256), CURRENT_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(PR1_MODEL_SHA256[:-1] + "0"), CURRENT_RUNTIME_SHA256)

    def test_pr1_scope_requires_the_exact_model_and_disposition_hashes(self):
        disposition = {"approvedModelSha256": PR1_MODEL_SHA256}
        self.assertTrue(check_traceability.pr1_baseline_identity_matches(
            PR1_MODEL_SHA256, disposition, PR1_MODEL_SHA256,
        ))
        self.assertFalse(check_traceability.pr1_baseline_identity_matches(
            CURRENT_MODEL_SHA256, disposition, PR1_MODEL_SHA256,
        ))
        self.assertFalse(check_traceability.pr1_baseline_identity_matches(
            PR1_MODEL_SHA256, {"approvedModelSha256": CURRENT_MODEL_SHA256}, PR1_MODEL_SHA256,
        ))


if __name__ == "__main__":
    unittest.main()
