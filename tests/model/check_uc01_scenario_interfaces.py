"""Exercise the modeled protected UC01 scenario agreement interfaces."""

import argparse
from pathlib import Path

from check_uc01_scenario_agreement import build_suite
from check_uc01_workflow import invoke


def check_interfaces(sysml, root, producer_probe=None):
    fixture, _ = build_suite()
    fixture.blocks.extend(f"private import {package}::*;" for package in (
        "SysengUC01ReviewInterface", "SysengUC01ScenarioReviewPayloads",
        "SysengUC01ScenarioAgreementEvidence", "SysengUC01ScenarioRecords",
        "SysengUC01ScenarioClosure", "SysengModelEvidenceInterface",
        "SysengUC01EarlyObservations", "SysengUC01EarlySimulationInterface",
        "SysengUC01ScenarioEffectGate", "SysengRecordsInterface",
        "SysengUC01ScenarioOfferIssue", "SysengUC01ScenarioAgreementOwner",
        "SysengUC01ScenarioRetirementOwner", "SysengUC01Feedback", "SysengUC01Drafts",
        "SysengUC01RetainedScenarioSelection",
    ))
    add = fixture.obj
    checks = {}
    reviewer = "authenticatedEngineer"
    other_project = "otherAuthenticatedProject"
    proposal = "matchingAgreementProposal"
    verified = "matchingAgreementVerifier"
    revision = "designRevision"
    exact_terms = "canonicalTerms"
    offer_id = "matchingAgreementStageAttempt"
    draft_id = "matchingAgreementStageDraft"
    scenario_id = "ScenarioModel::Inspect"

    def check(label, expression):
        checks[label] = expression

    def exchange(name, request, invocation="acceptedAttempt"):
        return add(name, "EvidenceExchange", {"invocationId": invocation, "requestId": request})

    def verify(name, terms=exact_terms, rev=revision, inputs=("needsRevision",)):
        return add(name, "UC01VerifiedEarlyScenario",
                   items={"revision": rev, "terms": terms, "checkedInputs": inputs})

    def review_command(name, terms=None, agree=True, offer=offer_id, draft=draft_id, choice="approve"):
        fields = {}
        if terms:
            fields["scenarioDecision"] = add(name + "Decision", "UC01ProtectedScenarioDecision",
                                            {"agreed": agree}, {"reviewedTerms": terms})
        return add(name, "DecideReviewOffer", {"offerId": offer, "draftId": draft,
                                               "choice": f"UC01Decision::{choice}"}, fields)

    offer = add("exactOffer", "UC01ApprovalOffer", {"offerId": offer_id}, {"draft": draft_id})
    scope = add("exactReviewScope", "UC01ScenarioReviewScope", items={"reviewer": reviewer, "offer": offer})
    older_offer = add("olderOffer", "UC01ApprovalOffer", {"offerId": "earlier-offer"}, {"draft": draft_id})
    older_scope = add("olderReviewScope", "UC01ScenarioReviewScope",
                      items={"reviewer": reviewer, "offer": older_offer})
    closing_scenario = add("closingScenario", "UC01ScenarioClosureRequest",
                           items={"offer": offer, "proposed": exact_terms})
    expected_exchange = exchange("expectedExchange", "validate-exact-draft")
    old_exchange = exchange("oldExchange", "older-validate")
    fixture.blocks.append("attribute validateOperation : ModelEvidenceOperation = ModelEvidenceOperation::validate;")
    validation_call = add("validationCall", "ModelEvidenceCall",
                          {"modelEntry": "model/system_model.sysml", "operation": "UC01Fixture::validateOperation"},
                          {"scope": "canonicalTermsScope", "exchange": expected_exchange, "draft": [],
                           "scenarioClosure": closing_scenario})

    def validation_result(name, closure=verified, correlated=expected_exchange,
                          observation="canonicalTermsScope", response_offer=offer_id, blocker=None):
        receipt = add(name + "ClosureReceipt", "UC01ScenarioClosureReceipt",
                      {"offerId": response_offer, "draftId": draft_id}, {"verified": closure})
        return add(name, "ModelEvidenceResult", {"blocker": blocker}, {
            "scope": observation, "exchange": correlated, "scenarioClosure": receipt,
        })

    matched = validation_result("matchedPreflight")
    old_preflight = validation_result("stalePreflight", correlated=old_exchange)
    unbound_offer = validation_result("unboundOfferPreflight", response_offer="old-attempt")
    other_overlay = validation_result("wrongOverlayPreflight", closure=verify("overlayProof", "otherOverlay"))
    other_reads = validation_result("wrongReadSetPreflight", closure=verify("wrongReadsProof", inputs=["staleInput"]))
    blocked_proof = validation_result("blockedPreflight", blocker="dependency could not be read")
    protected = "UC01ScenarioReviewRoute::protectedReview"
    shared = "UC01ScenarioReviewRoute::sharedModelRequest"

    def bind_preflight(result, route=protected, owner="true", caller=reviewer):
        return f"BindReviewedScenarioPreflight({validation_call}, {result}, {route}, {owner}, {caller})"

    check("protectedPreflightDispatch",
          f"CanDispatchProtectedScenarioPreflight({validation_call}, {protected}, true, {reviewer})")
    check("sharedPreflightCannotDispatch",
          f"not CanDispatchProtectedScenarioPreflight({validation_call}, {shared}, true, {reviewer})")
    check("otherOwnerPreflightCannotDispatch",
          f"not CanDispatchProtectedScenarioPreflight({validation_call}, {protected}, false, {reviewer})")
    closure = bind_preflight(matched)
    for result in (old_preflight, unbound_offer, other_overlay, other_reads, blocked_proof):
        check(result, f"{bind_preflight(result)}->isEmpty()")
    check("sharedPreflightDenied", f"{bind_preflight(matched, route=shared)}->isEmpty()")
    check("differentOwnerPreflightDenied", f"{bind_preflight(matched, owner='false')}->isEmpty()")
    check("scopedPreflight", f"{closure}->notEmpty()")
    fixture.blocks.append(f"item displayedScenario : UC01ProtectedScenarioTerms[0..1] = "
                          f"PresentProtectedScenario({reviewer}, {scope}, {proposal}, {closure});")
    check("protectedPresentation", "displayedScenario->notEmpty() and "
          'displayedScenario.scenario.scenarioName == "ScenarioModel::Inspect"')
    check("foreignPresentation", f"PresentProtectedScenario({other_project}, {scope}, {proposal}, {closure})->isEmpty()")
    check("unverifiedPresentation", f"PresentProtectedScenario({reviewer}, {scope}, {proposal}, ())->isEmpty()")

    def wire_terms(name, scenario="canonicalTermsRequest", rev=revision, inputs='{"mode":"review"}',
                   expected="The inspection records the boundary response."):
        return add(name, "UC01ProtectedScenarioTerms", {
            "baseSnapshotId": "base-hash", "modelEntry": "model/system_model.sysml",
            "overlaySnapshotId": "overlay-hash", "closureFingerprint": "closure-hash",
            "boundInputs": inputs, "expectedBehaviour": expected,
        }, {"scenario": scenario, "revision": rev})

    decoy = add("decoyScenario", "SimulationRequest", {"scenarioName": "DecoyModel::Inspect"})
    positive = review_command("explicitReview", "displayedScenario")
    positive_withhold = review_command("withheldReview", "displayedScenario", choice="withhold")
    ordinary = review_command("ordinaryReview")
    declined = review_command("declinedScenario", "displayedScenario", agree=False)
    stale_offer = review_command("staleOfferDecision", "displayedScenario", offer="earlier-offer")
    wrong_draft = review_command("wrongDraftDecision", "displayedScenario", draft="other-draft")
    stale_revision = review_command("staleRevisionDecision", wire_terms("olderTerms", rev="olderRevision"))
    wrong_scenario = review_command("wrongQualifiedScenario", wire_terms("decoyTerms", scenario=decoy))
    wrong_inputs = review_command("wrongInputsDecision", wire_terms("changedInputTerms", inputs='{"mode":"changed"}'))
    wrong_expected = review_command("wrongExpectedDecision", wire_terms("changedExpectedTerms", expected="Other outcome"))

    def review_binding(command, caller=reviewer, proof=closure):
        return f"BindScenarioReviewDecision({command}, {caller}, {scope}, {proposal}, {proof})"

    for command in (positive, positive_withhold):
        check(command, f"{review_binding(command)}.confirmation.caller.principalId == {reviewer}.principalId")
    for command in (ordinary, declined, stale_offer, wrong_draft, stale_revision, wrong_scenario, wrong_inputs, wrong_expected):
        check(command, f"{review_binding(command)}->isEmpty()")
    for label, choice, kind, earlier, expected in (
        ("clearFeedback", "withhold", "clearCorrection", None, True),
        ("ambiguousFeedback", "withhold", "unresolvedDecision", None, True),
        ("earlierFeedback", "withhold", "affectsEarlierApproval", "earlier-offer", True),
        ("feedbackApproval", "approve", "clearCorrection", None, False),
        ("missingEarlierOffer", "withhold", "affectsEarlierApproval", None, False),
        ("emptyEarlierOffer", "withhold", "affectsEarlierApproval", "", False),
        ("unrelatedEarlierOffer", "withhold", "clearCorrection", "earlier-offer", False),
        ("orphanEarlierOffer", "withhold", None, "earlier-offer", False),
    ):
        attributes = {"offerId": offer_id, "draftId": draft_id, "choice": f"UC01Decision::{choice}"}
        if kind:
            attributes["feedbackKind"] = f"UC01FeedbackKind::{kind}"
        if earlier is not None:
            attributes["earlierOfferId"] = earlier
        decision = add(label, "DecideReviewOffer", attributes)
        predicate = "notEmpty" if expected else "isEmpty"
        check(label, f"BindReviewDecision({decision}, {reviewer}, {offer})->{predicate}()")

    check("ordinaryVoteAccepted", f"BindReviewDecision({ordinary}, {reviewer}, {offer})->notEmpty()")
    check("scenarioMismatchPreservesVote", f"BindReviewDecision({wrong_scenario}, {reviewer}, {offer})->notEmpty()")
    check("foreignReview", f"{review_binding(positive, other_project)}->isEmpty()")
    check("unverifiedReview", f"{review_binding(positive, proof='()')}->isEmpty()")

    legacy_receipt = add("legacyReviewReceipt", "ReviewReceipt",
                         {"outcome": "UC01Outcome::accepted", "reason": ""}, {"offer": offer})
    check("legacyReviewReceiptOmission",
          f"{legacy_receipt}.proposedScenario->isEmpty() and {legacy_receipt}.scenarioOutcome->isEmpty()")

    def checked_offer(name, value_scope, shown, proof):
        return add(name, "UC01CheckedScenarioOffer", {"validationSequence": 1},
                   {"scope": value_scope, "proposal": shown, "verified": proof})

    checked = checked_offer("originalCheckedOffer", scope, proposal, verified)

    def saved(name, record_scope=scope, accepted=None, retired=None, issued=checked):
        return add(name, "UC01ScenarioAgreementRecord", items={
            "review": record_scope, "accepted": accepted, "retiredBy": retired, "checkedOffer": issued,
        })

    def change(name, expected=scope, accepted=None, retirement=None, issue=None):
        return add(name, "UC01ScenarioAgreementChange",
                   items={"expected": expected, "acceptAgreement": accepted, "retireAgreement": retirement,
                          "issueOffer": issue})

    acceptance = add("scopedAgreement", "UC01AcceptedEarlyScenario",
                     items={"reviewedOffer": offer, "reviewedScenario": proposal, "verified": verified})
    conflicting_proof = verify("changedClosure", "otherOverlay")
    conflicting_proposal = add("changedProposal", "UC01EarlyScenarioProposal",
                               items={"reviewer": reviewer, "terms": "otherOverlay"})
    conflicting_acceptance = add("conflictingAgreement", "UC01AcceptedEarlyScenario",
                                 items={"reviewedOffer": offer, "reviewedScenario": conflicting_proposal,
                                        "verified": conflicting_proof})
    retirement = add("authorizedRetirement", "UC01ScenarioAgreementRetirement",
                     {"cause": "UC01ScenarioRetirementCause::reopened"}, {"previous": scope})
    old_retirement = add("staleRetirement", "UC01ScenarioAgreementRetirement",
                         {"cause": "UC01ScenarioRetirementCause::superseded"}, {"previous": older_scope})
    active = saved("active", accepted=acceptance)
    changed_checked = checked_offer("alternateCheckedClosure", scope, conflicting_proposal, conflicting_proof)
    conflicting = saved("differentClosureRecord", accepted=conflicting_acceptance, issued=changed_checked)
    retired = saved("retired", accepted=acceptance, retired=retirement)
    fresh = saved("fresh", record_scope=older_scope, issued=None)
    record_agreement = change("retain", accepted=acceptance)
    record_conflict = change("retainDifferent", accepted=conflicting_acceptance)
    record_retirement = change("retire", retirement=retirement)
    record_old_retirement = change("retireStale", retirement=old_retirement)
    competing = change("competingChange", accepted=acceptance, retirement=retirement)
    absent = change("absentChange")
    legacy_records = add("legacyRecordsUpdate", "ProjectRecordUpdate", items={"caller": reviewer})
    legacy_commit = add("legacyCommitReceipt", "StoreReceipt", {"committed": True})
    batch = add("scenarioChangeBatch", "UC01ScenarioAgreementUpdates", items={"changes": [record_agreement]})
    composed_update = add("protectedRecordsUpdate", "ProjectRecordUpdate",
                          items={"caller": reviewer, "scenarioUpdates": batch})
    check("legacyRecordsOmission",
          f"{legacy_records}.scenarioUpdates->isEmpty() and {legacy_commit}.scenarioOutcomes->isEmpty()")
    check("protectedRecordsBatch", f"{composed_update}.scenarioUpdates.changes->size() == 1")
    owner_retirement = f"ReadOwnerRetirementWitness(reviewOccurrence, {protected}, true, {reviewer})"
    for label, saved_value, update, expected in (
        ("repeatRecord", active, record_agreement, "duplicate"),
        ("conflictingRecord", active, record_conflict, "unavailable"),
        ("retireCurrent", active, record_retirement, "retired"),
        ("repeatRetirement", retired, record_retirement, "retired"),
        ("staleRetirement", active, record_old_retirement, "unavailable"),
        ("replayedAfterRetirement", retired, record_agreement, "unavailable"),
        ("replayedAfterReplacement", fresh, record_agreement, "unavailable"),
        ("competingMutations", active, competing, "unavailable"),
        ("emptyMutation", active, absent, "unavailable"),
    ):
        witness = owner_retirement if update == record_retirement else "()"
        check(label, f"CompareScenarioAgreementChange({reviewer}, {saved_value}, {update}, {witness}) "
              f"== UC01ScenarioAgreementOutcome::{expected}")
    check("foreignCompare", f"CompareScenarioAgreementChange({other_project}, {active}, {record_agreement}, ()) "
          "== UC01ScenarioAgreementOutcome::unavailable")

    check("forgedMatchingRetirement",
          f"CompareScenarioAgreementChange({reviewer}, {active}, {record_retirement}, ()) "
          "== UC01ScenarioAgreementOutcome::unavailable")

    target = add("exactTarget", "UC01EarlyTarget", {"attemptId": "acceptedAttempt", "scenarioId": scenario_id},
                 {"revision": revision})
    selection = add("exactSelection", "UC01EarlySelection", items={"target": target, "scenario": "canonicalTermsRequest"})
    decoy_selection = add("decoySelection", "UC01EarlySelection", items={"target": target, "scenario": decoy})
    for label, caller, actual, expected in (
        ("readCurrent", reviewer, active, True),
        ("readRetired", reviewer, retired, False),
        ("readReplaced", reviewer, fresh, False),
        ("readForeign", other_project, active, False),
    ):
        condition = "notEmpty" if expected else "isEmpty"
        check(label, f"ReadScenarioAgreementAuthority({caller}, {target}, {actual})->{condition}()")
    def read_owner(selected_target, owner):
        return f"LiveRetainedAgreement({selected_target}, {reviewer}, {owner})"

    def can_admit(chosen, witness, live, caller=reviewer, owner=acceptance):
        return f"HasCurrentEarlyScenarioAdmission({chosen}, {witness}, {caller}, {live}, {owner})"

    check("currentAdmission", can_admit(selection, acceptance, active))
    check("decoyAdmission", f"not {can_admit(decoy_selection, acceptance, active)}")
    check("noSelectionWitness", f"not {can_admit(selection, '()', active)}")
    check("mismatchedSelectionClosure", f"not {can_admit(selection, conflicting_acceptance, active)}")
    check("foreignAdmission", f"not {can_admit(selection, acceptance, active, other_project)}")
    check("conflictingOwnerAuthority",
          f"not {can_admit(selection, acceptance, active, owner=conflicting_acceptance)}")
    launch = add("effectRequest", "EarlySimulationLaunch", items={"selected": selection, "admitted": target})
    launch_call = add("earlyLaunch", "EarlySimulationCall", items={"exchange": exchange("effectExchange", "launch"),
                                                                 "launch": launch})

    def admission(name, authority):
        return add(name, "EarlySimulationAdmissionBinding", {"invocationId": "acceptedAttempt"},
                   {"selected": selection, "scenarioAuthority": authority})

    bound_admission = admission("gatewayAdmission", active)
    absent_admission = admission("gatewayAdmissionWithoutAuthority", None)
    for label, saved_value, gateway_admission, expected in (
        ("currentEffect", active, bound_admission, True),
        ("retirementBeforeEffect", retired, bound_admission, False),
        ("replacementBeforeEffect", fresh, bound_admission, False),
        ("newClosureBeforeEffect", conflicting, bound_admission, False),
        ("missingAuthority", active, absent_admission, False),
    ):
        polarity = "" if expected else "not "
        check(label, f"{polarity}HasCurrentEarlyScenarioEffect({launch_call}, "
              "EarlySimulationLaunchLane::earlySimulation, true, "
              f'"acceptedAttempt", {reviewer}, {gateway_admission}, {saved_value}, {acceptance})')

    check("cannotUseGenericLane", f"not HasCurrentEarlyScenarioEffect({launch_call}, "
          "EarlySimulationLaunchLane::genericForwarding, true, "
          f'"acceptedAttempt", {reviewer}, {bound_admission}, {active}, {acceptance})')

    bound = (f"BindAuthorizedEarlyRunnerLaunch({launch_call}, EarlySimulationLaunchLane::earlySimulation, "
             f'true, "acceptedAttempt", {reviewer}, {bound_admission}, {active}, {acceptance})')
    fixture.blocks.append(f"item gatewayRunnerBinding : EarlySimulationRunnerLaunch[0..1] = {bound};")
    runner = "gatewayRunnerBinding"
    check("authorizedRunnerIssued", f"{runner}->notEmpty() and MatchesBoundEarlyRunnerLaunch({runner}, {runner})")
    decoy_runner = add("alternativeRunnerLaunch", "EarlySimulationRunnerLaunch", items={
        "target": target, "agreedScenario": "canonicalTermsRequest", "executableScenario": conflicting_proof,
    })
    check("alternateClosureNeverDispatched", f"not MatchesBoundEarlyRunnerLaunch({runner}, {decoy_runner})")
    actual_scope = add("actualMaterializedScope", "EvidenceScope", {
        "projectId": "project", "snapshotId": "exact-assembled-closure",
    })
    materialized = add("actualMaterializedModel", "BoundModelSelection",
                       {"modelEntry": "model/system_model.sysml"}, {"scope": actual_scope})
    entry = add("observedEntry", "UC01EarlyStart", {"runId": "actual-run"}, {"target": target})
    for label, model, proof, expected in (
        ("observedClosure", materialized, verified, True),
        ("baseInsteadOfClosure", "canonicalTermsModel", verified, False),
        ("differentClosureAtEntry", materialized, conflicting_proof, False),
        ("missingClosureObservation", materialized, None, False),
    ):
        evidence = add(label + "Start", "EarlySimulationRunnerStart",
                       items={"model": model, "run": entry, "observedClosure": proof})
        polarity = "" if expected else "not "
        check(label, f"{polarity}MatchesExecutedEarlyScenario({runner}, {runner}, {materialized}, {evidence})")

    alt_start = add("matchingAlternativeStart", "EarlySimulationRunnerStart",
                    items={"model": materialized, "run": entry, "observedClosure": conflicting_proof})
    check("consistentWrongClosureStillRejected",
          f"not MatchesExecutedEarlyScenario({runner}, {decoy_runner}, {materialized}, {alt_start})")

    initial_issue = change("issueFirst", expected=None, issue=scope)
    issue_with_wrong_key = change("issueMismatchedKey", expected=None, issue=older_scope)
    check("issueWithoutIndependentWitness",
          f"CompareAndIssueScenarioOffer((), {initial_issue}, (), {protected}, true, {reviewer})->isEmpty()")
    witness = "observedCheckedOffer.witness"
    check("staleIssueOffer", f"CompareAndIssueScenarioOffer((), {issue_with_wrong_key}, {witness}, "
                            f"{protected}, true, {reviewer})->isEmpty()")
    check("differentOwnerCannotIssue", f"CompareAndIssueScenarioOffer((), {initial_issue}, {witness}, "
                                     f"{protected}, false, {reviewer})->isEmpty()")
    check("sharedRouteCannotIssue", f"CompareAndIssueScenarioOffer((), {initial_issue}, {witness}, "
                                   f"{shared}, true, {reviewer})->isEmpty()")
    check("emptyToCheckedPending", "persistedPending.record->notEmpty() and "
                                  "persistedPending.record.accepted->isEmpty()")
    latest_checked = f"ReadIssuedScenarioOffer({reviewer}, {scope}, persistedPending.record)"
    check("pendingReadBeforeVote", f"{latest_checked}->notEmpty()")
    check("readingPendingCannotRun", f"ReadScenarioAgreementAuthority({reviewer}, {target}, persistedPending.record)->isEmpty()")
    check("duplicateInitialIssueCannotReplace",
          f"CompareAndIssueScenarioOffer(persistedPending.record, {initial_issue}, {witness}, "
          f"{protected}, true, {reviewer})->isEmpty()")
    check("protectedAgreementAfterPersist",
          "captureFromPending.scenarioAgreement->notEmpty() and "
          f"CompareScenarioAgreementChange({reviewer}, persistedPending.record, "
          "new UC01ScenarioAgreementChange(expected = persistedPending.record.review, "
          "acceptAgreement = captureFromPending.scenarioAgreement), ()) == UC01ScenarioAgreementOutcome::recorded")

    def early_intent(label, selected_target):
        return add(label, "UC01EarlyIntent", {
            "requester": "UC01Actor::engineer", "explicitlyRequested": True, "authenticatedAndAuthorized": True,
        }, {"target": selected_target})

    original_intent = early_intent("earlyIntentA", target)
    selected_a = "selectA.request"
    live_a = "storedA.record"

    def select_authority(label, chosen, intent, owner):
        return f"""then action {label} {{
    out item request : EarlySimulationAdmission;
    first start; then action rememberSelection {{
        assign request := new EarlySimulationAdmission(selected = {chosen}, intent = {intent},
            atSelection = {read_owner(chosen + ".target", owner)});
    }} then done;
}}"""

    def persist_agreement(label, pending, evidence):
        return f"""then action {label} {{
    out item record : UC01ScenarioAgreementRecord[0..1] = ();
    first start; then action retainProtectedAcceptance {{
        if CompareScenarioAgreementChange({reviewer}, {pending},
            new UC01ScenarioAgreementChange(expected = {pending}.review,
                acceptAgreement = {evidence}), ()) == UC01ScenarioAgreementOutcome::recorded {{
            assign record := new UC01ScenarioAgreementRecord(review = {pending}.review,
                checkedOffer = {pending}.checkedOffer, accepted = {evidence});
        }}
    }} then done;
}}"""

    def bind_admission(label, request, live, owner):
        owner_read = read_owner(request + ".selected.target", owner)
        return f"""then action {label} {{
    out item admittedRecord : EarlySimulationAdmissionBinding[0..1] = ();
    first start; then action admit {{
        if {can_admit(request + ".selected", request + ".atSelection", live, owner=owner_read)} {{
            assign admittedRecord := new EarlySimulationAdmissionBinding(invocationId = {request}.selected.target.attemptId,
                selected = {request}.selected, scenarioAuthority = {live});
        }}
    }} then done;
}}"""

    def bound_launch(call, admission, live, owner, invocation="acceptedAttempt"):
        return (f"BindAuthorizedEarlyRunnerLaunch({call}, EarlySimulationLaunchLane::earlySimulation, "
                f'true, "{invocation}", {reviewer}, {admission}, {live}, {owner})')

    a_owner = read_owner(target, "reviewOccurrence")

    check("selectedAAdmittedBeforeRetirement", "admitA.admittedRecord->notEmpty() and " +
          f'{selected_a}.atSelection.reviewedOffer.offerId == "{offer_id}"')
    check("retiredAProducesNoLaunch",
          f"{bound_launch(launch_call, 'admitA.admittedRecord', 'storedRetirement.record', a_owner)}->isEmpty()")
    check("unavailableFreshReadProducesNoLaunch",
          f"{bound_launch(launch_call, 'admitA.admittedRecord', '()', acceptance)}->isEmpty()")
    check("queuedRetirementLeavesOldRecordReadable", "pendingRetirement.oldRecordActive")
    check("queuedRetirementBlocksAdmission", "pendingRetirement.admissionDenied")
    check("queuedRetirementBlocksEffect", "pendingRetirement.launch->isEmpty()")

    held_revision = fixture.revision("heldRevision", "Interfaces")
    held_slice = fixture.artifact("heldScopeSlice", "architectureAndInterfaces")
    fixture.step("stageWithholding", held_revision, "fp-heldRevision", [held_slice], [held_slice],
                 inputs=["needsRevision", revision], choice="withhold")
    reopen_reply = add("realReopenReply", "UC01ReopenReply", {
        "responder": "UC01Actor::engineer", "withheldOfferId": "stageWithholdingAttempt",
        "earlierOfferId": offer_id, "reopen": True,
    })
    reopen_feedback = add("realReopenFeedback", "UC01ReviewFeedback", {
        "offerId": "stageWithholdingAttempt", "kind": "UC01FeedbackKind::affectsEarlierApproval",
        "earlierOfferId": offer_id,
    }, {"reopening": reopen_reply})

    replacement_revision = fixture.revision("revisedDraft", "Behaviour")
    fixture.step("replacementStage", replacement_revision, "fp-revisedDraft", ["behaviourSlice"],
                 ["behaviourSlice"], inputs=["needsRevision"], prior=revision)
    replacement_offer = add("expectedReplacementOffer", "UC01ApprovalOffer",
                            {"offerId": "replacementStageAttempt"}, {"draft": "replacementStageDraft"})
    replacement_scope = add("expectedReplacementScope", "UC01ScenarioReviewScope",
                            items={"reviewer": reviewer, "offer": replacement_offer})
    replacement_proof = verify("verifiedReplacement", terms="otherOverlay", rev=replacement_revision)
    replacement_issue = change("issueReplacement", expected=scope, issue=replacement_scope)
    replacement_wrong_previous = change("issueAgainstWrongPrevious", expected=older_scope, issue=replacement_scope)
    new_witness = "replacementWitness.checked"
    check("ownerAuthorizedAtomicRetirement", "storedRetirement.record.retiredBy->notEmpty()")
    check("forgedCompareBeforeOwnerWitness", f"CompareScenarioAgreementChange({reviewer}, {active}, "
          f"{record_retirement}, beforeOwnerRetirement.witness) == UC01ScenarioAgreementOutcome::unavailable")
    check("retireReplaceUnderWitness", "replacementPending.record->notEmpty() and "
          f"replacementPending.record.review.offer.offerId == {replacement_offer}.offerId")
    check("mustRetirePriorScope", f"CompareAndIssueScenarioOffer({active}, {replacement_issue}, {new_witness}, "
                                 f"{protected}, true, {reviewer})->isEmpty()")
    check("wrongPreviousScopeCannotReplace",
          f"CompareAndIssueScenarioOffer(storedRetirement.record, {replacement_wrong_previous}, "
          f"{new_witness}, {protected}, true, {reviewer})->isEmpty()")
    check("replacementCannotBypassAbsenceCompare",
          f"CompareAndIssueScenarioOffer((), {replacement_issue}, {new_witness}, "
          f"{protected}, true, {reviewer})->isEmpty()")
    check("otherOwnerCannotRetire",
          f"ReadOwnerRetirementWitness(reviewOccurrence, {shared}, true, {reviewer})->isEmpty()")

    fixture.step("sameRevisionStage", revision, "fp-designRevision", ["behaviourSlice"], None,
                 inputs=["needsRevision"], prior=revision, draft_id=draft_id)
    reissued_offer = add("sameRevisionOffer", "UC01ApprovalOffer",
                         {"offerId": "sameRevisionStageAttempt"}, {"draft": "sameRevisionStageDraft"})
    reissued_scope = add("sameRevisionScope", "UC01ScenarioReviewScope",
                          items={"reviewer": reviewer, "offer": reissued_offer})
    reissued_issue = change("issueSameRevisionOffer", expected=scope, issue=reissued_scope)
    reissued_exchange = exchange("sameRevisionExchange", "validate-reissued")
    reissued_request = add("sameRevisionPreflightRequest", "UC01ScenarioClosureRequest",
                           items={"offer": reissued_offer, "proposed": exact_terms})
    reissued_call = add("sameRevisionValidation", "ModelEvidenceCall",
                        {"modelEntry": "model/system_model.sysml", "operation": "UC01Fixture::validateOperation"},
                        {"scope": "canonicalTermsScope", "exchange": reissued_exchange, "draft": [],
                         "scenarioClosure": reissued_request})
    reissued_result = validation_result("sameRevisionPreflight", correlated=reissued_exchange,
                                        response_offer="sameRevisionStageAttempt")
    reissued_preflight = (f"BindReviewedScenarioPreflight({reissued_call}, {reissued_result}, "
                         f"{protected}, true, {reviewer})")
    reissued_vote = review_command("agreementOnReissuedOffer", "displayedScenario",
                                   offer="sameRevisionStageAttempt")
    reissued_read = f"ReadIssuedScenarioOffer({reviewer}, {reissued_scope}, sameRevisionPending.record)"
    reissued_target = add("reissuedTarget", "UC01EarlyTarget", {"attemptId": "reissuedAttempt", "scenarioId": scenario_id},
                           {"revision": revision})
    reissued_selection = add("reissuedSelection", "UC01EarlySelection",
                               items={"target": reissued_target, "scenario": "canonicalTermsRequest"})
    reissued_intent = early_intent("earlyIntentB", reissued_target)
    reissued_launch = add("reissuedLaunchRequest", "EarlySimulationLaunch",
                          items={"selected": reissued_selection, "admitted": reissued_target})
    reissued_launch_call = add("reissuedLaunch", "EarlySimulationCall", items={
        "exchange": exchange("reissuedEffectExchange", "launch-reissued", "reissuedAttempt"),
        "launch": reissued_launch,
    })
    live_b = "storedB.record"
    b_owner = read_owner(reissued_target, "sameRevisionOccurrence")
    b_owner_at_old_target = read_owner(target, "sameRevisionOccurrence")
    check("retiredAndReissuedWithSameTarget", "storedRetirement.record.retiredBy->notEmpty() and "
          f'{live_b}.review.offer.offerId == "sameRevisionStageAttempt" and '
          f"SameRevision({live_b}.accepted.verified.revision, {selected_a}.atSelection.verified.revision) and "
          f"SameScenarioTerms({live_b}.accepted.verified.terms, {selected_a}.atSelection.verified.terms)")
    check("oldSelectionCannotUseReplacementAdmission",
          f"not {can_admit(selected_a + '.selected', selected_a + '.atSelection', live_b, owner=b_owner_at_old_target)}")
    check("oldAdmissionCannotUseReplacementEffect",
          f"{bound_launch(launch_call, 'admitA.admittedRecord', live_b, b_owner_at_old_target)}->isEmpty()")
    check("freshReplacementExecutes", "admitB.admittedRecord->notEmpty() and enterB.launch->notEmpty() and "
          f"SameScenarioTerms(enterB.launch.executableScenario.terms, {live_b}.accepted.verified.terms)")
    check("consumedReplacementCannotEnterAgain",
          f"{bound_launch(reissued_launch_call, 'enterB.unconsumed', live_b, b_owner, 'reissuedAttempt')}->isEmpty()")

    fixture.blocks.append(f"""part reviewOccurrence : UC01ScenarioReviewOccurrence {{
    exhibit state :>> life {{ ref item :>> currentReview = {scope}; }}
}}
part sameRevisionOccurrence : UC01ScenarioReviewOccurrence {{
    exhibit state :>> life {{ ref item :>> currentReview = {reissued_scope}; }}
}}""")
    before_issue, before_retirement, after_retirement = (
        producer_probe(fixture, check) if producer_probe else ("", "", "")
    )
    steps = f"""
then action reviewNeeds : DesignNewSystemWorkflow {{
    in item :>> request = new UC01DesignRequest(problemInput = problem, needsInput = needs,
        projectOrderInput = ("Needs", "Behaviour", "Interfaces", "Final validation"),
        stagePlans = (firstStage));
}}
then action prepareActualOffer : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = matchingAgreementStagePlan,
        current = reviewNeeds.designResult.stageEvidence.ledger,
        order = ("Needs", "Behaviour", "Interfaces"), expectedStage = "Behaviour",
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action observedCheckedOffer {{
    out item witness : UC01CheckedScenarioOffer[0..1];
    first start; then action capture {{
        assign witness := CaptureCheckedScenarioOffer(prepareActualOffer.stageReview, {proposal},
            {closure}, {protected}, true, {reviewer});
    }} then done;
}}
{before_issue}
then action persistedPending {{
    out item record : UC01ScenarioAgreementRecord[0..1];
    first start; then action commit {{
        assign record := CompareAndIssueScenarioOffer((), {initial_issue}, {witness},
            {protected}, true, {reviewer});
    }} then done;
}}
then action captureFromPending : ProcessProtectedScenarioReview {{
    in item :>> stageInputs = new UC01ReviewCall(plan = matchingAgreementStagePlan,
        current = reviewNeeds.designResult.stageEvidence.ledger,
        order = ("Needs", "Behaviour", "Interfaces"), expectedStage = "Behaviour",
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
    in item :>> scenarioReview = BindScenarioReviewDecision({positive}, {reviewer},
        persistedPending.record.review, {latest_checked}.proposal, {latest_checked}.verified);
    in ref part :>> reviewOwner = reviewOccurrence;
}}
then accept after 1 [SI::s];
{persist_agreement("storedA", "persistedPending.record", "captureFromPending.scenarioAgreement")}
{select_authority("selectA", selection, original_intent, "reviewOccurrence")}
{bind_admission("admitA", selected_a, live_a, "reviewOccurrence")}
{before_retirement}
then action prepareWithheld : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = stageWithholdingPlan,
        current = prepareActualOffer.stageReview.current,
        order = ("Needs", "Behaviour", "Interfaces"), expectedStage = "Interfaces",
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action beforeOwnerRetirement {{
    out item witness : UC01ScenarioAgreementRetirement[0..1];
    first start; then action before {{ assign witness := {owner_retirement}; }} then done;
}}
then action approveReopening : RespondToWithheldApproval {{
    in item :>> withheldReview = prepareWithheld.stageReview;
    in item :>> feedback = {reopen_feedback};
    in attribute :>> order = ("Needs", "Behaviour", "Interfaces");
}}
then action applyOwnerRetirement : ApplyAuthorizedScenarioReopening {{
    in ref part :>> ownerReview = reviewOccurrence;
    in item :>> feedbackResult = approveReopening.feedbackResult;
}}
then action pendingRetirement {{
    out attribute oldRecordActive : Boolean = false;
    out attribute admissionDenied : Boolean = false;
    out item launch : EarlySimulationRunnerLaunch[0..1] = ();
    first start; then action checkBeforeNotice {{
        assign oldRecordActive := reviewOccurrence.life.invalidated and
            reviewOccurrence.life.retainedAgreement->notEmpty() and
            ReadScenarioAgreementAuthority({reviewer}, {target}, {live_a})->notEmpty();
        assign admissionDenied := not {can_admit(selected_a + ".selected", selected_a + ".atSelection", live_a, owner=a_owner)};
        assign launch := {bound_launch(launch_call, "admitA.admittedRecord", live_a, a_owner)};
    }} then done;
}}
then action storedRetirement {{
    out item record : UC01ScenarioAgreementRecord[0..1] = ();
    first start; then action compareRetirement {{
        if CompareScenarioAgreementChange({reviewer}, {live_a}, {record_retirement}, {owner_retirement})
            == UC01ScenarioAgreementOutcome::retired {{
            assign record := new UC01ScenarioAgreementRecord(review = {scope},
                checkedOffer = persistedPending.record.checkedOffer, accepted = captureFromPending.scenarioAgreement,
                retiredBy = {owner_retirement});
        }}
    }} then done;
}}
then action prepareReissuedOffer : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = sameRevisionStagePlan,
        current = prepareWithheld.stageReview.current, order = ("Needs", "Behaviour", "Interfaces"),
        expectedStage = "Behaviour", reopened = approveReopening.feedbackResult.earlierApproval,
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action sameRevisionPending {{
    out item record : UC01ScenarioAgreementRecord[0..1] = ();
    first start; then action issue {{
        assign record := CompareAndIssueScenarioOffer(storedRetirement.record, {reissued_issue},
            CaptureCheckedScenarioOffer(prepareReissuedOffer.stageReview, {proposal}, {reissued_preflight},
                {protected}, true, {reviewer}), {protected}, true, {reviewer});
    }} then done;
}}
then action captureReissuedAgreement : ProcessProtectedScenarioReview {{
    in item :>> stageInputs = new UC01ReviewCall(plan = sameRevisionStagePlan,
        current = prepareWithheld.stageReview.current, order = ("Needs", "Behaviour", "Interfaces"),
        expectedStage = "Behaviour", reopened = approveReopening.feedbackResult.earlierApproval,
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
    in item :>> scenarioReview = BindScenarioReviewDecision({reissued_vote}, {reviewer},
        sameRevisionPending.record.review, {reissued_read}.proposal, {reissued_read}.verified);
    in ref part :>> reviewOwner = sameRevisionOccurrence;
}}
then accept after 1 [SI::s];
{persist_agreement("storedB", "sameRevisionPending.record", "captureReissuedAgreement.scenarioAgreement")}
{select_authority("selectB", reissued_selection, reissued_intent, "sameRevisionOccurrence")}
{bind_admission("admitB", "selectB.request", live_b, "sameRevisionOccurrence")}
then action enterB {{
    out item launch : EarlySimulationRunnerLaunch[0..1] = ();
    out item unconsumed : EarlySimulationAdmissionBinding[0..1] = ();
    first start; then action checkAndConsume {{
        assign unconsumed := admitB.admittedRecord;
        assign launch := {bound_launch(reissued_launch_call, "unconsumed", live_b, b_owner, "reissuedAttempt")};
        if launch->notEmpty() {{ assign unconsumed := (); }}
    }} then done;
}}
then action prepareReplacement : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = replacementStagePlan,
        current = prepareWithheld.stageReview.current, order = ("Needs", "Behaviour", "Interfaces"),
        expectedStage = "Behaviour", reopened = approveReopening.feedbackResult.earlierApproval,
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action replacementWitness {{
    out item checked : UC01CheckedScenarioOffer[0..1];
    first start; then action capture {{
        assign checked := CaptureCheckedScenarioOffer(prepareReplacement.stageReview, {conflicting_proposal},
            {replacement_proof}, {protected}, true, {reviewer});
    }} then done;
}}
then action replacementPending {{
    out item record : UC01ScenarioAgreementRecord[0..1];
    first start; then action compareReplace {{
        assign record := CompareAndIssueScenarioOffer(storedRetirement.record, {replacement_issue},
            {new_witness}, {protected}, true, {reviewer});
    }} then done;
}}
"""

    held_again_revision = fixture.revision("heldAgainRevision", "Interfaces")
    fixture.step("stageWithholdingAgain", held_again_revision, "fp-heldAgainRevision", [held_slice], [held_slice],
                 inputs=["needsRevision", replacement_revision], prior=held_revision, choice="withhold")
    reopen_again = add("reopenReplacementReply", "UC01ReopenReply", {
        "responder": "UC01Actor::engineer", "withheldOfferId": "stageWithholdingAgainAttempt",
        "earlierOfferId": "replacementStageAttempt", "reopen": True,
    })
    reopen_replacement = add("reopenReplacementFeedback", "UC01ReviewFeedback", {
        "offerId": "stageWithholdingAgainAttempt", "kind": "UC01FeedbackKind::affectsEarlierApproval",
        "earlierOfferId": "replacementStageAttempt",
    }, {"reopening": reopen_again})

    newest_revision = fixture.revision("newestDraft", "Behaviour")
    fixture.step("newestStage", newest_revision, "fp-newestDraft", ["behaviourSlice"], ["behaviourSlice"],
                 inputs=["needsRevision"], prior=replacement_revision)
    newest_offer = add("expectedNewestOffer", "UC01ApprovalOffer",
                       {"offerId": "newestStageAttempt"}, {"draft": "newestStageDraft"})
    newest_scope = add("expectedNewestScope", "UC01ScenarioReviewScope",
                       items={"reviewer": reviewer, "offer": newest_offer})
    newest_proof = verify("verifiedNewest", terms="otherClosure", rev=newest_revision)
    newest_proposal = add("newestProposal", "UC01EarlyScenarioProposal",
                          items={"reviewer": reviewer, "terms": "otherClosure"})
    newest_issue = change("issueNewest", expected=replacement_scope, issue=newest_scope)
    stale_rebased = change("rebaseHistoricalOffer", expected=replacement_scope, issue=scope)
    replacement_retirement = add("replacementRetirement", "UC01ScenarioAgreementRetirement",
                                 {"cause": "UC01ScenarioRetirementCause::reopened"},
                                 {"previous": replacement_scope})
    retire_replacement = change("retireReplacement", expected=replacement_scope,
                                retirement=replacement_retirement)
    actual_replacement_retirement = f"ReadOwnerRetirementWitness(replacementOccurrence, {protected}, true, {reviewer})"
    check("replacementActuallyRetired", "storedReplacementRetirement.record.retiredBy->notEmpty()")
    check("genuinePriorOfferIsOlder",
          "observedCheckedOffer.witness.validationSequence < replacementWitness.checked.validationSequence")
    check("rebasedStaleGenuineIssueRejected",
          f"CompareAndIssueScenarioOffer(storedReplacementRetirement.record, {stale_rebased}, "
          f"{witness}, {protected}, true, {reviewer})->isEmpty()")
    check("newerIssueAfterRetiringReplacement",
          "newestPending.record->notEmpty() and "
          "newestPending.record.checkedOffer.validationSequence > "
          "storedReplacementRetirement.record.checkedOffer.validationSequence")

    fixture.blocks.append(f"""part replacementOccurrence : UC01ScenarioReviewOccurrence {{
    exhibit state :>> life {{ ref item :>> currentReview = {replacement_scope}; }}
}}""")
    steps += f"""
then action prepareWithheldAgain : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = stageWithholdingAgainPlan,
        current = prepareReplacement.stageReview.current,
        order = ("Needs", "Behaviour", "Interfaces"), expectedStage = "Interfaces",
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action approveReopeningReplacement : RespondToWithheldApproval {{
    in item :>> withheldReview = prepareWithheldAgain.stageReview;
    in item :>> feedback = {reopen_replacement};
    in attribute :>> order = ("Needs", "Behaviour", "Interfaces");
}}
then action applyReplacementRetirement : ApplyAuthorizedScenarioReopening {{
    in ref part :>> ownerReview = replacementOccurrence;
    in item :>> feedbackResult = approveReopeningReplacement.feedbackResult;
}}
then action storedReplacementRetirement {{
    out item record : UC01ScenarioAgreementRecord[0..1] = ();
    first start; then action compareRetirement {{
        if CompareScenarioAgreementChange({reviewer}, replacementPending.record, {retire_replacement},
            {actual_replacement_retirement}) == UC01ScenarioAgreementOutcome::retired {{
            assign record := new UC01ScenarioAgreementRecord(review = replacementPending.record.review,
                checkedOffer = replacementPending.record.checkedOffer,
                retiredBy = {actual_replacement_retirement});
        }}
    }} then done;
}}
then action prepareNewest : ReviewCurrentStage {{
    in item :>> reviewCall = new UC01ReviewCall(plan = newestStagePlan,
        current = prepareWithheldAgain.stageReview.current, order = ("Needs", "Behaviour", "Interfaces"),
        expectedStage = "Behaviour", reopened = approveReopeningReplacement.feedbackResult.earlierApproval,
        capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
}}
then action newestWitness {{
    out item checked : UC01CheckedScenarioOffer[0..1];
    first start; then action capture {{
        assign checked := CaptureCheckedScenarioOffer(prepareNewest.stageReview, {newest_proposal},
            {newest_proof}, {protected}, true, {reviewer});
    }} then done;
}}
then action newestPending {{
    out item record : UC01ScenarioAgreementRecord[0..1];
    first start; then action compareReplace {{
        assign record := CompareAndIssueScenarioOffer(storedReplacementRetirement.record, {newest_issue},
            newestWitness.checked, {protected}, true, {reviewer});
    }} then done;
}}
"""

    steps += after_retirement

    pins = {f"passed{index}": (name, condition) for index, (name, condition) in enumerate(checks.items(), 1)}
    fixture.blocks.append("\n".join([
        "action checkScenarioInterfaces {", *(f"out attribute {pin} : Boolean = false;" for pin in pins),
        "first start;", steps, "then action check {",
        *(f"assign {pin} := {condition};" for pin, (_, condition) in pins.items()),
        "} then done;", "}",
    ]))
    flags = ["-trace"] if producer_probe else []
    report, = invoke(sysml, [root / "model"],
                     [*flags, "-schedule", "declared", "-instantiate", "UC01Fixture::reviewOccurrence", "-instantiate",
                      "UC01Fixture::replacementOccurrence", "-instantiate", "UC01Fixture::sameRevisionOccurrence",
                      "-action", "UC01Fixture::checkScenarioInterfaces", "-advance", "4"],
                     fixture.render(), [root / "tests/model/UC01_workflow_fixtures.sysml"])
    outputs = {item["name"]: item["value"] for item in report["values"]}
    failed = [name for pin, (name, _) in pins.items() if outputs.get(pin) != "true"]
    if failed:
        raise SystemExit(f"UC01 protected interface observations failed: {', '.join(failed)}")
    print(f"UC01 scenario agreement interfaces: {len(pins)} modeled controls passed.")
    return report, fixture.render()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml")
    args = parser.parse_args()
    check_interfaces(args.sysml, Path(__file__).resolve().parents[2])
