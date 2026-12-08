"""Exercise native UC02 request state machines and inspect the retained result of each dispatch."""

import re

from check_uc01_workflow import invoke
from check_uc02_workflow import BASE_RULE, CYCLE_RULE, EXTRA_RULE, ORDER_GAP, QUOTE, ROOT, obj, revision, seq, strings


def dispatch(caller, key, *, fresh=False, selections=("Report",), revision_key="old",
             corrections=(), rules=(BASE_RULE,), broken=False, save=True):
    configured = list(rules)
    if broken:
        configured.append(obj("ConfiguredPlanningRule", content='"broken"'))
    # Deliberately supply stale state. Service observations cannot authorize a retry.
    seen = obj("PlanningAttempt", allocatedId=QUOTE(key if fresh else "different"),
               record="stale", pending="CallRoute::saveRetry", revisions="(newer, earlier)",
               configuredRules=seq(configured), resolvedRules=seq(rules),
               ruleBlocker='"broken rule"' if broken else "()", saveSucceeded=str(save).lower(),
               saveBlocker='"store unavailable"' if not save else "()")
    fields = dict(callerId=QUOTE(caller), observations=seen)
    if fresh:
        return obj("StartPlanning", **fields, modelRevision=QUOTE(revision_key),
                   scenarioSelections=strings(selections))
    changes = seq(obj("ScenarioSelectionCorrection", unresolvedSelection=QUOTE(a), replacementSelection=QUOTE(b))
                  for a, b in corrections)
    return obj("ContinuePlanning", **fields, requestId=QUOTE(key), corrections=changes)


class StateTrace:
    def __init__(self):
        self.states = {}
        self.moves = []
        self.steps = []
        self.checks = []
        self.outputs = []
        self.stamps = 0

    def send(self, receiver, payload, after):
        before = self.states.get(receiver, "awaitingSubmission")
        self.states[receiver] = after
        self.moves.extend(((before, "evaluating"), ("evaluating", after)))
        self.steps.append(f"then send {payload} to {receiver};")

    def observe(self, receiver, outcome, recipient, reply_id, *, accepted=None, extra=()):
        life = receiver + ".life"
        reply = life + ".latestReply"
        record = life + ".lastAccepted.record"
        conditions = [f"{reply}.outcome == {QUOTE(outcome)}", f"{reply}.recipient == {QUOTE(recipient)}",
                      f"{reply}.requestId == {QUOTE(reply_id)}",
                      f"{reply}.returnedPlan->" + ("notEmpty()" if outcome == "plan" else "isEmpty()")]
        if outcome == "refused":
            conditions.append(reply + ".record->isEmpty()")
        if accepted is None:
            conditions.append(life + ".lastAccepted->isEmpty()")
        else:
            owner, key, rev = accepted
            conditions += [f"{record}.callerId == {QUOTE(owner)}", f"{record}.requestId == {QUOTE(key)}",
                           f"{record}.modelRevision == {QUOTE(rev)}",
                           f"{record}.closed == {str(self.states[receiver] == 'closed').lower()}"]
        conditions.extend(extra)
        self.stamps += 1
        self.steps.append("then accept after 1 [SI::s];")
        assignments = []
        for condition in conditions:
            pin = f"observed{len(self.checks)}"
            self.outputs.append(f"out attribute {pin} : Boolean = false;")
            self.checks.append((pin, condition))
            assignments.append(f"assign {pin} := {condition};")
        self.steps.append("then action { " + " ".join(assignments) + " }")

    def run(self, name, *, saves=None, returns=None):
        receivers = [f"part {r} {{ exhibit state life : SysengUC02Lifecycle::UC02RequestLifecycle; }}"
                     for r in self.states]
        source = "\n".join(["package Fixture {", "private import ScalarValues::*;",
                            "private import SequenceFunctions::*;", "private import SysengPlanningTypes::*;",
                            "private import SysengUC02Attempt::*;", "private import SysengUC02Dispatch::*;",
                            f"item earlier : PlanningRevision = {revision('old')};",
                            f"item newer : PlanningRevision = {revision('new')};",
                            'item stale : RequestEvidence = new RequestEvidence(requestId="wrong", callerId="alien",'
                            ' modelRevision="new", scenarioSelections="Review", unresolvedSelections=(), closed=true,'
                            ' plan=(), rulesUsed=());', *receivers, "action drive {", *self.outputs, "first start;",
                            *self.steps, "then done;", "}", "}"])
        flags = ["-trace", "-schedule", "declared"]
        for receiver in self.states:
            flags.extend(("-instantiate", "Fixture::" + receiver))
        flags.extend(("-action", "Fixture::drive", "-advance", str(self.stamps + 1)))
        report, = invoke("sysml", [ROOT / "model"], flags, source)
        lines = report["lines"]
        transitions = [(m[1], m[2]) for line in lines
                       if (m := re.match(r"\[trace\] transition: (\w+) -> (\w+)", line))]
        assert transitions == self.moves, (name, transitions, self.moves)
        assert not any("consumed by no transition" in l or "choice step" in l for l in lines), name
        nodes = [m[1] for l in lines if (m := re.search(r"token \d+@(\w+)", l))]
        calls = len(transitions) // 2
        assert nodes.count("admitCall") == calls, (name, "workflow invocations")
        if saves is not None:
            assert nodes.count("saveCandidate") == saves
            assert nodes.count("returnSavedPlan") == returns
        values = {pin["name"]: pin["value"] for pin in report["values"]}
        for pin, condition in self.checks:
            assert values[pin] == "true", (name, pin, condition)
        print(f"{name}: {calls} dispatches passed")


