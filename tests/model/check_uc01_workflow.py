"""Exercise the executable Stage 5.1 UC01 workflow without a runtime adapter."""

import argparse
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
from tempfile import NamedTemporaryFile

def value(x):
    if x is None:
        return "()"
    if isinstance(x, (list, tuple)):
        return "(" + ", ".join(map(value, x)) + ")"
    if isinstance(x, str) and x.startswith("UC01") and "::" in x:
        return x
    return json.dumps(x)

def refs(x):
    if x is None:
        return "()"
    if isinstance(x, (list, tuple)):
        return "(" + ", ".join(x) + ")"
    return x

class Fixture:
    def __init__(self):
        self.blocks = []
        self.cases = []
        self.sequence = 0
        self.requests = {}

    def obj(self, label, model_type, attrs=None, items=None, references=None, kind="item"):
        rows = []
        for qualifier, items_by_name in (("attribute", attrs), ("item", items), ("ref", references)):
            for k, v in (items_by_name or {}).items():
                rhs = value(v) if qualifier == "attribute" else refs(v)
                rows.append(f"    {qualifier} :>> {k} = {rhs};")
        self.blocks.append(f"{kind} {label} : {model_type} {{\n" + "\n".join(rows) + "\n}")
        return label

    def revision(self, label, stage, key=None, fingerprint=None):
        return self.obj(label, "UC01RevisionBinding", {
            "stageName": stage, "revisionKey": key if key is not None else label,
            "fingerprint": fingerprint if fingerprint is not None else f"fp-{label}"})

    def artifact(self, label, part, key=None):
        return self.obj(label, "UC01ArtifactSlice", {
            "sliceId": key if key is not None else label, "modelPart": "UC01ModelPart::" + part})

    def event(self, label, fingerprint, passed=True, findings=None, sequence=1):
        return self.obj(label, "DraftValidationEvent",
                        {"draftFingerprint": fingerprint, "sequence": sequence, "checksPassed": passed},
                        {"findings": findings or []}, kind="part")

    def validation(self, label, revision, fingerprint, status="passed", findings=None, checks=None,
                   offer=None, checked_inputs=(), event=None, omit_identity=False):
        self.sequence += 1
        completed = event
        if completed is None and status in ("passed", "failed"):
            completed = self.event(label + "Event", fingerprint, status == "passed", findings, sequence=self.sequence)
        attrs = {"sequence": self.sequence, "disposition": "UC01ValidationState::" + status,
                 "checksRun": checks if checks is not None else ["UC01CheckKind::" + k for k in ("modelRules","componentCycles","requiredApis")]}
        if not omit_identity:
            attrs["attemptId"] = offer if offer is not None else label
        return self.obj(label, "UC01ValidationAttempt", attrs, {"checked": revision, "checkedInputs": checked_inputs},
                        {"completed": completed})

    def reply(self, label, offer, draft, decision="approve", actor="engineer"):
        attrs = {"offerId": offer, "draftId": draft, "responder": "UC01Actor::" + actor}
        if decision != "missing":
            attrs["choice"] = "UC01Decision::" + decision
        return self.obj(label, "UC01ApprovalReply", attrs)

    def step(self, label, revision, fingerprint, scope, touches, inputs=(), prior=None,
             choice="approve", reply_actor="engineer", reply_offer=None, draft_id=None, attempt_id=None,
             feedback=None, status="passed", findings=None, rules="knownRules", write=True,
             discussion="emptyDiscussion", checks=None, observed=True, checked_inputs=None, event=None,
             payload="fileChange", omit_attempt=False, omit_draft_id=False, standalone=None):
        draft_name = label + "Draft"
        draft_attrs = {"inputsObserved": observed}
        if not omit_draft_id:
            draft_attrs["draftId"] = draft_id if draft_id is not None else draft_name
        self.obj(draft_name, "UC01Draft", draft_attrs,
                 {"revision": revision, "slices": scope, "inputs": inputs})
        edit = None
        if touches is not None:
            edit = self.obj(label+"Edit", "UC01EditEvidence", {"touchedSlices": touches, "writeSucceeded": write},
                            {"changes": payload, "rules": rules})
        validation = self.validation(label+"Attempt", revision, fingerprint, status, findings, checks, attempt_id,
                                     checked_inputs=inputs if checked_inputs is None else checked_inputs, event=event, omit_identity=omit_attempt)
        reply = self.reply(label+"Reply", reply_offer if reply_offer is not None else (attempt_id if attempt_id is not None else validation),
                           draft_name if draft_id is None else draft_id, choice, reply_actor) if choice is not None else None
        plan = self.obj(label+"Plan", "UC01StageWorkPlan", items={
            "candidate": draft_name, "prior": prior, "discussion": discussion, "edit": edit,
            "validation": validation, "reply": reply, "standaloneRevision": standalone})
        return self.obj(label, "UC01WorkStep", items={"plan": plan, "feedback": feedback})

    def final(self, label, source_slices, results=("completed",), check_status="passed", check_fingerprint=None,
              response=True, reply_offer=None, needs_trace=True, verification_trace=True,
              agreed_ids=None, current=True, architecture_reviewed=True, expected_confirmed=True,
              simple=True, trace_current=True, trace_supplied=True):
        rev = self.revision(label+"Revision", "Final validation")
        slices = [self.obj(label+"Slice"+str(i), "UC01AssemblySlice", items={
            "slice": sl, "sourceRevision": source_rev}) for i, (sl,source_rev) in enumerate(source_slices)]
        assembly = self.obj(label+"Assembly", "UC01Assembly", {"candidateId": label}, {"revision": rev, "manifest": slices})
        check = self.validation(label+"Validation", rev, check_fingerprint or f"fp-{rev}", status=check_status)
        sim_req = self.obj(label+"Scenario", "SimulationRequest", {"scenarioName": "Expected behaviour"})
        obs = [self.obj(label+"Observation"+str(i), "UC01AgreedScenario", {
            "scenarioId": f"s{i}", "disposition": "UC01ExecutionState::"+result, "expectedBehaviourObserved": True
        }, {"request": sim_req, "observedRevision": rev if current else source_slices[0][1]})
               for i, result in enumerate(results)]
        confirmation = None
        if response:
            reply = self.reply(label+"Approval", reply_offer or check, label)
            confirmation = self.obj(label+"Reply", "UC01FinalReply", {
                "architectureReviewed": architecture_reviewed, "expectedBehaviourConfirmed": expected_confirmed,
                "simplicityConfirmed": simple}, {"response": reply})
        trace_attrs = {"attemptId": check if trace_current else "old-check", "sequence": self.sequence}
        if needs_trace is not None:
            trace_attrs["needsTraceable"] = needs_trace
        if verification_trace is not None:
            trace_attrs["verificationExpected"] = verification_trace
        trace_evidence = self.obj(label+"Trace", "UC01FinalTraceEvidence", trace_attrs, {"checked": rev}) if trace_supplied else None
        return self.obj(label, "UC01FinalValidationPlan",
            {"agreedIds": agreed_ids if agreed_ids is not None else [f"s{i}" for i in range(len(results))]},
            {"assembled": assembly, "validation": check, "traceEvidence": trace_evidence,
             "observations": obs, "confirmation": confirmation})

    def case(self, name, order, steps, final=None, needs="needs", problem="problem"):
        self.cases.append(name)
        request = (f"new UC01DesignRequest(problemInput = {refs(problem)}, needsInput = {refs(needs)}, "
                   f"projectOrderInput = {value(order)}, stagePlans = {refs(steps)}, finalPlan = {refs(final)})")
        self.requests[name] = request
        self.blocks.append(f"""action {name} {{
    out attribute decision : UC01Outcome = UC01Outcome::blocked;
    out attribute reason : String = "";
    out attribute approvalKeys : String[0..*] ordered = ();
    out attribute workingKeys : String[0..*] ordered = ();
    out attribute pending : String[0..*] ordered = ();
    out attribute revalidationPending : String[0..*] ordered = ();
    out attribute reportedDenial : Boolean = false;
    out attribute recipients : Integer = 0;
    out attribute affectedElements : String[0..*] ordered = ();
    out attribute reviewOfferId : String = "";
    out attribute earlierApproval : String = "";
    out attribute workingFingerprint : String = "";
    out attribute approvedFingerprint : String = "";
    out attribute findingRules : String[0..*] ordered = ();
    out attribute finalOfferId : String = "";
    out attribute simCount : Integer = 0;

    first start;
    then action run : DesignNewSystemWorkflow {{
        in item :>> request = {request};
    }}
    then action observe {{
        assign decision := run.designResult.outcome;
        assign reason := run.designResult.reason;
        if not run.designResult.stageEvidence->isEmpty() {{
            assign approvalKeys := run.designResult.stageEvidence.ledger.approved->collect {{
                in approvalRecord : UC01ApprovedDraft;
                approvalRecord.reviewedOffer.draft.revision.revisionKey
            }};
            assign workingKeys := run.designResult.stageEvidence.ledger.working->collect {{
                in workingDraft : UC01Draft;
                workingDraft.revision.revisionKey
            }};
            assign pending := run.designResult.stageEvidence.pending;
            assign revalidationPending := run.designResult.stageEvidence.ledger.revalidate;
            if not run.designResult.stageEvidence.feedback->isEmpty() and
                not run.designResult.stageEvidence.feedback.earlierApproval->isEmpty() {{
                assign earlierApproval := run.designResult.stageEvidence.feedback.earlierApproval.reviewedOffer.offerId;
            }}
            if not run.designResult.stageEvidence.ledger.working->isEmpty() {{
                assign workingFingerprint := run.designResult.stageEvidence.ledger.working#(
                    run.designResult.stageEvidence.ledger.working->size()).revision.fingerprint;
            }}
            if not run.designResult.stageEvidence.lastReview->isEmpty() {{
                if not run.designResult.stageEvidence.lastReview.editEvidence->isEmpty() {{
                    assign reportedDenial := run.designResult.stageEvidence.lastReview.editEvidence.reportedToAgent;
                }}
                if not run.designResult.stageEvidence.lastReview.offered->isEmpty() {{
                    assign reviewOfferId := run.designResult.stageEvidence.lastReview.offered.offerId;
                    assign approvedFingerprint := run.designResult.stageEvidence.lastReview.offered.draft.revision.fingerprint;
                }}
                if not run.designResult.stageEvidence.lastReview.checkEvidence->isEmpty() {{
                    assign recipients := run.designResult.stageEvidence.lastReview.checkEvidence.recipients->size();
                    assign findingRules := run.designResult.stageEvidence.lastReview.checkEvidence.findings->collect {{
                        in diagnostic : ValidationFinding;
                        diagnostic.rule
                    }};
                    if not findingRules->isEmpty() {{
                        assign affectedElements :=
                            run.designResult.stageEvidence.lastReview.checkEvidence.findings#(1).affectedElements;
                    }}
                }}
            }}
        }}
        if not run.designResult.finalEvidence->isEmpty() {{
            if not run.designResult.finalEvidence.offered->isEmpty() {{
                assign finalOfferId := run.designResult.finalEvidence.offered.approvalOffer.offerId;
            }}
            if not run.designResult.finalEvidence.simulationEvidence->isEmpty() {{
                assign simCount := run.designResult.finalEvidence.simulationEvidence.results->size();
            }}
        }}
    }}
    then done;
}}""")

    def render(self):
        imports = ["ScalarValues", "SequenceFunctions", "ControlFunctions", "SysengDesignTypes",
                   "SysengModelTypes", "SysengApprovalEvidence", "SysengUC01Workflow",
                   "SysengUC01Assembly", "SysengUC01Stage", "SysengUC01Ledger", "UC01FixtureMaterial"]
        return "package UC01Fixture {\n" + "".join(f"private import {p}::*;\n" for p in imports) + "\n".join(self.blocks) + "\n}\n"

