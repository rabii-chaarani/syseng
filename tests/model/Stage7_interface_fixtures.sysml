package Stage7InterfaceFixtures {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01ReviewInterface::*;
    private import SysengRepositoryEvidenceInterface::MatchesEvidenceScope;
    private import SysengUC15Effect::*;
    private import SysengUC15Interface::*;

    item engineer : AuthenticatedCaller = new AuthenticatedCaller(
        principalId = "engineer", projectId = "project", role = CallerRole::engineer);
    item agent : AuthenticatedCaller = new AuthenticatedCaller(
        principalId = "agent", projectId = "project", role = CallerRole::agent);
    item offer : UC01ApprovalOffer = new UC01ApprovalOffer(offerId = "review-2",
        draft = new UC01Draft(draftId = "draft-2", revision = new UC01RevisionBinding(
            stageName = "Interfaces", revisionKey = "version-2", fingerprint = "checked-fingerprint"),
            slices = new UC01ArtifactSlice(sliceId = "interface",
                modelPart = UC01ModelPart::architectureAndInterfaces)));
    item approval : DecideReviewOffer = new DecideReviewOffer(
        offerId = "review-2", draftId = "draft-2", choice = UC01Decision::approve);
    item staleApproval : DecideReviewOffer = new DecideReviewOffer(
        offerId = "review-1", draftId = "draft-1", choice = UC01Decision::approve);
    item dispatch : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-1",
        operation = "read", actualRoute = "syseng", requestFingerprint = "call-1");
    item observed : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-1",
        operation = "read", actualRoute = "syseng", requestFingerprint = "call-1");
    item staleObservation : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-0",
        operation = "read", actualRoute = "syseng", requestFingerprint = "call-1");
    item wrongRoute : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-1",
        operation = "read", actualRoute = "another route", requestFingerprint = "call-1");
    item wrongRequest : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-1",
        operation = "read", actualRoute = "syseng", requestFingerprint = "different call");
    item unboundRequest : AgentAttempt = new AgentAttempt(
        caller = agent, profileId = "codex", attemptId = "attempt-1",
        operation = "read", actualRoute = "syseng");
    item pin : EvidenceScope = new EvidenceScope(projectId = "project", snapshotId = "current");
    item staleEvidence : EvidenceScope = new EvidenceScope(projectId = "project", snapshotId = "old");
    item wrongProject : EvidenceScope = new EvidenceScope(projectId = "different", snapshotId = "current");
    item passed : AttemptConditions = new AttemptConditions(attemptId = "attempt-1",
        operation = "read", workflow = "approved", step = "review", route = "syseng",
        requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true);
    item movedStep : ProposedEffect = new ProposedEffect(
        current = new AttemptConditions(attemptId = "attempt-1", operation = "read",
            workflow = "approved", step = "next", route = "syseng", requiredTool = "syseng",
            requiredStep = "next", toolAvailable = true, stepPermits = true),
        independentRulesPermit = true);

    action verifyBoundaries {
        out attribute currentReviewBound : Boolean = false;
        out attribute staleReviewRefused : Boolean = false;
        out attribute agentReviewRefused : Boolean = false;
        out attribute uncheckedReviewRefused : Boolean = false;
        out attribute matchingAttempt : Boolean = false;
        out attribute missingAttemptBlocked : Boolean = false;
        out attribute staleAttemptBlocked : Boolean = false;
        out attribute wrongRouteBlocked : Boolean = false;
        out attribute wrongRequestBlocked : Boolean = false;
        out attribute unboundRequestBlocked : Boolean = false;
        out attribute matchingEvidence : Boolean = false;
        out attribute staleEvidenceRejected : Boolean = false;
        out attribute wrongProjectRejected : Boolean = false;
        out attribute missingEvidenceRejected : Boolean = false;
        out attribute movedStepEffectSuppressed : Boolean = false;
        first start;
        then action {
            assign currentReviewBound := BindReviewDecision(approval, engineer, offer)->notEmpty();
            assign staleReviewRefused := BindReviewDecision(staleApproval, engineer, offer)->isEmpty();
            assign agentReviewRefused := BindReviewDecision(approval, agent, offer)->isEmpty();
            assign uncheckedReviewRefused := BindReviewDecision(approval, engineer, ())->isEmpty();
            assign matchingAttempt := MatchesObservedAttempt(dispatch, observed);
            assign missingAttemptBlocked := not MatchesObservedAttempt(dispatch, ());
            assign staleAttemptBlocked := not MatchesObservedAttempt(dispatch, staleObservation);
            assign wrongRouteBlocked := not MatchesObservedAttempt(dispatch, wrongRoute);
            assign wrongRequestBlocked := not MatchesObservedAttempt(dispatch, wrongRequest);
            assign unboundRequestBlocked := not MatchesObservedAttempt(dispatch, unboundRequest);
            assign matchingEvidence := MatchesEvidenceScope(pin, pin);
            assign staleEvidenceRejected := not MatchesEvidenceScope(pin, staleEvidence);
            assign wrongProjectRejected := not MatchesEvidenceScope(pin, wrongProject);
            assign missingEvidenceRejected := not MatchesEvidenceScope(pin, ());
        }
        then action recheck : CheckEffect {
            in item :>> passed = Stage7InterfaceFixtures::passed;
            in item :>> effect = movedStep;
        }
        then action {
            assign movedStepEffectSuppressed := recheck.outcome == "stale pass";
        }
        then done;
    }
}
