package SysengUC12VerificationExecution {
    private import ScalarValues::*;
    private import SysengSystem::Syseng;
    private import VerificationCases::VerdictKind;
    private import ControlFunctions::*;
    private import SysengUC12Workflow::*;
    private import SysengUC12Evidence::*;
    private import SysengVerificationExecution::SameIdentifiers;
    private import SysengVerificationExecution::SameSequence;

    item def ExpectedReply {
        doc /* Independent expected fields for one modeled request. */
        attribute directKeys : String[*];
        attribute targetsMissing : String[*];
        attribute relationsMissing : String[*];
        attribute effects : String[*] ordered nonunique;
        attribute witnessNodes : String[*] ordered nonunique;
        attribute witnessRelations : String[*] ordered nonunique;
        attribute partial : Boolean;
    }

    item def VerificationExample {
        doc /* Boundary input and expected observations for a named scenario. */
        item submittedRepository : RepositoryEvidence;
        item submittedChange : SubmittedChange;
        item expected : ExpectedReply;
    }

    abstract analysis def ExerciseWorkflow {
        doc /* Observe the direct impacts, ordered path witnesses and outstanding gaps. */
        subject system : Syseng;
        in item example : VerificationExample;
        out attribute directKeys : String[*];
        out attribute targetsMissing : String[*];
        out attribute relationsMissing : String[*];
        out attribute effects : String[*] ordered nonunique;
        out attribute witnessNodes : String[*] ordered nonunique;
        out attribute witnessRelations : String[*] ordered nonunique;
        out attribute partial : Boolean;
        out attribute captureComplete : Boolean;
        objective { doc /* Compare the actual workflow reply with independent expectations. */ }

        first start;
        then action beginScope;
        then action exercise : AssessCodeChangeImpactWorkflow {
            in item :>> submittedRepository = example.submittedRepository;
            in item :>> submittedChange = example.submittedChange;
        }
        then action endScope {
            assign directKeys := exercise.report.direct;
            assign targetsMissing := exercise.report.unresolvedTargets;
            assign relationsMissing := exercise.report.unresolvedRelations;
            assign effects := exercise.report.downstream.effect;
            assign witnessNodes := exercise.report.downstream->collect { in p : ImpactPath; ("path:" + p.effect, p.nodes) };
            assign witnessRelations := exercise.report.downstream->collect { in p : ImpactPath; ("path:" + p.effect, p.relationIds) };
            assign partial := exercise.report.incomplete;
            assign captureComplete := true;
        }
        then done;

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else if SameIdentifiers(directKeys, example.expected.directKeys)
                and SameIdentifiers(targetsMissing, example.expected.targetsMissing)
                and SameIdentifiers(relationsMissing, example.expected.relationsMissing)
                and SameSequence(effects, example.expected.effects)
                and SameSequence(witnessNodes, example.expected.witnessNodes)
                and SameSequence(witnessRelations, example.expected.witnessRelations)
                and partial == example.expected.partial
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
