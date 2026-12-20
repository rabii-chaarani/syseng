package SysengUC02Reply {
    private import ScalarValues::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;

    item def PlanningCallResult {
        doc /* Reply to one caller and the resulting request evidence. The record
               and pending work are internal evidence retained between calls. */
        attribute recipient : String;
        attribute requestId : String;
        attribute outcome : String;
        attribute details : String[*] ordered nonunique;
        item returnedPlan : ImplementationPlan[0..1];
        item record : RequestEvidence[0..1];
        attribute pending : CallRoute;
    }
}
