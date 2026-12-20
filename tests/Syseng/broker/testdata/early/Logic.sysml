package UC01ProbeLogic {
    private import ScalarValues::Integer;

    action def Scenario {
        in attribute cycles : Integer;
        out attribute observed : Integer;
        first start;
        then action beginFixture { assign observed := 1; }
        then while observed < cycles {
            assign observed := observed + 1;
        }
        then action finishFixture { assign observed := observed; }
        then done;
    }
}
