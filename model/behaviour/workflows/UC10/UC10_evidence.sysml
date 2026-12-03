package SysengUC10Evidence {
    private import ScalarValues::*;

    item def VerificationTarget {
        doc /* One resolution of the engineer's selection in the verification context.
               Criteria and check belong to this case at this model revision. */
        attribute caseId : String;
        attribute modelRevision : String;
        attribute criteria : String;
        attribute checkId : String;
        attribute functions : String[1..*];
        attribute buildId : String;
    }

    item def EndedExecution {
        doc /* Evidence collected from the check identified by its start receipt. */
        attribute actualBuild : String[0..1];
        attribute termination : String;
        attribute observations : String[*] ordered nonunique;
    }

    enum def VerificationVerdict {
        doc /* The result of assessing this attempt against the selected case. */
        enum passed;
        enum failed;
        enum inconclusive;
    }

    item def VerificationReply {
        doc /* One verdict and its supporting evidence for the engineer. */
        attribute verdict : VerificationVerdict;
        attribute observations : String[*] ordered nonunique;
        attribute cause : String[0..1];
        attribute modelRevision : String[0..1];
        attribute testedBuild : String[0..1];
    }

    calc def InconclusiveReply {
        doc /* Retain the cause and every observation available for this attempt. */
        in attribute reason : String;
        in attribute available : String[*] ordered nonunique;
        return item reply : VerificationReply = new VerificationReply(
            verdict = VerificationVerdict::inconclusive, observations = available,
            cause = reason, modelRevision = (), testedBuild = ());
    }
}
