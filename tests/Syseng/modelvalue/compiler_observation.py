"""Serialize production compiler output for assertions in the Go test."""

import json
import os
from pathlib import Path
import sys
from types import SimpleNamespace

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "planning"))

from go_compiler_expressions import expression_source
from go_compiler_model import export_model, refs


source = Path(sys.argv[1]).resolve()
snapshot = export_model(os.environ.get("SYSML", "sysml"), source.parent, [source])
definition = snapshot.named("ExpressionFixture::EntryPoint", {"CalculationDefinition"})
computed, = (member for member in snapshot.members(definition) if member.get("declaredName") == "computed")
identity, = refs(computed, "value")
code = expression_source(snapshot, SimpleNamespace(expressions={identity}), [identity])
print(json.dumps({"identity": identity, "source": code}))
