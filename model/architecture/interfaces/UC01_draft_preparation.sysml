package SysengUC01DraftPreparationInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::BoundModelSelection;
    private import SysengWorkflowContracts::EvidenceExchange;
    private import SysengUC01Drafts::UC01ArtifactSlice;
    private import SysengUC01Drafts::UC01RevisionBinding;

    item def UC01DraftPreparationRead {
        doc /* Gateway-issued selection on the authenticated Design Control
               agent route. The requested stage selects a read and does not
               establish that stage as current or writable. */
        item exchange : EvidenceExchange;
        attribute stageName : String;
    }

    item def UC01DraftStageSchedule {
        doc /* The existing protected Design Control owner projects the
               independently approved project order and pending ordinary
               reviews. The designated final validation stage is in the
               effective order but never in the writable pending queue.
               Records checks distinct accepted stage identities, ordered and
               complete ordinary pending work and consistency with earlier
               revalidation. An approved head requires independently witnessed
               protected reopening at this version. This bounded slice has no
               reopening witness carrier and cannot authorize an approved head. */
        attribute effectiveOrder : String[1..*] ordered;
        attribute finalStage : String;
        attribute pendingStages : String[*] ordered;
    }

    item def UC01DraftStageScheduleUpdate {
        doc /* Protected engineer update bound to the same canonical Design
               compare-and-commit. An absent expected version is allowed only
               when Records independently establishes first installation. */
        attribute expectedDesignVersion : String[0..1] default = ();
        item schedule : UC01DraftStageSchedule;
    }

    item def UC01FirstNeedsSourceLineage {
        doc /* Exact initialization lineage from the authoritative same-version
               current readback. Records binds this original effect and
               protected reservation to the current version and canonical
               entry. The scoped first-draft reader matches this binding to
               the DraftReadSet version and base before relying on absence. */
        attribute originalEffectId : String;
        attribute reservationId : String;
        attribute designVersion : String;
        item base : BoundModelSelection;
    }

    item def UC01DraftReadSet {
        doc /* Project Records returns this only with the matching nonempty
               designVersion and continuing design observation. It attests
               the current stage, authorized immutable base selection and
               earlier approvals from the same project state. An absent
               predecessor within this result confirms that the stage has
               no working draft. An absent result establishes no facts.
               For first Needs, the authoritative schedule, canonical base
               and absence come from the independently corroborated current
               initialization readback, never only its original settlement.
               The reader verifies the same version at the first-draft read
               and treats later mismatches as unavailable, including restore.
               ModelAdapter verifies the canonical entry at the bound base
               before reading either the base or candidate model. */
        item request : UC01DraftPreparationRead;
        attribute currentStage : String {
            doc /* Exactly pendingStages[1] of the same-version authoritative
                   schedule. Return no draft read set if the head is missing,
                   final, mismatched or unwritable, or if accepted order,
                   pending membership or earlier revalidation is inconsistent.
                   Never skip a blocked head. */
        }
        item schedule : UC01DraftStageSchedule[0..1] default = () {
            doc /* Exact retained schedule read with the canonical Design,
                   version, source and earlier approvals. A native governed
                   draft requires this projection with a writable head. */
        }
        item base : BoundModelSelection;
        item predecessor : UC01RevisionBinding[0..1];
        item firstNeedsLineage : UC01FirstNeedsSourceLineage[0..1] default = () {
            doc /* Required only for the initial Needs read without a
                   predecessor. The canonical base, version and writable
                   Needs head must match. The continuing Needs path with a
                   retained predecessor uses its retained source and omits
                   this field. No other stage may use it. */
        }
        item approvedInputs : UC01RevisionBinding[*] ordered;
    }

    item def UC01DraftCandidate {
        doc /* The exact proposed stage, independently resolved base and
               fingerprint of the normalized ordered overlay. It conveys
               neither edit authorization nor a committed revision. */
        attribute stageName : String;
        item base : BoundModelSelection;
        attribute fingerprint : String;
    }

    item def UC01AffectedDraft {
        doc /* ModelAdapter independently observes the complete semantic
               change from the actual working predecessor to the disposable
               candidate. Use the immutable base as the prior state only
               when Records attests no working predecessor. Include removed
               and changed elements and the affected
               modeling patterns. Establish the affected artifact slices
               and revisions actually read. Do not infer them from path
               names, claimed inputs or the submitted fingerprint. Return
               no observation if any required inventory is incomplete.
               Design Control compares the actual read set to the approved
               set and checks the fresh validation identity and sequence. */
        item candidate : UC01DraftCandidate;
        attribute modelElements : String[*] ordered;
        attribute modelingPatterns : String[*] ordered;
        item candidateSlices : UC01ArtifactSlice[1..*] ordered;
        attribute touchedSlices : String[1..*] ordered {
            doc /* Includes touched slices removed from the candidate. */
        }
        item readInputs : UC01RevisionBinding[*] ordered;
    }
}
