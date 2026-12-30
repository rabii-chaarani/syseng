package UC01OpenSysMLFixtures {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC01Workflow::*;
    private import SysengUC01Drafts::UC01Draft;
    private import SysengUC01DesignVerificationExecutionObservations::DesignExample;
    private import VerificationCases::VerdictKind;

    analysis def ObserveWrongOrder {
        subject system : Syseng;
        in item example : DesignExample;
        out attribute outcome : UC01Outcome;
        out attribute reason : String;
        out attribute workingKeys : String[0..*] ordered = ();
        objective { doc /* Check the wrong-order refusal and retained empty working set. */ }

        first start;
        then action run : DesignNewSystemWorkflow {
            in item :>> request = example.request;
        }
        then action observe {
            assign outcome := run.designResult.outcome;
            assign reason := run.designResult.reason;
            if not run.designResult.stageEvidence->isEmpty() {
                assign workingKeys := run.designResult.stageEvidence.ledger.working->collect {
                    in workingDraft : UC01Draft;
                    workingDraft.revision.revisionKey
                };
            }
        }
        then done;

        return verdict : VerdictKind =
            if outcome == UC01Outcome::blocked and
                reason == "stage plans do not match the selected stage order" and
                workingKeys->isEmpty()
            ? VerdictKind::pass else VerdictKind::fail;
    }
}
