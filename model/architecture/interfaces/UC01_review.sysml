package SysengUC01ReviewInterface {
    private import ScalarValues::String;
    private import ControlFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01Drafts::*;

    abstract item def ReviewCommand {
        doc /* A command from the authenticated engineer review channel. */
    }

    item def ReadReviewOffer :> ReviewCommand {
        doc /* Request the current checked draft offer for a stage. */
        attribute stageName : String;
    }

    item def DecideReviewOffer :> ReviewCommand {
        doc /* The engineer's decision on the identified offer and draft.
               Design Control checks the stored fingerprint and validated
               inputs and derives the reviewer from the authenticated channel. */
        attribute offerId : String;
        attribute draftId : String;
        attribute choice : UC01Decision;
    }

    item def ReopenApprovedStage :> ReviewCommand {
        doc /* The engineer authorizes reopening the identified prior revision
               through the approved design review process. */
        item approvedRevision : UC01RevisionBinding;
    }

    item def ReviewReceipt {
        doc /* The review outcome and the checked offer when available. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        item offer : UC01ApprovalOffer[0..1];
    }

    calc def BindReviewDecision {
        doc /* Projects the decision from the engineer's review channel only
               when the current offer matches. Design Control supplies the
               offer after checking the exact draft and its validated inputs. */
        in item command : DecideReviewOffer;
        in item reviewer : AuthenticatedCaller;
        in item currentOffer : UC01ApprovalOffer[0..1];
        return item reply : UC01ApprovalReply[0..1] =
            if reviewer.role == CallerRole::engineer and currentOffer->exists {
                in offer : UC01ApprovalOffer;
                command.offerId == offer.offerId and command.draftId == offer.draft.draftId
            } ?
                new UC01ApprovalReply(responder = UC01Actor::engineer,
                    choice = command.choice, offerId = command.offerId, draftId = command.draftId)
            else ();
    }

    port def EngineerReviewPort {
        doc /* Provider view of the protected channel for exact-draft
               review and authorized reopening. */
        in item command : ReviewCommand;
        out item reply : ReviewReceipt;
    }
}
