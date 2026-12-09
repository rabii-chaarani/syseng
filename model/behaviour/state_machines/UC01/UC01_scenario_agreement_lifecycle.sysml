package SysengUC01ScenarioAgreementLifecycle {
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioAgreementIntake::UC01EarlyAgreementIntake;

    state def UC01EarlyAgreementReview :> UC01EarlyAgreementIntake {
        doc /* Design Control owns one instance for the current offer of each
               project and stage. It retires the former offer before replacing it
               and opens a fresh instance only for a fresh verified offer. Agreement
               and retirement events settle in owner order. An authorized owner
               result invalidates the scope before its witnessed notice is sent.
               Retirement clears authority before any later read or receipt for the
               retired scope. If agreement and retirement compete, agreement can
               be recorded only while the offer is current. No event starts a run. */
        transition rejectRetiredAgreement first retired
            accept submitted : UC01AcceptedEarlyScenario
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then retired;

        transition retireUnagreedReview first open
            accept notice : UC01ScenarioAgreementRetirement
            if MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action {
                assign lastOutcome := UC01ScenarioAgreementOutcome::retired;
            }
            then retired;
        transition keepUnagreedReview first open
            accept notice : UC01ScenarioAgreementRetirement
            if not MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then open;
        transition retireAgreement first retained
            accept notice : UC01ScenarioAgreementRetirement
            if MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action clearAgreement {
                assign retainedAgreement := ();
                assign lastOutcome := UC01ScenarioAgreementOutcome::retired;
            }
            then retired;
        transition keepCurrentAgreement first retained
            accept notice : UC01ScenarioAgreementRetirement
            if not MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then retained;
        transition repeatRetirement first retired
            accept notice : UC01ScenarioAgreementRetirement
            if MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::retired; }
            then retired;
        transition rejectOtherRetirement first retired
            accept notice : UC01ScenarioAgreementRetirement
            if not MatchesRetirementWitness(currentReview, retirementWitness, notice)
            do action { assign lastOutcome := UC01ScenarioAgreementOutcome::unavailable; }
            then retired;
    }

    dependency agreementOwner from UC01EarlyAgreementReview to SysengDesignAndPlanning::DesignControl;
    dependency protectedReviewResult from UC01EarlyAgreementIntake::acceptFirstAgreement
        to SysengUC01Review::ReviewCurrentStage::scenarioAgreement;
    dependency retirementAuthority from UC01EarlyAgreementReview::retireUnagreedReview, UC01EarlyAgreementReview::retireAgreement
        to SysengUC01Feedback::RespondToWithheldApproval, SysengUC01Reassessment::ReassessDependentDrafts;
    dependency selectionAuthority from SysengUC01EarlyObservations::SelectCurrentEarlyScenario
        to UC01EarlyAgreementIntake::retainedAgreement;
    dependency agreementTiming from UC01EarlyAgreementReview to SysengUC01Verification::VerifySimulationTiming;
}
