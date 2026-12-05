"""Execute UC02 Stage 5.1 call sequences in OpenSysML and check replies and action order."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke

ROOT = Path(__file__).resolve().parents[2]
QUOTE = json.dumps


def seq(values):
    return "(" + ", ".join(values) + ")"


def strings(values):
    return seq(map(QUOTE, values))


def obj(kind, **fields):
    return f"new {kind}(" + ", ".join(f"{k} = {v}" for k, v in fields.items()) + ")"


def link(source, target):
    return obj("PrerequisiteLink", dependent=QUOTE(source), prerequisite=QUOTE(target))


def rule(name, *links):
    return obj("ResolvedPlanningRule", content=QUOTE(name), prerequisiteLinks=seq(links))


BASE_RULE = rule("shared interface", link("Report", "Shared"), link("Review", "Shared"))
EXTRA_RULE = rule("include option", link("Review", "Option"))
CYCLE_RULE = rule("return edge", link("RuleTail", "RuleHead"))
ORDER_GAP = "Cannot determine a valid prerequisite order for the selected tasks"
SCENARIOS = ("Report", "Review", "DeclaredA", "RuleHead", "NoOutcome", "BadOrder")
EDGES = (("Report", "Common"), ("Review", "Common"), ("DeclaredA", "DeclaredB"),
         ("DeclaredB", "DeclaredA"), ("RuleHead", "RuleTail"), ("Common", "Base"))


def revision(key):
    repaired = key == "new"
    edges = tuple(edge for edge in EDGES if not repaired or edge != ("DeclaredB", "DeclaredA"))
    tasks = []
    for name in sorted(set(SCENARIOS) | {"Base", "Common", "DeclaredB", "Option", "RuleTail", "Shared"}):
        tasks.append(obj("ImplementationTask", sourceElement=QUOTE(name), prerequisites="()",
                         observableOutcome="()" if name == "NoOutcome" and not repaired else QUOTE(f"{key} {name} ready"),
                         actions=strings(["Compile"]) if name == "Report" else "()",
                         components=strings(["Worker"]) if name == "Report" else "()",
                         interfaces=strings(["Shared"]) if name == "Report" else "()",
                         verificationCases=strings(["Check"]) if name == "Report" else "()", gapNotes="()"))
    return obj("PlanningRevision", revisionKey=QUOTE(key), scenarioNames=strings(SCENARIOS),
               declaredLinks=seq(link(*edge) for edge in edges), indeterminateOrderFor=strings([] if repaired else ["BadOrder"]),
               tasksByIdentity=seq(tasks))


class Scenario:
    def __init__(self):
        self.actions = []
        self.expected = {}
        self.steps = []

    def call(self, caller, outcome, *, selections=("Report", "Review"), revision_key="old",
             prior=None, corrections=(), rules=(BASE_RULE,), unresolved_rule=False, save=True,
             details=(), closed=False, request_id=None, expected_selections=None, required=(), absent=()):
        number = len(self.steps) + 1
        label = f"call{number}"
        if prior:
            old = f"call{prior}.result"
            identity = request_id or self.expected[f"id{prior}"]
            changes = seq(obj("ScenarioSelectionCorrection", unresolvedSelection=QUOTE(a),
                              replacementSelection=QUOTE(b)) for a, b in corrections)
            incoming = obj("PlanningFollowUp", requestId=QUOTE(identity), corrections=changes)
        else:
            identity = f"R{number}"
            incoming = obj("NewPlanningCall", modelRevision=QUOTE(revision_key),
                           scenarioSelections=strings(selections))
        configured = list(rules)
        if unresolved_rule:
            configured.append(obj("ConfiguredPlanningRule", content=QUOTE("cannot resolve")))
        attempt = obj("PlanningAttempt", allocatedId=QUOTE(f"R{number}"),
                      record=old + ".record" if prior else "()",
                      pending=old + ".pending" if prior else "CallRoute::fresh",
                      revisions="(newer, earlier)", configuredRules=seq(configured),
                      resolvedRules=seq(rules), ruleBlocker=QUOTE("unknown rule target") if unresolved_rule else "()",
                      saveSucceeded=str(save).lower(), saveBlocker="()" if save else QUOTE("disk full"))
        self.actions.append(f"""then action {label} : GenerateImplementationPlanWorkflow {{
            in item :>> planningInput = {incoming};
            in attribute :>> callerId = {QUOTE(caller)};
            in item :>> observationSet = {attempt};
        }}""")
        result = label + ".result"
        pins = {"id": ("String", result + ".requestId", identity),
                "recipient": ("String", result + ".recipient", caller),
                "outcome": ("String", result + ".outcome", outcome),
                "details": ("String[*] ordered nonunique", result + ".details", list(details)),
                "hasPlan": ("Boolean", result + ".returnedPlan->notEmpty()", outcome == "plan")}
        if outcome != "refused":
            pins["closed"] = ("Boolean", result + ".record.closed", closed)
            pins["revision"] = ("String", result + ".record.modelRevision", revision_key)
            if expected_selections is not None:
                pins["selections"] = ("String[*]", result + ".record.scenarioSelections", list(expected_selections))
        if prior and outcome == "plan" and self.expected[f"outcome{prior}"] == "saveBlocker":
            pins["sameCandidate"] = ("Boolean", result + ".returnedPlan == " + old + ".record.plan", True)
        if outcome in ("plan", "saveBlocker"):
            plan = result + (".returnedPlan" if outcome == "plan" else ".record.plan")
            pins["tasks"] = ("String[*] ordered", plan + ".tasks.sourceElement", None)
            for field in ("observableOutcome", "actions", "components", "interfaces",
                          "verificationCases", "gapNotes", "prerequisites"):
                pins[field] = ("String[*] ordered nonunique", plan + ".tasks." + field, None)
            for topic in ("Report", "Review"):
                selected = plan + f".tasks->select {{ in task : ImplementationTask; task.sourceElement == {QUOTE(topic)} }}"
                pins[topic.lower() + "Prerequisites"] = ("String[*] ordered", selected + ".prerequisites", None)
            pins["usedRules"] = ("String[*]", result + ".record.rulesUsed.content", None)
            if outcome == "plan":
                pins["savedSame"] = ("Boolean", result + ".returnedPlan == " + result + ".record.plan", True)
        self.steps.append((label, required, absent, pins))
        self.expected.update({k + str(number): v[2] for k, v in pins.items()})
        return number

    def execute(self, name):
        declarations, body = [], []
        for number, (action, step) in enumerate(zip(self.actions, self.steps), 1):
            checks = []
            for key, (kind, expr, _) in step[3].items():
                pin = key + str(number)
                declarations.append(f"out attribute {pin} : {kind};")
                checks.append(f"assign {pin} := {expr};")
            body += [action, f"then action inspect{number} {{ " + " ".join(checks) + " }"]
        source = """package UC02Fixture {
            private import ScalarValues::*;
            private import ControlFunctions::*;
            private import SequenceFunctions::*;
            private import SysengPlanningTypes::*;
            private import SysengUC02Workflow::*;
            private import SysengUC02Attempt::*;
        """ + f"item earlier : PlanningRevision = {revision('old')};\n" + \
            f"item newer : PlanningRevision = {revision('new')};\n" + \
            "action exercise {\n" + "\n".join(declarations + ["first start;"] + body + ["then done;", "}", "}"])
        report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC02Fixture::exercise"], source)
        observed = {}
        for pin in report["values"]:
            if pin["name"] in self.expected:
                observed[pin["name"]] = json.loads(pin["value"])
        tokens = [match[1] for line in report["lines"]
                  if (match := re.search(r'token \d+@(\w+)', line))]
        for number, (label, required, absent, pins) in enumerate(self.steps, 1):
            trace = tokens[tokens.index(label) + 1:tokens.index(f"inspect{number}")]
            position = 0
            for action in required:
                assert action in trace[position:], (name, label, action, trace)
                position = trace.index(action, position) + 1
            assert not set(absent).intersection(trace), (name, label, trace)
            for key, (kind, _, expected) in pins.items():
                pin = key + str(number)
                actual = observed[pin]
                if "[*]" in kind and not isinstance(actual, list):
                    actual = [] if actual is None else [actual]
                    observed[pin] = actual
                if expected is not None:
                    if key == "selections":
                        actual, expected = sorted(actual), sorted(expected)
                    assert actual == expected, (name, pin, actual, expected)
        print(f"{name}: {len(self.steps)} call traces passed")
        return observed


def check_plans():
    s = Scenario()
    for caller, selected in (("agent", ("Review", "Report")), ("engineer", ("Report", "Review"))):
        s.call(caller, "plan", selections=selected, closed=True,
               required=("resolveRevision", "resolveSelections", "readRules", "collectPrerequisites",
                         "assessGaps", "generateCandidate", "saveCandidate",
                         "returnSavedPlan", "closeRequest"))
    s.call("engineer", "refused", prior=2, required=("refuseContinuation",), absent=("build", "save"))
    p = s.execute("R01/02/06/07/08/09/10/11 first build and reversed selections")
    assert p["id1"] != p["id2"]
    expected = {"tasks": ["Base", "Common", "Shared", "Report", "Review"],
                "observableOutcome": ["old " + k + " ready" for k in ("Base", "Common", "Shared", "Report", "Review")],
                "actions": ["Compile"], "components": ["Worker"], "interfaces": ["Shared"],
                "verificationCases": ["Check"], "prerequisites": ["Base", "Common", "Shared", "Common", "Shared"],
                "gapNotes": ["Missing action reference", "Missing component reference",
                             "Missing interface reference", "Missing verification reference"]}
    for key, values in expected.items():
        assert p[key + "1"] == p[key + "2"] == values, (key, p[key + "1"], p[key + "2"])
    for key in ("reportPrerequisites", "reviewPrerequisites"):
        assert p[key + "1"] == p[key + "2"] == ["Common", "Shared"]


def check_retries(caller, other):
    s = Scenario()
    s.call(caller, "unresolvedSelections", selections=("Report", "X", "Y"), details=("X", "Y"),
           absent=("readRules", "closeRequest"))
    s.call(other, "refused", prior=1, absent=("prepare", "build", "save"))
    s.call(caller, "unresolvedSelections", prior=1, corrections=(("X", "Review"),), details=("Y",),
           expected_selections=("Report", "Review", "Y"), absent=("resolveRevision", "readRules"))
    s.call(caller, "configureRules", prior=3, corrections=(("Y", "Report"),), rules=(),
           details=("Configure planning rules.",), absent=("generateCandidate", "closeRequest"))
    s.call(caller, "ruleBlocker", prior=4, unresolved_rule=True, details=("unknown rule target",),
           absent=("prepare", "generateCandidate", "closeRequest"))
    s.call(caller, "saveBlocker", prior=5, rules=(BASE_RULE, EXTRA_RULE), save=False,
           details=("disk full",), required=("readRules", "generateCandidate", "saveCandidate", "replySaveBlocker"),
           absent=("prepare", "returnSavedPlan", "closeRequest"))
    s.call(caller, "plan", prior=6, rules=(), closed=True,
           required=("saveCandidate", "returnSavedPlan", "closeRequest"), absent=("readRules", "generateCandidate"))
    p = s.execute(caller + " R03/04/10 partial corrections, rule repair and failed-save retry")
    assert p["tasks6"] == p["tasks7"] == ["Base", "Common", "Option", "Shared", "Report", "Review"]
    assert p["usedRules6"] == p["usedRules7"] == ["shared interface", "include option"]
    for field in ("observableOutcome", "prerequisites", "actions", "components", "interfaces",
                  "verificationCases", "gapNotes"):
        assert p[field + "6"] == p[field + "7"]


def check_verification_inputs():
    scenario = Scenario()
    baseline_rules = (BASE_RULE,)
    repaired_rules = (BASE_RULE, EXTRA_RULE)
    plan_actions = ("generateCandidate", "saveCandidate", "returnSavedPlan", "closeRequest")
    baseline = scenario.call("agent", "plan", rules=baseline_rules, closed=True, required=plan_actions)
    changed = scenario.call("agent", "plan", rules=repaired_rules, closed=True, required=plan_actions)
    repeated = scenario.call("agent", "plan", rules=repaired_rules, closed=True, required=plan_actions)
    missing_rules = scenario.call("agent", "configureRules", rules=(), details=("Configure planning rules.",),
                                  absent=("generateCandidate", "saveCandidate"))
    configured = scenario.call("agent", "plan", prior=missing_rules, closed=True,
                                expected_selections=("Report", "Review"), required=("readRules", *plan_actions))
    unresolved = scenario.call("agent", "unresolvedSelections", selections=("Report", "X"), details=("X",),
                               absent=("readRules", "generateCandidate"))
    corrected = scenario.call("agent", "plan", prior=unresolved, corrections=(("X", "Review"),), closed=True,
                              expected_selections=("Report", "Review"), required=plan_actions)

    repaired = []
    for caller in ("agent", "engineer"):
        blocked = scenario.call(caller, "ruleBlocker", unresolved_rule=True, details=("unknown rule target",),
                                absent=("generateCandidate", "saveCandidate"))
        repaired.append(scenario.call(caller, "plan", prior=blocked, rules=repaired_rules, closed=True,
                                      expected_selections=("Report", "Review"), required=("readRules", *plan_actions)))

    observed = scenario.execute("Stage 9 rule changes, identical requests, direct recovery and repaired rules")
    initial_tasks = ["Base", "Common", "Shared", "Report", "Review"]
    changed_tasks = ["Base", "Common", "Option", "Shared", "Report", "Review"]
    for call in (baseline, configured, corrected):
        assert observed[f"tasks{call}"] == initial_tasks, (call, observed[f"tasks{call}"])
        assert observed[f"observableOutcome{call}"] == [f"old {task} ready" for task in initial_tasks]
        assert sorted(observed[f"reportPrerequisites{call}"]) == ["Common", "Shared"]
        assert sorted(observed[f"reviewPrerequisites{call}"]) == ["Common", "Shared"]
    for call in (changed, repeated, *repaired):
        assert observed[f"tasks{call}"] == changed_tasks, (call, observed[f"tasks{call}"])
        assert observed[f"observableOutcome{call}"] == [f"old {task} ready" for task in changed_tasks]
        assert observed[f"usedRules{call}"] == ["shared interface", "include option"]
        assert sorted(observed[f"reportPrerequisites{call}"]) == ["Common", "Shared"]
        assert sorted(observed[f"reviewPrerequisites{call}"]) == ["Common", "Option", "Shared"]
    for field in ("tasks", "observableOutcome", "prerequisites", "actions", "components",
                  "interfaces", "verificationCases", "gapNotes"):
        assert observed[f"{field}{changed}"] == observed[f"{field}{repeated}"], field
    assert observed[f"id{changed}"] != observed[f"id{repeated}"]


def check_terminal():
    for selected, rev, rules, outcome, detail, ordered in (
        (("Report",), "missing", (), "unavailableRevision", "missing", ["Base", "Common", "Shared", "Report"]),
        (("Report", "DeclaredA"), "old", (BASE_RULE,), "blockingModelGap", ORDER_GAP,
         ["Base", "Common", "DeclaredB", "DeclaredA", "Shared", "Report"]),
        (("RuleHead",), "old", (CYCLE_RULE,), "blockingModelGap", ORDER_GAP, ["RuleTail", "RuleHead"]),
        (("BadOrder",), "old", (BASE_RULE,), "blockingModelGap", "BadOrder has indeterminate prerequisite order", ["BadOrder"]),
        (("NoOutcome",), "old", (BASE_RULE,), "blockingModelGap", "NoOutcome lacks an observable outcome", ["NoOutcome"]),
    ):
        s = Scenario()
        steps = ("closeRequest",) if rev == "missing" else ("assessGaps", "replyBlockingGaps", "closeRequest")
        s.call("engineer", outcome, selections=selected, revision_key=rev, rules=rules,
               details=(detail,), closed=True, required=steps, absent=("generateCandidate", "save"))
        s.call("engineer", "refused", prior=1, required=("refuseContinuation",), absent=("build", "save"))
        s.call("engineer", "plan", selections=selected, revision_key="new", closed=True,
               required=("generateCandidate", "saveCandidate", "returnSavedPlan"))
        replies = s.execute("R01/11 " + ", ".join(selected) + " terminal response and fresh request")
        assert replies["id1"] != replies["id3"]
        assert replies["tasks3"] == ordered
        assert replies["observableOutcome3"] == [f"new {task} ready" for task in ordered]


if __name__ == "__main__":
    check_plans()
    check_retries("agent", "engineer")
    check_retries("engineer", "agent")
    check_verification_inputs()
    check_terminal()
