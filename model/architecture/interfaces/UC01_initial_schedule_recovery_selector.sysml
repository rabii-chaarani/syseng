package SysengUC01InitialScheduleRecoverySelector {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01InitialScheduleReadback::UC01FirstNeedsRead;
    private import SysengUC01InitialScheduleReadback::UC01FirstNeedsReadback;

    item def UC01FirstNeedsRecoveryReference {
        doc /* Private broker-minted reference to exactly one owning
               occurrence, authenticated project and retained original
               initialization effect. Gate establishes the durable binding
               before possible forwarding independently of any writer
               receipt or Records row. This reference names read-only
               settlement lookup and confers no write or read authority.
               Its lookupId equals the broker-minted canonical effectId
               unique within the enforced owning scope and durably retained
               by the Gateway before forwarding. The lifecycle retains
               this same value as its original effect reference. Gateway checks
               that identity under the owner scope, never as a capability. */
        attribute lookupId : String;
    }

    item def UC01FirstNeedsRecoverySelection {
        doc /* Select the private original effect on a fresh authorized
               Design Control read exchange. Gateway resolves the reference
               from protected history and checks and consumes the exact
               current exchange and read purpose using the independently
               authenticated owning project. It then sends the existing
               full-key read to Records. For immediate current readback
               the owner obtains the protected same-effect reference in the
               current still-admitted writer occurrence and uses its own
               distinct immediate read exchange. Later recovery uses a
               separately admitted current read invocation. Neither path
               offers a full key on a generic owner Records selector.
               Missing, stale, substituted,
               reused, unauthorized or foreign selection leaves settlement
               unresolved. It cannot reenter the writer. */
        item exchange : EvidenceExchange;
        item reference : UC01FirstNeedsRecoveryReference;
    }

    item def UC01FirstNeedsRecoveryObservation {
        doc /* Gateway supplies its independently resolved full read key
               and exact fresh request separately from any Records
               readback. The resolvedRead can be present when Records is
               unavailable. It is never inferred from a Records echo.
               Any observed readback must correlate to this exact read.
               No authoritative readback is present without a resolved
               read. Failure to obtain a read produces no new evidence
               and does not erase a confirmed original settlement.
               Both projections are evidence only, with no live writer admission
               or authorizing capability projected in either. */
        item selection : UC01FirstNeedsRecoverySelection;
        item resolvedRead : UC01FirstNeedsRead[0..1];
        item readback : UC01FirstNeedsReadback[0..1];
    }
}
