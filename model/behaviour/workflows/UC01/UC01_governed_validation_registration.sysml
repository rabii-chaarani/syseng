package SysengUC01GovernedValidationRegistration {
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01DraftEffectInterface::UC01DraftValidationIdentity;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengUC01GovernedValidationChecks::*;
    private import SysengUC01GovernedValidationObservations::*;
    private import SysengUC01SettledDraftReview::UC01SettledDraftReview;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import SysengUC01GovernedDraftCorrelation::UC01PreparedDraftEffect;

    action def SettlePreparedDraftRegistration {
        doc /* Submit one guarded registration and independently read its current
               settlement. An unavailable or contradictory result cannot re-issue it. */
        in item draftEffect : UC01PreparedDraftEffect;
        in item settled : UC01SettledDraftReview;
        in item source : UC01WorkingDraftSource;
        in item validationIdentity : UC01DraftValidationIdentity;
        out item current : UC01DraftValidationRegistrationReceipt[0..1];

        action register : RequestDraftRegistration {
            in item :>> staged = identify.staged;
            in item :>> recordUpdate = identify.recordUpdate;
        }
        action selectRead : SelectCurrentRegistration {
            in item :>> registration = identify.staged.draftValidationRegistration;
        }
        action readRegistration : ObserveCurrentRegistration {
            in item :>> selection = selectRead.selection;
        }

        first start;
        then action identify : IdentifyDraftRegistration {
            in item :>> settled = settled;
            in item :>> source = source;
            in item :>> validationIdentity = validationIdentity;
        }
        then decide selectionRoute;
        if identify.staged->notEmpty() and identify.recordUpdate->notEmpty() and
            IsScopedRegistrationOnly(identify.staged, identify.recordUpdate, draftEffect) and
            identify.staged.draftValidationRegistration.expectedDesignVersion == settled.designVersion and
            identify.staged.draftValidationRegistration.validation.attemptId == validationIdentity.attemptId and
            identify.staged.draftValidationRegistration.validation.sequence == validationIdentity.sequence and
            SameValidationSource(identify.staged.draftValidationRegistration.source, source) then register;
        else done;

        succession first register then settlementRoute;
        decide settlementRoute;
        if RegistrationNeedsReadback(identify.staged.draftValidationRegistration, register.receipt) then selectRead;
        else done;
        succession first selectRead then readRoute;
        decide readRoute;
        if selectRead.selection->notEmpty() and HasText(selectRead.selection.exchange.requestId) and
            SameDraftRegistration(selectRead.selection.registration, identify.staged.draftValidationRegistration) and
            selectRead.selection.exchange.invocationId == identify.staged.draftValidationRegistration.exchange.invocationId and
            selectRead.selection.exchange.requestId != identify.staged.draftValidationRegistration.exchange.requestId then readRegistration;
        else done;
        succession first readRegistration then currentRoute;
        decide currentRoute;
        if readRegistration.observation->notEmpty() and
            RegistrationCurrent(selectRead.selection, identify.staged.draftValidationRegistration,
                readRegistration.observation) then retainCurrent;
        else done;
        action retainCurrent { assign current := readRegistration.observation.receipt; } then done;
    }
}
