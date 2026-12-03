"""Run the UC08 workflow with controlled model access and scenario execution."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, strings

ROOT = Path(__file__).resolve().parents[2]
CHECKS = ["readModel", "resolveSelection", "checkInputs", "checkStartBehaviour"]
REJECTIONS = ["reportUnreadable", "reportSelection", "reportMissingInput", "reportMissingBehaviour"]
REASONS = ["cannot read M", "no scenario S", "missing input speed", "missing start action"]


EXECUTOR_BODY = """
        attribute journal : String[*] ordered nonunique;
        first start;
        then decide;
            if selection.suppliedInputs == "immediateStop" then stopped;
            if selection.suppliedInputs == "empty" then recordEvidence;
            else beginScenario;
        action beginScenario { assign journal := ("begin"); }
        then decide;
            if selection.suppliedInputs == "missingLater" then stopped;
            if selection.suppliedInputs == "fast" then finishScenario;
            else sampleOnce;
        action sampleOnce { assign journal := (journal, "sample"); }
        then decide;
            if selection.suppliedInputs == "timedOut" then stopped;
            else sampleAgain;
        action sampleAgain { assign journal := (journal, "sample"); }
        then finishScenario;
        action finishScenario { assign journal := (journal, "finish"); }
        then recordEvidence;
        action stopped {
            assign stopCause := if selection.suppliedInputs == "missingLater" ? "missing downstream behaviour"
                else if selection.suppliedInputs == "timedOut" ? "timer interrupted execution"
                else "execution interrupted at start";
        }
        then recordEvidence;
        action recordEvidence {
            assign observed := new RunObservations(actionOrder = journal,
                stateChanges = if journal->isEmpty() ? () else ("entered " + scenario + " " + selection.suppliedInputs),
                outputs = if journal->isEmpty() ? () else (selection.modelKey + " " + selection.suppliedInputs));
        }
        then done;
"""


def check():
    executor = "action :>> runScenario {" + EXECUTOR_BODY + "}"
    cases = [
        ("multipleBlockers", [0, 1, 2, 3], "", [], ""),
        ("unreadable", [0], "", [], ""),
        ("unresolved", [1], "", [], ""),
        ("missingInput", [2], "", [], ""),
        ("missingBehaviour", [3], "", [], ""),
        ("fast", [], "fast", ["begin", "finish"], ""),
        ("slow", [], "slow", ["begin", "sample", "sample", "finish"], ""),
        ("missingLater", [], "missingLater", ["begin"], "missing downstream behaviour"),
        ("timedOut", [], "timedOut", ["begin", "sample"], "timer interrupted execution"),
        ("immediateStop", [], "immediateStop", [], "execution interrupted at start"),
    ]
    definitions, expected = [], {}
    # The controlled executor chooses its branch from the inputs bound by the workflow.
    for name, failed, mode, actions, cause in cases:
        request = obj("ScenarioRequest", modelKey='"M"', scenarioKey='"S"', suppliedInputs=strings([mode]))
        overrides = []
        for i, step in enumerate(CHECKS):
            resolution = 'assign resolvedScenario := selection.modelKey + "::" + selection.scenarioKey;' if i == 1 and i not in failed else ""
            why = strings([REASONS[i]] if i in failed else [])
            overrides.append(f'action :>> {step} {{ assign blocker := {why}; {resolution} }}')
        definitions.append(f"""action {name} {{
            out attribute reason : String[*];
            out attribute hasEvidence : Boolean;
            out attribute actions : String[*] ordered nonunique;
            out attribute states : String[*] ordered nonunique;
            out attribute outputs : String[*] ordered nonunique;
            first start;
            then action run : ExerciseScenarioWorkflow {{
                in item :>> request = {request};
                {' '.join(overrides)} {executor}
            }}
            then action inspect {{
                assign reason := run.reason;
                assign hasEvidence := not run.observations->isEmpty();
                assign actions := run.observations.actionOrder;
                assign states := run.observations.stateChanges;
                assign outputs := run.observations.outputs;
            }}
            then done;
        }}""")
        if failed:
            i = failed[0]
            path = CHECKS[:i+1] + [REJECTIONS[i]]
            reason = REASONS[i]
        else:
            path = CHECKS + ["runScenario", "reportInterruption" if cause else "returnCompleted"]
            reason = cause
        expected[name] = (path, dict(reason=[reason] if reason else [], hasEvidence=not failed,
                                     actions=actions, states=["entered M::S " + mode] if actions else [],
                                     outputs=["M " + mode] if actions else []))
    # OpenSysML resolves executable step redefinitions in the workflow's own package.
    workflow = ROOT / "model/behaviour/workflows/UC08/UC08_workflow.sysml"
    package, closing = workflow.read_text().rstrip().rsplit("}", 1)
    assert not closing
    source = package + "\n private import ScalarValues::Boolean;\n" + "\n" + "\n".join(definitions) + "\n}"
    flags = [arg for name in expected for arg in ("-action", "SysengUC08Workflow::" + name)]
    sources = [p for p in sorted((ROOT / "model").rglob("*.sysml")) if p != workflow]
    reports = invoke("sysml", sources, ["-trace", *flags], source)
    visible = {step for path, _ in expected.values() for step in path}
    for report in reports:
        name = report["subject"].split("::")[-1]
        path, values = expected.pop(name)
        steps = re.findall(r"token \d+@(\w+)", "\n".join(report["lines"]))
        assert [step for step in steps if step in visible] == path, (name, steps)
        scenario_actions = {"beginScenario": "begin", "sampleOnce": "sample",
                            "sampleAgain": "sample", "finishScenario": "finish"}
        observed_actions = [scenario_actions[step] for step in steps if step in scenario_actions]
        assert observed_actions == values["actions"], (name, observed_actions)
        actual = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in values}
        for key, value in values.items():
            got = actual[key]
            if isinstance(value, list) and not isinstance(got, list):
                got = [] if got is None else [got]
            assert got == value, (name, key, got, value)
    assert not expected, expected
    print(f"{len(reports)} UC08 workflow traces passed")


if __name__ == "__main__":
    check()
