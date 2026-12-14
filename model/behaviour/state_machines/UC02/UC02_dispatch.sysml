package SysengUC02Dispatch {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Reply::PlanningCallResult;

    abstract item def DispatchedCall :> PlanningCall {
        doc /* One serviced call. The workspace supplies identity and observations
               at dispatch. Only the receiver supplies retained evidence and pending work. */
        attribute callerId : String;
        item observations : PlanningAttempt;
    }
    item def StartPlanning :> NewPlanningCall, DispatchedCall {
        doc /* A fresh request dispatched to its own unbound receiver. */
    }
    item def ContinuePlanning :> PlanningFollowUp, DispatchedCall {
        doc /* A follow-up dispatched by request ID, including attempts after closure. */
    }

    calc def AttemptForCall {
        doc /* Bind current workspace observations to the receiver's most recent
               accepted request. Disregard any record or pending route in the observations. */
        in ref seen : PlanningAttempt;
        in ref accepted : PlanningCallResult[0..1];
        return item attempt : PlanningAttempt = new PlanningAttempt(
            allocatedId = seen.allocatedId,
            record = if accepted->isEmpty() ? () else accepted.record,
            pending = if accepted->isEmpty() ? CallRoute::fresh else accepted.pending,
            revisions = seen.revisions, configuredRules = seen.configuredRules,
            resolvedRules = seen.resolvedRules, ruleBlocker = seen.ruleBlocker,
            saveSucceeded = seen.saveSucceeded, saveBlocker = seen.saveBlocker);
    }
}
