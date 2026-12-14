package SysengUC02TrustedSettlement {
    private import ScalarValues::*;
    private import SysengUC02Reply::PlanningCallResult;

    enum def PlanningEffectObservation {
        doc /* An unavailable receipt after an issued effect differs from an
               abort before an effect and supplies no accepted disposition. */
        enum abortedBeforeEffect;
        enum domainReply;
        enum failedSaveConfirmed;
        enum savedAndReturnedConfirmed;
        enum effectUnestablished;
    }

    enum def PlanningSettlement {
        doc /* Determine whether the lifecycle retains, accepts, or waits for
               independent evidence without performing another effect. */
        enum preserveAccepted;
        enum retainReplyOnly;
        enum acceptOpen;
        enum acceptClosed;
        enum effectUnresolved;
    }

    item def ReportableSaveBlocker {
        doc /* The trusted adapter established that this exact detail from the
               admitted store receipt contains a non-space graphic character.
               Preserve the raw detail, including any surrounding whitespace.
               The Stage 7 binding must verify content and receipt identity
               independently of provider assertions. */
        attribute originalText : String;
        attribute boundToReviewedReceipt : Boolean;
    }

    item def TrustedPlanningSettlementEvidence {
        doc /* Independently established evidence from the exact admitted
               invocation. A positive effect verdict requires the exact
               candidate and returned result, when applicable. */
        attribute boundToAdmittedInvocation : Boolean;
        attribute observation : PlanningEffectObservation;
        item reply : PlanningCallResult[0..1];
        item reportableBlocker : ReportableSaveBlocker[0..1];
    }

}
