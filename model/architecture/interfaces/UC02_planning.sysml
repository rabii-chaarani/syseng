package SysengUC02Interface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::*;
    private import SysengPlanningTypes::*;
    private import SysengUC02Reply::PlanningCallResult;

    item def StartPlanning :> AgentCall, EngineerCall, NewPlanningCall {
        doc /* Submits selected scenarios and the requested model revision.
               The broker allocates the request ID for the caller. */
    }

    item def ContinuePlanning :> AgentCall, EngineerCall, PlanningFollowUp {
        doc /* The original caller supplies a request ID and any selection
               corrections. Retained state determines the continuation. */
    }

    item def ConfigurePlanningRules :> EngineerCall {
        doc /* The engineer supplies the current planning rule configuration
               independently of any request to generate a plan. */
        item rules : ConfiguredPlanningRule[*];
    }

    item def PlanningRuleReply :> WorkflowReply {
        doc /* Reports the outcome of the engineer's configuration operation,
               including a blocker if the configuration could not be stored. */
        attribute outcome : String;
        attribute blocker : String[0..1];
    }

    item def PlanningReply :> WorkflowReply {
        doc /* The caller sees the request ID and modeled outcome, its
               diagnostics, and a plan only after the save succeeds. The
               blockingModelGap outcome reports why the order or a task
               outcome cannot be determined and carries no plan. */
        attribute requestId : String;
        attribute outcome : String;
        attribute details : String[*] ordered nonunique;
        item returnedPlan : ImplementationPlan[0..1];
    }

    calc def PublicPlanningReply {
        doc /* Projects a workflow result to the current caller. A candidate
               retained for a failed-save retry stays in the broker record. */
        in item result : PlanningCallResult;
        return item reply : PlanningReply = new PlanningReply(
            requestId = result.requestId, outcome = result.outcome,
            details = result.details,
            returnedPlan = if result.outcome == "plan" ? result.returnedPlan else ());
    }
}
