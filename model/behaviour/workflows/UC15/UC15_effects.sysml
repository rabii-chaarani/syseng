package SysengUC15Effects {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC15Effect::*;

    action def ProcessEffects {
        doc /* Apply the effect check separately to each candidate and retain its ordered outcome. */
        in item attempt : AttemptConditions;
        in item effects : ProposedEffect[*] ordered;
        out attribute effectOutcomes : String[*] ordered nonunique;
        attribute position : Integer = 1;

        first start;
        then nextEffect;
        merge nextEffect;
        then decide effectPending;
        if position <= effects->size() then assessEffect;
        else done;
        action assessEffect : CheckEffect {
            in item :>> passed = attempt;
            in item :>> effect = effects#(position);
        }
        then action recordOutcome {
            assign effectOutcomes := (effectOutcomes, assessEffect.outcome);
            assign position := position + 1;
        }
        then nextEffect;
    }
}
