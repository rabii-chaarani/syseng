package SysengUC01ScenarioAgreementOwner {
    private import SequenceFunctions::*;
    private import SysengUC01Stage::UC01ReviewCall;
    private import SysengUC01Stage::UC01StageReview;
    private import SysengUC01Review::ReviewCurrentStage;
    private import SysengUC01ScenarioAgreement::UC01EarlyScenarioReview;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreementEvidence::IsCurrentScenarioAgreement;
    private import SysengUC01ScenarioAgreementLifecycle::UC01EarlyAgreementReview;

    part def UC01ScenarioReviewOccurrence {
        doc /* Design Control's internal subject for an exact current offer. */
        exhibit state life : UC01EarlyAgreementReview;
    }

    action def ProcessProtectedScenarioReview {
        doc /* Design Control performs the protected review on its current scope
               and supplies the resulting witness from the actual workflow output.
               A notification alone can never add a witness. Ordinary vote
               results are returned independently of scenario retention. */
        in item stageInputs : UC01ReviewCall;
        in item scenarioReview : UC01EarlyScenarioReview[0..1];
        in ref part reviewOwner : UC01ScenarioReviewOccurrence;
        out item stageReview : UC01StageReview;
        out item scenarioAgreement : UC01AcceptedEarlyScenario[0..1] = ();

        first start;
        then action review : ReviewCurrentStage {
            in item :>> reviewCall = stageInputs;
            in item :>> earlyScenarioReview = scenarioReview;
        }
        then action observeProtectedResult {
            assign stageReview := review.stageReview;
            assign scenarioAgreement := ();
            if not reviewOwner.life.invalidated and reviewOwner.life.reviewWitness->isEmpty() and
                review.scenarioAgreement->notEmpty() and
                IsCurrentScenarioAgreement(reviewOwner.life.currentReview, review.scenarioAgreement) {
                assign scenarioAgreement := review.scenarioAgreement;
                assign reviewOwner.life.reviewWitness := scenarioAgreement;
            }
        }
        then decide publishRoute;
        if scenarioAgreement->notEmpty() then publishReview;
        else done;

        action publishReview {
            first start;
            then send scenarioAgreement to reviewOwner;
            then done;
        } then done;
    }
}
