package SysengUC15Effect {
    private import ScalarValues::*;

    item def AttemptConditions {
        doc /* Observed conditions for one identified attempt or one proposed effect.
               An empty workflow identifies an unresolved approved workflow. */
        attribute attemptId : String;
        attribute operation : String;
        attribute workflow : String;
        attribute step : String;
        attribute route : String;
        attribute requiredTool : String;
        attribute requiredStep : String;
        attribute toolAvailable : Boolean;
        attribute stepPermits : Boolean;
    }

    item def ProposedEffect {
        doc /* Conditions at the instant of a proposed result or project change.
               The independent rule decision reflects any applicable edit rules. */
        item current : AttemptConditions;
        attribute independentRulesPermit : Boolean;
    }

    action def CheckEffect {
        doc /* Compare each proposed effect with the exact assessment that passed. */
        in item passed : AttemptConditions;
        in item effect : ProposedEffect;
        out attribute outcome : String;

        first start;
        then decide applicable;
        if passed.attemptId == effect.current.attemptId and passed.operation == effect.current.operation and
            passed.workflow == effect.current.workflow and passed.step == effect.current.step and
            passed.route == effect.current.route and passed.requiredTool == effect.current.requiredTool and
            effect.current.toolAvailable and effect.current.stepPermits then checkIndependentRules;
        else suppressStaleEffect;
        action suppressStaleEffect { assign outcome := "stale pass"; }
        then done;
        decide checkIndependentRules;
        if effect.independentRulesPermit then produceEffect;
        else denyEffect;
        action denyEffect { assign outcome := "independent denial"; }
        then done;
        action produceEffect { assign outcome := "effect produced"; }
        then done;
    }
}
