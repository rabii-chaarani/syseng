package SysengUC02TrustedLifecycleTraces {
    dependency inputAbort from SysengUC02TrustedTransitions::TrustedPlanningCompletion::trustedAdmissionAborted
        to SysengUC02ContinuationVerification::VerifyPlanningInputAbortPreservesAcceptedState;
    dependency verifiedWork from SysengUC02TrustedWork::ChooseTrustedPlanningWork,
        SysengUC02TrustedInspection::InspectTrustedPlanningWork
        to SysengUC02ContinuationVerification::VerifyAuthoritativePlanningInputOutcomes;
    dependency inactiveSaveUntilReconciled from
        SysengUC02TrustedWork::ChooseTrustedPlanningWork::issueSaveIntent,
        SysengUC02TrustedApplication::TrustedPlanningApplication::keepEffectUnresolved,
        SysengUC02TrustedSaveRecovery::TrustedPlanningRecovery::restoreFencedSave,
        SysengUC02TrustedRetryQueue::TrustedPlanningRetryQueue::queueDuringEffect,
        SysengUC02TrustedRetryIngress::TrustedPlanningRetryIngress::queueBetweenEffects,
        SysengUC02TrustedRetryQueue::TrustedPlanningRetryQueue::refuseSettledRetries
        to SysengUC02ContinuationVerification::VerifySaveRetryAndEstablishedClosure;
}
