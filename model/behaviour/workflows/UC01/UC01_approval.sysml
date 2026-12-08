package SysengUC01Approve {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC01Drafts::*;
    private import SysengUC01ScenarioAgreement::*;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;

    action def AcceptStageApproval {
        doc /* Accepts only the engineer's explicit response to the emitted draft offer. */
        in item presented : UC01ApprovalOffer;
        in item answer : UC01ApprovalReply[0..1] default = ();
        in item presentedScenario : UC01EarlyScenarioProposal[0..1] default = ();
        in item scenarioReview : UC01EarlyScenarioReview[0..1] default = ();
        out item scenarioAgreement : UC01AcceptedEarlyScenario[0..1] = ();
        out item acceptedApproval : UC01ApprovedDraft[0..1] = ();
        out attribute withheldDecision : Boolean = false;
        out attribute answerOutcome : UC01Outcome = UC01Outcome::question;
        out attribute answerReason : String = "";

        first start;
        then action compareOffer {
            assign acceptedApproval := ();
            assign scenarioAgreement := ();
            assign withheldDecision := false;
            assign answerOutcome := if answer->isEmpty() ? UC01Outcome::question else UC01Outcome::rejected;
            assign answerReason := if answer->isEmpty() ? "awaiting an engineer response" else
                "the response is not for this engineer's current draft offer";
        }
        then decide approvalRoute;
        if HasText(presented.offerId) and DraftIsIdentified(presented.draft) and answer->exists {
            in reply : UC01ApprovalReply;
            reply.responder == UC01Actor::engineer and reply.offerId == presented.offerId and
                reply.draftId == presented.draft.draftId
        } then decisionRoute;
        else rejectResponse;

        decide decisionRoute;
        if answer.choice == UC01Decision::approve then recordApproval;
        if answer.choice == UC01Decision::withhold then recordWithholding;
        else rejectResponse;

        action recordApproval {
            assign acceptedApproval := new UC01ApprovedDraft(reviewedOffer = presented);
            assign answerOutcome := UC01Outcome::accepted;
            assign answerReason := "";
        } then reviewScenario;
        action recordWithholding {
            assign withheldDecision := true;
            assign answerOutcome := UC01Outcome::question;
            assign answerReason := "approval was withheld";
        } then reviewScenario;
        merge reviewScenario;
        then decide scenarioRoute;
        if presentedScenario->notEmpty() and scenarioReview->notEmpty() then captureScenarioAgreement;
        else done;
        action captureScenarioAgreement : CaptureEarlyScenarioAgreement {
            in item :>> offer = presented;
            in item :>> proposal = presentedScenario;
            in item :>> evidence = scenarioReview;
        }
        then action reportScenarioAgreement {
            assign scenarioAgreement := captureScenarioAgreement.agreement;
        } then done;
        action rejectResponse; then done;
    }
}
