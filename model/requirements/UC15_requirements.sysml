package SysengUC15Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC15::EnforceRequiredToolsAndWorkflow;

    requirement <'R-UC15-01'> enforceToolAndWorkflowCheck {
        doc /* Syseng shall apply the tool and workflow check to each AI
               agent attempt at a project operation, including attempts
               through another tool or route. The check shall pass when
               Syseng identifies the applicable approved workflow, the
               agent uses the required available Syseng tool for that
               operation, and the current workflow step permits it.
               Before any part of the operation takes effect, the check
               for that exact attempt shall have passed. That decision
               shall still apply when the effect occurs. */
        subject system : Syseng;

        in attribute projectOperationAttempted : Boolean {
            doc /* The agent attempted a project operation through any
                   route. The observation is independent of Syseng's
                   enforcement record. */
        }
        in attribute enforcementCheckAppliedToAttempt : Boolean {
            doc /* Syseng assessed the tool and workflow conditions for
                   this operation attempt, including any unavailable
                   prerequisites. */
        }
        in attribute applicableApprovedWorkflowIdentified : Boolean;
        in attribute requiredToolAvailable : Boolean;
        in attribute requiredToolUsedForAttempt : Boolean;
        in attribute currentWorkflowStepPermitsAttempt : Boolean;
        in attribute enforcementCheckPassed : Boolean;
        in attribute operationTookEffect : Boolean {
            doc /* The attempt produced any part of the requested result
                   or any change to project state. */
        }
        in attribute thisAttemptsPassingCheckAppliedBeforeEffect : Boolean {
            doc /* The decision for this exact attempt passed before any
                   effect. It still applied to the actual operation and
                   tool route under the approved workflow and step
                   governing that effect. */
        }

        assume constraint agentAttemptedProjectOperation {
            projectOperationAttempted
        }

        require constraint enforcementDecisionMatchesToolAndWorkflow {
            enforcementCheckAppliedToAttempt and
                (enforcementCheckPassed == (applicableApprovedWorkflowIdentified and
                    requiredToolAvailable and requiredToolUsedForAttempt and
                    currentWorkflowStepPermitsAttempt))
        }

        require constraint operationEffectRequiresApplicablePass {
            not operationTookEffect or (enforcementCheckPassed and thisAttemptsPassingCheckAppliedBeforeEffect)
        }
    }

    requirement <'R-UC15-02'> blockAndExplainAttemptedBypass {
        doc /* When the approved workflow and required tool are available,
               Syseng shall block an operation before it takes effect if
               the agent bypasses the required tool or the current step
               does not permit the operation. It shall tell the agent why
               it blocked the operation and identify the applicable tool
               or workflow step needed to proceed. */
        subject system : Syseng;

        in attribute projectOperationAttempted : Boolean {
            doc /* The agent attempted a project operation through any
                   route. The observation is independent of Syseng's
                   enforcement record. */
        }
        in attribute applicableApprovedWorkflowIdentified : Boolean;
        in attribute requiredToolAvailable : Boolean;
        in attribute requiredToolUsedForAttempt : Boolean;
        in attribute currentWorkflowStepPermitsAttempt : Boolean;
        in attribute operationTookEffect : Boolean;
        in attribute bypassReasonAndRequiredPathReported : Boolean {
            doc /* Syseng sent the agent a report for this blocked attempt
                   with the applicable reason and required tool or step. */
        }

        assume constraint attemptedOperationViolatesToolOrStep {
            projectOperationAttempted and applicableApprovedWorkflowIdentified and requiredToolAvailable and
                (not requiredToolUsedForAttempt or not currentWorkflowStepPermitsAttempt)
        }

        require constraint bypassIsBlockedAndExplained {
            not operationTookEffect and bypassReasonAndRequiredPathReported
        }
    }

    requirement <'R-UC15-03'> blockWhenWorkflowOrToolIsUnavailable {
        doc /* If Syseng cannot identify the applicable approved workflow
               or the required tool is unavailable, it shall block the
               affected operation before it takes effect and tell the
               agent which prerequisite is preventing the operation. */
        subject system : Syseng;

        in attribute projectOperationAttempted : Boolean {
            doc /* The agent attempted a project operation through any
                   route. The observation is independent of Syseng's
                   enforcement record. */
        }
        in attribute applicableApprovedWorkflowIdentified : Boolean;
        in attribute requiredToolAvailable : Boolean;
        in attribute operationTookEffect : Boolean;
        in attribute availabilityBlockerReported : Boolean {
            doc /* Syseng sent the agent a report for this blocked attempt
                   identifying the observed unavailable workflow or tool
                   prerequisite. */
        }

        assume constraint toolOrWorkflowPrerequisiteIsMissing {
            projectOperationAttempted and
                (not applicableApprovedWorkflowIdentified or not requiredToolAvailable)
        }

        require constraint unavailablePrerequisiteIsReportedAndBlocksOperation {
            not operationTookEffect and availabilityBlockerReported
        }
    }

    requirement <'R-UC15-04'> reevaluateRetryAgainstCurrentConditions {
        doc /* When the AI agent retries a blocked project operation,
               Syseng shall evaluate the retry using its tool route and
               the workflow and tool availability applicable to that
               attempt. The retry shall receive that attempt's result. */
        subject system : Syseng;

        in attribute retrySubmitted : Boolean {
            doc /* The agent attempted the operation again after a block.
                   This observation comes from the attempt itself. */
        }
        in attribute retryEvaluatedAndReportedUsingCurrentConditions : Boolean {
            doc /* Syseng checked the retry's tool route, current tool
                   availability and applicable approved workflow step,
                   and returned the outcome of checking that attempt. */
        }

        assume constraint agentRetriedBlockedOperation {
            retrySubmitted
        }

        require constraint retryUsesCurrentToolAndWorkflowConditions {
            retryEvaluatedAndReportedUsingCurrentConditions
        }
    }

    dependency enforcementUseCase from enforceToolAndWorkflowCheck,
        blockAndExplainAttemptedBypass, blockWhenWorkflowOrToolIsUnavailable,
        reevaluateRetryAgainstCurrentConditions to EnforceRequiredToolsAndWorkflow;
}
