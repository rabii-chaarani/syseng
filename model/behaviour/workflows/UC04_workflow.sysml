package SysengUC04Workflow {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC04::GenerateStructureForNewRepository;

    item def ModelledComponent {
        doc /* Component name and its enclosing components, outermost first. */
        attribute componentName : String;
        attribute owningComponents : String[*] ordered nonunique;
    }

    item def ScaffoldSubmission {
        doc /* Evidence from reading this request's model and resolving its
               component ownership. A diagnostic identifies the cause when
               either operation cannot establish its result. */
        attribute readDiagnostic : String[0..1];
        attribute layoutDiagnostic : String[0..1];
        ref components : ModelledComponent[*];
    }

    item def DirectoryPlacement {
        doc /* One logical directory expressed as ordered segments from the repository root. */
        attribute segments : String[1..*] ordered nonunique;
    }

    item def RepositoryScaffold {
        doc /* Initial directory placements returned to the agent for repository setup. */
        ref directories : DirectoryPlacement[*];
    }

    action def GenerateRepositoryScaffoldWorkflow {
        doc /* The agent submits one model when the engineer requests setup.
               A corrected submission starts a fresh invocation. The agent
               receives the result and performs repository setup. */
        in item submitted : ScaffoldSubmission;
        out item scaffold : RepositoryScaffold[0..1];
        out attribute blocker : String[0..1];

        first start;
        then action readModel;
        then readRoute;
        decide readRoute;
        if submitted.readDiagnostic->notEmpty() then reportReadBlocker;
        else determineLayout;
        action reportReadBlocker { assign blocker := submitted.readDiagnostic; }
        then done;

        action determineLayout;
        then layoutRoute;
        decide layoutRoute;
        if submitted.layoutDiagnostic->notEmpty() then reportLayoutBlocker;
        else deriveScaffold;
        action reportLayoutBlocker { assign blocker := submitted.layoutDiagnostic; }
        then done;

        action deriveScaffold {
            out item layoutResult : RepositoryScaffold;
            assign layoutResult := new RepositoryScaffold(directories = submitted.components->collect {
                in component : ModelledComponent;
                new DirectoryPlacement(segments = (component.owningComponents, component.componentName))
            });
        }
        then action returnScaffold { assign scaffold := deriveScaffold.layoutResult; }
        then done;
    }

    part syseng : Syseng { perform action generate : GenerateRepositoryScaffoldWorkflow; }
    dependency useCaseTrace from GenerateRepositoryScaffoldWorkflow to GenerateStructureForNewRepository;
}
