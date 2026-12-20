package SysengUC01ScenarioAgreementIntake {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::*;

    abstract state def UC01EarlyAgreementIntake {
        doc /* Records the first exact protected-review agreement while this
               offer is current. Repeats preserve the accepted evidence and
               any conflicting or stale agreement is unavailable. */
        ref item currentReview : UC01ScenarioReviewScope;
        ref item reviewWitness : UC01AcceptedEarlyScenario[0..1] = ();
        ref item retirementWitness : UC01ScenarioAgreementRetirement[0..1] = ();
        attribute invalidated : Boolean = false;
        ref item retainedAgreement : UC01AcceptedEarlyScenario[0..1] = ();
        attribute lastOutcome : UC01ScenarioAgreementOutcome = UC01ScenarioAgreementOutcome::unavailable;

        entry; then open;
        state open {
            doc /* The current review has no accepted agreement. */
        }
        state retained {
            doc /* An agreement is recorded. Owner invalidation ends its
                   authority while notice delivery is pending. */
        }
        state retired {
            doc /* The historical offer can no longer provide scenario authority. */
        }

        transition acceptFirstAgreement first open
            accept submitted : UC01AcceptedEarlyScenario
            if not invalidated and reviewWitness->notEmpty() and
                IsRepeatedScenarioAgreement(currentReview, reviewWitness, submitted)
            do action retainAgreement {
                assign retainedAgreement := reviewWitness;
                assign lastOutcome := UC01ScenarioAgreementOutcome::recorded;
            }
            then retained;
        transition rejectStaleAgreement first open
            accept submitted : UC01AcceptedEarlyScenario
            if invalidated or reviewWitness->isEmpty() or
                not IsRepeatedScenarioAgreement(currentReview, reviewWitness, submitted)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then open;
        transition repeatAgreement first retained
            accept submitted : UC01AcceptedEarlyScenario
            if not invalidated and IsRepeatedScenarioAgreement(currentReview, retainedAgreement, submitted)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::duplicate; }
            then retained;
        transition rejectOtherAgreement first retained
            accept submitted : UC01AcceptedEarlyScenario
            if invalidated or not IsRepeatedScenarioAgreement(currentReview, retainedAgreement, submitted)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then retained;
    }
}
