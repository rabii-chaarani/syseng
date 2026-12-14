package SysengUC01OrderVerificationExecution {
    private import ScalarValues::String;
    private import SysengSystem::Syseng;
    private import SysengUC01Workflow::*;
    private import SysengVerificationExecution::SameSequence;
    private import VerificationCases::VerdictKind;

    item def OrderExample {
        doc /* Requested stage order and expected review outcome. */
        attribute requested : String[*] ordered nonunique;
        attribute expectedOrder : String[*] ordered nonunique;
        item transcript : UC01DesignRequest;
        attribute expectedOutcome : UC01Outcome;
    }

    analysis def CheckStageSequence {
        doc /* Observe default and supplied order and the behavior of the ordered review. */
        subject system : Syseng;
        in item example : OrderExample;
        out attribute selected : String[*] ordered nonunique;
        out attribute outcome : UC01Outcome;
        objective { doc /* Verify the selected order and applicable workflow disposition. */ }

        first start;
        then action order : SelectStageOrder {
            in attribute :>> projectOrder = example.requested;
        }
        then action review : DesignNewSystemWorkflow {
            in item :>> request = example.transcript;
        }
        then action observe {
            assign selected := order.effectiveOrder;
            assign outcome := review.designResult.outcome;
        }
        then done;
        return verdict : VerdictKind =
            if SameSequence(selected, example.expectedOrder) and outcome == example.expectedOutcome
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification04 from SysengUC01Verification::VerifyStageSequence to CheckStageSequence;
}
