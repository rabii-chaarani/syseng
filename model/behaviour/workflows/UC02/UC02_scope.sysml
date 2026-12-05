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
        doc /* Follow prerequisites only from this request's roots. Expand
               each element once even when several paths reach it. */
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

}
