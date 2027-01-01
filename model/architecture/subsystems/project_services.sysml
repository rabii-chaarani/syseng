package SysengProjectServices {
    private import SysengRecordsInterface::ProjectRecordsPort;
    private import SysengModelEvidenceInterface::ModelEvidencePort;
    private import SysengDesktopDeployment::UC08ScenarioExecutionProvider;
    private import SysengUC08NativeExecutionInterface::NativeScenarioExecutionPort;
    private import SysengRepositoryEvidenceInterface::RepositoryEvidencePort;
    private import SysengVerificationExecutionInterface::VerificationExecutionPort;

    part def ProjectRecords {
        doc /* SQLite holds authoritative project approvals, planning records
               and retained evidence. A UC02 save commits its request and
               exact candidate in one transaction before publication.

               For a standalone design, keep the interview, selected stages,
               exact draft bytes, revision history, validation results,
               versioned approval selection and decision history in broker-owned
               SQLite outside the project. Serialise selection changes with
               decision writes. Preserve the policy, evidence and human or
               automatic origin of every decision. Apply changes received
               during recovery before advancing. The agent and workers cannot
               directly change those records or supply an engineer decision.
               Isolate each project and design. Compare the expected current
               revision and approved inputs at each update. Record a decision
               and its stage transition atomically for the exact checked
               attempt and current policy revision. Human decisions also
               require the matching protected offer. Reject stale results
               and decisions. Read back durable state after interruption
               before allowing further work.

               Project Records retains the verified active UC01 edit-rule
               enrollment and scoped policy from protected deployment
               provisioning. It holds this state separately from the
               attempt's workflow policy. At restart re-establish the
               protected current selection before edits to an existing model. A retired
               enrollment or policy cannot reactivate through replay. If
               currentness cannot be established, the rule is unavailable.

               For first Needs initialization, atomically compare current
               first-project/default-only status, registered base, proof
               freshness, the exact live writer admission, and absence of
               earlier design, schedule or scenario authority. Commit the
               empty canonical Design ledger, initial schedule, design
               version, proof consumption and original settlement in one
               Records transaction. Protected reservation precedes this
               transaction. There is no cross-store atomic commit. A failed
               transaction leaves no partial design or schedule and does not
               release the old reservation. Original settlement can remain
               confirmed when its schedule is no longer current. Separately
               corroborate the current scoped version, head, canonical base
               and absent Needs predecessor before allowing draft preparation.
               Unknown settlement requires read-only reconciliation. */
        port access : ProjectRecordsPort;
    }

    part def ModelAdapter {
        doc /* The pinned OpenSysML CLI provides model loading, validation
               and semantic queries. The optional UC08 provider executes an
               authorized preparation and returns native evidence through
               this adapter. */
        port access : ModelEvidencePort;
        part scenarioExecution : UC08ScenarioExecutionProvider [0..1];
        private port nativeScenario : ~NativeScenarioExecutionPort [0..1];
        private connection nativeExecution connect nativeScenario to scenarioExecution.execute;
    }

    part def RepositoryAdapter {
        doc /* Resolves Git revisions and immutable worktree manifests.
               Uses codebaseGraph evidence from a matching generation and
               reports stale or unsupported evidence as gaps. */
        port access : RepositoryEvidencePort;
    }

    part def TestRunner {
        doc /* Supervises isolated executable checks against identified
               builds. Bounds execution, cleans up descendant processes and
               retains observations and the stop reason. Outputs are staged
               for the gateway to release. */
        port execute : VerificationExecutionPort;
    }
}
