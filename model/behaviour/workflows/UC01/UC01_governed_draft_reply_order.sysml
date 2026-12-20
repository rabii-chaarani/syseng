package SysengUC01GovernedDraftReplyOrder {
    private import ScalarValues::Boolean;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01GovernedDraftEffectOrder::*;
    private import SysengUC01GovernedDraftOrderObservations::UC01DraftEditOrderObservations;

    action def OrderGovernedDraftEditAndReply {
        doc /* Order the edit disposition and its separately authorized reply.
               These pins represent modeled observations for order review.
               They do not bind a transport, provider or deployed owner. */
        in item observed : UC01DraftEditOrderObservations;
        in attribute replyAuthorized : Boolean;
        out attribute outcome : UC01Outcome;
        out attribute designCommitObserved : Boolean;
        out attribute commitObservationPending : Boolean;
        out attribute terminalReplyPermitted : Boolean;

        first start;
        then action processDraft : OrderGovernedDraftEdit {
            in item :>> observed = observed;
        }
        then action settleReply {
            doc /* A terminal edit blocker needs its own reply authorization.
                   A committed draft ready for validation continues the stage
                   review and supplies no intermediate success reply. */
            assign outcome := processDraft.editDisposition;
            assign designCommitObserved := processDraft.designCommitObserved;
            assign commitObservationPending := processDraft.commitObservationPending;
            assign terminalReplyPermitted := replyAuthorized and processDraft.editDisposition != UC01Outcome::accepted;
        }
        then done;
    }
}
