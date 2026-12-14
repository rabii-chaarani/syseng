package SysengUC03Assessment {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC03Structure::*;

    action def AssessComponent {
        doc /* Return the five established memberships or the complete set of
               unresolved categories for one uniquely selected component. */
        in item component : ComponentEvidence;
        in attribute purpose : StructureUse;
        out item structure : ComponentStructure[0..1];
        out item failure : GenerationFailure[0..1];
        attribute unresolved : String[*];

        first start;
        then action checkMemberships { assign unresolved := UnresolvedCategories(component); }
        then categoryRoute;
        decide categoryRoute;
        if unresolved->isEmpty() then returnStructure;
        else reportCategories;
        action reportCategories {
            assign failure := new GenerationFailure(reason = "unresolved categories",
                unresolvedSelection = (), unresolvedCategories = unresolved);
        }
        then done;

        action returnStructure {
            assign structure := new ComponentStructure(intendedUse = purpose,
                folders = component.folders.entries, modules = component.modules.entries,
                internalParts = component.internalParts.entries, interfaces = component.interfaces.entries,
                dependencies = component.dependencies.entries);
        }
        then done;
    }
}
