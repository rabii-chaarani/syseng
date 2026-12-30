package Stage9VerdictFixture {
private import SysengSystem::Syseng;
private import SysengApprovalEvidence::*;
private import SysengUC03Verification::*;
part system : Syseng;
item foldersExpected : MembershipObservation {
    attribute :>> entries = ("src", "tests");
}
item foldersObserved : MembershipObservation {
    attribute :>> entries = ("src", "tests");
}
item modulesExpected : MembershipObservation {
    attribute :>> entries = ("Core");
}
item modulesObserved : MembershipObservation {
    attribute :>> entries = ("Core");
}
item partsExpected : MembershipObservation {
    attribute :>> entries = ("Worker");
}
item partsObserved : MembershipObservation {
    attribute :>> entries = ("Worker");
}
item interfacesExpected : MembershipObservation {
    attribute :>> entries = ();
}
item interfacesObserved : MembershipObservation {
    attribute :>> entries = ();
}
item dependenciesExpected : MembershipObservation {
    attribute :>> entries = ("Base");
}
item dependenciesObserved : MembershipObservation {
    attribute :>> entries = ("Base");
}
item removed : MembershipObservation {
    attribute :>> entries = ("src");
}
item repositoryOnly : MembershipObservation {
    attribute :>> entries = ("Legacy");
}
item expectedGap : MembershipObservation {
    attribute :>> entries = ("folders", "dependencies");
}
item observedGap : MembershipObservation {
    attribute :>> entries = ("folders", "dependencies");
}
item missingGap : MembershipObservation {
    attribute :>> entries = ("folders");
}
}