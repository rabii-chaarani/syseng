package Stage9UC12Fixtures {
    private import SysengSystem::Syseng;
    private import ControlFunctions::*;
    private import SysengUC12Workflow::*;
    private import SysengUC12Evidence::*;
    private import SysengUC12VerificationExecution::*;

    part system : Syseng;

    item addedDependency : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (new ImpactRelation(identity = "bc", origin = "B", affected = ("C")))),
        submittedChange = new SubmittedChange(
            targets = ("A"),
            evidencedElements = (),
            superseded = (),
            relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B")))),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("B", "C"),
            witnessNodes = ("path:B", "A", "B", "path:C", "A", "B", "C"),
            witnessRelations = ("path:B", "ab", "path:C", "ab", "bc"),
            partial = false));

    item remainingRepository : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(elements = ("A", "B", "C", "Other"), relations = ()),
        submittedChange = new SubmittedChange(
            targets = ("A"),
            evidencedElements = (),
            superseded = (),
            relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B")))),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("B"),
            witnessNodes = ("path:B", "A", "B"),
            witnessRelations = ("path:B", "ab"),
            partial = false));

    item completedChange : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "bc", origin = "B", affected = ("C")))),
        submittedChange = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("B", "C"),
            witnessNodes = ("path:B", "A", "B", "path:C", "A", "B", "C"),
            witnessRelations = ("path:B", "ab", "path:C", "ab", "bc"),
            partial = false));

    item mixedEvidence : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "bc", origin = "B", affected = ("C")),
                new ImpactRelation(identity = "gap", origin = "A", affected = ()))),
        submittedChange = new SubmittedChange(targets = ("A", "X"), evidencedElements = (), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = ("X"),
            relationsMissing = ("gap"),
            effects = ("B", "C"),
            witnessNodes = ("path:B", "A", "B", "path:C", "A", "B", "C"),
            witnessRelations = ("path:B", "ab", "path:C", "ab", "bc"),
            partial = true));

    item unresolvedChange : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B")))),
        submittedChange = new SubmittedChange(targets = ("X"), evidencedElements = (), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = (),
            targetsMissing = ("X"),
            relationsMissing = (),
            effects = (),
            witnessNodes = (),
            witnessRelations = (),
            partial = true));

    item clarifiedChange : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (new ImpactRelation(identity = "xb", origin = "X", affected = ("B")))),
        submittedChange = new SubmittedChange(targets = ("X"), evidencedElements = ("X"), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("X"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("B"),
            witnessNodes = ("path:B", "X", "B"),
            witnessRelations = ("path:B", "xb"),
            partial = false));

    item removedEndpoint : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "bc", origin = "B", affected = ("C")))),
        submittedChange = new SubmittedChange(targets = ("B"), evidencedElements = (), superseded = ("ab"), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("B"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("C"),
            witnessNodes = ("path:C", "B", "C"),
            witnessRelations = ("path:C", "bc"),
            partial = false));

    item removedRoute : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "bc", origin = "B", affected = ("C")))),
        submittedChange = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = ("ab"), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = (),
            effects = (),
            witnessNodes = (),
            witnessRelations = (),
            partial = false));

    item replacedRoute : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "bc", origin = "B", affected = ("C")))),
        submittedChange = new SubmittedChange(
            targets = ("A"),
            evidencedElements = (),
            superseded = (),
            relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("C")))),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = (),
            effects = ("C"),
            witnessNodes = ("path:C", "A", "C"),
            witnessRelations = ("path:C", "ab"),
            partial = false));

    item emptyChange : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (new ImpactRelation(identity = "ab", origin = "A", affected = ("B")))),
        submittedChange = new SubmittedChange(targets = (), evidencedElements = (), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = (),
            targetsMissing = (),
            relationsMissing = (),
            effects = (),
            witnessNodes = (),
            witnessRelations = (),
            partial = false));

    item alternativeWitness : VerificationExample = new VerificationExample(
        submittedRepository = new RepositoryEvidence(
            elements = ("A", "B", "C", "Other"),
            relations = (
                new ImpactRelation(identity = "ab", origin = "A", affected = ("B")),
                new ImpactRelation(identity = "ac", origin = "A", affected = ("C")),
                new ImpactRelation(identity = "BD-unresolved", origin = "B", affected = ()),
                new ImpactRelation(identity = "cd", origin = "C", affected = ("D")),
                new ImpactRelation(identity = "da", origin = "D", affected = ("A")))),
        submittedChange = new SubmittedChange(targets = ("A"), evidencedElements = (), superseded = (), relations = ()),
        expected = new ExpectedReply(
            directKeys = ("A"),
            targetsMissing = (),
            relationsMissing = ("BD-unresolved"),
            effects = ("B", "C", "D"),
            witnessNodes = ("path:B", "A", "B", "path:C", "A", "C", "path:D", "A", "C", "D"),
            witnessRelations = ("path:B", "ab", "path:C", "ac", "path:D", "ac", "cd"),
            partial = true));
}
