package UC01ProbeEntry {
    private import UC01ProbeLogic::Scenario;

    action Quick : Scenario {
        in attribute :>> cycles = 3;
    }

    action Slow : Scenario {
        in attribute :>> cycles = 200000;
    }
}
