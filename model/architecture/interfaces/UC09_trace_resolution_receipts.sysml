package SysengUC09TraceResolutionReceipts {
    private import ScalarValues::Boolean;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengModelEvidenceInterface::ModelSelectionResolutionCall;
    private import SysengModelEvidenceInterface::ModelSelectionResolutionResult;
    private import SysengRepositoryEvidenceInterface::RepositorySelectionResolutionCall;
    private import SysengRepositoryEvidenceInterface::RepositorySelectionResolutionResult;
    private import SysengUC09TraceReceiptChecks::MatchesCurrentTraceExchange;
    private import SysengUC09TraceReceiptChecks::TraceGraphReceiptIsWellFormed;
    private import SysengUC09TraceSelectionInterface::TraceRepositoryGraphSelection;
    private import SysengWorkflowContracts::*;

    calc def TraceResolvedScopeIsValid {
        doc /* The resolver establishes the immutable snapshot. The gateway
               checks that the returned pin belongs to the admitted project. */
        in item caller : AuthenticatedCaller;
        in item scope : EvidenceScope;
        return attribute valid : Boolean =
            caller.role == CallerRole::engineer and caller.principalId != "" and
            caller.projectId != "" and scope.projectId == caller.projectId and scope.snapshotId != "";
    }

    calc def AdoptTraceModelResolution {
        doc /* Request is the gateway's recorded UC09 resolution call. The
               gateway establishes returnedForCall from ModelAdapter's
               authenticated return path for that exact call and operation.
               The bound result supplies the immutable snapshot and
               canonical entry for subsequent evidence requests. */
        in item request : ModelSelectionResolutionCall;
        in attribute outstanding : Boolean;
        in attribute returnedForCall : Boolean;
        in item response : ModelSelectionResolutionResult[0..1];
        return item selection : BoundModelSelection[0..1] =
            if returnedForCall and request.operation->isEmpty() and response->exists {
                in observed : ModelSelectionResolutionResult;
                MatchesCurrentTraceExchange(request.exchange, observed.exchange, outstanding) and
                observed.readFailure->isEmpty() and observed.blocker->isEmpty() and
                observed.bound->exists {
                    in bound : BoundModelSelection;
                    TraceResolvedScopeIsValid(request.caller, bound.scope) and bound.modelEntry != ""
                }
            } ? response.bound else ();
    }

    calc def AdoptTraceRepositoryResolution {
        doc /* Request is the gateway's recorded UC09 graph-binding
               resolution call. The gateway establishes returnedForCall
               from RepositoryAdapter's authenticated return path for that
               exact call and operation. Adopt the scope and graph receipt
               together from one accepted resolution. */
        in item request : RepositorySelectionResolutionCall;
        in attribute outstanding : Boolean;
        in attribute returnedForCall : Boolean;
        in item response : RepositorySelectionResolutionResult[0..1];
        return item resolution : RepositorySelectionResolutionResult[0..1] =
            if returnedForCall and request.bindTraceGraph->includes(true) and response->exists {
                in observed : RepositorySelectionResolutionResult;
                MatchesCurrentTraceExchange(request.exchange, observed.exchange, outstanding) and
                observed.blocker->isEmpty() and observed.scope->exists {
                    in scope : EvidenceScope;
                    TraceResolvedScopeIsValid(request.caller, scope)
                } and observed.traceGraph->exists {
                    in receipt : TraceRepositoryGraphSelection;
                    TraceGraphReceiptIsWellFormed(receipt)
                }
            } ? response else ();
    }
}
