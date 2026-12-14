package SysengRepositoryEvidenceInterface {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SysengWorkflowContracts::EvidenceScope;
    private import SysengUC06Evidence::FeatureEvidence;
    private import SysengUC09TraceEvidence::RealisationEvidence;
    private import SysengUC11Evidence::ChangeEvidence;
    private import SysengUC12Evidence::RepositoryEvidence;
    private import SysengUC13Evidence::EditEvidence;
    private import SysengUC14Examination::Examination;

    item def RepositoryEvidenceCall {
        doc /* Requests evidence for an authorized use case and a pinned
               repository scope. The selection narrows the evidence requested. */
        item scope : EvidenceScope;
        attribute useCaseId : String;
        attribute selection : String[*];
    }

    item def RepositoryEvidenceResult {
        doc /* The observed snapshot and graph generation with the supported
               evidence for the operation. Stale evidence is a reported gap. */
        item scope : EvidenceScope;
        attribute graphGeneration : String[0..1];
        item features : FeatureEvidence[*];
        item links : RealisationEvidence[*];
        item change : ChangeEvidence[0..1];
        item dependencies : RepositoryEvidence[0..1];
        item editTargets : EditEvidence[*];
        item examination : Examination[0..1];
        attribute gaps : String[*];
    }

    calc def MatchesEvidenceScope {
        doc /* Binds observations to the requested project and immutable
               snapshot. An unavailable or different scope cannot qualify. */
        in item requested : EvidenceScope;
        in item observed : EvidenceScope[0..1];
        return attribute matches : Boolean = observed->exists {
            in evidence : EvidenceScope;
            requested.projectId == evidence.projectId and requested.snapshotId == evidence.snapshotId
        };
    }

    port def RepositoryEvidencePort {
        doc /* Provider view of read-only repository and graph evidence. */
        in item request : RepositoryEvidenceCall;
        out item result : RepositoryEvidenceResult;
    }
}
