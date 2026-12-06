package SysengUC02TrustedOrderTraces {
    private import SysengUC02::GenerateAnImplementationPlan;
    private import SysengUC02TrustedOrder::OrderTrustedPlanningCall;
    private import SysengUC02ContinuationVerification::*;

    dependency useCaseTrace from OrderTrustedPlanningCall to GenerateAnImplementationPlan;
    dependency verificationTrace from OrderTrustedPlanningCall to
        VerifyPlanningInputAbortPreservesAcceptedState,
        VerifyAuthoritativePlanningInputOutcomes,
        VerifySaveRetryAndEstablishedClosure;
}
