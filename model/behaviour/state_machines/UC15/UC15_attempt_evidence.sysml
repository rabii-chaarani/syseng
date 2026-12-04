package SysengUC15AttemptEvidence {
    private import ScalarValues::String;
    private import SysengUC15Effect::*;

    abstract state def AttemptEvidence {
        doc /* Inputs for one invocation and the correlated reply retained at completion. */
        ref item admission : AttemptConditions;
        ref item proposedEffects : ProposedEffect[*] ordered;
        attribute replyTo : String;
        attribute decision : String;
        attribute effectOutcomes : String[*] ordered nonunique;
    }
}
