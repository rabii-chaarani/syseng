package SysengUC02PlanningVerificationObservations {
    private import ScalarValues::*;
    private import SysengUC02PlanVerificationObservations::PlanObservation;

    item def RetainedPlanningObservation {
        doc /* Context retained after processing a planning dispatch. */
        attribute recordId : String;
        attribute modelRevision : String;
        attribute selections : String[*];
        attribute closed : Boolean;
        attribute rules : String[*];
    }

    item def PlanningObservation {
        doc /* Observable reply and separately retained request context. */
        attribute requestId : String;
        attribute recipient : String;
        attribute outcome : String;
        attribute details : String[*] ordered nonunique;
        item retained : RetainedPlanningObservation;
        item plan : PlanObservation;
    }
}
