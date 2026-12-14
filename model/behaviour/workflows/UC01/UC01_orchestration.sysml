package SysengUC01Orchestration {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengDesignTypes::DesignInput;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01Capture::*;
    private import SysengUC01Ledger::DistinctText;
    private import SysengUC01ReviewSequence::*;
    private import SysengUC01FinalContract::*;
    private import SysengUC01Final::EvaluateFinalValidation;

    item def UC01DesignRequest {
        doc /* Inputs for one scenario transcript of the ordered workflow. */
        item problemInput : DesignInput[0..1] default = ();
        item needsInput : UC01NeedsInformation[0..1] default = ();
        attribute projectOrderInput : String[0..*] ordered default = ();
        attribute finalStageName : String default = "Final validation";
        item stagePlans : UC01WorkStep[0..*] ordered default = ();
        item finalPlan : UC01FinalValidationPlan[0..1] default = ();
    }

    item def UC01DesignResult {
        doc /* Observable outcome and actual stage and final review evidence. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item stageEvidence : UC01SequenceResult[0..1];
        item finalEvidence : UC01FinalResult[0..1];
    }

    action def RunUC01Workflow {
        doc /* Captures needs, reviews ordered work and returns the validated model offer. */
        in item designRequest : UC01DesignRequest;
        out item designResult : UC01DesignResult;

        action captureNeeds : CaptureNeeds {
            in item :>> problem = designRequest.problemInput;
            in item :>> needs = designRequest.needsInput;
        }
        action selectOrder : SelectStageOrder {
            in attribute :>> projectOrder = designRequest.projectOrderInput;
        }
        action review : ReviewStageSequence {
            in attribute :>> stages = selectOrder.effectiveOrder->select {
                in stage : String;
                stage != designRequest.finalStageName
            };
            in item :>> transcript = designRequest.stagePlans;
            in item :>> captured = captureNeeds.captured;
        }
        action finalGate : EvaluateFinalValidation {
            in item :>> finalPlan = designRequest.finalPlan;
            in item :>> approvedWork = review.sequenceResult.ledger;
            in attribute :>> stages = selectOrder.effectiveOrder->select {
                in stage : String;
                stage != designRequest.finalStageName
            };
        }
        action initializeWorkflow {
            assign designResult := new UC01DesignResult(outcome = UC01Outcome::blocked,
                reason = "", stageEvidence = (), finalEvidence = ());
        }
        action reportMissingNeeds {
            assign designResult.outcome := UC01Outcome::question;
            assign designResult.reason := "required needs information is missing";
        } then done;
        action reportInvalidOrder {
            assign designResult.reason := "selected order must include distinct review stages before final validation";
        } then done;
        action recordStageEvidence {
            assign designResult.stageEvidence := review.sequenceResult;
            assign designResult.outcome := review.sequenceResult.outcome;
            assign designResult.reason := review.sequenceResult.reason;
        }
        action awaitFinalEvidence {
            assign designResult.outcome := UC01Outcome::question;
            assign designResult.reason := "awaiting the assembled candidate and final evidence";
        } then done;
        action reportFinalStageMismatch {
            assign designResult.outcome := UC01Outcome::blocked;
            assign designResult.reason := "final candidate does not match the selected final stage";
        } then done;
        action recordFinalEvidence {
            assign designResult.finalEvidence := finalGate.finalResult;
            assign designResult.outcome := finalGate.finalResult.outcome;
            assign designResult.reason := finalGate.finalResult.reason;
        } then done;

        first start;
        then initializeWorkflow;
        succession first initializeWorkflow then captureNeeds;
        succession first captureNeeds then needsRoute;
        decide needsRoute;
        if captureNeeds.captured->isEmpty() then reportMissingNeeds;
        else selectOrder;
        succession first selectOrder then orderRoute;
        decide orderRoute;
        if selectOrder.effectiveOrder->size() > 1 and DistinctText(selectOrder.effectiveOrder) and
           selectOrder.effectiveOrder#(selectOrder.effectiveOrder->size()) == designRequest.finalStageName then review;
        else reportInvalidOrder;
        succession first review then recordStageEvidence;
        succession first recordStageEvidence then finalRoute;
        decide finalRoute;
        if designResult.outcome != UC01Outcome::accepted then done;
        if designResult.outcome == UC01Outcome::accepted and designRequest.finalPlan->isEmpty() then awaitFinalEvidence;
        else finalStageRoute;
        decide finalStageRoute;
        if designRequest.finalPlan.assembled.revision.stageName == designRequest.finalStageName then finalGate;
        else reportFinalStageMismatch;
        succession first finalGate then recordFinalEvidence;
    }

}
