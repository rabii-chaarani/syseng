package SysengUC01GovernedValidationRun {
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01Checks::UC01ValidationAttempt;
    private import SysengUC01DraftEffectInterface::UC01DraftValidationIdentity;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengUC01GovernedValidationChecks::*;
    private import SysengUC01GovernedDraftCorrelation::UC01PreparedDraftEffect;
    private import SysengUC01GovernedValidationObservations::*;
    private import SysengUC01GovernedValidationRegistration::SettlePreparedDraftRegistration;
    private import SysengUC01SettledDraftReview::UC01SettledDraftReview;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;

    action def RegisterAndObserveDraftValidation {
        doc /* Register the same prepared attempt before requesting the current,
               scoped independent model validation. */
        in item draftEffect : UC01PreparedDraftEffect;
        in item settled : UC01SettledDraftReview;
        in item source : UC01WorkingDraftSource;
        in item validationIdentity : UC01DraftValidationIdentity;
        out item observed : UC01ValidationAttempt[0..1];
        out item registration : UC01DraftValidationRegistrationReceipt[0..1];

        action identifyValidation : IdentifyDraftValidationExchange {
            in item :>> registration = register.current;
        }
        action observe : ObserveRegisteredDraftChecks {
            in item :>> validation = identifyValidation.validation;
        }
        first start;
        then action register : SettlePreparedDraftRegistration {
            in item :>> draftEffect = draftEffect;
            in item :>> settled = settled;
            in item :>> source = source;
            in item :>> validationIdentity = validationIdentity;
        }
        then decide registrationRoute;
        if register.current->notEmpty() and RegistrationPreservesHistory(register.current, settled.review.current)
            then identifyValidation;
        else done;
        succession first identifyValidation then validationRoute;
        decide validationRoute;
        if identifyValidation.validation->notEmpty() and HasText(identifyValidation.validation.exchange.requestId) and
            identifyValidation.validation.exchange.invocationId == register.current.registration.exchange.invocationId and
            identifyValidation.validation.exchange.requestId != register.current.registration.exchange.requestId and
            SameDraftRegistration(identifyValidation.validation.registration, register.current.registration) and
            identifyValidation.validation.registeredDesignVersion == register.current.registeredDesignVersion then observe;
        else done;
        succession first observe then evidenceRoute;
        decide evidenceRoute;
        if observe.result->notEmpty() and
            ValidationObservationMatches(identifyValidation.validation, observe.result) then retainEvidence;
        else done;
        action retainEvidence {
            assign observed := observe.result.observed;
            assign registration := register.current;
        } then done;
    }
}
