"""Exercise the compiler front end with a model that has no use-case names."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "planning"))

from go_compiler_model import Model, discover, export_model, resolve_connections
from go_compiler_contracts import multiplicity
from go_compiler_graphs import export_behaviors, resolve_expressions
from go_compiler_inventory import inventory
from go_compiler_emit import generate
from go_compiler_tables import component_tables, local_slots


FIXTURE = """
package Fixture {
    private import ScalarValues::*;

    action def Compute {
        in attribute operand : Integer;
        out attribute answer : Integer;
        first start;
        then action calculate { assign answer := operand + 1; }
        then done;
    }

    item def Request;
    state def Activity {
        attribute enabled : Boolean = true;
        entry; then idle;
        state idle;
        transition activate first idle accept request : Request if enabled then active;
        state active;
    }

    port def Delivery {
        in attribute request : Integer;
        out attribute reply : Integer;
    }

    part def Worker {
        port server : Delivery;
        port client : ~Delivery;
        perform action compute : Compute;
        part job { exhibit state phase : Activity; }
    }

    part def SpecializedWorker :> Worker {
        port :>> server : Delivery;
    }

    part def Assembly {
        part west : SpecializedWorker;
        part east : SpecializedWorker;
        connection peer connect west.client to east.server;
    }
}
"""


class LocalSlotMultiplicityTest(unittest.TestCase):
    def test_only_zero_lower_bound_local_slots_become_optional(self):
        features = [
            {"@id": "zeroMany", "@type": "ItemUsage", "declaredName": "zeroMany",
             "sysx:sourceLine": 1, "definition": {"@id": "Effect"},
             "multiplicity": {"@id": "zeroRange"}},
            {"@id": "requiredMany", "@type": "ItemUsage", "declaredName": "requiredMany",
             "sysx:sourceLine": 2, "definition": {"@id": "Effect"},
             "multiplicity": {"@id": "requiredRange"}},
            {"@id": "requiredSingle", "@type": "ItemUsage", "declaredName": "requiredSingle",
             "sysx:sourceLine": 3, "definition": {"@id": "Effect"}},
        ]
        model = Model([
            {"@id": "Effect", "@type": "ItemDefinition", "qualifiedName": "Fixture::Effect"},
            {"@id": "zeroRange", "@type": "MultiplicityRange", "lowerBound": {"@id": "zero"},
             "upperBound": {"@id": "infinity"}},
            {"@id": "zero", "value": 0},
            {"@id": "requiredRange", "@type": "MultiplicityRange", "lowerBound": {"@id": "one"},
             "upperBound": {"@id": "infinity"}},
            {"@id": "one", "value": 1},
            {"@id": "infinity", "@type": "LiteralInfinity"},
            {"@id": "definition", "@type": "StateDefinition",
             "ownedMember": [{"@id": feature["@id"]} for feature in features]},
            *features,
        ])
        declaration = model.elements["definition"]
        rows = local_slots(model, {"scope": "Fixture::State"}, declaration)
        slots = {row["name"]: row for row in rows}

        self.assertTrue(slots["zeroMany"]["optional"])
        self.assertNotIn("optional", slots["requiredMany"])
        self.assertNotIn("optional", slots["requiredSingle"])
        self.assertEqual(multiplicity(model, features[0]), "sequence")
        self.assertEqual(multiplicity(model, features[1]), "nonempty")
        self.assertEqual(multiplicity(model, features[2]), "single")


class ArchitectureDiscoveryTest(unittest.TestCase):
    def test_only_inherited_exports_get_the_longer_deadline(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            model = root / "fixture.sysml"
            model.write_text(FIXTURE, encoding="utf-8")
            for inherited, seconds in ((True, 300), (False, 120)):
                with patch("go_compiler_model.subprocess.run", wraps=subprocess.run) as run:
                    export_model(os.environ.get("SYSML", "sysml"), root, [model], inherited)
                self.assertEqual(run.call_args.kwargs["timeout"], seconds)

    def test_inherited_behaviors_follow_each_component_occurrence(self):
        expected = {"Fixture::Worker::compute", "Fixture::Worker::job::phase"}
        sysml = os.environ.get("SYSML", "sysml")
        with TemporaryDirectory() as directory:
            root = Path(directory)
            model = root / "fixture.sysml"
            for role in ("east", "relocated"):
                model.write_text(FIXTURE.replace(" east", f" {role}"), encoding="utf-8")
                graph = export_model(sysml, root, [model])
                architecture = discover(graph, "Fixture::Assembly")
                self.assertEqual(
                    {c.path: {b.qualified for b in c.behaviors} for c in architecture if c.behaviors},
                    {("Assembly", role): expected, ("Assembly", "west"): expected},
                )
                link, = resolve_connections(graph, architecture)
                self.assertEqual(link.source.component, ("Assembly", "west"))
                self.assertTrue(link.source.conjugated)
                self.assertEqual(link.target.component, ("Assembly", role))
                self.assertFalse(link.target.conjugated)
                self.assertEqual(link.source.definition, link.target.definition)

    def test_action_assignments_and_transition_guards_keep_model_identities(self):
        sysml = os.environ.get("SYSML", "sysml")
        with TemporaryDirectory() as directory:
            root = Path(directory)
            model = root / "fixture.sysml"
            model.write_text(FIXTURE, encoding="utf-8")
            graph = export_model(sysml, root, [model])
            architecture = discover(graph, "Fixture::Assembly")
            behaviors = export_behaviors(sysml, root, [model], graph, architecture)
            sites = resolve_expressions(graph, root, behaviors)
            by_text = {site.text: site for site in sites}
            assignment = by_text["operand + 1"]
            guard = by_text["enabled"]
            self.assertEqual(assignment.role, "value")
            self.assertEqual(graph.elements[assignment.owner]["@type"], "AssignmentActionUsage")
            self.assertEqual(graph.elements[assignment.expression]["operator"], "+")
            self.assertEqual(guard.role, "guard")
            self.assertEqual(graph.elements[guard.owner]["declaredName"], "activate")
            compiled = inventory(graph, root, behaviors, "Fixture::Assembly")
            tables, ids = component_tables(graph, compiled, behaviors, architecture[1])
            state, = tables["machines"].values()
            transition, = state["transitions"]
            self.assertEqual(transition["trigger"]["signalType"], "Fixture::Request")
            self.assertEqual(transition["guard"]["id"], guard.expression)
            self.assertIn(assignment.expression, ids)

            outputs, traces = generate(graph, compiled, behaviors, "fixture")
            owner = ("src", *architecture[1].path)
            self.assertNotIn((*owner, "behavior.gen.go"), outputs)
            workflow = (*owner, "workflow", "workflow_compute.gen.go")
            action = (*owner, "workflow", "action_compute.gen.go")
            lifecycle = (*owner, "lifecycle", "lifecycle_job.gen.go")
            expressions = (*owner, "internal", "expressions", "expressions_compute.gen.go")
            self.assertIn("func RunCompute", outputs[workflow])
            self.assertIn('"calculate"', outputs[action])
            self.assertIn("func NewJob", outputs[lifecycle])
            self.assertIn('"activate"', outputs[lifecycle])
            self.assertIn("type ComputeInput = workflow.ComputeInput", outputs[(*owner, "behavior_api.gen.go")])
            self.assertIn("type Job = lifecycle.Job", outputs[(*owner, "behavior_api.gen.go")])
            expression = next(trace for trace in traces if trace["model"] == assignment.expression
                              and trace["occurrence"] == architecture[1].occurrence)
            self.assertEqual(tuple(expression["path"].split("/")), expressions)
            self.assertIn(f"func {expression['symbol']}(", outputs[expressions])

    def test_selected_owner_has_exact_go_contract_bytes_without_writes(self):
        source = """
