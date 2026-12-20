package SysengUC01GovernedValidationObservations {
    private import SysengUC01DraftEffectInterface::UC01DraftValidationIdentity;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengUC01SettledDraftReview::UC01SettledDraftReview;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import SysengWorkflowDispatchInterface::*;
    private import SysengRecordsInterface::ProjectRecordUpdate;

    action def IdentifyDraftRegistration {
        doc /* Obtain the exact Gateway-issued registration-only staged effect and paired
               record update. This selects the prepared attempt and does not write. */
        in item settled : UC01SettledDraftReview;
        in item source : UC01WorkingDraftSource;
        in item validationIdentity : UC01DraftValidationIdentity;
        out item staged : StagedEffect[0..1];
        out item recordUpdate : ProjectRecordUpdate[0..1];
    }

    action def RequestDraftRegistration {
        doc /* Request the approved compare and register once through Gateway and Records.
               Do not repeat on unknown or conflicting settlement. */
        in item staged : StagedEffect;
        in item recordUpdate : ProjectRecordUpdate;
        out item receipt : StagedEffectReceipt[0..1];
    }

    action def SelectCurrentRegistration {
        doc /* Bind a new exact Records read for the retained registration request. */
        in item registration : UC01DraftValidationRegistration;
        out item selection : UC01DraftRegistrationRead[0..1];
    }

    action def ObserveCurrentRegistration {
        doc /* Obtain currentness and authoritative settlement through the scoped independent
               Records read, also usable when the first write's settlement was unknown. */
        in item selection : UC01DraftRegistrationRead;
        out item observation : UC01DraftRegistrationObservation[0..1];
    }

    action def IdentifyDraftValidationExchange {
        doc /* Bind the exact approved post-registration version and canonical source to a
               new ModelAdapter exchange. Check registration and source currentness. */
        in item registration : UC01DraftValidationRegistrationReceipt;
        out item validation : UC01RegisteredDraftValidation[0..1];
    }

    action def ObserveRegisteredDraftChecks {
        doc /* Dispatch the exact existing ModelAdapter validate exchange and return the
               independently observed applicable inventory. No generic results substitute. */
        in item validation : UC01RegisteredDraftValidation;
        out item result : UC01RegisteredDraftValidationEvidence[0..1];
    }
}