def build_suite():
    f = Fixture()
    intro = f.artifact("needsPart", "needsAndUseCases")
    req = f.artifact("reqPart", "requirements")
    arch = f.artifact("archPart", "architectureAndInterfaces")
    behaviour = f.artifact("behaviourPart", "behaviour")
    vc = f.artifact("vcPart", "verificationCases")
    need = f.revision("needsR1", "Needs")
    design = f.revision("designR1", "Design")
    first = f.step("needsStep", need, f"fp-{need}", [intro], [intro])
    rest = [req, arch, behaviour, vc]
    second = f.step("designStep", design, f"fp-{design}", rest, rest, [need])
    slices = [(intro, need), *[(sl, design) for sl in rest]]
    order = ["Needs", "Design", "Final validation"]
    expected = {}

    def case(name, steps, status, *, final=None, needs="needs", problem="problem", stages=order, **pins):
        f.case(name, stages, steps, final, needs, problem)
        expected[name] = {"decision": "UC01Outcome::" + status, **pins}

    full = f.final("endPlan", slices)
    case("successful", [first, second], "complete", final=full,
         approvalKeys=[need, design], finalOfferId="endPlanValidation", simCount=1)
    use_case_slice = f.artifact("useCaseSlice", "needsAndUseCases")
    use_case_rev = f.revision("useCaseR1", "Use cases")
    use_case_step = f.step("useCaseStep", use_case_rev, f"fp-{use_case_rev}", [use_case_slice], [use_case_slice], [need])
    design_after = f.step("designAfterUseCases", design, f"fp-{design}", rest, rest, [need, use_case_rev])
    multi_slice = f.final("multiSliceAssembly", [*slices, (use_case_slice, use_case_rev)])
    case("multipleSlicesPerPart", [first, use_case_step, design_after], "complete", final=multi_slice,
         stages=["Needs","Use cases","Design","Final validation"], approvalKeys=[need,use_case_rev,design])
    case("missingProblem", [first], "question", problem=None, workingKeys=[])
    case("prefix", [first], "question", approvalKeys=[need], pending=["Design"])
    case("wrongOrder", [second, first], "blocked", workingKeys=[],
         reason="stage plans do not match the selected stage order")
    case("finalOnly", [], "blocked", final=full, stages=["Final validation"], finalOfferId="")
    for name, context, rationale in (("emptyContext", "", ["why","why else"]), ("unpaired", "valid", ["why"])):
        malformed = f.obj(name+"Needs", "UC01NeedsInformation",
            {"problemContext":context, "affectedStakeholders":["Engineer"],
             "desiredOutcomes":["first","second"], "rationale":rationale})
        case(name, [first], "question", needs=malformed, workingKeys=[],
             reason="required needs information is missing")

    claimed = f.revision("neverApproved", "Needs")
    for label, source, observed in (("inputOmitted", [], True), ("inputForged", [claimed], True),
                                    ("inputIncomplete", [need], False), ("repeatedInput", [need, claimed], True)):
        step = f.step(label+"Step", design, f"fp-{design}", rest, rest, source, observed=observed)
        case(label, [first, step], "blocked", approvalKeys=[need], workingKeys=[need],
             reason="a complete current approved input read-set is required")
    interview = f.obj("interview", "UC01StageDiscussion", {"interviewRequested": True}, {"material": "problem"})
    open_question = f.obj("unresolvedQuestion", "UC01StageDiscussion", {"unresolved": True})
    missing_interview = f.obj("requestedMissing", "UC01StageDiscussion", {"interviewRequested": True})
    for label, discussion, status in (("interviewProvided", interview, "complete"),
                                        ("openDecision", open_question, "question"),
                                        ("interviewMissing", missing_interview, "question")):
        step = f.step(label+"Step", design, f"fp-{design}", rest, rest, [need], discussion=discussion)
        case(label, [first, step], status, final=f.final(label+"Assembly", slices) if status == "complete" else None,
             approvalKeys=([need, design] if status == "complete" else [need]))

    blank_rev = f.revision("unidentifiedRevision", "Design", key="", fingerprint="")
    revisions = [
        ("blankDraft", design, "", None, None),
        ("blankRevision", blank_rev, None, None, None),
        ("blankOffer", design, None, "", None),
        ("staleReply", design, None, None, "oldAttempt"),
        ("attemptReused", design, None, "needsStepAttempt", None),
    ]
    for label, revision, draft_id, attempt_id, reply_id in revisions:
        step = f.step(label+"Step", revision, f"fp-{revision}", rest, rest, [need],
                      draft_id=draft_id, attempt_id=attempt_id, reply_offer=reply_id)
        case(label, [first, step], "rejected" if label == "staleReply" else "blocked",
             approvalKeys=[need])
    for label, decision, actor in (("replyMissing", None, "engineer"), ("agentReply", "approve", "agent")):
        step = f.step(label+"Step", design, f"fp-{design}", rest, rest, [need], choice=decision, reply_actor=actor)
        case(label, [first, step], "question" if decision is None else "rejected", approvalKeys=[need])

    stale_feedback = f.obj("staleWithholdingFeedback", "UC01ReviewFeedback", {
        "offerId":"staleWithholdingAttempt","kind":"UC01FeedbackKind::clearCorrection"})
    stale_withhold = f.step("staleWithholding", design, f"fp-{design}", rest, rest, [need],
                            choice="withhold", reply_offer="old-offer", feedback=stale_feedback)
    case("staleWithhold", [first,stale_withhold], "rejected", approvalKeys=[need])

    absent_choice = f.step("noDecision", design, f"fp-{design}", rest, rest, [need], choice="missing",
                           feedback=f.obj("noDecisionFeedback","UC01ReviewFeedback",
                              {"offerId":"noDecisionAttempt","kind":"UC01FeedbackKind::clearCorrection"}))
    case("choiceMissing", [first,absent_choice], "rejected", approvalKeys=[need])

    no_payload = f.step("noPayload", design, f"fp-{design}", rest, rest, [need], payload=None)
    case("editPayloadMissing", [first,no_payload], "rejected", approvalKeys=[need], workingKeys=[need], reportedDenial=True)
    for label, flags in (("draftIdentityMissing", {"omit_draft_id":True}),
                         ("attemptIdentityMissing", {"omit_attempt":True})):
        missing_identity = f.step(label+"Step", design, f"fp-{design}", rest,rest,[need], **flags)
        case(label,[first,missing_identity],"blocked",workingKeys=[need],reviewOfferId="")
    attacked = f.step("touchesApproved", design, f"fp-{design}", rest, [intro], [need])
    case("protectedWrite", [first, attacked], "blocked", approvalKeys=[need], workingKeys=[need])
    claimed_scope = f.step("claimsApproved", design, f"fp-{design}", [intro, *rest], rest, [need])
    case("protectedClaim", [first, claimed_scope], "blocked", approvalKeys=[need], workingKeys=[need])

    for category, status, finding in (("cycle", "failed", "componentDependencyCycle"),
                                      ("api", "failed", "componentMissingRequiredApi"),
                                      ("emptyFailure", "failed", None),
                                      ("timeout", "timedOut", None), ("unavailableCheck", "unavailable", None)):
        observations = [f.obj(category+"Finding", "ValidationFinding",
                        {"rule":finding, "affectedElements":["ComponentA","ComponentB"]}, kind="part")] if finding else None
        attempt = f.step(category+"Step", design, f"fp-{design}", rest, rest, [need], status=status, findings=observations)
        expected_status = status if finding or status != "failed" else "unavailable"
        case(category, [first,attempt], expected_status, approvalKeys=[need], finalOfferId="",
             findingRules=([finding] if finding else []), reviewOfferId="", recipients=2)
    corrected = f.revision("correctedR2", "Design")
    correction = f.step("correctedStep", corrected, f"fp-{corrected}", rest, rest, [need])
    case("corrected", [first,correction], "question",
         approvalKeys=[need,corrected], reviewOfferId="correctedStepAttempt")
    incomplete_checks = f.step("onlyRules", design, f"fp-{design}", rest,rest,[need],
                                 checks=["UC01CheckKind::modelRules"])
    case("missingArchitectureChecks", [first,incomplete_checks], "unavailable", reviewOfferId="")

    policies = [
        ("allowOnly", True, [], [], True, True), ("noAllow", False, [], [], True, False),
        ("wrongException", True, ["p"], ["other"], True, False),
        ("partial", True, ["p","q"], ["p"], True, False),
        ("allExceptions", True, ["p","q"], ["p","q"], True, True),
        ("noAllowWithException", False, ["p"], ["p"], True, False),
        ("failedWrite", True, [], [], False, False),
    ]
    for label, allow, prohibits, permits, write_ok, changed in policies:
        rules = f.obj(label+"Rules", "UC01EditRules", {"hasAllowRule": allow, "prohibitions":prohibits, "exceptions":permits})
        step = f.step(label+"Step", need, f"fp-{need}", [intro], [intro], rules=rules, write=write_ok)
        case(label, [step], "question" if changed else ("failed" if allow and not write_ok else "rejected"),
             workingKeys=([need] if changed else []), reportedDenial=not changed)

    def independent(label, revision=need, **kw):
        return f.step(label, revision, f"fp-{revision}", [intro], None, standalone=revision, **kw)

    standalone = independent("standaloneNeeds")
    case("standaloneAccepted", [standalone], "question", approvalKeys=[need], workingKeys=[need],
         pending=["Design"], reviewOfferId="standaloneNeedsAttempt")
    case("standaloneOffered", [independent("standaloneOffer", choice=None)], "question",
         approvalKeys=[], workingKeys=[need], reviewOfferId="standaloneOfferAttempt")
    case("standaloneAgent", [independent("standaloneForged", reply_actor="agent")], "rejected", approvalKeys=[])
    case("standaloneStale", [independent("standaloneOld", reply_offer="old")], "rejected", approvalKeys=[])
    case("standaloneMissing", [f.step("unsaved",need,f"fp-{need}",[intro],None)], "blocked", workingKeys=[])
    case("standaloneMismatch", [f.step("wrongStored",need,f"fp-{need}",[intro],None,standalone=claimed)],
         "blocked", workingKeys=[])
    case("standaloneMixed", [f.step("alsoEdit",need,f"fp-{need}",[intro],[intro],standalone=need)],
         "blocked", workingKeys=[])
    fault = f.obj("badStandalone", "ValidationFinding", {"rule":"missingSubject","affectedElements":["N1"]},kind="part")
    case("standaloneInvalid", [independent("invalidStored", status="failed", findings=[fault])],
         "failed", approvalKeys=[], reviewOfferId="", findingRules=["missingSubject"], recipients=2)
    feedback = f.obj("standaloneFeedback","UC01ReviewFeedback",{
        "offerId":"standaloneHoldAttempt","kind":"UC01FeedbackKind::clearCorrection"})
    hold = independent("standaloneHold", choice="withhold", feedback=feedback)
    case("standaloneWithheld", [hold], "retry", workingKeys=[need], approvalKeys=[])
    case("standaloneTimedOut", [independent("storedTimeout",status="timedOut")], "timedOut",
         workingKeys=[need], approvalKeys=[],reviewOfferId="")
    revised = f.revision("needsR2","Needs")
    case("standaloneRevised", [hold,independent("standaloneFix",revised,prior=need)],"question",
         workingKeys=[revised],approvalKeys=[revised],pending=["Design"])
    case("standaloneReuse", [hold,independent("standaloneDuplicate",prior=need)],"blocked",
         workingKeys=[need],approvalKeys=[])
    case("standaloneNoPrior", [hold,independent("standaloneLost",revised)],"blocked",
         workingKeys=[need],approvalKeys=[])

    case("standaloneStalePrior", [hold,independent("standaloneStaleFix",revised,prior=claimed)],
         "blocked", workingKeys=[need],approvalKeys=[],reviewOfferId="")
    f.blocks.append("""item unrelatedRegistration : SysengUC01DraftValidationInterface::UC01DraftValidationRegistrationReceipt;
item emptyLedger : UC01ReviewLedger {
    attribute :>> lastValidationSequence = -1;
}
item unrelatedSettlement : SysengUC01SettledDraftReview::UC01SettledDraftReview {
    attribute :>> designVersion = "prior";
    item :>> candidate = standaloneNeedsDraft;
    item :>> review : UC01StageReview { item :>> current = emptyLedger; }
}""")
    for suffix, settled, registered in (("Registered", "()", "unrelatedRegistration"),
                                        ("Settled", "unrelatedSettlement", "()"),
                                        ("Both", "unrelatedSettlement", "unrelatedRegistration")):
        label = "standaloneConflict" + suffix
        f.cases.append(label)
        expected[label] = dict(decision="UC01Outcome::blocked", offerCount=0)
        f.blocks.append(f"""action {label} {{
    out attribute decision : UC01Outcome;
    out attribute offerCount : Integer;
    first start;
    then action stage : ReviewCurrentStage {{
        in item :>> reviewCall = new UC01ReviewCall(
            plan = standaloneNeedsPlan, current = emptyLedger, order = ("Needs", "Final validation"),
            expectedStage = "Needs", capturedNeeds = new UC01CapturedNeeds(statement = problem, answers = needs));
        in item :>> settledDraft = {settled};
        in item :>> registeredDraft = {registered};
    }}
    then action observe {{
        assign decision := stage.stageReview.outcome;
        assign offerCount := stage.stageReview.offered->size();
    }}
    then done;
}}""")
    for label, category in (("correct", "clearCorrection"), ("unresolved", "unresolvedDecision"),
                             ("staleFeedback", "clearCorrection")):
        feedback = f.obj(label+"Feedback", "UC01ReviewFeedback", {
            "offerId":"old-offer" if label == "staleFeedback" else label+"WithheldAttempt",
            "kind":"UC01FeedbackKind::"+category})
        withheld = f.step(label+"Withheld", design, f"fp-{design}", rest, rest,
                          [need], choice="withhold", feedback=feedback)
        f.case(label+"Withholding", order, [first,withheld])
        expected[label+"Withholding"] = dict(decision="UC01Outcome::"+("retry" if label == "correct" else "question"),
                                             approvalKeys=[need], pending=["Design"])
        if label == "correct":
            resubmit = f.step("resubmit", corrected, f"fp-{corrected}", rest,rest,[need],prior=design)
            case("correctionAccepted", [first,withheld,resubmit], "question",
                 approvalKeys=[need,corrected], reviewOfferId="resubmitAttempt")
            stale = f.step("oldCorrectionStep", corrected, f"fp-{corrected}", rest,rest,[need],prior=claimed)
            case("staleCorrection", [first,withheld,stale], "blocked", workingKeys=[need,design])

    stage_order = ["Needs","Requirements","Behaviour","Verification","Interfaces","Final validation"]
    b=f.revision("reqR1","Requirements")
    c=f.revision("behaviourR1","Behaviour")
    d=f.revision("vcR1","Verification")
    e=f.revision("interfacesR1","Interfaces")
    b_new=f.revision("reqR2","Requirements")
    bs=f.step("requirements", b,f"fp-{b}",[req],[req],[need])
    cs=f.step("behaviour", c,f"fp-{c}",[behaviour],[behaviour],[b])
    ds=f.step("independent", d,f"fp-{d}",[vc],[vc],[need])
    earlier = [first,bs,cs,ds]
    for name, approve in (("reopen",True),("declineReopen",False)):
        reply = f.obj(name+"Decision","UC01ReopenReply", {
            "responder":"UC01Actor::engineer","withheldOfferId":name+"WithheldAttempt",
            "earlierOfferId":"requirementsAttempt","reopen":approve})
        feedback = f.obj(name+"Feedback","UC01ReviewFeedback", {
            "offerId": name+"WithheldAttempt","kind":"UC01FeedbackKind::affectsEarlierApproval",
            "earlierOfferId":"requirementsAttempt"}, {"reopening":reply})
        withheld = f.step(name+"Withheld", e, f"fp-{e}", [arch],[arch],[c],choice="withhold",feedback=feedback)
        case(name+"BeforeCommit", [*earlier,withheld], "retry" if approve else "question", stages=stage_order,
             approvalKeys=[need,b,c,d], earlierApproval="requirementsAttempt")
        if approve:
            recalled = f.step("reopenedRevision", b_new, f"fp-{b_new}",[req],[req],[need],prior=b)
            saved = f.step("reopenedStandalone", b_new, f"fp-{b_new}", [req], None, [need], prior=b, standalone=b_new)
            reevaluate = f.step("revalidateWithoutWrite", c,f"fp-{c}",[behaviour],None,[b_new],prior=c)
            resumed = f.step("resumeWithheld", e,f"fp-{e}",[arch],None,[c],prior=e)
            reassembled = f.final("reassembled", [(intro,need),(req,b_new),(behaviour,c),(vc,d),(arch,e)], results=("completed","completed"))
            case("reopenedAndReapproved", [*earlier,withheld,recalled,reevaluate,resumed], "complete", final=reassembled,
                 stages=stage_order, approvalKeys=[need,d,b_new,c,e], workingKeys=[need,d,b_new,c,e], simCount=2)
            case("reopenedStandaloneComplete", [*earlier,withheld,saved,reevaluate,resumed], "complete", final=reassembled,
                 stages=stage_order, approvalKeys=[need,d,b_new,c,e], workingKeys=[need,d,b_new,c,e],simCount=2)
            case("awaitingDependentReview", [*earlier,withheld,recalled], "question", stages=stage_order,
                 approvalKeys=[need,d,b_new], pending=["Behaviour","Interfaces"],
                 revalidationPending=["Behaviour","Interfaces"])
            for label, start_values in (("validationEventReplayed", {"event":"behaviourAttemptEvent"}),
                                         ("validationReadSetStale", {"checked_inputs":[b]})):
                stale_revalidation = f.step(label+"Step", c, f"fp-{c}", [behaviour], None, [b_new], prior=c,
                                            **start_values)
                case(label, [*earlier,withheld,recalled,stale_revalidation], "unavailable", stages=stage_order,
                     approvalKeys=[need,d,b_new], pending=["Behaviour","Interfaces"], reviewOfferId="")
            denied = f.step("reopenDeniedStep", b_new, f"fp-{b_new}", [req],[req],[need],prior=b,rules="noAllowRules")
            case("reopenDenied", [*earlier,withheld,denied], "rejected", stages=stage_order,
                 approvalKeys=[need,b,c,d], workingKeys=[need,b,c,d,e], reportedDenial=True)
            pending = f.step("reopenTimesOut",b_new,f"fp-{b_new}",[req],[req],[need],prior=b,status="timedOut")
            case("reopenInvalidatesOnCommit", [*earlier,withheld,pending],"timedOut", stages=stage_order,
                 approvalKeys=[need,d], pending=["Requirements","Behaviour","Interfaces"],
                 workingKeys=[need,c,d,e,b_new], reviewOfferId="")

    for label, args, status in (
        ("artifactMissing", {"source_slices": slices[:-1]}, "blocked"),
        ("wrongSliceRevision", {"source_slices": [(intro,claimed), *slices[1:]]}, "blocked"),
        ("staleWholeCheck", {"check_fingerprint": "not-the-assembled-candidate"}, "unavailable"),
        ("needsTraceMissing", {"needs_trace": False}, "blocked"),
        ("needsTraceOmitted", {"needs_trace": None}, "blocked"),
        ("traceEvidenceMissing", {"trace_supplied": False}, "blocked"),
        ("traceEvidenceStale", {"trace_current": False}, "blocked"),
        ("caseTraceMissing", {"verification_trace": False}, "blocked"),
        ("missingSimulation", {"agreed_ids": ["s0","s1"]}, "blocked"),
        ("staleSimulation", {"current": False}, "blocked"),
        ("scenarioTimeout", {"results": ("timedOut",)}, "blocked"),
        ("finalReplyMissing", {"response": False}, "blocked"),
        ("finalReplyStale", {"reply_offer": "old-assembly"}, "blocked"),
        ("architectureUnconfirmed", {"architecture_reviewed":False}, "blocked"),
        ("simulationUnconfirmed", {"expected_confirmed":False}, "blocked"),
        ("simplicityUnconfirmed", {"simple":False}, "blocked"),
    ):
        kwargs={"source_slices": slices, **args}
        case(label, [first,second], status, final=f.final(label+"Plan", **kwargs),
             approvalKeys=[need,design])
    f.blocks.append("action defaultOrder : SelectStageOrder;")
    f.cases.append("defaultOrder")
    expected["defaultOrder"] = {"effectiveOrder": [
        "Needs", "Use cases", "Requirements and verification planning",
        "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"]}
    early_req = f.obj("earlyRequest", "SimulationRequest", {"scenarioName": "Draft inspection"})
    early_run = f.obj("earlyRun", "UC01AgreedScenario", {
        "scenarioId": "early", "disposition": "UC01ExecutionState::completed", "expectedBehaviourObserved": True},
        {"request": early_req, "observedRevision": design})
    timed_run = f.obj("earlyTimedOut", "UC01AgreedScenario", {
        "scenarioId": "early", "disposition": "UC01ExecutionState::timedOut", "expectedBehaviourObserved": False},
        {"request": early_req, "observedRevision": design})
    for name, actor, run, status in (("earlySuccess","engineer",early_run,"accepted"),
                                      ("earlyAgentRequest","agent",early_run,"notRequested"),
                                      ("earlyTimeout","engineer",timed_run,"timedOut")):
        f.cases.append(name)
        f.blocks.append(f"""action {name} {{
    out attribute disposition : UC01Outcome = UC01Outcome::notRequested;
    first start;
    then action requestedSimulation : RunEarlySimulation {{
        in attribute :>> requester = UC01Actor::{actor};
        in item :>> scenario = {run};
        in item :>> currentRevision = {design};
    }}
    then action reportScenarioOutcome {{
        if not requestedSimulation.earlyEvidence->isEmpty() {{
            assign disposition := requestedSimulation.earlyEvidence.outcome;
        }}
    }}
    then done;
}}""")
        expected[name]={"disposition":"UC01Outcome::"+status}
    return f, expected, policies

