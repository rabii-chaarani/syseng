package SysengUC09VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import SysengUC09Workflow::*;
    private import SysengUC09TraceEvidence::*;
    private import SysengVerificationExecution::SameIdentifiers;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute counterparts : String[*];
        attribute clarificationFor : String[*];
        attribute traceGapFor : String[*];
        attribute outsideScopeFor : String[*];
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        attribute selection : String;
        item endpoints : TraceEndpoint[*];
        item candidates : RealisationEvidence[*];
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe scoped correspondences, clarification and gaps from known modeled evidence. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute counterparts : String[*];
        out attribute clarificationFor : String[*];
        out attribute traceGapFor : String[*];
        out attribute outsideScopeFor : String[*];
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : TraceSelectionWorkflow {
            in attribute :>> selection = example.selection;
            in item :>> endpoints = example.endpoints;
            in item :>> candidates = example.candidates;
        }
        then action endScope {
            assign counterparts := exercise.reply.counterparts;
            assign clarificationFor := exercise.reply.clarificationFor;
            assign traceGapFor := exercise.reply.traceGapFor;
            assign outsideScopeFor := exercise.reply.outsideScopeFor;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if SameIdentifiers(counterparts, example.expected.counterparts)
                and SameIdentifiers(clarificationFor, example.expected.clarificationFor)
                and SameIdentifiers(traceGapFor, example.expected.traceGapFor)
                and SameIdentifiers(outsideScopeFor, example.expected.outsideScopeFor)
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
