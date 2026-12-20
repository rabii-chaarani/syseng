package SysengUC01WorkingDraftSourceInterface {
    private import ScalarValues::String;
    private import SysengWorkflowContracts::SourceFile;
    private import SysengUC01Drafts::UC01RevisionBinding;
    private import SysengWorkflowContracts::BoundModelSelection;

    item def UC01WorkingDraftSource {
        doc /* Independently established source of a committed working draft.
               The base includes the authenticated project, immutable snapshot
               and canonical entry. The overlay carries the exact normalized
               ordered submitted paths and contents from the authorized edit.
               The draft fingerprint identifies that overlay under the
               existing normalized signature. Inputs are the earlier approved
               revisions actually read. */
        item revision : UC01RevisionBinding;
        item base : BoundModelSelection;
        item overlay : SourceFile[1..*] ordered;
        item observedInputs : UC01RevisionBinding[0..*] ordered;
    }

    item def UC01WorkingDraftSourceCommit {
        doc /* With the exact updated design ledger, publish the new current
               revision and its source reference together. Compare the
               independently retained design version and stage predecessor
               for the same project. An absent predecessor asserts the stage
               has no working revision. Require the observed earlier inputs
               still match the approved read set at that compare. Verify the
               candidate overlay before publication. A failed compare or
               write leaves the prior design and source visible. */
        attribute expectedDesignVersion : String;
        item expectedPrevious : UC01RevisionBinding[0..1];
        item source : UC01WorkingDraftSource;
    }
}
