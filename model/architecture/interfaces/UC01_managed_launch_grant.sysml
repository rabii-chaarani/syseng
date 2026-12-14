package SysengUC01ManagedLaunchGrant {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01ManagedEndpointAuthority::UC01ManagedChannel;

    item def UC01ManagedLaunchGrant {
        doc /* Private evidence of the protected controller's consumed
               one-use grant for this launch handoff. Bind installed
               generation and exact authorized project, principal, role,
               profile, session and lane before accepting the process's
               verification key. Returned identifiers confer no capability. */
        attribute installationGeneration : String;
        attribute deploymentControllerIdentity : String;
        attribute launchHandoffIdentity : String;
        attribute consumedLaunchGrantId : String;
        item caller : AuthenticatedCaller;
        attribute profileId : String;
        attribute sessionId : String;
        attribute channel : UC01ManagedChannel;
    }
}
