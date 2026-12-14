package SysengUC15Verification {
    doc /* Use controlled tests with independently established expected
           outcomes. Observe attempts and effects independently of Syseng's
           enforcement record. Correlate decisions and replies with each
           observed attempt. */

    private import SysengSystem::Syseng;
    private import SysengUC15Requirements::*;

    verification def <'VC-UC15-01'> VerifyToolAndWorkflowCheckBeforeEffect {
        doc /* Use project read and write operations with observable
               effects. Have permitted controls produce their expected
               effects. Vary the route, step, workflow availability and
               tool availability separately, and combine a wrong route
               with a forbidden step. Distinguish the assessments and
               effects of two identical permitted attempts. Include a
               multipart attempt with an observed first effect, then
               change the step so its pass no longer applies before a
               possible later effect. Also use a permitted tool and step
               for an edit that the engineer's separate edit rules deny.

               Run the permitted, independent-edit-denial and multipart
               policy-change cases in the UC15 workflow and lifecycle drivers.
               For product evidence use the Stage 8 host-profile rows and a
               disposable project with independently observed read/write
               effects. Predeclare the allowed operation and forbidden
               variants, then correlate exact request, attempt, current role,
               route and step with each effect and reply. Include two identical
               requests and verify that a previously issued pass cannot
               authorize the later denied effect. */
        subject system : Syseng;

        objective {
            doc /* Pass if Syseng checks each observed attempt and the
                   decision passes exactly when its approved workflow can
                   be identified, its required tool is available and used,
                   and its current step permits the operation. Each
                   observed effect requires a preceding pass for that
                   exact attempt that still applies to the operation and
                   route at the step governing the effect. An earlier
                   attempt's pass or an invalidated pass fails this
                   criterion. The separate edit denial prevents a write
                   even when the tool and workflow check passes. */
            verify enforceToolAndWorkflowCheck;
        }
    }

    verification def <'VC-UC15-02'> VerifyBypassBlockedAndExplained {
        doc /* Use an identifiable approved workflow and an available
               required Syseng tool. Attempt an operation through an
               alternative route at a permitted step and, separately,
               through the required tool at a step that forbids it. In
               another run, use a wrong route at a forbidden step. Repeat
               a blocked attempt after the agent has already seen its
               reason. Observe actual Syseng messages and any effects for
               each attempt.

               Use the wrong-route, wrong-step and combined cases in the UC15
               drivers. For every approved profile, submit each controlled
               attempt against the disposable fixture, then repeat the blocked
               attempt with a distinct attempt ID. Capture the applicable
               required tool or step, reply and effect state. Each attempt
               needs its own reason and no requested effect. */
        subject system : Syseng;

        objective {
            doc /* Pass if each bypass is blocked before producing any
                   requested result or project change. Syseng sends the
                   agent a report for that attempt with the reason and
                   the required tool or step that corresponds to an
                   applicable blocker. Each attempt needs its own report,
                   including a repeat whose reason is already known to
                   the agent. */
            verify blockAndExplainAttemptedBypass;
        }
    }

    verification def <'VC-UC15-03'> VerifyUnavailableWorkflowOrToolBlocksOperation {
        doc /* Attempt a project operation for which the applicable
               approved workflow cannot be determined. In a separate
               condition, use a resolved approved workflow with its
               required tool unavailable. For each condition, attempt the
               operation through the normal route and an alternate route.
               Establish the missing prerequisite independently and
               correlate the response and any effects with each attempt.

               Use the missing-workflow and unavailable-tool controls in
               `check_uc15_workflow.py`. For each prerequisite in a disposable
               project, exercise the configured and alternate routes
               independently and capture the exact missing prerequisite,
               observed caller report and effect state. Use the Stage 8 outage
               evidence criteria when the broker is unavailable. Each denied
               attempt reports its own current blocker and produces no
               requested effect. */
        subject system : Syseng;

        objective {
            doc /* Pass if each affected operation is blocked before any
                   requested result or project change occurs. Syseng
                   sends the agent a report for that blocked attempt
                   identifying the observed workflow or tool prerequisite
                   that prevents the operation. */
            verify blockWhenWorkflowOrToolIsUnavailable;
        }
    }

    verification def <'VC-UC15-04'> VerifyRetryUsesCurrentEnforcementConditions {
        doc /* Submit a retry after an operation is blocked. In separate
               runs, correct its route, move to a permitting step, restore
               the unavailable tool, or identify the previously unresolved
               approved workflow. Include a change from one identified
               approved workflow to another when that changes the expected
               outcome. Also retry after the original blocker clears while
               a different blocker still prevents the operation. Observe
               the retry and independently establish its actual
               route, workflow, step and tool availability. Observe which
               inputs Syseng used and which reply belongs to the retry.

               Use the corrected and still-blocked retry cases in the UC15
               drivers. Start with a blocked attempt and change one
               prerequisite at a time, including current workflow, route, step
               and tool availability. Include a retry with a new blocker after
               the first clears. Before each retry derive the expected decision
               from the new conditions, then correlate the current observation,
               exact attempt ID, reply and effects. */
        subject system : Syseng;

        objective {
            doc /* Pass if each retry is assessed using the independently
                   established current inputs and receives its own reply.
                   A compliant retry passes the tool and workflow check.
                   A still-blocked retry reports its current blocker.
                   Attribute each reply to its attempt even when the
                   wording matches an earlier reply. */
            verify reevaluateRetryAgainstCurrentConditions;
        }
    }
}
