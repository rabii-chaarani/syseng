package SysengUC03Structure {
    private import ScalarValues::*;

    enum def StructureUse {
        doc /* The agent requests an initial structure or an expected structure for comparison. */
        enum setup;
        enum comparison;
    }

    item def CategoryEvidence {
        doc /* Complete evidence establishes every member, including a known empty set.
               Partial and missing evidence both leave complete false. */
        attribute complete : Boolean;
        attribute entries : String[*];
    }

    item def ComponentEvidence {
        doc /* Model evidence for one component matching the supplied selection key. */
        attribute selectionKey : String;
        ref folders : CategoryEvidence;
        ref modules : CategoryEvidence;
        ref internalParts : CategoryEvidence;
        ref interfaces : CategoryEvidence;
        ref dependencies : CategoryEvidence;
    }

    item def SubmittedModel {
        doc /* Read-only view of the submitted model for this invocation. */
        attribute readable : Boolean;
        ref components : ComponentEvidence[*];
    }

    item def ComponentStructure {
        doc /* All five memberships derived from the uniquely selected component. */
        attribute intendedUse : StructureUse;
        attribute folders : String[*];
        attribute modules : String[*];
        attribute internalParts : String[*];
        attribute interfaces : String[*];
        attribute dependencies : String[*];
    }

    item def GenerationFailure {
        doc /* The reason and applicable unresolved items for a blocked invocation. */
        attribute reason : String;
        attribute unresolvedSelection : String[0..1];
        attribute unresolvedCategories : String[*];
    }

    calc def UnresolvedCategories {
        doc /* Assess every category even when an earlier category lacks evidence. */
        in ref component : ComponentEvidence;
        return attribute categories : String[*] =
            (if component.folders.complete ? () else "folders",
             if component.modules.complete ? () else "modules",
             if component.internalParts.complete ? () else "internal parts",
             if component.interfaces.complete ? () else "interfaces",
             if component.dependencies.complete ? () else "dependencies");
    }
}
