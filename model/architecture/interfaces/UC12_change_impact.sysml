package SysengUC12Interface {
    private import ScalarValues::*;
    private import SequenceFunctions::isEmpty;
    private import SequenceFunctions::includes;
    private import ControlFunctions::exists;
    private import SysengWorkflowContracts::*;
    private import SysengWorkflowDispatchInterface::WorkflowDispatch;
    private import SysengUC12Assessment::ImpactAssessmentReport;
    private import SysengUC12ChangeEvidenceLifecycle::UC12EvidenceInvocationLifecycle;

    enum def ImpactChangeKind {
        doc /* Selects the evidence basis of the submitted change. */
        enum proposed;
        enum completed;
    }

    item def ProposedImpactRelation {
        doc /* Agent-declared premise with an explicit, stable identity and both endpoints. */
        attribute identity : String;
        attribute origin : String;
        attribute affected : String;
    }

    item def ProposedImpactReplacement {
        doc /* Explicitly replaces this exact relation from the selected snapshot. */
        attribute supersedes : String;
        item replacement : ProposedImpactRelation;
    }

    item def ProposedImpactFacts {
        doc /* Explicit premises assessed against one verified snapshot. Present
               with empty collections establishes an empty proposed delta.
               Preserve repeated facts through qualification so a disputed
               premise can be withheld and reported alongside supported facts. */
        attribute introducedElements : String[*] ordered nonunique;
        attribute removedElements : String[*] ordered nonunique;
        attribute removedRelations : String[*] ordered nonunique;
        item addedRelations : ProposedImpactRelation[*] ordered;
        item replacements : ProposedImpactReplacement[*] ordered;
    }

    item def AssessChangeImpactWithEvidenceCall :> AgentCall {
        doc /* Selects the enriched UC12 assessment. The repository is the
               selected snapshot for a proposal and the resulting snapshot
               for a completed change. Preserve every requested target. The
               mode-specific evidence may be absent and reported as a gap.
               A proposal and a completed base cannot share one submission. */
        item repository : SnapshotSelection;
        attribute targets : String[*];
        attribute kind : ImpactChangeKind;
        item proposal : ProposedImpactFacts[0..1];
        item completedBase : SnapshotSelection[0..1];
    }

    item def ChangeImpactEvidenceReply :> WorkflowReply, ImpactAssessmentReport {
        doc /* Projects the exact retained assessment. Version identities
               come from verified scopes. Accepted proposal facts remain
               attributable to the submission, including any premise used
               by a supported path. Named gaps qualify any retained subset. */
        attribute kind : ImpactChangeKind;
        attribute snapshotId : String[0..1];
        attribute baseSnapshotId : String[0..1];
        item appliedProposal : ProposedImpactFacts[0..1];
    }

    item def ChangeImpactEvidenceDispatch :> WorkflowDispatch {
        doc /* The gateway admits the exact enriched request with the
               independently matched agent attempt. Its inherited
               repositoryEvidenceScope binds the selected snapshot.
               The base is independently resolved under the same caller
               and invocation and is only present for a completed change. */
        item :>> request : AssessChangeImpactWithEvidenceCall;
        item completedBaseScope : EvidenceScope[0..1];
    }

    calc def MatchesImpactChangeKind {
        doc /* Reject a field intended for the other evidence mode. An
               absent field for the selected mode remains a named gap. */
        in item call : AssessChangeImpactWithEvidenceCall;
        return attribute valid : Boolean = if call.kind == ImpactChangeKind::proposed ?
            call.completedBase->isEmpty() else call.proposal->isEmpty();
    }

    calc def IncludesImpactPremise {
        doc /* Exact relation content and supersession must be in the
               submitted proposal before using the premise. */
        in item proposal : ProposedImpactFacts;
        in item relation : ProposedImpactRelation;
        in attribute supersedes : String[0..1];
        return attribute included : Boolean = if supersedes->isEmpty() ?
            proposal.addedRelations->includes(relation) else proposal.replacements->exists {
                in premise : ProposedImpactReplacement;
                premise.supersedes == supersedes and premise.replacement == relation
            };
    }

    dependency enrichedImpactRoute from ChangeImpactEvidenceDispatch to UC12EvidenceInvocationLifecycle;
}