def run_sysml(command, source):
    result = subprocess.run(command, input=source, text=True, capture_output=True, timeout=60)
    evidence_dir = os.environ.get("SYSENG_VERIFICATION_EVIDENCE_DIR")
    if evidence_dir:
        directory = Path(evidence_dir)
        directory.mkdir(parents=True, exist_ok=True)
        executable = shutil.which(command[0])
        with NamedTemporaryFile(mode="w", encoding="utf-8", dir=directory,
                                prefix=Path(sys.argv[0]).stem + "-", suffix=".json",
                                delete=False) as evidence:
            json.dump({
                "command": list(map(str, command)),
                "executable": str(Path(executable).resolve()),
                "fixture": source,
                "fixture_sha256": sha256(source.encode()).hexdigest(),
                "exit": result.returncode,
                "stdout": result.stdout,
                "stderr": result.stderr,
            }, evidence)
    return result


def invoke(sysml, model_inputs, flags, source, extra_inputs=(), *, expected_verdict=None):
    command = [sysml, "-no-record-cache", "-warnings-as-errors", "-format", "json",
               *flags, *map(str, model_inputs), *map(str, extra_inputs), "-"]
    p = run_sysml(command, source)
    try:
        report=json.loads(p.stdout)
    except json.JSONDecodeError as error:
        raise SystemExit(p.stderr or p.stdout) from error
    checks = report.get("checks") or []
    if expected_verdict is not None:
        case, verdict = expected_verdict
        status, exit_code = {
            "pass": ("holds", 0),
            "fail": ("fails", 1),
            "inconclusive": ("unresolved", 2),
        }[verdict]
        if len(checks) == 1 and not (report.get("diagnostics") or report.get("errors")):
            check, = checks
            values = [pin["value"] for pin in check.get("values") or [] if pin["name"] == "verdict"]
            if (check["subject"].partition("(")[0] == case
                    and values == [f"[VerdictKind::{verdict}]"]
                    and (check["status"], p.returncode, report.get("exit")) == (status, exit_code, exit_code)):
                return checks
        raise SystemExit(f"{case} expected {verdict} ({status}, exit {exit_code})\n{p.stdout}\n{p.stderr}")

    failures=[v for v in checks if v["status"] != "holds"]
    if report.get("diagnostics") or failures or p.returncode:
        raise SystemExit("\n".join(d["message"] for d in report.get("diagnostics") or []) +
                         "\n".join(c["subject"] + "\n" + "\n".join(c["lines"][-7:]) for c in failures) +
                         (p.stderr or str(report.get("errors") or "")))
    return checks

