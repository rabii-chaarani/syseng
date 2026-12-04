"""Exercise the MCI gate and the opt-in cyclomatic gate."""

import os
import shutil
import unittest
from unittest.mock import patch

from check_model_imports import run_case


FIXTURE_PATH = "behaviour/workflows/workflow.sysml"


def workflow(branches):
    conditions = "\n".join(["if flag { assign result := true; }"] * branches)
    return f"""
        package SysengUC01Workflow {{
            private import ScalarValues::Boolean;
            action def CheckFlag {{
                doc /* Evaluate the flag. */
                in attribute flag : Boolean;
                out attribute result : Boolean = false;
                first start;
                then action evaluate {{
                    if flag {{ assign result := true; }}
                }} then done;
            }}
            action def DesignNewSystemWorkflow {{
                doc /* Exercise call expansion and the complexity threshold. */
                in attribute flag : Boolean;
                out attribute result : Boolean = false;
                action firstCheck : CheckFlag {{ in attribute :>> flag = DesignNewSystemWorkflow::flag; }}
                action secondCheck : CheckFlag {{ in attribute :>> flag = DesignNewSystemWorkflow::flag; }}
                action evaluate {{
                    {conditions}
                }} then done;
                first start;
                then firstCheck;
                succession first firstCheck then secondCheck;
                succession first secondCheck then evaluate;
            }}
        }}
    """


class WorkflowComplexityTest(unittest.TestCase):
    def setUp(self):
        self.sysml = shutil.which("sysml")
        self.assertIsNotNone(self.sysml, "OpenSysML executable not found on PATH")

    def test_threshold_and_call_site_expansion(self):
        for branches, expected_exit in ((9, 0), (10, 1)):
            with self.subTest(branches=branches):
                run = run_case(self.sysml, {"workflow.sysml": workflow(branches)}, "--cyclomatic")
                self.assertEqual(run.returncode, expected_exit, run.stdout + run.stderr)
                self.assertIn(f"DesignNewSystemWorkflow: {branches + 1} (", run.stdout)
                self.assertIn(f"UC01 expanded workflow complexity: {branches + 3}", run.stdout)
                self.assertEqual(run.stderr.count("error[workflow-complexity]"), expected_exit)

    def test_unsupported_control_flow_fails_with_a_diagnostic(self):
        cases = {
            "while": (workflow(1).replace("if flag {", "while flag {"), "WhileLoopActionUsage"),
            "fork and join": (action_fixture("""
                first start;
                then fork split;
                then action left;
                succession first split then right;
                action right;
                join converge;
                succession first left then converge;
                succession first right then converge;
                then done;
            """), "JoinNode"),
            "nested routing": (action_fixture("""
                first start;
                then action phase {
                    first start;
                    then action step;
                    then done;
                } then done;
            """), "SuccessionAsUsage"),
            "unordered actions": (action_fixture("action one; action two;"), "unordered routing nodes"),
        }
        for name, (source, expected_kind) in cases.items():
            with self.subTest(name=name):
                run = run_case(self.sysml, {"workflow.sysml": source}, "--cyclomatic")
                self.assertEqual(run.returncode, 2, run.stdout + run.stderr)
                self.assertIn(f"unsupported control flow ({expected_kind})", run.stderr)

    def test_default_reports_mci_for_workflow_above_cyclomatic_limit(self):
        run = run_case(self.sysml, {FIXTURE_PATH: workflow(10)})
        self.assertEqual(run.returncode, 0, run.stdout + run.stderr)
        self.assertRegex(run.stdout, r"Model Complexity Index for model/behaviour/workflows/workflow\.sysml: \d+/100")
        self.assertNotIn("error[workflow-complexity]", run.stderr)

    def test_default_mci_boundary(self):
        path = "behaviour/state_machines/lifecycle.sysml"
        for command in ("check_model.py", "check_workflow_complexity.py"):
            for extra_symbols, score, expected_exit in ((0, 49, 0), (2, 50, 1)):
                with self.subTest(command=command, score=score):
                    run = run_case(self.sysml, {path: mci_fixture(extra_symbols)}, command=command)
                    self.assertEqual(run.returncode, expected_exit, run.stdout + run.stderr)
                    self.assertIn(f"Model Complexity Index for model/{path}: {score}/100", run.stdout)
                    self.assertEqual(run.stderr.count("error[model-complexity-index]"), expected_exit)

    def test_validation_requires_mci_runtime(self):
        with patch.dict(os.environ, {"PATH": ""}):
            run = run_case(self.sysml, {FIXTURE_PATH: workflow(10)})
        self.assertEqual(run.returncode, 2, run.stdout + run.stderr)
        self.assertIn(f"Model Complexity Index unavailable for model/{FIXTURE_PATH}", run.stderr)


def mci_fixture(extra_symbols):
    inputs = "\n".join(f"in attribute flag{i} : Boolean;" for i in range(8))
    fields = "\n".join(f"attribute extra{i} : Boolean;" for i in range(extra_symbols))
    return f"""
        package Fixture {{
            private import ScalarValues::Boolean;
            action def Example {{
                doc /* Measure the MCI cutoff. */
                {inputs}
            }}
            {fields}
        }}
    """


def action_fixture(body):
    return f"""
        package Fixture {{
            action def Example {{
                doc /* Exercise an unsupported control-flow shape. */
                {body}
            }}
        }}
    """


if __name__ == "__main__":
    unittest.main()
