package SysengUC13VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import ControlFunctions::*;
    private import SysengUC13Workflow::*;
    private import SysengUC13Evidence::*;
    private import SysengVerificationExecution::SameIdentifiers;

    calc def DescribeEditTargets {
        doc /* Keep each returned identity paired with its location and relevance. */
        in ref selected : EditEvidence[*];
        return attribute descriptions : String[*] = selected->collect {
            in target : EditEvidence; target.qualifiedName + "|" + target.location + "|" + target.relevance
        };
    }

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute complete : Boolean;
        attribute gaps : String[*];
        attribute targets : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item submittedIntent : EditIntent;
        item submittedEvidence : EditEvidence[*];
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe scoped target identities, locations, relevance and gaps before source access. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute complete : Boolean;
        out attribute gaps : String[*];
        out attribute qualifiedTargets : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : LocateEditTargets {
            in item :>> submittedIntent = example.submittedIntent;
            in item :>> submittedEvidence = example.submittedEvidence;
        }
        then action endScope {
            assign complete := exercise.complete;
            assign gaps := exercise.gaps;
            assign qualifiedTargets := DescribeEditTargets(exercise.targets);
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if complete == example.expected.complete
                and SameIdentifiers(gaps, example.expected.gaps)
                and SameIdentifiers(qualifiedTargets, example.expected.targets)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
