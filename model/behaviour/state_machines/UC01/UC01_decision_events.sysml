package SysengUC01DecisionEvents {
    private import ScalarValues::*;
    private import SysengUC01ProjectReview::DecisionRoute;

    enum def NoticeKind {
        doc /* Project Records serialises pending invalidation, settlement,
               authoritative readback and later changes for each decision. */
        enum superseded;
        enum saved;
        enum refused;
        enum unknown;
        enum found;
        enum absent;
        enum reviewAdded;
        enum evidenceChanged;
    }

    item def DecisionNotice {
        doc /* Protected Records observation. The immutable attempt key
               identifies project, policy, point, checked revision, assembly,
               scenario terms and execution attempt. Only confirmed changes
               affecting this decision produce an invalidation notice. */
        attribute attemptKey : String;
        attribute origin : DecisionRoute;
        attribute kind : NoticeKind;
    }

    calc def MatchesAttempt {
        doc /* Ignore stale attempts, cross-route notifications and agent claims. */
        in attribute key : String;
        in attribute route : DecisionRoute;
        in ref notice : DecisionNotice;
        return attribute matches : Boolean = key != "" and key == notice.attemptKey and
            route != DecisionRoute::blocked and route == notice.origin;
    }

    abstract state def DecisionRecovery :> SysengUC01PendingDecision::PendingDecision {
        doc /* Reconcile an uncertain write and reassess a durable decision
               without using a new attempt to settle an older one. */
        attribute attemptKey : String;
        transition recover first reconciling
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::found then recorded;
        transition noWrite first reconciling
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::absent then retired;
        transition reopenAutomatic first retained
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and route == DecisionRoute::automatic and
               n.kind == NoticeKind::reviewAdded then reopened;
        transition changeBasis first retained
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::evidenceChanged then reopened;
    }
}
