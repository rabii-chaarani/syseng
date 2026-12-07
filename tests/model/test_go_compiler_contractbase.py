"""Keep root and component wire contracts in an acyclic Go package graph."""

from pathlib import Path
import re
import sys
from types import SimpleNamespace
import unittest

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "planning"))

from go_compiler_contracts import Catalog, MODULE
from go_compiler_model import Model


def reference(identity):
    return {"@id": identity}


def item(identity, name, members=()):
    return {"@id": identity, "@type": "ItemDefinition", "qualifiedName": f"Fixture::{name}",
            "ownedMember": [reference(member) for member in members], "sysx:sourceLine": 1}


def field(identity, name, definition):
    return {"@id": identity, "@type": "ItemUsage", "declaredName": name,
            "definition": reference(definition), "sysx:sourceLine": 1}


class ContractBaseCompilerTest(unittest.TestCase):
    def test_shared_root_contract_closure_breaks_component_import_cycle(self):
        elements = [
            item("reply", "Reply", ("reply-call",)),
            field("reply-call", "Call", "workflow-call"),
            item("workflow-call", "WorkflowCall", ("call-draft",)),
            field("call-draft", "Draft", "draft"),
            item("draft", "Draft", ("draft-role", "draft-part")),
            field("draft-role", "Role", "caller-role"),
            field("draft-part", "Part", "model-part"),
            {"@id": "caller-role", "@type": "EnumerationDefinition", "qualifiedName": "Fixture::CallerRole",
             "member": [reference("engineer")]},
            {"@id": "engineer", "@type": "EnumerationUsage", "declaredName": "engineer"},
            {"@id": "engineer-call", "@type": "ItemDefinition", "qualifiedName": "Fixture::EngineerCall",
             "isAbstract": True, "sysx:sourceLine": 1},
            {"@id": "workflow-call-subclass", "@type": "Subclassification",
             "general": reference("engineer-call")},
            item("model-part", "ModelPart"),
        ]
        next(node for node in elements if node["@id"] == "workflow-call")["ownedSubclassification"] = [
            reference("workflow-call-subclass")]
        architecture = [SimpleNamespace(path=("System",), ports=()),
                        SimpleNamespace(path=("System", "broker"), ports=())]
        catalog = Catalog(Model(elements), architecture, {}, ())
        # Fix the ownership fixture at the same boundary as the selected canonical owners.
        catalog.owners = {
            "reply": ("System",), "workflow-call": ("System", "broker"),
            "draft": ("System",), "caller-role": ("System",), "model-part": ("System",),
            "engineer-call": ("System",),
        }
        catalog.symbols = {
            "reply": "Reply", "workflow-call": "WorkflowCall", "draft": "Draft",
            "caller-role": "CallerRole", "model-part": "ModelPart", "engineer-call": "EngineerCall",
        }

        outputs = dict(catalog.render("fixture"))
        paths = {"/".join(path): source for path, source in outputs.items()}
        dependencies = {}
        for path, source in paths.items():
            package_path = path.removesuffix("/types.gen.go")
            package_import = MODULE + "/" + package_path
            dependencies[package_import] = {
                imported for imported in re.findall(r'^\s*\w+ "([^"]+)"$', source, re.MULTILINE)
                if imported in {MODULE + "/" + candidate.removesuffix("/types.gen.go") for candidate in paths}
            }

        pending = {name: set(imports) for name, imports in dependencies.items()}
        while pending:
            ready = {name for name, imports in pending.items() if not imports.intersection(pending)}
            self.assertTrue(ready, f"generated contract package cycle: {pending}")
            for name in ready:
                del pending[name]

        root = paths["src/System/contracts/types.gen.go"]
        broker = paths["src/System/broker/contracts/types.gen.go"]
        base = paths["src/System/internal/contractbase/types.gen.go"]
        for name in ("Draft", "CallerRole", "ModelPart"):
            self.assertIn(f"type {name} = contractbase.{name}", root)
            self.assertIn(f"type {name} ", base)
        self.assertIn("const CallerRoleEngineer CallerRole = contractbase.CallerRoleEngineer", root)
        self.assertIn("type EngineerCall interface", root)
        self.assertIn("func (WorkflowCall) IsEngineerCall() {}", broker)
        self.assertNotIn("type EngineerCall = contractbase.EngineerCall", root)
        self.assertIn('contractbase "github.com/rabii-chaarani/syseng/src/System/internal/contractbase"', broker)
        self.assertNotIn('"github.com/rabii-chaarani/syseng/src/System/contracts"', broker)


if __name__ == "__main__":
    unittest.main()
