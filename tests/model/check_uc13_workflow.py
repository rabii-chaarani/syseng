"""Trace the UC13 reply and action order for each independent submission."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2]


def trace(label, roles, questions, evidence, expected, gaps):
    intent = obj("EditIntent", requiredRoles=strings(roles), openQuestions=strings(questions))
    fields = ("editRole", "qualifiedName", "location", "relevance")
    records = seq(obj("EditEvidence", **dict(zip(fields, map(json.dumps, row)))) for row in evidence)
    source = f"""package UC13Trace {{
        private import ScalarValues::*;
        private import ControlFunctions::*;
        private import SysengUC13Workflow::*;
        private import SysengUC13Evidence::*;
        action exercise {{
            out attribute observed_complete : Boolean;
            out attribute observed_gaps : String[*];
            out attribute observed_targets : String[*];
            first start;
            then action call : LocateEditTargets {{
                in item :>> submittedIntent = {intent};
                in item :>> submittedEvidence = {records};
            }}
            then action inspect {{
                assign observed_complete := call.complete;
                assign observed_gaps := call.gaps;
                assign observed_targets := call.targets->collect {{ in e : EditEvidence;
                    e.qualifiedName + "|" + e.location + "|" + e.relevance }};
            }}
            then done;
        }}
    }}"""
    inputs = [ROOT / "model" / name for name in ("architecture/system.sysml", "needs/stakeholders.sysml",
              "needs/needs.sysml", "use_cases/UC13.sysml", "behaviour/workflows/UC13")]
    report, = invoke("sysml", inputs, ["-trace", "-action", "UC13Trace::exercise"], source)
    pins = {p["name"].removeprefix("observed_"): json.loads(p["value"]) for p in report["values"]
            if p["name"].startswith("observed_")}
    assert pins["complete"] == (not gaps), (label, pins)
    for field, wanted in (("targets", expected), ("gaps", gaps)):
        value = pins[field]
        observed = value if isinstance(value, list) else [] if value is None else [value]
        assert sorted(observed) == sorted(wanted), (label, field, observed, wanted)
    order = ["resolve", "matchRoles", "assessUniqueness", "prepareReply", "returnIncomplete" if gaps else "returnComplete", "inspect"]
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    assert [t for t in tokens if t in {*order, "returnIncomplete", "returnComplete"}] == order, tokens
    print(label, "passed")


if __name__ == "__main__":
    parser = ("parser", "core::parse", "src/core:12", "change syntax")
    moved = ("parser", "core::parse", "src/new:40", "change syntax")
    distractor = ("legacy parser", "old::parse", "src/old:4", "legacy syntax")
    dependent = ("caller", "ui::render", "src/ui:7", "invoke parser")
    renderer = ("renderer", "text::render", "src/text:3", "render new syntax")
    alternate = ("renderer", "web::render", "src/web:6", "render new syntax")
    entries = [parser, distractor, dependent]
    trace("qualified exact target", ["parser"], [], entries, ["core::parse|src/core:12|change syntax"], [])
    trace("same intent after move", ["parser"], [], [moved, distractor], ["core::parse|src/new:40|change syntax"], [])
    trace("underspecified", [], [], entries, [], ["intended edit unspecified"])
    trace("missing evidence", ["writer"], [], entries, [], ["writer"])
    renderer_state = entries + [renderer, alternate, ("text renderer", *renderer[1:])]
    trace("mixed ambiguity", ["parser", "renderer"], [], renderer_state,
          ["core::parse|src/core:12|change syntax"], ["renderer"])
    trace("clarified role", ["parser", "text renderer"], [], renderer_state,
          ["core::parse|src/core:12|change syntax", "text::render|src/text:3|render new syntax"], [])
    trace("open intent question", ["parser"], ["which output format?"], entries,
          ["core::parse|src/core:12|change syntax"], ["which output format?"])
