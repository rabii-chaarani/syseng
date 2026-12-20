package SysengUC12Assessment {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC12Evidence::*;

    item def ImpactReport {
        doc /* Scoped impacts and specific evidence gaps returned to the caller. */
        attribute direct : String[*];
        ref downstream : ImpactPath[*];
        attribute unresolvedTargets : String[*];
        attribute unresolvedRelations : String[*];
        attribute incomplete : Boolean;
    }
    item def ImpactAssessmentReport :> ImpactReport {
        doc /* Scoped impacts and the named unresolved parts of change evidence. */
        attribute unresolvedChangeEvidence : String[*];
    }
    action def AssessDependencies {
        doc /* Preserve all supported witnesses and identify reachable relation gaps. */
        in attribute direct : String[*];
        in attribute unresolvedTargets : String[*];
        in item live : ImpactRelation[*];
        out item report : ImpactReport;
        ref reached : ImpactPath[*];
        ref downstream : ImpactPath[*];
        attribute unresolvedRelations : String[*];
        first start;
        then action traceDependencies {
            assign reached := ExtendImpact(direct->collect { in key : String;
                new ImpactPath(effect = key, nodes = key, relationIds = ()) }, live);
            assign downstream := reached->select { in p : ImpactPath; p.relationIds->notEmpty() };
            assign unresolvedRelations := live->select { in edge : ImpactRelation;
                reached.effect->includes(edge.origin) and edge.affected->isEmpty() }.identity;
        }
        then resultRoute;
        decide resultRoute;
        if unresolvedTargets->notEmpty() or unresolvedRelations->notEmpty() then returnPartial;
        else returnComplete;

        action returnPartial { assign report := new ImpactReport(direct = direct, downstream = downstream,
            unresolvedTargets = unresolvedTargets, unresolvedRelations = unresolvedRelations, incomplete = true); }
        then done;
        action returnComplete { assign report := new ImpactReport(direct = direct, downstream = downstream,
            unresolvedTargets = (), unresolvedRelations = (), incomplete = false); }
        then done;
    }
}
