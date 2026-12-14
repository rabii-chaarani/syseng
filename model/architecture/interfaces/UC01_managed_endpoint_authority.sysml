package SysengUC01ManagedEndpointAuthority {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;

    enum def UC01ManagedChannel {
        doc /* Existing logical lanes of this managed broker. Separate
               channel enrollment never grants a role from another lane. */
        enum agentDispatch;
        enum hostObservation;
        enum engineerWorkflow;
        enum protectedReview;
    }

    item def UC01ManagedDaemonIdentity {
        doc /* Installer-established service and installed executable plus
               currently verified native broker process. Resolve the endpoint
               from protected deployment state and verify it against the
               actual OS-authenticated peer of the reply on the accepted
               managed session. Never select it from caller configuration. */
        attribute serviceId : String;
        attribute installationGeneration : String;
        attribute executableIdentity : String;
        attribute instanceId : String;
        attribute endpointIdentity : String;
        attribute processId : Integer;
        attribute effectiveUserId : Integer;
    }

    item def UC01ManagedChannelEnrollment {
        doc /* Managed broker selects and owns a single logical endpoint and
               enrollment for the authorized project, principal, profile,
               session and role. Obtain the connected process ID and UID
               from the operating system and match both to the independently
               enrolled process for this channel. The peer likewise
               establishes the expected installed daemon and endpoint.
               Confirm the independently enrolled live process and the exact
               authenticated native connection. A replaced process, PID
               reuse or reconnected endpoint requires renewed enrollment/
               channel evidence and cannot inherit an active first-use
               admission. Caller-supplied identity or an unverified path
               proves no enrollment. */
        item daemon : UC01ManagedDaemonIdentity;
        item caller : AuthenticatedCaller;
        attribute profileId : String;
        attribute sessionId : String;
        attribute enrollmentRevision : String;
        attribute channel : UC01ManagedChannel;
        attribute peerProcessId : Integer;
        attribute peerEffectiveUserId : Integer;
        attribute peerLifetimeIdentity : String;
        attribute roleArtifactIdentity : String;
        attribute peerRequirementIdentity : String;
        attribute connectionIdentity : String;
    }
}
