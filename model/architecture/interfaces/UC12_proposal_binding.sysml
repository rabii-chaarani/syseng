package SysengUC12ProposalBinding {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::select;
    private import SysengUC12Interface::IncludesImpactPremise;
    private import SysengUC12Interface::ProposedImpactFacts;
    private import SysengUC12Interface::ProposedImpactRelation;
    private import SysengUC12Evidence::SubmittedChange;

    item def AcceptedProposedImpactChange :> SubmittedChange {
        doc /* Normalized accepted premises. Removed elements are resolved
               identities from the verified snapshot and remain direct
               targets even when their incident relations are withheld. */
        attribute removedElements : String[*];
    }

    calc def NamesProposedSupersession {
        doc /* One explicit use of an exact current relation identity is
               required for a proposed removal or replacement. */
        in attribute identity : String;
        in attribute currentRelationIds : String[*] ordered nonunique;
        in item proposal : ProposedImpactFacts;
        attribute supersessions : String[*] ordered nonunique = (proposal.removedRelations, proposal.replacements.supersedes);
        return attribute qualified : Boolean = identity != "" and
            currentRelationIds->select { in key : String; key == identity }->size() == 1 and
            supersessions->select { in key : String; key == identity }->size() == 1;
    }

    calc def QualifiesProposedRelation {
        doc /* An accepted relation is a premise attributable to the
               proposal. Endpoints must exist after accepted element
               changes. Collisions require an explicit replacement of the
               same identity. A replacement may also use a new identity. */
        in item relation : ProposedImpactRelation;
        in attribute supersedes : String[0..1];
        in attribute currentRelationIds : String[*] ordered nonunique;
        in attribute effectiveElementIds : String[*];
        in item proposal : ProposedImpactFacts;
        attribute proposedIds : String[*] ordered nonunique = (proposal.addedRelations.identity,
            proposal.replacements.replacement.identity);
        attribute noCollision : Boolean = not currentRelationIds->includes(relation.identity);
        return attribute qualified : Boolean = IncludesImpactPremise(proposal, relation, supersedes) and
            relation.identity != "" and
            relation.origin != "" and relation.affected != "" and
            effectiveElementIds->includes(relation.origin) and
            effectiveElementIds->includes(relation.affected) and
            proposedIds->select { in key : String; key == relation.identity }->size() == 1 and
            (if supersedes->isEmpty() ? noCollision else
                NamesProposedSupersession(supersedes, currentRelationIds, proposal) and
                    (noCollision or supersedes == relation.identity));
    }
}
