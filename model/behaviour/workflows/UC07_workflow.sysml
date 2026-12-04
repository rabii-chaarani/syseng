package SysengUC07Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC07::ReviewAnExistingDesign;
    private import SysengSystem::Syseng;

    item def ReviewMaterial {
        doc /* Resolved content for one selection, including supported references
               across model files. Each link identifies its design and criterion. */
        attribute architecture : String[*];
        attribute interfaces : String[*];
        attribute needs : String[*];
        attribute requirements : String[*];
        attribute constraints : String[*];
        attribute establishedLinks : String[*];
    }

    item def SelectedModelEvidence {
        doc /* Evidence from inspecting the selected model, its applicable criteria
               and its references. Expected entries identify specific elements or
               links for which that inspection establishes an expectation. */
        attribute readBlocker : String[0..1];
        item resolved : ReviewMaterial;
        attribute expectedDesign : String[*];
        attribute expectedLinks : String[*];
    }

    calc def MissingEntries {
        doc /* Return each expected identifier absent from the resolved selection. */
        in attribute expected : String[*];
        in attribute resolved : String[*];
        return attribute absent : String[*] = expected->select { in key : String;
            not resolved->includes(key) };
    }

    action def ReviewExistingDesignWorkflow {
        doc /* The engineer starts a standalone review without needing an active
               design or change approval and judges fit using the returned material. */
        in item selected : SelectedModelEvidence;
        out item material : ReviewMaterial[0..1];
        out attribute missingDesign : String[*];
        out attribute missingLinks : String[*];
        out attribute blocker : String[0..1];

        first start;
        then action readSelection;
        then readRoute;
        decide readRoute;
        if selected.readBlocker->notEmpty() then reportBlocker;
        else resolveMaterial;
        action reportBlocker { assign blocker := selected.readBlocker; }
        then done;

        action resolveMaterial { assign material := selected.resolved; }
        then action identifyGaps {
            assign missingDesign := MissingEntries(selected.expectedDesign,
                (material.architecture, material.interfaces));
            assign missingLinks := MissingEntries(selected.expectedLinks, material.establishedLinks);
        }
        then action presentReview { doc /* Deliver the resolved material and both gap lists to the engineer. */ }
        then done;
    }

    part syseng : Syseng { perform action review : ReviewExistingDesignWorkflow; }
    dependency useCaseTrace from ReviewExistingDesignWorkflow to ReviewAnExistingDesign;
}
