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


PUBLISHED_MODEL_SHA256 = "7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"
UC05_MODEL_SHA256 = "21bae2722863822691008f25957d8078772561ddc0e279c2d92f73b604f6d22b"
UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256 = "3c5b1201eda02663a8e043493b8aaae85741eea13f7a1ae9d862cc351ded6090"
UC05_EMITTER_IMPORT_CLEANUP_MODEL_SHA256 = "b895ce7345220854e2b0e52ac2f1242b9b11301e90318d24a1cea76533d1f4b5"
UC05_EMITTER_PRE_CLEANUP_MODEL_SHA256 = "71a6602fa548b56c6d4b32187cbd9d6c5e7897bd0d2feb9b721830f37a0f3121"
UC01_UC02_UC08_MODEL_SHA256 = "42801e38e68d7fe3557d50b18e93b89669be9e844e6bd64b7b323a375a52866e"
UC02_UC08_MODEL_SHA256 = "710df4d46eba6378b59b5999aa6fd2316f4fc3c97ce233300f1893200d3a104a"
UC08_MODEL_SHA256 = "76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63"
PR1_MODEL_SHA256 = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
PUBLISHED_RUNTIME_SHA256 = "e2a017e6f0c296488bea405e69c0724c839ab89078bceb378e9bd5a032f14f7a"
UC05_RUNTIME_SHA256 = "0885b4bc3a21387d68f2c7a78fe069eafdf2393d6cd57d6e2ea50d82f5fc6794"
UC05_ESBUILD_RUNTIME_SHA256 = "22eaccc021591e30fc1341e34166c105a596837546eb170e2f49737ce0556560"
ESBUILD_MODULE_ADDITIONS = {
    "go.mod": b"\tgithub.com/evanw/esbuild v0.28.2\n",
    "go.sum": (
        b"github.com/evanw/esbuild v0.28.2 h1:A2uETn4jrQTcXaT/shwTDTYBxDjl7fV7nXmUrJxfA2w=\n"
        b"github.com/evanw/esbuild v0.28.2/go.mod h1:D2vIQZqV/vIf/VRHtViaUtViZmG7o+kKmlBfVQuRi48=\n"
    ),
}
AF0_PRE_SDK_RUNTIME_SHA256 = "5f35f9ba71f8a9c76d97feaca60cef96ad4a78e7e73835bfa66ee6758b5f88f9"
HISTORICAL_RUNTIME_SHA256 = "19dbf7d6aea879f76edb926166e9deb6e4793f85527c2ed716a990b64ca10432"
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


def copy_previous_values(target):
    fixture = ROOT / "tests/model/runtime_fixtures/before_optional_enum/values.go.txt"
    shutil.copyfile(fixture, target / "src/Syseng/modelvalue/values.go")


def copy_af0_module_inputs(target):
    copy_previous_values(target)
    fixture = ROOT / "tests" / "model" / "runtime_fixtures" / "af0_pre_sdk"
    for name in ("go.mod", "go.sum"):
        shutil.copyfile(fixture / name, target / name)


