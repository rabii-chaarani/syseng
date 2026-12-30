package ItemTypingFixture {
private import SysengPlanningTypes::*;

            port def BarePort {
                doc /* Carries an untyped item. */
                in item bareInput;
            }
            item genericItem : Items::Item;
            action def BareAction {
                doc /* Receives an untyped item. */
                in item request;
            }
            action inheritBare : BareAction {
                in item :>> request;
            }

}