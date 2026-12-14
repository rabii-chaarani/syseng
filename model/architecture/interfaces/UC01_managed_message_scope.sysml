package SysengUC01ManagedMessageScope {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01ManagedEndpointAuthority::UC01ManagedChannel;

    item def UC01ManagedRoleLifetime {
        doc /* Bind the independently enrolled live process and its installed
               role artifact. A signer or caller claim alone has no authority. */
        attribute processLifetimeIdentity : String;
        attribute roleArtifactIdentity : String;
    }

    item def UC01ManagedMessageScope {
        doc /* Scope bound to the exact currently governed message challenge.
               Match the actual installation and admitted owner exchange. */
        attribute installationGeneration : String;
        attribute profileId : String;
        attribute sessionId : String;
        attribute endpointIdentity : String;
        attribute acceptedConnectionIdentity : String;
        attribute channel : UC01ManagedChannel;
        item caller : AuthenticatedCaller;
        item exchange : EvidenceExchange;
        attribute operation : String;
        attribute attemptId : String;
        attribute policyRevision : String;
        attribute replyEffectId : String[0..1] {
            doc /* Only a daemon reply carries its separately authorized
                   reply effect identity. It is included in the signed
                   reply scope and must match the published result. */
        }
    }
}
