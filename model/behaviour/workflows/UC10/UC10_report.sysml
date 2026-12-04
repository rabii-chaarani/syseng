package SysengUC10Report {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC10Evidence::*;

    action def ReportEndedExecution {
        doc /* Attribute a decisive result to this case revision and actual build.
               Retain all available evidence for an inconclusive attempt. */
        in item target : VerificationTarget;
        in item ended : EndedExecution;
        in attribute determination : VerificationVerdict;
        in attribute reason : String[0..1];
        in attribute priorObservations : String[*] ordered nonunique;
        out item reply : VerificationReply;

        first start;
        then decide attribution;
        if ended.actualBuild->isEmpty() or ended.actualBuild != target.buildId then reportAttribution;
        else criterionResult;
        action reportAttribution {
            assign reply := InconclusiveReply(
                if ended.actualBuild->isEmpty() ? "tested build unavailable" else "tested build differs from selected build",
                (priorObservations, ended.observations));
        }
        then done;
        decide criterionResult;
        if determination == VerificationVerdict::inconclusive then reportInsufficient;
        else reportConclusive;
        action reportInsufficient {
            assign reply := InconclusiveReply(reason, (priorObservations, ended.observations));
        }
        then done;
        action reportConclusive {
            assign reply := new VerificationReply(verdict = determination, observations = ended.observations,
                cause = (), modelRevision = target.modelRevision, testedBuild = ended.actualBuild);
        }
        then done;
    }
}
