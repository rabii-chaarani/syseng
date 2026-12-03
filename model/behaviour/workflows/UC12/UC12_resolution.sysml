package SysengUC12Resolution {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC12Evidence::*;

    action def ResolveImpactInputs {
        doc /* Resolve each direct change target independently against the bound evidence. */
        in item repository : RepositoryEvidence;
        in item change : SubmittedChange;
        out attribute direct : String[*];
        out attribute unresolvedTargets : String[*];
        out item live : ImpactRelation[*];
        attribute known : String[*];
        first start;
        then action bindSubmittedEvidence {
            assign known := (repository.elements, change.evidencedElements);
            assign live := (repository.relations->select { in edge : ImpactRelation;
                not change.superseded->includes(edge.identity) and
                not change.relations.identity->includes(edge.identity) }, change.relations);
        }
        then action resolveChange {
            assign unresolvedTargets := change.targets->select { in key : String; not known->includes(key) };
        }
        then action establishDirectEffects {
            assign direct := change.targets->select { in key : String; known->includes(key) };
        }
        then done;
    }
}
