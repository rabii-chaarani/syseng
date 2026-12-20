package SysengUC02SelectionEvidence {
    private import ScalarValues::String;
    private import ControlFunctions::select;
    private import SequenceFunctions::*;
    private import SysengUC02Attempt::RequestEvidence;

    calc def PreviouslyValidSelections {
        doc /* A pinned evidence response may not contradict the accepted
               resolved selections of an open request. */
        in item prior : RequestEvidence[0..1];
        return attribute valid : String[*] = if prior->isEmpty() ? () else
            prior.scenarioSelections->select { in key : String; not prior.unresolvedSelections->includes(key) };
    }

    calc def UnresolvedAtVerifiedRevision {
        doc /* Keep the full selection and identify exactly what is absent. */
        in attribute selected : String[*];
        in attribute available : String[*];
        return attribute unresolved : String[*] = selected->select {
            in key : String; not available->includes(key)
        };
    }
}
