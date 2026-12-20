package SysengUC01ManagedFirstNeedsSession {
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01ManagedEndpointAuthority::*;
    private import SysengUC01ManagedMessageAuthority::UC01ManagedMessageEvidence;

    item def UC01ManagedFirstNeedsSession {
        doc /* Both received messages must match the exact governed
               operation, attempt and canonical request fingerprint.
               Bind their exact admitted exchanges to this exchange.
               Correlate the same project, caller, profile, session and
               installed daemon instance without merging their distinct
               channel endpoints and enrolled process identities.
               Gateway rechecks the original live sessions, actual
               message evidence and current authorization at writer
               entry. Each exact proof uses its own enrolled role process,
               actual typed message and attempt challenge. Both inbound
               challenge consumptions must be corroborated before reserve.
               Distinct lane evidence cannot be merged or substituted.
               A verified reply is separate and cannot authorize reserve
               or writer entry. An interrupted, replaced or reconnected lane
               cannot reuse the former writer admission.

               A historical recovery read can use the retained original
               message lineage only with a newly authenticated read
               selection. Historical evidence cannot reopen a writer. */
        item exchange : EvidenceExchange;
        item dispatch : UC01ManagedMessageEvidence {
            item :>> enrollment : UC01ManagedChannelEnrollment {
                attribute :>> channel = UC01ManagedChannel::agentDispatch;
            }
        }
        item observation : UC01ManagedMessageEvidence {
            item :>> enrollment : UC01ManagedChannelEnrollment {
                attribute :>> channel = UC01ManagedChannel::hostObservation;
            }
        }
    }
}
