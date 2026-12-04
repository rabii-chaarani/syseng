package Stage9UC06Fixtures {
    private import SysengSystem::Syseng;
    private import SysengUC06Workflow::*;
    private import SysengUC06Evidence::*;
    private import SysengUC06VerificationExecution::*;

    part system : Syseng;

    item missingSelection : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = (), symptoms = ()),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ())),
        expected = new ExpectedReply(
            actions = (),
            outcomes = (),
            functions = (),
            gaps = (),
            clarification = ("missing selection"),
            observation = (),
            expectedBehaviour = ()));

    item unmatchedSelection : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("unknown"), symptoms = ()),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ())),
        expected = new ExpectedReply(
            actions = (),
            outcomes = (),
            functions = (),
            gaps = (),
            clarification = ("no matching feature"),
            observation = (),
            expectedBehaviour = ()));

    item ambiguousSelection : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ()),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start"),
                outcomes = ("ready"),
                functions = (),
                gaps = ("missing function"))),
        expected = new ExpectedReply(
            actions = (),
            outcomes = (),
            functions = (),
            gaps = (),
            clarification = ("ambiguous selection"),
            observation = (),
            expectedBehaviour = ()));

    item supportedSymptom : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck")),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ())),
        expected = new ExpectedReply(
            actions = ("finish", "start"),
            outcomes = ("closed", "ready"),
            functions = ("close", "open"),
            gaps = (),
            clarification = (),
            observation = ("stuck"),
            expectedBehaviour = ("ready")));

    item otherSymptom : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ("different")),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ())),
        expected = new ExpectedReply(
            actions = ("finish", "start"),
            outcomes = ("closed", "ready"),
            functions = ("close", "open"),
            gaps = (),
            clarification = (),
            observation = (),
            expectedBehaviour = ()));

    item noSymptom : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ()),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start", "finish"),
                outcomes = ("ready", "closed"),
                functions = ("open", "close"),
                gaps = ())),
        expected = new ExpectedReply(
            actions = ("finish", "start"),
            outcomes = ("closed", "ready"),
            functions = ("close", "open"),
            gaps = (),
            clarification = (),
            observation = (),
            expectedBehaviour = ()));

    item partialWithSymptom : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck")),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start"),
                outcomes = ("ready"),
                functions = (),
                gaps = ("missing function"))),
        expected = new ExpectedReply(
            actions = ("start"),
            outcomes = ("ready"),
            functions = (),
            gaps = ("missing function"),
            clarification = (),
            observation = ("stuck"),
            expectedBehaviour = ("ready")));

    item partialWithoutSymptom : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ()),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (new SymptomRelation(observation = "stuck", expected = "ready")),
                actions = ("start"),
                outcomes = ("ready"),
                functions = (),
                gaps = ("missing function"))),
        expected = new ExpectedReply(
            actions = ("start"),
            outcomes = ("ready"),
            functions = (),
            gaps = ("missing function"),
            clarification = (),
            observation = (),
            expectedBehaviour = ()));

    item noEstablishedEvidence : VerificationExample = new VerificationExample(
        request = new InvestigationRequest(selection = ("A"), symptoms = ("stuck")),
        features = (
            new FeatureEvidence(
                selectionKey = "Old",
                relations = (),
                actions = ("old action"),
                outcomes = ("old outcome"),
                functions = ("old function"),
                gaps = ()),
            new FeatureEvidence(
                selectionKey = "A",
                relations = (),
                actions = (),
                outcomes = (),
                functions = (),
                gaps = ("missing behaviour", "missing implementation"))),
        expected = new ExpectedReply(
            actions = (),
            outcomes = (),
            functions = (),
            gaps = ("missing behaviour", "missing implementation"),
            clarification = (),
            observation = (),
            expectedBehaviour = ()));
}
