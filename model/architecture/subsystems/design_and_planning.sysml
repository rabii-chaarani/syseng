package SysengDesignAndPlanning {
    private import SysengUC01Lifecycle::UC01WorkflowLifecycle;
    private import SysengUC01GovernedDraftLifecycle::UC01GovernedDraftLifecycle;
    private import SysengUC01InitialScheduleLifecycle::FirstNeedsScheduleLifecycle;
    private import SysengUC01EarlySimulationLifecycle::UC01EarlyInvocation;
    private import SysengUC02Lifecycle::UC02RequestLifecycle;
    private import SysengWorkflowDispatchInterface::WorkflowDispatchPort;
    private import SysengUC01ReviewInterface::EngineerReviewPort;

    part def DesignControl {
        doc /* Owns design invocations and the accepted project history.
               Validates the exact draft, records authorized engineer
               decisions and reassesses dependent approvals after reopening.
               For a new design, capture the interview and accept a standalone
               SysML draft from the agent. Use the existing gateway to retain
               the draft and validate the stored revision with Model Adapter.
               Offer only a current passing revision through the engineer
               review port. A revision supersedes prior offers and requires
               fresh validation and review. Resume from the recorded stage,
               draft and decisions when Codex reconnects.
               A fresh invocation starts from the current accepted history.
               For either workspace start, Design Control applies the
               engineer's project selection, rechecks it at settlement and
               distinguishes automatic decisions from engineer approvals.
               Reconcile an uncertain write before processing further work. */
        port work : WorkflowDispatchPort;
        port reviews : EngineerReviewPort;
        part designInvocation[0..*] {
            exhibit state lifecycle : UC01WorkflowLifecycle;
        }
        part projectDecision[0..*] {
            doc /* One attempt at a stage, scenario or final decision. */
            exhibit state lifecycle : SysengUC01ProjectDecision::DecisionLifecycle;
        }
        part initialScheduleInvocation[0..*] {
            doc /* Design Control alone initiates first Needs schedule creation
                   after an actual complete governed interview and before a
                   governed draft. Route this bounded effect and its evidence
                   through the existing Gateway and Records exchanges. The
                   problem-only design opening needs no initialization provider. */
            exhibit state lifecycle : FirstNeedsScheduleLifecycle;
        }
        part governedDraftInvocation[0..*] {
            doc /* The admitted draft continuation has its own required providers.
                   The provider-free opening occurrence remains separate. */
            exhibit state lifecycle : UC01GovernedDraftLifecycle;
        }
        part earlySimulationInvocation[0..*] {
            exhibit state lifecycle : UC01EarlyInvocation;
        }
    }

    part def Planning {
        doc /* Owns one lifecycle per planning request ID and serializes its
               calls. A continuation belongs to the original caller. The
               owner preserves accepted evidence on refusal and persists the
               exact plan and request together before returning the plan. */
        port work : WorkflowDispatchPort;
        part planningRequest[0..*] {
            exhibit state lifecycle : UC02RequestLifecycle;
        }
    }
}
