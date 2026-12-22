"""Negative controls for execution evidence in the current-model diagnostic."""

from pathlib import Path
from tempfile import TemporaryDirectory
import json
import unittest
from unittest.mock import patch

import check_current_bindings as audit
import owner_evidence as evidence


class OwnerEvidenceTest(unittest.TestCase):
    def test_only_unique_exact_passing_run_counts(self):
        event = {"Package": "p", "Test": "TestRun/complete", "Action": "pass"}
        line = json.dumps(event)
        evidence.require_pass(line, "p", event["Test"])
        for invalid in ("", line + "\n" + line, json.dumps(dict(event, Package="other")),
                        json.dumps(dict(event, Test="TestRun")), json.dumps(dict(event, Action="skip")),
                        json.dumps(dict(event, Action="fail")) + "\n" + line):
            with self.assertRaises(ValueError):
                evidence.require_pass(invalid, "p", event["Test"])

    def test_reject_missing_ambiguous_or_unexecuted_block(self):
        hit = "pkg/owner.go:7.2,10.3 1 1"
        self.assertEqual(evidence.hits("mode: count\n" + hit, "pkg/owner.go", (8, 3)), 1)
        for wrong in ("", hit + "\n" + hit, hit[:-1] + "0", hit.replace("owner", "other"),
                      hit.replace("7.2", "8.4"), hit.replace("10.3", "8.3")):
            with self.assertRaises(ValueError):
                evidence.hits("mode: count\n" + wrong, "pkg/owner.go", (8, 3))

    def test_managed_test_overlay_is_pinned(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            for name in ("initializer", "controls"):
                file = root / "tests/Syseng/broker/managed" / (name + ".go.txt")
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_bytes((audit.ROOT / file.relative_to(root)).read_bytes())
            self.assertEqual(len(evidence.managed_overlay(root)["Replace"]), 2)
            file.write_text("changed")
            with self.assertRaises(ValueError):
                evidence.managed_overlay(root)

    def test_unregistered_generated_draft_sites_never_receive_credit(self):
        rows, _ = audit.installed(audit.ROOT)
        sites = set(audit.providers(rows))
        self.assertEqual(len(sites.intersection(evidence.EARLY)), 5)
        self.assertEqual(len(sites.intersection(evidence.FIRST)), 4)
        self.assertFalse(any("GovernedDraft" in site or "GovernedValidation" in site
                             for site in (*evidence.EARLY, *evidence.FIRST)))

    def test_provider_requires_a_unique_matched_dispatch(self):
        rows, _ = audit.installed(audit.ROOT)
        for bad in ([], rows + rows):
            with self.assertRaisesRegex(ValueError, "ambiguous"):
                evidence.verify_callbacks(audit.ROOT, "unused", {}, evidence.EARLY, bad)

    def test_handwritten_evidence_requires_the_exact_reviewed_site(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            path = root / evidence.BROKER / "owner.go"
            path.parent.mkdir(parents=True)
            path.write_text("package owner\nfunc run() {\n\tobserve()\n}\n")
            profile = f"mode: count\n{evidence.MODULE}{evidence.BROKER}/owner.go:3.2,3.11 1 1"
            proof = evidence.operation(root, profile, "owner.go", "observe()")
            self.assertEqual(proof["line"], 3)
            for changed in ("\tother()", "\tobserve()\n\tobserve()", "// observe()"):
                path.write_text("package owner\nfunc run() {\n" + changed + "\n}\n")
                with self.assertRaises(ValueError):
                    evidence.operation(root, profile, "owner.go", "observe()")

    def test_generated_callback_site_must_match_installed_inventory(self):
        original = audit.verifier.read

        def substituted(root, name):
            data = original(root, name)
            if name == evidence.DESIGN + "/workflow/provider_bindings.gen.go":
                return data.replace(b"::admitExecution", b"::launchScenario")
            return data

        with patch.object(audit.verifier, "read", substituted):
            with self.assertRaisesRegex(ValueError, "provider_bindings.gen.go"):
                audit.installed(audit.ROOT)
