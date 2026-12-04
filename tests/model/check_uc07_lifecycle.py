"""Observe coexisting UC07 invocation states and replies after both launch orders."""

import json
import re

from check_uc01_workflow import invoke
from check_uc07_workflow import ROOT, review_cases


def check(reverse, trace_entry):
    cases = list(review_cases())
    if reverse:
        cases.reverse()
    parts, outputs, observations, sends = [], [], [], []
    expected, expected_order = {}, []
    flags = ["-trace", "-schedule", "declared"]
    for name, evidence, pins, path in cases:
        life = f"state life : ReviewInvocation {{ ref item :>> boundSelection = {evidence}; }}"
        if trace_entry:
            # OpenSysML traces entry work when it runs within the observing action.
            parts.append(f"""part {name} {{ exhibit state harness {{
                entry; then ready; state ready;
                transition launch first ready accept Launch then life;
                {life}
            }} }}""")
            sends.append(f"then send new Launch() to {name};")
        else:
            parts.append(f"part {name} {{ exhibit {life} }}")
        flags.extend(["-instantiate", "Fixture::" + name])
        terminal = "blockerReported" if name == "unreadable" else "reviewPresented"
        expected_order.extend(["reviewing", *path, "completedWorkflow", "retainReply", terminal])
        if trace_entry:
            continue
        for pin, (kind, expression, wanted) in pins.items():
            label = name + "_" + pin
            outputs.append(f"out attribute {label} : {kind};")
            value = expression.replace("run.", f"{name}.life.reply.")
            observations.append(f"assign {label} := {value};")
            expected[label] = wanted

    source = "\n".join(["package Fixture {", "private import ScalarValues::*;",
        "private import SequenceFunctions::*;", "private import SysengUC07Lifecycle::*;",
        "private import SysengUC07Workflow::*;", "item def Launch;", *parts,
        "action inspectAll {", *outputs, "first start;", *sends,
        "then accept after 1 [SI::s]; then action inspect {", *observations, "} then done; } }"])
    flags.extend(["-action", "Fixture::inspectAll", "-advance", "2"])
    report, = invoke("sysml", [ROOT / "model"], flags, source)
    observed_order = []
    tracked = set(expected_order)
    for line in report["lines"]:
        assert "choice step" not in line, line
        if "enter: reviewing (entry action)" in line:
            observed_order.append("reviewing")
        elif line.endswith("stmt assign reply"):
            observed_order.append("retainReply")
        elif "no active tokens" in line and observed_order and observed_order[-1] in {"reportBlocker", "presentReview"}:
            observed_order.append("completedWorkflow")
        else:
            nodes = re.findall(r"token \d+@(\w+)|transition: reviewing -> (\w+)", line)
            observed_order.extend(a or b for a, b in nodes if (a or b) in tracked)
    if trace_entry:
        assert observed_order == expected_order, (observed_order, expected_order)
    for pin in report["values"] or []:
        if pin["name"] in expected:
            wanted = expected.pop(pin["name"])
            value = json.loads(pin["value"])
            if isinstance(wanted, list):
                value = value if isinstance(value, list) else [] if value is None else [value]
                value, wanted = sorted(value), sorted(wanted)
            assert value == wanted, (pin["name"], value, wanted)
    assert not expected, expected.keys()
    check_type = "state and action traces" if trace_entry else "retained replies"
    print(f"{len(cases)} {check_type} passed in {'reverse' if reverse else 'forward'} order")


if __name__ == "__main__":
    for reverse in (False, True):
        check(reverse, trace_entry=True)
        check(reverse, trace_entry=False)