class ReviewedRuntimeInputsTest(unittest.TestCase):
    def copy_published(self, target):
        manifest = (ROOT / verifier.MANIFEST).read_bytes()
        self.assertEqual(hashlib.sha256(manifest).hexdigest(),
                         "c7bb70e7712af755244af3d30b0e27f493878a6a824268c44610cdd4994a7a10")
        self.assertEqual(json.loads(manifest)["model"], PUBLISHED_MODEL_SHA256)
        copy_runtime_inputs(ROOT, target)
        # 65022bd7 differs from 75f1db54 only by these esbuild lines in the module inputs.
        fixture = ROOT / "tests/model/runtime_fixtures/uc05_esbuild"
        for name, addition in ESBUILD_MODULE_ADDITIONS.items():
            data = (fixture / (name + ".txt")).read_bytes()
            self.assertEqual(data.count(addition), 1)
            (target / name).write_bytes(data.replace(addition, b"", 1))
        self.assertEqual(runtime_fingerprint(target), PUBLISHED_RUNTIME_SHA256)
        self.assertIn("go.mod", verifier._reviewed_runtime(target, PUBLISHED_MODEL_SHA256))

    def test_published_runtime_and_uc05_aliases(self):
        with TemporaryDirectory() as directory:
            old = Path(directory)
            self.copy_published(old)
            copy_previous_values(old)
            for name in ESBUILD_MODULE_ADDITIONS:
                fixture = ROOT / "tests/model/runtime_fixtures/uc05_esbuild" / (name + ".txt")
                shutil.copyfile(fixture, old / name)
            self.assertEqual(runtime_fingerprint(old), UC05_ESBUILD_RUNTIME_SHA256)
            self.assertIn("go.mod", verifier._reviewed_runtime(old, UC05_MODEL_SHA256))
            with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                verifier._reviewed_runtime(old, UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256)
            for name, addition in ESBUILD_MODULE_ADDITIONS.items():
                path = old / name
                data = path.read_bytes()
                self.assertEqual(data.count(addition), 1)
                path.write_bytes(data.replace(addition, b"", 1))
            self.assertEqual(runtime_fingerprint(old), UC05_RUNTIME_SHA256)
            for model in (UC05_MODEL_SHA256, UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256):
                self.assertIn("go.mod", verifier._reviewed_runtime(old, model))
                with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                    verifier._reviewed_runtime(ROOT, model)
            with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                verifier._reviewed_runtime(old, PUBLISHED_MODEL_SHA256)

    def test_module_and_runtime_byte_changes_fail_the_reviewed_pin(self):
        mutations = ["go.mod", "src/Syseng/modelruntime/run.go", "src/Syseng/modelvalue/values.go"]
        if (ROOT / "go.sum").is_file():
            mutations.append("go.sum")
        for relative in mutations:
            with self.subTest(relative=relative), TemporaryDirectory() as directory:
                copied = Path(directory)
                self.copy_published(copied)
                target = copied / relative
                target.write_bytes(target.read_bytes() + b"\n")
                with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                    verifier._reviewed_runtime(copied, PUBLISHED_MODEL_SHA256)

    def test_runtime_pin_uses_the_legacy_hash_only_for_its_exact_model(self):
        self.assertEqual(verifier._runtime_fingerprint_for_model(PR1_MODEL_SHA256), PR1_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(PUBLISHED_MODEL_SHA256), PUBLISHED_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(UC05_MODEL_SHA256), AF0_PRE_SDK_RUNTIME_SHA256)
        self.assertEqual(
            verifier._runtime_fingerprint_for_model(UC05_EMITTER_IMPORT_CLEANUP_MODEL_SHA256),
            AF0_PRE_SDK_RUNTIME_SHA256,
        )
        self.assertEqual(
            verifier._runtime_fingerprint_for_model(UC05_EMITTER_PRE_CLEANUP_MODEL_SHA256),
            AF0_PRE_SDK_RUNTIME_SHA256,
        )
        self.assertEqual(
            verifier._runtime_fingerprint_for_model(UC01_UC02_UC08_MODEL_SHA256),
            AF0_PRE_SDK_RUNTIME_SHA256,
        )
        self.assertEqual(verifier._runtime_fingerprint_for_model(UC02_UC08_MODEL_SHA256), AF0_PRE_SDK_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(UC08_MODEL_SHA256), AF0_PRE_SDK_RUNTIME_SHA256)
        self.assertEqual(verifier._runtime_fingerprint_for_model(PR1_MODEL_SHA256[:-1] + "0"), HISTORICAL_RUNTIME_SHA256)

    def test_uc08_model_and_reviewed_inputs_cannot_be_swapped(self):
        with TemporaryDirectory() as directory:
            copied = Path(directory)
            self.copy_published(copied)
            last_digit = "1" if PUBLISHED_MODEL_SHA256.endswith("0") else "0"
            wrong_model = PUBLISHED_MODEL_SHA256[:-1] + last_digit
            self.assertEqual(verifier._runtime_fingerprint_for_model(wrong_model), HISTORICAL_RUNTIME_SHA256)
            with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                verifier._reviewed_runtime(copied, wrong_model)
            with TemporaryDirectory() as old_directory:
                old = Path(old_directory)
                copy_runtime_inputs(ROOT, old)
                copy_af0_module_inputs(old)
                self.assertEqual(runtime_fingerprint(old), AF0_PRE_SDK_RUNTIME_SHA256)
                with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                    verifier._reviewed_runtime(old, PUBLISHED_MODEL_SHA256)
                reviewed = verifier._reviewed_runtime(old, UC05_MODEL_SHA256)
                self.assertIn("go.mod", reviewed)
                self.assertEqual(verifier._reviewed_runtime(old, UC05_VERIFICATION_IMPORT_CLEANUP_MODEL_SHA256), reviewed)
                with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
                    verifier._reviewed_runtime(old, wrong_model)

    def test_pr1_scope_requires_the_exact_model_and_disposition_hashes(self):
        disposition = {"approvedModelSha256": PR1_MODEL_SHA256}
        self.assertTrue(check_traceability.pr1_baseline_identity_matches(
            PR1_MODEL_SHA256, disposition, PR1_MODEL_SHA256,
        ))
        self.assertFalse(check_traceability.pr1_baseline_identity_matches(
            PUBLISHED_MODEL_SHA256, disposition, PR1_MODEL_SHA256,
        ))
        self.assertFalse(check_traceability.pr1_baseline_identity_matches(
            PR1_MODEL_SHA256, {"approvedModelSha256": PUBLISHED_MODEL_SHA256}, PR1_MODEL_SHA256,
        ))


if __name__ == "__main__":
    unittest.main()
