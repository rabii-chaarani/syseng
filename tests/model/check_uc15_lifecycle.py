"""Drive native UC15 lifecycle states with independent observations for each effect."""

import json
import re

from check_uc15_workflow import BASE, BLOCKS, INPUTS, MODEL, PASS, STALE, conditions, invoke, obj, seq

SOURCES = [*INPUTS, MODEL / "behaviour/state_machines/UC15", MODEL / "requirements/UC15_requirements.sysml",
           MODEL / "verification/UC15_verification.sysml"]
DENIED = "independent denial"
EFFECT_ACTION = {PASS: "produceEffect", STALE: "suppressStaleEffect", DENIED: "denyEffect"}


def check(name, changes, branch, reply, effects):
    attempt = {**BASE, **changes, "attemptId": name}
    proposals = []
    for observation, _ in effects:
        current = {**attempt, **observation}
        permitted = current.pop("independentRulesPermit", True)
        proposals.append(obj("ProposedEffect", current=conditions(current),
                             independentRulesPermit=json.dumps(permitted)))
    source = f"""package UC15StateTrace {{
        private import SysengUC15Lifecycle::*;
        private import SysengUC15Effect::*;
        state def Invocation :> UC15AttemptLifecycle {{
            ref item :>> admission = {conditions(attempt)};
            ref item :>> proposedEffects = {seq(proposals)};
        }}
    }}"""
    report, = invoke("sysml", SOURCES, ["-trace", "-schedule", "declared", "-state",
                                        "UC15StateTrace::Invocation", "-advance", "2"], source)
    passed = branch == "issuePass"
    terminal = "completedAfterPass" if passed else "blocked"
    outcomes = [result for _, result in effects] if passed else []
    pins = {p["name"]: p["value"] for p in report["values"]}
    assert pins["state"] == terminal, (name, pins)
    assert json.loads(pins["replyTo"]) == name and json.loads(pins["decision"]) == reply, (name, pins)
    assert json.loads(pins["effectOutcomes"]) == outcomes, (name, pins)

    trace = "\n".join(report["lines"])
    assert trace.count("enter: evaluating (entry action)") == 1
    assert re.findall(r"transition: (\w+) -> (\w+)", trace) == [("evaluating", terminal)]
    assert trace.index("leave action node: state behavior evaluate") < trace.index("transition: evaluating")
    assert "choice step" not in trace
    path = ["identifyAttempt", branch, "reply"]
    if passed:
        path.append("process")
        for outcome in outcomes:
            path.extend(["assessEffect", EFFECT_ACTION[outcome], "recordOutcome"])
        path.append("finish")
    tracked = {"identifyAttempt", *BLOCKS, "issuePass", "reply", "process", "assessEffect",
               *EFFECT_ACTION.values(), "recordOutcome", "finish"}
    observed = [t for t in re.findall(r"token \d+@(\w+)", trace) if t in tracked]
    assert observed == path, (name, path, observed)


def main():
    calls = [
        ("MissingWorkflow", dict(workflow="", toolAvailable=False), "reportMissingWorkflow",
         BLOCKS["reportMissingWorkflow"]),
        ("ToolStillMissing", dict(requiredTool="review-cli", toolAvailable=False, route="other"),
         "reportMissingTool", "unavailable tool: review-cli"),
        ("WrongRouteAndStep", dict(requiredTool="review-cli", route="other", stepPermits=False),
         "reportRequiredTool", "wrong route; use tool: review-cli"),
        ("RouteCorrected", dict(workflow="new", stepPermits=False, requiredStep="peer review"),
         "reportRequiredStep", "forbidden at current step; required step: peer review"),
    ]
    for name, changes, branch, reply in calls:
        check(name, changes, branch, reply, [({}, PASS)])
    for name in ("CorrectedRetry", "IdenticalRepeat"):
        check(name, dict(workflow="new"), "issuePass", "passed", [({}, PASS)])
    check("Empty", {}, "issuePass", "passed", [])
    check("AllDenied", dict(operation="write"), "issuePass", "passed",
          [(dict(independentRulesPermit=False), DENIED)])
    # Observe each change after an earlier valid effect. Staleness also outranks edit denial.
    deltas = [dict(step="later", independentRulesPermit=False), dict(workflow="new"), dict(attemptId="old"),
              dict(operation="write"), dict(requiredTool="replacement"), dict(route="other"),
              dict(toolAvailable=False), dict(stepPermits=False)]
    for i, delta in enumerate(deltas):
        check(f"Multipart{i}", {}, "issuePass", "passed",
              [({}, PASS), (delta, STALE), (dict(independentRulesPermit=False), DENIED)])
    print(f"{len(calls) + 4 + len(deltas)} native UC15 lifecycle traces passed", flush=True)
    check("RepeatedOutcome", {}, "issuePass", "passed", [({}, PASS), ({}, PASS)])
    print("Repeated multipart outcome retained")


if __name__ == "__main__":
    main()
