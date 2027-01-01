package SysengUC01PendingDecision {
    private import SysengUC01ProjectObservation::*;
    private import SysengUC01ProjectReview::DecisionRoute;

    abstract state def PendingDecision :> DecisionObservation {
        doc /* Evaluate one observed attempt at a time. Design Control holds
               the original route and compares the policy and evidence at
               settlement. Records serialises the policy change and commit.
               If the change wins, no old offer can commit. If the commit
               wins, its history remains visible even after reopening.

               A pending attempt is reassessed on a decision or policy change.
               A reconciling attempt is reassessed only after readback. A
               retry after rejection, withdrawal or a failed check starts
               a new attempt with the current policy and inputs. */
        state retired;
        state awaitingReview;
        state automatic;
        state reopened;
        state retained;

        transition expire first checking
            if result == Settlement::pending and eligible and outdated then retired;
        transition offer first checking
            if result == Settlement::pending and route == DecisionRoute::humanReview and
                eligible and not outdated then awaitingReview;
        transition advance first checking
            if result == Settlement::pending and route == DecisionRoute::automatic and
                eligible and not outdated then automatic;
        transition invalidate first recorded
            if reconsider then reopened;
        transition keep first recorded
            if not reconsider then retained;
    }

}
