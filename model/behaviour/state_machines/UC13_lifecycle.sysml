package SysengUC13Lifecycle {
    private import ScalarValues::*;
    private import SysengUC13Evidence::*;
    private import SysengUC13Workflow::LocateEditTargets;

    item def EditTargetReply {
        doc /* One completed execution supplies the status, exact targets and unresolved gaps together. */
        attribute complete : Boolean;
        ref targets : EditEvidence[*];
        attribute gaps : String[*];
    }

    state def EditTargetInvocation {
        doc /* Create one instance with the submitted intent and evidence. Each
               instance retains only its own reply. Clarification creates another instance. */
        ref item intent : EditIntent;
        ref item evidence : EditEvidence[*];
        ref item reply : EditTargetReply[0..1];

        entry; then evaluating;
        state evaluating {
            do action evaluate {
                first start;
                then action run : LocateEditTargets {
                    in item :>> submittedIntent = intent;
                    in item :>> submittedEvidence = evidence;
                }
                then action retainReply {
                    assign reply := new EditTargetReply(complete = run.complete,
                        targets = run.targets, gaps = run.gaps);
                }
                then done;
            }
        }
        transition exact first evaluating if reply.complete == true then completeReply;
        transition partial first evaluating if reply.complete == false then incompleteReply;
        state completeReply;
        state incompleteReply;
    }
    dependency from EditTargetInvocation::exact to SysengUC13Verification::VerifyExactEditTargetsBeforeSourceAccess,
        SysengUC13Verification::VerifyIncompleteEditTargetsBeforeSourceAccess;
    dependency from EditTargetInvocation::partial to SysengUC13Verification::VerifyIncompleteEditTargetsBeforeSourceAccess;
}
