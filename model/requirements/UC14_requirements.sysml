package SysengUC14Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC14::CreateSysMLModelFromExistingCodebase;

    requirement <'R-UC14-01'> returnScopedImplementationEvidence {
        doc /* When Syseng can access the requested revision or snapshot
               and the modelling scope is unambiguous, it shall return to
               the requesting agent the available code and test evidence
               for the implemented structure and behaviour in that scope.
               The result shall identify the examined revision or snapshot
               and give a source reference for each evidence item. Each
               claim reported as established shall be supported by the
               cited sources in the examined version and scope. Examination
               shall leave the repository unchanged. */
        subject system : Syseng;

        in attribute requestedSnapshotAndScopeResolved : Boolean {
            doc /* The requested revision or snapshot is accessible and
                   the modelling scope is unambiguous for the request. */
        }
        in attribute usedRequestedSnapshotAndScope : Boolean;
        in attribute establishedEvidenceReturnedWithSourceReferences : Boolean {
            doc /* The response identifies the examined version and
                   returns the established evidence for the scope, with a
                   source reference for each item. */
        }
        in attribute establishedClaimsSupportedByExaminedSources : Boolean {
            doc /* Each claim reported as established is supported by the
                   cited sources in the examined version and scope. */
        }

        assume constraint requestedCodebaseCanBeExamined {
            requestedSnapshotAndScopeResolved
        }

        require constraint implementationEvidenceUsesRequestedScope {
            usedRequestedSnapshotAndScope and establishedEvidenceReturnedWithSourceReferences and
                establishedClaimsSupportedByExaminedSources
        }
    }

    requirement <'R-UC14-02'> reportBlockedCodebaseExamination {
        doc /* If the requested revision or snapshot is inaccessible or
               the modelling scope is ambiguous, Syseng shall report to
               the requesting agent what prevented examination and which
               information is needed to proceed. It shall present the
               examination as blocked and attribute evidence to the
               request only when it can establish the requested version
               and scope for that evidence. */
        subject system : Syseng;

        in attribute requestedSnapshotAndScopeResolved : Boolean {
            doc /* The requested revision or snapshot is accessible and
                   the modelling scope is unambiguous for the request. */
        }
        in attribute blockerAndInformationNeededReported : Boolean {
            doc /* The response identifies the examination as blocked and
                   states the blocker and information needed to proceed. */
        }
        in attribute unsupportedEvidenceAttributedToRequest : Boolean;

        assume constraint requestedCodebaseCannotBeExamined {
            not requestedSnapshotAndScopeResolved
        }

        require constraint examinationBlockerReported {
            blockerAndInformationNeededReported and not unsupportedEvidenceAttributedToRequest
        }
    }

    requirement <'R-UC14-03'> reportIncompleteImplementationEvidence {
        doc /* When the requested revision or snapshot is accessible and
               the modelling scope is unambiguous, Syseng shall mark the
               elements it cannot establish from the examined evidence as
               unresolved. It shall return the supported evidence to the
               requesting agent alongside the unresolved elements and
               the evidence needed to establish their structure or
               behaviour. Only claims supported by the examined sources
               shall be presented as established. */
        subject system : Syseng;

        in attribute requestedSnapshotAndScopeResolved : Boolean {
            doc /* The requested revision or snapshot is accessible and
                   the modelling scope is unambiguous for the request. */
        }
        in attribute examinationLeavesElementsUnresolved : Boolean {
            doc /* The examined evidence is insufficient to establish one
                   or more elements in the requested scope. */
        }
        in attribute supportedEvidenceAndSourceReferencesRetained : Boolean;
        in attribute unresolvedElementsAndEvidenceNeededReported : Boolean;
        in attribute establishedClaimsSupportedByExaminedSources : Boolean {
            doc /* Each claim reported as established is supported by the
                   cited sources in the examined version and scope. */
        }

        assume constraint evidenceForResolvedScopeIsIncomplete {
            requestedSnapshotAndScopeResolved and examinationLeavesElementsUnresolved
        }

        require constraint partialEvidenceAndGapsReported {
            supportedEvidenceAndSourceReferencesRetained and unresolvedElementsAndEvidenceNeededReported and
                establishedClaimsSupportedByExaminedSources
        }
    }

    requirement <'R-UC14-04'> validateSubmittedCodebaseModelDraft {
        doc /* For each initial or revised SysML v2 draft submitted for
               validation, Syseng shall evaluate the submitted draft and
               return its model validation status and applicable findings
               to the agent. The status shall be passed when the applicable
               checks complete successfully and failed when the checks
               establish a violation. If the checks cannot establish a
               verdict, Syseng shall report an incomplete status and the
               blocker, including any applicable findings already produced.
               The status describes the SysML v2 model checks on the
               submitted draft. Syseng shall retain the examined revision,
               citations and gaps with that model. It shall distinguish
               supplied intent from inferred behaviour and report unknowns.
               At selected needs and use-case reviews it shall request
               confirmation of intent. It shall apply the same selection, checks,
               simulation and final validation as for a new design. A model
               verdict shall not count as evidence of implementation behaviour. */
        subject system : Syseng;

        in attribute draftSubmittedForValidation : Boolean;
        in attribute validationAttemptUsedSubmittedDraft : Boolean;
        in attribute applicableModelChecksCompletedSuccessfully : Boolean;
        in attribute reportedValidationPassed : Boolean;
        in attribute validationStatusAndFindingsMatchOutcome : Boolean {
            doc /* The returned validation status matches the outcome of
                   the checks on the submitted draft. The result includes
                   all applicable findings already produced and reports
                   the blocker when the outcome is incomplete. */
        }

        assume constraint agentSubmittedDraftForValidation {
            draftSubmittedForValidation
        }

        require constraint validationResultReflectsSubmittedDraft {
            validationAttemptUsedSubmittedDraft and validationStatusAndFindingsMatchOutcome and
                (reportedValidationPassed == applicableModelChecksCompletedSuccessfully)
        }
    }

    dependency existingCodebaseModellingUseCase from returnScopedImplementationEvidence,
        reportBlockedCodebaseExamination, reportIncompleteImplementationEvidence,
        validateSubmittedCodebaseModelDraft to CreateSysMLModelFromExistingCodebase;
}
