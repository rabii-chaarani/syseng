package LifeFixture {
private import ScalarValues::*;
private import SequenceFunctions::*;
private import SysengUC12Evidence::*;
private import SysengUC12Lifecycle::*;
state def proposalInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C"))));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def otherRevisionInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = ());
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def emptyScopeInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = ());
                in item :>> change = new SubmittedChange(targets = (), evidencedElements = (), superseded = (), relations = ());
            }
state def unresolvedChangeInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C"))));
                in item :>> change = new SubmittedChange(targets = ("X"), evidencedElements = (), superseded = (), relations = ());
            }
state def originalInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C")), new ImpactRelation(identity = "gap", origin = "A", affected = ())));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
state def clarifiedInputs :> UC12InvocationLifecycle {
                in item :>> repository = new RepositoryEvidence(elements = ("A", "B", "C"), relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C")), new ImpactRelation(identity = "gap", origin = "A", affected = ("D"))));
                in item :>> change = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B"))));
            }
}