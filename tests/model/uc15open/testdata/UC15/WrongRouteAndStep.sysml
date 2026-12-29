package UC15StateTrace {
        private import SysengUC15Lifecycle::*;
        private import SysengUC15Effect::*;
        state def Invocation :> UC15AttemptLifecycle {
            ref item :>> admission = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "other", requiredTool = "review-cli", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "WrongRouteAndStep");
            ref item :>> proposedEffects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "other", requiredTool = "review-cli", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "WrongRouteAndStep"), independentRulesPermit = true));
        }
    }