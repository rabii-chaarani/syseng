"""Evidence for handwritten owner operations outside the generated table inventory."""

from hashlib import sha256

from owner_evidence import BROKER, operation, run_case


OWNER_INPUTS = "978a6fc1e7b12db181c760d49c0f6332d8147b028c17b077dac62efa392a91d6"
REVIEW = "SysengUC01ScenarioAgreementOwner::ProcessProtectedScenarioReview"
EDIT = "SysengUC01GovernedDraftEffectOrder::OrderGovernedDraftEdit"
REPLY = "SysengUC01GovernedDraftReplyOrder::OrderGovernedDraftEditAndReply"
IMPACT = "SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence"
ASSESS = "SysengUC12ChangeEvidenceLifecycle::UC12EvidenceInvocationLifecycle::assessing::evaluate::"

RECORDS = BROKER + "/projectRecords"
UC12 = "tests/Syseng/broker/codeEvidence/UC12"
TERMINAL = "codeEvidence/impact_assessment.go"
IMPACT_FILE = "codeEvidence/impact_owner.go"
SCENARIO = "projectRecords/scenario_review.go"
DESIGN = "designControl/governed_design.go"

# A concrete call or branch, and the behavioral test that checks its result.
CASES = {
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
         "return writeDesignRows(ctx, tx, p, []designRow{{scenarioReviewKind, stage, record}})"),
    ],
    (RECORDS, "TestDesignFlow/edited"): [
        (EDIT, DESIGN, "src, disposition, err := editDraftWithDisposition(d.Records, o, ctx, a, check)"),
        (EDIT + "::prepareSuccessor", DESIGN, "o.Reassessed = &state.Ledger"),
        (EDIT + "::establishPreparation", DESIGN, "o, err := observeDraft(ctx, h, call, exchange(), session)"),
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
         "return persistDraft(ctx, write, *p, rand.Text())"),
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
