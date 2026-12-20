package SysengUC01InitialScheduleObservations {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01InitialScheduleEffect::*;
    private import SysengUC01InitialScheduleReadback::*;

    item def FirstNeedsOrderObservations {
        doc /* Private exact admitted and captured DesignCall occurrence. No
               caller-proposed authority, settlement or readback. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute admittedAttemptId : String;
        attribute interviewFingerprint : String;
    }

    item def FirstNeedsPreflight {
        doc /* Independent read-only confirmation of a complete governed
               interview, current unused protected first/default authority,
               exact immutable base and existing Records first-state version.
               The Gateway allocates the distinct proposal exchange. */
        item interview : FirstNeedsOrderObservations;
        item proposalExchange : EvidenceExchange;
        attribute effectId : String;
        item base : BoundModelSelection;
        attribute proofId : String;
        attribute proofRevision : String;
        attribute policyRevision : String;
        attribute firstStateVersion : String;
    }

    enum def FirstNeedsSelectionDecision {
        doc /* Result of the trusted preflight for this exact internal
               occurrence. The ordinary decision requires independent
               off-profile, existing-stage or custom-order evidence. */
        enum unavailable;
        enum ordinary;
        enum fresh;
        enum recover;
    }

    action def ObserveFirstNeedsPreflight {
        doc /* Read actual scoped authority and check the still-admitted owner
               occurrence. Return no selection on incomplete interview,
               existing state, custom order or unproved authority. No writes. */
        in item interview : FirstNeedsOrderObservations;
        out attribute decision : FirstNeedsSelectionDecision = FirstNeedsSelectionDecision::unavailable;
        out item current : FirstNeedsPreflight[0..1];
        out attribute originalEffectReference : String[0..1] {
            doc /* Gateway-owned lookup reference to this exact independently
                   retained effect. Present only for read-only recovery. */
        }
    }

    item def FirstNeedsWriterObservation {
        doc /* Exact private write receipt projection. Suppression is an
               affirmative observation that Records entry was excluded. */
        item attempted : UC01FirstNeedsProposal;
        attribute suppressedBeforeForwarding : Boolean;
        item originalKey : UC01FirstNeedsEffectKey[0..1];
        item settlement : UC01FirstNeedsSettlement[0..1];
    }

    action def ExecuteFirstNeedsCreation {
        doc /* Stage the exact owned proposal, authorize and admit its one
               managed Records writer under the current Gateway fence. Gateway
               retains the actual original key before possible forwarding.
               Report suppression only when forwarding was excluded. A
               missing, contradictory or lost result after possible entry
               remains unresolved. This is not an invocation to reconcile. */
        in item selection : FirstNeedsPreflight;
        in item proposal : UC01FirstNeedsProposal;
        out item result : FirstNeedsWriterObservation[0..1];
    }

    action def ObserveCommittedFirstNeeds {
        doc /* Establish a distinct fresh authorized read exchange for the
               retained exact Gateway key and read authoritative Records.
               Proof of the original settlement is independent from current
               initialized Needs eligibility. This never opens a writer. */
        in item key : UC01FirstNeedsEffectKey;
        out item read : UC01FirstNeedsRead[0..1];
        out item observed : UC01FirstNeedsReadback[0..1];
    }
}
