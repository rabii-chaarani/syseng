package SysengUC01ProjectObservation {
    private import ScalarValues::*;
    private import SysengUC01ProjectReview::DecisionRoute;

    enum def Settlement {
        doc /* Owner observation for the exact decision attempt. A lost
               reply remains unknown until readback establishes the result. */
        enum pending;
        enum committed;
        enum declined;
        enum unknown;
    }

    abstract state def DecisionObservation {
        doc /* One Records readback for a project, decision point and attempt.
               The origin is the expected route until a response is received.
               Unknown writes must be reconciled before evaluation. */
        attribute route : DecisionRoute;
        attribute origin : DecisionRoute;
        attribute result : Settlement;
        attribute policyChanged : Boolean;
        attribute basisChanged : Boolean {
            doc /* The owner detected a change to the project, point, input
                   revisions, assembly, terms or execution evidence. */
        }
        attribute needsReview : Boolean {
            doc /* Current selection for this decision point. */
        }

        attribute eligible : Boolean = route != DecisionRoute::blocked and origin == route;
        attribute outdated : Boolean = policyChanged or basisChanged or
            needsReview != (route == DecisionRoute::humanReview);
        attribute reconsider : Boolean = basisChanged or
            (needsReview and origin == DecisionRoute::automatic);

        entry; then checking;
        state checking;
        state blocked;
        state reconciling;
        transition uncertain first checking
            if result == Settlement::unknown then reconciling;
        transition invalid first checking
            if result != Settlement::unknown and
                (not eligible or
                (result == Settlement::declined and route == DecisionRoute::automatic))
            then blocked;
        state withheld;
        state recorded;
        transition decline first checking
            if result == Settlement::declined and route == DecisionRoute::humanReview and
                eligible then withheld;
        transition readDecision first checking
            if result == Settlement::committed and eligible then recorded;
    }
}
