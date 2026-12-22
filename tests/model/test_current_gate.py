"""Keep the current default gate exclusive and independent of the PR1 exception."""

from contextlib import redirect_stderr
from io import StringIO
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import check_current_bindings as current
import check_traceability as trace


class CurrentGateTest(unittest.TestCase):
    def test_exact_current_revision_only(self):
        model = current.CURRENT_MODEL
        self.assertTrue(trace.use_current_evidence(model, False))
        self.assertFalse(trace.use_current_evidence(model, True))
        self.assertFalse(trace.use_current_evidence(current.verifier.UC01_MANAGED_MODEL_SHA256, False))
        self.assertFalse(trace.use_current_evidence("f" * 64, False))

    def test_public_projection_and_unrelated_generated_bytes_are_pinned(self):
        for file in ("src/Syseng/contracts/types.gen.go", "src/Syseng/internal/contractbase/types.gen.go"):
            original = current.verifier.read

            def changed(root, name):
                data = original(root, name)
                return data + b"\n" if name == file else data

            with self.subTest(file=file), patch.object(current.verifier, "read", changed):
                with self.assertRaisesRegex(ValueError, "changed evidence"):
                    current.installed(current.ROOT)

    def test_changed_guard_with_intact_site_keys_refused_before_any_witness(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            model = root / "model"
            model.mkdir()
            file = model / "order.sysml"
            file.write_text("action def Order { first start; then decide entry; if true then done; }")
            revision = trace.model_digest(root, [file])
            file.write_text(file.read_text().replace("true", "false"))
            with self.assertRaisesRegex(ValueError, "snapshot"):
                current.require_snapshot(root, revision, [file])

    def test_matching_rows_alone_cannot_close_a_missing_route(self):
        report = {"unmatchedSites": [{"installed": [], "current": [{"site": {"scope": "missing"}}]}],
                  "unassessedCallbacks": [], "unmatchedActions": []}
        self.assertTrue(trace.current_gaps(report))
        report["unmatchedSites"] = []
        report["unassessedCallbacks"] = ["test::missing"]
        self.assertTrue(trace.current_gaps(report))

    def test_invalid_current_evidence_never_retries_legacy_or_pr1(self):
        def export(command, **kwargs):
            target = Path(command[command.index("-o") + 1])
            target.write_text('[{"@id":"entry"}]')

        with patch("subprocess.run", side_effect=export), \
                patch.object(current.verifier, "audit_go_bindings") as legacy, \
                patch.object(current, "run", side_effect=ValueError("bad current inputs")) as verify:
            for args in ([], ["--pr1-baseline"]):
                with patch.object(sys, "argv", ["check_traceability.py", "--go", "pinned-go",
                                               "--sysml", "pinned-sysml", *args]), redirect_stderr(StringIO()):
                    self.assertEqual(trace.main(), 2)
            legacy.assert_not_called()
            verify.assert_called_once()
            self.assertEqual(verify.call_args.kwargs["go"], "pinned-go")
            self.assertEqual(verify.call_args.kwargs["sysml"], "pinned-sysml")
            self.assertEqual(verify.call_args.kwargs["snapshot"][0], current.CURRENT_MODEL)
