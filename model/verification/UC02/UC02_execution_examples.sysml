package SysengUC02PlanningVerificationExamples {
    private import ScalarValues::Boolean;
    private import SysengUC02Dispatch::*;
    private import SysengUC02PlanningVerificationObservations::PlanningObservation;

    item def PlanningExample {
        doc /* Two dispatches and independent expectations for both observations. */
        item initial : StartPlanning;
        item followUp : ContinuePlanning;
        item expectedInitial : PlanningObservation;
        item expectedFollowUp : PlanningObservation;
        attribute checksCandidateReuse : Boolean default = false;
    }
}
