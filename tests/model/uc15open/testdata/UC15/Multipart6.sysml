package UC15StateTrace {
        private import SysengUC15Lifecycle::*;
        private import SysengUC15Effect::*;
        state def Invocation :> UC15AttemptLifecycle {
            ref item :>> admission = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "Multipart6");
            ref item :>> proposedEffects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "Multipart6"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "Multipart6"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "Multipart6"), independentRulesPermit = false));
        }
    }