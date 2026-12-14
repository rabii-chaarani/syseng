"""Trace UC06 clarification and evidence paths using independent expected replies."""
import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2]
FIELDS = ("actions", "outcomes", "functions", "gaps")
CONTEXT = (("start", "finish"), ("ready", "closed"), ("open", "close"), ())
PARTIAL = (("start",), ("ready",), (), ("missing function",))
EMPTY = ((), (), (), ("missing behaviour", "missing implementation"))
RELATION = obj("SymptomRelation", observation='"stuck"', expected='"ready"')


def feature(key, context, relations=()):
    return obj("FeatureEvidence", selectionKey=json.dumps(key),
               relations=seq(relations), **dict(zip(FIELDS, map(strings, context))))


def main():
    current = feature("A", CONTEXT, (RELATION,))
    partial = feature("A", PARTIAL, (RELATION,))
    stale = feature("Old", (("old action",), ("old outcome",), ("old function",), ()))
    scenarios = [
        ((), (current,), (), "missing selection", None, False),
        (("unknown",), (current,), (), "no matching feature", None, False),
        (("A",), (current, partial), (), "ambiguous selection", None, False),
        (("A",), (current,), ("stuck",), None, CONTEXT, True),
        (("A",), (current,), ("different",), None, CONTEXT, False),
        (("A",), (current,), (), None, CONTEXT, False),
        (("A",), (partial,), ("stuck",), None, PARTIAL, True),
        (("A",), (partial,), (), None, PARTIAL, False),
        (("A",), (feature("A", EMPTY),), ("stuck",), None, EMPTY, False),
    ]
    declarations, body, expected, paths = [], [], {}, []
    for i, (selection, features, symptoms, reason, context, supported) in enumerate(scenarios):
        label = f"call{i}"
        body.append(f"""then action {label} : InvestigateFeatureWorkflow {{
            in item :>> request = new InvestigationRequest(selection = {strings(selection)}, symptoms = {strings(symptoms)});
            in item :>> features = {seq((stale, *features))};
        }}""")
        values = dict(zip(FIELDS, context or ((),) * 4))
        values.update(clarification=(reason,) if reason else (),
                      observation=("stuck",) if supported else (), expected=("ready",) if supported else ())
        assignments = []
        for field, value in values.items():
            name = f"{field}{i}"
            declarations.append(f"out attribute {name} : String[*];")
            source = "context.comparisons." + field if field in ("observation", "expected") else field
            if field in FIELDS:
                source = "context." + field
            assignments.append(f"assign {name} := {label}.{source};")
            expected[name] = sorted(value)
        body.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")
        terminal = {"missing selection": "reportMissing", "no matching feature": "reportUnmatched",
                    "ambiguous selection": "reportAmbiguous"}
        paths.append(["resolve"] + (["resolveSelection"] if selection else []) +
                     ([terminal[reason], "returnClarification"] if reason else ["selectFeature", "collectContext", "compareSymptoms", "reply", "returnContext"]))
    source = """package UC06Trace {
        private import ScalarValues::*;
        private import SysengUC06Workflow::*;
        private import SysengUC06Evidence::*;
        action exercise {
    """ + "\n".join(declarations + ["first start;"] + body + ["then done;", "}", "}"])
    inputs = [ROOT / "model" / path for path in ("architecture/system.sysml", "needs",
             "use_cases/UC06.sysml", "behaviour/workflows/UC06")]
    report, = invoke("sysml", inputs, ["-trace", "-action", "UC06Trace::exercise"], source)
    pins = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    for name, value in expected.items():
        observed = pins[name]
        actual = observed if isinstance(observed, list) else [] if observed is None else [observed]
        assert sorted(actual) == value, (name, actual, value)
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    actions = set().union(*paths)
    for i, path in enumerate(paths):
        visited = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        assert [node for node in visited if node in actions] == path, (i, visited, path)
    print(f"UC06: {len(paths)} invocation traces passed")


if __name__ == "__main__":
    main()