def recovery():
    t = StateTrace()
    owner = ("agent", "R", "old")
    t.send("r", dispatch("agent", "unknown"), "awaitingSubmission")
    t.observe("r", "refused", "agent", "unknown")
    t.send("r", dispatch("agent", "R", fresh=True, selections=("Report", "X")), "awaitingCorrection")
    t.observe("r", "unresolvedSelections", "agent", "R", accepted=owner,
              extra=('r.life.latestReply.details == "X"',))
    t.send("r", dispatch("engineer", "R"), "awaitingCorrection")
    t.observe("r", "refused", "engineer", "R", accepted=owner,
              extra=('r.life.lastAccepted.record.unresolvedSelections == "X"',))
    t.send("r", dispatch("agent", "R", corrections=(("X", "Review"),), rules=()), "awaitingRules")
    t.observe("r", "configureRules", "agent", "R", accepted=owner)
    t.send("r", dispatch("agent", "other"), "awaitingRules")
    t.observe("r", "refused", "agent", "other", accepted=owner)
    t.send("r", dispatch("agent", "R", broken=True), "awaitingRules")
    t.observe("r", "ruleBlocker", "agent", "R", accepted=owner)
    t.send("r", dispatch("agent", "R", rules=(BASE_RULE, EXTRA_RULE), save=False), "awaitingSave")
    t.observe("r", "saveBlocker", "agent", "R", accepted=owner)
    t.steps.append("then action { assign retainedAtFailure := r.life.lastAccepted.record.plan; }")
    t.outputs.append("out item retainedAtFailure : ImplementationPlan[0..1] = ();")
    t.send("s", dispatch("engineer", "S", fresh=True, revision_key="new"), "closed")
    t.observe("s", "plan", "engineer", "S", accepted=("engineer", "S", "new"),
              extra=("r.life.lastAccepted.record.plan == retainedAtFailure",))
    t.send("r", dispatch("engineer", "R"), "awaitingSave")
    t.observe("r", "refused", "engineer", "R", accepted=owner,
              extra=("r.life.lastAccepted.record.plan == retainedAtFailure",))
    t.send("r", dispatch("agent", "R", rules=()), "closed")
    t.observe("r", "plan", "agent", "R", accepted=owner,
              extra=("r.life.latestReply.returnedPlan == retainedAtFailure",
                     's.life.lastAccepted.record.requestId == "S"'))
    t.send("r", dispatch("agent", "R"), "closed")
    t.observe("r", "refused", "agent", "R", accepted=owner, extra=("r.life.lastAccepted.record.plan == retainedAtFailure",))
    t.run("Unknown ID, all retry states, refusal recovery and two receivers", saves=3, returns=2)


def racing_saves(first):
    t = StateTrace()
    owner = ("engineer", "R", "old")
    t.send("r", dispatch("engineer", "R", fresh=True, save=False), "awaitingSave")
    t.observe("r", "saveBlocker", "engineer", "R", accepted=owner)
    for tag in (first, "B" if first == "A" else "A"):
        # Distinguish the two events in the trace without changing the saved candidate.
        t.send("r", dispatch("engineer", "R", corrections=((tag, tag),), rules=()), "closed")
    t.observe("r", "refused", "engineer", "R", accepted=owner,
              extra=('r.life.lastAccepted.outcome == "plan"',
                     'r.life.lastAccepted.returnedPlan == r.life.lastAccepted.record.plan',
                     '(r.life.currentCall as ContinuePlanning).corrections.unresolvedSelection == '
                     + QUOTE("B" if first == "A" else "A")))
    t.run("Queued save retries, first " + first, saves=2, returns=1)


def terminal():
    for selected, revision_key, rules, verdict, detail in (
        (("Report",), "missing", (BASE_RULE,), "unavailableRevision", "missing"),
        (("Report", "DeclaredA"), "old", (BASE_RULE,), "blockingModelGap", ORDER_GAP),
        (("RuleHead",), "old", (CYCLE_RULE,), "blockingModelGap", ORDER_GAP),
        (("BadOrder",), "old", (BASE_RULE,), "blockingModelGap", "BadOrder has indeterminate prerequisite order"),
        (("NoOutcome",), "old", (BASE_RULE,), "blockingModelGap", "NoOutcome lacks an observable outcome"),
    ):
        t = StateTrace()
        owner = ("agent", "R", revision_key)
        t.send("r", dispatch("agent", "R", fresh=True, revision_key=revision_key, selections=selected, rules=rules), "closed")
        t.observe("r", verdict, "agent", "R", accepted=owner,
                  extra=("r.life.latestReply.details == " + QUOTE(detail),
                         "r.life.lastAccepted.record.plan->isEmpty()"))
        t.send("r", dispatch("agent", "R"), "closed")
        t.observe("r", "refused", "agent", "R", accepted=owner,
                  extra=("r.life.lastAccepted.outcome == " + QUOTE(verdict),))
        t.run(", ".join(selected) + " " + verdict, saves=0, returns=0)


if __name__ == "__main__":
    recovery()
    racing_saves("A")
    racing_saves("B")
    terminal()
