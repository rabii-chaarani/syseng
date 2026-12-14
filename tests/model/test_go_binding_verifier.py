"""Exercise regenerated Go action-binding evidence and publication mutations."""

from copy import deepcopy
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
from contextlib import ExitStack
from unittest.mock import patch


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "planning"))
import go_compiler_binding_check as verifier


REVISION = "76373458a3dc008d611fbe2759c23c0aeb9221a3e33438c53d1f54bacfab9d63"
OBSERVATIONS = [{"site": "SysengUC02Save::SaveAndReturn::saveCandidate"}]
PROVIDER_SITES = {
    "SysengUC02Save::SaveAndReturn::saveCandidate",
    "SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs",
    "SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour",
    "SysengUC08Workflow::ExerciseScenarioWorkflow::readModel",
    "SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection",
    "SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario",
}
TABLE_PATH = "src/Syseng/broker/planning/lifecycle/lifecycle_planning_request.gen.go"
PROGRAM_PATH = "src/Syseng/broker/planning/behavior_program.gen.go"
API_PATH = "src/Syseng/broker/planning/behavior_api.gen.go"
TABLE_SYMBOL = "TableLifecyclePlanningRequest"
SOURCES = {
    TABLE_PATH: f"package planning\nconst {TABLE_SYMBOL} = \"planning\"\n",
    PROGRAM_PATH: f'''package planning
import (
    "sync"
    "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
    "github.com/rabii-chaarani/syseng/src/Syseng/broker/planning/internal/expressions"
)
const behaviorTables = {TABLE_SYMBOL}
var behaviorProgram = sync.OnceValues(func() (*modelruntime.Program, error) {{
    return modelruntime.Load(behaviorTables, expressions.Table)
}})
func boundProgram(sites []modelruntime.ObservationSites) (*modelruntime.Program, error) {{
    if len(sites) == 0 {{ return behaviorProgram() }}
    return modelruntime.LoadWithObservations(behaviorTables, expressions.Table, sites...)
}}
''',
    API_PATH: '''package planning
func NewPlanningRequest(sites []modelruntime.ObservationSites) (*PlanningRequest, error) {
    program, err := boundProgram(sites)
    if err != nil { return nil, err }
    return lifecycle.NewPlanningRequest(program, nil, nil)
}
''',
}


def make_rows():
    rows = [{
        "model": "SysengUC02Evaluation__PlanningCallEvaluation__evaluating___400__evaluate__run",
        "occurrence": [
            "SysengSystem__Syseng", "SysengSystem__Syseng__broker",
            "SysengBrokerArchitecture__LocalBroker__planning",
        ],
        "route": "SysengDesignAndPlanning__Planning__planningRequest__lifecycle",
        "site": {
            "graph": "SysengDesignAndPlanning::Planning::planningRequest::lifecycle",
            "location": ["vertices", 2, "entry", 0, "body", 0, "body", "graph", "nodes", 1],
            "scope": "SysengUC02Evaluation::PlanningCallEvaluation::evaluating::evaluate::run",
        },
        "table": {"path": TABLE_PATH, "symbol": TABLE_SYMBOL},
        "kind": "interpreted",
        "target": {
            "path": "src/Syseng/modelruntime/run.go",
            "package": verifier.RUNTIME,
            "symbol": "(*execution).perform",
        },
    }]
    for index, site in enumerate(sorted(PROVIDER_SITES)):
        rows.append({
            "model": f"ProviderCall{index}",
            "occurrence": ["SysengSystem__Syseng", "SysengSystem__Syseng__broker",
                           "SysengBrokerArchitecture__LocalBroker__planning"],
            "route": "SysengUC08Workflow__ExerciseScenarioWorkflow",
            "site": {"graph": "SysengUC08Workflow::ExerciseScenarioWorkflow",
                     "location": ["nodes", index], "scope": site},
            "table": {"path": TABLE_PATH, "symbol": TABLE_SYMBOL},
            "kind": "provider-dispatch",
            "target": {
                "path": "src/Syseng/modelruntime/providers.go",
                "package": verifier.RUNTIME,
                "symbol": "(*execution).callProvider",
            },
        })
    return rows


