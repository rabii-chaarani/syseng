"""Exercise Design Control's retained UC01 agreement with protected review results."""

import argparse
from pathlib import Path
from tempfile import TemporaryDirectory
import re

from check_uc01_scenario_agreement import build_suite
from check_uc01_workflow import invoke, value


def check_lifecycle(sysml, root):
    fixture, _ = build_suite()
    fixture.blocks.extend(f"private import {package}::*;" for package in (
        "SysengUC01ScenarioAgreementEvidence", "SysengUC01ScenarioAgreementLifecycle",
        "SysengUC01ScenarioAgreementOwner", "SysengUC01ScenarioRetirementOwner",
        "SysengUC01RetainedScenarioSelection", "SysengUC01EarlyObservations",
        "SysengUC01Feedback", "SysengUC01Reassessment"))

    def scope(name, draft, offer_id, reviewer="authenticatedEngineer"):
        offer = fixture.obj(name + "Offer", "UC01ApprovalOffer", {"offerId": offer_id}, {"draft": draft})
        return fixture.obj(name, "UC01ScenarioReviewScope", items={"offer": offer, "reviewer": reviewer})

    def retirement(name, previous, cause):
        return fixture.obj(name, "UC01ScenarioAgreementRetirement",
                           {"cause": f"UC01ScenarioRetirementCause::{cause}"}, {"previous": previous})

    def agreement(name, scope_name, proposal, verified):
        return fixture.obj(name, "UC01AcceptedEarlyScenario", items={
            "reviewedOffer": scope_name + "Offer", "reviewedScenario": proposal, "verified": verified})

    current = scope("currentScope", "matchingAgreementStageDraft", "matchingAgreementStageAttempt")
    stale = scope("staleReview", "matchingAgreementStageDraft", "older-attempt")
    foreign = scope("foreignReview", "matchingAgreementStageDraft", "matchingAgreementStageAttempt",
                    reviewer="otherAuthenticatedProject")
    fabricated_retirement = retirement("fabricatedMatchingRetirement", current, "reopened")
    stale_notice = retirement("unrelatedReopen", stale, "reopened")
    foreign_notice = retirement("foreignReopen", foreign, "reopened")

    proposal = "matchingAgreementProposal"
    verified = "matchingAgreementVerifier"
    equal_copy = agreement("sameEvidence", current, proposal, verified)
    stale_agreement = agreement("oldOfferEvidence", stale, proposal, verified)
    older_draft = fixture.obj("olderDraft", "UC01Draft", {
        "draftId": "matchingAgreementStageDraft", "inputsObserved": True,
    }, {"revision": "olderRevision", "slices": ["behaviourSlice"], "inputs": ["needsRevision"]})
    older_scope = scope("olderRevisionScope", older_draft, "matchingAgreementStageAttempt")
    older_check = fixture.obj("olderVerifiedScenario", "UC01VerifiedEarlyScenario", items={
        "revision": "olderRevision", "terms": "canonicalTerms", "checkedInputs": ["needsRevision"]})
    stale_revision = agreement("staleRevisionEvidence", older_scope, proposal, older_check)
    foreign_agreement = agreement("foreignEvidence", foreign, "crossProjectProposal", "crossProjectSourceVerifier")
    conflicting = fixture.obj("differentVerifiedTerms", "UC01VerifiedEarlyScenario", items={
        "revision": "designRevision", "terms": "otherInputs", "checkedInputs": ["needsRevision"]})
    different_proposal = fixture.obj("differentProposal", "UC01EarlyScenarioProposal", items={
        "reviewer": "authenticatedEngineer", "terms": "otherInputs"})
    conflict = agreement("competingEvidence", current, different_proposal, conflicting)
    inconsistent = agreement("conflictingEvidence", current, proposal, conflicting)
    missing_retirement = fixture.obj("noRetirementCause", "UC01ScenarioAgreementRetirement", items={
        "previous": current})

    fresh_revision = fixture.revision("freshReviewRevision", "Behaviour")
    fixture.step("freshStage", fresh_revision, "fp-freshReviewRevision", ["behaviourSlice"],
                 ["behaviourSlice"], inputs=["needsRevision"])
    fresh = scope("freshScope", "freshStageDraft", "freshStageAttempt")
    fresh_reply = fixture.obj("freshScenarioReply", "UC01EarlyScenarioConfirmation", {
        "explicitlyAgreed": True, "offerId": "freshStageAttempt", "draftId": "freshStageDraft",
    }, {"caller": "authenticatedEngineer", "revision": fresh_revision, "terms": "canonicalTerms"})
    fresh_verifier = fixture.obj("freshVerifiedScenario", "UC01VerifiedEarlyScenario", items={
        "revision": fresh_revision, "terms": "canonicalTerms", "checkedInputs": ["needsRevision"]})
    fresh_evidence = fixture.obj("freshScenarioReview", "UC01EarlyScenarioReview", items={
        "proposal": proposal, "confirmation": fresh_reply, "verified": fresh_verifier})

    held_revision = fixture.revision("heldRevision", "Interfaces")
    held_slice = fixture.artifact("heldSlice", "architectureAndInterfaces")
    fixture.step("heldStage", held_revision, "fp-heldRevision", [held_slice], [held_slice],
                 inputs=["needsRevision", "designRevision"], choice="withhold")

    def feedback(name, reopen, *,
                 held_offer="heldStageAttempt", earlier_offer="matchingAgreementStageAttempt"):
        reply = fixture.obj(name + "Reply", "UC01ReopenReply", {
            "responder": "UC01Actor::engineer", "withheldOfferId": held_offer,
            "earlierOfferId": earlier_offer, "reopen": reopen,
        })
        return fixture.obj(name, "UC01ReviewFeedback", {
            "offerId": held_offer, "kind": "UC01FeedbackKind::affectsEarlierApproval",
            "earlierOfferId": earlier_offer,
        }, {"reopening": reply})

    approved_feedback = feedback("approvedReopening", True)
    refused_feedback = feedback("refusedReopening", False)
    replacement_revision = fixture.revision("replacementRevision", "Behaviour")
    replacement = fixture.obj("replacementDraft", "UC01Draft", {
        "draftId": "replacementDraft", "inputsObserved": True,
    }, {"revision": replacement_revision, "slices": ["behaviourSlice"], "inputs": ["needsRevision"]})

    def invocation(name, revision, scenario="ScenarioModel::Inspect"):
        target = fixture.obj(name + "Target", "UC01EarlyTarget", {
            "attemptId": name, "scenarioId": scenario,
        }, {"revision": revision})
        intent = fixture.obj(name + "Intent", "UC01EarlyIntent", {
            "requester": "UC01Actor::engineer", "explicitlyRequested": True,
            "authenticatedAndAuthorized": True,
        }, {"target": target})
        return target, intent

    original_target = invocation("original", "designRevision")
    decoy_target = invocation("decoy", "designRevision", "DecoyModel::Inspect")
    fresh_target = invocation("newer", fresh_revision)

    prerequisite_revision = fixture.revision("prerequisiteRevision", "Requirements")
    prerequisite_slice = fixture.artifact("prerequisiteSlice", "requirements")
    fixture.step("prerequisiteStage", prerequisite_revision, "fp-prerequisiteRevision",
                 [prerequisite_slice], [prerequisite_slice], inputs=["needsRevision"])
    corrected_revision = fixture.revision("correctedPrerequisite", "Requirements")

    def dependant_case(label, stage, model_part, reads):
        revision = fixture.revision(label + "Revision", stage)
        artifact = fixture.artifact(label + "Slice", model_part)
        plan = label + "Stage"
        fixture.step(plan, revision, f"fp-{revision}", [artifact], [artifact], inputs=reads)
        scoped = scope(label + "Scope", plan + "Draft", plan + "Attempt")
        confirmation = fixture.obj(label + "Confirmation", "UC01EarlyScenarioConfirmation", {
            "explicitlyAgreed": True, "offerId": plan + "Attempt", "draftId": plan + "Draft",
        }, {"caller": "authenticatedEngineer", "revision": revision, "terms": "canonicalTerms"})
        checked = fixture.obj(label + "Verification", "UC01VerifiedEarlyScenario", items={
            "revision": revision, "terms": "canonicalTerms", "checkedInputs": reads,
        })
        evidence = fixture.obj(label + "Review", "UC01EarlyScenarioReview", items={
            "proposal": proposal, "confirmation": confirmation, "verified": checked,
        })
        return scoped, plan + "Plan", evidence

    affected = dependant_case("affected", "Architecture", "architectureAndInterfaces",
                              [prerequisite_revision])
    unaffected = dependant_case("unaffected", "Verification", "verificationCases",
                                ["needsRevision"])
    dependent_hold = fixture.revision("dependentHoldRevision", "Final review")
    dependent_hold_slice = fixture.artifact("dependentHoldSlice", "behaviour")
    fixture.step("dependentHold", dependent_hold, "fp-dependentHoldRevision",
                 [dependent_hold_slice], [dependent_hold_slice], inputs=[prerequisite_revision], choice="withhold")
    fixture.step("correctedStage", corrected_revision, "fp-correctedPrerequisite",
                 [prerequisite_slice], [prerequisite_slice], inputs=["needsRevision"], prior=prerequisite_revision)
    prerequisite_reopening = feedback("reopenPrerequisite", True, held_offer="dependentHoldAttempt",
                                      earlier_offer="prerequisiteStageAttempt")

    receivers = {
        "current": current, "retireFirst": current, "fresh": fresh,
        "queuedAgreementFirst": current, "queuedRetirementFirst": current,
        "affectedRecord": affected[0], "unaffectedRecord": unaffected[0],
    }
    for receiver, bound in receivers.items():
        fixture.blocks.append(f"""part {receiver} : UC01ScenarioReviewOccurrence {{
    exhibit state :>> life {{ ref item :>> currentReview = {bound}; }}
}}""")

    base_order = '("Needs", "Behaviour")'

    def stage_inputs(plan, ledger, order, stage, reopened="()"):
        return f"""new UC01ReviewCall(plan = {plan}, current = {ledger}, order = {order},
        expectedStage = {value(stage)}, reopened = {reopened},
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis)"""

    def real_review(name, plan, evidence, receiver, *, ledger="reviewNeeds.designResult.stageEvidence.ledger",
                    order=base_order, stage="Behaviour"):
        return f"""then action {name} : ProcessProtectedScenarioReview {{
    in item :>> stageInputs = {stage_inputs(plan, ledger, order, stage)};
    in item :>> scenarioReview = {evidence};
    in ref part :>> reviewOwner = {receiver};
}}"""

    steps = [f"""then action reviewNeeds : DesignNewSystemWorkflow {{
    in item :>> request = new UC01DesignRequest(problemInput = problem, needsInput = needs,
        projectOrderInput = {value(["Needs", "Behaviour", "Final validation"])},
        stagePlans = (firstStage));
}}"""]
    moves = []
    states = {receiver: "open" for receiver in receivers}
    observations = []
    pins = []

    def check(label, conditions):
        pin = f"observed{len(pins)}"
        pins.append(pin)
        observations.append((pin, label))
        steps.append(f"then action {{ assign {pin} := {' and '.join(conditions)}; }}")

    def observe(receiver, outcome, offer=None):
        life = receiver + ".life"
        retained = life + ".retainedAgreement"
        checks = [f"{life}.lastOutcome == UC01ScenarioAgreementOutcome::{outcome}"]
        if offer is None:
            checks.append(f"{retained}->isEmpty()")
        else:
            expected_inputs = value('{"mode":"review"}')
            checks.extend((
                f"{retained}.reviewedOffer.offerId == {value(offer)}",
                f"{retained}.verified.terms.boundInputs == {expected_inputs}",
            ))
        steps.append("then accept after 1 [SI::s];")
        check(f"{receiver} {outcome} {offer}", checks)

    def send(receiver, payload, target):
        moves.append((states[receiver], target))
        states[receiver] = target
        steps.append(f"then send {payload} to {receiver};")

    def dispatch(receiver, payload, target, outcome, offer=None):
        send(receiver, payload, target)
        observe(receiver, outcome, offer)

    def apply_reopening(receiver, label, result="authorizeReopen.feedbackResult"):
        steps.append(f"""then action {label} : ApplyAuthorizedScenarioReopening {{
    in ref part :>> ownerReview = {receiver};
    in item :>> feedbackResult = {result};
}}""")

    def apply_supersession(receiver, label, previous, updated, affected_stages):
        steps.append(f"""then action {label} : ApplyCommittedScenarioSupersession {{
    in ref part :>> ownerReview = {receiver};
    in item :>> beforeCommit = {previous};
    in item :>> afterCommit = {updated};
    in attribute :>> reassessedStages = {affected_stages};
}}""")

    def deliver_retirement(receiver, wait=True):
        moves.append((states[receiver], "retired"))
        states[receiver] = "retired"
        steps.append(f"""then action {{
    first start;
    then action notify : DispatchWitnessedScenarioRetirement {{
        in ref part :>> ownerReview = {receiver};
    }}
    then done;
}}""")
        if wait:
            observe(receiver, "retired")

    def protected_review(receiver, action, plan, evidence, *, arrival="retained", **context):
        moves.append((states[receiver], arrival))
        states[receiver] = arrival
        steps.append(real_review(action, plan, evidence, receiver, **context))

    def probe(name, receiver, request, *, caller="authenticatedEngineer", selected=False, previous_projection=None):
        target, intent = request
        scope = name + "Projection.selectedAgreement"
        steps.append(f"""then action {name}Projection : SelectRetainedEarlyScenario {{
    in item :>> target = {target};
    in item :>> authenticatedEngineer = SysengUC01EarlySimulation::{caller};
    in ref part :>> reviewOwner = {receiver};
}}""")
        if previous_projection:
            check(name, [
                f"not RetainedAdmissionStillCurrent({previous_projection}.selected.target, "
                f"{previous_projection}.selectedAgreement, {caller}, {receiver})",
                f"{scope}->isEmpty()",
            ])
            return
        steps.append(f"""then action {name} : RunRequestedEarlySimulation {{
    in item :>> requested = {target};
    in ref part :>> retainedReview = {receiver};
    in item :>> retainedCaller = SysengUC01EarlySimulation::{caller};
}}""")
        invocation = name
        conditions = [f"{invocation}.started->isEmpty()"]
        if selected:
            expected_inputs = value('{"mode":"review"}')
            conditions.extend((
                f"{invocation}.outcome == UC01Outcome::blocked",
                f"{invocation}.reason == {value('the governed start was refused at the simulator entry gate')}",
                f"{scope}.verified.terms.closureFingerprint == {value('closure-hash')}",
                f"{scope}.verified.terms.boundInputs == {expected_inputs}",
                f"{scope}.verified.terms.expectedBehaviour == {value('The inspection records the boundary response.')}",
            ))
        else:
            conditions.extend((
                f"{invocation}.outcome == UC01Outcome::unavailable",
                f"{invocation}.reason == {value('a current design revision or unique agreed scenario is unavailable')}",
                f"{scope}->isEmpty()",
            ))
        check(name, conditions)

    old_offer = "matchingAgreementStageAttempt"
    current_record = "reviewCurrent.scenarioAgreement"
    dispatch("current", fabricated_retirement, "open", "unavailable")
    dispatch("current", equal_copy, "open", "unavailable")
    probe("fabricatedFirstUnavailable", "current", original_target)
    dispatch("current", stale_agreement, "open", "unavailable")
    dispatch("current", stale_revision, "open", "unavailable")
    dispatch("current", foreign_agreement, "open", "unavailable")
    dispatch("current", inconsistent, "open", "unavailable")
    dispatch("current", stale_notice, "open", "unavailable")
    protected_review("current", "reviewCurrent", "matchingAgreementStagePlan", "matchingAgreementEvidence")
    observe("current", "recorded", old_offer)
    probe("matchedBeforeAdmission", "current", original_target, selected=True)
    steps.append("""then action defaultProviderRun : RunRequestedEarlySimulation {
    in item :>> requested = originalTarget;
}""")
    check("ordinary provider boundary reaches governed admission", [
        "defaultProviderRun.outcome == UC01Outcome::blocked",
        f"defaultProviderRun.reason == {value('the governed start was refused at the simulator entry gate')}",
        "defaultProviderRun.started->isEmpty()",
    ])
    probe("sameNameDecoyUnavailable", "current", decoy_target)
    probe("crossProjectUnavailable", "current", original_target, caller="otherAuthenticatedProject")
    dispatch("current", equal_copy, "retained", "duplicate", old_offer)
    dispatch("current", conflict, "retained", "unavailable", old_offer)
    dispatch("current", foreign_notice, "retained", "unavailable", old_offer)
    dispatch("current", fabricated_retirement, "retained", "unavailable", old_offer)
    check("matching fabricated retirement leaves active authority", [
        "not current.life.invalidated", "current.life.retirementWitness->isEmpty()",
    ])
    dispatch("current", missing_retirement, "retained", "unavailable", old_offer)
    steps.append("""then action reviewHeld : ReviewCurrentStage {
    in item :>> reviewCall = new UC01ReviewCall(
        plan = heldStagePlan, current = reviewCurrent.stageReview.current,
        order = ("Needs", "Behaviour", "Interfaces"), expectedStage = "Interfaces",
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}""")
    for action, evidence in (("authorizeReopen", approved_feedback), ("denyReopen", refused_feedback)):
        steps.append(f"""then action {action} : RespondToWithheldApproval {{
    in item :>> withheldReview = reviewHeld.stageReview;
    in item :>> feedback = {evidence};
    in attribute :>> order = ("Needs", "Behaviour", "Interfaces");
}}""")
    apply_reopening("current", "applyDeniedReopen", "denyReopen.feedbackResult")
    check("denied reopening leaves active authority", [
        "not current.life.invalidated", "current.life.retirementWitness->isEmpty()",
    ])
    apply_reopening("current", "applyOwnerReopen")
    check("reopening invalidates before notice delivery", [
        "current.life.invalidated", "current.life.retirementWitness->notEmpty()",
        "current.life.retainedAgreement->notEmpty()",
    ])
    probe("invalidatedBeforeNotice", "current", original_target)
    probe("invalidatedPriorSelectionBeforeNotice", "current", original_target,
          previous_projection="matchedBeforeAdmissionProjection")
    dispatch("current", current_record, "retained", "unavailable", old_offer)
    deliver_retirement("current")
    probe("retiredUnavailable", "current", original_target)
    dispatch("current", current_record, "retired", "unavailable")
    dispatch("current", stale_notice, "retired", "unavailable")
    deliver_retirement("current")

    apply_reopening("retireFirst", "applyRetireFirst")
    deliver_retirement("retireFirst")
    dispatch("retireFirst", current_record, "retired", "unavailable")

    dispatch("fresh", current_record, "open", "unavailable")
    protected_review("fresh", "reviewFresh", "freshStagePlan", fresh_evidence)
    observe("fresh", "recorded", "freshStageAttempt")
    dispatch("fresh", fabricated_retirement, "retained", "unavailable", "freshStageAttempt")
    probe("staleRevisionUnavailable", "fresh", original_target)
    probe("freshRevisionBeforeAdmission", "fresh", fresh_target, selected=True)
    steps.append(f"""then action reassess : ReassessDependentDrafts {{
    in item :>> previousLedger = reviewFresh.stageReview.current;
    in item :>> committedDraft = {replacement};
    in attribute :>> selectedOrder = ("Needs", "Behaviour");
}}
""")
    apply_supersession("fresh", "applyFreshCommit", "reviewFresh.stageReview.current",
                       "reassess.updatedLedger", "reassess.affectedStages")
    check("supersession invalidates before notice delivery", [
        "fresh.life.invalidated", "fresh.life.retirementWitness->notEmpty()",
        "fresh.life.retainedAgreement->notEmpty()",
    ])
    probe("supersededBeforeNotice", "fresh", fresh_target)
    deliver_retirement("fresh")
    probe("supersededUnavailable", "fresh", fresh_target)
    dispatch("fresh", "reviewFresh.scenarioAgreement", "retired", "unavailable")

    protected_review("queuedAgreementFirst", "reviewQueued", "matchingAgreementStagePlan",
                     "matchingAgreementEvidence", arrival="open")
    apply_reopening("queuedAgreementFirst", "applyQueuedAgreementFirst")
    deliver_retirement("queuedAgreementFirst")
    apply_reopening("queuedRetirementFirst", "applyQueuedRetirementFirst")
    deliver_retirement("queuedRetirementFirst", wait=False)
    dispatch("queuedRetirementFirst", current_record, "retired", "unavailable")

    order = value(["Needs", "Requirements", "Architecture", "Verification", "Final review"])
    needs_ledger = "reviewNeeds.designResult.stageEvidence.ledger"
    steps.append(f"""then action beforePrerequisite : ReviewCurrentStage {{
    in item :>> reviewCall = {stage_inputs("prerequisiteStagePlan", needs_ledger, order, "Requirements")};
}}""")
    protected_review("affectedRecord", "reviewAffected", affected[1], affected[2],
                     ledger="beforePrerequisite.stageReview.current", order=order, stage="Architecture")
    observe("affectedRecord", "recorded", "affectedStageAttempt")
    protected_review("unaffectedRecord", "reviewUnaffected", unaffected[1], unaffected[2],
                     ledger="reviewAffected.stageReview.current", order=order, stage="Verification")
    observe("unaffectedRecord", "recorded", "unaffectedStageAttempt")
    previous = "holdDependentReview.stageReview.current"
    reopen = "authorizePrerequisite.feedbackResult.earlierApproval"
    steps.append(f"""then action holdDependentReview : ReviewCurrentStage {{
    in item :>> reviewCall =
        {stage_inputs("dependentHoldPlan", "reviewUnaffected.stageReview.current", order, "Final review")};
}}
then action authorizePrerequisite : RespondToWithheldApproval {{
    in item :>> withheldReview = holdDependentReview.stageReview;
    in item :>> feedback = {prerequisite_reopening};
    in attribute :>> order = {order};
}}
then action commitPrerequisite : ReviewCurrentStage {{
    in item :>> reviewCall = {stage_inputs("correctedStagePlan", previous, order, "Requirements", reopen)};
}}""")
    for receiver, action in (("affectedRecord", "applyAffected"), ("unaffectedRecord", "applyUnaffected")):
        apply_supersession(receiver, action, previous, "commitPrerequisite.stageReview.current",
                           "commitPrerequisite.stageReview.affectedStages")
    check("authorized prerequisite commit only invalidates the dependent agreement", [
        'commitPrerequisite.stageReview.affectedStages->includes("Architecture")',
        'not commitPrerequisite.stageReview.affectedStages->includes("Verification")',
        "affectedRecord.life.invalidated", "affectedRecord.life.retirementWitness->notEmpty()",
        "affectedRecord.life.retainedAgreement->notEmpty()",
        "not unaffectedRecord.life.invalidated", "unaffectedRecord.life.retirementWitness->isEmpty()",
    ])
    deliver_retirement("affectedRecord")
    observe("unaffectedRecord", "recorded", "unaffectedStageAttempt")

    fixture.blocks.append("\n".join([
        "action exerciseAgreementLifecycle {", *(f"out attribute {pin} : Boolean = false;" for pin in pins),
        "first start;", *steps, "then done;", "}",
    ]))
    # OpenSysML executes step redefinitions in their defining package.
    workflow = root / "model/behaviour/workflows/UC01/simulations/UC01_early_simulation.sysml"
    package, closing = workflow.read_text().rstrip().rsplit("}", 1)
    assert not closing
    source = package + fixture.render().split("\n", 1)[1]
    providers = workflow.with_name("UC01_early_observations.sysml")
    model = [path for path in sorted((root / "model").rglob("*.sysml")) if path not in (workflow, providers)]
    controlled_providers = providers.read_text()
    provider_outputs = {
        "out item intent : UC01EarlyIntent[0..1];":
            "assign intent := new UC01EarlyIntent(target = target, requester = UC01Actor::engineer, "
            "explicitlyRequested = true, authenticatedAndAuthorized = true);",
        "out item selected : UC01EarlySelection[0..1];":
            "assign selected := new UC01EarlySelection(target = target, "
            "scenario = new SimulationRequest(scenarioName = target.scenarioId));",
        "out item admitted : UC01EarlyTarget[0..1];": "assign admitted := selected.target;",
        "out attribute diagnostic : String[0..1];":
            "assign observedRefusal := new UC01EarlyRefusal(target = selected.target);",
    }
    for output, observation in provider_outputs.items():
        assert controlled_providers.count(output) == 1
        controlled_providers = controlled_providers.replace(
            output, f"{output} first start; then action {{ {observation} }} then done;")

    flags = ["-trace", "-schedule", "declared"]
    for receiver in receivers:
        flags.extend(("-instantiate", f"SysengUC01EarlySimulation::{receiver}"))
    flags.extend(("-action", "SysengUC01EarlySimulation::exerciseAgreementLifecycle", "-advance", str(len(pins) + 1)))
    with TemporaryDirectory(prefix="uc01-agreement-provider-controls-") as directory:
        controls = Path(directory) / providers.name
        controls.write_text(controlled_providers)
        report, = invoke(sysml, model, flags, source,
                         [root / "tests/model/UC01_workflow_fixtures.sysml", controls])
    lines = report["lines"]
    transitions = [match.groups() for line in lines if (
        match := re.match(r"\[trace\] transition: (\w+) -> (\w+)", line))]
    if transitions != moves:
        raise SystemExit(f"Lifecycle transitions expected {moves!r}, observed {transitions!r}")
    if any("consumed by no transition" in line or "choice step" in line for line in lines):
        raise SystemExit("A lifecycle event had no transition or an ambiguous choice.")
    observed = {entry["name"]: entry["value"] for entry in report["values"]}
    for pin, label in observations:
        if observed[pin] != "true":
            raise SystemExit(f"Unexpected agreement response or retained evidence for {label}.")
    steps_observed = [match[1] for line in lines if (match := re.search(r"token \d+@(\w+)", line))]
    expected = {"selectScenario": 1, "admitExecution": 3, "launchScenario": 3}
    counts = {action: steps_observed.count(action) for action in expected}
    if counts != expected:
        raise SystemExit(f"Expected current-only gateway dispatch and stale refusal {expected!r}, observed {counts!r}.")
    print(f"UC01 agreement lifecycle: {len(moves)} transitions and retained-response checks passed.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml")
    args = parser.parse_args()
    check_lifecycle(args.sysml, Path(__file__).resolve().parents[2])
