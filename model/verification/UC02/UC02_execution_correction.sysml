package SysengUC02CorrectionVerificationExecution {
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import SysengUC02Dispatch::*;
    private import SysengUC02Execution::PlanningExercise;
    private import SysengUC02Lifecycle::UC02RequestLifecycle;
    private import SysengVerificationExecution::SameIdentifiers;
    private import VerificationCases::VerdictKind;

    part def PlanningVerificationSubject :> PlanningExercise {
        doc /* Subject that exercises the approved request lifecycle. */
        exhibit state life : UC02RequestLifecycle;
    }

    item def CorrectionExample {
        doc /* The original dispatch, correction and independently expected observations. */
        item initial : StartPlanning;
        item correction : ContinuePlanning;
        attribute initialBlockers : String[*] ordered nonunique;
        attribute expectedSelections : String[*] ordered nonunique;
        attribute remainingBlockers : String[*] ordered nonunique;
        attribute expectedTasks : String[*] ordered nonunique;
    }

    analysis def CheckSelectionCorrection {
        doc /* Observe the replies and accepted record after both dispatches. */
        subject system : PlanningVerificationSubject;
        in item example : CorrectionExample;
        out attribute originalId : String;
        out attribute originalBlockers : String[*] ordered nonunique;
        out attribute originalPlanPublished : Boolean;
        out attribute correctedId : String;
        out attribute retainedSelections : String[*] ordered nonunique;
        out attribute remainingBlockers : String[*] ordered nonunique;
        out attribute returnedTasks : String[*] ordered nonunique;
        out attribute retainedUnresolved : String[*] ordered nonunique;
        out attribute closed : Boolean;
        objective { doc /* Verify correction on the same request. */ }

        first start;
        then send example.initial to system;
        then accept after 1 [SI::s];
        then action observeOriginal {
            assign originalId := system.life.latestReply.requestId;
            assign originalBlockers := system.life.latestReply.details;
            assign originalPlanPublished := system.life.latestReply.returnedPlan->notEmpty();
        }
        then send example.correction to system;
        then accept after 1 [SI::s];
        then action observeCorrection {
            assign correctedId := system.life.latestReply.requestId;
            assign retainedSelections := system.life.lastAccepted.record.scenarioSelections;
            assign remainingBlockers := system.life.latestReply.details;
            assign returnedTasks := if system.life.latestReply.returnedPlan->notEmpty()
                ? system.life.latestReply.returnedPlan.tasks.sourceElement else ();
            assign retainedUnresolved := system.life.lastAccepted.record.unresolvedSelections;
            assign closed := system.life.lastAccepted.record.closed;
        }
        then done;

        return verdict : VerdictKind =
            if originalId->isEmpty() or correctedId->isEmpty()
            ? VerdictKind::inconclusive
            else if originalId == example.correction.requestId and correctedId == originalId
                and originalBlockers == example.initialBlockers and not originalPlanPublished
                and SameIdentifiers(retainedSelections, example.expectedSelections)
                and remainingBlockers == example.remainingBlockers
                and retainedUnresolved == example.remainingBlockers
                and (if example.expectedTasks->isEmpty() ? returnedTasks->isEmpty()
                     else returnedTasks == example.expectedTasks)
                and closed == example.remainingBlockers->isEmpty()
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification from SysengUC02Verification::VerifyScenarioSelectionCorrection
        to CheckSelectionCorrection;
}
