package SysengUC02PlanningVerificationProjection {
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import ControlFunctions::collect;
    private import SysengPlanningTypes::ImplementationTask;
    private import SysengPlanningTypes::ImplementationPlan;
    private import SysengUC02Attempt::RequestEvidence;
    private import SysengUC02Reply::PlanningCallResult;
    private import SysengUC02PlanningVerificationObservations::*;
    private import SysengUC02PlanVerificationObservations::PlanObservation;

    calc def ObservePlanningReply {
        doc /* Extract actual reply contents without taking context from a rejected call. */
        in item reply : PlanningCallResult;
        in item accepted : PlanningCallResult;
        ref record : RequestEvidence = accepted.record;
        ref plan : ImplementationPlan[0..1] = reply.returnedPlan;
        ref tasks : ImplementationTask[*] ordered = if plan->isEmpty() ? () else plan.tasks;
        return item observation : PlanningObservation = new PlanningObservation(
            requestId = reply.requestId, recipient = reply.recipient, outcome = reply.outcome, details = reply.details,
            retained = new RetainedPlanningObservation(
                recordId = record.requestId, modelRevision = record.modelRevision, selections = record.scenarioSelections,
                closed = record.closed, rules = record.rulesUsed.content),
            plan = new PlanObservation(
                tasks = if tasks->isEmpty() ? () else tasks.sourceElement,
            outcomes = if tasks->isEmpty() ? () else tasks.observableOutcome,
            prerequisites = tasks->collect {
                in task : ImplementationTask;
                task.prerequisites->collect { in prerequisite : String; task.sourceElement + ":" + prerequisite }
            },
            actions = if tasks->isEmpty() ? () else tasks.actions,
            components = if tasks->isEmpty() ? () else tasks.components,
            interfaces = if tasks->isEmpty() ? () else tasks.interfaces,
            cases = if tasks->isEmpty() ? () else tasks.verificationCases));
    }
}
