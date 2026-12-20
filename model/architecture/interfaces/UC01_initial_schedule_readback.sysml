package SysengUC01InitialScheduleReadback {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01DraftPreparationInterface::UC01DraftStageSchedule;

    enum def UC01FirstNeedsSettlementKind {
        doc /* Only outcomes known from authoritative arbitration. */
        enum committed;
        enum noCommit;
    }

    item def UC01FirstNeedsSettlement {
        doc /* Records attests the exact original outcome. The committed
               case carries its distinct resulting version. The noCommit
               case has no resulting version and requires affirmative
               authoritative arbitration for this effect. Missing, mismatched
               or contradictory evidence after possible entry is unknown;
               vacancy, restoration or a bare flag never proves noCommit.
               This historical receipt establishes no current eligibility. */
        item key : UC01FirstNeedsEffectKey;
        attribute outcome : UC01FirstNeedsSettlementKind;
        attribute committedDesignVersion : String[0..1];
    }

    item def UC01FirstNeedsRead {
        doc /* A new read-only exchange on the authenticated owner lane.
               Gateway verifies the current read invocation and authorized
               project independently of the original effect key. The key
               selects only that historical effect. Reconcile from the
               protected reservation and Records. This never reopens a writer. */
        item exchange : EvidenceExchange;
        item key : UC01FirstNeedsEffectKey;
    }

    item def UC01FirstNeedsCurrent {
        doc /* Present only with the matching original committed settlement.
               From one authoritative current observation, compare the same
               nonempty initialized version, exact ordered schedule and
               canonical entry and immutable base against that settlement.
               Corroborate ordinary Needs pending head and affirmative
               absence of predecessor and earlier approvals. Prior proof
               consumption bars another writer. It does not invalidate this
               exact settled current initialization. Scope supersession,
               withdrawal or uncorroborated currentness bars readback. */
        item key : UC01FirstNeedsEffectKey;
        item base : BoundModelSelection;
        attribute designVersion : String;
        item schedule : UC01DraftStageSchedule;
    }

    item def UC01FirstNeedsReadback {
        doc /* Exact response to the fresh read exchange. A lost or disputed
               original settlement can remain unknown. Omit current when
               the current version or absence cannot be corroborated, even
               if the old committed settlement is known. Unknown, noCommit,
               mismatched settlement or contradictory modes require no
               current result. */
        item query : UC01FirstNeedsRead;
        item original : UC01FirstNeedsSettlement[0..1];
        item current : UC01FirstNeedsCurrent[0..1];
    }
}
