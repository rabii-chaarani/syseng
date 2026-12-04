package SysengUC12EvidenceSubmission {
    private import ScalarValues::String;
    private import SysengUC12Evidence::RepositoryEvidence;
    private import SysengUC12Evidence::SubmittedChange;

    item def ImpactEvidenceSubmission {
        doc /* Evidence for one invocation. Supply an empty gap list when
               the selected change evidence is established. Supply a named
               gap when evidence is unavailable or disputed. */
        item repository : RepositoryEvidence;
        item change : SubmittedChange;
        attribute unresolvedChangeEvidence : String[*];
    }
}
