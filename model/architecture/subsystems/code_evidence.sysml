package SysengCodeEvidence {
    private import SysengUC06Lifecycle::InvestigationInvocationLifecycle;
    private import SysengUC09Lifecycle::UC09InvocationLifecycle;
    private import SysengUC11Lifecycle::UC11InvocationLifecycle;
    private import SysengUC12Lifecycle::UC12InvocationLifecycle;
    private import SysengUC12ChangeEvidenceLifecycle::UC12EvidenceInvocationLifecycle;
    private import SysengUC13Lifecycle::EditTargetInvocation;
    private import SysengUC14Lifecycle::UC14InvocationLifecycle;
    private import SysengWorkflowDispatchInterface::WorkflowDispatchPort;

    part def CodeEvidence {
        doc /* Owns feature investigations, trace selection, test selection,
               impact assessment, edit target discovery and codebase
               examination. Uses revision-bound sources and reports gaps.
               UC14 uses the model adapter to validate each exact draft. */
        port work : WorkflowDispatchPort;
        part investigationInvocation[0..*] {
            exhibit state lifecycle : InvestigationInvocationLifecycle;
        }
        part traceInvocation[0..*] {
            exhibit state lifecycle : UC09InvocationLifecycle;
        }
        part testSelectionInvocation[0..*] {
            exhibit state lifecycle : UC11InvocationLifecycle;
        }
        part changeImpactInvocation[0..*] {
            exhibit state lifecycle : UC12InvocationLifecycle;
        }
        part changeEvidenceInvocation[0..*] {
            doc /* Owns the assessment and retained result for a UC12 submission with change evidence. */
            exhibit state lifecycle : UC12EvidenceInvocationLifecycle;
        }
        part editTargetInvocation[0..*] {
            exhibit state lifecycle : EditTargetInvocation;
        }
        part codebaseModellingInvocation[0..*] {
            exhibit state lifecycle : UC14InvocationLifecycle;
        }
    }
}
