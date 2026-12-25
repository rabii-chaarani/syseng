"""Evidence for handwritten owner operations outside the generated table inventory."""

from hashlib import sha256

from owner_evidence import BROKER, operation, run_case


OWNER_INPUTS = "07a7e86d351acdc56d5b97648743224359327cb418b00c55855952c61d5ca73c"
REVIEW = "SysengUC01ScenarioAgreementOwner::ProcessProtectedScenarioReview"
PROJECTION = "SysengUC01ScenarioAgreementRetirement::ProjectScenario"
RETIREMENT = "SysengUC01ScenarioRetirementOwner::"
REOPEN = RETIREMENT + "ApplyAuthorizedScenarioReopening"
SUPERSEDE = RETIREMENT + "ApplyCommittedScenarioSupersession"
INVALIDATE = RETIREMENT + "InvalidateWitnessedAuthority"
DELIVER = RETIREMENT + "DispatchWitnessedScenarioRetirement"
EDIT = "SysengUC01GovernedDraftEffectOrder::OrderGovernedDraftEdit"
REPLY = "SysengUC01GovernedDraftReplyOrder::OrderGovernedDraftEditAndReply"
IMPACT = "SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence"
ASSESS = "SysengUC12ChangeEvidenceLifecycle::UC12EvidenceInvocationLifecycle::assessing::evaluate::"

RECORDS = BROKER + "/projectRecords"
NATIVE = "tests/Syseng/broker/gateway/UC15"
UC12 = "tests/Syseng/broker/codeEvidence/UC12"
TERMINAL = "codeEvidence/impact_assessment.go"
IMPACT_FILE = "codeEvidence/impact_owner.go"
SCENARIO = "projectRecords/scenario_review.go"
DESIGN = "designControl/governed_design.go"
PROJECT = "designControl/scenario_review.go"
UPDATES = "projectRecords/scenario_updates.go"

# A concrete call or branch, and the behavioral test that checks its result.
CASES = {
    # Only the no-write, unavailable reply has a qualified native branch.
    (RECORDS, "TestNativeMissingInventoryPreservesHead"): [
        (REPLY + "::settleReply", "gateway/source_publication_write.go", "return sourceEffectProduced, nil"),
    ],
    (UC12, "TestMilestone5UC12OwnerStagesPartialWhenOnlyChangeEvidenceIsMissing"): [
        (IMPACT + "::reportPartial", TERMINAL,
         "return impactTerminal{state: impactPartialReported, assessment: assessment}"),
        (ASSESS + "retainReply", TERMINAL,
         "assessment := impactAssessment{trace: trace, unresolvedChangeEvidence: slices.Clone(unresolvedChangeEvidence)}"),
        (ASSESS + "assess", IMPACT_FILE, "terminal := retainImpactTerminal(trace, gaps)"),
        (IMPACT + "::trace", IMPACT_FILE, "trace, err := runImpactLifecycle(ctx, repository, change)"),
    ],
    (UC12, "TestMilestone5UC12OwnerAppliesQualifiedProposedDeltaWithSupportingPaths"): [
        (IMPACT + "::reportComplete", TERMINAL,
         "return impactTerminal{state: impactCompleteReported, assessment: assessment}"),
        (IMPACT, TERMINAL, "assessment.incomplete = trace.Incomplete || len(assessment.unresolvedChangeEvidence) > 0"),
    ],
    (RECORDS, "TestScenarioReview/accept"): [
        (REVIEW, "designControl/checked_review.go", "return s.reviewWithContext(ctx, cmd)"),
        (REVIEW + "::review", "designControl/checked_review.go",
         "return api.ReviewReceipt{Outcome: api.UC01OutcomeAccepted, ScenarioOutcome: scenario}"),
        (REVIEW + "::observeProtectedResult", "designControl/scenario_review.go", "s.Scenario.Accepted = &accepted"),
        (REVIEW + "::publishReview", SCENARIO,
         "return writeDesignRows(ctx, write, p, []designRow{{scenarioReviewKind, stage, record}})"),
    ],
    (RECORDS, "TestDesignFlow/upstream_scenario"): [
        (REOPEN, "designControl/checked_review.go", "s.scenarioUpdates = updates"),
        (REOPEN + "::project", "designControl/checked_review.go",
         "updates := s.scenarioReopeningUpdates(c.ApprovedRevision)"),
        (PROJECTION + "Reopening", PROJECT, "for _, approval := range slices.Backward(s.Ledger.Approved) {"),
        (PROJECTION + "Reopening::observeReopening", PROJECT,
         "return scenarioRetirementUpdates(scenario.Review, scenario.CheckedOffer, bc.UC01ScenarioRetirementCauseReopened)"),
        (REOPEN + "::invalidate", SCENARIO, "return applyScenarioRetirementUpdates(ctx, write, p, after.ScenarioUpdates)"),
    ],
    (RECORDS, "TestDesignFlow/open_scenario"): [
        (SUPERSEDE, DESIGN, "o.Reassessment = &designwork.Reassessment{Before: h.Ledger, After: next, ScenarioUpdates: updates}"),
        (SUPERSEDE + "::project", DESIGN,
         "updates := projectScenarioSupersession(record, record.Review.Reviewer, h.Ledger, next, nil)"),
        (PROJECTION + "Supersession", PROJECT, "retire = true"),
        (PROJECTION + "Supersession::observeSupersession", PROJECT,
         "return scenarioRetirementUpdates(scope, scenario.CheckedOffer, bc.UC01ScenarioRetirementCauseSuperseded)"),
        (SUPERSEDE + "::invalidate", SCENARIO,
         "return applyScenarioRetirementUpdates(ctx, write, project, updates)"),
    ],
    # Invalidation and delivery share one transaction. Require the real
    # correction and its owner-projected witness, including the handoff.
    (RECORDS, "TestDesignFlow/withheld_scenario"): [
        (INVALIDATE, PROJECT, "updates.RetirementWitnesses = append(updates.RetirementWitnesses, projected.RetirementWitnesses[0])"),
        (INVALIDATE + "::invalidateAuthority", UPDATES, "records[i].RetiredBy = &change.notice"),
        (DELIVER, DESIGN, "o.Reassessment = &designwork.Reassessment{Before: h.Ledger, After: state.Ledger, AffectedStages: slices.Clone(affected), ScenarioUpdates: state.scenarioUpdates}"),
        (DELIVER + "::deliverNotice", UPDATES, "records[i].Accepted = nil"),
    ],
    (RECORDS, "TestDesignFlow/edited"): [
        (EDIT, DESIGN, "src, disposition, err := editDraftWithDisposition(d.Records, o, ctx, a, check)"),
        (EDIT + "::prepareSuccessor", DESIGN, "o.Reassessed = &state.Ledger"),
        (EDIT + "::establishPreparation", DESIGN, "o, err := observeDraft(ctx, h, call, affected, session)"),
        (EDIT + "::continueScheduledReview", DESIGN, "stage, state := CheckRegisteredReview(ctx, *read, exchange(), session.Validation)"),
        (REPLY, "gateway/submit_design.go", "err = g.runDesignEffect(ctx, host, d, func(a api.AgentAttempt, check func() first.Check) (string, error) {"),
        (REPLY + "::processDraft", "gateway/submit_design.go", "stage, review, disposition, err = design.SubmitWithDisposition(ctx, a, frozen, check)"),
    ],
    (RECORDS, "TestDraftWriteDispositionUnknownCommitReconcile"): [
        (EDIT + "::markWriteUnknown", "projectRecords/first_needs_fence.go",
         "return bc.UC01DraftWriteDispositionUnknown, err"),
    ],
    (RECORDS, "TestDraftWriteDispositionFailedRollback"): [
        (EDIT + "::reportFailedWrite", "projectRecords/first_needs_fence.go",
         "return bc.UC01DraftWriteDispositionFailed, err"),
    ],
    (RECORDS, "TestDraftWriteDispositionAuthorityDenial"): [
        (EDIT + "::denyEdit", "projectRecords/draft_commit.go", "return id, designwork.ErrDraftPermissionDenied"),
    ],
    (RECORDS, "TestDraftWriteDispositionStaleSuppression"): [
        (EDIT + "::suppressEdit", "projectRecords/first_needs_fence.go", "if !write.attempted {\nreturn bc.UC01DraftWriteDispositionNoAttempt, err"),
    ],
    (RECORDS, "TestDraftGateway/allow"): [
        (EDIT + "::compareAndCommit", "projectRecords/draft_commit.go",
         "return persistDraft(ctx, write, *p, version)"),
        (EDIT + "::recheckEffect", "gateway/first_needs_policy.go", "decision, err := a.checkCurrentPublication(ctx, p)"),
        (EDIT + "::readBackCommittedSource", "projectRecords/draft_settlement.go",
         "source, err = readRecord[bc.UC01WorkingDraftSource](ctx, tx, project, \"\", \"\", draftSource, o.Draft.Revision.StageName)"),
    ],
}


