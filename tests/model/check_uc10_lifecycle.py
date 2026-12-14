"""Run UC10 state-machine instances together and inspect their retained replies."""
import re
from collections import Counter

from check_uc01_workflow import invoke
from check_uc10_workflow import ROOT, STEPS, obj, scenario_inputs


def check(cases, schedule, *, overlapping):
    parts, flags, outcomes, inspections = [], [], [], []
    expected_paths = []
    machines = []
    exhibit = "" if overlapping else "exhibit "
    for index, scenario in enumerate(cases):
        bindings, reply, steps, _ = scenario_inputs(index, **scenario)
        name = f"attempt{index}"
        parts.append(f"""part {name} {{
            {exhibit}state life : VerificationAttemptLifecycle {{
                ref :>> invocation = {obj("VerificationInvocation", **bindings)};
            }}
        }}""")
        flags.extend(["-instantiate", "Fixture::" + name])
        machines.extend(["-state", f"Fixture::{name}::life Fixture::{name}"])
        outcomes.append(reply["verdict"].split("::")[-1])
        inspections.append(" and ".join(f"{name}.life.reply.{field} == {value}"
                                        for field, value in reply.items()))
        expected_paths.append(steps)
    expression = " and ".join(inspections)
    source = f"""package Fixture {{
        private import ScalarValues::*;
        private import SysengUC10Evidence::*;
        private import SysengUC10Attempt::*;
        private import SysengUC10Lifecycle::*;
        {" ".join(parts)}
        action observe {{
            out attribute firstRead : Boolean;
            out attribute laterRead : Boolean;
            first start;
            then accept after 1 [SI::s];
            then action inspect {{ assign firstRead := {expression}; }}
            then accept after 1 [SI::s];
            then action inspectAgain {{ assign laterRead := {expression}; }}
            then done;
        }}
    }}"""
    if overlapping:
        # Explicit executors enter Verifying together on the shared simulation clock.
        # Their local storage is exposed in the state reports. Exhibited instances
        # below expose the same storage to the observer action through the part.
        source = source[:source.index("        action observe")] + """
            action observe { first start; then accept after 2 [SI::s]; then done; }
        }"""
        flags.extend(machines)
    report, *states = invoke("sysml", [ROOT / "model"], ["-trace", "-schedule", schedule, *flags,
                             "-action", "Fixture::observe", "-advance", "3"], source)
    if not overlapping:
        pins = {pin["name"]: pin["value"] for pin in report["values"]}
        assert pins["firstRead"] == pins["laterRead"] == "true", pins
        return

    lines = report["lines"]
    first_move = next(i for i, line in enumerate(lines) if line.startswith("[trace] transition:"))
    assert lines[:first_move].count("[trace] enter: verifying") == len(cases)
    moves = [m.groups() for line in lines if (m := re.match(r"\[trace\] transition: (\w+) -> (\w+)", line))]
    assert Counter(moves) == Counter(("verifying", end) for end in outcomes), moves

    retained = {}
    start_marker = "[trace] enter action node: state behavior evaluate"
    end_marker = "[trace] leave action node: state behavior evaluate"
    assert lines.count(start_marker) == lines.count(end_marker) == len(cases)
    for begin in (i for i, line in enumerate(lines) if line == start_marker):
        end = lines.index(end_marker, begin)
        execution = "\n".join(lines[begin:end])
        index = int(re.search(r'eval chain behaviour -> "behaviour(\d+)"', execution)[1])
        assert index not in retained
        steps = [node for node in re.findall(r"token \d+@(\w+)", execution) if node in STEPS]
        assert steps == expected_paths[index], (index, steps, expected_paths[index])
        # The outer do action retains the exact reply after the workflow returns.
        retention = re.search(r"stmt assign reply\n\[trace\]\s+eval chain reply -> instance#(\d+)$", execution)
        assert retention, execution[-400:]
        retained[index] = f"Instance(ID: {retention[1]})"
        transition = next(line for line in lines[end:] if line.startswith("[trace] transition:"))
        assert transition == f"[trace] transition: verifying -> {outcomes[index]}"
    assert len(set(retained.values())) == len(cases)
    assert len(states) == len(cases)
    for state in states:
        index = int(re.search(r"attempt(\d+)::life", state["subject"])[1])
        pins = {pin["name"]: pin["value"] for pin in state["values"]}
        assert (pins["state"], pins["reply"]) == (outcomes[index], retained[index]), pins
    print(f"{schedule}: {len(cases)} overlapping attempts passed")


if __name__ == "__main__":
    cases = [dict(ending="early"), dict(ending="early", grade="failed"),
             dict(lost="build lost at launch"), dict(attribution="other"), dict(attribution="absent"),
             dict(grade="inconclusive"), dict(ending="early", grade="inconclusive"),
             dict(missing="missing link"), {}]
    check(cases, "declared", overlapping=False)
    print(f"{len(cases)} complete replies checked twice on independent exhibited instances")
    for schedule in ("declared", "reverse"):
        check(cases, schedule, overlapping=True)
