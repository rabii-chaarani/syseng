package SysengRecordsInterface {
    private import ScalarValues::*;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsCreate;
    private import SysengUC01InitialScheduleReadback::*;
    private import SysengUC01DraftPreparationInterface::*;
    private import SysengUC01DraftEffectInterface::*;
    private import SysengUC01DraftPolicyInterface::*;
    private import SysengUC01DraftValidationInterface::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01Ledger::UC01ReviewLedger;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSource;
    private import SysengUC01WorkingDraftSourceInterface::UC01WorkingDraftSourceCommit;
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
        item workingDraftSource : UC01RevisionBinding[0..1] default = () {
            doc /* Gateway-owned read on the Design Control route for this
                   exact current working revision in the authenticated
                   project. The requested revision selects the record and
                   cannot supply its source or authority. */
        }
        item checkedScenarioOffer : UC01ScenarioReviewScope[0..1] default = ();
        item draftPreparation : UC01DraftPreparationRead[0..1] default = ();
        item firstNeedsRead : UC01FirstNeedsRead[0..1] default = () {
            doc /* Exclusive full-key read from Gateway for exact original
                   initialization settlement and eligible current state.
                   Gateway resolves this key under its authenticated
                   private owner lookup. An owner-supplied key on the
                   generic lane is refused. Neither ordinary reads nor
                   plain updates may turn this into first-state authority. */
        }
        item draftRegistrationRead : UC01DraftRegistrationRead[0..1] default = () {
            doc /* Select an exact retained registration on the authorized owner lane.
                   No generic design, policy or other Records read uses this field. */
        }
        item draftPolicy : UC01DraftPolicySelection[0..1] default = ();
        item draftReadback : EvidenceExchange[0..1] default = () {
            doc /* Fresh gateway-issued read for the exact workingDraftSource
                   selection after the matching Design Control agent write,
                   or to reconcile an unknown outcome before a fresh edit.
                   This correlation proves only which read was performed. */
        }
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
        item draftRegistrationObservation : UC01DraftRegistrationObservation[0..1] default = () {
            doc /* The independent scoped observation of the requested registration. */
        }
        item design : UC01ReviewLedger[0..1];
        attribute designVersion : String[0..1] default = () {
            doc /* For the scoped Design Control design read, return an
                   opaque version of that project's read state, including
                   authoritative absence. Retire the version on any change
                   to the design ledger or source bindings. Never reuse a
                   retired version, even if earlier contents recur. */
        }
        item workingDraftSource : UC01WorkingDraftSource[0..1] default = () {
            doc /* Read the design and source from the same authoritative
                   observation. No matching current revision or a missing
                   source binding leaves this value absent. These are the
                   retained ordered source files, read independently of the
                   review caller. ModelAdapter verifies the normalized
                   fingerprint and materialization before review uses them.
                   Ordinary reads do not return the working source. */
        }
        item draftReadSet : UC01DraftReadSet[0..1] default = ();
        item firstNeedsReadback : UC01FirstNeedsReadback[0..1] default = ();
        item activeDraftPolicy : UC01ActiveDraftPolicy[0..1] default = ();
        item draftReadback : EvidenceExchange[0..1] default = () {
            doc /* Exact scoped read exchange for the authoritative design,
                   version and source observed together. An absent source
                   or later design alone cannot settle an unknown write.
                   If current Records cannot establish the exact outcome,
                   keep reconciliation pending. */
        }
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
               engineer may configure planning rules independently of calls.
               A design-only update cannot create, change or revive a source
               binding. Preserve an unchanged binding or retire it according
               to the approved invalidation rules. Order all design writes
               against the same authoritative project state. A plain write
               must preserve intervening facts or be refused when its
               predecessor can no longer be established as current. */
        item caller : AuthenticatedCaller;
        item firstNeedsCreate : UC01FirstNeedsCreate[0..1] default = () {
            doc /* Exclusive initialization update on the admitted owner path.
                   All ordinary schedule, design, draft, scenario, planning
                   and examination update modes are absent. Records builds
                   the empty canonical Design itself. */
        }
        item draftValidationRegistration : UC01DraftValidationRegistration[0..1] default = () {
            doc /* Dedicated governed owner update under the existing updateProject
                   effect. Mutually exclusive with design replacement, a draft
                   source commit, planning and other update modes. Records
                   records one prepared attempt without replacing caller-supplied
                   design or source. Refuse a stale compare without mutation. */
        }
        item design : UC01ReviewLedger[0..1];
        item draftStageSchedule : UC01DraftStageScheduleUpdate[0..1] default = () {
            doc /* Only with the canonical Design update on the protected
                   engineer route. Compare the prior design version and
                   persist Design, its fresh version and the schedule in one
                   transaction. Ordinary changes without a schedule retire
                   it. A governed draft write must preserve or reassess the
                   authoritative schedule atomically with its compare-and-commit.
                   A governed registration that leaves pending work unchanged
                   must rebind the schedule to its new version. */
        }
        item draftWrite : UC01DraftWriteKey[0..1] default = () {
            doc /* Gateway-issued identity for the exact working-draft
                   commit associated with the admitted staged effect.
                   Required with workingDraftSourceCommit on this route. */
        }
        item draftRuleAuthority : UC01DraftPolicyIdentity[0..1] default = () {
            doc /* Required on the paired governed draft update. At commit
                   compare the complete current active authority with the
                   fenced attempt, alongside design version, predecessor
                   and approved input observations. Refuse when any fact
                   can no longer be established or has changed. */
        }
        item workingDraftSourceCommit : UC01WorkingDraftSourceCommit[0..1] default = () {
            doc /* Set only for an authorized working-draft publication on
                   the Design Control route, with design present and the
                   successor revision and observed inputs matching the
                   working entry in that design. Compare the full design
                   version, stage predecessor and earlier approvals against
                   current Records. Mismatched or unavailable evidence
                   leaves both unchanged. Preserve other ledger entries and
                   source bindings except for approved invalidations. */
        }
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
        item firstNeedsSettlement : UC01FirstNeedsSettlement[0..1] default = () {
            doc /* Present only for matching first Needs creation. Its exact
                   authoritative outcome and generic committed flag agree.
                   Other receipt modes are absent. Any contradiction or
                   identity mismatch after possible entry is unknown. */
        }
        item draftValidationRegistration : UC01DraftValidationRegistrationReceipt[0..1] default = () {
            doc /* Present only for the exact scoped registration. Registered
                   requires committed=true, a nonempty distinct settled version and
                   the registered ledger. Other dispositions require committed=false
                   with no settled version or ledger. A missing or contradictory
                   result after forwarding is unknown and does not prove no write.
                   A generic committed flag cannot substitute for this receipt. */
        }
        item draftWrite : UC01DraftWriteKey[0..1] default = () {
            doc /* Present for the matching scoped update. A missing or
                   mismatched response cannot establish a settled write. */
        }
        attribute draftWriteDisposition : UC01DraftWriteDisposition[0..1] default = () {
            doc /* noAttempt and failed require committed=false and no
                   committed design version or source. committed requires
                   committed=true and the exact successor, version and
                   source. A mismatched, contradictory or absent receipt
                   after forwarding is unknown at the gateway. Ordinary
                   updates omit this field. */
        }
        attribute committedDraftDesignVersion : String[0..1] default = () {
            doc /* The actual project design version produced by the
                   matching atomic commit. Absent for any other outcome. */
        }
        item committedWorkingDraftSource : UC01WorkingDraftSource[0..1] default = () {
            doc /* Exact source binding stored with the committed current
                   working draft. Absent for an unrelated or refused update. */
        }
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
