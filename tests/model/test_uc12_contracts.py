import json
import os
from pathlib import Path
import shutil
import unittest
from unittest.mock import patch

import check_current_bindings as audit
import check_uc12_contracts as uc12


class UC12ProjectionTest(unittest.TestCase):
    def test_both_live_contracts_have_independent_pins(self):
        original = audit.verifier.read
        for path in (uc12.PUBLIC, uc12.BROKER):
            def changed(root, name):
                data = original(root, name)
                return data + b" " if name == path else data
            with self.subTest(path=path), patch.object(audit.verifier, "read", changed):
                with self.assertRaisesRegex(ValueError, path):
                    audit.installed(audit.ROOT)

    def test_projection_cannot_change_legacy_or_add_unmodeled_fields(self):
        gofmt = shutil.which("gofmt") or Path(os.environ["GO"]).with_name("gofmt")
        manifest = json.loads((audit.ROOT / audit.verifier.MANIFEST).read_bytes())
        baseline = manifest["files"][uc12.BROKER]
        live = (audit.ROOT / uc12.BROKER).read_text()
        # The standalone compiler places EditEvidence after the comparison types.
        template = f"// Model SHA-256: {audit.CURRENT_MODEL}\n" + live + "\n// EditEvidence represents next.\n"
        uc12.verify(gofmt, uc12.BROKER, live, template, audit.CURRENT_MODEL, baseline)
        for bad in (live.replace("UseCaseId", "UseCaseChanged"),
                    live.replace("completedBaseScope,omitempty", "completedBaseScope"),
                    live.replace("BaseGraphGeneration", "OtherGeneration")):
            with self.assertRaises(ValueError):
                uc12.verify(gofmt, uc12.BROKER, bad, template, audit.CURRENT_MODEL, baseline)
