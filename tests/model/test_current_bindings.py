"""Regression checks for the separate current-model binding diagnostic."""

from copy import deepcopy
import hashlib
import json
import shutil
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import Mock

import check_current_bindings as audit


class CurrentBindingsTest(unittest.TestCase):
    def setUp(self):
        rows = json.loads((audit.ROOT / ".opensysml-go.json").read_bytes())["actionBindings"]
        self.owner = next(r for r in rows if r["site"]["scope"] == audit.SAVE)
        self.rows = [r for r in rows if r["site"] == self.owner["site"]]
        self.assertEqual(len(self.rows), 2)
        self.ids = {r["model"]: r["model"] for r in self.rows}

    def check(self, current, observed=()):
        witness = Mock(return_value=observed)
        report = audit.assess(self.rows, current, self.ids, [((audit.SAVE,), witness)])
        return report, witness

    def test_exact_site_needs_execution(self):
        report, witness = self.check(self.rows)
        witness.assert_called_once()
        self.assertEqual(report["unassessedCallbacks"], [audit.SAVE])
        report, _ = self.check(self.rows, (audit.SAVE,))
        self.assertEqual(report["witnessedCallbacks"], [audit.SAVE])
        self.assertEqual(report["unmatchedActions"], [])
        self.assertEqual(len(report["matchedRows"]), 2)

    def test_retarget_or_owner_change_withholds_the_entire_site(self):
        for key, value in (("model", "Other__SavePlanningCandidate"),
                           ("occurrence", ["different", "broker", "planning"])):
            current = deepcopy(self.rows)
            next(row for row in current if row["kind"] == "provider-dispatch")[key] = value
            report, witness = self.check(current)
            witness.assert_not_called()
            self.assertEqual(report["matchedRows"], [])
            self.assertEqual(len(report["unmatchedActions"]), 2)
            self.assertTrue(report["unmatchedSites"])

    def test_multiple_occurrences_cannot_share_a_witness(self):
        extra = deepcopy(self.rows)
        for row in extra:
            row["route"] = "anotherRoute"
        report, witness = self.check(self.rows + extra)
        witness.assert_not_called()
        self.assertEqual(report["unassessedCallbacks"], [audit.SAVE])

    def test_changed_evidence_is_rejected(self):
        with self.assertRaisesRegex(ValueError, "changed"):
            audit.checked_bytes(Path(audit.ROOT), ".opensysml-go.json", "0" * 64)

    def test_parser_changes_invalidate_the_input_digest(self):
        with TemporaryDirectory() as temp:
            root = Path(temp)
            for file in ("go.mod", "go.sum", ".opensysml-go.json"):
                (root / file).touch()
            parser = root / "planning/go_binding_parser.go.txt"
            parser.parent.mkdir()
            parser.write_text("original")
            before = audit.input_digest(root)
            parser.write_text("changed")
            self.assertNotEqual(audit.input_digest(root), before)


def runtime_fingerprint(root):
    paths = [root / "go.mod"]
    sums = root / "go.sum"
    if sums.exists() or sums.is_symlink():
        paths.append(sums)
    for name in audit.verifier.RUNTIME_DIRECTORIES:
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
    for name in audit.verifier.RUNTIME_DIRECTORIES:
        shutil.copytree(source / name, target / name)


class CurrentRuntimeTest(unittest.TestCase):
    def test_runtime_review_is_exclusive_to_the_current_diagnostic(self):
        from check_traceability import model_digest
        root = audit.ROOT
        revision = model_digest(root, sorted((root / "model").rglob("*.sysml")))
        self.assertEqual(audit.current_runtime(root, revision)[0], runtime_fingerprint(root))
        with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
            audit.verifier._reviewed_runtime(root, revision)
        with self.assertRaisesRegex(ValueError, "runtime pair"):
            audit.current_runtime(root, audit.verifier.UC01_MANAGED_MODEL_SHA256)
        with TemporaryDirectory() as tmp:
            copy = Path(tmp)
            copy_runtime_inputs(root, copy)
            for name in ("go.mod", "go.sum", "src/Syseng/modelruntime/run.go", "src/Syseng/modelvalue/values.go"):
                path = copy / name
                data = path.read_bytes()
                path.write_bytes(data + b"\n")
                with self.subTest(name=name), self.assertRaisesRegex(ValueError, "runtime pair"):
                    audit.current_runtime(copy, revision)
                path.write_bytes(data)
