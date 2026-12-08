package SysengUC02Observations {
    private import ScalarValues::String;
    private import ScalarValues::Boolean;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;

    enum def AcquisitionStatus {
        doc /* Whether an authoritative exchange established the observation. */
        enum established;
        enum aborted;
    }

    item def ScopedPlanningObservation {
        doc /* One source's observation for the authenticated project, principal,
               role and request ID. An established empty record proves absence
               within that scope. A durable closed record establishes closure
               only when prior accepted closure is independently established. */
        attribute status : AcquisitionStatus;
        attribute boundToAdmittedCall : Boolean {
            doc /* Independently verified invocation, request ID, project,
                   principal and role match the admitted lookup. */
        }
        attribute acceptedClosureEstablished : Boolean[0..1] {
            doc /* True only for independently established accepted closure.
                   A durable record's closed bit alone supplies no such proof. */
        }
        item record : RequestEvidence[0..1];
        attribute acceptedStateIdentity : String[0..1] {
            doc /* Independently established identity of the exact accepted
                   record, including retained plan and evidence when present.
                   It applies only to the resolved request scope. */
        }
        attribute pending : CallRoute;
        attribute pinnedRevisionKey : String[0..1];
    }

    item def PlanningRevisionObservation {
        doc /* A scoped observation of the requested revision and immutable pin.
               Established absence applies to that exact revision. An already
               accepted observation may supply the same exact pinned evidence. */
        attribute status : AcquisitionStatus;
        attribute boundToAdmittedCall : Boolean;
        attribute requestedKey : String;
        attribute pinnedKey : String[0..1];
        item revision : PlanningRevision[0..1];
    }

    item def PlanningRuleConfigurationObservation {
        doc /* One authoritative read of the engineer's current configuration
               for the authenticated project during this call. */
        attribute status : AcquisitionStatus;
        attribute boundToAdmittedCall : Boolean;
        attribute configurationKey : String;
        item rules : ConfiguredPlanningRule[*];
    }

    item def PlanningRuleResolutionObservation {
        doc /* Resolution of that exact configuration against the verified pin.
               An established blocker describes an authoritative rule failure. */
        attribute status : AcquisitionStatus;
        attribute boundToAdmittedCall : Boolean;
        attribute configurationKey : String;
        attribute pinnedKey : String;
        item rules : ResolvedPlanningRule[*];
        attribute blocker : String[0..1];
    }

    item def PlanningWorkflowObservations {
        doc /* Independently established observations consumed at the applicable
               action. A missing required observation is an operation failure. */
        item live : ScopedPlanningObservation[0..1];
        item durable : ScopedPlanningObservation[0..1];
        item revision : PlanningRevisionObservation[0..1];
        item configuration : PlanningRuleConfigurationObservation[0..1];
        item resolution : PlanningRuleResolutionObservation[0..1];
    }
}
