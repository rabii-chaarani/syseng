"""Exercise UC12 invocation states and inspect all retained reports after completion."""
import json
import re

from check_uc01_workflow import invoke
from check_uc12_workflow import ROOT, obj, relations, strings


def main():
    states, outputs, reads, expected, terminals = [], [], [], {}, {}
    ab = ("ab", "A", "B")
    bc = ("bc", "B", "C")
    added = [ab]
    paths = [(["A", "B"], ["ab"]), (["A", "B", "C"], ["ab", "bc"])]

    def instance(name, elements, edges, targets, additions, direct, witnesses, missing=(), gaps=()):
        repository = obj("RepositoryEvidence", elements=strings(elements), relations=relations(edges))
        change = obj("SubmittedChange", targets=strings(targets), evidencedElements="()",
                     superseded="()", relations=relations(additions))
        states.append(f"""state def {name}Inputs :> UC12InvocationLifecycle {{
                in item :>> repository = {repository};
                in item :>> change = {change};
            }}""")
        partial = bool(missing or gaps)
        terminals[name] = "partialReported" if partial else "completeReported"

        def observe(field, kind, expr, value):
            pin = f"{name}_{field}"
            outputs.append(f"out attribute {pin} : {kind};")
            reads.append(f"assign {pin} := {name}.life.retained{expr};")
            expected[pin] = value

        observe("single", "Boolean", "->size() == 1", True)
        observe("partial", "Boolean", ".incomplete", partial)
        for field, values in (("direct", direct), ("unresolvedTargets", missing),
                              ("unresolvedRelations", gaps)):
            observe(field, "String[*]", "." + field, list(values))
        observe("effects", "String[*]", ".downstream.effect", [nodes[-1] for nodes, _ in witnesses])
        for i, (nodes, edges) in enumerate(witnesses, 1):
            for field, values in (("nodes", nodes), ("relationIds", edges)):
                observe(f"{field}{i}", "String[*] ordered", f".downstream#({i}).{field}", values)

    elements = ["A", "B", "C"]
    instance("proposal", elements, [bc], ["A"], added, ["A"], paths)
    instance("otherRevision", elements, [], ["A"], added, ["A"], paths[:1])
    instance("emptyScope", elements, [], [], [], [], [])
    instance("unresolvedChange", elements, [bc], ["X"], [], [], [], missing=["X"])
    instance("original", elements, [bc, ("gap", "A", None)], ["A"], added, ["A"], paths, gaps=["gap"])
    instance("clarified", elements, [bc, ("gap", "A", "D")], ["A"], added, ["A"],
             [(["A", "D"], ["gap"]), *paths])

    header = ["package LifeFixture {", "private import ScalarValues::*;",
                        "private import SequenceFunctions::*;", "private import SysengUC12Evidence::*;",
                        "private import SysengUC12Lifecycle::*;"]
    parts = [f"part {name} {{ exhibit state life : {name}Inputs; }}" for name in terminals]
    source = "\n".join([*header, *states, *parts, "action drive {", *outputs,
                        "first start; then accept after 1 [SI::s]; then action inspect {", *reads,
                        "} then done; } }"])
    flags = ["-trace", "-schedule", "declared"]
    for name in terminals:
        flags.extend(["-instantiate", "LifeFixture::" + name])
    flags.extend(["-action", "LifeFixture::drive", "-advance", "2"])
    report, = invoke("sysml", [ROOT], flags, source)
    probe = "\n".join([*header, *states, "}"])
    for name, terminal in terminals.items():
        trace, = invoke("sysml", [ROOT], ["-trace", "-state", f"LifeFixture::{name}Inputs", "-advance", "1"], probe)
        lines = "\n".join(trace["lines"])
        moves = re.findall(r"\[trace\] transition: (\w+) -> (\w+)", lines)
        assert moves == [("assessing", terminal)], (name, moves)
        assert f"Current state: {terminal}" in lines
        order = ["resolve", "bindSubmittedEvidence", "resolveChange", "establishDirectEffects", "assess", "traceDependencies",
                 "returnPartial" if terminal == "partialReported" else "returnComplete", "reply"]
        assert lines.count("stmt assign retained") == 1
        assert lines.index("@reply") < lines.index("stmt assign retained") < lines.index("transition: assessing")
        tokens = re.findall(r"token \d+@(\w+)", lines)
        assert [t for t in tokens if t in order or t in ("returnComplete", "returnPartial")] == order, (name, tokens)
    for pin in report["values"]:
        key = pin["name"]
        if key in expected:
            target = expected.pop(key)
            actual = json.loads(pin["value"])
            if isinstance(target, list) and not isinstance(actual, list):
                actual = [] if actual is None else [actual]
            assert actual == target, (key, actual, target)
    assert not expected, expected
    print(f"{len(terminals)} lifecycle traces passed, including complete and partial empty reports and retained clarification results")


if __name__ == "__main__":
    main()
