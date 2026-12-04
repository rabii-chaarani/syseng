package SysengUC15Interface {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC15Effect::AttemptConditions;

    item def AgentAttempt {
        doc /* Identity and actual route of one observed agent attempt. The
               trusted host supplies the profile and route, and the broker
               binds them to the authenticated caller and named operation. */
        item caller : AuthenticatedCaller;
        attribute profileId : String;
        attribute attemptId : String;
        attribute operation : String;
        attribute actualRoute : String;
        attribute requestFingerprint : String[0..1];
    }

    item def AgentDispatch {
        doc /* Protected dispatch of the exact cataloged call. The broker
               derives the operation name from the tool and the fingerprint
               from its typed request. The gateway matches both against an
               independent observation before effects. */
        item attempt : AgentAttempt;
        item request : AgentCall;
    }

    item def ProtectedPrerequisites {
        doc /* The gateway or trusted host assembles the current conditions
               from protected policy, live tool availability and the
               observed route. The host uses independently available current
               evidence to report an outage. Unestablished prerequisites
               block the affected operation. */
        attribute projectId : String;
        attribute policyRevision : String;
        item conditions : AttemptConditions;
    }

    item def AttemptReport {
        doc /* The approved admission result or blocker for the observed
               attempt, followed by ordered effect outcomes when admitted. */
        attribute attemptId : String;
        attribute decision : String;
        attribute effectOutcomes : String[*] ordered nonunique;
    }

    calc def MatchesObservedAttempt {
        doc /* Correlates dispatch and observation before the gateway
               applies the workflow and tool checks to that attempt. */
        in item dispatch : AgentAttempt;
        in item observation : AgentAttempt[0..1];
        return attribute matches : Boolean = observation->exists {
            in observed : AgentAttempt;
            observed.attemptId == dispatch.attemptId and
                observed.caller.projectId == dispatch.caller.projectId and
                observed.caller.principalId == dispatch.caller.principalId and
                observed.caller.role == CallerRole::agent and dispatch.caller.role == CallerRole::agent and
                observed.profileId == dispatch.profileId and
                observed.operation == dispatch.operation and observed.actualRoute == dispatch.actualRoute and
                dispatch.requestFingerprint->exists {
                    in fingerprint : String;
                    fingerprint != "" and observed.requestFingerprint == fingerprint
                }
        };
    }
}
