package SysengUC06Evidence {
    private import ScalarValues::*;

    item def SymptomRelation {
        doc /* Evidence relating an observation to an expected outcome for one feature. */
        attribute observation : String;
        attribute expected : String;
    }

    item def FeatureEvidence {
        doc /* Current evidence for one feature, with identified model or implementation gaps. */
        attribute selectionKey : String;
        attribute actions : String[*];
        attribute outcomes : String[*];
        attribute functions : String[*];
        attribute gaps : String[*];
        ref relations : SymptomRelation[*];
    }
    item def InvestigationContext {
        doc /* Established context and supported comparisons returned for the selected feature. */
        attribute actions : String[*];
        attribute outcomes : String[*];
        attribute functions : String[*];
        attribute gaps : String[*];
        ref comparisons : SymptomRelation[*];
    }
    item def InvestigationRequest {
        doc /* The engineer's selection and observed symptoms for one invocation. */
        attribute selection : String[0..1];
        attribute symptoms : String[*];
    }
}
