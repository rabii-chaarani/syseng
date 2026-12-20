package SysengUC01ManagedLaneMessage {
    private import ScalarValues::String;

    item def UC01ManagedLaneMessage {
        doc /* Actual received typed message and independently observed live
               sender evidence on the enrolled XPC session for this lane.
               The canonical digest covers the lane's actual typed bytes,
               not only the common admitted interview fingerprint. */
        attribute acceptedSessionIdentity : String;
        attribute messageIdentity : String;
        attribute senderLifetimeIdentity : String;
        attribute senderRoleArtifactIdentity : String;
        attribute canonicalLaneMessageDigest : String;
    }
}
