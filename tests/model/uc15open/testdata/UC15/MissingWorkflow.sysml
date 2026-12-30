package UC15StateTrace {
        private import SysengUC15Lifecycle::*;
        private import SysengUC15Effect::*;
        state def Invocation :> UC15AttemptLifecycle {
            ref item :>> admission = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "MissingWorkflow");
            ref item :>> proposedEffects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "MissingWorkflow"), independentRulesPermit = true));
        }
    }