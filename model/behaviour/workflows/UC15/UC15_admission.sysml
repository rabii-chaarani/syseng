package SysengUC15Admission {
    private import ScalarValues::*;
    private import SysengUC15Effect::AttemptConditions;

    action def AssessAttempt {
        doc /* Check prerequisites and route in priority order and report the first applicable blocker. */
        in item attempt : AttemptConditions;
        out attribute decision : String;

        first start;
        then decide workflowKnown;
        if attempt.workflow == "" then reportMissingWorkflow;
        else toolReady;
        action reportMissingWorkflow { assign decision := "applicable approved workflow unresolved"; }
        then done;
        decide toolReady;
        if attempt.toolAvailable then routeUsed;
        else reportMissingTool;
        action reportMissingTool { assign decision := "unavailable tool: " + attempt.requiredTool; }
        then done;
        decide routeUsed;
        if attempt.route == attempt.requiredTool then permittedStep;
        else reportRequiredTool;
        action reportRequiredTool { assign decision := "wrong route; use tool: " + attempt.requiredTool; }
        then done;
        decide permittedStep;
        if attempt.stepPermits then issuePass;
        else reportRequiredStep;
        action reportRequiredStep { assign decision := "forbidden at current step; required step: " + attempt.requiredStep; }
        then done;

        action issuePass { assign decision := "passed"; }
        then done;
    }
}