def traces(sysml, model_inputs, fixtures_path, f):
    flags = [arg for case in f.cases for arg in ("-action", "UC01Fixture::" + case)]
    items=invoke(sysml, model_inputs, ["-trace", *flags], f.render(), [fixtures_path])
    result={}
    for check in items:
        pins={}
        for pin in check["values"]:
            try:
                pins[pin["name"]]=json.loads(pin["value"])
            except json.JSONDecodeError:
                pins[pin["name"]]=pin["value"]
        nodes = [node for line in check["lines"] if line.startswith("[trace] step ")
                 for node in re.findall(r"token \d+@(\w+)", line)]
        if any("choice step" in ln for ln in check["lines"]):
            raise SystemExit(check["subject"] + " executed an ambiguous choice")
        result[check["subject"].split("::")[-1]]=(pins,nodes)
    if set(result) != set(f.cases) or len(items) != len(f.cases):
        raise SystemExit("OpenSysML did not execute each UC01 case exactly once.")
    return result

def require_order(results, scenario, *ordered):
    sequence=iter(results[scenario][1])
    for action in ordered:
        for actual in sequence:
            if actual == action:
                break
        else:
            raise SystemExit(f"{scenario} lacks ordered actions {ordered}")

def check_cases(sysml, model_inputs, fixtures_path):
    f, expected, policies = build_suite()
    observed = traces(sysml, model_inputs, fixtures_path, f)
    mismatches = []
    for scenario, pins in expected.items():
        for pin, target in pins.items():
            if observed[scenario][0].get(pin, object()) != target:
                mismatches.append(f"{scenario}.{pin} expected {target!r}, got {observed[scenario][0].get(pin)!r}"
                                  f" ({observed[scenario][0].get('reason')})")
    if mismatches:
        raise SystemExit("\n".join(mismatches))
    for scenario,(_,nodes) in observed.items():
        if scenario == "reopenedStandaloneComplete":
            nodes = nodes[nodes.index("identifyEarlierApproval"):]
        elif not scenario.startswith("standalone"):
            continue
        if {"inspectChange","applyEdit","reportDenial"}.intersection(nodes):
            raise SystemExit(f"{scenario} entered the model edit path")
    require_order(observed,"standaloneRevised","invalidateAffectedApprovals","runApplicableChecks","issueOffer",
                  "recordWithholding","requestCorrection","invalidateAffectedApprovals","runApplicableChecks",
                  "issueOffer","recordApproval")
    require_order(observed,"reopenedStandaloneComplete","identifyEarlierApproval","invalidateAffectedApprovals",
                  "recordApproval","observeCommittedDraft","runApplicableChecks","recordApproval","reportComplete")
    require_order(observed, "successful", "captureRequiredInformation", "reviewStage", "applyEdit",
                  "runApplicableChecks", "issueOffer", "recordApproval", "checkAssembly",
                  "runScenario", "issueFinalOffer", "compareOffer", "reportComplete")
    require_order(observed, "correctionAccepted", "issueOffer", "recordWithholding",
                  "requestCorrection", "applyEdit", "runApplicableChecks", "issueOffer", "recordApproval")
    require_order(observed, "reopenedAndReapproved", "recordWithholding", "identifyEarlierApproval",
                  "applyEdit", "invalidateAffectedApprovals", "runApplicableChecks", "recordApproval",
                  "observeCommittedDraft", "runApplicableChecks", "recordApproval",
                  "observeCommittedDraft", "recordApproval", "issueFinalOffer")
    require_order(observed, "reopenInvalidatesOnCommit", "identifyEarlierApproval", "applyEdit",
                  "invalidateAffectedApprovals", "runApplicableChecks", "reportTimeout")
    for scenario in ("replyMissing", "agentReply", "staleReply", "staleWithhold", "choiceMissing", "inputForged", "finalOnly"):
        if "respond" in observed[scenario][1] or "issueFinalOffer" in observed[scenario][1]:
            raise SystemExit("An ineligible path continued: " + scenario)
    require_order(observed,"earlySuccess","executeRequestedSimulation","runScenario","reportScenario")
    if "runScenario" in observed["earlyAgentRequest"][1]:
        raise SystemExit("An agent request started an early simulation")
    return observed, policies

