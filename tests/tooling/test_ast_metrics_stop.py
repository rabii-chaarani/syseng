"""Exercise the Codex Stop command without a Codex login or an AST Metrics install."""

import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest


HOOK = Path(__file__).resolve().parents[2] / "scripts" / "codex-ast-metrics-stop.sh"


class AstMetricsStopTest(unittest.TestCase):
    def run_hook(self, linter):
        with TemporaryDirectory(prefix="syseng-stop-test-") as directory:
            root = Path(directory)
            subprocess.run(["git", "init", "-q", directory], check=True)
            nested = root / "nested"
            nested.mkdir()
            binary = root / "ast-metrics"
            binary.write_text(f'#!/bin/sh\n[ "$PWD" = "{root.resolve()}" ] || exit 99\n{linter}\n')
            binary.chmod(0o755)
            return subprocess.run(
                ["bash", str(HOOK)], cwd=nested, text=True, capture_output=True, check=True,
                env={**os.environ, "PATH": f"{root}{os.pathsep}{os.environ['PATH']}"},
            ).stdout

    def test_clean_lint_is_silent(self):
        self.assertEqual(self.run_hook('echo "Lint passed"'), "")

    def test_lint_failure_yields_one_advisory(self):
        output = self.run_hook('printf \'diagnostics\\nlevel=error msg="2 findings"\\n\\n\' >&2\nexit 1')
        self.assertEqual(json.loads(output), {
            "systemMessage": "AST Metrics lint: 2 findings Run ast-metrics lint for details.",
        })

    def test_empty_failure_still_yields_an_advisory(self):
        self.assertIn("No lint output.", json.loads(self.run_hook("exit 1"))["systemMessage"])


if __name__ == "__main__":
    unittest.main()
