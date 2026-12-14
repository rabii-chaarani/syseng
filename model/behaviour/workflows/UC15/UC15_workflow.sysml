package SysengUC15Workflow {
    private import ScalarValues::*;
    private import SysengUC15Effects::ProcessEffects;
    private import SysengUC15Effect::*;
    private import SysengUC15Admission::AssessAttempt;

    action def EnforceOperationWorkflow {
        doc /* Each original, repeated or retried operation starts a new invocation
               with independently observed current conditions, regardless of route. */
        in item attempt : AttemptConditions;
        in item effects : ProposedEffect[*] ordered;
        out attribute replyTo : String;
        out attribute decision : String;
        out attribute effectOutcomes : String[*] ordered nonunique;

        first start;
        then action identifyAttempt { assign replyTo := attempt.attemptId; }
        then action assessAttempt : AssessAttempt {
            in item :>> attempt = EnforceOperationWorkflow::attempt;
        }
        then action reply { assign decision := assessAttempt.decision; }
        then decide admitted;
        if decision == "passed" then process;
        else done;
        action process : ProcessEffects {
            in item :>> attempt = EnforceOperationWorkflow::attempt;
            in item :>> effects = EnforceOperationWorkflow::effects;
        }
        then action finish { assign effectOutcomes := process.effectOutcomes; }
        then done;
    }
}