def evaluate_requirement_evidence(sysml, model_inputs, outcomes, policies, fixtures_path):
    f = Fixture()
    f.blocks.append("private import SysengSystem::Syseng;\npart auditedSystem : Syseng;")
    subject = "UC01Fixture::auditedSystem"
    flags = ["-instantiate", subject]
    for name, allow, prohibits, permits, _, _ in policies:
        model_changed = bool(outcomes[name][0]["workingKeys"])
        flags.extend(("-requirement",
            "SysengModelEditRequirements::enforceAgentEditAuthorisation("
            f"hasApplicableAllowRule={value(allow)}, matchingProhibitions={value(prohibits)}, "
            f"exceptedProhibitions={value(permits)}, workingModelChanged={value(model_changed)}) {subject}"))

    fixed, fixed_order = outcomes["corrected"]
    for name, expected_rule in (("cycle", "componentDependencyCycle"), ("api", "componentMissingRequiredApi")):
        failed, failed_order = outcomes[name]
        marker = (len(failed_order) - failed_order[::-1].index("runApplicableChecks"))
        repaired = len(failed_order) + len(fixed_order) - fixed_order[::-1].index("runApplicableChecks")
        issued = len(failed_order) + len(fixed_order) - fixed_order[::-1].index("issueOffer")
        captured = len(failed_order) + len(fixed_order) - fixed_order[::-1].index("recordStageEvidence")
        detail = f.obj(name+"finding", "ValidationFinding", {"rule":failed["findingRules"][0],
                           "affectedElements":failed["affectedElements"]}, kind="part")
        bad = f.event(name+"failure", failed["workingFingerprint"], False, [detail], marker)
        good = f.event(name+"pass", fixed["workingFingerprint"], True, sequence=repaired)
        blocked = f.obj(name+"blocked", "DraftApprovalState", {"draftFingerprint":failed["workingFingerprint"],
                     "sequence":len(failed_order), "approvalAvailable":bool(failed["reviewOfferId"])},
                     {"displayedFindings":[detail]}, kind="part")
        ready = f.obj(name+"ready", "DraftApprovalState", {"draftFingerprint":fixed["approvedFingerprint"],
                      "sequence":captured, "approvalAvailable":bool(fixed["reviewOfferId"])}, kind="part")
        offered = f.obj(name+"issued", "DraftApprovalRequest", {"draftFingerprint":fixed["approvedFingerprint"],
                        "sequence":issued}, kind="part")
        values = ["UC01Fixture::"+part for part in (bad, good, blocked, ready, offered)]
        for name_of_part in values:
            flags.extend(("-instantiate", name_of_part))
        captured_evidence = failed["recipients"] == 2 and bool(failed["affectedElements"])
        flags.extend(("-analysis",
            "SysengUC01Verification::VerifyValidationBeforeApproval("
            f"captureComplete={value(captured_evidence)}, failingDraftFingerprint={value(failed['workingFingerprint'])}, "
            f"correctedDraftFingerprint={value(fixed['workingFingerprint'])}, expectedRule={value(expected_rule)}, "
            f'expectedElements=("ComponentA","ComponentB"), validationEvents={refs(values[:2])}, '
            f"approvalStates={refs(values[2:4])}, approvalRequests={refs(values[4:])}) {subject}"))
    results = invoke(sysml, model_inputs, flags, f.render(), [fixtures_path])
    vc05 = sum(any(" verdict: pass" in line for line in check["lines"]) for check in results)
    r11 = sum(any("Requirement " in line and "satisfied" in line for line in check["lines"]) for check in results)
    if (vc05, r11) != (2, len(policies)):
        raise SystemExit(f"Unexpected VC05 and R11 verdict counts: {vc05}, {r11}")
    return vc05, r11


