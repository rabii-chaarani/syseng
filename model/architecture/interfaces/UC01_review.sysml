package SysengUC01ReviewInterface {
    private import ScalarValues::String;
    private import SysengUC01Feedback::UC01FeedbackKind;
    private import ScalarValues::Boolean;
    private import SysengUC01FinalContract::UC01FinalOffer;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC01ScenarioReviewPayloads::*;
    private import SysengUC01ScenarioAgreement::*;
    private import SysengUC01ScenarioAgreementEvidence::UC01ScenarioReviewScope;
    private import SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;
    private import SysengWorkflowContracts::*;
    private import SysengUC01Drafts::*;

    abstract item def ReviewCommand {
        doc /* A command from the authenticated engineer review channel. */
    }

    item def ReadReviewOffer :> ReviewCommand {
        doc /* Request the current checked draft offer for a stage. */
        attribute stageName : String;
    }

    item def UC01FinalConfirmation {
        doc /* Three explicit engineer observations on the exact final presentation. */
        attribute architectureReviewed : Boolean;
        attribute expectedBehaviourConfirmed : Boolean;
        attribute simplicityConfirmed : Boolean;
    }

    item def DecideReviewOffer :> ReviewCommand {
        doc /* The engineer's decision on the identified offer and draft.
               Design Control checks the stored fingerprint and validated
               inputs and derives the reviewer from the authenticated channel. */
        attribute offerId : String;
        attribute draftId : String;
        attribute choice : UC01Decision;
        item scenarioDecision : UC01ProtectedScenarioDecision[0..1] default = ();
        attribute feedbackKind : UC01FeedbackKind[0..1] default = ();
        attribute earlierOfferId : String[0..1] default = ();
        item finalConfirmation : UC01FinalConfirmation[0..1] default = ();
    }

    item def ReopenApprovedStage :> ReviewCommand {
        doc /* The engineer authorizes reopening the identified prior revision
               through the approved design review process. */
        item approvedRevision : UC01RevisionBinding;
    }

    item def ReviewReceipt {
        doc /* The review outcome and the checked offer when available. */
        item settings : SysengWorkspaceInterface::ApprovalSettings[0..1] default = () {
            doc /* Present only on a successful approval selection read or replacement. */
        }
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item offer : UC01ApprovalOffer[0..1];
        item earlierRevision : UC01RevisionBinding[0..1] default = ();
        item finalOffer : UC01FinalOffer[0..1] default = ();
        item proposedScenario : UC01ProtectedScenarioTerms[0..1] default = ();
        attribute scenarioOutcome : UC01ScenarioAgreementOutcome[0..1] default = ();
    }

    calc def BindReviewDecision {
        doc /* Projects the decision from the engineer's review channel only
               when the current offer matches. Design Control supplies the
               offer after checking the exact draft and its validated inputs. */
        in item command : DecideReviewOffer;
        in item reviewer : AuthenticatedCaller;
        in item currentOffer : UC01ApprovalOffer[0..1];
        return item reply : UC01ApprovalReply[0..1] =
            if command.finalConfirmation->isEmpty() and
                ((command.feedbackKind->isEmpty() and command.earlierOfferId->isEmpty()) or
                 (command.choice == UC01Decision::withhold and command.scenarioDecision->isEmpty() and
                  command.feedbackKind->notEmpty() and
                  ((command.feedbackKind == UC01FeedbackKind::affectsEarlierApproval and
                    command.earlierOfferId->notEmpty() and command.earlierOfferId != "") or
                   (command.feedbackKind != UC01FeedbackKind::affectsEarlierApproval and
                    command.earlierOfferId->isEmpty())))) and
                reviewer.role == CallerRole::engineer and currentOffer->exists {
                in offer : UC01ApprovalOffer;
                command.offerId == offer.offerId and command.draftId == offer.draft.draftId
            } ?
                new UC01ApprovalReply(responder = UC01Actor::engineer,
                    choice = command.choice, offerId = command.offerId, draftId = command.draftId)
            else ();
    }


    calc def BindScenarioReviewDecision {
        doc /* Build the optional owner evidence from a valid ordinary response,
               protected caller identity, trusted current offer and independent
               preflight. Invalid scenario facts do not alter the draft vote. */
        in item command : DecideReviewOffer;
        in item reviewer : AuthenticatedCaller;
        in item current : UC01ScenarioReviewScope[0..1];
        in item proposal : UC01EarlyScenarioProposal[0..1];
        in item verified : UC01VerifiedEarlyScenario[0..1];
        return item evidence : UC01EarlyScenarioReview[0..1] =
            if current->notEmpty() and
                (command.choice == UC01Decision::approve or command.choice == UC01Decision::withhold) and
                BindReviewDecision(command, reviewer, current.offer)->notEmpty() and
                ScenarioPreflightMatches(reviewer, current, proposal, verified) and
                EchoesProtectedScenario(command.scenarioDecision, verified) ?
                new UC01EarlyScenarioReview(proposal = proposal, verified = verified,
                    confirmation = new UC01EarlyScenarioConfirmation(caller = reviewer,
                        explicitlyAgreed = true, offerId = command.offerId, draftId = command.draftId,
                        revision = verified.revision, terms = verified.terms))
            else ();
    }

    port def EngineerReviewPort {
        doc /* Provider view of the protected channel for exact-draft
               review and authorized reopening. The standalone engineer
               session also carries separate scenario selection, decision
               and readback. Ordinary and final votes cannot set agreement.
               Design Control resolves the project, principal and approved
               assembly from the protected session. */
        in item command : ReviewCommand;
        out item reply : ReviewReceipt;
    }
}
