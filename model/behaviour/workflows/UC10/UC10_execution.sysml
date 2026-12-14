package SysengUC10Execution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC10Evidence::*;
    private import SysengUC10Attempt::*;
    private import SysengUC10Assessment::AssessExecution;
    private import SysengUC10Report::ReportEndedExecution;

    action def ExecuteSelectedCheck {
        doc /* Attempt launch against the resolved target. Only a started check
               yields an ended execution for the selected case to assess. */
        in item target : VerificationTarget;
        in item runner : RunnerEvidence;
        in attribute prior : String[*] ordered nonunique;
        out item reply : VerificationReply;
        first start;
        then decide launch;
        if runner.launchCause->notEmpty() then reportNoStart;
        else startCheck;
        action reportNoStart { assign reply := InconclusiveReply(runner.launchCause,
            (prior, runner.launchObservations)); }
        then done;
        action startCheck {
            in attribute checkId : String = target.checkId;
            in attribute functions : String[1..*] = target.functions;
            in attribute buildId : String = target.buildId;
        }
        then action evaluate : AssessExecution {
            in attribute :>> criteria = target.criteria;
            in item :>> runner = ExecuteSelectedCheck::runner;
        }
        then action report : ReportEndedExecution {
            in item :>> target = ExecuteSelectedCheck::target;
            in item :>> ended = evaluate.ended;
            in attribute :>> determination = evaluate.determination;
            in attribute :>> reason = evaluate.reason;
            in attribute :>> priorObservations = (prior, runner.launchObservations);
        }
        then action finish { assign reply := report.reply; }
        then done;
    }
}
