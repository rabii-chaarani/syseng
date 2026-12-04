package SysengUC12Requirements {
    doc /* UC12 verification plan. The method for each requirement is test.

           R-UC12-01. Exercise proposed and completed changes, and submit
           the same change against two repository states with different
           impacts. Use a proposal that adds a dependency absent from the
           submitted state and a downstream effect reached through that
           dependency and an existing one. Include a direct effect and an
           unrelated element. Pass if the direct and downstream impacts
           match independent fixture expectations and each downstream path
           is supported by the submitted change and repository state.

           R-UC12-02. Exercise an unresolved change and a resolvable change
           with one missing dependency relation and another supported
           downstream impact. Pass if the response identifies the unresolved
           input or dependency, retains the established impacts and their
           supporting downstream paths, and makes the incomplete scope
           visible. Supply missing context in a new request and check the
           result against the new scope and evidence. */

    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC12::AssessCodeChangeImpact;

    requirement <'R-UC12-01'> returnEvidenceBasedChangeImpact {
        doc /* Syseng shall assess each proposed or completed change against
               the repository state submitted for that request. It shall
               identify the code elements and behaviours it can establish
               as potentially affected, indicating which effects are direct
               and which are downstream. It shall show a supporting
               dependency path for each reported downstream effect, using
               the submitted repository state and any dependency changes
               identified in the submitted change. */
        subject system : Syseng;

        in attribute usedSubmittedChangeAndRepositoryState : Boolean;
        in attribute reportedImpactMatchesEvidence : Boolean;
        in attribute downstreamPathsSupportReportedEffects : Boolean {
            doc /* Each reported downstream effect has a path supported by
                   the submitted state and any stated dependency changes. */
        }

        require constraint impactScopeSupportedBySubmittedState {
            usedSubmittedChangeAndRepositoryState and reportedImpactMatchesEvidence and
                downstreamPathsSupportReportedEffects
        }
    }

    requirement <'R-UC12-02'> reportUnresolvedChangeImpact {
        doc /* When the change or a dependency needed to determine its
               impact cannot be resolved, Syseng shall identify the
               unresolved parts and indicate where the impact assessment
               is incomplete. It shall return the impacts that the
               available evidence supports and their downstream paths. */
        subject system : Syseng;

        in attribute impactEvidenceGapExists : Boolean {
            doc /* The submitted change or a dependency needed to assess
                   its impact cannot be resolved. */
        }
        in attribute unresolvedPartsAndIncompleteScopeReported : Boolean;
        in attribute establishedImpactsAndPathsRetained : Boolean {
            doc /* The result retains every established impact and a
                   supporting path for each downstream impact. */
        }

        assume constraint impactCannotBeFullyEstablished {
            impactEvidenceGapExists
        }

        require constraint impactUncertaintyReported {
            unresolvedPartsAndIncompleteScopeReported and establishedImpactsAndPathsRetained
        }
    }

    dependency impactAssessmentUseCase from returnEvidenceBasedChangeImpact,
        reportUnresolvedChangeImpact to AssessCodeChangeImpact;
}
