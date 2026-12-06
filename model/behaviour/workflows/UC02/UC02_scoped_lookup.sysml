package SysengUC02ScopedLookup {
    private import SequenceFunctions::*;
    private import ScalarValues::Boolean;
    private import SysengUC02Observations::*;

    calc def EstablishedScopedView {
        doc /* An authoritative bound miss is valid. A closed record needs
               separate proof that accepted closure was established. */
        in item observed : ScopedPlanningObservation[0..1];
        return attribute established : Boolean = if observed->isEmpty() ? false else
            if not observed.boundToAdmittedCall or observed.status != AcquisitionStatus::established ? false else
            if observed.record->isEmpty() or not observed.record.closed ? true else
            observed.acceptedClosureEstablished == true;
    }

    action def ResolveScopedPlanningRecord {
        doc /* Resolve continuation against the live accepted state and applicable
               durable records inside one admitted sequence for the same ID.
               Each call settles before the next admits the same ID. When both
               sources establish absence, the ID is unknown within this scope.
               A failed lookup or conflicting records establish no route. */
        in item observations : PlanningWorkflowObservations;
        out item selected : ScopedPlanningObservation[0..1];
        action readLiveAcceptedState {
            out item observed : ScopedPlanningObservation[0..1] = observations.live;
        }
        action readDurableAcceptedState {
            out item observed : ScopedPlanningObservation[0..1] = observations.durable;
        }
        action settleScopedLookup {
            ref live : ScopedPlanningObservation[0..1] = readLiveAcceptedState.observed;
            ref durable : ScopedPlanningObservation[0..1] = readDurableAcceptedState.observed;
            assign selected := if not EstablishedScopedView(live) or not EstablishedScopedView(durable) ? () else
                if live.record->isEmpty() ? durable else
                if durable.record->isEmpty() ? live else
                if live.acceptedStateIdentity->isEmpty() or durable.acceptedStateIdentity->isEmpty() or
                    live.acceptedStateIdentity == "" or durable.acceptedStateIdentity == "" ? () else
                if live.acceptedStateIdentity == durable.acceptedStateIdentity and
                    live.record.requestId == durable.record.requestId and
                    live.record.callerId == durable.record.callerId and
                    live.record.modelRevision == durable.record.modelRevision and
                    live.record.closed == durable.record.closed and
                    (live.record.closed or (live.pending == durable.pending and
                     live.pinnedRevisionKey == durable.pinnedRevisionKey)) ? live else ();
        }
        first start then readLiveAcceptedState;
        succession first readLiveAcceptedState then readDurableAcceptedState;
        succession first readDurableAcceptedState then settleScopedLookup;
        succession first settleScopedLookup then done;
    }
}
