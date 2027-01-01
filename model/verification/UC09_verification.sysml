package SysengUC09Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC09Requirements::*;

    verification def <'VC-UC09-01'> VerifyBidirectionalFunctionActionTraces {
        doc /* Use confirmed realisation links from one function to several
               model actions and from one action to several functions. Include
               a same-name or related item outside the correspondence set.
               Request the links starting from each type of endpoint.

               Use the `function` and `action` cases in
               `check_uc09_workflow.py`. In a fixture with approved
               correspondence evidence, enumerate f to a and b and a to f and
               g, plus nearby and same-name distractors. Submit f and a
               separately with `syseng trace`. Compare the full counterpart
               sets and each supporting link and capture the scope and resolved
               selection for each response.

               Open the same revision in Architecture and Behaviour. Follow
               a part to its ports and an exhibited state machine. Traverse
               a transition and return to its owning component. Compare
               incoming and outgoing links to the source model. Include
               duplicate display names and a missing target.
               In both journeys follow a known need through use cases,
               requirements, design and verification to a simulation result.
               Check the model revision and independently navigate between an
               action and its implementing functions in both directions. Code
               and test citations must identify the selected source revision. */
        subject system : Syseng;

        objective {
            doc /* Pass if a function selection shows exactly its established model
                   actions and an action selection shows exactly its established
                   implementation functions. Each returned link is supported and
                   within the approved trace scope. */
            verify returnEstablishedFunctionActionCorrespondences;
        }
    }

    verification def <'VC-UC09-02'> VerifyTraceSelectionAndCorrespondenceGaps {
        doc /* Exercise an unresolved selection, a resolved in-scope item with
               no established link, and resolved items with no qualifying
               link whose scope is known to be outside or remains unknown.
               Include previously resolved correspondences as a stale control.

               Replay the `missing`, `in scope`, `outside` and `unknown` cases
               in `check_uc09_workflow.py` after a supported selection.
               Predeclare the findings for each selection and submit it through
               `syseng trace`. Record clarification, gap, scope indicators and
               counterpart fields. The expected gap has an outside indication
               only for `outside`, and no counterpart from the previous
               response carries forward.

               Compare a new design without code, an implemented action
               missing a link and a link from a different revision. Require
               distinct explanations and no established correspondence in all
               three cases. */
        subject system : Syseng;

        objective {
            doc /* Pass if an unresolved selection is identified for clarification
                   and resolved items with missing links receive a trace-gap report.
                   For a resolved item with no qualifying link, the reply
                   identifies the item as outside scope exactly when the
                   evidence establishes that status. Each established link
                   in any reply applies to the current selection. */
            verify reportUnresolvedTraceSelectionOrMissingLinks;
        }
    }
}
