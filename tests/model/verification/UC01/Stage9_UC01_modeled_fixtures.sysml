package Stage9UC01Fixtures {
private import SysengSystem::Syseng;
private import SysengUC01NeedsVerificationExecution::NeedsExample;
private import SysengUC01OrderVerificationExecution::OrderExample;
private import SysengUC01TimingVerificationExecution::TimingExample;
private import SysengUC01DesignVerificationExecutionObservations::*;
private import SysengUC01DesignVerificationExecutionStage::StageExpectation;
private import SysengUC01DesignVerificationExecutionReassessment::ReassessmentExpectation;
private import SysengUC01DesignVerificationExecutionReview::ReviewExpectation;
private import SysengUC01DesignVerificationExecutionFinal::FinalExpectation;
private import ScalarValues::*;
private import SequenceFunctions::*;
private import ControlFunctions::*;
private import SysengDesignTypes::*;
private import SysengModelTypes::*;
private import SysengApprovalEvidence::*;
private import SysengUC01Workflow::*;
private import SysengUC01Assembly::*;
private import SysengUC01Stage::*;
private import SysengUC01Ledger::*;
private import UC01FixtureMaterial::*;
item needsPart : UC01ArtifactSlice {
    attribute :>> sliceId = "needsPart";
    attribute :>> modelPart = UC01ModelPart::needsAndUseCases;
}
item reqPart : UC01ArtifactSlice {
    attribute :>> sliceId = "reqPart";
    attribute :>> modelPart = UC01ModelPart::requirements;
}
item archPart : UC01ArtifactSlice {
    attribute :>> sliceId = "archPart";
    attribute :>> modelPart = UC01ModelPart::architectureAndInterfaces;
}
item behaviourPart : UC01ArtifactSlice {
    attribute :>> sliceId = "behaviourPart";
    attribute :>> modelPart = UC01ModelPart::behaviour;
}
item vcPart : UC01ArtifactSlice {
    attribute :>> sliceId = "vcPart";
    attribute :>> modelPart = UC01ModelPart::verificationCases;
}
item needsR1 : UC01RevisionBinding {
    attribute :>> stageName = "Needs";
    attribute :>> revisionKey = "needsR1";
    attribute :>> fingerprint = "fp-needsR1";
}
item designR1 : UC01RevisionBinding {
    attribute :>> stageName = "Design";
    attribute :>> revisionKey = "designR1";
    attribute :>> fingerprint = "fp-designR1";
}
item needsStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "needsStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item needsStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part needsStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 1;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item needsStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 1;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "needsStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = needsStepAttemptEvent;
}
item needsStepReply : UC01ApprovalReply {
    attribute :>> offerId = "needsStepAttempt";
    attribute :>> draftId = "needsStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item needsStepPlan : UC01StageWorkPlan {
    item :>> candidate = needsStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = needsStepEdit;
    item :>> validation = needsStepAttempt;
    item :>> reply = needsStepReply;
}
item needsStep : UC01WorkStep {
    item :>> plan = needsStepPlan;
    item :>> feedback = ();
}
item designStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "designStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item designStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part designStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 2;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item designStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 2;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "designStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = designStepAttemptEvent;
}
item designStepReply : UC01ApprovalReply {
    attribute :>> offerId = "designStepAttempt";
    attribute :>> draftId = "designStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item designStepPlan : UC01StageWorkPlan {
    item :>> candidate = designStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = designStepEdit;
    item :>> validation = designStepAttempt;
    item :>> reply = designStepReply;
}
item designStep : UC01WorkStep {
    item :>> plan = designStepPlan;
    item :>> feedback = ();
}
item endPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "endPlanRevision";
    attribute :>> fingerprint = "fp-endPlanRevision";
}
item endPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item endPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item endPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item endPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item endPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item endPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "endPlan";
    item :>> revision = endPlanRevision;
    item :>> manifest = (endPlanSlice0, endPlanSlice1, endPlanSlice2, endPlanSlice3, endPlanSlice4);
}
part endPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-endPlanRevision";
    attribute :>> sequence = 3;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item endPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 3;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "endPlanValidation";
    item :>> checked = endPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = endPlanValidationEvent;
}
item endPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item endPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = endPlanScenario;
    item :>> observedRevision = endPlanRevision;
}
item endPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "endPlanValidation";
    attribute :>> draftId = "endPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item endPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = endPlanApproval;
}
item endPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "endPlanValidation";
    attribute :>> sequence = 3;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = endPlanRevision;
}
item endPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = endPlanAssembly;
    item :>> validation = endPlanValidation;
    item :>> traceEvidence = endPlanTrace;
    item :>> observations = (endPlanObservation0);
    item :>> confirmation = endPlanReply;
}
item useCaseSlice : UC01ArtifactSlice {
    attribute :>> sliceId = "useCaseSlice";
    attribute :>> modelPart = UC01ModelPart::needsAndUseCases;
}
item useCaseR1 : UC01RevisionBinding {
    attribute :>> stageName = "Use cases";
    attribute :>> revisionKey = "useCaseR1";
    attribute :>> fingerprint = "fp-useCaseR1";
}
item useCaseStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "useCaseStepDraft";
    item :>> revision = useCaseR1;
    item :>> slices = (useCaseSlice);
    item :>> inputs = (needsR1);
}
item useCaseStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("useCaseSlice");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part useCaseStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-useCaseR1";
    attribute :>> sequence = 4;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item useCaseStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 4;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "useCaseStepAttempt";
    item :>> checked = useCaseR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = useCaseStepAttemptEvent;
}
item useCaseStepReply : UC01ApprovalReply {
    attribute :>> offerId = "useCaseStepAttempt";
    attribute :>> draftId = "useCaseStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item useCaseStepPlan : UC01StageWorkPlan {
    item :>> candidate = useCaseStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = useCaseStepEdit;
    item :>> validation = useCaseStepAttempt;
    item :>> reply = useCaseStepReply;
}
item useCaseStep : UC01WorkStep {
    item :>> plan = useCaseStepPlan;
    item :>> feedback = ();
}
item designAfterUseCasesDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "designAfterUseCasesDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1, useCaseR1);
}
item designAfterUseCasesEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part designAfterUseCasesAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 5;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item designAfterUseCasesAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 5;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "designAfterUseCasesAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1, useCaseR1);
    ref :>> completed = designAfterUseCasesAttemptEvent;
}
item designAfterUseCasesReply : UC01ApprovalReply {
    attribute :>> offerId = "designAfterUseCasesAttempt";
    attribute :>> draftId = "designAfterUseCasesDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item designAfterUseCasesPlan : UC01StageWorkPlan {
    item :>> candidate = designAfterUseCasesDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = designAfterUseCasesEdit;
    item :>> validation = designAfterUseCasesAttempt;
    item :>> reply = designAfterUseCasesReply;
}
item designAfterUseCases : UC01WorkStep {
    item :>> plan = designAfterUseCasesPlan;
    item :>> feedback = ();
}
item multiSliceAssemblyRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "multiSliceAssemblyRevision";
    attribute :>> fingerprint = "fp-multiSliceAssemblyRevision";
}
item multiSliceAssemblySlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item multiSliceAssemblySlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item multiSliceAssemblySlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item multiSliceAssemblySlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item multiSliceAssemblySlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item multiSliceAssemblySlice5 : UC01AssemblySlice {
    item :>> slice = useCaseSlice;
    item :>> sourceRevision = useCaseR1;
}
item multiSliceAssemblyAssembly : UC01Assembly {
    attribute :>> candidateId = "multiSliceAssembly";
    item :>> revision = multiSliceAssemblyRevision;
    item :>> manifest = (multiSliceAssemblySlice0, multiSliceAssemblySlice1, multiSliceAssemblySlice2, multiSliceAssemblySlice3, multiSliceAssemblySlice4, multiSliceAssemblySlice5);
}
part multiSliceAssemblyValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-multiSliceAssemblyRevision";
    attribute :>> sequence = 6;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item multiSliceAssemblyValidation : UC01ValidationAttempt {
    attribute :>> sequence = 6;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "multiSliceAssemblyValidation";
    item :>> checked = multiSliceAssemblyRevision;
    item :>> checkedInputs = ();
    ref :>> completed = multiSliceAssemblyValidationEvent;
}
item multiSliceAssemblyScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item multiSliceAssemblyObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = multiSliceAssemblyScenario;
    item :>> observedRevision = multiSliceAssemblyRevision;
}
item multiSliceAssemblyApproval : UC01ApprovalReply {
    attribute :>> offerId = "multiSliceAssemblyValidation";
    attribute :>> draftId = "multiSliceAssembly";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item multiSliceAssemblyReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = multiSliceAssemblyApproval;
}
item multiSliceAssemblyTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "multiSliceAssemblyValidation";
    attribute :>> sequence = 6;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = multiSliceAssemblyRevision;
}
item multiSliceAssembly : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = multiSliceAssemblyAssembly;
    item :>> validation = multiSliceAssemblyValidation;
    item :>> traceEvidence = multiSliceAssemblyTrace;
    item :>> observations = (multiSliceAssemblyObservation0);
    item :>> confirmation = multiSliceAssemblyReply;
}
item emptyContextNeeds : UC01NeedsInformation {
    attribute :>> problemContext = "";
    attribute :>> affectedStakeholders = ("Engineer");
    attribute :>> desiredOutcomes = ("first", "second");
    attribute :>> rationale = ("why", "why else");
}
item unpairedNeeds : UC01NeedsInformation {
    attribute :>> problemContext = "valid";
    attribute :>> affectedStakeholders = ("Engineer");
    attribute :>> desiredOutcomes = ("first", "second");
    attribute :>> rationale = ("why");
}
item neverApproved : UC01RevisionBinding {
    attribute :>> stageName = "Needs";
    attribute :>> revisionKey = "neverApproved";
    attribute :>> fingerprint = "fp-neverApproved";
}
item inputOmittedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "inputOmittedStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = ();
}
item inputOmittedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part inputOmittedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 7;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item inputOmittedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 7;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "inputOmittedStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = ();
    ref :>> completed = inputOmittedStepAttemptEvent;
}
item inputOmittedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "inputOmittedStepAttempt";
    attribute :>> draftId = "inputOmittedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item inputOmittedStepPlan : UC01StageWorkPlan {
    item :>> candidate = inputOmittedStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = inputOmittedStepEdit;
    item :>> validation = inputOmittedStepAttempt;
    item :>> reply = inputOmittedStepReply;
}
item inputOmittedStep : UC01WorkStep {
    item :>> plan = inputOmittedStepPlan;
    item :>> feedback = ();
}
item inputForgedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "inputForgedStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (neverApproved);
}
item inputForgedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part inputForgedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 8;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item inputForgedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 8;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "inputForgedStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (neverApproved);
    ref :>> completed = inputForgedStepAttemptEvent;
}
item inputForgedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "inputForgedStepAttempt";
    attribute :>> draftId = "inputForgedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item inputForgedStepPlan : UC01StageWorkPlan {
    item :>> candidate = inputForgedStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = inputForgedStepEdit;
    item :>> validation = inputForgedStepAttempt;
    item :>> reply = inputForgedStepReply;
}
item inputForgedStep : UC01WorkStep {
    item :>> plan = inputForgedStepPlan;
    item :>> feedback = ();
}
item inputIncompleteStepDraft : UC01Draft {
    attribute :>> inputsObserved = false;
    attribute :>> draftId = "inputIncompleteStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item inputIncompleteStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part inputIncompleteStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 9;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item inputIncompleteStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 9;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "inputIncompleteStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = inputIncompleteStepAttemptEvent;
}
item inputIncompleteStepReply : UC01ApprovalReply {
    attribute :>> offerId = "inputIncompleteStepAttempt";
    attribute :>> draftId = "inputIncompleteStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item inputIncompleteStepPlan : UC01StageWorkPlan {
    item :>> candidate = inputIncompleteStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = inputIncompleteStepEdit;
    item :>> validation = inputIncompleteStepAttempt;
    item :>> reply = inputIncompleteStepReply;
}
item inputIncompleteStep : UC01WorkStep {
    item :>> plan = inputIncompleteStepPlan;
    item :>> feedback = ();
}
item repeatedInputStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "repeatedInputStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1, neverApproved);
}
item repeatedInputStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part repeatedInputStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 10;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item repeatedInputStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 10;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "repeatedInputStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1, neverApproved);
    ref :>> completed = repeatedInputStepAttemptEvent;
}
item repeatedInputStepReply : UC01ApprovalReply {
    attribute :>> offerId = "repeatedInputStepAttempt";
    attribute :>> draftId = "repeatedInputStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item repeatedInputStepPlan : UC01StageWorkPlan {
    item :>> candidate = repeatedInputStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = repeatedInputStepEdit;
    item :>> validation = repeatedInputStepAttempt;
    item :>> reply = repeatedInputStepReply;
}
item repeatedInputStep : UC01WorkStep {
    item :>> plan = repeatedInputStepPlan;
    item :>> feedback = ();
}
item interview : UC01StageDiscussion {
    attribute :>> interviewRequested = true;
    item :>> material = problem;
}
item unresolvedQuestion : UC01StageDiscussion {
    attribute :>> unresolved = true;
}
item requestedMissing : UC01StageDiscussion {
    attribute :>> interviewRequested = true;
}
item interviewProvidedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "interviewProvidedStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item interviewProvidedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part interviewProvidedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 11;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item interviewProvidedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 11;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "interviewProvidedStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = interviewProvidedStepAttemptEvent;
}
item interviewProvidedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "interviewProvidedStepAttempt";
    attribute :>> draftId = "interviewProvidedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item interviewProvidedStepPlan : UC01StageWorkPlan {
    item :>> candidate = interviewProvidedStepDraft;
    item :>> prior = ();
    item :>> discussion = interview;
    item :>> edit = interviewProvidedStepEdit;
    item :>> validation = interviewProvidedStepAttempt;
    item :>> reply = interviewProvidedStepReply;
}
item interviewProvidedStep : UC01WorkStep {
    item :>> plan = interviewProvidedStepPlan;
    item :>> feedback = ();
}
item interviewProvidedAssemblyRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "interviewProvidedAssemblyRevision";
    attribute :>> fingerprint = "fp-interviewProvidedAssemblyRevision";
}
item interviewProvidedAssemblySlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item interviewProvidedAssemblySlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item interviewProvidedAssemblySlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item interviewProvidedAssemblySlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item interviewProvidedAssemblySlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item interviewProvidedAssemblyAssembly : UC01Assembly {
    attribute :>> candidateId = "interviewProvidedAssembly";
    item :>> revision = interviewProvidedAssemblyRevision;
    item :>> manifest = (interviewProvidedAssemblySlice0, interviewProvidedAssemblySlice1, interviewProvidedAssemblySlice2, interviewProvidedAssemblySlice3, interviewProvidedAssemblySlice4);
}
part interviewProvidedAssemblyValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-interviewProvidedAssemblyRevision";
    attribute :>> sequence = 12;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item interviewProvidedAssemblyValidation : UC01ValidationAttempt {
    attribute :>> sequence = 12;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "interviewProvidedAssemblyValidation";
    item :>> checked = interviewProvidedAssemblyRevision;
    item :>> checkedInputs = ();
    ref :>> completed = interviewProvidedAssemblyValidationEvent;
}
item interviewProvidedAssemblyScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item interviewProvidedAssemblyObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = interviewProvidedAssemblyScenario;
    item :>> observedRevision = interviewProvidedAssemblyRevision;
}
item interviewProvidedAssemblyApproval : UC01ApprovalReply {
    attribute :>> offerId = "interviewProvidedAssemblyValidation";
    attribute :>> draftId = "interviewProvidedAssembly";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item interviewProvidedAssemblyReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = interviewProvidedAssemblyApproval;
}
item interviewProvidedAssemblyTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "interviewProvidedAssemblyValidation";
    attribute :>> sequence = 12;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = interviewProvidedAssemblyRevision;
}
item interviewProvidedAssembly : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = interviewProvidedAssemblyAssembly;
    item :>> validation = interviewProvidedAssemblyValidation;
    item :>> traceEvidence = interviewProvidedAssemblyTrace;
    item :>> observations = (interviewProvidedAssemblyObservation0);
    item :>> confirmation = interviewProvidedAssemblyReply;
}
item openDecisionStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "openDecisionStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item openDecisionStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part openDecisionStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 13;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item openDecisionStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 13;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "openDecisionStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = openDecisionStepAttemptEvent;
}
item openDecisionStepReply : UC01ApprovalReply {
    attribute :>> offerId = "openDecisionStepAttempt";
    attribute :>> draftId = "openDecisionStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item openDecisionStepPlan : UC01StageWorkPlan {
    item :>> candidate = openDecisionStepDraft;
    item :>> prior = ();
    item :>> discussion = unresolvedQuestion;
    item :>> edit = openDecisionStepEdit;
    item :>> validation = openDecisionStepAttempt;
    item :>> reply = openDecisionStepReply;
}
item openDecisionStep : UC01WorkStep {
    item :>> plan = openDecisionStepPlan;
    item :>> feedback = ();
}
item interviewMissingStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "interviewMissingStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item interviewMissingStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part interviewMissingStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 14;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item interviewMissingStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 14;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "interviewMissingStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = interviewMissingStepAttemptEvent;
}
item interviewMissingStepReply : UC01ApprovalReply {
    attribute :>> offerId = "interviewMissingStepAttempt";
    attribute :>> draftId = "interviewMissingStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item interviewMissingStepPlan : UC01StageWorkPlan {
    item :>> candidate = interviewMissingStepDraft;
    item :>> prior = ();
    item :>> discussion = requestedMissing;
    item :>> edit = interviewMissingStepEdit;
    item :>> validation = interviewMissingStepAttempt;
    item :>> reply = interviewMissingStepReply;
}
item interviewMissingStep : UC01WorkStep {
    item :>> plan = interviewMissingStepPlan;
    item :>> feedback = ();
}
item unidentifiedRevision : UC01RevisionBinding {
    attribute :>> stageName = "Design";
    attribute :>> revisionKey = "";
    attribute :>> fingerprint = "";
}
item blankDraftStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item blankDraftStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part blankDraftStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 15;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item blankDraftStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 15;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "blankDraftStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = blankDraftStepAttemptEvent;
}
item blankDraftStepReply : UC01ApprovalReply {
    attribute :>> offerId = "blankDraftStepAttempt";
    attribute :>> draftId = "";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item blankDraftStepPlan : UC01StageWorkPlan {
    item :>> candidate = blankDraftStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = blankDraftStepEdit;
    item :>> validation = blankDraftStepAttempt;
    item :>> reply = blankDraftStepReply;
}
item blankDraftStep : UC01WorkStep {
    item :>> plan = blankDraftStepPlan;
    item :>> feedback = ();
}
item blankRevisionStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "blankRevisionStepDraft";
    item :>> revision = unidentifiedRevision;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item blankRevisionStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part blankRevisionStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-unidentifiedRevision";
    attribute :>> sequence = 16;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item blankRevisionStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 16;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "blankRevisionStepAttempt";
    item :>> checked = unidentifiedRevision;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = blankRevisionStepAttemptEvent;
}
item blankRevisionStepReply : UC01ApprovalReply {
    attribute :>> offerId = "blankRevisionStepAttempt";
    attribute :>> draftId = "blankRevisionStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item blankRevisionStepPlan : UC01StageWorkPlan {
    item :>> candidate = blankRevisionStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = blankRevisionStepEdit;
    item :>> validation = blankRevisionStepAttempt;
    item :>> reply = blankRevisionStepReply;
}
item blankRevisionStep : UC01WorkStep {
    item :>> plan = blankRevisionStepPlan;
    item :>> feedback = ();
}
item blankOfferStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "blankOfferStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item blankOfferStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part blankOfferStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 17;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item blankOfferStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 17;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = blankOfferStepAttemptEvent;
}
item blankOfferStepReply : UC01ApprovalReply {
    attribute :>> offerId = "";
    attribute :>> draftId = "blankOfferStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item blankOfferStepPlan : UC01StageWorkPlan {
    item :>> candidate = blankOfferStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = blankOfferStepEdit;
    item :>> validation = blankOfferStepAttempt;
    item :>> reply = blankOfferStepReply;
}
item blankOfferStep : UC01WorkStep {
    item :>> plan = blankOfferStepPlan;
    item :>> feedback = ();
}
item staleReplyStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "staleReplyStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item staleReplyStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part staleReplyStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 18;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item staleReplyStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 18;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "staleReplyStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = staleReplyStepAttemptEvent;
}
item staleReplyStepReply : UC01ApprovalReply {
    attribute :>> offerId = "oldAttempt";
    attribute :>> draftId = "staleReplyStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item staleReplyStepPlan : UC01StageWorkPlan {
    item :>> candidate = staleReplyStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = staleReplyStepEdit;
    item :>> validation = staleReplyStepAttempt;
    item :>> reply = staleReplyStepReply;
}
item staleReplyStep : UC01WorkStep {
    item :>> plan = staleReplyStepPlan;
    item :>> feedback = ();
}
item attemptReusedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "attemptReusedStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item attemptReusedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part attemptReusedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 19;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item attemptReusedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 19;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "needsStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = attemptReusedStepAttemptEvent;
}
item attemptReusedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "needsStepAttempt";
    attribute :>> draftId = "attemptReusedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item attemptReusedStepPlan : UC01StageWorkPlan {
    item :>> candidate = attemptReusedStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = attemptReusedStepEdit;
    item :>> validation = attemptReusedStepAttempt;
    item :>> reply = attemptReusedStepReply;
}
item attemptReusedStep : UC01WorkStep {
    item :>> plan = attemptReusedStepPlan;
    item :>> feedback = ();
}
item replyMissingStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "replyMissingStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item replyMissingStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part replyMissingStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 20;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item replyMissingStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 20;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "replyMissingStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = replyMissingStepAttemptEvent;
}
item replyMissingStepPlan : UC01StageWorkPlan {
    item :>> candidate = replyMissingStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = replyMissingStepEdit;
    item :>> validation = replyMissingStepAttempt;
    item :>> reply = ();
}
item replyMissingStep : UC01WorkStep {
    item :>> plan = replyMissingStepPlan;
    item :>> feedback = ();
}
item agentReplyStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "agentReplyStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item agentReplyStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part agentReplyStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 21;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item agentReplyStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 21;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "agentReplyStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = agentReplyStepAttemptEvent;
}
item agentReplyStepReply : UC01ApprovalReply {
    attribute :>> offerId = "agentReplyStepAttempt";
    attribute :>> draftId = "agentReplyStepDraft";
    attribute :>> responder = UC01Actor::agent;
    attribute :>> choice = UC01Decision::approve;
}
item agentReplyStepPlan : UC01StageWorkPlan {
    item :>> candidate = agentReplyStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = agentReplyStepEdit;
    item :>> validation = agentReplyStepAttempt;
    item :>> reply = agentReplyStepReply;
}
item agentReplyStep : UC01WorkStep {
    item :>> plan = agentReplyStepPlan;
    item :>> feedback = ();
}
item staleWithholdingFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "staleWithholdingAttempt";
    attribute :>> kind = UC01FeedbackKind::clearCorrection;
}
item staleWithholdingDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "staleWithholdingDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item staleWithholdingEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part staleWithholdingAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 22;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item staleWithholdingAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 22;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "staleWithholdingAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = staleWithholdingAttemptEvent;
}
item staleWithholdingReply : UC01ApprovalReply {
    attribute :>> offerId = "old-offer";
    attribute :>> draftId = "staleWithholdingDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item staleWithholdingPlan : UC01StageWorkPlan {
    item :>> candidate = staleWithholdingDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = staleWithholdingEdit;
    item :>> validation = staleWithholdingAttempt;
    item :>> reply = staleWithholdingReply;
}
item staleWithholding : UC01WorkStep {
    item :>> plan = staleWithholdingPlan;
    item :>> feedback = staleWithholdingFeedback;
}
item noDecisionFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "noDecisionAttempt";
    attribute :>> kind = UC01FeedbackKind::clearCorrection;
}
item noDecisionDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "noDecisionDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item noDecisionEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part noDecisionAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 23;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item noDecisionAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 23;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "noDecisionAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = noDecisionAttemptEvent;
}
item noDecisionReply : UC01ApprovalReply {
    attribute :>> offerId = "noDecisionAttempt";
    attribute :>> draftId = "noDecisionDraft";
    attribute :>> responder = UC01Actor::engineer;
}
item noDecisionPlan : UC01StageWorkPlan {
    item :>> candidate = noDecisionDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = noDecisionEdit;
    item :>> validation = noDecisionAttempt;
    item :>> reply = noDecisionReply;
}
item noDecision : UC01WorkStep {
    item :>> plan = noDecisionPlan;
    item :>> feedback = noDecisionFeedback;
}
item noPayloadDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "noPayloadDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item noPayloadEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = ();
    item :>> rules = knownRules;
}
part noPayloadAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 24;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item noPayloadAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 24;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "noPayloadAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = noPayloadAttemptEvent;
}
item noPayloadReply : UC01ApprovalReply {
    attribute :>> offerId = "noPayloadAttempt";
    attribute :>> draftId = "noPayloadDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item noPayloadPlan : UC01StageWorkPlan {
    item :>> candidate = noPayloadDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = noPayloadEdit;
    item :>> validation = noPayloadAttempt;
    item :>> reply = noPayloadReply;
}
item noPayload : UC01WorkStep {
    item :>> plan = noPayloadPlan;
    item :>> feedback = ();
}
item draftIdentityMissingStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item draftIdentityMissingStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part draftIdentityMissingStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 25;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item draftIdentityMissingStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 25;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "draftIdentityMissingStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = draftIdentityMissingStepAttemptEvent;
}
item draftIdentityMissingStepReply : UC01ApprovalReply {
    attribute :>> offerId = "draftIdentityMissingStepAttempt";
    attribute :>> draftId = "draftIdentityMissingStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item draftIdentityMissingStepPlan : UC01StageWorkPlan {
    item :>> candidate = draftIdentityMissingStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = draftIdentityMissingStepEdit;
    item :>> validation = draftIdentityMissingStepAttempt;
    item :>> reply = draftIdentityMissingStepReply;
}
item draftIdentityMissingStep : UC01WorkStep {
    item :>> plan = draftIdentityMissingStepPlan;
    item :>> feedback = ();
}
item attemptIdentityMissingStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "attemptIdentityMissingStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item attemptIdentityMissingStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part attemptIdentityMissingStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 26;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item attemptIdentityMissingStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 26;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = attemptIdentityMissingStepAttemptEvent;
}
item attemptIdentityMissingStepReply : UC01ApprovalReply {
    attribute :>> offerId = "attemptIdentityMissingStepAttempt";
    attribute :>> draftId = "attemptIdentityMissingStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item attemptIdentityMissingStepPlan : UC01StageWorkPlan {
    item :>> candidate = attemptIdentityMissingStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = attemptIdentityMissingStepEdit;
    item :>> validation = attemptIdentityMissingStepAttempt;
    item :>> reply = attemptIdentityMissingStepReply;
}
item attemptIdentityMissingStep : UC01WorkStep {
    item :>> plan = attemptIdentityMissingStepPlan;
    item :>> feedback = ();
}
item touchesApprovedDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "touchesApprovedDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item touchesApprovedEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part touchesApprovedAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 27;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item touchesApprovedAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 27;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "touchesApprovedAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = touchesApprovedAttemptEvent;
}
item touchesApprovedReply : UC01ApprovalReply {
    attribute :>> offerId = "touchesApprovedAttempt";
    attribute :>> draftId = "touchesApprovedDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item touchesApprovedPlan : UC01StageWorkPlan {
    item :>> candidate = touchesApprovedDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = touchesApprovedEdit;
    item :>> validation = touchesApprovedAttempt;
    item :>> reply = touchesApprovedReply;
}
item touchesApproved : UC01WorkStep {
    item :>> plan = touchesApprovedPlan;
    item :>> feedback = ();
}
item claimsApprovedDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "claimsApprovedDraft";
    item :>> revision = designR1;
    item :>> slices = (needsPart, reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item claimsApprovedEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part claimsApprovedAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 28;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item claimsApprovedAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 28;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "claimsApprovedAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = claimsApprovedAttemptEvent;
}
item claimsApprovedReply : UC01ApprovalReply {
    attribute :>> offerId = "claimsApprovedAttempt";
    attribute :>> draftId = "claimsApprovedDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item claimsApprovedPlan : UC01StageWorkPlan {
    item :>> candidate = claimsApprovedDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = claimsApprovedEdit;
    item :>> validation = claimsApprovedAttempt;
    item :>> reply = claimsApprovedReply;
}
item claimsApproved : UC01WorkStep {
    item :>> plan = claimsApprovedPlan;
    item :>> feedback = ();
}
part cycleFinding : ValidationFinding {
    attribute :>> rule = "componentDependencyCycle";
    attribute :>> affectedElements = ("ComponentA", "ComponentB");
}
item cycleStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "cycleStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item cycleStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part cycleStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 29;
    attribute :>> checksPassed = false;
    item :>> findings = (cycleFinding);
}
item cycleStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 29;
    attribute :>> disposition = UC01ValidationState::failed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "cycleStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = cycleStepAttemptEvent;
}
item cycleStepReply : UC01ApprovalReply {
    attribute :>> offerId = "cycleStepAttempt";
    attribute :>> draftId = "cycleStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item cycleStepPlan : UC01StageWorkPlan {
    item :>> candidate = cycleStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = cycleStepEdit;
    item :>> validation = cycleStepAttempt;
    item :>> reply = cycleStepReply;
}
item cycleStep : UC01WorkStep {
    item :>> plan = cycleStepPlan;
    item :>> feedback = ();
}
part apiFinding : ValidationFinding {
    attribute :>> rule = "componentMissingRequiredApi";
    attribute :>> affectedElements = ("ComponentA", "ComponentB");
}
item apiStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "apiStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item apiStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part apiStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 30;
    attribute :>> checksPassed = false;
    item :>> findings = (apiFinding);
}
item apiStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 30;
    attribute :>> disposition = UC01ValidationState::failed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "apiStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = apiStepAttemptEvent;
}
item apiStepReply : UC01ApprovalReply {
    attribute :>> offerId = "apiStepAttempt";
    attribute :>> draftId = "apiStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item apiStepPlan : UC01StageWorkPlan {
    item :>> candidate = apiStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = apiStepEdit;
    item :>> validation = apiStepAttempt;
    item :>> reply = apiStepReply;
}
item apiStep : UC01WorkStep {
    item :>> plan = apiStepPlan;
    item :>> feedback = ();
}
item emptyFailureStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "emptyFailureStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item emptyFailureStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part emptyFailureStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 31;
    attribute :>> checksPassed = false;
    item :>> findings = ();
}
item emptyFailureStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 31;
    attribute :>> disposition = UC01ValidationState::failed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "emptyFailureStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = emptyFailureStepAttemptEvent;
}
item emptyFailureStepReply : UC01ApprovalReply {
    attribute :>> offerId = "emptyFailureStepAttempt";
    attribute :>> draftId = "emptyFailureStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item emptyFailureStepPlan : UC01StageWorkPlan {
    item :>> candidate = emptyFailureStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = emptyFailureStepEdit;
    item :>> validation = emptyFailureStepAttempt;
    item :>> reply = emptyFailureStepReply;
}
item emptyFailureStep : UC01WorkStep {
    item :>> plan = emptyFailureStepPlan;
    item :>> feedback = ();
}
item timeoutStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "timeoutStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item timeoutStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
item timeoutStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 32;
    attribute :>> disposition = UC01ValidationState::timedOut;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "timeoutStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = ();
}
item timeoutStepReply : UC01ApprovalReply {
    attribute :>> offerId = "timeoutStepAttempt";
    attribute :>> draftId = "timeoutStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item timeoutStepPlan : UC01StageWorkPlan {
    item :>> candidate = timeoutStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = timeoutStepEdit;
    item :>> validation = timeoutStepAttempt;
    item :>> reply = timeoutStepReply;
}
item timeoutStep : UC01WorkStep {
    item :>> plan = timeoutStepPlan;
    item :>> feedback = ();
}
item unavailableCheckStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "unavailableCheckStepDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item unavailableCheckStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
item unavailableCheckStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 33;
    attribute :>> disposition = UC01ValidationState::unavailable;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "unavailableCheckStepAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = ();
}
item unavailableCheckStepReply : UC01ApprovalReply {
    attribute :>> offerId = "unavailableCheckStepAttempt";
    attribute :>> draftId = "unavailableCheckStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item unavailableCheckStepPlan : UC01StageWorkPlan {
    item :>> candidate = unavailableCheckStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = unavailableCheckStepEdit;
    item :>> validation = unavailableCheckStepAttempt;
    item :>> reply = unavailableCheckStepReply;
}
item unavailableCheckStep : UC01WorkStep {
    item :>> plan = unavailableCheckStepPlan;
    item :>> feedback = ();
}
item correctedR2 : UC01RevisionBinding {
    attribute :>> stageName = "Design";
    attribute :>> revisionKey = "correctedR2";
    attribute :>> fingerprint = "fp-correctedR2";
}
item correctedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "correctedStepDraft";
    item :>> revision = correctedR2;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item correctedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part correctedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-correctedR2";
    attribute :>> sequence = 34;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item correctedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 34;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "correctedStepAttempt";
    item :>> checked = correctedR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = correctedStepAttemptEvent;
}
item correctedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "correctedStepAttempt";
    attribute :>> draftId = "correctedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item correctedStepPlan : UC01StageWorkPlan {
    item :>> candidate = correctedStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = correctedStepEdit;
    item :>> validation = correctedStepAttempt;
    item :>> reply = correctedStepReply;
}
item correctedStep : UC01WorkStep {
    item :>> plan = correctedStepPlan;
    item :>> feedback = ();
}
item onlyRulesDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "onlyRulesDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item onlyRulesEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part onlyRulesAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 35;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item onlyRulesAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 35;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules);
    attribute :>> attemptId = "onlyRulesAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = onlyRulesAttemptEvent;
}
item onlyRulesReply : UC01ApprovalReply {
    attribute :>> offerId = "onlyRulesAttempt";
    attribute :>> draftId = "onlyRulesDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item onlyRulesPlan : UC01StageWorkPlan {
    item :>> candidate = onlyRulesDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = onlyRulesEdit;
    item :>> validation = onlyRulesAttempt;
    item :>> reply = onlyRulesReply;
}
item onlyRules : UC01WorkStep {
    item :>> plan = onlyRulesPlan;
    item :>> feedback = ();
}
item allowOnlyRules : UC01EditRules {
    attribute :>> hasAllowRule = true;
    attribute :>> prohibitions = ();
    attribute :>> exceptions = ();
}
item allowOnlyStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "allowOnlyStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item allowOnlyStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = allowOnlyRules;
}
part allowOnlyStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 36;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item allowOnlyStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 36;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "allowOnlyStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = allowOnlyStepAttemptEvent;
}
item allowOnlyStepReply : UC01ApprovalReply {
    attribute :>> offerId = "allowOnlyStepAttempt";
    attribute :>> draftId = "allowOnlyStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item allowOnlyStepPlan : UC01StageWorkPlan {
    item :>> candidate = allowOnlyStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = allowOnlyStepEdit;
    item :>> validation = allowOnlyStepAttempt;
    item :>> reply = allowOnlyStepReply;
}
item allowOnlyStep : UC01WorkStep {
    item :>> plan = allowOnlyStepPlan;
    item :>> feedback = ();
}
item noAllowRules : UC01EditRules {
    attribute :>> hasAllowRule = false;
    attribute :>> prohibitions = ();
    attribute :>> exceptions = ();
}
item noAllowStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "noAllowStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item noAllowStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = noAllowRules;
}
part noAllowStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 37;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item noAllowStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 37;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "noAllowStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = noAllowStepAttemptEvent;
}
item noAllowStepReply : UC01ApprovalReply {
    attribute :>> offerId = "noAllowStepAttempt";
    attribute :>> draftId = "noAllowStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item noAllowStepPlan : UC01StageWorkPlan {
    item :>> candidate = noAllowStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = noAllowStepEdit;
    item :>> validation = noAllowStepAttempt;
    item :>> reply = noAllowStepReply;
}
item noAllowStep : UC01WorkStep {
    item :>> plan = noAllowStepPlan;
    item :>> feedback = ();
}
item wrongExceptionRules : UC01EditRules {
    attribute :>> hasAllowRule = true;
    attribute :>> prohibitions = ("p");
    attribute :>> exceptions = ("other");
}
item wrongExceptionStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "wrongExceptionStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item wrongExceptionStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = wrongExceptionRules;
}
part wrongExceptionStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 38;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item wrongExceptionStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 38;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "wrongExceptionStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = wrongExceptionStepAttemptEvent;
}
item wrongExceptionStepReply : UC01ApprovalReply {
    attribute :>> offerId = "wrongExceptionStepAttempt";
    attribute :>> draftId = "wrongExceptionStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item wrongExceptionStepPlan : UC01StageWorkPlan {
    item :>> candidate = wrongExceptionStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = wrongExceptionStepEdit;
    item :>> validation = wrongExceptionStepAttempt;
    item :>> reply = wrongExceptionStepReply;
}
item wrongExceptionStep : UC01WorkStep {
    item :>> plan = wrongExceptionStepPlan;
    item :>> feedback = ();
}
item partialRules : UC01EditRules {
    attribute :>> hasAllowRule = true;
    attribute :>> prohibitions = ("p", "q");
    attribute :>> exceptions = ("p");
}
item partialStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "partialStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item partialStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = partialRules;
}
part partialStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 39;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item partialStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 39;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "partialStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = partialStepAttemptEvent;
}
item partialStepReply : UC01ApprovalReply {
    attribute :>> offerId = "partialStepAttempt";
    attribute :>> draftId = "partialStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item partialStepPlan : UC01StageWorkPlan {
    item :>> candidate = partialStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = partialStepEdit;
    item :>> validation = partialStepAttempt;
    item :>> reply = partialStepReply;
}
item partialStep : UC01WorkStep {
    item :>> plan = partialStepPlan;
    item :>> feedback = ();
}
item allExceptionsRules : UC01EditRules {
    attribute :>> hasAllowRule = true;
    attribute :>> prohibitions = ("p", "q");
    attribute :>> exceptions = ("p", "q");
}
item allExceptionsStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "allExceptionsStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item allExceptionsStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = allExceptionsRules;
}
part allExceptionsStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 40;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item allExceptionsStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 40;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "allExceptionsStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = allExceptionsStepAttemptEvent;
}
item allExceptionsStepReply : UC01ApprovalReply {
    attribute :>> offerId = "allExceptionsStepAttempt";
    attribute :>> draftId = "allExceptionsStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item allExceptionsStepPlan : UC01StageWorkPlan {
    item :>> candidate = allExceptionsStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = allExceptionsStepEdit;
    item :>> validation = allExceptionsStepAttempt;
    item :>> reply = allExceptionsStepReply;
}
item allExceptionsStep : UC01WorkStep {
    item :>> plan = allExceptionsStepPlan;
    item :>> feedback = ();
}
item noAllowWithExceptionRules : UC01EditRules {
    attribute :>> hasAllowRule = false;
    attribute :>> prohibitions = ("p");
    attribute :>> exceptions = ("p");
}
item noAllowWithExceptionStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "noAllowWithExceptionStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item noAllowWithExceptionStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = noAllowWithExceptionRules;
}
part noAllowWithExceptionStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 41;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item noAllowWithExceptionStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 41;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "noAllowWithExceptionStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = noAllowWithExceptionStepAttemptEvent;
}
item noAllowWithExceptionStepReply : UC01ApprovalReply {
    attribute :>> offerId = "noAllowWithExceptionStepAttempt";
    attribute :>> draftId = "noAllowWithExceptionStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item noAllowWithExceptionStepPlan : UC01StageWorkPlan {
    item :>> candidate = noAllowWithExceptionStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = noAllowWithExceptionStepEdit;
    item :>> validation = noAllowWithExceptionStepAttempt;
    item :>> reply = noAllowWithExceptionStepReply;
}
item noAllowWithExceptionStep : UC01WorkStep {
    item :>> plan = noAllowWithExceptionStepPlan;
    item :>> feedback = ();
}
item failedWriteRules : UC01EditRules {
    attribute :>> hasAllowRule = true;
    attribute :>> prohibitions = ();
    attribute :>> exceptions = ();
}
item failedWriteStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "failedWriteStepDraft";
    item :>> revision = needsR1;
    item :>> slices = (needsPart);
    item :>> inputs = ();
}
item failedWriteStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("needsPart");
    attribute :>> writeSucceeded = false;
    item :>> changes = fileChange;
    item :>> rules = failedWriteRules;
}
part failedWriteStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsR1";
    attribute :>> sequence = 42;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item failedWriteStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 42;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "failedWriteStepAttempt";
    item :>> checked = needsR1;
    item :>> checkedInputs = ();
    ref :>> completed = failedWriteStepAttemptEvent;
}
item failedWriteStepReply : UC01ApprovalReply {
    attribute :>> offerId = "failedWriteStepAttempt";
    attribute :>> draftId = "failedWriteStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item failedWriteStepPlan : UC01StageWorkPlan {
    item :>> candidate = failedWriteStepDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = failedWriteStepEdit;
    item :>> validation = failedWriteStepAttempt;
    item :>> reply = failedWriteStepReply;
}
item failedWriteStep : UC01WorkStep {
    item :>> plan = failedWriteStepPlan;
    item :>> feedback = ();
}
item correctFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "correctWithheldAttempt";
    attribute :>> kind = UC01FeedbackKind::clearCorrection;
}
item correctWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "correctWithheldDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item correctWithheldEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part correctWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 43;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item correctWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 43;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "correctWithheldAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = correctWithheldAttemptEvent;
}
item correctWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "correctWithheldAttempt";
    attribute :>> draftId = "correctWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item correctWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = correctWithheldDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = correctWithheldEdit;
    item :>> validation = correctWithheldAttempt;
    item :>> reply = correctWithheldReply;
}
item correctWithheld : UC01WorkStep {
    item :>> plan = correctWithheldPlan;
    item :>> feedback = correctFeedback;
}
item resubmitDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "resubmitDraft";
    item :>> revision = correctedR2;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item resubmitEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part resubmitAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-correctedR2";
    attribute :>> sequence = 44;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item resubmitAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 44;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "resubmitAttempt";
    item :>> checked = correctedR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = resubmitAttemptEvent;
}
item resubmitReply : UC01ApprovalReply {
    attribute :>> offerId = "resubmitAttempt";
    attribute :>> draftId = "resubmitDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item resubmitPlan : UC01StageWorkPlan {
    item :>> candidate = resubmitDraft;
    item :>> prior = designR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = resubmitEdit;
    item :>> validation = resubmitAttempt;
    item :>> reply = resubmitReply;
}
item resubmit : UC01WorkStep {
    item :>> plan = resubmitPlan;
    item :>> feedback = ();
}
item oldCorrectionStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "oldCorrectionStepDraft";
    item :>> revision = correctedR2;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item oldCorrectionStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part oldCorrectionStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-correctedR2";
    attribute :>> sequence = 45;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item oldCorrectionStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 45;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "oldCorrectionStepAttempt";
    item :>> checked = correctedR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = oldCorrectionStepAttemptEvent;
}
item oldCorrectionStepReply : UC01ApprovalReply {
    attribute :>> offerId = "oldCorrectionStepAttempt";
    attribute :>> draftId = "oldCorrectionStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item oldCorrectionStepPlan : UC01StageWorkPlan {
    item :>> candidate = oldCorrectionStepDraft;
    item :>> prior = neverApproved;
    item :>> discussion = emptyDiscussion;
    item :>> edit = oldCorrectionStepEdit;
    item :>> validation = oldCorrectionStepAttempt;
    item :>> reply = oldCorrectionStepReply;
}
item oldCorrectionStep : UC01WorkStep {
    item :>> plan = oldCorrectionStepPlan;
    item :>> feedback = ();
}
item unresolvedFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "unresolvedWithheldAttempt";
    attribute :>> kind = UC01FeedbackKind::unresolvedDecision;
}
item unresolvedWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "unresolvedWithheldDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item unresolvedWithheldEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part unresolvedWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 46;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item unresolvedWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 46;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "unresolvedWithheldAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = unresolvedWithheldAttemptEvent;
}
item unresolvedWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "unresolvedWithheldAttempt";
    attribute :>> draftId = "unresolvedWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item unresolvedWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = unresolvedWithheldDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = unresolvedWithheldEdit;
    item :>> validation = unresolvedWithheldAttempt;
    item :>> reply = unresolvedWithheldReply;
}
item unresolvedWithheld : UC01WorkStep {
    item :>> plan = unresolvedWithheldPlan;
    item :>> feedback = unresolvedFeedback;
}
item staleFeedbackFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "old-offer";
    attribute :>> kind = UC01FeedbackKind::clearCorrection;
}
item staleFeedbackWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "staleFeedbackWithheldDraft";
    item :>> revision = designR1;
    item :>> slices = (reqPart, archPart, behaviourPart, vcPart);
    item :>> inputs = (needsR1);
}
item staleFeedbackWithheldEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart", "archPart", "behaviourPart", "vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part staleFeedbackWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-designR1";
    attribute :>> sequence = 47;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item staleFeedbackWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 47;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "staleFeedbackWithheldAttempt";
    item :>> checked = designR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = staleFeedbackWithheldAttemptEvent;
}
item staleFeedbackWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "staleFeedbackWithheldAttempt";
    attribute :>> draftId = "staleFeedbackWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item staleFeedbackWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = staleFeedbackWithheldDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = staleFeedbackWithheldEdit;
    item :>> validation = staleFeedbackWithheldAttempt;
    item :>> reply = staleFeedbackWithheldReply;
}
item staleFeedbackWithheld : UC01WorkStep {
    item :>> plan = staleFeedbackWithheldPlan;
    item :>> feedback = staleFeedbackFeedback;
}
item reqR1 : UC01RevisionBinding {
    attribute :>> stageName = "Requirements";
    attribute :>> revisionKey = "reqR1";
    attribute :>> fingerprint = "fp-reqR1";
}
item behaviourR1 : UC01RevisionBinding {
    attribute :>> stageName = "Behaviour";
    attribute :>> revisionKey = "behaviourR1";
    attribute :>> fingerprint = "fp-behaviourR1";
}
item vcR1 : UC01RevisionBinding {
    attribute :>> stageName = "Verification";
    attribute :>> revisionKey = "vcR1";
    attribute :>> fingerprint = "fp-vcR1";
}
item interfacesR1 : UC01RevisionBinding {
    attribute :>> stageName = "Interfaces";
    attribute :>> revisionKey = "interfacesR1";
    attribute :>> fingerprint = "fp-interfacesR1";
}
item reqR2 : UC01RevisionBinding {
    attribute :>> stageName = "Requirements";
    attribute :>> revisionKey = "reqR2";
    attribute :>> fingerprint = "fp-reqR2";
}
item requirementsDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "requirementsDraft";
    item :>> revision = reqR1;
    item :>> slices = (reqPart);
    item :>> inputs = (needsR1);
}
item requirementsEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part requirementsAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-reqR1";
    attribute :>> sequence = 48;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item requirementsAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 48;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "requirementsAttempt";
    item :>> checked = reqR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = requirementsAttemptEvent;
}
item requirementsReply : UC01ApprovalReply {
    attribute :>> offerId = "requirementsAttempt";
    attribute :>> draftId = "requirementsDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item requirementsPlan : UC01StageWorkPlan {
    item :>> candidate = requirementsDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = requirementsEdit;
    item :>> validation = requirementsAttempt;
    item :>> reply = requirementsReply;
}
item requirements : UC01WorkStep {
    item :>> plan = requirementsPlan;
    item :>> feedback = ();
}
item behaviourDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "behaviourDraft";
    item :>> revision = behaviourR1;
    item :>> slices = (behaviourPart);
    item :>> inputs = (reqR1);
}
item behaviourEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("behaviourPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part behaviourAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-behaviourR1";
    attribute :>> sequence = 49;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item behaviourAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 49;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "behaviourAttempt";
    item :>> checked = behaviourR1;
    item :>> checkedInputs = (reqR1);
    ref :>> completed = behaviourAttemptEvent;
}
item behaviourReply : UC01ApprovalReply {
    attribute :>> offerId = "behaviourAttempt";
    attribute :>> draftId = "behaviourDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item behaviourPlan : UC01StageWorkPlan {
    item :>> candidate = behaviourDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = behaviourEdit;
    item :>> validation = behaviourAttempt;
    item :>> reply = behaviourReply;
}
item behaviour : UC01WorkStep {
    item :>> plan = behaviourPlan;
    item :>> feedback = ();
}
item independentDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "independentDraft";
    item :>> revision = vcR1;
    item :>> slices = (vcPart);
    item :>> inputs = (needsR1);
}
item independentEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("vcPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part independentAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-vcR1";
    attribute :>> sequence = 50;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item independentAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 50;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "independentAttempt";
    item :>> checked = vcR1;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = independentAttemptEvent;
}
item independentReply : UC01ApprovalReply {
    attribute :>> offerId = "independentAttempt";
    attribute :>> draftId = "independentDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item independentPlan : UC01StageWorkPlan {
    item :>> candidate = independentDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = independentEdit;
    item :>> validation = independentAttempt;
    item :>> reply = independentReply;
}
item independent : UC01WorkStep {
    item :>> plan = independentPlan;
    item :>> feedback = ();
}
item reopenDecision : UC01ReopenReply {
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> withheldOfferId = "reopenWithheldAttempt";
    attribute :>> earlierOfferId = "requirementsAttempt";
    attribute :>> reopen = true;
}
item reopenFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "reopenWithheldAttempt";
    attribute :>> kind = UC01FeedbackKind::affectsEarlierApproval;
    attribute :>> earlierOfferId = "requirementsAttempt";
    item :>> reopening = reopenDecision;
}
item reopenWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "reopenWithheldDraft";
    item :>> revision = interfacesR1;
    item :>> slices = (archPart);
    item :>> inputs = (behaviourR1);
}
item reopenWithheldEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("archPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part reopenWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-interfacesR1";
    attribute :>> sequence = 51;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item reopenWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 51;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "reopenWithheldAttempt";
    item :>> checked = interfacesR1;
    item :>> checkedInputs = (behaviourR1);
    ref :>> completed = reopenWithheldAttemptEvent;
}
item reopenWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "reopenWithheldAttempt";
    attribute :>> draftId = "reopenWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item reopenWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = reopenWithheldDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = reopenWithheldEdit;
    item :>> validation = reopenWithheldAttempt;
    item :>> reply = reopenWithheldReply;
}
item reopenWithheld : UC01WorkStep {
    item :>> plan = reopenWithheldPlan;
    item :>> feedback = reopenFeedback;
}
item reopenedRevisionDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "reopenedRevisionDraft";
    item :>> revision = reqR2;
    item :>> slices = (reqPart);
    item :>> inputs = (needsR1);
}
item reopenedRevisionEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part reopenedRevisionAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-reqR2";
    attribute :>> sequence = 52;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item reopenedRevisionAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 52;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "reopenedRevisionAttempt";
    item :>> checked = reqR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = reopenedRevisionAttemptEvent;
}
item reopenedRevisionReply : UC01ApprovalReply {
    attribute :>> offerId = "reopenedRevisionAttempt";
    attribute :>> draftId = "reopenedRevisionDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item reopenedRevisionPlan : UC01StageWorkPlan {
    item :>> candidate = reopenedRevisionDraft;
    item :>> prior = reqR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = reopenedRevisionEdit;
    item :>> validation = reopenedRevisionAttempt;
    item :>> reply = reopenedRevisionReply;
}
item reopenedRevision : UC01WorkStep {
    item :>> plan = reopenedRevisionPlan;
    item :>> feedback = ();
}
item revalidateWithoutWriteDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "revalidateWithoutWriteDraft";
    item :>> revision = behaviourR1;
    item :>> slices = (behaviourPart);
    item :>> inputs = (reqR2);
}
part revalidateWithoutWriteAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-behaviourR1";
    attribute :>> sequence = 53;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item revalidateWithoutWriteAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 53;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "revalidateWithoutWriteAttempt";
    item :>> checked = behaviourR1;
    item :>> checkedInputs = (reqR2);
    ref :>> completed = revalidateWithoutWriteAttemptEvent;
}
item revalidateWithoutWriteReply : UC01ApprovalReply {
    attribute :>> offerId = "revalidateWithoutWriteAttempt";
    attribute :>> draftId = "revalidateWithoutWriteDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item revalidateWithoutWritePlan : UC01StageWorkPlan {
    item :>> candidate = revalidateWithoutWriteDraft;
    item :>> prior = behaviourR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = ();
    item :>> validation = revalidateWithoutWriteAttempt;
    item :>> reply = revalidateWithoutWriteReply;
}
item revalidateWithoutWrite : UC01WorkStep {
    item :>> plan = revalidateWithoutWritePlan;
    item :>> feedback = ();
}
item resumeWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "resumeWithheldDraft";
    item :>> revision = interfacesR1;
    item :>> slices = (archPart);
    item :>> inputs = (behaviourR1);
}
part resumeWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-interfacesR1";
    attribute :>> sequence = 54;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item resumeWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 54;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "resumeWithheldAttempt";
    item :>> checked = interfacesR1;
    item :>> checkedInputs = (behaviourR1);
    ref :>> completed = resumeWithheldAttemptEvent;
}
item resumeWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "resumeWithheldAttempt";
    attribute :>> draftId = "resumeWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item resumeWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = resumeWithheldDraft;
    item :>> prior = interfacesR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = ();
    item :>> validation = resumeWithheldAttempt;
    item :>> reply = resumeWithheldReply;
}
item resumeWithheld : UC01WorkStep {
    item :>> plan = resumeWithheldPlan;
    item :>> feedback = ();
}
item reassembledRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "reassembledRevision";
    attribute :>> fingerprint = "fp-reassembledRevision";
}
item reassembledSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item reassembledSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = reqR2;
}
item reassembledSlice2 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = behaviourR1;
}
item reassembledSlice3 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = vcR1;
}
item reassembledSlice4 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = interfacesR1;
}
item reassembledAssembly : UC01Assembly {
    attribute :>> candidateId = "reassembled";
    item :>> revision = reassembledRevision;
    item :>> manifest = (reassembledSlice0, reassembledSlice1, reassembledSlice2, reassembledSlice3, reassembledSlice4);
}
part reassembledValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-reassembledRevision";
    attribute :>> sequence = 55;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item reassembledValidation : UC01ValidationAttempt {
    attribute :>> sequence = 55;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "reassembledValidation";
    item :>> checked = reassembledRevision;
    item :>> checkedInputs = ();
    ref :>> completed = reassembledValidationEvent;
}
item reassembledScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item reassembledObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = reassembledScenario;
    item :>> observedRevision = reassembledRevision;
}
item reassembledObservation1 : UC01AgreedScenario {
    attribute :>> scenarioId = "s1";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = reassembledScenario;
    item :>> observedRevision = reassembledRevision;
}
item reassembledApproval : UC01ApprovalReply {
    attribute :>> offerId = "reassembledValidation";
    attribute :>> draftId = "reassembled";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item reassembledReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = reassembledApproval;
}
item reassembledTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "reassembledValidation";
    attribute :>> sequence = 55;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = reassembledRevision;
}
item reassembled : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0", "s1");
    item :>> assembled = reassembledAssembly;
    item :>> validation = reassembledValidation;
    item :>> traceEvidence = reassembledTrace;
    item :>> observations = (reassembledObservation0, reassembledObservation1);
    item :>> confirmation = reassembledReply;
}
item validationEventReplayedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "validationEventReplayedStepDraft";
    item :>> revision = behaviourR1;
    item :>> slices = (behaviourPart);
    item :>> inputs = (reqR2);
}
item validationEventReplayedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 56;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "validationEventReplayedStepAttempt";
    item :>> checked = behaviourR1;
    item :>> checkedInputs = (reqR2);
    ref :>> completed = behaviourAttemptEvent;
}
item validationEventReplayedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "validationEventReplayedStepAttempt";
    attribute :>> draftId = "validationEventReplayedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item validationEventReplayedStepPlan : UC01StageWorkPlan {
    item :>> candidate = validationEventReplayedStepDraft;
    item :>> prior = behaviourR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = ();
    item :>> validation = validationEventReplayedStepAttempt;
    item :>> reply = validationEventReplayedStepReply;
}
item validationEventReplayedStep : UC01WorkStep {
    item :>> plan = validationEventReplayedStepPlan;
    item :>> feedback = ();
}
item validationReadSetStaleStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "validationReadSetStaleStepDraft";
    item :>> revision = behaviourR1;
    item :>> slices = (behaviourPart);
    item :>> inputs = (reqR2);
}
part validationReadSetStaleStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-behaviourR1";
    attribute :>> sequence = 57;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item validationReadSetStaleStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 57;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "validationReadSetStaleStepAttempt";
    item :>> checked = behaviourR1;
    item :>> checkedInputs = (reqR1);
    ref :>> completed = validationReadSetStaleStepAttemptEvent;
}
item validationReadSetStaleStepReply : UC01ApprovalReply {
    attribute :>> offerId = "validationReadSetStaleStepAttempt";
    attribute :>> draftId = "validationReadSetStaleStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item validationReadSetStaleStepPlan : UC01StageWorkPlan {
    item :>> candidate = validationReadSetStaleStepDraft;
    item :>> prior = behaviourR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = ();
    item :>> validation = validationReadSetStaleStepAttempt;
    item :>> reply = validationReadSetStaleStepReply;
}
item validationReadSetStaleStep : UC01WorkStep {
    item :>> plan = validationReadSetStaleStepPlan;
    item :>> feedback = ();
}
item reopenDeniedStepDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "reopenDeniedStepDraft";
    item :>> revision = reqR2;
    item :>> slices = (reqPart);
    item :>> inputs = (needsR1);
}
item reopenDeniedStepEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = noAllowRules;
}
part reopenDeniedStepAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-reqR2";
    attribute :>> sequence = 58;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item reopenDeniedStepAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 58;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "reopenDeniedStepAttempt";
    item :>> checked = reqR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = reopenDeniedStepAttemptEvent;
}
item reopenDeniedStepReply : UC01ApprovalReply {
    attribute :>> offerId = "reopenDeniedStepAttempt";
    attribute :>> draftId = "reopenDeniedStepDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item reopenDeniedStepPlan : UC01StageWorkPlan {
    item :>> candidate = reopenDeniedStepDraft;
    item :>> prior = reqR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = reopenDeniedStepEdit;
    item :>> validation = reopenDeniedStepAttempt;
    item :>> reply = reopenDeniedStepReply;
}
item reopenDeniedStep : UC01WorkStep {
    item :>> plan = reopenDeniedStepPlan;
    item :>> feedback = ();
}
item reopenTimesOutDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "reopenTimesOutDraft";
    item :>> revision = reqR2;
    item :>> slices = (reqPart);
    item :>> inputs = (needsR1);
}
item reopenTimesOutEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("reqPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
item reopenTimesOutAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 59;
    attribute :>> disposition = UC01ValidationState::timedOut;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "reopenTimesOutAttempt";
    item :>> checked = reqR2;
    item :>> checkedInputs = (needsR1);
    ref :>> completed = ();
}
item reopenTimesOutReply : UC01ApprovalReply {
    attribute :>> offerId = "reopenTimesOutAttempt";
    attribute :>> draftId = "reopenTimesOutDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item reopenTimesOutPlan : UC01StageWorkPlan {
    item :>> candidate = reopenTimesOutDraft;
    item :>> prior = reqR1;
    item :>> discussion = emptyDiscussion;
    item :>> edit = reopenTimesOutEdit;
    item :>> validation = reopenTimesOutAttempt;
    item :>> reply = reopenTimesOutReply;
}
item reopenTimesOut : UC01WorkStep {
    item :>> plan = reopenTimesOutPlan;
    item :>> feedback = ();
}
item declineReopenDecision : UC01ReopenReply {
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> withheldOfferId = "declineReopenWithheldAttempt";
    attribute :>> earlierOfferId = "requirementsAttempt";
    attribute :>> reopen = false;
}
item declineReopenFeedback : UC01ReviewFeedback {
    attribute :>> offerId = "declineReopenWithheldAttempt";
    attribute :>> kind = UC01FeedbackKind::affectsEarlierApproval;
    attribute :>> earlierOfferId = "requirementsAttempt";
    item :>> reopening = declineReopenDecision;
}
item declineReopenWithheldDraft : UC01Draft {
    attribute :>> inputsObserved = true;
    attribute :>> draftId = "declineReopenWithheldDraft";
    item :>> revision = interfacesR1;
    item :>> slices = (archPart);
    item :>> inputs = (behaviourR1);
}
item declineReopenWithheldEdit : UC01EditEvidence {
    attribute :>> touchedSlices = ("archPart");
    attribute :>> writeSucceeded = true;
    item :>> changes = fileChange;
    item :>> rules = knownRules;
}
part declineReopenWithheldAttemptEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-interfacesR1";
    attribute :>> sequence = 60;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item declineReopenWithheldAttempt : UC01ValidationAttempt {
    attribute :>> sequence = 60;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "declineReopenWithheldAttempt";
    item :>> checked = interfacesR1;
    item :>> checkedInputs = (behaviourR1);
    ref :>> completed = declineReopenWithheldAttemptEvent;
}
item declineReopenWithheldReply : UC01ApprovalReply {
    attribute :>> offerId = "declineReopenWithheldAttempt";
    attribute :>> draftId = "declineReopenWithheldDraft";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::withhold;
}
item declineReopenWithheldPlan : UC01StageWorkPlan {
    item :>> candidate = declineReopenWithheldDraft;
    item :>> prior = ();
    item :>> discussion = emptyDiscussion;
    item :>> edit = declineReopenWithheldEdit;
    item :>> validation = declineReopenWithheldAttempt;
    item :>> reply = declineReopenWithheldReply;
}
item declineReopenWithheld : UC01WorkStep {
    item :>> plan = declineReopenWithheldPlan;
    item :>> feedback = declineReopenFeedback;
}
item artifactMissingPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "artifactMissingPlanRevision";
    attribute :>> fingerprint = "fp-artifactMissingPlanRevision";
}
item artifactMissingPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item artifactMissingPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item artifactMissingPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item artifactMissingPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item artifactMissingPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "artifactMissingPlan";
    item :>> revision = artifactMissingPlanRevision;
    item :>> manifest = (artifactMissingPlanSlice0, artifactMissingPlanSlice1, artifactMissingPlanSlice2, artifactMissingPlanSlice3);
}
part artifactMissingPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-artifactMissingPlanRevision";
    attribute :>> sequence = 61;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item artifactMissingPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 61;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "artifactMissingPlanValidation";
    item :>> checked = artifactMissingPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = artifactMissingPlanValidationEvent;
}
item artifactMissingPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item artifactMissingPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = artifactMissingPlanScenario;
    item :>> observedRevision = artifactMissingPlanRevision;
}
item artifactMissingPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "artifactMissingPlanValidation";
    attribute :>> draftId = "artifactMissingPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item artifactMissingPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = artifactMissingPlanApproval;
}
item artifactMissingPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "artifactMissingPlanValidation";
    attribute :>> sequence = 61;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = artifactMissingPlanRevision;
}
item artifactMissingPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = artifactMissingPlanAssembly;
    item :>> validation = artifactMissingPlanValidation;
    item :>> traceEvidence = artifactMissingPlanTrace;
    item :>> observations = (artifactMissingPlanObservation0);
    item :>> confirmation = artifactMissingPlanReply;
}
item wrongSliceRevisionPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "wrongSliceRevisionPlanRevision";
    attribute :>> fingerprint = "fp-wrongSliceRevisionPlanRevision";
}
item wrongSliceRevisionPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = neverApproved;
}
item wrongSliceRevisionPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item wrongSliceRevisionPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item wrongSliceRevisionPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item wrongSliceRevisionPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item wrongSliceRevisionPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "wrongSliceRevisionPlan";
    item :>> revision = wrongSliceRevisionPlanRevision;
    item :>> manifest = (wrongSliceRevisionPlanSlice0, wrongSliceRevisionPlanSlice1, wrongSliceRevisionPlanSlice2, wrongSliceRevisionPlanSlice3, wrongSliceRevisionPlanSlice4);
}
part wrongSliceRevisionPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-wrongSliceRevisionPlanRevision";
    attribute :>> sequence = 62;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item wrongSliceRevisionPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 62;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "wrongSliceRevisionPlanValidation";
    item :>> checked = wrongSliceRevisionPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = wrongSliceRevisionPlanValidationEvent;
}
item wrongSliceRevisionPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item wrongSliceRevisionPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = wrongSliceRevisionPlanScenario;
    item :>> observedRevision = wrongSliceRevisionPlanRevision;
}
item wrongSliceRevisionPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "wrongSliceRevisionPlanValidation";
    attribute :>> draftId = "wrongSliceRevisionPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item wrongSliceRevisionPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = wrongSliceRevisionPlanApproval;
}
item wrongSliceRevisionPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "wrongSliceRevisionPlanValidation";
    attribute :>> sequence = 62;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = wrongSliceRevisionPlanRevision;
}
item wrongSliceRevisionPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = wrongSliceRevisionPlanAssembly;
    item :>> validation = wrongSliceRevisionPlanValidation;
    item :>> traceEvidence = wrongSliceRevisionPlanTrace;
    item :>> observations = (wrongSliceRevisionPlanObservation0);
    item :>> confirmation = wrongSliceRevisionPlanReply;
}
item staleWholeCheckPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "staleWholeCheckPlanRevision";
    attribute :>> fingerprint = "fp-staleWholeCheckPlanRevision";
}
item staleWholeCheckPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item staleWholeCheckPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item staleWholeCheckPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item staleWholeCheckPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item staleWholeCheckPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item staleWholeCheckPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "staleWholeCheckPlan";
    item :>> revision = staleWholeCheckPlanRevision;
    item :>> manifest = (staleWholeCheckPlanSlice0, staleWholeCheckPlanSlice1, staleWholeCheckPlanSlice2, staleWholeCheckPlanSlice3, staleWholeCheckPlanSlice4);
}
part staleWholeCheckPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "not-the-assembled-candidate";
    attribute :>> sequence = 63;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item staleWholeCheckPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 63;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "staleWholeCheckPlanValidation";
    item :>> checked = staleWholeCheckPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = staleWholeCheckPlanValidationEvent;
}
item staleWholeCheckPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item staleWholeCheckPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = staleWholeCheckPlanScenario;
    item :>> observedRevision = staleWholeCheckPlanRevision;
}
item staleWholeCheckPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "staleWholeCheckPlanValidation";
    attribute :>> draftId = "staleWholeCheckPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item staleWholeCheckPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = staleWholeCheckPlanApproval;
}
item staleWholeCheckPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "staleWholeCheckPlanValidation";
    attribute :>> sequence = 63;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = staleWholeCheckPlanRevision;
}
item staleWholeCheckPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = staleWholeCheckPlanAssembly;
    item :>> validation = staleWholeCheckPlanValidation;
    item :>> traceEvidence = staleWholeCheckPlanTrace;
    item :>> observations = (staleWholeCheckPlanObservation0);
    item :>> confirmation = staleWholeCheckPlanReply;
}
item needsTraceMissingPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "needsTraceMissingPlanRevision";
    attribute :>> fingerprint = "fp-needsTraceMissingPlanRevision";
}
item needsTraceMissingPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item needsTraceMissingPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item needsTraceMissingPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item needsTraceMissingPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item needsTraceMissingPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item needsTraceMissingPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "needsTraceMissingPlan";
    item :>> revision = needsTraceMissingPlanRevision;
    item :>> manifest = (needsTraceMissingPlanSlice0, needsTraceMissingPlanSlice1, needsTraceMissingPlanSlice2, needsTraceMissingPlanSlice3, needsTraceMissingPlanSlice4);
}
part needsTraceMissingPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsTraceMissingPlanRevision";
    attribute :>> sequence = 64;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item needsTraceMissingPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 64;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "needsTraceMissingPlanValidation";
    item :>> checked = needsTraceMissingPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = needsTraceMissingPlanValidationEvent;
}
item needsTraceMissingPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item needsTraceMissingPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = needsTraceMissingPlanScenario;
    item :>> observedRevision = needsTraceMissingPlanRevision;
}
item needsTraceMissingPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "needsTraceMissingPlanValidation";
    attribute :>> draftId = "needsTraceMissingPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item needsTraceMissingPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = needsTraceMissingPlanApproval;
}
item needsTraceMissingPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "needsTraceMissingPlanValidation";
    attribute :>> sequence = 64;
    attribute :>> needsTraceable = false;
    attribute :>> verificationExpected = true;
    item :>> checked = needsTraceMissingPlanRevision;
}
item needsTraceMissingPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = needsTraceMissingPlanAssembly;
    item :>> validation = needsTraceMissingPlanValidation;
    item :>> traceEvidence = needsTraceMissingPlanTrace;
    item :>> observations = (needsTraceMissingPlanObservation0);
    item :>> confirmation = needsTraceMissingPlanReply;
}
item needsTraceOmittedPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "needsTraceOmittedPlanRevision";
    attribute :>> fingerprint = "fp-needsTraceOmittedPlanRevision";
}
item needsTraceOmittedPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item needsTraceOmittedPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item needsTraceOmittedPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item needsTraceOmittedPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item needsTraceOmittedPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item needsTraceOmittedPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "needsTraceOmittedPlan";
    item :>> revision = needsTraceOmittedPlanRevision;
    item :>> manifest = (needsTraceOmittedPlanSlice0, needsTraceOmittedPlanSlice1, needsTraceOmittedPlanSlice2, needsTraceOmittedPlanSlice3, needsTraceOmittedPlanSlice4);
}
part needsTraceOmittedPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-needsTraceOmittedPlanRevision";
    attribute :>> sequence = 65;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item needsTraceOmittedPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 65;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "needsTraceOmittedPlanValidation";
    item :>> checked = needsTraceOmittedPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = needsTraceOmittedPlanValidationEvent;
}
item needsTraceOmittedPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item needsTraceOmittedPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = needsTraceOmittedPlanScenario;
    item :>> observedRevision = needsTraceOmittedPlanRevision;
}
item needsTraceOmittedPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "needsTraceOmittedPlanValidation";
    attribute :>> draftId = "needsTraceOmittedPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item needsTraceOmittedPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = needsTraceOmittedPlanApproval;
}
item needsTraceOmittedPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "needsTraceOmittedPlanValidation";
    attribute :>> sequence = 65;
    attribute :>> verificationExpected = true;
    item :>> checked = needsTraceOmittedPlanRevision;
}
item needsTraceOmittedPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = needsTraceOmittedPlanAssembly;
    item :>> validation = needsTraceOmittedPlanValidation;
    item :>> traceEvidence = needsTraceOmittedPlanTrace;
    item :>> observations = (needsTraceOmittedPlanObservation0);
    item :>> confirmation = needsTraceOmittedPlanReply;
}
item traceEvidenceMissingPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "traceEvidenceMissingPlanRevision";
    attribute :>> fingerprint = "fp-traceEvidenceMissingPlanRevision";
}
item traceEvidenceMissingPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item traceEvidenceMissingPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceMissingPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceMissingPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceMissingPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceMissingPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "traceEvidenceMissingPlan";
    item :>> revision = traceEvidenceMissingPlanRevision;
    item :>> manifest = (traceEvidenceMissingPlanSlice0, traceEvidenceMissingPlanSlice1, traceEvidenceMissingPlanSlice2, traceEvidenceMissingPlanSlice3, traceEvidenceMissingPlanSlice4);
}
part traceEvidenceMissingPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-traceEvidenceMissingPlanRevision";
    attribute :>> sequence = 66;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item traceEvidenceMissingPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 66;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "traceEvidenceMissingPlanValidation";
    item :>> checked = traceEvidenceMissingPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = traceEvidenceMissingPlanValidationEvent;
}
item traceEvidenceMissingPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item traceEvidenceMissingPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = traceEvidenceMissingPlanScenario;
    item :>> observedRevision = traceEvidenceMissingPlanRevision;
}
item traceEvidenceMissingPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "traceEvidenceMissingPlanValidation";
    attribute :>> draftId = "traceEvidenceMissingPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item traceEvidenceMissingPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = traceEvidenceMissingPlanApproval;
}
item traceEvidenceMissingPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = traceEvidenceMissingPlanAssembly;
    item :>> validation = traceEvidenceMissingPlanValidation;
    item :>> traceEvidence = ();
    item :>> observations = (traceEvidenceMissingPlanObservation0);
    item :>> confirmation = traceEvidenceMissingPlanReply;
}
item traceEvidenceStalePlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "traceEvidenceStalePlanRevision";
    attribute :>> fingerprint = "fp-traceEvidenceStalePlanRevision";
}
item traceEvidenceStalePlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item traceEvidenceStalePlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceStalePlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceStalePlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceStalePlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item traceEvidenceStalePlanAssembly : UC01Assembly {
    attribute :>> candidateId = "traceEvidenceStalePlan";
    item :>> revision = traceEvidenceStalePlanRevision;
    item :>> manifest = (traceEvidenceStalePlanSlice0, traceEvidenceStalePlanSlice1, traceEvidenceStalePlanSlice2, traceEvidenceStalePlanSlice3, traceEvidenceStalePlanSlice4);
}
part traceEvidenceStalePlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-traceEvidenceStalePlanRevision";
    attribute :>> sequence = 67;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item traceEvidenceStalePlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 67;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "traceEvidenceStalePlanValidation";
    item :>> checked = traceEvidenceStalePlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = traceEvidenceStalePlanValidationEvent;
}
item traceEvidenceStalePlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item traceEvidenceStalePlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = traceEvidenceStalePlanScenario;
    item :>> observedRevision = traceEvidenceStalePlanRevision;
}
item traceEvidenceStalePlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "traceEvidenceStalePlanValidation";
    attribute :>> draftId = "traceEvidenceStalePlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item traceEvidenceStalePlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = traceEvidenceStalePlanApproval;
}
item traceEvidenceStalePlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "old-check";
    attribute :>> sequence = 67;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = traceEvidenceStalePlanRevision;
}
item traceEvidenceStalePlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = traceEvidenceStalePlanAssembly;
    item :>> validation = traceEvidenceStalePlanValidation;
    item :>> traceEvidence = traceEvidenceStalePlanTrace;
    item :>> observations = (traceEvidenceStalePlanObservation0);
    item :>> confirmation = traceEvidenceStalePlanReply;
}
item caseTraceMissingPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "caseTraceMissingPlanRevision";
    attribute :>> fingerprint = "fp-caseTraceMissingPlanRevision";
}
item caseTraceMissingPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item caseTraceMissingPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item caseTraceMissingPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item caseTraceMissingPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item caseTraceMissingPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item caseTraceMissingPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "caseTraceMissingPlan";
    item :>> revision = caseTraceMissingPlanRevision;
    item :>> manifest = (caseTraceMissingPlanSlice0, caseTraceMissingPlanSlice1, caseTraceMissingPlanSlice2, caseTraceMissingPlanSlice3, caseTraceMissingPlanSlice4);
}
part caseTraceMissingPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-caseTraceMissingPlanRevision";
    attribute :>> sequence = 68;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item caseTraceMissingPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 68;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "caseTraceMissingPlanValidation";
    item :>> checked = caseTraceMissingPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = caseTraceMissingPlanValidationEvent;
}
item caseTraceMissingPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item caseTraceMissingPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = caseTraceMissingPlanScenario;
    item :>> observedRevision = caseTraceMissingPlanRevision;
}
item caseTraceMissingPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "caseTraceMissingPlanValidation";
    attribute :>> draftId = "caseTraceMissingPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item caseTraceMissingPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = caseTraceMissingPlanApproval;
}
item caseTraceMissingPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "caseTraceMissingPlanValidation";
    attribute :>> sequence = 68;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = false;
    item :>> checked = caseTraceMissingPlanRevision;
}
item caseTraceMissingPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = caseTraceMissingPlanAssembly;
    item :>> validation = caseTraceMissingPlanValidation;
    item :>> traceEvidence = caseTraceMissingPlanTrace;
    item :>> observations = (caseTraceMissingPlanObservation0);
    item :>> confirmation = caseTraceMissingPlanReply;
}
item missingSimulationPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "missingSimulationPlanRevision";
    attribute :>> fingerprint = "fp-missingSimulationPlanRevision";
}
item missingSimulationPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item missingSimulationPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item missingSimulationPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item missingSimulationPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item missingSimulationPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item missingSimulationPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "missingSimulationPlan";
    item :>> revision = missingSimulationPlanRevision;
    item :>> manifest = (missingSimulationPlanSlice0, missingSimulationPlanSlice1, missingSimulationPlanSlice2, missingSimulationPlanSlice3, missingSimulationPlanSlice4);
}
part missingSimulationPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-missingSimulationPlanRevision";
    attribute :>> sequence = 69;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item missingSimulationPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 69;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "missingSimulationPlanValidation";
    item :>> checked = missingSimulationPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = missingSimulationPlanValidationEvent;
}
item missingSimulationPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item missingSimulationPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = missingSimulationPlanScenario;
    item :>> observedRevision = missingSimulationPlanRevision;
}
item missingSimulationPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "missingSimulationPlanValidation";
    attribute :>> draftId = "missingSimulationPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item missingSimulationPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = missingSimulationPlanApproval;
}
item missingSimulationPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "missingSimulationPlanValidation";
    attribute :>> sequence = 69;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = missingSimulationPlanRevision;
}
item missingSimulationPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0", "s1");
    item :>> assembled = missingSimulationPlanAssembly;
    item :>> validation = missingSimulationPlanValidation;
    item :>> traceEvidence = missingSimulationPlanTrace;
    item :>> observations = (missingSimulationPlanObservation0);
    item :>> confirmation = missingSimulationPlanReply;
}
item staleSimulationPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "staleSimulationPlanRevision";
    attribute :>> fingerprint = "fp-staleSimulationPlanRevision";
}
item staleSimulationPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item staleSimulationPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item staleSimulationPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item staleSimulationPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item staleSimulationPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item staleSimulationPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "staleSimulationPlan";
    item :>> revision = staleSimulationPlanRevision;
    item :>> manifest = (staleSimulationPlanSlice0, staleSimulationPlanSlice1, staleSimulationPlanSlice2, staleSimulationPlanSlice3, staleSimulationPlanSlice4);
}
part staleSimulationPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-staleSimulationPlanRevision";
    attribute :>> sequence = 70;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item staleSimulationPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 70;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "staleSimulationPlanValidation";
    item :>> checked = staleSimulationPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = staleSimulationPlanValidationEvent;
}
item staleSimulationPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item staleSimulationPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = staleSimulationPlanScenario;
    item :>> observedRevision = needsR1;
}
item staleSimulationPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "staleSimulationPlanValidation";
    attribute :>> draftId = "staleSimulationPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item staleSimulationPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = staleSimulationPlanApproval;
}
item staleSimulationPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "staleSimulationPlanValidation";
    attribute :>> sequence = 70;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = staleSimulationPlanRevision;
}
item staleSimulationPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = staleSimulationPlanAssembly;
    item :>> validation = staleSimulationPlanValidation;
    item :>> traceEvidence = staleSimulationPlanTrace;
    item :>> observations = (staleSimulationPlanObservation0);
    item :>> confirmation = staleSimulationPlanReply;
}
item scenarioTimeoutPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "scenarioTimeoutPlanRevision";
    attribute :>> fingerprint = "fp-scenarioTimeoutPlanRevision";
}
item scenarioTimeoutPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item scenarioTimeoutPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item scenarioTimeoutPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item scenarioTimeoutPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item scenarioTimeoutPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item scenarioTimeoutPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "scenarioTimeoutPlan";
    item :>> revision = scenarioTimeoutPlanRevision;
    item :>> manifest = (scenarioTimeoutPlanSlice0, scenarioTimeoutPlanSlice1, scenarioTimeoutPlanSlice2, scenarioTimeoutPlanSlice3, scenarioTimeoutPlanSlice4);
}
part scenarioTimeoutPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-scenarioTimeoutPlanRevision";
    attribute :>> sequence = 71;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item scenarioTimeoutPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 71;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "scenarioTimeoutPlanValidation";
    item :>> checked = scenarioTimeoutPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = scenarioTimeoutPlanValidationEvent;
}
item scenarioTimeoutPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item scenarioTimeoutPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::timedOut;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = scenarioTimeoutPlanScenario;
    item :>> observedRevision = scenarioTimeoutPlanRevision;
}
item scenarioTimeoutPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "scenarioTimeoutPlanValidation";
    attribute :>> draftId = "scenarioTimeoutPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item scenarioTimeoutPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = scenarioTimeoutPlanApproval;
}
item scenarioTimeoutPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "scenarioTimeoutPlanValidation";
    attribute :>> sequence = 71;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = scenarioTimeoutPlanRevision;
}
item scenarioTimeoutPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = scenarioTimeoutPlanAssembly;
    item :>> validation = scenarioTimeoutPlanValidation;
    item :>> traceEvidence = scenarioTimeoutPlanTrace;
    item :>> observations = (scenarioTimeoutPlanObservation0);
    item :>> confirmation = scenarioTimeoutPlanReply;
}
item finalReplyMissingPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "finalReplyMissingPlanRevision";
    attribute :>> fingerprint = "fp-finalReplyMissingPlanRevision";
}
item finalReplyMissingPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item finalReplyMissingPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item finalReplyMissingPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item finalReplyMissingPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item finalReplyMissingPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item finalReplyMissingPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "finalReplyMissingPlan";
    item :>> revision = finalReplyMissingPlanRevision;
    item :>> manifest = (finalReplyMissingPlanSlice0, finalReplyMissingPlanSlice1, finalReplyMissingPlanSlice2, finalReplyMissingPlanSlice3, finalReplyMissingPlanSlice4);
}
part finalReplyMissingPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-finalReplyMissingPlanRevision";
    attribute :>> sequence = 72;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item finalReplyMissingPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 72;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "finalReplyMissingPlanValidation";
    item :>> checked = finalReplyMissingPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = finalReplyMissingPlanValidationEvent;
}
item finalReplyMissingPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item finalReplyMissingPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = finalReplyMissingPlanScenario;
    item :>> observedRevision = finalReplyMissingPlanRevision;
}
item finalReplyMissingPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "finalReplyMissingPlanValidation";
    attribute :>> sequence = 72;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = finalReplyMissingPlanRevision;
}
item finalReplyMissingPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = finalReplyMissingPlanAssembly;
    item :>> validation = finalReplyMissingPlanValidation;
    item :>> traceEvidence = finalReplyMissingPlanTrace;
    item :>> observations = (finalReplyMissingPlanObservation0);
    item :>> confirmation = ();
}
item finalReplyStalePlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "finalReplyStalePlanRevision";
    attribute :>> fingerprint = "fp-finalReplyStalePlanRevision";
}
item finalReplyStalePlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item finalReplyStalePlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item finalReplyStalePlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item finalReplyStalePlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item finalReplyStalePlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item finalReplyStalePlanAssembly : UC01Assembly {
    attribute :>> candidateId = "finalReplyStalePlan";
    item :>> revision = finalReplyStalePlanRevision;
    item :>> manifest = (finalReplyStalePlanSlice0, finalReplyStalePlanSlice1, finalReplyStalePlanSlice2, finalReplyStalePlanSlice3, finalReplyStalePlanSlice4);
}
part finalReplyStalePlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-finalReplyStalePlanRevision";
    attribute :>> sequence = 73;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item finalReplyStalePlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 73;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "finalReplyStalePlanValidation";
    item :>> checked = finalReplyStalePlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = finalReplyStalePlanValidationEvent;
}
item finalReplyStalePlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item finalReplyStalePlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = finalReplyStalePlanScenario;
    item :>> observedRevision = finalReplyStalePlanRevision;
}
item finalReplyStalePlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "old-assembly";
    attribute :>> draftId = "finalReplyStalePlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item finalReplyStalePlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = finalReplyStalePlanApproval;
}
item finalReplyStalePlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "finalReplyStalePlanValidation";
    attribute :>> sequence = 73;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = finalReplyStalePlanRevision;
}
item finalReplyStalePlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = finalReplyStalePlanAssembly;
    item :>> validation = finalReplyStalePlanValidation;
    item :>> traceEvidence = finalReplyStalePlanTrace;
    item :>> observations = (finalReplyStalePlanObservation0);
    item :>> confirmation = finalReplyStalePlanReply;
}
item architectureUnconfirmedPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "architectureUnconfirmedPlanRevision";
    attribute :>> fingerprint = "fp-architectureUnconfirmedPlanRevision";
}
item architectureUnconfirmedPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item architectureUnconfirmedPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item architectureUnconfirmedPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item architectureUnconfirmedPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item architectureUnconfirmedPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item architectureUnconfirmedPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "architectureUnconfirmedPlan";
    item :>> revision = architectureUnconfirmedPlanRevision;
    item :>> manifest = (architectureUnconfirmedPlanSlice0, architectureUnconfirmedPlanSlice1, architectureUnconfirmedPlanSlice2, architectureUnconfirmedPlanSlice3, architectureUnconfirmedPlanSlice4);
}
part architectureUnconfirmedPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-architectureUnconfirmedPlanRevision";
    attribute :>> sequence = 74;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item architectureUnconfirmedPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 74;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "architectureUnconfirmedPlanValidation";
    item :>> checked = architectureUnconfirmedPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = architectureUnconfirmedPlanValidationEvent;
}
item architectureUnconfirmedPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item architectureUnconfirmedPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = architectureUnconfirmedPlanScenario;
    item :>> observedRevision = architectureUnconfirmedPlanRevision;
}
item architectureUnconfirmedPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "architectureUnconfirmedPlanValidation";
    attribute :>> draftId = "architectureUnconfirmedPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item architectureUnconfirmedPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = false;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = true;
    item :>> response = architectureUnconfirmedPlanApproval;
}
item architectureUnconfirmedPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "architectureUnconfirmedPlanValidation";
    attribute :>> sequence = 74;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = architectureUnconfirmedPlanRevision;
}
item architectureUnconfirmedPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = architectureUnconfirmedPlanAssembly;
    item :>> validation = architectureUnconfirmedPlanValidation;
    item :>> traceEvidence = architectureUnconfirmedPlanTrace;
    item :>> observations = (architectureUnconfirmedPlanObservation0);
    item :>> confirmation = architectureUnconfirmedPlanReply;
}
item simulationUnconfirmedPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "simulationUnconfirmedPlanRevision";
    attribute :>> fingerprint = "fp-simulationUnconfirmedPlanRevision";
}
item simulationUnconfirmedPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item simulationUnconfirmedPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item simulationUnconfirmedPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item simulationUnconfirmedPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item simulationUnconfirmedPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item simulationUnconfirmedPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "simulationUnconfirmedPlan";
    item :>> revision = simulationUnconfirmedPlanRevision;
    item :>> manifest = (simulationUnconfirmedPlanSlice0, simulationUnconfirmedPlanSlice1, simulationUnconfirmedPlanSlice2, simulationUnconfirmedPlanSlice3, simulationUnconfirmedPlanSlice4);
}
part simulationUnconfirmedPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-simulationUnconfirmedPlanRevision";
    attribute :>> sequence = 75;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item simulationUnconfirmedPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 75;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "simulationUnconfirmedPlanValidation";
    item :>> checked = simulationUnconfirmedPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = simulationUnconfirmedPlanValidationEvent;
}
item simulationUnconfirmedPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item simulationUnconfirmedPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = simulationUnconfirmedPlanScenario;
    item :>> observedRevision = simulationUnconfirmedPlanRevision;
}
item simulationUnconfirmedPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "simulationUnconfirmedPlanValidation";
    attribute :>> draftId = "simulationUnconfirmedPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item simulationUnconfirmedPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = false;
    attribute :>> simplicityConfirmed = true;
    item :>> response = simulationUnconfirmedPlanApproval;
}
item simulationUnconfirmedPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "simulationUnconfirmedPlanValidation";
    attribute :>> sequence = 75;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = simulationUnconfirmedPlanRevision;
}
item simulationUnconfirmedPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = simulationUnconfirmedPlanAssembly;
    item :>> validation = simulationUnconfirmedPlanValidation;
    item :>> traceEvidence = simulationUnconfirmedPlanTrace;
    item :>> observations = (simulationUnconfirmedPlanObservation0);
    item :>> confirmation = simulationUnconfirmedPlanReply;
}
item simplicityUnconfirmedPlanRevision : UC01RevisionBinding {
    attribute :>> stageName = "Final validation";
    attribute :>> revisionKey = "simplicityUnconfirmedPlanRevision";
    attribute :>> fingerprint = "fp-simplicityUnconfirmedPlanRevision";
}
item simplicityUnconfirmedPlanSlice0 : UC01AssemblySlice {
    item :>> slice = needsPart;
    item :>> sourceRevision = needsR1;
}
item simplicityUnconfirmedPlanSlice1 : UC01AssemblySlice {
    item :>> slice = reqPart;
    item :>> sourceRevision = designR1;
}
item simplicityUnconfirmedPlanSlice2 : UC01AssemblySlice {
    item :>> slice = archPart;
    item :>> sourceRevision = designR1;
}
item simplicityUnconfirmedPlanSlice3 : UC01AssemblySlice {
    item :>> slice = behaviourPart;
    item :>> sourceRevision = designR1;
}
item simplicityUnconfirmedPlanSlice4 : UC01AssemblySlice {
    item :>> slice = vcPart;
    item :>> sourceRevision = designR1;
}
item simplicityUnconfirmedPlanAssembly : UC01Assembly {
    attribute :>> candidateId = "simplicityUnconfirmedPlan";
    item :>> revision = simplicityUnconfirmedPlanRevision;
    item :>> manifest = (simplicityUnconfirmedPlanSlice0, simplicityUnconfirmedPlanSlice1, simplicityUnconfirmedPlanSlice2, simplicityUnconfirmedPlanSlice3, simplicityUnconfirmedPlanSlice4);
}
part simplicityUnconfirmedPlanValidationEvent : DraftValidationEvent {
    attribute :>> draftFingerprint = "fp-simplicityUnconfirmedPlanRevision";
    attribute :>> sequence = 76;
    attribute :>> checksPassed = true;
    item :>> findings = ();
}
item simplicityUnconfirmedPlanValidation : UC01ValidationAttempt {
    attribute :>> sequence = 76;
    attribute :>> disposition = UC01ValidationState::passed;
    attribute :>> checksRun = (UC01CheckKind::modelRules, UC01CheckKind::componentCycles, UC01CheckKind::requiredApis);
    attribute :>> attemptId = "simplicityUnconfirmedPlanValidation";
    item :>> checked = simplicityUnconfirmedPlanRevision;
    item :>> checkedInputs = ();
    ref :>> completed = simplicityUnconfirmedPlanValidationEvent;
}
item simplicityUnconfirmedPlanScenario : SimulationRequest {
    attribute :>> scenarioName = "Expected behaviour";
}
item simplicityUnconfirmedPlanObservation0 : UC01AgreedScenario {
    attribute :>> scenarioId = "s0";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = simplicityUnconfirmedPlanScenario;
    item :>> observedRevision = simplicityUnconfirmedPlanRevision;
}
item simplicityUnconfirmedPlanApproval : UC01ApprovalReply {
    attribute :>> offerId = "simplicityUnconfirmedPlanValidation";
    attribute :>> draftId = "simplicityUnconfirmedPlan";
    attribute :>> responder = UC01Actor::engineer;
    attribute :>> choice = UC01Decision::approve;
}
item simplicityUnconfirmedPlanReply : UC01FinalReply {
    attribute :>> architectureReviewed = true;
    attribute :>> expectedBehaviourConfirmed = true;
    attribute :>> simplicityConfirmed = false;
    item :>> response = simplicityUnconfirmedPlanApproval;
}
item simplicityUnconfirmedPlanTrace : UC01FinalTraceEvidence {
    attribute :>> attemptId = "simplicityUnconfirmedPlanValidation";
    attribute :>> sequence = 76;
    attribute :>> needsTraceable = true;
    attribute :>> verificationExpected = true;
    item :>> checked = simplicityUnconfirmedPlanRevision;
}
item simplicityUnconfirmedPlan : UC01FinalValidationPlan {
    attribute :>> agreedIds = ("s0");
    item :>> assembled = simplicityUnconfirmedPlanAssembly;
    item :>> validation = simplicityUnconfirmedPlanValidation;
    item :>> traceEvidence = simplicityUnconfirmedPlanTrace;
    item :>> observations = (simplicityUnconfirmedPlanObservation0);
    item :>> confirmation = simplicityUnconfirmedPlanReply;
}
item earlyRequest : SimulationRequest {
    attribute :>> scenarioName = "Draft inspection";
}
item earlyRun : UC01AgreedScenario {
    attribute :>> scenarioId = "early";
    attribute :>> disposition = UC01ExecutionState::completed;
    attribute :>> expectedBehaviourObserved = true;
    item :>> request = earlyRequest;
    item :>> observedRevision = designR1;
}
item earlyTimedOut : UC01AgreedScenario {
    attribute :>> scenarioId = "early";
    attribute :>> disposition = UC01ExecutionState::timedOut;
    attribute :>> expectedBehaviourObserved = false;
    item :>> request = earlyRequest;
    item :>> observedRevision = designR1;
}
part system : Syseng;

item agentReplyExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, agentReplyStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::rejected,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item allExceptionsExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (allExceptionsStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::question,
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = false),
        final = new FinalExpectation(             checks = ())));

item allowOnlyExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (allowOnlyStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::question,
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = false),
        final = new FinalExpectation(             checks = ())));

item apiExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, apiStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = (
            "decision",
            "approvalKeys",
            "finalOfferId",
            "findingRules",
            "reviewOfferId",
            "recipients",
            "affectedElements"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::failed,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("recipients", "affectedElements", "reviewOfferId", "findingRules"),
            recipients = 2,
            affectedElements = ("ComponentA", "ComponentB"),
            reviewOfferId = "",
            findingRules = ("componentMissingRequiredApi")),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item architectureUnconfirmedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = architectureUnconfirmedPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item artifactMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = artifactMissingPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item attemptIdentityMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, attemptIdentityMissingStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::blocked,
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item attemptReusedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, attemptReusedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item awaitingDependentReviewExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (needsStep, requirements, behaviour, independent, reopenWithheld, reopenedRevision),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending", "revalidationPending"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1", "vcR1", "reqR2"),
            pending = ("Behaviour", "Interfaces")),
        reassessment = new ReassessmentExpectation(
            checks = ("revalidationPending"),
            revalidationPending = ("Behaviour", "Interfaces")),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item blankDraftExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, blankDraftStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item blankOfferExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, blankOfferStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item blankRevisionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, blankRevisionStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item caseTraceMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = caseTraceMissingPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item choiceMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, noDecision),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::rejected,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item correctWithholdingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, correctWithheld),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::retry,
            approvalKeys = ("needsR1"),
            pending = ("Design")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item correctedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, correctedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1", "correctedR2")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("reviewOfferId"),
            reviewOfferId = "correctedStepAttempt"),
        final = new FinalExpectation(             checks = ())));

item correctionAcceptedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, correctWithheld, resubmit),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1", "correctedR2")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("reviewOfferId"),
            reviewOfferId = "resubmitAttempt"),
        final = new FinalExpectation(             checks = ())));

item cycleExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, cycleStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = (
            "decision",
            "approvalKeys",
            "finalOfferId",
            "findingRules",
            "reviewOfferId",
            "recipients",
            "affectedElements"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::failed,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("recipients", "affectedElements", "reviewOfferId", "findingRules"),
            recipients = 2,
            affectedElements = ("ComponentA", "ComponentB"),
            reviewOfferId = "",
            findingRules = ("componentDependencyCycle")),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item declineReopenBeforeCommitExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (needsStep, requirements, behaviour, independent, declineReopenWithheld),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "earlierApproval"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1", "reqR1", "behaviourR1", "vcR1")),
        reassessment = new ReassessmentExpectation(
            checks = ("earlierApproval"),
            earlierApproval = "requirementsAttempt"),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item draftIdentityMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, draftIdentityMissingStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::blocked,
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item editPayloadMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, noPayload),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::rejected,
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item emptyFailureExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, emptyFailureStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = (
            "decision",
            "approvalKeys",
            "finalOfferId",
            "findingRules",
            "reviewOfferId",
            "recipients"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::unavailable,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("recipients", "reviewOfferId", "findingRules"),
            recipients = 2,
            reviewOfferId = "",
            findingRules = ()),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item failedWriteExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (failedWriteStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::failed,
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item finalOnlyExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Final validation"),
        stagePlans = (),
        finalPlan = endPlan),
    expected = new DesignExpectation(
        checks = ("decision", "finalOfferId"),
        stage = new StageExpectation(
            checks = ("decision"),
            decision = UC01Outcome::blocked),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item finalReplyMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = finalReplyMissingPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item finalReplyStaleExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = finalReplyStalePlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item inputForgedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, inputForgedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reason"),
        stage = new StageExpectation(
            checks = ("decision", "reason", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            reason = "a complete current approved input read-set is required",
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item inputIncompleteExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, inputIncompleteStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reason"),
        stage = new StageExpectation(
            checks = ("decision", "reason", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            reason = "a complete current approved input read-set is required",
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item inputOmittedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, inputOmittedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reason"),
        stage = new StageExpectation(
            checks = ("decision", "reason", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            reason = "a complete current approved input read-set is required",
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item interviewMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, interviewMissingStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item interviewProvidedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, interviewProvidedStep),
        finalPlan = interviewProvidedAssembly),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::complete,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item missingArchitectureChecksExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, onlyRules),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision"),
            decision = UC01Outcome::unavailable),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item missingSimulationExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = missingSimulationPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item multipleSlicesPerPartExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Use cases", "Design", "Final validation"),
        stagePlans = (needsStep, useCaseStep, designAfterUseCases),
        finalPlan = multiSliceAssembly),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::complete,
            approvalKeys = ("needsR1", "useCaseR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item needsTraceMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = needsTraceMissingPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item needsTraceOmittedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = needsTraceOmittedPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item noAllowExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (noAllowStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::rejected,
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item noAllowWithExceptionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (noAllowWithExceptionStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::rejected,
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item openDecisionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, openDecisionStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item partialExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (partialStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::rejected,
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item prefixExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1"),
            pending = ("Design")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item protectedClaimExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, claimsApproved),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item protectedWriteExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, touchesApproved),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item reopenBeforeCommitExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (needsStep, requirements, behaviour, independent, reopenWithheld),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "earlierApproval"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::retry,
            approvalKeys = ("needsR1", "reqR1", "behaviourR1", "vcR1")),
        reassessment = new ReassessmentExpectation(
            checks = ("earlierApproval"),
            earlierApproval = "requirementsAttempt"),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item reopenDeniedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (needsStep, requirements, behaviour, independent, reopenWithheld, reopenDeniedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::rejected,
            approvalKeys = ("needsR1", "reqR1", "behaviourR1", "vcR1"),
            workingKeys = ("needsR1", "reqR1", "behaviourR1", "vcR1", "interfacesR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item reopenInvalidatesOnCommitExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (needsStep, requirements, behaviour, independent, reopenWithheld, reopenTimesOut),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending", "workingKeys", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys", "pending"),
            decision = UC01Outcome::timedOut,
            approvalKeys = ("needsR1", "vcR1"),
            workingKeys = ("needsR1", "behaviourR1", "vcR1", "interfacesR1", "reqR2"),
            pending = ("Requirements", "Behaviour", "Interfaces")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item reopenedAndReapprovedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (
            needsStep,
            requirements,
            behaviour,
            independent,
            reopenWithheld,
            reopenedRevision,
            revalidateWithoutWrite,
            resumeWithheld),
        finalPlan = reassembled),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "simCount"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::complete,
            approvalKeys = ("needsR1", "vcR1", "reqR2", "behaviourR1", "interfacesR1"),
            workingKeys = ("needsR1", "vcR1", "reqR2", "behaviourR1", "interfacesR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ("simCount"),             simCount = 2)));

item repeatedInputExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, repeatedInputStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "workingKeys", "reason"),
        stage = new StageExpectation(
            checks = ("decision", "reason", "approvalKeys", "workingKeys"),
            decision = UC01Outcome::blocked,
            reason = "a complete current approved input read-set is required",
            approvalKeys = ("needsR1"),
            workingKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item replyMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, replyMissingStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item scenarioTimeoutExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = scenarioTimeoutPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item simplicityUnconfirmedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = simplicityUnconfirmedPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item simulationUnconfirmedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = simulationUnconfirmedPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item staleCorrectionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, correctWithheld, oldCorrectionStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::blocked,
            workingKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item staleFeedbackWithholdingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, staleFeedbackWithheld),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1"),
            pending = ("Design")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item staleReplyExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, staleReplyStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::rejected,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item staleSimulationExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = staleSimulationPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item staleWholeCheckExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = staleWholeCheckPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::unavailable,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item successfulExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = endPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "finalOfferId", "simCount"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::complete,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(
            checks = ("finalOfferId", "simCount"),
            finalOfferId = "endPlanValidation",
            simCount = 1)));

item timeoutExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, timeoutStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = (
            "decision",
            "approvalKeys",
            "finalOfferId",
            "findingRules",
            "reviewOfferId",
            "recipients"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::timedOut,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("recipients", "reviewOfferId", "findingRules"),
            recipients = 2,
            reviewOfferId = "",
            findingRules = ()),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item traceEvidenceMissingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = traceEvidenceMissingPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item traceEvidenceStaleExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = traceEvidenceStalePlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item unavailableCheckExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, unavailableCheckStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = (
            "decision",
            "approvalKeys",
            "finalOfferId",
            "findingRules",
            "reviewOfferId",
            "recipients"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::unavailable,
            approvalKeys = ("needsR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(
            checks = ("recipients", "reviewOfferId", "findingRules"),
            recipients = 2,
            reviewOfferId = "",
            findingRules = ()),
        final = new FinalExpectation(             checks = ("finalOfferId"),             finalOfferId = "")));

item unresolvedWithholdingExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, unresolvedWithheld),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::question,
            approvalKeys = ("needsR1"),
            pending = ("Design")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item validationEventReplayedExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (
            needsStep,
            requirements,
            behaviour,
            independent,
            reopenWithheld,
            reopenedRevision,
            validationEventReplayedStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::unavailable,
            approvalKeys = ("needsR1", "vcR1", "reqR2"),
            pending = ("Behaviour", "Interfaces")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item validationReadSetStaleExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = (
            "Needs",
            "Requirements",
            "Behaviour",
            "Verification",
            "Interfaces",
            "Final validation"),
        stagePlans = (
            needsStep,
            requirements,
            behaviour,
            independent,
            reopenWithheld,
            reopenedRevision,
            validationReadSetStaleStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys", "pending", "reviewOfferId"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys", "pending"),
            decision = UC01Outcome::unavailable,
            approvalKeys = ("needsR1", "vcR1", "reqR2"),
            pending = ("Behaviour", "Interfaces")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reviewOfferId"),             reviewOfferId = ""),
        final = new FinalExpectation(             checks = ())));

item wrongExceptionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (wrongExceptionStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reportedDenial"),
        stage = new StageExpectation(
            checks = ("decision", "workingKeys"),
            decision = UC01Outcome::rejected,
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ("reportedDenial"),             reportedDenial = true),
        final = new FinalExpectation(             checks = ())));

item wrongOrderExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (designStep, needsStep),
        finalPlan = ()),
    expected = new DesignExpectation(
        checks = ("decision", "workingKeys", "reason"),
        stage = new StageExpectation(
            checks = ("decision", "reason", "workingKeys"),
            decision = UC01Outcome::blocked,
            reason = "stage plans do not match the selected stage order",
            workingKeys = ()),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item wrongSliceRevisionExample : DesignExample = new DesignExample(
    request = new UC01DesignRequest(
        problemInput = problem,
        needsInput = needs,
        projectOrderInput = ("Needs", "Design", "Final validation"),
        stagePlans = (needsStep, designStep),
        finalPlan = wrongSliceRevisionPlan),
    expected = new DesignExpectation(
        checks = ("decision", "approvalKeys"),
        stage = new StageExpectation(
            checks = ("decision", "approvalKeys"),
            decision = UC01Outcome::blocked,
            approvalKeys = ("needsR1", "designR1")),
        reassessment = new ReassessmentExpectation(             checks = ()),
        review = new ReviewExpectation(             checks = ()),
        final = new FinalExpectation(             checks = ())));

item optionalAnswers : UC01NeedsInformation = new UC01NeedsInformation(
    problemContext = "Engineering", affectedStakeholders = ("Engineer"),
    desiredOutcomes = ("Approve exact draft"), rationale = ("Maintain traceability"),
    examples = ("A prior review"), signsOfSuccess = ("An approved draft"),
    knownConstraints = ("Reviewed revision only"), openQuestions = ("Review turnaround"));
item noProblemExample : NeedsExample = new NeedsExample(
    problem = (), answers = needs, startsInterview = false, acceptsAnswers = false);
item completeNeedsExample : NeedsExample = new NeedsExample(
    problem = problem, answers = needs, startsInterview = true, acceptsAnswers = true);
item optionalNeedsExample : NeedsExample = new NeedsExample(
    problem = problem, answers = optionalAnswers, startsInterview = true, acceptsAnswers = true);
item noAnswersExample : NeedsExample = new NeedsExample(
    problem = problem, answers = (), startsInterview = true, acceptsAnswers = false);
item missingContextExample : NeedsExample = new NeedsExample(
    problem = problem, answers = emptyContextNeeds, startsInterview = true, acceptsAnswers = false);
item unpairedAnswerExample : NeedsExample = new NeedsExample(
    problem = problem, answers = unpairedNeeds, startsInterview = true, acceptsAnswers = false);

item defaultOrderExample : OrderExample = new OrderExample(
    requested = (),
    expectedOrder = ("Needs", "Use cases", "Requirements and verification planning",
                     "Behaviour, architecture and interfaces", "Completed verification cases", "Final validation"),
    transcript = prefixExample.request, expectedOutcome = UC01Outcome::question);
item chosenOrderExample : OrderExample = new OrderExample(
    requested = ("Needs", "Use cases", "Design", "Final validation"),
    expectedOrder = ("Needs", "Use cases", "Design", "Final validation"),
    transcript = multipleSlicesPerPartExample.request, expectedOutcome = UC01Outcome::complete);
item misorderedExample : OrderExample = new OrderExample(
    requested = ("Needs", "Design", "Final validation"),
    expectedOrder = ("Needs", "Design", "Final validation"),
    transcript = wrongOrderExample.request, expectedOutcome = UC01Outcome::blocked);

item engineerTimingExample : TimingExample = new TimingExample(
    requester = UC01Actor::engineer, earlyRun = earlyRun, revision = designR1,
    transcript = successfulExample.request, expectedEarly = UC01Outcome::accepted, expectedScheduled = 1);
item agentTimingExample : TimingExample = new TimingExample(
    requester = UC01Actor::agent, earlyRun = earlyRun, revision = designR1,
    transcript = successfulExample.request, expectedEarly = UC01Outcome::notRequested, expectedScheduled = 1);
item interruptedTimingExample : TimingExample = new TimingExample(
    requester = UC01Actor::engineer, earlyRun = earlyTimedOut, revision = designR1,
    transcript = successfulExample.request, expectedEarly = UC01Outcome::timedOut, expectedScheduled = 1);
}
