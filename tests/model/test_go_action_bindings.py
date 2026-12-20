"""Regression checks for action bindings on the pinned generated Go baseline."""

import json
from pathlib import Path
import sys
import unittest


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "planning"))
PLANNING = [
    "SysengSystem__Syseng",
    "SysengSystem__Syseng__broker",
    "SysengBrokerArchitecture__LocalBroker__planning",
]
PLANNING_ROUTE = "SysengDesignAndPlanning__Planning__planningRequest__lifecycle"
PLANNING_SITE = {
    "graph": "SysengDesignAndPlanning::Planning::planningRequest::lifecycle",
    "location": ["vertices", 2, "entry", 0, "body", 0, "body", "graph", "nodes", 1],
    "scope": "SysengUC02Evaluation::PlanningCallEvaluation::evaluating::evaluate::run",
}
RUNTIME = "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"


class GeneratedActionBindingsTest(unittest.TestCase):
    def bindings(self):
        manifest = json.loads((ROOT / ".opensysml-go.json").read_text(encoding="utf-8"))
        self.assertIn("actionBindings", manifest.keys(), "Go manifest lacks actionBindings for the real UC02 lifecycle route")
        return manifest["actionBindings"]

    def test_uc02_state_entry_binds_the_call_site_and_the_action_body(self):
        rows = [row for row in self.bindings()
                if row["occurrence"] == PLANNING and row["route"] == PLANNING_ROUTE
                and row["site"] == PLANNING_SITE]
        actual = {(row["model"], row["table"]["symbol"], row["target"]["symbol"]) for row in rows}
        self.assertEqual(actual, {
            ("SysengUC02Evaluation__PlanningCallEvaluation__evaluating___400__evaluate__run",
             "TableLifecyclePlanningRequest", "(*execution).perform"),
            ("SysengUC02Workflow__GenerateImplementationPlanWorkflow",
             "TableWorkflowGenerateImplementationPlanWorkflow", "(*execution).invoke"),
        })
        self.assertTrue(all(row["kind"] == "interpreted" and row["target"]["package"] == RUNTIME for row in rows))

    def test_provider_hops_and_early_simulation_use_the_pinned_execution_sites(self):
        rows = self.bindings()
        providers = [row for row in rows if row["kind"] == "provider-dispatch"]
        sites = {row["site"]["scope"] for row in providers}
        self.assertEqual(len(providers), len(sites))
        self.assertEqual(sites, {
            "SysengUC01EarlySimulation::RunRequestedEarlySimulation::observeIntent",
            "SysengUC01EarlySimulation::RunRequestedEarlySimulation::selectScenario",
            "SysengUC01EarlySimulation::RunRequestedEarlySimulation::admitExecution",
            "SysengUC01EarlySimulation::RunRequestedEarlySimulation::launchScenario",
            "SysengUC01EarlySimulation::RunRequestedEarlySimulation::observeTerminal",
            "SysengUC01GovernedDraftPreparation::RunGovernedDraftContinuation::evaluateRules",
            "SysengUC01GovernedDraftPreparation::RunGovernedDraftContinuation::prepareEffect",
            "SysengUC01GovernedDraftPreparation::RunGovernedDraftContinuation::readPreparation",
            "SysengUC01GovernedDraftWrite::CommitGovernedDraft::readCommitted",
            "SysengUC01GovernedDraftWrite::CommitGovernedDraft::commit",
            "SysengUC01GovernedValidationRegistration::SettlePreparedDraftRegistration::register",
            "SysengUC01GovernedValidationRegistration::SettlePreparedDraftRegistration::selectRead",
            "SysengUC01GovernedValidationRegistration::SettlePreparedDraftRegistration::readRegistration",
            "SysengUC01GovernedValidationRegistration::SettlePreparedDraftRegistration::identify",
            "SysengUC01GovernedValidationRun::RegisterAndObserveDraftValidation::identifyValidation",
            "SysengUC01GovernedValidationRun::RegisterAndObserveDraftValidation::observe",
            "SysengUC01InitialScheduleCurrent::ReadCurrentFirstNeedsSchedule::read",
            "SysengUC01InitialScheduleOrder::OrderFirstNeedsSchedule::compareAndInitialize",
            "SysengUC01InitialScheduleRecovery::FirstNeedsScheduleRecovery::verifyingRecovery::lookup::observe",
            "SysengUC01InitialScheduleSelection::FirstNeedsScheduleSelection::resolvingSelection::resolve::readPreflight",
            "SysengUC02Save::SaveAndReturn::saveCandidate",
            "SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs",
            "SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour",
            "SysengUC08Workflow::ExerciseScenarioWorkflow::readModel",
            "SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection",
            "SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario",
        })
        self.assertTrue(all(row["target"]["symbol"] == "(*execution).callProvider" for row in providers))
        prefix = "SysengUC01Simulation__RunEarlySimulation"
        self.assertEqual({row["model"][len(prefix):] for row in rows if row["model"].startswith(prefix)},
                         {"", "__executeRequestedSimulation", "__reportScenario", "__clearPrevious"})

    def test_machine_start_executes_root_entry_before_the_initial_vertex(self):
        from go_compiler_action_bindings import machine_sites

        def behavior(name):
            graph = {"initial": 0, "nodes": [{"id": 0, "kind": "action usage", "scope": name}]}
            return [{"body": [{"kind": "block", "body": {"graph": graph}}]}]

        machine = {"machine": 0, "initial": 1, "vertices": [
            {"id": 0, "entry": behavior("rootEntry"), "do": behavior("inactiveRootDo")},
            {"id": 1, "entry": behavior("initialEntry")},
            {"id": 2, "entry": behavior("unreachableEntry")},
        ]}
        self.assertEqual([node["scope"] for _, node in machine_sites(machine)], ["rootEntry", "initialEntry"])


if __name__ == "__main__":
    unittest.main()
