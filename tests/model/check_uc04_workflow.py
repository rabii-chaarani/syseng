"""Trace UC04 requests and inspect each scaffold or diagnostic."""
import json
import re

from check_uc01_workflow import invoke
from check_uc02_workflow import ROOT, obj, seq, strings


def submission(components, read=None, layout=None):
    members = [obj("ModelledComponent", componentName=json.dumps(name),
                   owningComponents=strings(owners)) for name, owners in components]
    return obj("ScaffoldSubmission", readDiagnostic=strings([read] if read else []),
               layoutDiagnostic=strings([layout] if layout else []), components=seq(members))


def check():
    design = [("Core", []), ("Worker", ["Core"])]
    moved = [("Service", []), ("Worker", ["Service"])]
    corrected = [("Pipeline", []), ("Stage", ["Pipeline"]), ("Worker", ["Pipeline", "Stage"])]
    success = ["readModel", "determineLayout", "deriveScaffold", "returnScaffold"]
    cases = [
        (submission(design), ["Core", "Core/Worker"], None, success),
        (submission(moved), ["Service", "Service/Worker"], None, success),
        (submission(design, "model cannot be read", "ownership is ambiguous"), [],
         "model cannot be read", ["readModel", "reportReadBlocker"]),
        (submission(moved, layout="owner of Worker is unresolved"), [],
         "owner of Worker is unresolved", ["readModel", "determineLayout", "reportLayoutBlocker"]),
        (submission(corrected), ["Pipeline", "Pipeline/Stage", "Pipeline/Stage/Worker"], None, success),
    ]
    declarations, steps, expected = [], [], {}
    for i, (model, paths, diagnostic, _) in enumerate(cases):
        steps.append(f"then action call{i} : GenerateRepositoryScaffoldWorkflow {{ in item :>> submitted = {model}; }}")
        pins = [
            ("hasScaffold", "Boolean", f"call{i}.scaffold->notEmpty()", bool(paths)),
            ("reason", "String[0..1]", f"call{i}.blocker", diagnostic or []),
            ("count", "Integer", f"call{i}.scaffold.directories->size()", len(paths)),
        ]
        # Check membership independently of the order of directory entries.
        for j, path in enumerate(paths):
            segments = strings(path.split("/"))
            pins.append((f"placement{j}_", "Boolean",
                         f"call{i}.scaffold.directories->exists {{ in d : DirectoryPlacement; d.segments == {segments} }}", True))
        assignments = []
        for name, kind, expression, value in pins:
            declarations.append(f"out attribute {name}{i} : {kind};")
            assignments.append(f"assign {name}{i} := {expression};")
            expected[f"{name}{i}"] = value
        steps.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")
    source = ("package UC04Trace { private import SysengUC04Workflow::*; private import ScalarValues::*; "
              "private import SequenceFunctions::*; private import ControlFunctions::*; action run { "
              + " ".join(declarations + ["first start;"] + steps + ["then done; } }"]))
    inputs = [ROOT / "model" / name for name in (
        "needs", "architecture/system.sysml", "use_cases/UC04.sysml",
        "behaviour/workflows/UC04_workflow.sysml")]
    report, = invoke("sysml", inputs, ["-trace", "-action", "UC04Trace::run"], source)
    actual = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    for key, value in expected.items():
        assert actual[key] == value, (key, actual[key], value)
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    actions = set(success) | {"reportReadBlocker", "reportLayoutBlocker"}
    for i, (_, _, _, path) in enumerate(cases):
        section = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        assert [a for a in section if a in actions] == path, (i, section)
    print(f"{len(cases)} UC04 workflow traces passed")


if __name__ == "__main__":
    check()
