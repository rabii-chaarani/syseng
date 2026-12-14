package UC01NativeTimingControl {
    private import SysengSystem::Syseng;
    private import SysengUC01NativeTimingVerificationExecution::NativeTimingCriteria;
    private import VerificationCases::VerdictKind;

    part system : Syseng;

    item complete : NativeTimingCriteria = new NativeTimingCriteria(
        authenticatedAuthority = VerdictKind::pass,
        executedRevisionAndScenario = VerdictKind::pass,
        singleLaunchAndReplay = VerdictKind::pass,
        observationAndPublication = VerdictKind::pass,
        containmentAndRecovery = VerdictKind::pass,
        scheduledAndRetainedState = VerdictKind::pass);

    item missingPublication : NativeTimingCriteria = new NativeTimingCriteria(
        authenticatedAuthority = VerdictKind::pass,
        executedRevisionAndScenario = VerdictKind::pass,
        singleLaunchAndReplay = VerdictKind::pass,
        containmentAndRecovery = VerdictKind::pass,
        scheduledAndRetainedState = VerdictKind::pass);

    item forbiddenLaunch : NativeTimingCriteria = new NativeTimingCriteria(
        singleLaunchAndReplay = VerdictKind::fail);
}
