// Code generated from the OpenSysML verification procedure. DO NOT EDIT.
package verification_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

var modelExpressions = map[string]modelvalue.Expr{
	"Stage9UC07Fixtures__bothGaps_pvalue":                                                                                    modelExpr0,
	"Stage9UC07Fixtures__complete_pvalue":                                                                                    modelExpr33,
	"Stage9UC07Fixtures__emptyReadable_pvalue":                                                                               modelExpr63,
	"Stage9UC07Fixtures__emptyWithoutExpectations_pvalue":                                                                    modelExpr86,
	"Stage9UC07Fixtures__missingElement_pvalue":                                                                              modelExpr109,
	"Stage9UC07Fixtures__missingLink_pvalue":                                                                                 modelExpr140,
	"Stage9UC07Fixtures__otherModel_pvalue":                                                                                  modelExpr172,
	"Stage9UC07Fixtures__unreadable_pvalue":                                                                                  modelExpr202,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue":                                                      modelExpr230,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0":                                     modelExpr234,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue":                                          modelExpr235,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0":                                     modelExpr236,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue":                                          modelExpr237,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0":                         modelExpr238,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue":                              modelExpr239,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0":                         modelExpr240,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue":                              modelExpr241,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0":             modelExpr242,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue":                  modelExpr243,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0":             modelExpr244,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue":                  modelExpr245,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0": modelExpr246,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue":      modelExpr247,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0": modelExpr248,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue":      modelExpr249,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition":              modelExpr250,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition":                          modelExpr258,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition":                                      modelExpr262,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition":                                                  modelExpr266,
	"SysengUC01Simulation__RunEarlySimulation___4014_pguard":                                                                 modelExpr288,
	"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue":                                                   modelExpr291,
	"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue":                                                         modelExpr292,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue":                                 modelExpr293,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue":                            modelExpr294,
	"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue":                                                  modelExpr295,
	"SysengUC01Simulation__RunEarlySimulation__requester_pvalue":                                                             modelExpr297,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                   modelExpr298,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                   modelExpr300,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                   modelExpr304,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                   modelExpr307,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                  modelExpr315,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                  modelExpr319,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                    modelExpr327,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                   modelExpr329,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                   modelExpr362,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                    modelExpr366,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                            modelExpr383,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                     modelExpr465,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                      modelExpr467,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                    modelExpr469,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                   modelExpr471,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                             modelExpr474,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                               modelExpr476,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                     modelExpr477,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                                modelExpr478,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                             modelExpr479,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                             modelExpr481,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                     modelExpr483,
	"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard":                                                              modelExpr485,
	"SysengUC07Lifecycle__ReviewInvocation__present_pguard":                                                                  modelExpr500,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue":                             modelExpr507,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue":                                 modelExpr516,
	"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                               modelExpr517,
	"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                               modelExpr575,
	"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                               modelExpr577,
	"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                               modelExpr579,
	"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                               modelExpr581,
	"SysengUC07VerificationExecution__ExerciseWorkflow__exercise__selected_pvalue":                                           modelExpr582,
	"SysengUC07VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                                      modelExpr584,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard":                                                         modelExpr666,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue":                                            modelExpr669,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue":                                            modelExpr684,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue":                                           modelExpr689,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue":                                         modelExpr691,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                 modelExpr693,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":                      modelExpr698,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard":                                                modelExpr699,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard":                                             modelExpr706,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard":                                                   modelExpr713,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard":                                                             modelExpr720,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard":                                                             modelExpr723,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard":                                                             modelExpr726,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard":                                                             modelExpr729,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard":                                                             modelExpr737,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard":                                                             modelExpr745,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard":                                                              modelExpr754,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue":                                             modelExpr757,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue":                                            modelExpr759,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue":                                     modelExpr760,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue":                                    modelExpr762,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue":                                              modelExpr763,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue":                                          modelExpr764,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue":                                          modelExpr766,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue":                                         modelExpr768,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue":                                      modelExpr770,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue":                                          modelExpr772,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue":                                             modelExpr774,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue":                                            modelExpr776,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue":                                       modelExpr778,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue":                                             modelExpr779,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue":                                             modelExpr781,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue":                                            modelExpr783,
	"SysengUC10Assessment__AssessExecution__assess___402_pvalue":                                                             modelExpr784,
	"SysengUC10Assessment__AssessExecution__assess___403_pvalue":                                                             modelExpr786,
	"SysengUC10Assessment__AssessExecution__assess__execution_pvalue":                                                        modelExpr788,
	"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue":                                                 modelExpr789,
	"SysengUC10Assessment__AssessExecution__collect___400_pvalue":                                                            modelExpr790,
	"SysengUC10Execution__ExecuteSelectedCheck___408_pguard":                                                                 modelExpr792,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue":                                                   modelExpr795,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue":                                                     modelExpr797,
	"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue":                                                         modelExpr798,
	"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue":                                                  modelExpr800,
	"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue":                                                modelExpr813,
	"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue":                                                        modelExpr815,
	"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue":                                            modelExpr817,
	"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue":                                                       modelExpr821,
	"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue":                                                       modelExpr823,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue":                                                  modelExpr824,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue":                                                  modelExpr826,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue":                                                modelExpr828,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard":                                         modelExpr830,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard":                                                         modelExpr837,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard":                                                         modelExpr844,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue":                 modelExpr851,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue":                  modelExpr853,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue":                       modelExpr855,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue":            modelExpr857,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue":                 modelExpr859,
	"SysengUC10Report__ReportEndedExecution___4010_pguard":                                                                   modelExpr861,
	"SysengUC10Report__ReportEndedExecution___4016_pguard":                                                                   modelExpr870,
	"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue":                                                 modelExpr873,
	"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue":                                                  modelExpr884,
	"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue":                                                modelExpr893,
	"SysengUC10Resolution__ResolveSelection___4012_pguard":                                                                   modelExpr899,
	"SysengUC10Resolution__ResolveSelection___4020_pguard":                                                                   modelExpr903,
	"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue":                                                      modelExpr906,
	"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue":                                                     modelExpr907,
	"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue":                                                  modelExpr912,
	"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue":                                                           modelExpr916,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard":                                                        modelExpr928,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue":                                               modelExpr931,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue":                                              modelExpr934,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue":                                              modelExpr935,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue":                                          modelExpr938,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue":                                             modelExpr939,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue":                                        modelExpr940,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue":                                          modelExpr941,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue":                                            modelExpr943,
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr5, modelExpr6)
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::N1", nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::R1", nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::C1", nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr4}, {Name: "interfaces", Expr: modelExpr7}, {Name: "needs", Expr: modelExpr8}, {Name: "requirements", Expr: modelExpr9}, {Name: "constraints", Expr: modelExpr10}, {Name: "establishedLinks", Expr: modelExpr11}}, []modelvalue.Binding{})
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Monitor", nil
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr13, modelExpr14, modelExpr15, modelExpr16)
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port -> R2", nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr18, modelExpr19)
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr2}, {Name: "resolved", Expr: modelExpr3}, {Name: "expectedDesign", Expr: modelExpr12}, {Name: "expectedLinks", Expr: modelExpr17}}, []modelvalue.Binding{})
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr23, modelExpr24)
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::N1", nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::R1", nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::C1", nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Monitor", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port -> R2", nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr21}, {Name: "architecture", Expr: modelExpr22}, {Name: "interfaces", Expr: modelExpr25}, {Name: "needs", Expr: modelExpr26}, {Name: "requirements", Expr: modelExpr27}, {Name: "constraints", Expr: modelExpr28}, {Name: "establishedLinks", Expr: modelExpr29}, {Name: "reason", Expr: modelExpr30}, {Name: "designGaps", Expr: modelExpr31}, {Name: "linkGaps", Expr: modelExpr32}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr1}, {Name: "expected", Expr: modelExpr20}}, []modelvalue.Binding{})
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr38, modelExpr39)
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr37}, {Name: "interfaces", Expr: modelExpr40}, {Name: "needs", Expr: modelExpr41}, {Name: "requirements", Expr: modelExpr42}, {Name: "constraints", Expr: modelExpr43}, {Name: "establishedLinks", Expr: modelExpr44}}, []modelvalue.Binding{})
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr46, modelExpr47, modelExpr48)
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr35}, {Name: "resolved", Expr: modelExpr36}, {Name: "expectedDesign", Expr: modelExpr45}, {Name: "expectedLinks", Expr: modelExpr49}}, []modelvalue.Binding{})
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr53, modelExpr54)
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr51}, {Name: "architecture", Expr: modelExpr52}, {Name: "interfaces", Expr: modelExpr55}, {Name: "needs", Expr: modelExpr56}, {Name: "requirements", Expr: modelExpr57}, {Name: "constraints", Expr: modelExpr58}, {Name: "establishedLinks", Expr: modelExpr59}, {Name: "reason", Expr: modelExpr60}, {Name: "designGaps", Expr: modelExpr61}, {Name: "linkGaps", Expr: modelExpr62}}, []modelvalue.Binding{})
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr34}, {Name: "expected", Expr: modelExpr50}}, []modelvalue.Binding{})
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr67}, {Name: "interfaces", Expr: modelExpr68}, {Name: "needs", Expr: modelExpr69}, {Name: "requirements", Expr: modelExpr70}, {Name: "constraints", Expr: modelExpr71}, {Name: "establishedLinks", Expr: modelExpr72}}, []modelvalue.Binding{})
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C::Controller", nil
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C::Controller -> N1", nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr65}, {Name: "resolved", Expr: modelExpr66}, {Name: "expectedDesign", Expr: modelExpr73}, {Name: "expectedLinks", Expr: modelExpr74}}, []modelvalue.Binding{})
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr80(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr81(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C::Controller", nil
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C::Controller -> N1", nil
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr76}, {Name: "architecture", Expr: modelExpr77}, {Name: "interfaces", Expr: modelExpr78}, {Name: "needs", Expr: modelExpr79}, {Name: "requirements", Expr: modelExpr80}, {Name: "constraints", Expr: modelExpr81}, {Name: "establishedLinks", Expr: modelExpr82}, {Name: "reason", Expr: modelExpr83}, {Name: "designGaps", Expr: modelExpr84}, {Name: "linkGaps", Expr: modelExpr85}}, []modelvalue.Binding{})
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr64}, {Name: "expected", Expr: modelExpr75}}, []modelvalue.Binding{})
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr90}, {Name: "interfaces", Expr: modelExpr91}, {Name: "needs", Expr: modelExpr92}, {Name: "requirements", Expr: modelExpr93}, {Name: "constraints", Expr: modelExpr94}, {Name: "establishedLinks", Expr: modelExpr95}}, []modelvalue.Binding{})
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr88}, {Name: "resolved", Expr: modelExpr89}, {Name: "expectedDesign", Expr: modelExpr96}, {Name: "expectedLinks", Expr: modelExpr97}}, []modelvalue.Binding{})
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr99}, {Name: "architecture", Expr: modelExpr100}, {Name: "interfaces", Expr: modelExpr101}, {Name: "needs", Expr: modelExpr102}, {Name: "requirements", Expr: modelExpr103}, {Name: "constraints", Expr: modelExpr104}, {Name: "establishedLinks", Expr: modelExpr105}, {Name: "reason", Expr: modelExpr106}, {Name: "designGaps", Expr: modelExpr107}, {Name: "linkGaps", Expr: modelExpr108}}, []modelvalue.Binding{})
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr87}, {Name: "expected", Expr: modelExpr98}}, []modelvalue.Binding{})
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr114, modelExpr115)
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr113}, {Name: "interfaces", Expr: modelExpr116}, {Name: "needs", Expr: modelExpr117}, {Name: "requirements", Expr: modelExpr118}, {Name: "constraints", Expr: modelExpr119}, {Name: "establishedLinks", Expr: modelExpr120}}, []modelvalue.Binding{})
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Monitor", nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr122, modelExpr123, modelExpr124, modelExpr125)
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr111}, {Name: "resolved", Expr: modelExpr112}, {Name: "expectedDesign", Expr: modelExpr121}, {Name: "expectedLinks", Expr: modelExpr126}}, []modelvalue.Binding{})
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr130, modelExpr131)
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Monitor", nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr128}, {Name: "architecture", Expr: modelExpr129}, {Name: "interfaces", Expr: modelExpr132}, {Name: "needs", Expr: modelExpr133}, {Name: "requirements", Expr: modelExpr134}, {Name: "constraints", Expr: modelExpr135}, {Name: "establishedLinks", Expr: modelExpr136}, {Name: "reason", Expr: modelExpr137}, {Name: "designGaps", Expr: modelExpr138}, {Name: "linkGaps", Expr: modelExpr139}}, []modelvalue.Binding{})
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr110}, {Name: "expected", Expr: modelExpr127}}, []modelvalue.Binding{})
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr145, modelExpr146)
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr144}, {Name: "interfaces", Expr: modelExpr147}, {Name: "needs", Expr: modelExpr148}, {Name: "requirements", Expr: modelExpr149}, {Name: "constraints", Expr: modelExpr150}, {Name: "establishedLinks", Expr: modelExpr151}}, []modelvalue.Binding{})
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr153, modelExpr154, modelExpr155)
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port -> R2", nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr157, modelExpr158)
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr142}, {Name: "resolved", Expr: modelExpr143}, {Name: "expectedDesign", Expr: modelExpr152}, {Name: "expectedLinks", Expr: modelExpr156}}, []modelvalue.Binding{})
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ALibrary::ReferencedPart", nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr162, modelExpr163)
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port", nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::N1", nil
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::R1", nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::C1", nil
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Controller -> A::N1", nil
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A::Port -> R2", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr160}, {Name: "architecture", Expr: modelExpr161}, {Name: "interfaces", Expr: modelExpr164}, {Name: "needs", Expr: modelExpr165}, {Name: "requirements", Expr: modelExpr166}, {Name: "constraints", Expr: modelExpr167}, {Name: "establishedLinks", Expr: modelExpr168}, {Name: "reason", Expr: modelExpr169}, {Name: "designGaps", Expr: modelExpr170}, {Name: "linkGaps", Expr: modelExpr171}}, []modelvalue.Binding{})
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr141}, {Name: "expected", Expr: modelExpr159}}, []modelvalue.Binding{})
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr177, modelExpr178)
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::N1", nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::R1", nil
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::C1", nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr176}, {Name: "interfaces", Expr: modelExpr179}, {Name: "needs", Expr: modelExpr180}, {Name: "requirements", Expr: modelExpr181}, {Name: "constraints", Expr: modelExpr182}, {Name: "establishedLinks", Expr: modelExpr183}}, []modelvalue.Binding{})
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr185, modelExpr186, modelExpr187)
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr174}, {Name: "resolved", Expr: modelExpr175}, {Name: "expectedDesign", Expr: modelExpr184}, {Name: "expectedLinks", Expr: modelExpr188}}, []modelvalue.Binding{})
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr192, modelExpr193)
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::N1", nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::R1", nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::C1", nil
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr190}, {Name: "architecture", Expr: modelExpr191}, {Name: "interfaces", Expr: modelExpr194}, {Name: "needs", Expr: modelExpr195}, {Name: "requirements", Expr: modelExpr196}, {Name: "constraints", Expr: modelExpr197}, {Name: "establishedLinks", Expr: modelExpr198}, {Name: "reason", Expr: modelExpr199}, {Name: "designGaps", Expr: modelExpr200}, {Name: "linkGaps", Expr: modelExpr201}}, []modelvalue.Binding{})
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr173}, {Name: "expected", Expr: modelExpr189}}, []modelvalue.Binding{})
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "permission denied for B", nil
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr207, modelExpr208)
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::N1", nil
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::R1", nil
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::C1", nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::ReviewMaterial", []modelvalue.Binding{{Name: "architecture", Expr: modelExpr206}, {Name: "interfaces", Expr: modelExpr209}, {Name: "needs", Expr: modelExpr210}, {Name: "requirements", Expr: modelExpr211}, {Name: "constraints", Expr: modelExpr212}, {Name: "establishedLinks", Expr: modelExpr213}}, []modelvalue.Binding{})
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller", nil
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BLibrary::ReferencedPart", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Port", nil
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr215, modelExpr216, modelExpr217)
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B::Controller -> B::N1", nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Workflow::SelectedModelEvidence", []modelvalue.Binding{{Name: "readBlocker", Expr: modelExpr204}, {Name: "resolved", Expr: modelExpr205}, {Name: "expectedDesign", Expr: modelExpr214}, {Name: "expectedLinks", Expr: modelExpr218}}, []modelvalue.Binding{})
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "permission denied for B", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr220}, {Name: "architecture", Expr: modelExpr221}, {Name: "interfaces", Expr: modelExpr222}, {Name: "needs", Expr: modelExpr223}, {Name: "requirements", Expr: modelExpr224}, {Name: "constraints", Expr: modelExpr225}, {Name: "establishedLinks", Expr: modelExpr226}, {Name: "reason", Expr: modelExpr227}, {Name: "designGaps", Expr: modelExpr228}, {Name: "linkGaps", Expr: modelExpr229}}, []modelvalue.Binding{})
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "selected", Expr: modelExpr203}, {Name: "expected", Expr: modelExpr219}}, []modelvalue.Binding{})
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "accepted", nil
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "", nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC01Simulation::UC01SimulationEvidence", []modelvalue.Binding{{Name: "scenario", Expr: modelExpr231}, {Name: "outcome", Expr: modelExpr232}, {Name: "reason", Expr: modelExpr233}}, []modelvalue.Binding{})
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "blocked", nil
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario evidence is for a different revision", nil
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution timed out", nil
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution is unavailable", nil
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agreed simulation did not complete with expected behaviour", nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr253)
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "completed", nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr252, modelExpr254)
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedBehaviourObserved", modelExpr257)
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr256)
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr251, modelExpr255)
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr260)
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr259, modelExpr261)
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr264)
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr263, modelExpr265)
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr272)
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr274)
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr271, modelExpr273)
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr277)
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr279)
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr276, modelExpr278)
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr270, modelExpr275)
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr282)
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr284)
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr281, modelExpr283)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr269, modelExpr280)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr268)
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedRevision", modelExpr286)
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetRevision")
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "left", Expr: modelExpr285}, {Name: "right", Expr: modelExpr287}})
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr267)
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requester")
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "engineer", nil
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr289, modelExpr290)
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scenario")
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRevision")
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executeRequestedSimulation")
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidence", modelExpr296)
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agent", nil
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr299)
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr302)
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr301, modelExpr303)
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr305, modelExpr306)
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr310)
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr309, modelExpr311, modelExpr312)
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr308}, {Name: "unresolvedSelection", Expr: modelExpr313}, {Name: "unresolvedCategories", Expr: modelExpr314}}, []modelvalue.Binding{})
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr316}, {Name: "unresolvedSelection", Expr: modelExpr317}, {Name: "unresolvedCategories", Expr: modelExpr318}}, []modelvalue.Binding{})
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr321)
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr325)
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr324, modelExpr326)
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr323(scope)
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr320, modelExpr322)
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr328)
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr334)
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr333)
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr332, modelExpr335, modelExpr336)
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr340)
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr339)
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr338, modelExpr341, modelExpr342)
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr346)
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr345)
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr344, modelExpr347, modelExpr348)
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr352)
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr351)
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr350, modelExpr353, modelExpr354)
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr358)
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr357)
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr356, modelExpr359, modelExpr360)
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr331, modelExpr337, modelExpr343, modelExpr349, modelExpr355)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr330)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr361}})
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr363}, {Name: "unresolvedSelection", Expr: modelExpr364}, {Name: "unresolvedCategories", Expr: modelExpr365}}, []modelvalue.Binding{})
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr370)
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr369)
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr373)
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr372)
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr376)
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr375)
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr379)
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr378)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr382)
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr381)
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr367}, {Name: "folders", Expr: modelExpr368}, {Name: "modules", Expr: modelExpr371}, {Name: "internalParts", Expr: modelExpr374}, {Name: "interfaces", Expr: modelExpr377}, {Name: "dependencies", Expr: modelExpr380}}, []modelvalue.Binding{})
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr386)
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr385)
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr389)
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr388)
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr393)
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr392)
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr396)
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr395)
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr391, modelExpr394, modelExpr397)
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr401)
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr400)
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr404)
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr403)
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr399, modelExpr402, modelExpr405)
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr409)
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr408)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr412)
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr411)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr407, modelExpr410, modelExpr413)
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr417)
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr416)
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr421)
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr420)
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr423)
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr419, modelExpr422)
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr415, modelExpr418, modelExpr424)
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr428)
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr427)
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr431)
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr430)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr426, modelExpr429, modelExpr432)
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr436)
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr435)
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr439)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr438)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr434, modelExpr437, modelExpr440)
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr444)
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr443)
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr447)
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr446)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr442, modelExpr445, modelExpr448)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr452)
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr451)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr455)
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr454)
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr450, modelExpr453, modelExpr456)
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr460)
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr459)
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr463)
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr462)
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr458, modelExpr461, modelExpr464)
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr384}, {Name: "hasFailure", Expr: modelExpr387}, {Name: "why", Expr: modelExpr390}, {Name: "selection", Expr: modelExpr398}, {Name: "categories", Expr: modelExpr406}, {Name: "correctUse", Expr: modelExpr414}, {Name: "folders", Expr: modelExpr425}, {Name: "modules", Expr: modelExpr433}, {Name: "internalParts", Expr: modelExpr441}, {Name: "interfaces", Expr: modelExpr449}, {Name: "dependencies", Expr: modelExpr457}}, []modelvalue.Binding{})
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr466)
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr468)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr470)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr473)
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr472)
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr475)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr480)
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr482)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr484)
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr490)
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr489)
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr493)
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr492)
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr488, modelExpr491)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr496)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr495)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr487, modelExpr494)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr499)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr498)
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr486, modelExpr497)
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr503)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr502)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr506)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr505)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr501, modelExpr504)
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr509)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr511)
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr513)
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr515)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Lifecycle::CompletedReview", []modelvalue.Binding{{Name: "material", Expr: modelExpr508}, {Name: "missingDesign", Expr: modelExpr510}, {Name: "missingLinks", Expr: modelExpr512}, {Name: "blocker", Expr: modelExpr514}}, []modelvalue.Binding{})
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "boundSelection")
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr520)
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr519)
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr524)
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr523)
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr527)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr526)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr522, modelExpr525, modelExpr528)
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr532)
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr531)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr535)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr534)
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr530, modelExpr533, modelExpr536)
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr540)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr539)
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr543)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "needs", modelExpr542)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr538, modelExpr541, modelExpr544)
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr548)
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr547)
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr551)
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requirements", modelExpr550)
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr546, modelExpr549, modelExpr552)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr556)
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr555)
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr559)
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "constraints", modelExpr558)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr554, modelExpr557, modelExpr560)
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr564)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr563)
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr567)
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr566)
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr562, modelExpr565, modelExpr568)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr570)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr572)
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr574)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasReview", Expr: modelExpr518}, {Name: "architecture", Expr: modelExpr521}, {Name: "interfaces", Expr: modelExpr529}, {Name: "needs", Expr: modelExpr537}, {Name: "requirements", Expr: modelExpr545}, {Name: "constraints", Expr: modelExpr553}, {Name: "establishedLinks", Expr: modelExpr561}, {Name: "reason", Expr: modelExpr569}, {Name: "designGaps", Expr: modelExpr571}, {Name: "linkGaps", Expr: modelExpr573}}, []modelvalue.Binding{})
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasReview", modelExpr576)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr578)
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "designGaps", modelExpr580)
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr583)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr586)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasReview", modelExpr601)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasReview", modelExpr603)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr600, modelExpr602)
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr608)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr610)
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr607, modelExpr609)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr615, modelExpr616)
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr614(scope)
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr612, modelExpr613)
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr606, modelExpr611)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr605)
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr618)
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr620)
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr617}, {Name: "expected", Expr: modelExpr619}})
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr599, modelExpr604)
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr623)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr625)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr622}, {Name: "expected", Expr: modelExpr624}})
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr598, modelExpr621)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "needs", modelExpr628)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "needs", modelExpr630)
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr627}, {Name: "expected", Expr: modelExpr629}})
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr597, modelExpr626)
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requirements", modelExpr633)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requirements", modelExpr635)
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr632}, {Name: "expected", Expr: modelExpr634}})
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr596, modelExpr631)
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "constraints", modelExpr638)
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "constraints", modelExpr640)
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr637}, {Name: "expected", Expr: modelExpr639}})
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr595, modelExpr636)
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr643)
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr645)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr642}, {Name: "expected", Expr: modelExpr644}})
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr594, modelExpr641)
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr648)
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr650)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr647}, {Name: "expected", Expr: modelExpr649}})
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr593, modelExpr646)
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "designGaps", modelExpr653)
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "designGaps", modelExpr655)
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr652}, {Name: "expected", Expr: modelExpr654}})
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr592, modelExpr651)
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "linkGaps", modelExpr658)
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "linkGaps", modelExpr660)
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr657}, {Name: "expected", Expr: modelExpr659}})
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr591, modelExpr656)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr590)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr663)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr661}, {Name: "expected", Expr: modelExpr662}})
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr589, modelExpr664, modelExpr665)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr585, modelExpr587, modelExpr588)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr668)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr667)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr675, modelExpr676)
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr674)
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr673(scope)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr671, modelExpr672)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr670)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedDesign", modelExpr678)
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr681)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr683)
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr680, modelExpr682)
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr677}, {Name: "resolved", Expr: modelExpr679}})
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedLinks", modelExpr686)
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr688)
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr685}, {Name: "resolved", Expr: modelExpr687}})
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr690)
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolved", modelExpr692)
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr695)
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr697)
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC08Lifecycle::ExerciseResult", []modelvalue.Binding{{Name: "reason", Expr: modelExpr694}, {Name: "observations", Expr: modelExpr696}}, []modelvalue.Binding{})
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr702)
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr701)
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr705)
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr704)
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr700, modelExpr703)
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr709)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr708)
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr712)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr711)
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr707, modelExpr710)
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr716)
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr715)
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr719)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr718)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr714, modelExpr717)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr722)
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr721)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr725)
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr724)
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr728)
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr727)
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr732)
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr731)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr736)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr735)
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr734)
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr730, modelExpr733)
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr741)
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr740)
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr739)
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr744)
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr743)
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr738, modelExpr742)
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr749)
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr748)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr747)
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr753)
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr752)
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr751)
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr746, modelExpr750)
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr756)
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr755)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr758)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr761)
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr765)
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr767)
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr769)
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr771)
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr773)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr775)
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr777)
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr780)
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr782)
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr785)
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr787)
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "criteria")
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr791)
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr794)
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr793)
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "criteria", modelExpr796)
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "report")
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr799)
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "available")
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr802}, {Name: "observations", Expr: modelExpr803}, {Name: "cause", Expr: modelExpr804}, {Name: "modelRevision", Expr: modelExpr805}, {Name: "testedBuild", Expr: modelExpr806}}, []modelvalue.Binding{})
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr801)
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr808)
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr812)
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr810, modelExpr811)
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr807}, {Name: "available", Expr: modelExpr809}})
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr814)
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr816)
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr820)
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr818, modelExpr819)
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr822)
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr825)
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "checkId", modelExpr827)
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr829)
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr832)
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr835)
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr834, modelExpr836)
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr831, modelExpr833)
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr839)
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr842)
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr841, modelExpr843)
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr838, modelExpr840)
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr846)
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr849)
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr848, modelExpr850)
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr845, modelExpr847)
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr852)
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolutions", modelExpr854)
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runner", modelExpr856)
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr858)
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr860)
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr864)
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr863)
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr867)
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr869)
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr866, modelExpr868)
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr862, modelExpr865)
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr871, modelExpr872)
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr877)
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr876)
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build unavailable", nil
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build differs from selected build", nil
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr875, modelExpr878, modelExpr879)
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr883)
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr881, modelExpr882)
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr874}, {Name: "available", Expr: modelExpr880}})
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr887)
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelRevision", modelExpr890)
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr892)
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr885}, {Name: "observations", Expr: modelExpr886}, {Name: "cause", Expr: modelExpr888}, {Name: "modelRevision", Expr: modelExpr889}, {Name: "testedBuild", Expr: modelExpr891}}, []modelvalue.Binding{})
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr898)
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr896, modelExpr897)
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr894}, {Name: "available", Expr: modelExpr895}})
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr901)
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr900, modelExpr902)
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr905)
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr904)
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "cause", modelExpr909)
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr911)
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr908}, {Name: "available", Expr: modelExpr910}})
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "selection does not resolve uniquely", nil
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr915)
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr913}, {Name: "available", Expr: modelExpr914}})
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr922)
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "behaviour")
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr921, modelExpr923)
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr926)
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "caseId")
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr925, modelExpr927)
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr920, modelExpr924)
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr919(scope)
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr917, modelExpr918)
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr930)
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr929)
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr933)
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr932)
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr937)
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr936)
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedBehaviour")
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedCase")
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr942)
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "execute")
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr944)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC01Simulation::ExecuteSimulation\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}], \"finals\": [2], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::ExecuteSimulation\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue\"}}, {\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue\"}}]}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"accepted\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::accepted\"}, {\"name\": \"blocked\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::blocked\"}, {\"name\": \"completed\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::completed\"}, {\"name\": \"disposition\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::disposition\"}, {\"name\": \"expectedBehaviourObserved\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::expectedBehaviourObserved\"}, {\"name\": \"failed\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::failed\"}, {\"name\": \"observedRevision\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::observedRevision\"}, {\"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::requested\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::targetRevision\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::timedOut\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::timedOut\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::unavailable\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::unavailable\"}], \"writes\": [{\"name\": \"outcome\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::outcome\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::reason\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runScenario\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"]}], \"scope\": \"SysengUC01Simulation::ExecuteSimulation\"}, \"SysengUC01Simulation::RunEarlySimulation\": {\"attributes\": [{\"name\": \"requester\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 3, \"target\": 5}, {\"source\": 4, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation___4014_pguard\"}, \"source\": 5, \"target\": 0}, {\"else\": true, \"source\": 5, \"target\": 2}], \"finals\": [2], \"initial\": 4, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::RunEarlySimulation\", \"nodes\": [{\"features\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::currentRevision\"}, {\"name\": \"scenario\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::scenario\"}], \"writes\": [{\"local\": true, \"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::requested\"}, {\"name\": \"runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::targetRevision\"}]}, \"id\": 0, \"kind\": \"action usage\", \"name\": \"executeRequestedSimulation\", \"performs\": [\"SysengUC01Simulation::ExecuteSimulation\"], \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executeRequestedSimulation\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}], \"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"reportScenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"clearPrevious\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"engineer\", \"symbol\": \"SysengUC01Drafts::UC01Actor::engineer\"}, {\"name\": \"requester\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::requester\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"requestRoute\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requester\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"currentRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"earlyEvidence\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue\"}}], \"scope\": \"SysengUC01Simulation::RunEarlySimulation\"}, \"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC07VerificationExecutionCases::CheckDesignReviewBlockersAndGaps\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC07VerificationExecutionCases::CheckDesignReviewBlockersAndGaps\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selected\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"], \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__exercise__selected_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC07Workflow::ReviewExistingDesignWorkflow\"], \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedMaterial\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedBlocker\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedDesignGaps\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC07VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC07VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"observedMaterial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedBlocker\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedDesignGaps\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC07VerificationExecutionCases::CheckDesignReviewBlockersAndGaps\"}, \"SysengUC07VerificationExecutionCases::CheckStandaloneDesignReviewMaterial\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC07VerificationExecutionCases::CheckStandaloneDesignReviewMaterial\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selected\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"], \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__exercise__selected_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC07Workflow::ReviewExistingDesignWorkflow\"], \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedMaterial\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedBlocker\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedDesignGaps\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC07VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC07VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC07VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"observedMaterial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedBlocker\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedDesignGaps\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC07VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC07VerificationExecutionCases::CheckStandaloneDesignReviewMaterial\"}, \"SysengUC07Workflow::ReviewExistingDesignWorkflow\": {\"attributes\": [{\"name\": \"missingDesign\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"missingLinks\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [4, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readSelection\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::readSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportBlocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"material\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::resolved\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveMaterial\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"missingDesign\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"missingLinks\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"architecture\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::architecture\"}, {\"name\": \"establishedLinks\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::establishedLinks\"}, {\"name\": \"expectedDesign\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedDesign\"}, {\"name\": \"expectedLinks\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedLinks\"}, {\"name\": \"interfaces\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::interfaces\"}, {\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"missingDesign\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingDesign\"}, {\"name\": \"missingLinks\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingLinks\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"identifyGaps\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"presentReview\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::presentReview\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"direction\": \"out\", \"name\": \"material\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::ReviewMaterial\"]}, {\"direction\": \"out\", \"name\": \"missingDesign\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"missingLinks\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\"}, \"SysengUC08Exercise::CheckExercisePrerequisite\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\"}, \"SysengUC08Exercise::CheckScenarioStart\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckScenarioStart\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckScenarioStart\"}, \"SysengUC08Exercise::ExecuteScenario\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"stopCause\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ExecuteScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observed\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}, {\"direction\": \"out\", \"name\": \"stopCause\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ExecuteScenario\"}, \"SysengUC08Exercise::ResolveScenario\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"resolvedScenario\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ResolveScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"resolvedScenario\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ResolveScenario\"}, \"SysengUC08Workflow::ExerciseScenarioWorkflow\": {\"attributes\": [{\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard\"}, \"source\": 10, \"target\": 13}, {\"else\": true, \"source\": 10, \"target\": 11}, {\"source\": 11, \"target\": 12}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard\"}, \"source\": 14, \"target\": 17}, {\"else\": true, \"source\": 14, \"target\": 15}, {\"source\": 15, \"target\": 16}, {\"source\": 17, \"target\": 18}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard\"}, \"source\": 18, \"target\": 19}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard\"}, \"source\": 18, \"target\": 21}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard\"}, \"source\": 18, \"target\": 23}, {\"source\": 19, \"target\": 20}, {\"source\": 21, \"target\": 22}, {\"source\": 23, \"target\": 24}], \"finals\": [4, 8, 12, 16, 20, 22, 24], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"performs\": [\"SysengUC08Exercise::CheckExercisePrerequisite\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection::selection\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"performs\": [\"SysengUC08Exercise::ResolveScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::selection\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}]}, \"id\": 10, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 11, \"kind\": \"action usage\", \"name\": \"reportMissingInput\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\"}, {\"footprint\": {}, \"id\": 12, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::selection\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"checkStartBehaviour\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"behaviourRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reportMissingBehaviour\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\"}, {\"footprint\": {}, \"id\": 16, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::selection\"}]}, \"id\": 17, \"kind\": \"action usage\", \"name\": \"runScenario\", \"performs\": [\"SysengUC08Exercise::ExecuteScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}]}, \"id\": 18, \"kind\": \"decision\", \"name\": \"runRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 19, \"kind\": \"action usage\", \"name\": \"reportLaunchFailure\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\"}, {\"footprint\": {}, \"id\": 20, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}]}, \"id\": 21, \"kind\": \"action usage\", \"name\": \"returnCompleted\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\"}, {\"footprint\": {}, \"id\": 22, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 23, \"kind\": \"action usage\", \"name\": \"reportInterruption\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\"}, {\"footprint\": {}, \"id\": 24, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observations\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\"}, \"SysengUC10Assessment::AssessExecution\": {\"attributes\": [{\"name\": \"criteria\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Assessment::AssessExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__collect___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"collect\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___403_pvalue\"}}], \"features\": [{\"direction\": \"in\", \"name\": \"selectedCriteria\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"execution\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__execution_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"criteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::criteria\"}, {\"name\": \"determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Assessment::AssessExecution::determination\"}, {\"local\": true, \"name\": \"execution\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::execution\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Assessment::AssessExecution::reason\"}, {\"local\": true, \"name\": \"selectedCriteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::selectedCriteria\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"out\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC10Assessment::AssessExecution\"}, \"SysengUC10Execution::ExecuteSelectedCheck\": {\"attributes\": [{\"name\": \"prior\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck___408_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"launch\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportNoStart\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"checkId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"functions\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"buildId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"buildId\"}, {\"name\": \"checkId\"}, {\"name\": \"functions\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"buildId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::buildId\"}, {\"local\": true, \"name\": \"checkId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::checkId\"}, {\"local\": true, \"name\": \"functions\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::functions\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"startCheck\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"criteria\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"criteria\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::criteria\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::runner\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"evaluate\", \"performs\": [\"SysengUC10Assessment::AssessExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue\"}}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"reason\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue\"}}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"determination\"}, {\"name\": \"ended\"}, {\"name\": \"evaluate\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"determination\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::determination\"}, {\"local\": true, \"name\": \"ended\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::ended\"}, {\"local\": true, \"name\": \"priorObservations\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::priorObservations\"}, {\"local\": true, \"name\": \"reason\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::reason\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::target\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"report\", \"performs\": [\"SysengUC10Report::ReportEndedExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"report\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"finish\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"in\", \"name\": \"prior\", \"optional\": true, \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\"}, \"SysengUC10Report::ReportEndedExecution\": {\"attributes\": [{\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"priorObservations\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4010_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4016_pguard\"}, \"source\": 4, \"target\": 5}, {\"else\": true, \"source\": 4, \"target\": 7}, {\"source\": 5, \"target\": 6}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 6, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Report::ReportEndedExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"buildId\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"attribution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportAttribution\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {\"reads\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"inconclusive\", \"symbol\": \"SysengUC10Evidence::VerificationVerdict::inconclusive\"}]}, \"id\": 4, \"kind\": \"decision\", \"name\": \"criterionResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reason\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportInsufficient\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"modelRevision\"}, {\"name\": \"observations\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportConclusive\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"in\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Report::ReportEndedExecution\"}, \"SysengUC10Resolution::ResolveSelection\": {\"attributes\": [{\"name\": \"behaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"caseId\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4012_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4020_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Resolution::ResolveSelection\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"behaviour\"}, {\"name\": \"behaviour\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::behaviour\"}, {\"name\": \"candidate\"}, {\"name\": \"caseId\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::caseId\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::resolutions\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"countRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnresolved\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"inspectTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::inspectTarget\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"target\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"availability\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"cause\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::selected\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Resolution::ResolveSelection\"}, \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\": {\"attributes\": [{\"name\": \"selectedBehaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"selectedCase\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::resolutions\"}, {\"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedBehaviour\"}, {\"name\": \"selectedCase\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedCase\"}], \"writes\": [{\"local\": true, \"name\": \"behaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::behaviour\"}, {\"local\": true, \"name\": \"caseId\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::caseId\"}, {\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::resolutions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC10Resolution::ResolveSelection\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue\"}}, {\"direction\": \"in\", \"name\": \"prior\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"name\": \"observations\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::runner\"}, {\"name\": \"selected\"}, {\"name\": \"target\"}], \"writes\": [{\"local\": true, \"name\": \"prior\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::prior\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::runner\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::target\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"execute\", \"performs\": [\"SysengUC10Execution::ExecuteSelectedCheck\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"execute\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnReply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\": {\"attributes\": [{\"name\": \"boundSelection\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Lifecycle::CompletedReview\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::present\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__present_pguard\"}, \"name\": \"present\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::blockReview\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard\"}, \"name\": \"blockReview\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"], \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"boundSelection\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::boundSelection\"}], \"writes\": [{\"local\": true, \"name\": \"selected\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run::selected\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC07Workflow::ReviewExistingDesignWorkflow\"], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"blocker\"}, {\"name\": \"material\"}, {\"name\": \"missingDesign\"}, {\"name\": \"missingLinks\"}, {\"name\": \"run\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"reviewing\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"reviewPresented\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewPresented\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blockerReported\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::blockerReported\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\": {\"attributes\": [{\"name\": \"invocation\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Lifecycle::VerificationInvocation\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::pass\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard\"}, \"name\": \"pass\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::fail\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard\"}, \"name\": \"fail\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::concludeInconclusive\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard\"}, \"name\": \"concludeInconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::behaviour\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::caseId\"}, {\"name\": \"invocation\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::invocation\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::resolutions\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::runner\"}], \"writes\": [{\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::resolutions\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::runner\"}, {\"local\": true, \"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedBehaviour\"}, {\"local\": true, \"name\": \"selectedCase\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedCase\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}, \"own\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"verifying\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"passed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::passed\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"failed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::failed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"inconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::inconclusive\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submitted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Lifecycle::ExerciseResult\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::rejectStart\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard\"}, \"name\": \"rejectStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::finishExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard\"}, \"name\": \"finishExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interruptExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard\"}, \"name\": \"interruptExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submitted\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC08Workflow::ExerciseScenarioWorkflow\"], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"observations\"}, {\"name\": \"reason\"}, {\"name\": \"run\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"blockedBeforeStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::blockedBeforeStart\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"completed\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::completed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"interrupted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interrupted\"}]}}, \"providers\": [\"SysengUC08Exercise::CheckExercisePrerequisite\", \"SysengUC08Exercise::CheckScenarioStart\", \"SysengUC08Exercise::ExecuteScenario\", \"SysengUC08Exercise::ResolveScenario\"], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC0701(t *testing.T) {
	program, err := verificationProgram()
	if err != nil {
		t.Fatal(err)
	}
	var receiver *struct {
		Field, Type, Member, MemberType, Machine string
		Sites                                    []string
	}
	if err := json.Unmarshal([]byte("null"), &receiver); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct{ name, expression, expected, trace string }{
		{"complete", "Stage9UC07Fixtures__complete_pvalue", "{\"captureComplete\": true, \"observedBlocker\": [], \"observedDesignGaps\": [], \"observedMaterial\": true, \"observedReply\": {\"$record\": true}, \"verdict\": \"pass\"}", "null"}, {"otherModel", "Stage9UC07Fixtures__otherModel_pvalue", "{\"captureComplete\": true, \"observedBlocker\": [], \"observedDesignGaps\": [], \"observedMaterial\": true, \"observedReply\": {\"$record\": true}, \"verdict\": \"pass\"}", "null"}, {"emptyWithoutExpectations", "Stage9UC07Fixtures__emptyWithoutExpectations_pvalue", "{\"captureComplete\": true, \"observedBlocker\": [], \"observedDesignGaps\": [], \"observedMaterial\": true, \"observedReply\": {\"$record\": true}, \"verdict\": \"pass\"}", "null"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			input, err := modelExpressions[sample.expression](modelvalue.Slots{})
			if err != nil {
				t.Fatal(err)
			}
			slots := modelvalue.Slots{"example": input}
			providers := modelruntime.Providers{}
			ctx := context.Background()
			if receiver != nil {
				instance, err := program.NewMachine(receiver.Machine, nil, nil)
				if err != nil {
					t.Fatal(err)
				}
				snapshot, err := instance.Start(ctx)
				if err != nil {
					t.Fatal(err)
				}
				subject := func(current modelruntime.Snapshot) modelvalue.Record {
					return modelvalue.Record{Type: receiver.Type, Fields: modelvalue.Slots{
						receiver.Member: modelvalue.Record{Type: receiver.MemberType, Fields: current.Slots},
					}}
				}
				slots[receiver.Field] = subject(snapshot)
				for _, site := range receiver.Sites {
					providers[site] = func(ctx context.Context, supplied modelvalue.Slots) (modelvalue.Slots, error) {
						message := supplied["message"]
						if sequence, ok := message.(modelvalue.Sequence); ok {
							switch len(sequence) {
							case 0:
								message = nil
							case 1:
								message = sequence[0]
							default:
								return nil, fmt.Errorf("controlled receiver requires one message")
							}
						}
						current := instance.Snapshot()
						if message != nil {
							record, ok := message.(modelvalue.Record)
							if !ok {
								return nil, fmt.Errorf("controlled receiver expected a record, got %T", message)
							}
							var err error
							current, err = instance.Send(ctx, modelruntime.Event{Type: record.Type, Payload: record})
							if err != nil {
								return nil, err
							}
						}
						return modelvalue.Slots{"receiver": subject(current)}, nil
					}
				}
			}
			result, err := program.Run(ctx, "SysengUC07VerificationExecutionCases::CheckStandaloneDesignReviewMaterial", slots, providers)
			if err != nil {
				t.Fatalf("%v, trace %v", err, result.Trace)
			}
			var trace *struct{ Events, Steps []string }
			if err := json.Unmarshal([]byte(sample.trace), &trace); err != nil {
				t.Fatal(err)
			}
			if trace != nil {
				var steps []string
				for _, event := range result.Trace {
					if event.Kind != "action" {
						continue
					}
					name := event.Name
					if separator := strings.LastIndex(name, "::"); separator >= 0 {
						name = name[separator+2:]
					}
					if slices.Contains(trace.Events, name) {
						steps = append(steps, name)
					}
				}
				if !slices.Equal(steps, trace.Steps) {
					t.Errorf("action trace %v, want %v", steps, trace.Steps)
				}
			}
			var expected map[string]json.RawMessage
			if err := json.Unmarshal([]byte(sample.expected), &expected); err != nil {
				t.Fatal(err)
			}
			for slot, want := range expected {
				raw := result.Slots[slot]
				if string(want) == `{"$record": true}` {
					if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 {
						raw = sequence[0]
					}
					if _, ok := raw.(modelvalue.Record); !ok {
						t.Errorf("%s got %T, want modeled record", slot, raw)
					}
					continue
				}
				if raw == nil && string(want) == "[]" {
					raw = modelvalue.Sequence{}
				}
				if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 && want[0] != '[' {
					raw = sequence[0]
				}
				if raw != nil && want[0] == '[' {
					if _, ok := raw.(modelvalue.Sequence); !ok {
						raw = modelvalue.Sequence{raw}
					}
				}
				got, err := json.Marshal(raw)
				if err != nil {
					t.Fatal(err)
				}
				var canonical bytes.Buffer
				if err := json.Compact(&canonical, want); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, canonical.Bytes()) {
					t.Errorf("%s got %s, want %s", slot, got, &canonical)
				}
			}
		})
	}
}
