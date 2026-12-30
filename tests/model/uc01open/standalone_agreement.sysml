package StandaloneChecks {
private import ScalarValues::*;
private import SysengUC01Drafts::*;
private import SysengUC01StandaloneAgreement::*;
private import SysengWorkflowContracts::*;
item assemblyOne : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "assemblyOne";
    attribute :>> fingerprint = "fp-assemblyOne";
}
item assemblyTwo : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "assemblyTwo";
    attribute :>> fingerprint = "fp-assemblyTwo";
}
item human : AuthenticatedCaller {
    attribute :>> principalId = "one";
    attribute :>> projectId = "pilot";
    attribute :>> role = CallerRole::engineer;
}
item robot : AuthenticatedCaller {
    attribute :>> principalId = "one";
    attribute :>> projectId = "pilot";
    attribute :>> role = CallerRole::agent;
}
item firstTerms : ScenarioTerms {
    attribute :>> designId = "design";
    attribute :>> scenarioId = "first";
    attribute :>> inputs = "input";
    attribute :>> expectedBehaviour = "yes";
    attribute :>> closureFingerprint = "source";
    item :>> assembly = assemblyOne;
}
item firstTermsReceipt : Agreement {
    attribute :>> reviewId = "firstTerms";
    item :>> reviewer = human;
    item :>> terms = firstTerms;
}
item secondTerms : ScenarioTerms {
    attribute :>> designId = "design";
    attribute :>> scenarioId = "second";
    attribute :>> inputs = "input";
    attribute :>> expectedBehaviour = "yes";
    attribute :>> closureFingerprint = "source";
    item :>> assembly = assemblyOne;
}
item secondTermsReceipt : Agreement {
    attribute :>> reviewId = "secondTerms";
    item :>> reviewer = human;
    item :>> terms = secondTerms;
}
item wrongTerms : ScenarioTerms {
    attribute :>> designId = "design";
    attribute :>> scenarioId = "first";
    attribute :>> inputs = "input";
    attribute :>> expectedBehaviour = "no";
    attribute :>> closureFingerprint = "source";
    item :>> assembly = assemblyOne;
}
item wrongTermsReceipt : Agreement {
    attribute :>> reviewId = "wrongTerms";
    item :>> reviewer = human;
    item :>> terms = wrongTerms;
}
action checkAll {
    out attribute singleResult : Boolean;
    out attribute bothResult : Boolean;
    out attribute emptyResult : Boolean;
    out attribute partialResult : Boolean;
    out attribute wrongResult : Boolean;
    out attribute foreignResult : Boolean;
    out attribute staleResult : Boolean;
    out attribute unauthorizedResult : Boolean;
    out attribute uncertainResult : Boolean;
    out attribute duplicateResult : Boolean;
    first start; then action evaluate {
        assign singleResult := AllSelectedAgreed("design",assemblyOne,human,firstTerms,firstTermsReceipt,true);
        assign bothResult := AllSelectedAgreed("design",assemblyOne,human,(firstTerms,secondTerms),(firstTermsReceipt,secondTermsReceipt),true);
        assign emptyResult := AllSelectedAgreed("design",assemblyOne,human,(),(),true);
        assign partialResult := AllSelectedAgreed("design",assemblyOne,human,(firstTerms,secondTerms),firstTermsReceipt,true);
        assign wrongResult := AllSelectedAgreed("design",assemblyOne,human,firstTerms,wrongTermsReceipt,true);
        assign foreignResult := AllSelectedAgreed("other",assemblyOne,human,firstTerms,firstTermsReceipt,true);
        assign staleResult := AllSelectedAgreed("design",assemblyTwo,human,firstTerms,firstTermsReceipt,true);
        assign unauthorizedResult := AllSelectedAgreed("design",assemblyOne,robot,firstTerms,firstTermsReceipt,true);
        assign uncertainResult := AllSelectedAgreed("design",assemblyOne,human,firstTerms,firstTermsReceipt,false);
        assign duplicateResult := AllSelectedAgreed("design",assemblyOne,human,(firstTerms,wrongTerms),(firstTermsReceipt,wrongTermsReceipt),true);
    } then done;
}
}
