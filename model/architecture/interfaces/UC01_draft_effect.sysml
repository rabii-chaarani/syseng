package SysengUC01DraftEffectInterface {
    private import ScalarValues::Integer;
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01DraftPreparationInterface::UC01DraftCandidate;
    private import SysengUC01Edit::UC01EditRules;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengUC01DraftPolicyInterface::UC01DraftPolicyIdentity;

    item def UC01DraftRuleEvidence {
        doc /* The Gateway evaluates the complete active engineer policy
               from the matching authorized Records read over the exact
               independently observed semantic change for the same admitted
               attempt and candidate. Establish every applicable
               prohibition and matching explicit exception and whether an
               allow applies to the proposed edit. A complete evaluation
               alone can establish denial. Missing, foreign, incomplete or
               stale evidence is unavailable. Workflow or reply policy
               supplies no edit rule. */
        item authority : UC01DraftPolicyIdentity;
        item policyRead : EvidenceExchange;
        attribute agentAttemptId : String;
        item affectedWork : EvidenceExchange;
        item rules : UC01EditRules;
    }

    item def UC01DraftValidationIdentity {
        doc /* Design Control establishes a fresh identity and sequence
               from the live history for this candidate and read set before
               staging an edit. Reserve no validation execution here.
               Check currentness again before committing and register the
               same identity only after readback. */
        attribute attemptId : String;
        attribute sequence : Integer;
    }

    item def UC01DraftEffectBinding {
        doc /* Design Control proposes one updateProject for the same
               authenticated invocation, draft and established Records and
               model observations. Gateway checks the current matched
               agent attempt and re-reads the full active rule authority
               under the existing fence before actual writer entry.
               Require the fresh authority to match the complete evaluation
               for this exact admitted attempt, candidate and semantic
               exchange. Missing or mismatched facts suppress entry
               without asserting a rule denial. An exact R4 update carries
               that same matched authority and the staged successor.
               Records compares the active authority, design version,
               stage predecessor and observed inputs at the atomic commit. */
        item preparation : EvidenceExchange;
        item candidate : UC01DraftCandidate;
        item successor : UC01RevisionBinding;
        item validation : UC01DraftValidationIdentity;
        item ruleEvidence : UC01DraftRuleEvidence;
    }

    item def UC01DraftWriteKey {
        doc /* Gateway-issued Records write identity. Its exchange is bound
               to one exact update under the authenticated invocation, and
               its effect ID is the enclosing staged effect. */
        item exchange : EvidenceExchange;
        attribute effectId : String;
    }

    enum def UC01DraftWriteDisposition {
        doc /* Records write observation carried by the gateway. This is
               separate from the UC15 permission for the proposed effect. */
        enum noAttempt;
        enum failed;
        enum unknown;
        enum committed;
    }

    item def UC01DraftEffectReceipt {
        doc /* This receipt, its enclosing effect ID, the proposal and any
               StoreReceipt belong to the same invocation and exact effect.
               A suppressed gate has no provider receipt. A permitted
               effect can still have an observed Records refusal before
               the durable write. Failed requires an attempted write that did not
               commit. A forwarded attempt without authoritative settlement
               is unknown and must be reconciled before any fresh edit.
               Committed requires the matching Records receipt for the
               single R4 commit. Independently read back its exact working
               source before registration or validation. If readback is
               unavailable, preserve the commit and recover by reading it.
               Authorize reply publication separately. */
        item proposedEffect : UC01DraftEffectBinding;
        item recordWrite : UC01DraftWriteKey[0..1] {
            doc /* Present when the gateway forwarded the paired Records
                   update. A forwarded update may fail its precondition
                   before the write. The returned store observation must
                   distinguish that refusal from an attempted failure. */
        }
        attribute write : UC01DraftWriteDisposition;
        attribute committedDesignVersion : String[0..1] {
            doc /* Only from the matching confirmed Records receipt. The
                   independent read must establish that exact version and
                   the expected retained source before continuing. If the
                   observation has gone stale before registering the
                   prepared validation identity, recheck current Records. */
        }
    }
}
