package SysengUC02PlanningInputReads {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::*;

    enum def PlanningInputReadKind {
        doc /* The source-specific evidence acquired for the admitted call. */
        enum liveAcceptedRequest;
        enum durableAcceptedRequest;
        enum requestedRevision;
        enum configuredRules;
        enum resolvedRules;
    }

    enum def PlanningInputReadStatus {
        doc /* Separate an authoritative scoped absence from an unavailable read. */
        enum observed;
        enum verifiedAbsent;
        enum unestablished;
    }

    enum def AcceptedPlanningReadPhase {
        doc /* The independently accepted phase, separate from the closed
               bit of a record committed before confirmed delivery. */
        enum awaitingCorrection;
        enum awaitingRules;
        enum awaitingSave;
        enum closed;
    }

    item def PlanningInputReadKey {
        doc /* A dedicated gateway exchange locked to the scope, identified
               planning request and the query for that input. */
        item exchange : EvidenceExchange;
        item caller : AuthenticatedCaller;
        attribute planningRequestId : String;
        attribute kind : PlanningInputReadKind;
        attribute revisionKey : String[0..1];
        attribute pinnedRevisionKey : String[0..1];
        attribute configurationIdentity : String[0..1];
    }

    item def PlanningInputReadReceipt {
        doc /* Observe the exact scoped provider read. Payload identity
               accompanies the typed returned data on the existing port.
               The gateway independently checks the actual provider and
               payload together before assembling Planning observations. */
        item read : PlanningInputReadKey;
        attribute status : PlanningInputReadStatus;
        attribute payloadIdentity : String[0..1];
        attribute acceptedStateIdentity : String[0..1];
        attribute acceptedPhase : AcceptedPlanningReadPhase[0..1];
        attribute establishedPin : String[0..1];
        attribute establishedConfiguration : String[0..1];
    }

    calc def MatchesPlanningInputRead {
        doc /* Match the independent validated exchange and payload. A stale,
               unestablished or contradictory response establishes no fact. */
        in item expected : PlanningInputReadKey;
        in item receipt : PlanningInputReadReceipt[0..1];
        in attribute providerVerified : Boolean;
        in attribute outstanding : Boolean;
        in attribute verifiedPayload : String[0..1];
        return attribute matches : Boolean =
            if not providerVerified or not outstanding or receipt->isEmpty() ? false else
            MatchPlanningReadKeys(expected, receipt.read) and
            (expected.kind != PlanningInputReadKind::requestedRevision or
                (expected.revisionKey->notEmpty() and expected.revisionKey != "")) and
            (if receipt.status == PlanningInputReadStatus::verifiedAbsent ?
                receipt.read.kind != PlanningInputReadKind::resolvedRules and
                verifiedPayload->isEmpty() and receipt.payloadIdentity->isEmpty() and
                receipt.acceptedStateIdentity->isEmpty() and receipt.acceptedPhase->isEmpty() and receipt.establishedPin->isEmpty() and
                receipt.establishedConfiguration->isEmpty()
             else receipt.status == PlanningInputReadStatus::observed and verifiedPayload->notEmpty() and
                verifiedPayload != "" and receipt.payloadIdentity == verifiedPayload and
                EstablishedPlanningReadSubject(receipt));
    }

    calc def MatchPlanningReadKeys {
        doc /* Keep the two exchange identities and entire independently
               authenticated/project-scoped query together. */
        in item expected : PlanningInputReadKey;
        in item observed : PlanningInputReadKey;
        return attribute matches : Boolean =
            expected.exchange.invocationId != "" and expected.exchange.requestId != "" and
            expected.caller.projectId != "" and expected.caller.principalId != "" and expected.planningRequestId != "" and
            observed.exchange.invocationId == expected.exchange.invocationId and
            observed.exchange.requestId == expected.exchange.requestId and
            observed.caller.projectId == expected.caller.projectId and
            observed.caller.principalId == expected.caller.principalId and observed.caller.role == expected.caller.role and
            observed.planningRequestId == expected.planningRequestId and observed.kind == expected.kind and
            observed.revisionKey == expected.revisionKey and observed.pinnedRevisionKey == expected.pinnedRevisionKey and
            observed.configurationIdentity == expected.configurationIdentity;
    }

    calc def EstablishedPlanningReadSubject {
        doc /* Require the context needed by each successful observation. */
        in item receipt : PlanningInputReadReceipt;
        return attribute established : Boolean =
            if receipt.read.kind == PlanningInputReadKind::liveAcceptedRequest or
               receipt.read.kind == PlanningInputReadKind::durableAcceptedRequest ?
                receipt.acceptedStateIdentity->notEmpty() and receipt.acceptedStateIdentity != "" and
                receipt.acceptedPhase->notEmpty() and
                (if receipt.acceptedPhase == AcceptedPlanningReadPhase::awaitingCorrection or
                    receipt.acceptedPhase == AcceptedPlanningReadPhase::awaitingRules ?
                        receipt.establishedPin->notEmpty() and receipt.establishedPin != "" else true) and
                (receipt.read.pinnedRevisionKey->isEmpty() or receipt.establishedPin == receipt.read.pinnedRevisionKey)
            else if receipt.read.kind == PlanningInputReadKind::requestedRevision ?
                receipt.establishedPin->notEmpty() and receipt.establishedPin != "" and
                (receipt.read.pinnedRevisionKey->isEmpty() or receipt.establishedPin == receipt.read.pinnedRevisionKey)
            else if receipt.read.kind == PlanningInputReadKind::configuredRules ?
                receipt.establishedConfiguration->notEmpty() and receipt.establishedConfiguration != ""
            else receipt.establishedPin->notEmpty() and receipt.establishedPin != "" and
                receipt.establishedPin == receipt.read.pinnedRevisionKey and
                receipt.establishedConfiguration->notEmpty() and receipt.establishedConfiguration != "" and
                receipt.establishedConfiguration == receipt.read.configurationIdentity;
    }
}
