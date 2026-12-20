"""Keep concrete models of abstract port payloads in generated contracts."""

import os
from pathlib import Path
from tempfile import TemporaryDirectory
from types import SimpleNamespace
import sys
import unittest

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "planning"))

from go_compiler_contracts import Catalog, Package
from go_compiler_emit import contract_factory
from go_compiler_model import Model, discover, export_model


def reference(identity):
    return {"@id": identity}


class WirePayloadCompilerTest(unittest.TestCase):
    def test_variant_below_concrete_request_keeps_inherited_fields(self):
        source = """
        package Fixture {
            private import ScalarValues::*;
            abstract item def Request;
            item def Submit :> Request { attribute nameText : String; }
            item def BatchSubmit :> Submit { attribute entries : String[*]; }
            item def Unrelated;
            port def Wire { in item request : Request; }
            part def Assembly { port server : Wire; }
        }
        """
        with TemporaryDirectory() as directory:
            root = Path(directory)
            fixture = root / "fixture.sysml"
            fixture.write_text(source, encoding="utf-8")
            model = export_model(os.environ.get("SYSML", "sysml"), root, [fixture])
        catalog = Catalog(model, discover(model, "Fixture::Assembly"), {}, [])
        contracts = "\n".join(text for _, text in catalog.render("fixture"))
        self.assertIn("func (BatchSubmit) IsRequest() {}", contracts)
        self.assertIn('return "Fixture::BatchSubmit"', contracts)
        fields = contracts.split("type BatchSubmit struct {", 1)[1].split("}", 1)[0]
        self.assertIn("NameText string", fields)
        self.assertIn("Entries modelvalue.List[string]", fields)
        self.assertNotIn("Unrelated", contracts)

    def test_concrete_request_and_reply_subtypes_are_generated(self):
        elements = [
            {"@id": "port", "@type": "PortUsage", "definition": reference("wire")},
            {"@id": "wire", "@type": "PortDefinition", "qualifiedName": "Fixture::Wire",
             "ownedMember": [reference("request-field"), reference("reply-field")]},
            {"@id": "request-field", "@type": "ItemUsage", "declaredName": "request",
             "direction": "in", "definition": reference("request"), "sysx:sourceLine": 1},
            {"@id": "reply-field", "@type": "ItemUsage", "declaredName": "reply",
             "direction": "out", "definition": reference("reply"), "sysx:sourceLine": 1},
            {"@id": "request", "@type": "ItemDefinition", "qualifiedName": "Fixture::Request",
             "isAbstract": True, "sysx:sourceLine": 1},
            {"@id": "reply", "@type": "ItemDefinition", "qualifiedName": "Fixture::Reply",
             "isAbstract": True, "sysx:sourceLine": 1},
            {"@id": "request-subtype", "@type": "ItemDefinition",
             "qualifiedName": "Fixture::SubmitRequest", "sysx:sourceLine": 1,
             "ownedSubclassification": [reference("request-generalization")]},
            {"@id": "request-generalization", "@type": "Subclassification",
             "general": reference("request")},
            {"@id": "reply-subtype", "@type": "ItemDefinition",
             "qualifiedName": "Fixture::SubmittedReply", "sysx:sourceLine": 1,
             "ownedSubclassification": [reference("reply-generalization")]},
            {"@id": "reply-generalization", "@type": "Subclassification",
             "general": reference("reply")},
            {"@id": "port-request", "@type": "ItemDefinition",
             "qualifiedName": "Fixture::PortRequest", "sysx:sourceLine": 1,
             "ownedSubclassification": [reference("port-request-generalization")]},
            {"@id": "port-request-generalization", "@type": "Subclassification",
             "general": reference("request")},
            {"@id": "port-reply", "@type": "ItemDefinition",
             "qualifiedName": "Fixture::PortReply", "sysx:sourceLine": 1,
             "ownedSubclassification": [reference("port-reply-generalization")]},
            {"@id": "port-reply-generalization", "@type": "Subclassification",
             "general": reference("reply")},
        ]
        model = Model(elements)
        architecture = (
            SimpleNamespace(path=("System", "cli"), ports=("port",)),
            SimpleNamespace(path=("System", "broker"), ports=()),
        )

        catalog = Catalog(model, architecture,
                          {("System", "broker"): {"types": ["Fixture::SubmitRequest",
                                                              "Fixture::SubmittedReply"]}}, [])

        self.assertIn("port-request", catalog.symbols)
        self.assertIn("port-reply", catalog.symbols)
        self.assertIn(("System", "cli"), catalog.users["port-request"])
        self.assertIn(("System", "cli"), catalog.users["request-subtype"])
        self.assertEqual(catalog.owners["request-subtype"], ("System", "broker"))
        self.assertEqual(catalog.owners["reply-subtype"], ("System", "broker"))
        factory = contract_factory(model, catalog,
                                   Package(("System", "cli", "contracts"), "contracts", "fixture"),
                                   architecture[0])
        self.assertIn('case "Fixture::PortRequest":', factory)
        self.assertIn('case "Fixture::PortReply":', factory)
        self.assertIn('case "Fixture::SubmitRequest":', factory)
        generated = dict(catalog.render("fixture"))
        shared = generated[("src", "System", "contracts", "types.gen.go")]
        broker = generated[("src", "System", "broker", "contracts", "types.gen.go")]
        self.assertIn("type PortRequest struct", shared)
        self.assertIn("func (PortRequest) IsRequest() {}", shared)
        self.assertIn("type PortReply struct", shared)
        self.assertIn("func (PortReply) IsReply() {}", shared)
        self.assertIn("type SubmitRequest struct", broker)
        self.assertIn("func (SubmitRequest) IsRequest() {}", broker)
        self.assertIn("type SubmittedReply struct", broker)
        self.assertIn("func (SubmittedReply) IsReply() {}", broker)


if __name__ == "__main__":
    unittest.main()
