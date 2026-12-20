package SysengUC06Context {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengUC06Evidence::*;

    action def BuildContext {
        doc /* Return established context and comparisons supported for this invocation. */
        in item evidence : FeatureEvidence;
        in attribute symptoms : String[*];
        out item context : InvestigationContext;
        first start;
        then action compareSymptoms {
            out item supported : SymptomRelation[*];
            assign supported := evidence.relations->select { in relation : SymptomRelation;
                symptoms->includes(relation.observation) and evidence.outcomes->includes(relation.expected) };
        }
        then action reply {
            assign context := new InvestigationContext(actions = evidence.actions,
                outcomes = evidence.outcomes, functions = evidence.functions,
                gaps = evidence.gaps, comparisons = compareSymptoms.supported);
        }

        then done;
    }
}
