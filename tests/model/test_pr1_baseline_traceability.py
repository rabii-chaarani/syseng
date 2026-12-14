"""Keep the PR #1 action-binding exception narrow and fail closed."""

from contextlib import redirect_stdout
import io
import json
from pathlib import Path
import tempfile
import unittest

from check_traceability import audit


ROOT = Path(__file__).resolve().parents[2]
DISPOSITIONS = ROOT / "docs" / "pr1-action-binding-dispositions.json"
EARLY_ACTIONS = {
    "SysengUC01Simulation::RunEarlySimulation",
    "SysengUC01Simulation::RunEarlySimulation::clearPrevious",
    "SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation",
    "SysengUC01Simulation::RunEarlySimulation::reportScenario",
}
CALLBACK_ELEMENTS = {
    "SysengUC08Exercise::CheckExercisePrerequisite": "SysengUC08Workflow::ExerciseScenarioWorkflow::readModel",
    "SysengUC08Exercise::ResolveScenario": "SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection",
    "SysengUC08Exercise::CheckScenarioStart": "SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs",
    "SysengUC08Exercise::ExecuteScenario": "SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario",
    "SysengUC02Save::SaveAndReturn::saveCandidate": "SysengUC02Save::SaveAndReturn::saveCandidate",
}


class PR1BaselineTraceabilityTest(unittest.TestCase):
    def setUp(self):
        self.metadata = json.loads(DISPOSITIONS.read_text(encoding="utf-8"))
        self.temporary = tempfile.TemporaryDirectory(prefix="syseng-pr1-traceability-")
        self.root = Path(self.temporary.name)
        self.verification_source = self.root / "model" / "verification" / "verification.sysml"
        self.production_source = self.root / "model" / "behaviour" / "production.sysml"
        self.verification_source.parent.mkdir(parents=True)
        self.production_source.parent.mkdir(parents=True)
        self.verification_source.write_text("package SysengVerificationSample { }\n", encoding="utf-8")
        self.production_source.write_text("package SysengProductionSample { }\n", encoding="utf-8")
        self.model_sources = [self.verification_source, self.production_source]
        self.graph, self.rows, self.action_ids = self.fixture()

    def tearDown(self):
        self.temporary.cleanup()

    def fixture(self):
        graph = {}
        action_ids = {}

        def add_action(qualified_name, action_type="ActionDefinition"):
            element_id = f"action-{len(action_ids):03}"
            action_ids[qualified_name] = element_id
            graph[element_id] = {
                "@id": element_id,
                "@type": action_type,
                "qualifiedName": qualified_name,
                "declaredName": qualified_name.rsplit("::", 1)[-1],
                "sysx:sourceLine": 1,
            }

        for qualified_name in sorted(EARLY_ACTIONS):
            add_action(qualified_name, "ActionUsage" if qualified_name.count("::") > 1 else "ActionDefinition")
        for index in range(69):
            add_action(f"SysengVerificationSample::Verify{index:02}", "ActionUsage")
        for qualified_name in CALLBACK_ELEMENTS:
            add_action(qualified_name, "ActionUsage")
        for index in range(311):
            add_action(f"SysengProductionSample::Action{index:03}", "ActionUsage")

        rows = []

        def row(model, kind="interpreted", scope="SysengProductionSample::route"):
            return {
                "model": model,
                "occurrence": ["SysengSystem__Syseng"],
                "route": "SysengProductionSample::route",
                "site": {"graph": "SysengProductionSample::route", "location": ["nodes", 0], "scope": scope},
                "target": {"path": "src/example.go", "package": "example", "symbol": "(*execution).invoke" if kind == "interpreted" else self.metadata["providerDispatchTargetSymbol"]},
                "table": {"path": "src/example.go", "symbol": "TableExample"},
                "kind": kind,
            }

        production_ids = [action_ids[name] for name in CALLBACK_ELEMENTS]
        regular_ids = [action_ids[f"SysengProductionSample::Action{index:03}"] for index in range(311)]
        rows.extend(row(model) for model in regular_ids)
        rows.extend(row(model) for model in regular_ids[:3])
        for definition, site in CALLBACK_ELEMENTS.items():
            rows.append(row(action_ids[definition], "provider-dispatch", site))
        check_start = "SysengUC08Exercise::CheckScenarioStart"
        rows.append(row(action_ids[check_start], "provider-dispatch", "SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour"))
        self.assertEqual(len(production_ids), 5)
        self.assertEqual(len(rows), 320)
        return graph, rows, action_ids

    def run_audit(self, rows, metadata=None, model_sha256=None):
        output = io.StringIO()
        with redirect_stdout(output):
            result = audit(self.graph, [], rows, self.model_sources, self.root, metadata, model_sha256)
        return result, output.getvalue()

    def test_default_audit_keeps_full_product_gate_open(self):
        result, output = self.run_audit(self.rows)
        self.assertEqual(result, 1)
        self.assertIn("4 production action(s) have no verified Go binding", output)
        self.assertIn("6 provider-dispatch site(s) lack concrete callback bindings", output)

    def test_pr1_mode_passes_only_the_exact_approved_dispositions(self):
        result, output = self.run_audit(self.rows, self.metadata, self.metadata["approvedModelSha256"])
        self.assertEqual(result, 0, output)
        self.assertIn("PR #1 BIND-2 scoped disposition: PASS", output)
        self.assertIn("default full product gate remains open", output)

    def test_pr1_mode_rejects_new_missing_or_stale_evidence(self):
        extra_missing = [row for row in self.rows if row["model"] != self.action_ids["SysengProductionSample::Action310"]]
        result, output = self.run_audit(extra_missing, self.metadata, self.metadata["approvedModelSha256"])
        self.assertEqual(result, 1)
        self.assertIn("Production action gaps differ", output)

        stale = [*self.rows, {**self.rows[0], "model": "stale-action-id"}]
        result, output = self.run_audit(stale, self.metadata, self.metadata["approvedModelSha256"])
        self.assertEqual(result, 1)
        self.assertIn("stale model action ID", output)

        wrong_callback = [dict(row) for row in self.rows]
        site = "SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs"
        for row in wrong_callback:
            if row["site"]["scope"] == site:
                row["model"] = self.action_ids["SysengUC08Exercise::CheckExercisePrerequisite"]
                break
        result, output = self.run_audit(wrong_callback, self.metadata, self.metadata["approvedModelSha256"])
        self.assertEqual(result, 1)
        self.assertIn("modeled callback elements differ", output)

    def test_pr1_mode_rejects_an_unapproved_model_digest(self):
        result, output = self.run_audit(self.rows, self.metadata, "unapproved-model-sha")
        self.assertEqual(result, 1)
        self.assertIn("current model SHA-256 differs", output)


if __name__ == "__main__":
    unittest.main()
