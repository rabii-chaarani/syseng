"""Trace each UC11 invocation and compare its retained reply after all instances finish."""

import json
import re
from check_uc01_workflow import run_sysml
from check_uc11_workflow import ROOT, compare, observe_reply, scenarios, strings


def check(reverse=False):
    cases = list(scenarios())
    empty_reply = ([], [], [], [], [], [], [])
    cases.extend([(cases[0][0], [], empty_reply), (cases[6][0], [], empty_reply), cases[0]])
    if reverse:
        cases.reverse()

    parts, pins, reads, instances, expected = [], [], [], [], {}
    for i, (state, paths, reply) in enumerate(cases):
        name = f"submission{i}"
        parts.append(f"""part {name} {{ exhibit state life : UC11InvocationLifecycle {{
            in item :>> submittedState = {state};
            in attribute :>> submittedPaths = {strings(paths)};
        }} }}""")
        reads.extend(observe_reply(f"{name}.life.retainedReply", i, reply, pins, expected))
        instances.extend(["-instantiate", f"UC11States::{name}"])

    source = "\n".join(["package UC11States {", "private import ScalarValues::*;",
                        "private import ControlFunctions::*;", "private import SysengUC11Evidence::*;",
                        "private import SysengUC11Lifecycle::*;", *parts, "action inspect {", *pins,
                        "first start; then accept after 1 [SI::s]; then action readReplies {",
                        *reads, "} then done; } }"])
    command = ["sysml", "-no-record-cache", "-warnings-as-errors", "-format", "json",
               "-trace", "-schedule", "declared", *instances, "-action", "UC11States::inspect",
               "-advance", "2", str(ROOT / "model"), "-"]
    result = run_sysml(command, source)
    report = json.loads(result.stdout)
    assert result.returncode == 0 and not report["diagnostics"], (report["errors"], report["diagnostics"])
    check_result, = report["checks"]
    assert check_result["status"] == "holds", check_result
    values = {p["name"]: json.loads(p["value"]) for p in check_result["values"] if p["name"] in expected}
    compare(values, expected)

    trace = "\n".join(report["output"])
    actions = ["resolvePaths", "assessUpdates", "assessRuns", "returnSelections"]
    for i in range(len(cases)):
        end = f"✓ Created instance of UC11States::submission{i}\n"
        entry, trace = trace.split(end, 1)
        terminal = "returnedPartial" if expected[f"partialUpdates{i}"] or expected[f"partialRuns{i}"] else "returnedComplete"
        assert entry.count("enter: evaluating (entry action)") == 1, (i, entry)
        tokens = re.findall(r"token \d+@(\w+)", entry)
        assert [token for token in tokens if token in actions] == actions, (i, tokens)
        assert re.findall(r"transition: (\w+ -> \w+)", entry) == [f"evaluating -> {terminal}"], i
        assert entry.count("stmt assign retainedReply\n") == 1, i
        assert entry.index("stmt assign retainedReply\n") < entry.index(f"transition: evaluating -> {terminal}"), i
        assert "choice step" not in entry, i
    assert "transition:" not in trace and all("transition:" not in line for line in check_result["lines"])
    print(f"{len(cases)} invocation traces passed (reverse={reverse})")


if __name__ == "__main__":
    check()
    check(reverse=True)
