package SysengUC01GovernedDraftEffectOrder {
    private import ScalarValues::*;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC15Effect::*;

    private import SysengUC01GovernedDraftOrderObservations::*;

    action def OrderGovernedDraftEdit {
        doc /* Draft refinement of agent edit order. Preparation uses the
               authoritative continuing history and current predecessor, the
               exact candidate and observed approved inputs, and the fresh
               validation identity. It supplies no write, approval or register
               operation. The independent rule and scope observations bind
               the existing Gateway effect check to this exact draft. */
        in item observed : UC01DraftEditOrderObservations;
        out attribute editDisposition : UC01Outcome = UC01Outcome::unavailable;
        out attribute designCommitObserved : Boolean = false;
        out attribute commitObservationPending : Boolean = false;

        first start;
        then action establishPreparation {
            doc /* Read continuing owner history. Check current predecessor,
                   earlier inputs and fresh attempt identity before edit. */
        }
        then decide preparationRoute;
        if observed.preparationEstablished and observed.initialRulesPermit then prepareSuccessor;
        if observed.preparationEstablished and not observed.initialRulesPermit then denyEdit;
        else done;

        action prepareSuccessor {
            doc /* Privately propose exact successor, reassessment and any
                   required retirement. This exposes no working revision,
                   draft source or approval. */
        }
        then action recheckEffect : CheckEffect {
            in item :>> passed = observed.admitted;
            in item :>> effect = observed.draftEffect;
        }
        then decide effectRoute;
        if recheckEffect.outcome == "effect produced" then compareAndCommit;
        if recheckEffect.outcome == "independent denial" then denyEdit;
        else suppressEdit;

        action denyEdit { assign editDisposition := UC01Outcome::rejected; } then done;
        action suppressEdit { assign editDisposition := UC01Outcome::blocked; } then done;
        action compareAndCommit {
            doc /* Recheck authoritative predecessor, input and policy facts
                   at the one R4 Records commit. Publish the working revision
                   and exact source binding together with required retirement.
                   Suppression means no write attempt. */
        }
        then decide observedWriteRoute;
        if observed.observedWrite == UC01DraftWriteObservation::committed then readBackCommittedSource;
        if observed.observedWrite == UC01DraftWriteObservation::failed then reportFailedWrite;
        if observed.observedWrite == UC01DraftWriteObservation::suppressed then suppressEdit;
        else markWriteUnknown;

        action markWriteUnknown {
            doc /* The commit outcome remains unknown. Re-establish the
                   authoritative state before a subsequent edit invocation. */
            assign commitObservationPending := true;
        } then done;
        action reportFailedWrite { assign editDisposition := UC01Outcome::failed; } then done;
        action readBackCommittedSource {
            doc /* The commit receipt is already observed. Read the exact
                   committed source independently before registration. */
            assign designCommitObserved := true;
        }
        then decide readbackRoute;
        if observed.committedReadbackEstablished then continueScheduledReview;
        else done;

        action continueScheduledReview {
            doc /* Register the prepared attempt and proceed to the existing
                   validation order only after independent readback. */
            assign editDisposition := UC01Outcome::accepted;
        }
        then done;

    }

    dependency governedEditOrder from OrderGovernedDraftEdit
        to SysengUC01Review::ReviewCurrentStage, SysengUC01Edit::PrepareAgentEdit;
}
