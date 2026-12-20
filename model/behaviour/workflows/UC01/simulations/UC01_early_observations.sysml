package SysengUC01EarlyObservations {
    private import ScalarValues::*;
    private import SysengDesignTypes::SimulationRequest;
    private import SysengUC01Drafts::*;
    private import SysengUC01Simulation::UC01ExecutionState;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;

    item def UC01EarlyTarget {
        doc /* One fresh, system-bound invocation and its exact revision and scenario selection.
               The request supplies the revision and scenario selectors. The invocation identity
               comes from Syseng and cannot be selected or reused by the caller. */
        attribute attemptId : String;
        item revision : UC01RevisionBinding;
        attribute scenarioId : String;
    }

    item def UC01EarlyIntent {
        doc /* Evidence of the authenticated caller and their intent for this invocation,
               independently established from the actual request route and caller authority. */
        item target : UC01EarlyTarget;
        attribute requester : UC01Actor;
        attribute explicitlyRequested : Boolean[0..1] default = ();
        attribute authenticatedAndAuthorized : Boolean[0..1] default = ();
    }

    item def UC01EarlySelection {
        doc /* The current design revision and unique agreed scenario resolved for this attempt,
               with the agreed simulator inputs read from the design authority. */
        item target : UC01EarlyTarget;
        item scenario : SimulationRequest[0..1] default = ();
    }

    item def UC01EarlyStart {
        doc /* The independently observed start of a simulator run for one exact attempt. */
        item target : UC01EarlyTarget;
        attribute runId : String;
    }

    item def UC01EarlyRefusal {
        doc /* Independently observed denial at the simulator entry gate for one exact attempt. */
        item target : UC01EarlyTarget;
    }

    item def UC01EarlyTerminal {
        doc /* The terminal disposition observed for one actual run. An observed cancellation
               is a failed run with a cancellation diagnostic. */
        item run : UC01EarlyStart;
        attribute disposition : UC01ExecutionState[0..1] default = ();
        attribute expectedBehaviourObserved : Boolean[0..1] default = ();
        attribute diagnostic : String default = "";
    }

    calc def HasEarlyIdentity {
        doc /* Equality alone can match two omitted fields in sparse observations. */
        in attribute identity : String[0..1];
        return attribute present : Boolean = (identity > "") == true;
    }

    calc def IsIdentifiedEarlyTarget {
        doc /* Requires the attempt, scenario and all revision identifiers to be supplied. */
        in ref target : UC01EarlyTarget;
        return attribute identified : Boolean =
            HasEarlyIdentity(target.attemptId) and HasEarlyIdentity(target.scenarioId) and
            HasEarlyIdentity(target.revision.stageName) and HasEarlyIdentity(target.revision.revisionKey) and
            HasEarlyIdentity(target.revision.fingerprint);
    }

    calc def SameEarlyTarget {
        doc /* Matches a record to the same identified attempt and exact revision and scenario. */
        in ref requested : UC01EarlyTarget;
        in ref observed : UC01EarlyTarget;
        return attribute matches : Boolean =
            IsIdentifiedEarlyTarget(requested) and IsIdentifiedEarlyTarget(observed) and
            requested.attemptId == observed.attemptId and
            requested.scenarioId == observed.scenarioId and SameRevision(requested.revision, observed.revision);
    }

    action def ObserveEarlyEngineerIntent {
        doc /* Establish the authenticated actor, current authority and explicit early-run intent
               from the actual caller and operation for this attempt. An agent simulation proposal
               supplies no engineer intent. Evidence may be unavailable. */
        in item target : UC01EarlyTarget;
        out item intent : UC01EarlyIntent[0..1];
    }

    action def SelectCurrentEarlyScenario {
        doc /* Read the current revision from the design authority. Resolve the selected scenario
               and its inputs from that revision's agreed scenarios. Supply the exact offer,
               authenticated project and verified scenario terms read from the owning authority
               together with the selected scenario. Return no selection when that unique current
               agreement cannot be established. */
        in item target : UC01EarlyTarget;
        out item selected : UC01EarlySelection[0..1];
        out item atSelection : UC01AcceptedEarlyScenario[0..1];
    }

    action def AdmitEarlySimulation {
        doc /* Independently read the gateway's current project agreement and compare it with
               this invocation's retained selection witness, including the exact offer and verified
               terms. Return admission only for a current match and authenticated intent. Retain
               the admitted authority in the gateway for its separate entry check. */
        in item selected : UC01EarlySelection;
        in item atSelection : UC01AcceptedEarlyScenario;
        in item intent : UC01EarlyIntent;
        out item admitted : UC01EarlyTarget[0..1];
    }

    action def StartGovernedEarlySimulation {
        doc /* Request one governed execution with the exact selection and admitted attempt.
               Before entry, independently re-read the current agreement and compare it with
               the gateway's retained admission and the exact selection witness. Serialize the
               check and single entry with authority invalidation. Return start evidence only
               from independent observation of actual
               simulator entry. A dispatch or acknowledgement alone supplies no start evidence.
               Return refusal evidence only for an independently established denial at the entry
               gate. A diagnostic alone establishes neither entry nor refusal. */
        in item selected : UC01EarlySelection;
        in item atSelection : UC01AcceptedEarlyScenario;
        in item admitted : UC01EarlyTarget;
        out item observedStart : UC01EarlyStart[0..1];
        out item observedRefusal : UC01EarlyRefusal[0..1] = ();
        out attribute diagnostic : String[0..1];
    }

    action def ObserveEarlySimulationTerminal {
        doc /* Observe the terminal result independently for the exact started run, including
               an observed timeout, failure or cancellation. If observation is lost, leave
               terminal evidence absent without discarding the observed start. */
        in item run : UC01EarlyStart;
        out item terminal : UC01EarlyTerminal[0..1];
    }
}
