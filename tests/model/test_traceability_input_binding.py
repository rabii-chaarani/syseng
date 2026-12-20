"""Bind scoped traceability results to the exact reviewed input bytes."""

import hashlib
import json
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch


ROOT = Path(__file__).resolve().parents[2]
sys.path[:0] = [str(ROOT / "planning"), str(ROOT / "tests" / "model")]

import check_traceability
import go_compiler_binding_check as verifier


PR1_MODEL_SHA256 = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"


class TraceabilityInputBindingTest(unittest.TestCase):
    def test_binding_snapshot_must_match_cli_model_before_parser_or_runtime_pin(self):
        with TemporaryDirectory(prefix="syseng-traceability-input-test-") as directory:
            root = Path(directory)
            sysml = root / "sysml"
            go = root / "go"
            sysml.write_text("#!/bin/sh\n", encoding="utf-8")
            go.write_text("#!/bin/sh\n", encoding="utf-8")
            manifest = {
                "version": 1,
                "model": "a" * 64,
                "openSysML": hashlib.sha256(sysml.read_bytes()).hexdigest(),
                "go": "go version go1.27.4 darwin/arm64",
                "files": {},
                "observationBindings": [],
                "actionBindings": [],
            }
            path = root / verifier.MANIFEST
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(json.dumps(manifest), encoding="utf-8")

            with (
                patch.object(verifier, "_run", side_effect=["sysml v0.13.0", manifest["go"]]),
                patch.object(verifier, "snapshot_model", return_value=(manifest["model"], [])),
                patch.object(verifier, "_reviewed_runtime") as runtime_pin,
                patch.object(verifier, "export_model") as model_parser,
            ):
                with self.assertRaisesRegex(ValueError, "CLI-verified model"):
                    verifier.audit_go_bindings(
                        root, str(sysml), str(go), pr1_baseline=True,
                        required_model_sha256="b" * 64,
                    )

            runtime_pin.assert_not_called()
            model_parser.assert_not_called()

    def test_modified_disposition_bytes_fail_with_the_correct_model_claim(self):
        disposition_path = ROOT / "docs" / "pr1-action-binding-dispositions.json"
        metadata = json.loads(disposition_path.read_bytes())
        metadata["expectedEvidence"]["bindingRows"] += 1
        changed = json.dumps(metadata, indent=2).encode("utf-8") + b"\n"
        self.assertEqual(metadata["approvedModelSha256"], PR1_MODEL_SHA256)

        with TemporaryDirectory(prefix="syseng-altered-disposition-") as directory:
            path = Path(directory) / disposition_path.name
            path.write_bytes(changed)
            self.assertEqual(
                json.loads(path.read_bytes())["approvedModelSha256"], PR1_MODEL_SHA256,
            )
            with self.assertRaisesRegex(ValueError, "reviewed disposition bytes"):
                check_traceability.load_pr1_disposition(path)

    def test_scoped_cli_exports_and_audits_the_same_model_snapshot(self):
        with TemporaryDirectory(prefix="syseng-traceability-cli-snapshot-") as directory:
            root = Path(directory).resolve()
            model_source = root / "model" / "system_model.sysml"
            model_source.parent.mkdir(parents=True)
            original = b"package SysengSnapshotSample { part def Syseng { } }\n"
            model_source.write_bytes(original)
            (root / "src").mkdir()
            (root / "docs").mkdir()
            metadata = {"approvedModelSha256": check_traceability.model_digest(root, [model_source])}
            disposition_bytes = json.dumps(metadata).encode("utf-8")
            (root / "docs" / "pr1-action-binding-dispositions.json").write_bytes(disposition_bytes)
            expected_model_sha256 = metadata["approvedModelSha256"]
            module_path = root / "tests" / "model" / "check_traceability.py"
            module_path.parent.mkdir(parents=True)
            module_path.touch()
            element = {
                "@id": "snapshot-action",
                "@type": "ActionDefinition",
                "declaredName": "SnapshotAction",
                "qualifiedName": "SysengSnapshotSample::SnapshotAction",
                "sysx:sourceLine": 1,
            }
            calls = {}

            def export(command, **kwargs):
                source_paths = [Path(value) for value in command if str(value).endswith(".sysml")]
                self.assertEqual(len(source_paths), 1)
                calls["export_source"] = source_paths[0]
                output = Path(command[command.index("-o") + 1])
                output.write_text(json.dumps([element]), encoding="utf-8")
                model_source.write_bytes(b"package ChangedAfterSnapshot { }\n")

            def verify_bindings(root_arg, sysml_arg, go_arg, *, pr1_baseline=False,
                                required_model_sha256=None):
                self.assertTrue(pr1_baseline)
                self.assertEqual(required_model_sha256, expected_model_sha256)
                self.assertNotEqual(
                    required_model_sha256,
                    check_traceability.model_digest(root_arg, [model_source]),
                )
                return []

            def audit_snapshot(graph, source_files, action_bindings, model_sources, root_arg,
                               metadata_arg, model_sha256, *, model_root=None, concrete_provider_sites):
                self.assertEqual(concrete_provider_sites, ())
                self.assertEqual(graph, {element["@id"]: element})
                self.assertEqual(model_sha256, expected_model_sha256)
                self.assertEqual(len(model_sources), 1)
                self.assertEqual(model_sources[0].read_bytes(), original)
                self.assertEqual(calls["export_source"], model_sources[0])
                self.assertEqual(model_root, model_sources[0].parents[1])
                return 0

            with (
                patch.object(check_traceability, "__file__", str(module_path)),
                patch.object(check_traceability, "PR1_DISPOSITION_SHA256",
                             hashlib.sha256(disposition_bytes).hexdigest(), create=True),
                patch.object(verifier, "PR1_BASELINE_MODEL_SHA256", expected_model_sha256),
                patch.object(verifier, "audit_go_bindings", side_effect=verify_bindings),
                patch.object(check_traceability, "audit", side_effect=audit_snapshot),
                patch("subprocess.run", side_effect=export),
                patch.object(sys, "argv", ["check_traceability.py", "--pr1-baseline"]),
            ):
                self.assertEqual(check_traceability.main(), 0)


if __name__ == "__main__":
    unittest.main()
