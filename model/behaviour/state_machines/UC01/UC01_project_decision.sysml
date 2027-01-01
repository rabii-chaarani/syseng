package SysengUC01ProjectDecision {
    private import SysengUC01DecisionEvents::*;

    state def DecisionLifecycle :> DecisionRecovery {
        doc /* The first matching Records notice wins. Retirement prevents a
               late commit. Reopening leaves the original receipt in history.
               While reconciliation is pending only readback can settle the
               attempt. Reapply subsequent policy changes after readback. */

        transition cancelOffer first awaitingReview
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::superseded then retired;
        transition vote first awaitingReview
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::saved then recorded;
        transition withhold first awaitingReview
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::refused then withheld;
        transition lostVote first awaitingReview
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::unknown then reconciling;
        transition stopAutomatic first automatic
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::superseded then retired;
        transition saveAutomatic first automatic
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::saved then recorded;
        transition lostAutomatic first automatic
            accept n : DecisionNotice
            if MatchesAttempt(attemptKey, route, n) and n.kind == NoticeKind::unknown then reconciling;
    }

    dependency routing from DecisionLifecycle to SysengUC01ProjectReview::RouteDecision,
        SysengUC01CompletionOrder::NextCompletionStep;
    dependency reviewEvidence from DecisionLifecycle to
        SysengUC01Verification::VerifyApprovalOfTheExactDraft,
        SysengUC01Verification::VerifyReassessmentOfDependentStages,
        SysengUC01Verification::VerifyResponseToWithheldApproval;
}
