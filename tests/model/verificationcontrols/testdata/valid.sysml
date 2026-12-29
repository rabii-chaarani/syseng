package ItemTypingFixture {
private import SysengPlanningTypes::*;

        action def ReceivePlanningCall {
            doc /* Receives the planning request. */
            in item request : PlanningCall;
        }

            port def PlanningInputPort {
                doc /* Carries the planning request. */
                in item request : PlanningCall;
            }
            item validRequest : NewPlanningCall;
            port planner : PlanningInputPort;
            bind planner.request = validRequest;
            action receive : ReceivePlanningCall {
                in item :>> request = validRequest;
            }

}