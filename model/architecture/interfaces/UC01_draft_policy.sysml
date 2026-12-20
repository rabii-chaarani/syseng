package SysengUC01DraftPolicyInterface {
    private import ScalarValues::Integer;
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01DraftPreparationInterface::UC01DraftCandidate;

    item def UC01DraftPolicySelection {
        doc /* A Gateway-issued read on the authenticated Design Control
               agent route for this exact candidate. The request selects
               current evidence and claims no engineer or rule authority. */
        item exchange : EvidenceExchange;
        item candidate : UC01DraftCandidate;
    }

    item def UC01DraftPolicyIdentity {
        doc /* Identity of one active rule authority verified by the broker
               against the protected installation enrollment and the
               engineer's proof. Project Records establishes it from
               verified deployment state. Compare the complete identity,
               never the rule revision alone. */
        attribute projectId : String;
        attribute engineerPrincipalId : String;
        attribute enrollmentId : String {
            doc /* Identifies the exact protected engineer credential and
                   current project enrollment. Replacement or revocation
                   retires the enrollment identity. */
        }
        attribute activationId : String {
            doc /* Identifies the effective scoped policy activation.
                   Equality of credentials, bytes or revision tokens
                   does not revive a retired activation after restart. */
        }
        attribute policyId : String;
        attribute policyRevision : String;
        attribute revisionScopeFingerprint : String;
        attribute ruleContentFingerprint : String;
    }

    item def UC01ActiveDraftPolicy {
        doc /* Project Records supplies this only from its currently active
               verified enrollment and complete immutable rule set covering
               the exact authenticated project and resolved base.
               Independently establish policy applicability to that scope.
               The matching request identifies the outstanding read and
               cannot supply those facts. An absent result is unavailable.
               Return the rule bytes only to the Gateway. */
        item selection : UC01DraftPolicySelection;
        item authority : UC01DraftPolicyIdentity;
        attribute normalizedRuleBytes : Integer[1..*] ordered nonunique {
            doc /* Exact ordered octets of authenticated rule material.
                   Reject values outside 0 through 255 and verify the
                   content fingerprint before evaluation.
                   The deployment proof and policy encoding are not
                   supplied by the agent or defined by this field. */
        }
    }
}
