package SysengUC02Scope {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengPlanningTypes::*;

    calc def UniqueKeys {
        doc /* Preserve first occurrence when several roots or rules identify
               the same prerequisite. */
        in attribute keys : String[*] ordered nonunique;
        return attribute distinctKeys : String[*] ordered = if keys->isEmpty() ? () else
            (keys#(1), UniqueKeys(keys->select { in key : String; key != keys#(1) }));
    }

    calc def Dependencies {
        doc /* Prerequisites declared at the revision plus links from resolved rules. */
        in attribute key : String;
        in ref links : PrerequisiteLink[*];
        return attribute keys : String[*] = UniqueKeys(links->select {
            in edge : PrerequisiteLink; edge.dependent == key
        }->collect { in edge : PrerequisiteLink; edge.prerequisite });
    }

    calc def Reach {
        doc /* Follow prerequisites only from this request's roots. Stop at each
               previously visited element even when prerequisites are cyclic. */
        in attribute frontier : String[*];
        in ref links : PrerequisiteLink[*];
        in attribute visited : String[*];
        attribute additions : String[*] = frontier->select {
            in key : String; not visited->includes(key)
        };
        return attribute keys : String[*] = if additions->isEmpty() ? visited else
            Reach(UniqueKeys(additions->collect { in key : String; Dependencies(key, links) }),
                links, (visited, additions));
    }

    calc def CycleFrom {
        doc /* A named cycle starts and ends at the same element. Search only
               reachable edges, and stop descending any already visited path. */
        in attribute rootKey : String;
        in attribute key : String;
        in ref links : PrerequisiteLink[*];
        in attribute path : String[*] ordered nonunique;
        attribute nextKeys : String[*] = Dependencies(key, links);
        return attribute cycle : String[*] ordered nonunique =
            if path->includes(key) ? (if key == rootKey ? (path, key) else ()) else
            FirstCycle(rootKey, nextKeys, links, (path, key), 1);
    }

    calc def FirstCycle {
        doc /* Return one witness through the first branch containing a cycle
               back to this root. */
        in attribute rootKey : String;
        in attribute branches : String[*] ordered;
        in ref links : PrerequisiteLink[*];
        in attribute path : String[*] ordered nonunique;
        in attribute position : Integer;
        attribute witness : String[*] ordered nonunique = if position > branches->size()
            ? () else CycleFrom(rootKey, branches#(position), links, path);
        return attribute cycle : String[*] ordered nonunique = if position > branches->size()
            or witness->notEmpty() ? witness else FirstCycle(rootKey, branches, links, path, position + 1);
    }
}
