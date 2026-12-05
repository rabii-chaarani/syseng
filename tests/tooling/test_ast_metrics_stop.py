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


    def test_only_implementation_changes_trigger_lint_for_the_current_turn(self):
        with TemporaryDirectory(prefix="syseng-stop-turn-test-") as directory:
            root = Path(directory)
            subprocess.run(["git", "init", "-q", directory], check=True)
            source = root / "src" / "planning.go"
            source.parent.mkdir()
            source.write_text("package planning\n")
            linter = root / "ast-metrics"
            linter.write_text('#!/bin/sh\necho run >> lint-calls\necho "2 findings" >&2\nexit 1\n')
            linter.chmod(0o755)
            env = {**os.environ, "PATH": f"{root}{os.pathsep}{os.environ['PATH']}", "TMPDIR": directory}

            def invoke(event, turn):
                payload = {"hook_event_name": event, "session_id": "session", "turn_id": turn}
                if event == "Stop":
                    payload["stop_hook_active"] = False
                return subprocess.run(
                    ["bash", str(HOOK)], cwd=root, input=json.dumps(payload), text=True,
                    capture_output=True, check=True, env=env,
                ).stdout

            self.assertEqual(invoke("UserPromptSubmit", "review"), "")
            (root / "model").mkdir()
            (root / "model" / "draft.sysml").write_text("package Draft;\n")
            self.assertEqual(invoke("Stop", "review"), "")
            self.assertFalse((root / "lint-calls").exists())

            self.assertEqual(invoke("UserPromptSubmit", "implementation"), "")
            source.write_text("package planning\n\nconst ready = true\n")
            self.assertEqual(invoke("UserPromptSubmit", "implementation"), "")
            self.assertEqual(invoke("Stop", "different-turn"), "")
            response = invoke("Stop", "implementation")
            self.assertIn("2 findings", response)
            self.assertEqual((root / "lint-calls").read_text().splitlines(), ["run"])


if __name__ == "__main__":
    unittest.main()
