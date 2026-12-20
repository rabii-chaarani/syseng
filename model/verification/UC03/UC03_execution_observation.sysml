package SysengUC03VerificationObservation {
    private import SequenceFunctions::*;
    private import SysengUC03Workflow::GenerateComponentStructureWorkflow;
    private import SysengUC03VerificationExamples::*;

    action def ObserveSubmission {
        doc /* Exercise the approved structure workflow and capture every returned category and blocker. */
        in item example : VerificationExample;
        out item observedReply : ReplyObservation;
        first start;
        then action beginScope;
        then action exercise : GenerateComponentStructureWorkflow {
            in item :>> modelInput = example.modelInput;
            in attribute :>> selectionKey = example.selectionKey;
            in attribute :>> intendedUse = example.intendedUse;
        }
        then action endScope {
            assign observedReply := new ReplyObservation(
                hasStructure = exercise.structure->notEmpty(),
                hasFailure = exercise.failure->notEmpty(),
                why = if exercise.failure->notEmpty() ? exercise.failure.reason else (),
                selection = if exercise.failure->notEmpty() ? exercise.failure.unresolvedSelection else (),
                categories = if exercise.failure->notEmpty() ? exercise.failure.unresolvedCategories else (),
                correctUse = if exercise.structure->notEmpty() ? exercise.structure.intendedUse == example.intendedUse else false,
                folders = if exercise.structure->notEmpty() ? exercise.structure.folders else (),
                modules = if exercise.structure->notEmpty() ? exercise.structure.modules else (),
                internalParts = if exercise.structure->notEmpty() ? exercise.structure.internalParts else (),
                interfaces = if exercise.structure->notEmpty() ? exercise.structure.interfaces else (),
                dependencies = if exercise.structure->notEmpty() ? exercise.structure.dependencies else ());
        }
        then done;
    }
}
