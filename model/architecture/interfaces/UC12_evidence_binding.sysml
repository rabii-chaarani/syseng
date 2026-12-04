package SysengUC12EvidenceBinding {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::collect;
    private import ControlFunctions::exists;
    private import ControlFunctions::select;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengRepositoryEvidenceInterface::MatchesEvidenceScope;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidenceCall;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidenceResult;
    private import SysengUC12Interface::AssessChangeImpactWithEvidenceCall;
    private import SysengUC12Interface::ImpactChangeKind;
    private import SysengUC12ProposalBinding::AcceptedProposedImpactChange;
    private import SysengUC12RepositoryComparison::*;
    private import SysengUC12Evidence::ExtendImpact;
    private import SysengUC12Evidence::ImpactPath;
    private import SysengUC12Evidence::ImpactRelation;
    private import SysengUC12Evidence::RepositoryEvidence;
    private import SysengUC12Evidence::SubmittedChange;
    private import SysengUC12EvidenceSubmission::ImpactEvidenceSubmission;

    calc def MatchesUC12RepositoryResponse {
        doc /* The gateway supplies outstandingForProvider only for an unconsumed
               request to the provider on this read-only route. Accept a
               matching response once. For comparisons, the expected call
               carries the independently admitted base. Replayed, late or
               unrelated evidence must not qualify. */
        in item caller : AuthenticatedCaller;
        in attribute invocationId : String;
        in attribute outstandingForProvider : Boolean;
        in item admittedScope : EvidenceScope;
        in item expected : RepositoryEvidenceCall;
        in item observed : RepositoryEvidenceResult[0..1];
        return attribute matches : Boolean = if observed->isEmpty() ? false else
            outstandingForProvider and caller.role == CallerRole::agent and
            expected.useCaseId == "UC12" and invocationId != "" and
            caller.projectId != "" and caller.projectId == expected.scope.projectId and
            expected.scope.snapshotId != "" and MatchesEvidenceScope(admittedScope, expected.scope) and
            MatchesEvidenceScope(admittedScope, observed.scope) and
            expected.exchange->notEmpty() and observed.exchange->notEmpty() and
            expected.exchange.requestId != "" and expected.exchange.invocationId == invocationId and
            observed.exchange.invocationId == invocationId and
            expected.exchange.requestId == observed.exchange.requestId and
            (if expected.uc12->isEmpty() or observed.uc12->isEmpty() ? false
            else if expected.uc12 istype CompareCompletedImpactChange and observed.uc12 istype CompletedImpactComparison ?
                HasCompletedImpactBase(admittedScope, (expected.uc12 as CompareCompletedImpactChange).base) and
                MatchesEvidenceScope((expected.uc12 as CompareCompletedImpactChange).base,
                    (observed.uc12 as CompletedImpactComparison).base)
            else expected.uc12 istype ReadImpactSnapshot and observed.uc12 istype ImpactSnapshotObservation);
    }

    calc def HasVerifiedImpactSnapshot {
        doc /* Read the dependencies only after accepting the matching
               snapshot exchange from RepositoryAdapter. */
        in item observed : RepositoryEvidenceResult;
        return attribute established : Boolean = observed.uc12->notEmpty() and
            observed.uc12 istype ImpactSnapshotObservation and
            observed.dependencies->notEmpty() and
            observed.graphGeneration->exists { in generation : String; generation != "" };
    }

    calc def HasCompletedImpactBase {
        doc /* Gate comparison dispatch on the separately resolved
               canonical base identity in the admitted head project. */
        in item admittedHead : EvidenceScope;
        in item admittedBase : EvidenceScope[0..1];
        return attribute resolved : Boolean = admittedHead.projectId != "" and
            admittedHead.snapshotId != "" and admittedBase->exists {
                in scope : EvidenceScope;
                scope.projectId == admittedHead.projectId and scope.snapshotId != ""
            };
    }

    calc def HasObservedImpactDelta {
        doc /* Qualifies a completed delta after the gateway has checked
               the provider and exchange. Require both exact admitted
               scopes and graph generations verified for them. */
        in item expected : RepositoryEvidenceCall;
        in item observed : RepositoryEvidenceResult;
        in item admittedHead : EvidenceScope;
        in item admittedBase : EvidenceScope;
        in attribute admittedHeadGeneration : String;
        return attribute established : Boolean = if
            expected.uc12->notEmpty() and observed.uc12->notEmpty() and
            expected.uc12 istype CompareCompletedImpactChange and observed.uc12 istype CompletedImpactComparison ?
            HasCompletedImpactBase(admittedHead, admittedBase) and
            MatchesEvidenceScope(admittedHead, expected.scope) and
            MatchesEvidenceScope(admittedHead, observed.scope) and
            MatchesEvidenceScope(admittedBase, (expected.uc12 as CompareCompletedImpactChange).base) and
            MatchesEvidenceScope(admittedBase, (observed.uc12 as CompletedImpactComparison).base) and
            admittedHeadGeneration != "" and observed.graphGeneration == admittedHeadGeneration and
            (observed.uc12 as CompletedImpactComparison).baseGraphGeneration->exists {
                in generation : String; generation != ""
            } and (observed.uc12 as CompletedImpactComparison).delta->notEmpty()
            else false;
    }

    calc def DistinctImpactElements {
        doc /* Count each direct element once when several observed change
               facts identify the same element. */
        in attribute keys : String[*] ordered nonunique;
        return attribute distinct : String[*] = if keys->isEmpty() ? () else
            (keys#(1), DistinctImpactElements(keys->select { in key : String; key != keys#(1) }));
    }

    calc def CompletedImpactChange {
        doc /* Establish direct effects from independent element changes
               and from removals with supported relation evidence. The
               observed head already carries the resulting relationships. */
        in item delta : ObservedImpactDelta;
        in attribute disputedRelations : String[*];
        ref supportedRemovals : ImpactRelation[*] = delta.removedRelations->select {
            in relation : ImpactRelation; not disputedRelations->includes(relation.identity)
        };
        attribute changedElements : String[*] = DistinctImpactElements((delta.introducedElements,
            delta.modifiedElements, delta.removedElements, supportedRemovals.origin,
            supportedRemovals.affected));
        return item change : SubmittedChange = new SubmittedChange(targets = changedElements,
            evidencedElements = changedElements, superseded = (), relations = ());
    }

    calc def RetainImpactRelation {
        doc /* Withhold disputed witnesses and any relationship incident to
               a qualified removal. The removed key remains a direct effect. */
        in ref relation : ImpactRelation;
        in attribute disputedRelations : String[*];
        in attribute removedElements : String[*];
        return attribute retained : Boolean = not disputedRelations->includes(relation.identity) and
            not removedElements->includes(relation.origin) and
            not relation.affected->exists { in key : String; removedElements->includes(key) };
    }

    calc def UC12LifecycleInput {
        doc /* Normalizes qualified facts for the enriched lifecycle. For
               completed work pass the observed head and use the delta only
               to identify directly changed elements and removed endpoints.
               Keep its relationship additions and supersessions empty so
               the observed head is not mutated a second time. */
        in item request : AssessChangeImpactWithEvidenceCall;
        in item verifiedRepository : RepositoryEvidence[0..1];
        in item qualifiedProposedChange : AcceptedProposedImpactChange[0..1];
        in item observedCompletedDelta : ObservedImpactDelta[0..1];
        in attribute disputedRelations : String[*];
        in attribute gaps : String[*];
        attribute proposed : Boolean = request.kind == ImpactChangeKind::proposed;
        attribute hasChangeEvidence : Boolean = if proposed ?
            request.proposal->notEmpty() and qualifiedProposedChange->notEmpty()
            else request.completedBase->notEmpty() and observedCompletedDelta->notEmpty();
        item supportedChange : SubmittedChange = if not hasChangeEvidence ? new SubmittedChange()
            else if proposed ? qualifiedProposedChange else CompletedImpactChange(observedCompletedDelta, disputedRelations);
        attribute removedElements : String[*] = if not hasChangeEvidence ? ()
            else if proposed ? qualifiedProposedChange.removedElements else observedCompletedDelta.removedElements;
        attribute resolvedRequestedTargets : String[*] = if verifiedRepository->isEmpty() ? ()
            else request.targets->select { in key : String; verifiedRepository.elements->includes(key) };
        attribute establishedTargets : String[*] = DistinctImpactElements((supportedChange.targets,
            removedElements, resolvedRequestedTargets));
        ref effectiveHead : ImpactRelation[*] = if verifiedRepository->isEmpty() ? ()
            else verifiedRepository.relations->select {
                in relation : ImpactRelation; RetainImpactRelation(relation, disputedRelations, removedElements)
            };
        ref reachedFromChange : ImpactPath[*] = if proposed or not hasChangeEvidence ? ()
            else ExtendImpact(establishedTargets->collect { in key : String;
                new ImpactPath(effect = key, nodes = key, relationIds = ()) }, effectiveHead);
        ref unanchoredAdditions : ImpactRelation[*] = if proposed or not hasChangeEvidence ? ()
            else observedCompletedDelta.introducedRelations->select {
                in relation : ImpactRelation; not disputedRelations->includes(relation.identity) and
                    not reachedFromChange.effect->includes(relation.origin)
            };
        attribute changeGap : String[0..1] = if hasChangeEvidence ? ()
            else if proposed ? "proposed dependency facts unavailable" else "completed change comparison unavailable";
        attribute evidenceGaps : String[*] = DistinctImpactElements((gaps, changeGap,
            disputedRelations->collect { in identity : String; "unresolved relation witness: " + identity },
            unanchoredAdditions->collect { in relation : ImpactRelation;
                "unresolved change root for introduced relation: " + relation.identity
            }));
        return item submission : ImpactEvidenceSubmission = if verifiedRepository->isEmpty() ?
            new ImpactEvidenceSubmission(repository = new RepositoryEvidence(),
                change = new SubmittedChange(targets = request.targets),
                unresolvedChangeEvidence = DistinctImpactElements((evidenceGaps, "repository snapshot evidence unavailable")))
        else new ImpactEvidenceSubmission(
            repository = new RepositoryEvidence(elements = verifiedRepository.elements, relations = effectiveHead),
            change = new SubmittedChange(targets = (request.targets,
                establishedTargets->select { in target : String; not request.targets->includes(target) }),
                evidencedElements = supportedChange.evidencedElements->select {
                    in key : String; not verifiedRepository.elements->includes(key)
                },
                superseded = supportedChange.superseded,
                relations = supportedChange.relations->select {
                    in relation : ImpactRelation; RetainImpactRelation(relation, disputedRelations, removedElements)
                }),
            unresolvedChangeEvidence = evidenceGaps);
    }
}
