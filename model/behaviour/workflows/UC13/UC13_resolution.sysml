package SysengUC13Resolution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC13Evidence::*;

    action def ResolveEditTargets {
        doc /* Match the intended edit roles against the submitted evidence.
               Preserve each uniquely supported definition and name each unresolved role. */
        in item intent : EditIntent;
        in item repositoryEvidence : EditEvidence[*];
        out item targets : EditEvidence[*];
        out attribute gaps : String[*];
        ref candidates : EditEvidence[*];

        first start;
        then action matchRoles {
            assign candidates := repositoryEvidence->select {
                in e : EditEvidence; intent.requiredRoles->includes(e.editRole)
            };
        }
        then action assessUniqueness {
            assign gaps := (if intent.requiredRoles->isEmpty() and intent.openQuestions->isEmpty()
                ? "intended edit unspecified" else (), intent.openQuestions, intent.requiredRoles->select {
                in role : String; candidates->select { in e : EditEvidence; e.editRole == role }->size() != 1
            });
            assign targets := candidates->select {
                in e : EditEvidence; candidates->select { in other : EditEvidence;
                    other.editRole == e.editRole }->size() == 1
            };
        }
        then done;
    }
}
