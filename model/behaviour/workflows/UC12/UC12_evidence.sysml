package SysengUC12Evidence {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;

    item def ImpactRelation {
        doc /* Impact propagates from origin to affected. A known relation
               with an unresolved endpoint carries its identity and no target. */
        attribute identity : String;
        attribute origin : String;
        attribute affected : String[0..1];
    }
    item def RepositoryEvidence {
        doc /* Element identities and impact relations from the submitted repository state. */
        attribute elements : String[*];
        ref relations : ImpactRelation[*];
    }
    item def SubmittedChange {
        doc /* Normalized proposed or completed change. Targets include any
               endpoints directly affected by an evidenced removal. Introduced
               or deleted elements identified by the delta carry their own keys.
               Replaced and removed relations identify the superseded state facts. */
        attribute targets : String[*];
        attribute evidencedElements : String[*];
        attribute superseded : String[*];
        ref relations : ImpactRelation[*];
    }
    item def ImpactPath {
        doc /* Ordered element and relation identities connecting the change to one effect. */
        attribute effect : String;
        attribute nodes : String[1..*] ordered;
        attribute relationIds : String[*] ordered;
    }
    calc def ExtendImpact {
        doc /* Grow the reached set one supported effect at a time. Keep its
               first witness and terminate when no edge reaches a new effect. */
        in ref reached : ImpactPath[*];
        in ref relations : ImpactRelation[*];
        attribute keys : String[*] = reached.effect;
        ref eligible : ImpactRelation[*] ordered = relations->select {
            in edge : ImpactRelation; keys->includes(edge.origin) and
                edge.affected->notEmpty() and not keys->includes(edge.affected)
        };
        return ref paths : ImpactPath[*] = if eligible->isEmpty() ? reached else
            ExtendImpact((reached, AppendRelation(reached, eligible#(1))), relations);
    }
    calc def AppendRelation {
        doc /* Extend the witness ending at the origin of this relation. */
        in ref reached : ImpactPath[*];
        in ref edge : ImpactRelation;
        ref parentPath : ImpactPath = reached->select { in p : ImpactPath; p.effect == edge.origin }#(1);
        return ref path : ImpactPath = new ImpactPath(effect = edge.affected,
            nodes = (parentPath.nodes, edge.affected), relationIds = (parentPath.relationIds, edge.identity));
    }
}
