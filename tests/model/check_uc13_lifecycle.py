"""Exercise independent UC13 lifecycle instances and verify their retained replies."""

import json
import re

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings
from check_uc13_workflow import ROOT


def definition(role, name, location, reason):
    return obj("EditEvidence", editRole=json.dumps(role), qualifiedName=json.dumps(name),
               location=json.dumps(location), relevance=json.dumps(reason))


def exercise(order):
    original = definition("parser", "core::parse", "src/core:12", "change syntax")
    moved = definition("parser", "core::parse", "src/new:40", "change syntax")
    renderer = definition("renderer", "text::render", "src/text:3", "render new syntax")
    alternate = definition("renderer", "web::render", "src/web:6", "render new syntax")
    qualified = definition("text renderer", "text::render", "src/text:3", "render new syntax")
    distractor = definition("legacy", "old::parse", "src/old:4", "legacy edits")
    dependent = definition("caller", "ui::render", "src/ui:7", "invoke parser")
    common = [moved, renderer, alternate, qualified, distractor, dependent]
    old_target = "core::parse|src/core:12|change syntax"
    new_target = "core::parse|src/new:40|change syntax"
    cases = {
        "original": (["parser"], [original, distractor, dependent], [old_target], []),
        "relocated": (["parser"], common, [new_target], []),
        "mixed": (["parser", "renderer"], common, [new_target], ["renderer"]),
        "clarified": (["parser", "text renderer"], common,
                      [new_target, "text::render|src/text:3|render new syntax"], []),
        "unspecified": ([], common, [], ["intended edit unspecified"]),
    }
    definitions, parts, pins, observations, expected = [], [], [], [], {}
    flags = ["-trace", "-schedule", "declared"]
    for name in order:
        roles, evidence, targets, gaps = cases[name]
        intent = obj("EditIntent", requiredRoles=strings(roles), openQuestions="()")
        definitions.append(f"""state def Life_{name} :> EditTargetInvocation {{
            ref item :>> intent = {intent};
            ref item :>> evidence = {seq(evidence)};
        }}""")
        parts.append(f"part {name} {{ exhibit state life : Life_{name}; }}")
        flags.extend(["-instantiate", "Fixture::" + name])
        for field, kind, expr, value in [
            ("status", "Boolean", "complete", not gaps),
            ("gaps", "String[*]", "gaps", gaps),
            ("targets", "String[*]", 'targets->collect { in e : EditEvidence; '
             'e.qualifiedName + "|" + e.location + "|" + e.relevance }', targets),
        ]:
            pin = f"{name}_{field}"
            pins.append(f"out attribute {pin} : {kind};")
            observations.append(f"assign {pin} := {name}.life.reply.{expr};")
            expected[pin] = value
    imports = ["package Fixture {", "private import ScalarValues::*;",
        "private import SysengUC13Lifecycle::*;", "private import SysengUC13Evidence::*;",
        "private import ControlFunctions::*;"]
    source = "\n".join([*imports, *definitions, *parts, "action inspectAll {", *pins,
        "first start; then accept after 1 [SI::s]; then action inspect {", *observations,
        "} then done; } }"])
    flags.extend(["-action", "Fixture::inspectAll", "-advance", "2"])
    report, = invoke("sysml", [ROOT / "model"], flags, source)
    state_flags = ["-trace", "-schedule", "declared"]
    for name in order:
        state_flags.extend(["-state", f"Fixture::Life_{name}"])
    # Standalone machines share a clock. Their start traces expose the actions
    # that OpenSysML omits when a part initially exhibits the same machine.
    machines = "\n".join([*imports, *definitions, "}"])
    reports = invoke("sysml", [ROOT / "model"], [*state_flags, "-advance", "2"], machines)
    lines = "\n".join(line for machine in reports for line in machine["lines"])
    path = ["resolve", "matchRoles", "assessUniqueness", "prepareReply"]
    events = []
    for line in lines.splitlines():
        token = re.search(r"token \d+@(\w+)", line)
        if token and token[1] in {*path, "returnComplete", "returnIncomplete"}:
            events.append(token[1])
        elif "stmt assign reply" in line:
            events.append("retainReply")
        elif "transition: " in line:
            events.append(line.split("transition: ")[1])
    expected_events = []
    for name in order:
        incomplete = bool(cases[name][3])
        terminal = "incompleteReply" if incomplete else "completeReply"
        expected_events.extend([*path, "returnIncomplete" if incomplete else "returnComplete",
                                "retainReply", "evaluating -> " + terminal])
    assert events == expected_events, (events, expected_events)
    assert lines.count("Current state: evaluating") == len(order)
    assert "choice step" not in lines
    outputs = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expected}
    for key, wanted in expected.items():
        received = outputs[key]
        if isinstance(wanted, list):
            received = received if isinstance(received, list) else [] if received is None else [received]
            received, wanted = sorted(received), sorted(wanted)
        assert received == wanted, (key, received, wanted)
    print(" -> ".join(order), "passed")


if __name__ == "__main__":
    exercise(["original", "mixed", "relocated", "clarified", "unspecified"])
    exercise(["relocated", "mixed", "original", "unspecified", "clarified"])
