package SysengUC01GovernedDraftOrderObservations {
    private import ScalarValues::Boolean;
    private import SysengUC15Effect::*;

    enum def UC01DraftWriteObservation {
        doc /* Owner observation of the single proposed working-draft commit.
               These outcomes specify work order, independently of any
               later transport or storage representation. */
        enum suppressed;
        enum failed;
        enum committed;
    }

    item def UC01DraftEditOrderObservations {
        doc /* Modeled observations for the isolated order review. The acting
               owner obtains and checks these from independent sources.
               The item does not define any caller or provider wire schema. */
        attribute preparationEstablished : Boolean;
        attribute initialRulesPermit : Boolean;
        item admitted : AttemptConditions;
        item draftEffect : ProposedEffect;
        attribute observedWrite : UC01DraftWriteObservation[0..1];
        attribute committedReadbackEstablished : Boolean;
    }
}
