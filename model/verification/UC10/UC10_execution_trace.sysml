package SysengUC10VerificationExecutionTrace {
    private import SysengVerificationExecution::CompareObservedOrder;

    analysis def CheckDispatchTrace :> CompareObservedOrder {
        doc /* Verify the modeled resolution and runner dispatch path. */
    }
}
