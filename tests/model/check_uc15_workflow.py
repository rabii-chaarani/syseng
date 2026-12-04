"""Execute revision B with observed attempts and candidate effects in OpenSysML."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq

MODEL = Path(__file__).resolve().parents[2] / "model"
INPUTS = [MODEL / path for path in ("architecture/system.sysml", "needs", "use_cases/UC15.sysml",
                                     "behaviour/workflows/UC15")]
BASE = dict(operation="read", workflow="baseline", step="review", route="syseng",
            requiredTool="syseng", requiredStep="review", toolAvailable=True, stepPermits=True)
PASS = "effect produced"
STALE = "stale pass"
BLOCKS = {
    "reportMissingWorkflow": "applicable approved workflow unresolved",
    "reportMissingTool": "unavailable tool: syseng",
    "reportRequiredTool": "wrong route; use tool: syseng",
    "reportRequiredStep": "forbidden at current step; required step: review",
}


def conditions(fields):
    return obj("AttemptConditions", **{k: json.dumps(v) for k, v in fields.items()})


def main():
    cases = []

    def case(changes, branch="issuePass", effects=None):
        cases.append((changes, branch, effects if effects is not None else
                      [({}, PASS)]))

    for route in ("syseng", "alternate"):
        case(dict(workflow="", route=route), "reportMissingWorkflow")
        case(dict(toolAvailable=False, route=route), "reportMissingTool")
    case(dict(route="alternate", stepPermits=False), "reportRequiredTool")
    case(dict(route="alternate"), "reportRequiredTool")
    case(dict(route="alternate"), "reportRequiredTool")  # Repeated bypass gets its own reply.
    case(dict(stepPermits=False, step="draft"), "reportRequiredStep")
    case(dict(workflow="revised", stepPermits=False), "reportRequiredStep")
    case({})
    case({})
    case(dict(operation="write"))
    case(dict(operation="write"), effects=[(dict(independentRulesPermit=False), "independent denial")])
    case({}, effects=[])
    case({}, effects=[({}, PASS), (dict(step="later"), STALE), ({}, PASS)])
    for change in (dict(attemptId="another"), dict(operation="write"), dict(route="other"),
                   dict(workflow="new"), dict(step="draft"), dict(requiredTool="replacement"),
                   dict(stepPermits=False), dict(toolAvailable=False)):
        case({}, effects=[({}, PASS), (change, STALE)])

    actions, flags, expected = [], ["-trace"], {}
    for i, (changes, branch, effects) in enumerate(cases):
        attempt = dict(BASE, attemptId=f"attempt-{i}")
        attempt.update(changes)
        proposals = []
        for delta, _ in effects:
            current = {**attempt, **delta}
            permitted = current.pop("independentRulesPermit", True)
            proposals.append(obj("ProposedEffect", current=conditions(current),
                                 independentRulesPermit=json.dumps(permitted)))
        name = f"scenario{i}"
        actions.append(f"""action {name} {{
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {{
                in item :>> attempt = {conditions(attempt)};
                in item :>> effects = {seq(proposals)};
            }}
            then action inspect {{
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }}
            then done;
        }}""")
        flags.extend(["-action", f"UC15Trace::{name}"])
        outcomes = [outcome for _, outcome in effects] if branch == "issuePass" else []
        expected[name] = (attempt["attemptId"], branch, outcomes)

    source = """package UC15Trace {
        private import ScalarValues::*;
        private import SysengUC15Workflow::*;
        private import SysengUC15Effect::*;
    """ + "\n".join(actions) + "}"
    reports = invoke("sysml", INPUTS, flags, source)
    effect_actions = {PASS: "produceEffect", STALE: "suppressStaleEffect",
                      "independent denial": "denyEffect"}
    tracked = set(BLOCKS) | {"identifyAttempt", "issuePass", "assessEffect", "recordOutcome",
                             *effect_actions.values()}
    for report in reports:
        attempt, branch, outcomes = expected.pop(report["subject"].split("::")[-1])
        pins = {p["name"]: json.loads(p["value"]) for p in report["values"]
                if p["name"] in ("reply", "verdict", "observed")}
        actual = pins["observed"]
        actual = actual if isinstance(actual, list) else [] if actual is None else [actual]
        assert (pins["reply"], pins["verdict"], actual) == (attempt, BLOCKS.get(branch, "passed"), outcomes), pins
        tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
        path = ["identifyAttempt", branch]
        for outcome in outcomes:
            path.extend(["assessEffect", effect_actions[outcome], "recordOutcome"])
        assert [token for token in tokens if token in tracked] == path, (attempt, tokens, path)
    assert not expected, expected
    print(f"{len(cases)} UC15 action-order and outcome traces passed")


if __name__ == "__main__":
    main()
