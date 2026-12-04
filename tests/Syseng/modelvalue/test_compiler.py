"""Differential check of generated functions over a non-UC model."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from types import SimpleNamespace
import unittest

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "planning"))

from go_compiler_expressions import expression_source
from go_compiler_model import command, export_model, refs


MODEL = """
package ExpressionFixture {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    item def Label {
        attribute tag : String default = "tag";
        attribute weight : Integer;
    }
    item def Note :> Label {
        attribute :>> tag default = "note";
    }

    calc def AddAscending {
        in values : Integer[0..*] ordered nonunique;
        return result : Integer = if values->isEmpty() ? 0 else
            values#(1) + AddAscending(values->select {
                in candidate : Integer;
                candidate > values#(1)
            });
    }

    calc def Mark {
        in additional : Integer default = 0;
        in totalWeight : Integer default = 5;
        item firstNote : Note = new Note(weight = 2);
        item secondNote : Note = new Note("note", 3);
        attribute weights : Integer[0..*] ordered nonunique = (firstNote, secondNote).weight;
        attribute score : Integer = AddAscending(weights);
        return completed : String = if score + additional == totalWeight and firstNote istype Label and
            firstNote != secondNote and ((firstNote, secondNote) as Note)->size() == 2
            ? firstNote.tag + secondNote.tag else "invalid";
    }

    calc def EntryPoint {
        return computed : String = Mark(totalWeight = 5);
    }
}
"""


class ExpressionCompilerTest(unittest.TestCase):
    def test_generated_go_matches_native_recursive_calculation(self):
        sysml = os.environ.get("SYSML", "sysml")
        go = shutil.which(os.environ.get("GO", "go"))
        self.assertIsNotNone(go, "Go is required for this differential test")
        with TemporaryDirectory(prefix="syseng-go-expression-test-") as temporary:
            directory = Path(temporary)
            source = directory / "model.sysml"
            source.write_text(MODEL, encoding="utf-8")
            output = command(sysml, directory, "-e", "ExpressionFixture::EntryPoint()", source)
            expected, = json.loads(output.split(" = ")[-1].strip())
            self.assertEqual(expected, "notenote")

            snapshot = export_model(sysml, directory, [source])
            definition = snapshot.named("ExpressionFixture::EntryPoint", {"CalculationDefinition"})
            computed, = (member for member in snapshot.members(definition)
                         if member.get("declaredName") == "computed")
            identity, = refs(computed, "value")
            code = expression_source(snapshot, SimpleNamespace(expressions={identity}), [identity])
            declarations = directory / "expressions.go"
            declarations.write_text(
                'package generated\n\nimport "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"\n\n'
                + code,
                encoding="utf-8",
            )
            test = directory / "expressions_test.go"
            test.write_text(
                'package generated\n\nimport "testing"\n\n'
                'func TestNativeParity(t *testing.T) {\n'
                f'  got, err := modelExpressions[{json.dumps(identity)}](nil)\n'
                f'  if err != nil || got != {json.dumps(expected)} {{\n'
                '    t.Fatalf("generated calculation got %v, %v", got, err)\n'
                '  }\n}\n',
                encoding="utf-8",
            )
            env = os.environ.copy()
            env.update({"CGO_ENABLED": "0", "PATH": ""})
            subprocess.run([go, "test", "-count=1", declarations, test], cwd=ROOT, env=env, check=True)


if __name__ == "__main__":
    unittest.main()
