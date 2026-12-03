package Stage9UC10LaunchFixtures {
    private import Stage9UC10Fixtures::*;
    private import SysengUC10LaunchVerificationExecution::LaunchExample;

    item successfulLaunch : LaunchExample = new LaunchExample(
        input = success, check = "check5", functions = ("primary5", "helper5"),
        build = "build5", criteria = "criteria5");
    item failingLaunch : LaunchExample = new LaunchExample(
        input = failed, check = "check6", functions = ("primary6", "helper6"),
        build = "build6", criteria = "criteria6");
    item earlyLaunch : LaunchExample = new LaunchExample(
        input = earlyConclusive, check = "check7", functions = ("primary7", "helper7"),
        build = "build7", criteria = "criteria7");
}
