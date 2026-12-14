package SysengUC02PlanningVerificationExecution {
    private import ScalarValues::*;
    private import SysengPlanningTypes::ImplementationPlan;
    private import SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject;
    private import SysengUC02PlanningVerificationObservations::PlanningObservation;
    private import SysengUC02PlanningVerificationExamples::PlanningExample;
    private import SysengUC02PlanningVerificationProjection::ObservePlanningReply;
    private import SysengUC02PlanningVerificationComparison::MatchesPlanningObservation;
    private import VerificationCases::VerdictKind;

    abstract analysis def ExercisePlanningLifecycle {
        doc /* Send a fresh dispatch and continuation to the same approved request lifecycle. */
        subject system : PlanningVerificationSubject;
        in item example : PlanningExample;
        out item initialReply : PlanningObservation[0..1];
        out item followUpReply : PlanningObservation[0..1];
        out attribute initialOutcome : String;
        out attribute followUpOutcome : String;
        out attribute candidateReused : Boolean;
        out attribute captureComplete : Boolean;
        out item retainedBeforeRetry : ImplementationPlan[0..1];
        objective { doc /* Compare both independent observations, including candidate reuse when required. */ }

        first start;
        then send example.initial to system;
        then accept after 1 [SI::s];
        then action observeInitial {
            assign initialReply := ObservePlanningReply(system.life.latestReply, system.life.lastAccepted);
            assign retainedBeforeRetry := system.life.lastAccepted.record.plan;
            assign initialOutcome := initialReply.outcome;
        }
        then send example.followUp to system;
        then accept after 1 [SI::s];
        then action observeFollowUp {
            assign followUpReply := ObservePlanningReply(system.life.latestReply, system.life.lastAccepted);
            assign followUpOutcome := followUpReply.outcome;
            assign candidateReused := if example.checksCandidateReuse ?
                retainedBeforeRetry == system.life.latestReply.returnedPlan else true;
            assign captureComplete := true;
        }
        then done;
        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if MatchesPlanningObservation(initialReply, example.expectedInitial)
                and MatchesPlanningObservation(followUpReply, example.expectedFollowUp)
                and candidateReused
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
