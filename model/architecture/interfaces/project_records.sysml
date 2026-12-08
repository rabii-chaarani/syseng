package SysengRecordsInterface {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01EarlyObservations::UC01EarlyTarget;
    private import SysengUC01ScenarioRecords::UC01ScenarioAgreementRecord;
    private import SysengUC01ScenarioRecords::UC01CheckedScenarioOffer;
    private import SysengUC01ScenarioAgreementEvidence::UC01ScenarioReviewScope;
    private import SysengUC01ScenarioRecords::UC01ScenarioAgreementUpdates;
    private import SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome;
    private import SysengUC02Attempt::RequestEvidence;
    private import SysengPlanningTypes::ConfiguredPlanningRule;
    private import SysengUC14Examination::Examination;
    private import SysengUC15Interface::AgentAttempt;
    private import SysengUC02StoreReceipts::*;
    private import SysengUC02PlanningInputReads::*;
    private import SysengUC02SaveCheckpoint::PlanningSaveCheckpoint;
    private import SysengUC02SaveApplicationReceipt::PlanningSaveApplicationReceipt;

    item def RecordSelection {
        doc /* Selects project records and any planning request or examination.
               The broker supplies the authenticated project and caller.
               An applicable-policy read includes the correlated attempt. */
        item caller : AuthenticatedCaller;
        attribute requestId : String[0..1];
        item planningRead : PlanningInputReadKey[0..1];
        item planningSaveRead : PlanningSaveRead[0..1];
        attribute examinationId : String[0..1];
        item attempt : AgentAttempt[0..1];
        item scenarioSelection : UC01EarlyTarget[0..1] default = ();
        item checkedScenarioOffer : UC01ScenarioReviewScope[0..1] default = ();
    }

    item def RetainedExamination {
        doc /* A broker-owned examination bound to the originating caller.
               The examined scope and version come from the provider. */
        attribute examinationId : String;
        item caller : AuthenticatedCaller;
        item examined : Examination;
    }

    item def StoredAttemptPolicy {
        doc /* The stored approved workflow policy for the requested attempt
               and operation. The gateway observes the actual route and live
               tool availability separately. */
        attribute projectId : String;
        attribute attemptId : String;
        attribute operation : String;
        attribute policyRevision : String;
        attribute workflow : String;
        attribute step : String;
        attribute requiredTool : String;
        attribute requiredStep : String;
        attribute stepPermits : Boolean;
    }

    item def ProjectRecordsResult {
        doc /* Authoritative records and any blocker for the selected scope.
               The ordinary tool reply is a projection of workflow results. */
        item design : UC01ReviewLedger[0..1];
        item scenarioAuthority : UC01ScenarioAgreementRecord[0..1] default = ();
        item checkedScenarioOffer : UC01CheckedScenarioOffer[0..1] default = ();
        item planning : RequestEvidence[0..1];
        item configuredRules : ConfiguredPlanningRule[*];
        item planningRead : PlanningInputReadReceipt[0..1];
        item planningSaveRead : PlanningSaveReadReceipt[0..1];
        item examination : RetainedExamination[0..1];
        item policy : StoredAttemptPolicy[0..1];
        attribute blocker : String[0..1];
    }

    item def ProjectRecordUpdate {
        doc /* A trusted gateway update for one selected record. A completed
               planning request and its exact plan commit together. The
               engineer may configure planning rules independently of calls. */
        item caller : AuthenticatedCaller;
        item design : UC01ReviewLedger[0..1];
        item planning : RequestEvidence[0..1];
        item planningSave : PlanningSaveExchange[0..1] {
            doc /* Required for the governed UC02 save. The gateway constructs
                   this binding before forwarding the exact planning record. */
        }
        item planningCheckpoint : PlanningSaveCheckpoint[0..1];
        item planningApplication : PlanningSaveApplicationReceipt[0..1];
        item planningPublication : PlanningReplyPublicationEvidence[0..1] {
            doc /* Gateway-verified actual caller delivery for the original
                   authoritative commit. Retain before owner application. */
        }
        item planningRules : SysengUC02Interface::ConfigurePlanningRules[0..1];
        item scenarioUpdates : UC01ScenarioAgreementUpdates[0..1] default = ();
        item examination : RetainedExamination[0..1];
    }

    item def StoreReceipt {
        doc /* The store reports whether the selected record was committed. */
        attribute committed : Boolean;
        attribute scenarioOutcomes : UC01ScenarioAgreementOutcome[0..*] ordered default = ();
        item issuedScenarioOffers : UC01CheckedScenarioOffer[0..*] ordered default = () {
            doc /* Exact pending offers actually committed by issue changes. */
        }
        attribute blocker : String[0..1];
        attribute planningCheckpointIdentity : String[0..1];
        attribute planningPublicationIdentity : String[0..1] {
            doc /* Identity of the exact independently verified and durably
                   retained publication. It carries no owner application. */
        }
        item planningResult : PlanningStoreResult[0..1] {
            doc /* Correlated store receipt for planningSave updates. The
                   gateway verifies the source and transaction before use. */
        }
    }

    item def PlanningSaveReadReceipt {
        doc /* Echo the read and return the independently established original
               store receipt if available. Absence proves no disposition. */
        item query : PlanningSaveRead;
        item originalReceipt : StoreReceipt[0..1];
        item currentCheckpoint : PlanningSaveCheckpoint[0..1];
        item ownerApplication : PlanningSaveApplicationReceipt[0..1];
        item retainedPublication : PlanningReplyPublicationEvidence[0..1] {
            doc /* Re-read the exact delivered plan and request identity
                   alongside its original store receipt and checkpoint. */
        }
    }

    port def ProjectRecordsPort {
        doc /* Provider view of typed record reads and commits made by the gateway. */
        in item selection : RecordSelection[0..1];
        out item records : ProjectRecordsResult[0..1];
        in item update : ProjectRecordUpdate[0..1];
        out item commit : StoreReceipt[0..1];
    }
}
