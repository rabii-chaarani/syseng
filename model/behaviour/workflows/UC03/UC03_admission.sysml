package SysengUC03Admission {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC03Structure::*;

    action def IdentifyComponent {
        doc /* Resolve the component in a readable submission or report the first blocking condition. */
        in item submittedModel : SubmittedModel;
        in attribute selection : String;
        out item component : ComponentEvidence[0..1];
        out item failure : GenerationFailure[0..1];
        ref matches : ComponentEvidence[*];

        first start;
        then action checkReadability;
        then modelRoute;
        decide modelRoute;
        if submittedModel.readable then resolveSelection;
        else reportUnreadable;
        action reportUnreadable {
            assign failure := new GenerationFailure(reason = "unreadable model",
                unresolvedSelection = (), unresolvedCategories = ());
        }
        then done;

        action resolveSelection {
            assign matches := submittedModel.components->select {
                in candidate : ComponentEvidence; candidate.selectionKey == selection
            };
        }
        then selectionRoute;
        decide selectionRoute;
        if matches->size() == 1 then acceptSelection;
        else reportSelection;
        action reportSelection {
            assign failure := new GenerationFailure(reason =
                if matches->isEmpty() ? "no matching component" else "multiple matching components",
                unresolvedSelection = selection, unresolvedCategories = ());
        }
        then done;

        action acceptSelection { assign component := matches#(1); }
        then done;
    }
}