class GoBindingVerifierTest(unittest.TestCase):
    def setUp(self):
        go = os.environ.get("GO") or shutil.which("go")
        if not go:
            self.skipTest("pinned Go executable is unavailable")
        self.go = Path(go).resolve()
        self.gofmt = self.go.with_name("gofmt" + self.go.suffix)
        if not self.gofmt.is_file():
            self.skipTest("pinned gofmt is unavailable")
        self.go_version = subprocess.check_output([self.go, "version"], text=True).strip()
        if "go1.27.4" not in self.go_version:
            self.skipTest("Go 1.27.4 is unavailable")

        self.folder = TemporaryDirectory(prefix="syseng-go-binding-test-")
        self.root = Path(self.folder.name)
        (self.root / "model").mkdir()
        (self.root / "model" / "system_model.sysml").write_text("package fixture;\n")
        (self.root / "planning").mkdir()
        (self.root / "planning" / "go_compiler_bindings.json").write_text(
            json.dumps(OBSERVATIONS), encoding="utf-8",
        )
        shutil.copyfile(ROOT / "go.mod", self.root / "go.mod")
        if (ROOT / "go.sum").is_file():
            shutil.copyfile(ROOT / "go.sum", self.root / "go.sum")
        self.sysml = self.root / "sysml"
        self.sysml.write_text("#!/bin/sh\nprintf 'sysml v0.13.0\\n'\n")
        self.sysml.chmod(0o755)
        self.rows = make_rows()
        self.sources = deepcopy(SOURCES)
        self.traces = []

        for name, source in self.sources.items():
            target = self.root / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source, encoding="utf-8")
        subprocess.run([self.gofmt, "-w", *self.sources], cwd=self.root, check=True)
        self.sources = {name: (self.root / name).read_text(encoding="utf-8")
                        for name in self.sources}
        for relative in verifier.RUNTIME_DIRECTORIES:
            shutil.copytree(ROOT / relative, self.root / relative)

        # The synthetic graph uses the UC08 revision, so keep its exact
        # module inputs and pre-optional-enum codec together.
        fixtures = ROOT / "tests/model/runtime_fixtures"
        shutil.copyfile(fixtures / "before_optional_enum/values.go.txt",
                        self.root / "src/Syseng/modelvalue/values.go")
        for name in ("go.mod", "go.sum"):
            shutil.copyfile(fixtures / "af0_pre_sdk" / name, self.root / name)

        self.manifest = {
            "version": 1,
            "model": REVISION,
            "openSysML": hashlib.sha256(self.sysml.read_bytes()).hexdigest(),
            "go": self.go_version,
            "files": {name: verifier.digest((self.root / name).read_bytes()) for name in self.sources},
            "traces": self.traces,
            "observationBindings": OBSERVATIONS,
            "actionBindings": deepcopy(self.rows),
        }
        self.write_manifest()

    def tearDown(self):
        self.folder.cleanup()

    def write_manifest(self):
        path = self.root / verifier.MANIFEST
        path.write_text(json.dumps(self.manifest), encoding="utf-8")

    def audit(self, *, pr1_baseline=False):
        def generate(model, scope, graphs, revision, observations, *, action_bindings):
            self.assertEqual(revision, REVISION)
            self.assertEqual(observations, OBSERVATIONS)
            action_bindings.extend(deepcopy(self.rows))
            return deepcopy(self.sources), deepcopy(self.traces)

        with ExitStack() as stack:
            stack.enter_context(patch.object(
                verifier, "snapshot_model",
                return_value=(REVISION, [self.root / "model/system_model.sysml"]),
            ))
            stack.enter_context(patch.object(verifier, "export_model", return_value=object()))
            stack.enter_context(patch.object(verifier, "discover", return_value=[]))
            stack.enter_context(patch.object(verifier, "export_behaviors", return_value=[]))
            stack.enter_context(patch.object(verifier, "inventory", return_value=object()))
            stack.enter_context(patch.object(verifier, "generate", side_effect=generate))
            return verifier.audit_go_bindings(self.root, str(self.sysml), str(self.go), pr1_baseline=pr1_baseline)

    def test_regenerated_sources_and_six_provider_dispatch_sites_are_verified(self):
        rows = self.audit()
        self.assertEqual(len(rows), 7)
        self.assertEqual({row["site"]["scope"] for row in rows
                          if row["kind"] == "provider-dispatch"}, PROVIDER_SITES)

    def test_replay_only_stale_duplicate_and_wrong_target_rows_fail(self):
        stale = deepcopy(self.rows)
        stale[0]["site"]["location"][-1] = 9
        duplicate = deepcopy(self.rows) + [deepcopy(self.rows[0])]
        wrong_target = deepcopy(self.rows)
        wrong_target[-1]["target"]["symbol"] = "(*execution).invoke"
        for candidate in ([], stale, duplicate, wrong_target):
            with self.subTest(candidate=candidate):
                self.manifest["actionBindings"] = candidate
                self.write_manifest()
                with self.assertRaisesRegex(ValueError, "action bindings"):
                    self.audit()
                self.manifest["actionBindings"] = deepcopy(self.rows)

    def test_refreshed_hash_does_not_accept_forged_compiler_source(self):
        path = self.root / TABLE_PATH
        path.write_text(path.read_text(encoding="utf-8").replace(TABLE_SYMBOL, "TableForged"),
                        encoding="utf-8")
        self.manifest["files"][TABLE_PATH] = verifier.digest(path.read_bytes())
        self.write_manifest()
        with self.assertRaisesRegex(ValueError, "differs from the compiler"):
            self.audit()

    def test_generated_symlink_is_rejected_even_with_a_matching_hash(self):
        path = self.root / TABLE_PATH
        content = path.read_bytes()
        path.unlink()
        outside = self.root / "copied-source.go"
        outside.write_bytes(content)
        path.symlink_to(outside)
        self.write_manifest()
        with self.assertRaisesRegex(ValueError, "link"):
            self.audit()

    def test_runtime_source_cannot_be_declared_as_publisher_output(self):
        path = self.root / "src/Syseng/modelruntime/run.go"
        self.manifest["files"]["src/Syseng/modelruntime/run.go"] = verifier.digest(path.read_bytes())
        self.write_manifest()
        with self.assertRaisesRegex(ValueError, "production source set"):
            self.audit()

    def test_control_flow_drift_with_the_same_ast_fragments_is_rejected(self):
        path = self.root / "src/Syseng/modelruntime/run.go"
        path.write_text(path.read_text(encoding="utf-8").replace(
            "r.program.table.SiteProviders[site]; required {",
            "r.program.table.SiteProviders[site]; false && required {",
        ), encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "reviewed Go runtime fingerprint"):
            self.audit()

    def test_pr1_requires_the_exact_production_source_tree(self):
        self.assertEqual(len(self.audit(pr1_baseline=True)), 7)
        path = self.root / Path(API_PATH).with_name("extra.go")
        path.write_text("package planning\n", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "PR #1 Go source tree"):
            self.audit(pr1_baseline=True)

    def test_runtime_provider_site_dispatch_is_parsed_from_source(self):
        rows = self.audit()
        self.assertEqual(len(rows), 7)
        path = self.root / "src/Syseng/modelruntime/providers.go"
        path.write_text(path.read_text(encoding="utf-8").replace(
            "callback := r.providers[site]", 'callback := r.providers["wrong"]',
        ), encoding="utf-8")
        runtime = {name: (self.root / name).read_bytes() for name in verifier.RUNTIME_FILES}
        with TemporaryDirectory() as scratch, self.assertRaisesRegex(ValueError, "Runtime dispatch contract"):
            verifier._parse_runtime(self.go, self.root, runtime, Path(scratch))


if __name__ == "__main__":
    unittest.main()
