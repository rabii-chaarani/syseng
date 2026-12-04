package SysengUC06Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC06Requirements::*;

    verification def <'VC-UC06-01'> VerifyResolvedFeatureInvestigation {
        doc /* Select a uniquely resolved failing feature with several known
               actions, expected outcomes and linked implementation functions.
               Include evidence from another feature as a control. Exercise a
               supported symptom comparison, a supplied symptom with insufficient
               comparison evidence, and a request without symptoms.

               Use feature A and the Old distractor in
               `check_uc06_workflow.py`. Derive the selected start and finish
               actions, ready and closed outcomes, and open and close functions
               before the request. Call `syseng investigate` with stuck, a
               distinct unsupported symptom, and no symptom. Compare the full
               context and the optional comparison in every reply. The
               supported comparison records stuck against ready. */
        subject system : Syseng;

        objective {
            doc /* Pass if the returned actions, outcomes and function links
                   match the complete independently established set for the
                   selected feature. An established comparison appears
                   exactly when the supplied symptom and evidence support one.
                   Its content matches the symptom and expected behaviour. */
            verify returnContextForResolvedFailingFeature;
        }
    }

    verification def <'VC-UC06-02'> VerifyFeatureSelectionAndEvidenceGaps {
        doc /* Exercise absent, unmatched and ambiguous feature selections.
               Separately, select a feature with gaps in its model or
               implementation evidence and some established context. Include
               results for a different feature as a stale-result control.

               In `check_uc06_workflow.py` use the absent, unknown, ambiguous
               and partial A selections after establishing control context for
               Old. Call `syseng investigate` once for each selection. Record
               the exact clarification reason or gap and the claims retained in
               the response. Compare the partial reply to A's expected start
               action, ready outcome and missing function evidence. Verify that
               Old supplies no established claims. */
        subject system : Syseng;

        objective {
            doc /* Pass if each unresolved selection gets the applicable reason
                   for clarification. For the resolved feature, the reply states
                   the gaps and preserves the available context. Every claim
                   presented as established is supported for the current selection. */
            verify reportFeatureSelectionOrEvidenceGaps;
        }
    }
}
