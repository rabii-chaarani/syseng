"""Execute UC03 Stage 5.1 branches and inspect each invocation's reply."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2]
FIELDS = ("folders", "modules", "internalParts", "interfaces", "dependencies")
LABELS = dict(zip(FIELDS, ("folders", "modules", "internal parts", "interfaces", "dependencies")))
MODEL_MEMBERS = (("src", "tests"), ("Core",), ("Worker",), (), ("Base",))
REPOSITORY_MODULES = ("Legacy",)
ACTIONS = {"checkReadability", "resolveSelection", "assessCategories", "returnStructure",
           "reportUnreadable", "reportSelection", "reportCategories", "identify",
           "acceptSelection", "returnFailure", "checkMemberships", "reply"}


def component(key, incomplete=(), missing=()):
    fields = {}
    for field, entries in zip(FIELDS, MODEL_MEMBERS):
        fields[field] = obj("CategoryEvidence", complete=str(field not in incomplete and field not in missing).lower(),
                            entries=strings(() if field in missing else entries))
    return obj("ComponentEvidence", selectionKey=json.dumps(key), **fields)


def submitted(*components, readable=True):
    return obj("SubmittedModel", readable=str(readable).lower(), components=seq(components))


def check(mode):
    healthy = component("Core")
    mixed = submitted(component("Core", ("folders",), missing=("dependencies",)))
    fixed = submitted(component("Other", missing=("folders",)), healthy)
    both = submitted(healthy, component("Core"))
    calls = []

    def call(model, selection="Core", reason=None, unresolved=()):
        calls.append((model, selection, reason, unresolved))

    call(submitted(healthy, readable=False), reason="unreadable model")
    call(fixed, "Unknown", "no matching component")
    call(fixed)  # Selection-only correction.
    call(both, reason="multiple matching components")
    call(fixed)  # Model-only correction.
    for field in FIELDS:
        call(submitted(component("Core", (field,))), reason="unresolved categories",
             unresolved=(LABELS[field],))
    call(mixed, reason="unresolved categories", unresolved=("folders", "dependencies"))
    # Folders still partial, modules newly unresolved, dependencies now resolved.
    call(submitted(component("Core", ("folders", "modules"))), reason="unresolved categories",
         unresolved=("folders", "modules"))

    declarations, body, expected, paths = [], [], {}, []
    for i, (model, selection, reason, unresolved) in enumerate(calls):
        label = f"call{i}"
        body.append(f"""then action {label} : GenerateComponentStructureWorkflow {{
            in item :>> modelInput = {model};
            in attribute :>> selectionKey = {json.dumps(selection)};
            in attribute :>> intendedUse = StructureUse::{mode};
        }}""")
        assignments = []

        def observe(name, kind, expression, value):
            pin = f"{name}{i}"
            declarations.append(f"out attribute {pin} : {kind};")
            assignments.append(f"assign {pin} := {expression};")
            expected[pin] = value

        observe("hasStructure", "Boolean", f"{label}.structure->notEmpty()", reason is None)
        observe("hasFailure", "Boolean", f"{label}.failure->notEmpty()", reason is not None)
        path = ["identify", "checkReadability"]
        if reason != "unreadable model":
            path.append("resolveSelection")
        if reason in (None, "unresolved categories"):
            path.extend(("acceptSelection", "assessCategories", "checkMemberships"))
        if reason:
            selection_failure = reason in ("no matching component", "multiple matching components")
            path.append("reportSelection" if selection_failure else
                        "reportCategories" if unresolved else "reportUnreadable")
            observe("why", "String", f"{label}.failure.reason", reason)
            observe("selection", "String[*]", f"{label}.failure.unresolvedSelection",
                    [selection] if selection_failure else [])
            observe("categories", "String[*]", f"{label}.failure.unresolvedCategories", list(unresolved))
        else:
            path.append("returnStructure")
            observe("correctUse", "Boolean", f"{label}.structure.intendedUse == StructureUse::{mode}", True)
            for field, members in zip(FIELDS, MODEL_MEMBERS):
                observe(field, "String[*]", f"{label}.structure.{field}", list(members))
        path.append("reply" if reason in (None, "unresolved categories") else "returnFailure")
        body.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")
        paths.append(path)

    source = """package UC03Trace {
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import SysengUC03Workflow::*;
        private import SysengUC03Structure::*;
        action exercise {
    """ + "\n".join(declarations + ["first start;"] + body + ["then done;", "}", "}"])
    report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC03Trace::exercise"], source)
    actual = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    for name, value in expected.items():
        observed = actual[name]
        if isinstance(value, list):
            observed = observed if isinstance(observed, list) else [] if observed is None else [observed]
            observed, value = sorted(observed), sorted(value)
        assert observed == value, (mode, name, observed, value)
        if mode == "comparison" and name.startswith("modules"):
            assert observed != list(REPOSITORY_MODULES), (name, observed)
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    for i, path in enumerate(paths):
        section = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        visited = [node for node in section if node in ACTIONS]
        assert visited == path, (mode, i, visited, path)
    print(f"{mode}: {len(calls)} invocation traces passed")


if __name__ == "__main__":
    check("setup")
    check("comparison")
