package SysengUC01ManagedMessageAuthority {
    private import ScalarValues::String;
    private import SysengUC01ManagedLaunchProofEvidence::UC01ManagedInboundLaunchProof;
    private import SysengUC01ManagedEndpointAuthority::UC01ManagedChannelEnrollment;
    private import SysengUC01ManagedLaneMessage::UC01ManagedLaneMessage;
    private import SysengWorkflowContracts::EvidenceExchange;

    item def UC01ManagedMessageEvidence {
        doc /* Authority for one actually received Mach XPC message, not
               a reusable connection token. Install the pinned role
               requirement independently on the listener and both ends of
               each accepted session before activation. Bind OS-observed
               sender identity and actual message to the independently
               enrolled process lifetime and role artifact for this lane.
               A distinct connection, stale enrollment or a same-signed
               relaunch without fresh enrollment carries no live authority.
               AcceptedSessionIdentity must equal the exact independently
               enrolled live connection identity on this lane. Gate binds
               each distinct received message to the exact admitted request
               and invocation once. Derive the canonical fingerprint from
               the actual received typed dispatch and corroborate it using
               the independent host observation's actual reported evidence.
               A replay of self-consistent payload values establishes no
               live binding.
               Caller payload, team identity alone and Unix peer tokens
               do not establish message authority. */
        item enrollment : UC01ManagedChannelEnrollment;
        item launchProof : UC01ManagedInboundLaunchProof;
        item received : UC01ManagedLaneMessage;
        item admittedExchange : EvidenceExchange;
        attribute operation : String;
        attribute attemptId : String;
        attribute canonicalRequestFingerprint : String;
    }
}
