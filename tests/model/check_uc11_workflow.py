"""Exercise UC11 workflow order and compare each request's exact selection and evidence."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2]


def links(pairs):
    return seq(obj("TestLink", testId=json.dumps(test), basis=json.dumps(basis))
               for test, basis in pairs)


def path(name, updates=(), runs=(), update_gaps=(), run_gaps=()):
    return obj("PathTestEvidence", path=json.dumps(name), updateLinks=links(updates),
               runLinks=links(runs), updateGaps=strings(update_gaps), runGaps=strings(run_gaps))


def compare(values, expected):
    for name, wanted in expected.items():
        value = values[name]
        if isinstance(wanted, list):
            value = value if isinstance(value, list) else [] if value is None else [value]
            value, wanted = sorted(value), sorted(wanted)
        assert value == wanted, (name, value, wanted)


def scenarios():
    first = path("removed", [("both", "removed"), ("update", "deleted API")],
                 [("both", "deleted API"), ("run", "removed")])
    extra = path("other", [("both", "other")])
    empty = path("empty")
    states = {
        "A": [first, extra, empty],
        "B": [path("removed", runs=[("new", "replacement")]), empty],
        "U": [path("removed", [("both", "removed")], [("run", "removed")],
                   update_gaps=["missing update evidence"]), empty],
        "R": [path("removed", runs=[("run", "removed")], run_gaps=["run evidence timeout"]), empty],
    }
    # Each row gives independently expected updates, runs, gaps and established empties.
    cases = [
        ("A", ["removed", "other", "empty"], ["both:other", "both:removed", "update:deleted API"],
         ["both:deleted API", "run:removed"], [], [], [], ["empty"], ["empty", "other"]),
        ("B", ["removed", "other", "empty"], [], ["new:replacement"], ["other:path unresolved"],
         [], [], ["empty", "removed"], ["empty"]),
        ("A", ["other"], ["both:other"], [], [], [], [], [], ["other"]),
        ("U", ["removed", "empty"], ["both:removed"], ["run:removed"], [],
         ["removed:missing update evidence"], [], ["empty"], ["empty"]),
        ("R", ["removed", "empty"], [], ["run:removed"], [], [], ["removed:run evidence timeout"],
         ["empty", "removed"], ["empty"]),
        ("U", ["removed", "lost", "empty"], ["both:removed"], ["run:removed"], ["lost:path timeout"],
         ["removed:missing update evidence"], [], ["empty"], ["empty"]),
        ("offline", ["removed"], [], [], ["removed:state unavailable"], [], [], [], []),
        ("B", ["removed"], [], ["new:replacement"], [], [], [], ["removed"], []),
    ]
    for key, paths, updates, runs, missing, ug, rg, ue, re_ in cases:
        failure = obj("ResolutionGap", path='"lost"', reason='"path timeout"')
        state = obj("ChangeEvidence", stateId=json.dumps(key), paths=seq(states.get(key, [])),
                    pathFailures=seq([failure]), unavailableReason='"state unavailable"' if key == "offline" else "()")
        yield state, paths, (updates, runs, missing, ug, rg, ue, re_)


def observe_reply(call, i, expectations, pins, expected):
    updates, runs, missing, ug, rg, ue, re_ = expectations
    assignments = []

    def observe(label, field, value, kind="String[*]"):
        name = f"{label}{i}"
        pins.append(f"out attribute {name} : {kind};")
        assignments.append(f"assign {name} := {call}.{field};")
        expected[name] = value

    for label, field, pairs in [("u", "testsToUpdate", updates), ("r", "testsToRun", runs)]:
        observe(label + "Ids", field + ".testId", sorted({p.split(":")[0] for p in pairs}))
        observe(label, field + '->collect { in t : SelectedTest; t.bases->collect { in b : String; t.testId + ":" + b } }', pairs)
    observe("unresolved", 'unresolvedPaths->collect { in g : ResolutionGap; g.path + ":" + g.reason }', missing)
    for label, field, gaps in [("update", "updateEvidenceGaps", ug), ("run", "runEvidenceGaps", rg)]:
        observe(label + "Gaps", field + "->collect { in p : PathTestEvidence; p." + label +
                'Gaps->collect { in g : String; p.path + ":" + g } }', gaps)
    observe("emptyUpdates", "establishedEmptyUpdates", ue)
    observe("emptyRuns", "establishedEmptyRuns", re_)
    observe("partialUpdates", "updatesIncomplete", bool(missing or ug), "Boolean")
    observe("partialRuns", "runsIncomplete", bool(missing or rg), "Boolean")
    return assignments


def exercise():
    actions = ["resolvePaths", "assessUpdates", "assessRuns", "returnSelections"]
    body, pins, expected = [], [], {}
    cases = list(scenarios())
    for i, (state, paths, expectations) in enumerate(cases):
        call = f"call{i}"
        body.append(f"then action {call} : SelectTestsForChange {{ in item :>> repositoryState = {state}; "
                    f"in attribute :>> changedPaths = {strings(paths)}; }}")
        assignments = observe_reply(call, i, expectations, pins, expected)
        body.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")

    source = """package UC11Trace {
        private import ScalarValues::*;
        private import ControlFunctions::*;
        private import SysengUC11Workflow::*;
        private import SysengUC11Evidence::*;
        action exercise {
    """ + "\n".join(pins + ["first start;"] + body + ["then done;", "}", "}"])
    report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC11Trace::exercise"], source)
    values = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    compare(values, expected)
    # Preserve the observed partial reply and inject one unsupported update.
    corrupted = dict(values, uIds3=["both", "unsupported"], u3=["both:removed", "unsupported:removed"])
    try:
        compare(corrupted, expected)
    except AssertionError as rejection:
        assert rejection.args[0][0] == "uIds3", rejection
    else:
        raise AssertionError("accepted an unsupported update in a partial reply")
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    for i in range(len(cases)):
        section = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        assert [node for node in section if node in actions] == actions, (i, section)
    print(f"{len(cases)} UC11 request traces passed")


if __name__ == "__main__":
    exercise()
