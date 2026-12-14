package SysengUC01ManagedMessageChallenge {
    private import ScalarValues::String;
    private import SysengUC01ManagedMessageScope::*;

    enum def UC01ManagedMessageDirection {
        doc /* Roles of proof sender and verifier in the existing exchange. */
        enum toBroker;
        enum fromBroker;
    }

    item def UC01ManagedMessageChallenge {
        doc /* Receiver-issued one-use challenge bound to the actual
               independently corroborated canonical message bytes. A
               recipient may issue it for a pending unauthorizing message
               identity or digest, before admitting an operation. Before
               authorization, validate proof over the actual received
               bytes and match the exact independently authorized scope. The role signer signs only its own approved
               canonical message within this exchange, and offers no generic
               signing operation. Bind exact message and other fields into
               proof. Do not accept role, process or authority from payload. */
        attribute challengeId : String;
        attribute messageIdentity : String;
        attribute canonicalFingerprint : String;
        attribute direction : UC01ManagedMessageDirection;
        item sender : UC01ManagedRoleLifetime;
        item recipient : UC01ManagedRoleLifetime;
        item scope : UC01ManagedMessageScope;
    }
}
