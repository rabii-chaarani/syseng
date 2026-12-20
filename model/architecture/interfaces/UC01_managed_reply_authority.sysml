package SysengUC01ManagedReplyAuthority {
    private import ScalarValues::String;
    private import SysengUC01ManagedLaunchProofEvidence::UC01ManagedReplyLaunchProof;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01ManagedEndpointAuthority::UC01ManagedDaemonIdentity;
    private import SysengUC01ManagedMessageAuthority::UC01ManagedMessageEvidence;

    item def UC01ManagedReplyEvidence {
        doc /* On the same managed reply path, the enrolled receiver verifies
               the actual incoming broker message against the pinned broker
               role artifact, installed endpoint and live accepted session.
               It corroborates the daemon sender's runtime process lifetime
               and endpoint against the independently enrolled daemon.
               Bind the received reply to the exact original request and
               authorized reply effect on the same admitted exchange.
               Expected daemon enrollment alone cannot prove receipt.
               This private evidence is excluded from public DesignReply
               and carries no protected writer authority. */
        item request : UC01ManagedMessageEvidence;
        item observedDaemon : UC01ManagedDaemonIdentity;
        item replyExchange : EvidenceExchange;
        item launchProof : UC01ManagedReplyLaunchProof;
        attribute acceptedSessionIdentity : String;
        attribute replyMessageIdentity : String;
        attribute canonicalReplyDigest : String {
            doc /* Match actual typed reply bytes and signed scope, including
                   expected authorized reply effect and exact connection. */
        }
        attribute senderLifetimeIdentity : String;
        attribute senderRoleArtifactIdentity : String;
        attribute replyEffectId : String;
    }
}
