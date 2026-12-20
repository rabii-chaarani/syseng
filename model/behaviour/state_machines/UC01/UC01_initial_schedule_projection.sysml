package SysengUC01InitialScheduleProjection {
    private import ScalarValues::*;
    private import SysengUC01InitialScheduleEffect::UC01FirstNeedsEffectKey;
    private import SysengUC01InitialScheduleSelection::FirstNeedsScheduleSelection;

    abstract state def FirstNeedsScheduleProjection :> FirstNeedsScheduleSelection {
        doc /* Private evidence retained for this occurrence, independent
               of the ordinary outward DesignReply. */
        ref item retainedKey : UC01FirstNeedsEffectKey[0..1];
        attribute eligible : Boolean = false;
        attribute commitConfirmed : Boolean = false;
        attribute confirmedVersion : String[0..1];
        attribute unknownSettlement : Boolean = false;
    }
}
