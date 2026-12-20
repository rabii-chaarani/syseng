package SysengUC01ManagedLaunchProofEvidence {
    private import ScalarValues::String;
    private import SysengUC01ManagedLaunchEnrollment::UC01ManagedLaunchEnrollment;
    private import SysengUC01ManagedMessageChallenge::*;

    item def UC01ManagedLaunchProofEvidence {
        doc /* Private verified proof result, never the key or signing
               ability. Match exact actual received canonical message, live
               enrolled process and registered verification key to receiver's
               expected challenge and independently current authorization.
               Correlate the consumed launch grant and its project,
               principal, profile, session and lane with the challenge.
               Match the actual accepted endpoint/connection, both
               enrolled lifetimes and roles and the authorized request.
               Consume the challenge atomically once in its scope.
               Unknown, conflicting, raced, revoked or reused proof supplies
               no evidence and no writer. Recheck established live enrolled
               process, role, session, recipient and authority at writer
               entry. Reply proof is read by the receiver after the actual
               reply, and grants no writer authorization. */
        item enrollment : UC01ManagedLaunchEnrollment;
        item challenge : UC01ManagedMessageChallenge;
        attribute challengeConsumptionId : String;
    }

    item def UC01ManagedInboundLaunchProof :> UC01ManagedLaunchProofEvidence {
        doc /* Consumed proof on a specific incoming managed broker lane. */
        item :>> challenge : UC01ManagedMessageChallenge {
            attribute :>> direction = UC01ManagedMessageDirection::toBroker;
        }
    }

    item def UC01ManagedReplyLaunchProof :> UC01ManagedLaunchProofEvidence {
        doc /* Consumed reply proof on receipt, with no writer authority. */
        item :>> challenge : UC01ManagedMessageChallenge {
            attribute :>> direction = UC01ManagedMessageDirection::fromBroker;
        }
    }
}