def identity(actions, qualified):
    found = [key for key, name in actions.items() if name == qualified]
    if len(found) != 1:
        raise ValueError(f"Unknown or ambiguous owner action: {qualified}")
    return found[0]


def owner_inputs(root):
    files = {BROKER + "/" + path for entries in CASES.values() for _, path, _ in entries}
    files.update({
        UC12 + "/milestone5_impact_owner_test.go",
        NATIVE + "/native_draft_test.go",
        RECORDS + "/native_draft_test.go",
        BROKER + "/native_design_invocation_darwin_arm64.go",
        BROKER + "/native_draft_darwin_arm64.go",
        BROKER + "/gateway/design_publication_admission.go",
        BROKER + "/gateway/native_draft.go",
        BROKER + "/gateway/source_publication_evidence.go",
        BROKER + "/gateway/draft_publication_payload.go",
        BROKER + "/gateway/native_draft_binding.go",
        BROKER + "/gateway/native_draft_policy.go",
        BROKER + "/internal/sourcepublication/design_proposal.go",
        "tests/Syseng/nativeGo/verify_native_design_route.py",
        RECORDS + "/draft_effect_outcome_test.go",
        RECORDS + "/draft_flow_test.go",
        RECORDS + "/draft_gateway_test.go",
        RECORDS + "/scenario_review_test.go",
    })
    digest = sha256()
    for name in sorted(files):
        path = root / name
        if path.resolve(strict=True) != path:
            raise ValueError(f"Unexpected link in owner inputs: {name}")
        digest.update(name.encode() + b"\0" + sha256(path.read_bytes()).digest())
    return digest.hexdigest()


def assess_owners(root, go, actions, unmatched, *, sysml):
    if owner_inputs(root) != OWNER_INPUTS:
        raise ValueError("Unreviewed owner or behavior test sources")
    evidence = {}
    for (package, case), entries in CASES.items():
        owners = sorted({BROKER + "/" + file.split("/")[0] for _, file, _ in entries})
        profile = run_case(root, go, package, case, owners, sysml=sysml)
        for action, file, statement in entries:
            if action not in unmatched or action in evidence:
                raise ValueError(f"Unexpected or duplicate handwritten site: {action}")
            evidence[action] = dict(operation(root, profile, file, statement),
                                    model=identity(actions, action), test=package + "/" + case,
                                    profile=sha256(profile.encode()).hexdigest())
    return evidence
