package SysengUC06Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC06::InvestigateAFailingFeature;

    requirement <'R-UC06-01'> returnContextForResolvedFailingFeature {
        doc /* When the engineer's feature selection resolves uniquely, Syseng
               shall return all relevant available model actions, expected
               outcomes and links to functions implementing that feature.
               It shall compare the supplied symptoms with expected
               behaviour where the available evidence supports comparison. */
        subject system : Syseng;

        in attribute featureSelectionUniquelyResolved : Boolean;
        in attribute availableContextReturnedForSelectedFeature : Boolean {
            doc /* All established relevant actions, expected outcomes and
                   implementation links for this selected feature are
                   returned and match the available evidence. */
        }
        in attribute symptomComparisonSupported : Boolean {
            doc /* The supplied symptoms and current feature evidence
                   support a comparison with expected behaviour. */
        }
        in attribute symptomComparisonReported : Boolean {
            doc /* The response reports an established comparison of the
                   supplied symptoms with expected behaviour. */
        }
        in attribute reportedSymptomComparisonMatchesEvidence : Boolean;

        assume constraint applicable {
            featureSelectionUniquelyResolved
        }

        require constraint requiredOutcome {
            availableContextReturnedForSelectedFeature and
                (symptomComparisonReported == symptomComparisonSupported) and
                (not symptomComparisonReported or reportedSymptomComparisonMatchesEvidence)
        }
    }

    requirement <'R-UC06-02'> reportFeatureSelectionOrEvidenceGaps {
        doc /* If the feature selection is missing, matches no feature or is
               ambiguous, Syseng shall report the specific problem so the engineer
               can clarify the request. For a resolved feature with incomplete
               model or implementation evidence, Syseng shall identify the gaps
               and return the context it can establish. Any context presented
               as established shall be supported for the current selection. */
        subject system : Syseng;

        in attribute featureSelectionUniquelyResolved : Boolean;
        in attribute featureEvidenceIncomplete : Boolean;
        in attribute selectionProblemIdentifiedForEngineer : Boolean;
        in attribute evidenceGapsAndAvailableContextReported : Boolean;
        in attribute unsupportedContextAttributedToSelection : Boolean;

        assume constraint applicable {
            not featureSelectionUniquelyResolved or featureEvidenceIncomplete
        }

        require constraint requiredOutcome {
            not unsupportedContextAttributedToSelection and
                (if featureSelectionUniquelyResolved ? evidenceGapsAndAvailableContextReported
                 else selectionProblemIdentifiedForEngineer)
        }
    }

    dependency approvedUseCase from returnContextForResolvedFailingFeature,
        reportFeatureSelectionOrEvidenceGaps
        to InvestigateAFailingFeature;
}
