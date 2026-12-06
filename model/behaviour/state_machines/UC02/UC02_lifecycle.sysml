package SysengUC02Lifecycle {
    private import SequenceFunctions::*;
    private import SysengUC02Continuations::PlanningContinuations;
    private import SysengUC02TrustedTransitions::TrustedPlanningCompletion;
    private import SysengUC02Attempt::CallRoute;

    state def UC02RequestLifecycle :> TrustedPlanningCompletion {
        doc /* One instance owns the lifecycle of one request. The workspace dispatches new
               calls to fresh instances, known IDs to their owning instance (including closed IDs),
               and unknown IDs to an unbound instance for refusal. Simultaneous calls on one
               instance may dispatch in either order. Each settles before the next dispatch.
               Waiting has no time limit. Refusal preserves the last accepted evidence. */
        transition stillUnbound first evaluating if lastAccepted->isEmpty() then awaitingSubmission;
        transition finish first evaluating
            if lastAccepted->notEmpty() and lastAccepted.record.closed then closed;
        transition waitForCorrection first evaluating
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::correction then awaitingCorrection;
        transition waitForRules first evaluating
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::ruleRetry then awaitingRules;
        transition waitForSave first evaluating
            if lastAccepted->notEmpty() and not lastAccepted.record.closed and
               lastAccepted.pending == CallRoute::saveRetry then awaitingSave;
    }

    dependency submission from SysengUC02Evaluation::PlanningCallEvaluation::startRequest
        to SysengUC02Verification::VerifyRequestedRevisionAndConfiguredRules;
    dependency refusal from SysengUC02Evaluation::PlanningCallEvaluation::unknownRequest,
        UC02RequestLifecycle::stillUnbound, PlanningContinuations::rejectClosed
        to SysengUC02Verification::VerifyPlanningResponsesReachTheirCallers,
           SysengUC02Verification::VerifyPlanReturnClosesRequest;
    dependency corrections from UC02RequestLifecycle::waitForCorrection, PlanningContinuations::correctSelections
        to SysengUC02Verification::VerifyScenarioSelectionCorrection;
    dependency ruleRecovery from UC02RequestLifecycle::waitForRules, PlanningContinuations::retryRules
        to SysengUC02Verification::VerifyMissingRuleConfiguration,
           SysengUC02Verification::VerifyUnresolvedRuleRetryOnSameRequest;
    dependency saveRecovery from UC02RequestLifecycle::waitForSave, PlanningContinuations::retrySave
        to SysengUC02Verification::VerifyFailedSaveRetryOnSameRequest;
    dependency blockingGapClosure from UC02RequestLifecycle::finish, PlanningContinuations::rejectClosed
        to SysengUC02Verification::VerifyBlockingPlanningGaps;
    dependency closure from UC02RequestLifecycle::finish
        to SysengUC02Verification::VerifyRequestedRevisionAndConfiguredRules,
           SysengUC02Verification::VerifyRequestAndPlanSavedBeforeReturn,
           SysengUC02Verification::VerifyPlanReturnClosesRequest;
}
