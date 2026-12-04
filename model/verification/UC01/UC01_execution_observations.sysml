package SysengUC01DesignVerificationExecutionObservations {
    private import ScalarValues::String;
    private import SysengUC01Workflow::UC01DesignRequest;
    private import SysengUC01DesignVerificationExecutionStage::StageExpectation;
    private import SysengUC01DesignVerificationExecutionReassessment::ReassessmentExpectation;
    private import SysengUC01DesignVerificationExecutionReview::ReviewExpectation;
    private import SysengUC01DesignVerificationExecutionFinal::FinalExpectation;

    item def DesignExpectation {
        doc /* Named expectations for the observed parts of a design transcript. */
        attribute checks : String[1..*];
        item stage : StageExpectation;
        item reassessment : ReassessmentExpectation;
        item review : ReviewExpectation;
        item final : FinalExpectation;
    }

    item def DesignExample {
        doc /* A submitted design transcript and its independent expectations. */
        item request : UC01DesignRequest;
        item expected : DesignExpectation;
    }
}
