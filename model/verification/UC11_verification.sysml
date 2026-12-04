package SysengUC11Verification {
    doc /* Each case evaluates a prescribed set of requests. Record each
           comparison from captured replies and independently established
           expectations. Mark coverage complete when every prescribed run
           and its required evidence have been captured. A comparison passes
           only when it passes in every applicable run. A captured reply
           with missing required output fails its comparison. */

    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import VerificationCases::*;
    private import SysengSystem::Syseng;
    private import SysengUC11Requirements::*;

    verification def <'VC-UC11-01'> VerifyChangedFileTestSelections {
        doc /* Prepare two repository states with the same changed paths
               and distinguishable expected test selections. Establish
               expected test identities and supporting changed files or
               behaviours per action from the fixtures before submitting
               requests. Include tests for update only, run only, both and
               neither. Submit the same paths in each state. In one state,
               also submit a subset whose expected actions differ from
               those for the full path set. Capture both lists and the
               basis for each returned test action. Compare each list
               independently against its expected membership, checking
               both missing and unexpected members.

               Use the two repository states and subset in
               `check_uc11_workflow.py`. Before calling `syseng_select_tests`,
               derive exact update and run pairs with their basis for the same
               changed paths against each state. Include update-only, run-only,
               both and neither. Compare both observed lists independently
               after every request and evaluate the supplied observations with
               the existing verdict rule. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute updateSelectionsMatchExpected : Boolean[0..1] = ();
        in attribute runSelectionsMatchExpected : Boolean[0..1] = ();
        in attribute selectionBasesMatchExpected : Boolean[0..1] = ();

        objective {
            doc /* Both lists have exact expected membership in each state,
                   and every returned action has its applicable basis. */
            verify returnTestSelectionsForSubmittedChange;
        }

        return verdict : VerdictKind =
            if not coverageComplete or updateSelectionsMatchExpected->isEmpty() or
               runSelectionsMatchExpected->isEmpty() or selectionBasesMatchExpected->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(updateSelectionsMatchExpected and runSelectionsMatchExpected and
                selectionBasesMatchExpected);
    }

    verification def <'VC-UC11-02'> VerifyTestSelectionGapsAndRetention {
        doc /* Make separate requests for an unresolved path, a resolved
               path with insufficient update evidence and a resolved path
               with insufficient run evidence. Include established test
               actions and a resolved path with no applicable tests. For
               each reply, record the reported gaps, affected lists,
               established empty results and all asserted actions with
               their bases. Compare the full membership of each list and
               every selection basis to the independent fixture. Check
               that the comparison rejects the reply if it adds an
               unsupported action while retaining the expected actions
               and gap. Clarify a request and resubmit it with a
               distinguishable expected result. Check the new lists and
               their bases against the clarified request.

               Use the unresolved, update-gap, run-gap and clarified cases in
               `check_uc11_workflow.py`. Before execution list each expected
               action and basis, exact gap and affected list. Submit the
               original and clarified paths and capture both replies. Compare
               the expected actions, gaps and established empty lists. Exercise
               the comparator with an additional unsupported action and with
               incomplete capture. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute gapsAffectedListsAndEmptyResultsMatch : Boolean[0..1] = ();
        in attribute assertedActionsAndBasesMatchExpected : Boolean[0..1] = ();
        in attribute clarifiedReplyMatchesCurrentEvidence : Boolean[0..1] = ();

        objective {
            doc /* Each partial reply identifies the specific gap and
                   affected list, distinguishes established empty results,
                   and contains exactly the supported actions with their
                   bases. The clarified reply reflects the new evidence. */
            verify reportTestSelectionGaps;
        }

        return verdict : VerdictKind =
            if not coverageComplete or gapsAffectedListsAndEmptyResultsMatch->isEmpty() or
               assertedActionsAndBasesMatchExpected->isEmpty() or clarifiedReplyMatchesCurrentEvidence->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(gapsAffectedListsAndEmptyResultsMatch and assertedActionsAndBasesMatchExpected and
                clarifiedReplyMatchesCurrentEvidence);
    }
}
