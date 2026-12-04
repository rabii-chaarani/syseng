package SysengUC11VerificationProjection {
    private import ScalarValues::*;
    private import ControlFunctions::collect;
    private import SysengUC11Evidence::*;

    calc def SelectionBases {
        doc /* Keep each returned test paired with each of its stated bases. */
        in item selected : SelectedTest[*];
        return attribute observations : String[*] = selected->collect {
            in result : SelectedTest;
            result.bases->collect { in basis : String; result.testId + ":" + basis }
        };
    }

    calc def UnresolvedDetails {
        doc /* Associate each resolution gap with the changed path that caused it. */
        in item unresolved : ResolutionGap[*];
        return attribute observations : String[*] = unresolved->collect {
            in gap : ResolutionGap; gap.path + ":" + gap.reason
        };
    }

    calc def EvidenceGapDetails {
        doc /* Keep each modeled evidence gap attached to its path and projection. */
        in item paths : PathTestEvidence[*];
        in attribute updating : Boolean;
        return attribute observations : String[*] = paths->collect {
            in evidence : PathTestEvidence;
            (if updating ? evidence.updateGaps else evidence.runGaps)->collect {
                in gap : String; evidence.path + ":" + gap
            }
        };
    }
}
