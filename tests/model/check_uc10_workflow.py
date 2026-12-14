"""Exercise the UC10 workflow with controlled resolver, runner and criteria responses."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, strings

ROOT = Path(__file__).resolve().parents[2]
QUOTE = json.dumps
STEPS = {"resolve", "reportMissing", "startCheck", "reportNoStart", "collect", "assess",
         "report", "reportAttribution", "reportInsufficient", "reportConclusive", "returnReply",
         "identify", "returnFailure", "acceptTarget", "evaluate", "execute", "inspectTarget", "reportUnresolved", "finish"}


def scenario_inputs(index, *, missing=None, lost=None, grade="passed", ending="normal", attribution="match", match_count=1):
    suffix = str(index)
    case, behaviour, build = (key + suffix for key in ("case", "behaviour", "build"))
    functions = ["primary" + suffix, "helper" + suffix]
    revision, criteria, check = (key + suffix for key in ("revision", "criteria", "check"))
    target = obj("VerificationTarget", caseId=QUOTE(case), modelRevision=QUOTE(revision),
                 criteria=QUOTE(criteria), checkId=QUOTE(check), functions=strings(functions),
                 buildId=QUOTE(build))
    actual_build = {"match": build, "absent": None, "other": "decoy-build"}[attribution]
    data = ["behaviour " + suffix, "output " + suffix]
    ended = obj("EndedExecution", actualBuild=QUOTE(actual_build) if actual_build else "()",
                termination=QUOTE(ending), observations=strings(data))
    why = "insufficient " + ending + " evidence " + suffix
    expected_cause = missing or lost or {"absent": "tested build unavailable",
                                       "other": "tested build differs from selected build"}.get(attribution)
    if not expected_cause and grade == "inconclusive":
        expected_cause = why
    observations = ["resolve " + suffix] if expected_cause else []
    steps = ["identify", "resolve", "inspectTarget"]
    if missing:
        steps.extend(["reportMissing", "returnFailure"])
    else:
        steps.extend(["acceptTarget", "execute"])
        if expected_cause:
            observations.append("launch " + suffix)
        if lost:
            steps.append("reportNoStart")
        else:
            observations.extend(data)
            branch = ("reportAttribution" if attribution != "match" else
                      "reportInsufficient" if grade == "inconclusive" else "reportConclusive")
            steps.extend(["startCheck", "evaluate", "collect", "assess", "report", branch, "finish"])
        steps.append("returnReply")

    if match_count != 1:
        expected_cause = "selection does not resolve uniquely"
        observations = ["resolve " + suffix] * match_count
        steps = ["identify", "resolve", "reportUnresolved", "returnFailure"]

    def optional(value):
        return QUOTE(value) if value else "()"

    resolution = obj("ResolutionEvidence", behaviour=QUOTE(behaviour), caseId=QUOTE(case),
                     target="()" if missing else target, cause=optional(missing),
                     observations=QUOTE("resolve " + suffix))
    decoy_target = obj("VerificationTarget", caseId='"other-case"', modelRevision='"other-revision"',
                       criteria='"other-criteria"', checkId='"other-check"', functions='"other-function"',
                       buildId='"other-build"')
    decoy = obj("ResolutionEvidence", behaviour=QUOTE(behaviour), caseId='"other-case"',
                target=decoy_target, cause="()", observations='"other observations"')
    other_behaviour = obj("ResolutionEvidence", behaviour='"other-behaviour"', caseId=QUOTE(case),
                          target=decoy_target, cause="()", observations='"other behaviour observations"')
    resolutions = ", ".join([decoy, other_behaviour] + [resolution] * match_count)
    runner = obj("RunnerEvidence", launchCause=optional(lost), launchObservations=QUOTE("launch " + suffix),
                 ended=ended, determination="VerificationVerdict::" + grade,
                 reason=optional(why if grade == "inconclusive" else None))
    bindings = {"behaviour": QUOTE(behaviour), "caseId": QUOTE(case),
                "resolutions": f"({resolutions})", "runner": runner}
    reply_fields = {"verdict": "VerificationVerdict::" + ("inconclusive" if expected_cause else grade),
                    "observations": strings(observations), "cause": optional(expected_cause),
                    "modelRevision": optional(None if expected_cause else revision),
                    "testedBuild": optional(None if expected_cause else actual_build)}
    return bindings, reply_fields, steps, (check, functions, build, criteria)


def exercise(index, **scenario):
    bindings, reply_fields, steps, launch = scenario_inputs(index, **scenario)
    check, functions, build, criteria = launch
    reply_check = " and ".join(f"call.reply.{field} == {value}" for field, value in reply_fields.items())
    source = f"""package UC10Trace {{
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import ControlFunctions::*;
        private import SysengUC10Evidence::*;
        private import SysengUC10Workflow::*;
        private import SysengUC10Attempt::*;
        action exercise {{
            out attribute correct : Boolean;
            first start;
            then action call : VerifyLinkedBehaviourWorkflow {{
                in attribute :>> selectedBehaviour = {bindings["behaviour"]};
                in attribute :>> selectedCase = {bindings["caseId"]};
                in item :>> resolutions = {bindings["resolutions"]};
                in item :>> runner = {bindings["runner"]};
            }}
            then action inspect {{
                assign correct := {reply_check};
            }}
            then done;
        }}
    }}"""
    report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC10Trace::exercise"], source)
    values = {p["name"]: p["value"] for p in report["values"]}
    assert values["correct"] == "true", (index, values)
    tokens = [node for line in report["lines"] if line.startswith("[trace] step ")
              for node in re.findall(r"token \d+@(\w+)", line) if node in STEPS]
    assert tokens == steps, (index, tokens, steps)
    if "startCheck" in steps:
        prefix = "call.execute.startCheck."
        assert json.loads(values[prefix + "checkId"]) == check
        assert json.loads(values[prefix + "functions"]) == functions
        assert json.loads(values[prefix + "buildId"]) == build
        assert json.loads(values["call.execute.evaluate.assess.selectedCriteria"]) == criteria
        assert values["call.execute.evaluate.assess.execution"] == values["call.execute.evaluate.ended"]


if __name__ == "__main__":
    scenarios = [dict(missing=f"missing {part}") for part in ("link", "case", "check", "build")]
    scenarios += [dict(lost="build unavailable at start"), {}, dict(grade="failed"),
                  dict(ending="early"), dict(grade="inconclusive"),
                  dict(ending="early", grade="inconclusive"), dict(attribution="absent"),
                  dict(attribution="other"), dict(match_count=0), dict(match_count=2)]
    for index, scenario in enumerate(scenarios):
        exercise(index, **scenario)
    print(f"{len(scenarios)} UC10 workflow order and reply traces passed")