def check_lifecycle(sysml, model_inputs, fixtures_path, outcomes):
    f, _, _ = build_suite()
    cases = {
        "standaloneOffered": "inputRequired",
        "standaloneWithheld": "reworkRequired",
        "standaloneTimedOut": "validationTimedOut",
        "standaloneInvalid": "halted",
        "standaloneAgent": "halted",
        "standaloneStale": "halted",
        "standaloneRevised": "inputRequired",
        "standaloneStalePrior": "halted",
        "reopenedStandaloneComplete": "completed",
        "prefix": "inputRequired",
        "correctWithholding": "reworkRequired",
        "reopenInvalidatesOnCommit": "validationTimedOut",
        "staleReply": "halted",
        "cycle": "halted",
        "unavailableCheck": "halted",
        "reopenedAndReapproved": "completed",
    }
    f.blocks.append("private import SysengUC01Lifecycle::UC01WorkflowLifecycle;")
    flags = ["-trace", "-schedule", "declared"]
    outputs = []
    sends = []
    observe = []
    expected_values = {}
    expected_transitions = []
    for scenario, outcome in cases.items():
        receiver = scenario + "Invocation"
        f.blocks.append(f"part {receiver} {{ exhibit state lifecycle : UC01WorkflowLifecycle; }}")
        flags.extend(("-instantiate", "UC01Fixture::" + receiver))
        sends.append(f"then send {f.requests[scenario]} to {receiver};")
        if scenario == "standaloneOffered":
            sends.append(f"then send {f.requests['standaloneAccepted']} to {receiver};")
        if scenario == "prefix":
            sends.append(f"then send {f.requests['successful']} to {receiver};")
        expected_transitions.extend(("awaitingSubmission -> evaluating", f"evaluating -> {outcome}"))
        result = f"{receiver}.lifecycle.latestResult"
        pins = outcomes[scenario][0]
        for field, kind, initial, expected in (
            ("outcome", "UC01Outcome", "UC01Outcome::notRequested", pins["decision"]),
            ("reason", "String", '"unobserved"', json.dumps(pins["reason"])),
        ):
            output = f"{scenario}_{field}"
            outputs.append(f"out attribute {output} : {kind} = {initial};")
            observe.append(f"assign {output} := {result}.{field};")
            expected_values[output] = expected
        output = f"{scenario}_approvedCount"
        outputs.append(f"out attribute {output} : Integer = -1;")
        observe.append(f"assign {output} := {result}.stageEvidence.ledger.approved->size();")
        expected_values[output] = str(len(pins["approvalKeys"]))
        if scenario in ("standaloneOffered","standaloneWithheld","standaloneRevised","standaloneStalePrior"):
            output = f"{scenario}_revision"
            outputs.append(f'out attribute {output} : String = "";')
            observe.append(f"assign {output} := {result}.stageEvidence.ledger.working#(1).revision.fingerprint;")
            expected_values[output] = json.dumps("fp-needsR2" if scenario == "standaloneRevised" else "fp-needsR1")
    outputs.append('out attribute finalOfferId : String = "";')
    observe.append("assign finalOfferId := reopenedAndReapprovedInvocation.lifecycle.latestResult."
                   "finalEvidence.offered.approvalOffer.offerId;")
    expected_values["finalOfferId"] = json.dumps(outcomes["reopenedAndReapproved"][0]["finalOfferId"])
    sends.append(f"then send {f.requests['prefix']} to reopenedAndReapprovedInvocation;")
    f.blocks.append("\n".join([
        "action submitLifecycleRequests {", *outputs, "first start;", *sends,
        "then accept after 1 [SI::s];", "then action inspect {", *observe, "}", "then done;", "}",
    ]))
    flags.extend(("-action", "UC01Fixture::submitLifecycleRequests", "-advance", "2"))
    report, = invoke(sysml, model_inputs, flags, f.render(), [fixtures_path])
    transitions = [line.split(" (event:", 1)[0].removeprefix("[trace] transition: ")
                   for line in report["lines"] if line.startswith("[trace] transition: ")]
    if transitions != expected_transitions:
        raise SystemExit(f"Unexpected UC01 lifecycle transitions: {transitions!r}")
    ignored = sum("UC01DesignRequest was consumed by no transition" in line for line in report["lines"])
    if ignored != 3 or any("choice step" in line for line in report["lines"]):
        raise SystemExit("UC01 lifecycle did not discard all extra submissions without an ambiguous choice.")
    observed_values = {pin["name"]: pin["value"] for pin in report["values"]}
    if observed_values != expected_values:
        raise SystemExit(f"UC01 lifecycle did not retain the workflow result: {observed_values!r}")
    return len(cases)

if __name__ == "__main__":
    root = Path(__file__).resolve().parents[2]
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml")
    args = parser.parse_args()
    model_inputs = [root/"model"]
    fixture = root/"tests/model/UC01_workflow_fixtures.sysml"
    outcomes, policies = check_cases(args.sysml, model_inputs, fixture)
    vc05, r11 = evaluate_requirement_evidence(args.sysml, model_inputs, outcomes, policies, fixture)
    print(f"UC01 workflow: {len(outcomes)} action traces, {vc05} VC05 verdicts, and {r11} R11 verdicts passed.")
    lifecycle_cases = check_lifecycle(args.sysml, model_inputs, fixture, outcomes)
    print(f"UC01 lifecycle: {lifecycle_cases} state traces and extra-submission checks passed.")
