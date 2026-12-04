"""Execute the UC12 workflow and compare replies and control flow to fixture expectations."""
import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2] / "model"


def relations(rows):
    return seq(obj("ImpactRelation", identity=json.dumps(identity), origin=json.dumps(origin),
                   affected=strings([target] if target else [])) for identity, origin, target in rows)


def check(name, state, targets, added, superseded, direct, paths, missing=(), gaps=(), introduced=()):
    repo = obj("RepositoryEvidence", elements=strings(["A", "B", "C", "Other"]), relations=relations(state))
    change = obj("SubmittedChange", targets=strings(targets), evidencedElements=strings(introduced),
                 superseded=strings(superseded), relations=relations(added))
    observations = {
        "directKeys": ("call.report.direct", direct),
        "targetsMissing": ("call.report.unresolvedTargets", missing),
        "relationsMissing": ("call.report.unresolvedRelations", gaps),
        "effects": ("call.report.downstream.effect", [nodes[-1] for nodes, edges in paths]),
    }
    for i, (nodes, edges) in enumerate(paths):
        for field, expected in (("nodes", nodes), ("relationIds", edges)):
            observations[f"{field}{i}"] = (f"call.report.downstream#({i + 1}).{field}", expected)
    pins = "\n".join(f"out attribute {key} : String[*] ordered;" for key in observations)
    reads = "\n".join(f"assign {key} := {expr};" for key, (expr, _) in observations.items())
    source = f"""package UC12Trace {{
        private import ScalarValues::*;
        private import SysengUC12Evidence::*;
        private import SysengUC12Workflow::*;
        action exercise {{
            {pins}
            out attribute partial : Boolean;
            first start;
            then action call : AssessCodeChangeImpactWorkflow {{
                in item :>> submittedRepository = {repo};
                in item :>> submittedChange = {change};
            }}
            then action inspect {{ {reads} assign partial := call.report.incomplete; }}
            then done;
        }}
    }}"""
    inputs = [ROOT / path for path in ("architecture/system.sysml", "needs", "use_cases/UC12.sysml",
                                        "behaviour/workflows/UC12")]
    report, = invoke("sysml", inputs, ["-trace", "-action", "UC12Trace::exercise"], source)
    values = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in observations or pin["name"] == "partial"}
    for key, (_, expected) in observations.items():
        value = values[key]
        actual = value if isinstance(value, list) else [] if value is None else [value]
        assert actual == list(expected), (name, key, actual, expected)
    partial = bool(missing or gaps)
    assert values["partial"] == partial, (name, values)
    actions = ["bindSubmittedEvidence", "resolveChange", "establishDirectEffects", "traceDependencies"]
    routes = ["returnPartial", "returnComplete"]
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    assert [t for t in tokens if t in actions + routes] == actions + [routes[0 if partial else 1]], tokens
    print(name, "passed")


if __name__ == "__main__":
    ab = ("ab", "A", "B")
    bc = ("bc", "B", "C")
    witnesses = [(["A", "B"], ["ab"]), (["A", "B", "C"], ["ab", "bc"])]
    check("proposal adds dependency", [bc], ["A"], [ab], [], ["A"], witnesses)
    check("same proposal different state", [], ["A"], [ab], [], ["A"], witnesses[:1])
    check("completed change", [ab, bc], ["A"], [], [], ["A"], witnesses)
    check("mixed evidence", [ab, bc, ("gap", "A", None)], ["A", "X"], [], [], ["A"],
          witnesses, ["X"], ["gap"])
    check("unresolved change", [ab], ["X"], [], [], [], [], ["X"])
    check("clarified change", [("xb", "X", "B")], ["X"], [], [], ["X"],
          [(["X", "B"], ["xb"])], introduced=["X"])
    check("removed relation with affected endpoint", [ab, bc], ["B"], [], ["ab"], ["B"],
          [(["B", "C"], ["bc"])])
    check("removed route", [ab, bc], ["A"], [], ["ab"], ["A"], [])
    check("replacement", [ab, bc], ["A"], [("ab", "A", "C")], [], ["A"],
          [(["A", "C"], ["ab"])])
    check("complete empty", [ab], [], [], [], [], [])
    check("alternate witness with unresolved branch",
          [ab, ("ac", "A", "C"), ("BD-unresolved", "B", None), ("cd", "C", "D"), ("da", "D", "A")],
          ["A"], [], [], ["A"], [(["A", "B"], ["ab"]), (["A", "C"], ["ac"]),
                                  (["A", "C", "D"], ["ac", "cd"])], gaps=["BD-unresolved"])