package ArtifactFixture {
    private import ScalarValues::*;
    item def Product { attribute count : Integer; }
    port def ProductWire {
        in item command : Product;
        out item result : Product;
    }
    part def Worker { port work : ProductWire; }
    part def System { part selected : Worker; }
}
"""
        sysml = os.environ.get("SYSML", "sysml")
        with TemporaryDirectory() as directory:
            root = Path(directory)
            definition = root / "fixture.sysml"
            definition.write_text(source, encoding="utf-8")
            graph = export_model(sysml, root, [definition])
            subject = "ArtifactFixture::System"
            architecture = discover(graph, subject)
            behavior = export_behaviors(sysml, root, [definition], graph, architecture)
            executable = inventory(graph, root, behavior, subject)
            writing = {"observe": True}
            mutations = []

            def audit(event, arguments):
                if not writing["observe"]:
                    return
                if event == "open" and arguments[2] & (os.O_WRONLY | os.O_RDWR | os.O_CREAT):
                    mutations.append(arguments[0])
                elif event in {"os.mkdir", "os.rename", "os.remove", "os.rmdir"}:
                    mutations.append(arguments)

            sys.addaudithook(audit)
            try:
                outputs, _ = generate(graph, executable, behavior, "independent-fixture")
            finally:
                writing["observe"] = False
            self.assertEqual(mutations, [])
            self.assertEqual({"/".join(path) for path in outputs}, {
                "src/System/selected/contracts/types.gen.go",
            })
            expected = '''// Code generated by the OpenSysML Go compiler. DO NOT EDIT.
// Model SHA-256: independent-fixture

package contracts

// Product represents ArtifactFixture::Product.
type Product struct {
Count int64 `json:"count"`
}
func (Product) ModelType() string { return "ArtifactFixture::Product" }

// ProductWire represents ArtifactFixture::ProductWire.
type ProductWire struct {
Command <-chan Product
Result chan<- Product
}
type ProductWirePeer struct {
Command chan<- Product
Result <-chan Product
}
'''
            contract = ("src", "System", "selected", "contracts", "types.gen.go")
            self.assertEqual(outputs[contract].encode(), expected.encode())
            if os.environ.get("SYSENG_GO_CANDIDATE"):
                self.check_source_reply(root, "/".join(contract), outputs[contract], expected)

    def check_source_reply(self, directory, path, source, expected):
        candidate = Path(os.environ["SYSENG_GO_CANDIDATE"])
        manifest = json.loads((candidate / ".opensysml-go.json").read_text(encoding="utf-8"))
        case = next(case for case in manifest["verification"] if case["id"] == "VC-UC05-01")
        component = "github.com/rabii-chaarani/syseng/src/" + "/".join(case["owner"])
        fixture = directory / "source_reply_test.go"
        fixture.write_text(f'''package artifact_test
import (
    "context"
    "testing"
    component "{component}"
    "{component}/contracts"
    broker "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)
func TestSelectedGoSource(t *testing.T) {{
    const path = {json.dumps(path)}
    emission := contracts.SourceEmission{{
        Files: []broker.SourceFile{{{{Path: path, Contents: {json.dumps(source)}}}}},
    }}
    request := contracts.SourceRequest{{
        ModelReadable: true, LanguageUsable: true, TargetLanguage: "Go",
        Parts: []contracts.PartEvidence{{{{
            PartName: "selected", BehaviourAndDependenciesSpecified: true, FullFileKeys: []string{{path}},
        }}}},
    }}
    output, trace, err := component.RunGenerateSourceCodeWorkflow(context.Background(),
        component.GenerateSourceCodeWorkflowInput{{Request: request, Emission: &emission}}, nil)
    if err != nil || output.ExecutionFault != nil || output.Reply == nil ||
        len(output.Reply.ReturnedFiles) != 1 || output.Reply.ReturnedFiles[0] != path {{
        t.Fatalf("selected artifacts: %+v, %v, trace %v", output, err, trace)
    }}
    if len(output.Files) != 1 || output.Files[0].Path != path || output.Files[0].Contents != {json.dumps(expected)} {{
        t.Fatalf("selected source files differ from the independent expectation: %+v", output.Files)
    }}
}}
''', encoding="utf-8")
        environment = {**os.environ, "PATH": os.defpath, "GOTOOLCHAIN": "local", "GOWORK": "off"}
        completed = subprocess.run([os.environ["GO"], "test", str(fixture)], cwd=candidate, env=environment,
                                   capture_output=True, text=True, timeout=120)
        self.assertEqual(completed.returncode, 0, completed.stdout + completed.stderr)

    @unittest.skipUnless(os.environ.get("GO"), "set GO to the pinned Go executable")
    def test_removed_ledger_and_moved_component_generate_executable_go(self):
        here = Path(__file__).resolve().parents[2]
        sysml = os.environ.get("SYSML", "sysml")
        with TemporaryDirectory() as directory:
            root = Path(directory)
            model = root / "fixture.sysml"
            model.write_text(FIXTURE.replace(" east", " relocated"), encoding="utf-8")
            graph = export_model(sysml, root, [model])
            architecture = discover(graph, "Fixture::Assembly")
            behaviors = export_behaviors(sysml, root, [model], graph, architecture)
            scope = inventory(graph, root, behaviors, "Fixture::Assembly")
            outputs, _ = generate(graph, scope, behaviors, "fixture")
            self.assertIn(("src", "Assembly", "relocated", "workflow", "workflow_compute.gen.go"), outputs)
            self.assertNotIn(("src", "Assembly", "east", "workflow", "workflow_compute.gen.go"), outputs)
            self.assertFalse((root / "planning" / "task-ledger").exists())
            shutil.copy2(here / "go.mod", root / "go.mod")
            for entry in ("modelruntime", "modelvalue"):
                path = Path("src") / "Syseng" / entry
                shutil.copytree(here / path, root / path)
            for name, source in outputs.items():
                target = root.joinpath(*name)
                target.parent.mkdir(parents=True, exist_ok=True)
                target.write_text(source, encoding="utf-8")
            (root / "fixture_test.go").write_text('''package fixture_test
import (
    "context"
    "testing"
    "github.com/rabii-chaarani/syseng/src/Assembly/relocated"
    "github.com/rabii-chaarani/syseng/src/Assembly/contracts"
)
func TestModel(t *testing.T) {
    ctx := context.Background()
    output, _, err := relocated.RunCompute(ctx, relocated.ComputeInput{Operand: 41}, nil)
    if err != nil || output.Answer != 42 { t.Fatalf("workflow: %+v, %v", output, err) }
    job, err := relocated.NewJob(nil, nil)
    if err != nil { t.Fatal(err) }
    start, err := job.Start(ctx)
    if err != nil || start.State != "idle" { t.Fatalf("initial: %+v, %v", start, err) }
    end, err := job.SendRequest(ctx, contracts.Request{})
    if err != nil || end.State != "active" { t.Fatalf("transition: %+v, %v", end, err) }
}
''', encoding="utf-8")
            environment = {**os.environ, "PATH": os.defpath, "GOTOOLCHAIN": "local", "GOWORK": "off"}
            completed = subprocess.run([os.environ["GO"], "test", "./..."], cwd=root, env=environment,
                                       capture_output=True, text=True, timeout=120)
            self.assertEqual(completed.returncode, 0, completed.stdout + completed.stderr)


if __name__ == "__main__":
    unittest.main()
