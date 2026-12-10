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

    item def UC01DraftReadSet {
        doc /* Project Records returns this only with the matching nonempty
               designVersion and continuing design observation. It attests
               the current stage, authorized immutable base selection and
               earlier approvals from the same project state. An absent
               predecessor within this result confirms that the stage has
               no working draft. An absent result establishes no facts.
               ModelAdapter verifies the canonical entry at the bound base
               before reading either the base or candidate model. */
        item request : UC01DraftPreparationRead;
        attribute currentStage : String {
            doc /* Derived from the current design, independently of the
                   request. It must equal the requested writable stage. */
        }
        item base : BoundModelSelection;
        item predecessor : UC01RevisionBinding[0..1];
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
