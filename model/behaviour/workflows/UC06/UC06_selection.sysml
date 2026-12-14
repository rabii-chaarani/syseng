package SysengUC06Selection {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC06Evidence::FeatureEvidence;

    action def ResolveFeature {
        doc /* Identify one current feature or return the applicable clarification reason. */
        in attribute selection : String[0..1];
        in item features : FeatureEvidence[*];
        out item selected : FeatureEvidence[0..1];
        out attribute clarification : String[0..1];
        ref matches : FeatureEvidence[*];

        first start;
        then decide presence;
        if selection->isEmpty() then reportMissing;
        else resolveSelection;
        action reportMissing { assign clarification := "missing selection"; }
        then done;
        action resolveSelection {
            assign matches := features->select { in candidate : FeatureEvidence;
                candidate.selectionKey == selection };
        }
        then decide resolution;
        if matches->isEmpty() then reportUnmatched;
        if matches->size() > 1 then reportAmbiguous;
        else selectFeature;
        action reportUnmatched { assign clarification := "no matching feature"; }
        then done;
        action reportAmbiguous { assign clarification := "ambiguous selection"; }
        then done;
        action selectFeature { assign selected := matches#(1); }
        then done;
    }
}
