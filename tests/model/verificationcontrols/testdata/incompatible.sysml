package ItemTypingFixture {
private import SysengPlanningTypes::*;

        action def ReceivePlanningCall {
            doc /* Receives the planning request. */
            in item request : PlanningCall;
        }

            item wrongPayload : ImplementationPlan;
            action invalidCall : ReceivePlanningCall {
                in item :>> request = wrongPayload;
            }

}