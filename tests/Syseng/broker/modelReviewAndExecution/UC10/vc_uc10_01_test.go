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
	"Stage9UC10LaunchFixtures__earlyLaunch_pvalue":                                                                           modelExpr0,
	"Stage9UC10LaunchFixtures__failingLaunch_pvalue":                                                                         modelExpr69,
	"Stage9UC10LaunchFixtures__successfulLaunch_pvalue":                                                                      modelExpr138,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue":                                                      modelExpr207,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0":                                     modelExpr211,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue":                                          modelExpr212,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0":                                     modelExpr213,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue":                                          modelExpr214,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0":                         modelExpr215,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue":                              modelExpr216,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0":                         modelExpr217,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue":                              modelExpr218,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0":             modelExpr219,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue":                  modelExpr220,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0":             modelExpr221,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue":                  modelExpr222,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0": modelExpr223,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue":      modelExpr224,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0": modelExpr225,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue":      modelExpr226,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition":              modelExpr227,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition":                          modelExpr235,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition":                                      modelExpr239,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition":                                                  modelExpr243,
	"SysengUC01Simulation__RunEarlySimulation___4014_pguard":                                                                 modelExpr265,
	"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue":                                                   modelExpr268,
	"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue":                                                         modelExpr269,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue":                                 modelExpr270,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue":                            modelExpr271,
	"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue":                                                  modelExpr272,
	"SysengUC01Simulation__RunEarlySimulation__requester_pvalue":                                                             modelExpr274,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                   modelExpr275,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                   modelExpr277,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                   modelExpr281,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                   modelExpr284,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                  modelExpr292,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                  modelExpr296,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                    modelExpr304,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                   modelExpr306,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                   modelExpr339,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                    modelExpr343,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                            modelExpr360,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                     modelExpr442,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                      modelExpr444,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                    modelExpr446,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                   modelExpr448,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                             modelExpr451,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                               modelExpr453,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                     modelExpr454,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                                modelExpr455,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                             modelExpr456,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                             modelExpr458,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                     modelExpr460,
	"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard":                                                              modelExpr462,
	"SysengUC07Lifecycle__ReviewInvocation__present_pguard":                                                                  modelExpr477,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue":                             modelExpr484,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue":                                 modelExpr493,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard":                                                         modelExpr494,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue":                                            modelExpr497,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue":                                            modelExpr512,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue":                                           modelExpr517,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue":                                         modelExpr519,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                 modelExpr521,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":                      modelExpr526,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard":                                                modelExpr527,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard":                                             modelExpr534,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard":                                                   modelExpr541,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard":                                                             modelExpr548,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard":                                                             modelExpr551,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard":                                                             modelExpr554,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard":                                                             modelExpr557,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard":                                                             modelExpr565,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard":                                                             modelExpr573,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard":                                                              modelExpr582,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue":                                             modelExpr585,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue":                                            modelExpr587,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue":                                     modelExpr588,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue":                                    modelExpr590,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue":                                              modelExpr591,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue":                                          modelExpr592,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue":                                          modelExpr594,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue":                                         modelExpr596,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue":                                      modelExpr598,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue":                                          modelExpr600,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue":                                             modelExpr602,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue":                                            modelExpr604,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue":                                       modelExpr606,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue":                                             modelExpr607,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue":                                             modelExpr609,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue":                                            modelExpr611,
	"SysengUC10Assessment__AssessExecution__assess___402_pvalue":                                                             modelExpr612,
	"SysengUC10Assessment__AssessExecution__assess___403_pvalue":                                                             modelExpr614,
	"SysengUC10Assessment__AssessExecution__assess__execution_pvalue":                                                        modelExpr616,
	"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue":                                                 modelExpr617,
	"SysengUC10Assessment__AssessExecution__collect___400_pvalue":                                                            modelExpr618,
	"SysengUC10Execution__ExecuteSelectedCheck___408_pguard":                                                                 modelExpr620,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue":                                                   modelExpr623,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue":                                                     modelExpr625,
	"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue":                                                         modelExpr626,
	"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue":                                                  modelExpr628,
	"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue":                                                modelExpr641,
	"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue":                                                        modelExpr643,
	"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue":                                            modelExpr645,
	"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue":                                                       modelExpr649,
	"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue":                                                       modelExpr651,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue":                                                  modelExpr652,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue":                                                  modelExpr654,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue":                                                modelExpr656,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__beginScope___400_pvalue":             modelExpr658,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__resolutions_pvalue":        modelExpr659,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__runner_pvalue":             modelExpr662,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedBehaviour_pvalue":  modelExpr665,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedCase_pvalue":       modelExpr668,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___400_pvalue":                modelExpr671,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___401_pvalue":                modelExpr675,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___402_pvalue":                modelExpr679,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___403_pvalue":                modelExpr683,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___404_pvalue":                modelExpr688,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__verdict_pvalue":                      modelExpr689,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard":                                         modelExpr727,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard":                                                         modelExpr734,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard":                                                         modelExpr741,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue":                 modelExpr748,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue":                  modelExpr750,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue":                       modelExpr752,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue":            modelExpr754,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue":                 modelExpr756,
	"SysengUC10Report__ReportEndedExecution___4010_pguard":                                                                   modelExpr758,
	"SysengUC10Report__ReportEndedExecution___4016_pguard":                                                                   modelExpr767,
	"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue":                                                 modelExpr770,
	"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue":                                                  modelExpr781,
	"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue":                                                modelExpr790,
	"SysengUC10Resolution__ResolveSelection___4012_pguard":                                                                   modelExpr796,
	"SysengUC10Resolution__ResolveSelection___4020_pguard":                                                                   modelExpr800,
	"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue":                                                      modelExpr803,
	"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue":                                                     modelExpr804,
	"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue":                                                  modelExpr809,
	"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue":                                                           modelExpr813,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard":                                                        modelExpr825,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue":                                               modelExpr828,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue":                                              modelExpr831,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue":                                              modelExpr832,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue":                                          modelExpr835,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue":                                             modelExpr836,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue":                                        modelExpr837,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue":                                          modelExpr838,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue":                                            modelExpr840,
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour7", nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case7", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour7", nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr10}, {Name: "modelRevision", Expr: modelExpr11}, {Name: "criteria", Expr: modelExpr12}, {Name: "checkId", Expr: modelExpr13}, {Name: "functions", Expr: modelExpr14}, {Name: "buildId", Expr: modelExpr15}}, []modelvalue.Binding{})
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other observations", nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr7}, {Name: "caseId", Expr: modelExpr8}, {Name: "target", Expr: modelExpr9}, {Name: "cause", Expr: modelExpr16}, {Name: "observations", Expr: modelExpr17}}, []modelvalue.Binding{})
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-behaviour", nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case7", nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr22}, {Name: "modelRevision", Expr: modelExpr23}, {Name: "criteria", Expr: modelExpr24}, {Name: "checkId", Expr: modelExpr25}, {Name: "functions", Expr: modelExpr26}, {Name: "buildId", Expr: modelExpr27}}, []modelvalue.Binding{})
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other behaviour observations", nil
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr19}, {Name: "caseId", Expr: modelExpr20}, {Name: "target", Expr: modelExpr21}, {Name: "cause", Expr: modelExpr28}, {Name: "observations", Expr: modelExpr29}}, []modelvalue.Binding{})
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour7", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case7", nil
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case7", nil
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision7", nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria7", nil
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check7", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary7", nil
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper7", nil
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr39, modelExpr40)
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build7", nil
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr34}, {Name: "modelRevision", Expr: modelExpr35}, {Name: "criteria", Expr: modelExpr36}, {Name: "checkId", Expr: modelExpr37}, {Name: "functions", Expr: modelExpr38}, {Name: "buildId", Expr: modelExpr41}}, []modelvalue.Binding{})
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "resolve 7", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr31}, {Name: "caseId", Expr: modelExpr32}, {Name: "target", Expr: modelExpr33}, {Name: "cause", Expr: modelExpr42}, {Name: "observations", Expr: modelExpr43}}, []modelvalue.Binding{})
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr6, modelExpr18, modelExpr30)
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "launch 7", nil
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build7", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "early", nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 7", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 7", nil
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr51, modelExpr52)
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::EndedExecution", []modelvalue.Binding{{Name: "actualBuild", Expr: modelExpr48}, {Name: "termination", Expr: modelExpr49}, {Name: "observations", Expr: modelExpr50}}, []modelvalue.Binding{})
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::RunnerEvidence", []modelvalue.Binding{{Name: "launchCause", Expr: modelExpr45}, {Name: "launchObservations", Expr: modelExpr46}, {Name: "ended", Expr: modelExpr47}, {Name: "determination", Expr: modelExpr53}, {Name: "reason", Expr: modelExpr54}}, []modelvalue.Binding{})
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 7", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 7", nil
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr58, modelExpr59)
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision7", nil
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build7", nil
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "replyVerdict", Expr: modelExpr56}, {Name: "observations", Expr: modelExpr57}, {Name: "cause", Expr: modelExpr60}, {Name: "modelRevision", Expr: modelExpr61}, {Name: "testedBuild", Expr: modelExpr62}}, []modelvalue.Binding{})
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selectedBehaviour", Expr: modelExpr3}, {Name: "selectedCase", Expr: modelExpr4}, {Name: "resolutions", Expr: modelExpr5}, {Name: "runner", Expr: modelExpr44}, {Name: "expected", Expr: modelExpr55}}, []modelvalue.Binding{})
}

var modelConstant0 = modelvalue.Constant(modelExpr2)

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant0(scope)
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check7", nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary7", nil
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper7", nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr65, modelExpr66)
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build7", nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria7", nil
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10LaunchVerificationExecution::LaunchExample", []modelvalue.Binding{{Name: "input", Expr: modelExpr1}, {Name: "check", Expr: modelExpr63}, {Name: "functions", Expr: modelExpr64}, {Name: "build", Expr: modelExpr67}, {Name: "criteria", Expr: modelExpr68}}, []modelvalue.Binding{})
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour6", nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case6", nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour6", nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr80(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr81(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr79}, {Name: "modelRevision", Expr: modelExpr80}, {Name: "criteria", Expr: modelExpr81}, {Name: "checkId", Expr: modelExpr82}, {Name: "functions", Expr: modelExpr83}, {Name: "buildId", Expr: modelExpr84}}, []modelvalue.Binding{})
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other observations", nil
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr76}, {Name: "caseId", Expr: modelExpr77}, {Name: "target", Expr: modelExpr78}, {Name: "cause", Expr: modelExpr85}, {Name: "observations", Expr: modelExpr86}}, []modelvalue.Binding{})
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-behaviour", nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case6", nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr91}, {Name: "modelRevision", Expr: modelExpr92}, {Name: "criteria", Expr: modelExpr93}, {Name: "checkId", Expr: modelExpr94}, {Name: "functions", Expr: modelExpr95}, {Name: "buildId", Expr: modelExpr96}}, []modelvalue.Binding{})
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other behaviour observations", nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr88}, {Name: "caseId", Expr: modelExpr89}, {Name: "target", Expr: modelExpr90}, {Name: "cause", Expr: modelExpr97}, {Name: "observations", Expr: modelExpr98}}, []modelvalue.Binding{})
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour6", nil
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case6", nil
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case6", nil
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision6", nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria6", nil
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check6", nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary6", nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper6", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr108, modelExpr109)
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build6", nil
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr103}, {Name: "modelRevision", Expr: modelExpr104}, {Name: "criteria", Expr: modelExpr105}, {Name: "checkId", Expr: modelExpr106}, {Name: "functions", Expr: modelExpr107}, {Name: "buildId", Expr: modelExpr110}}, []modelvalue.Binding{})
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "resolve 6", nil
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr100}, {Name: "caseId", Expr: modelExpr101}, {Name: "target", Expr: modelExpr102}, {Name: "cause", Expr: modelExpr111}, {Name: "observations", Expr: modelExpr112}}, []modelvalue.Binding{})
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr75, modelExpr87, modelExpr99)
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "launch 6", nil
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build6", nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "normal", nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 6", nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 6", nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr120, modelExpr121)
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::EndedExecution", []modelvalue.Binding{{Name: "actualBuild", Expr: modelExpr117}, {Name: "termination", Expr: modelExpr118}, {Name: "observations", Expr: modelExpr119}}, []modelvalue.Binding{})
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::RunnerEvidence", []modelvalue.Binding{{Name: "launchCause", Expr: modelExpr114}, {Name: "launchObservations", Expr: modelExpr115}, {Name: "ended", Expr: modelExpr116}, {Name: "determination", Expr: modelExpr122}, {Name: "reason", Expr: modelExpr123}}, []modelvalue.Binding{})
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 6", nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 6", nil
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr127, modelExpr128)
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision6", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build6", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "replyVerdict", Expr: modelExpr125}, {Name: "observations", Expr: modelExpr126}, {Name: "cause", Expr: modelExpr129}, {Name: "modelRevision", Expr: modelExpr130}, {Name: "testedBuild", Expr: modelExpr131}}, []modelvalue.Binding{})
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selectedBehaviour", Expr: modelExpr72}, {Name: "selectedCase", Expr: modelExpr73}, {Name: "resolutions", Expr: modelExpr74}, {Name: "runner", Expr: modelExpr113}, {Name: "expected", Expr: modelExpr124}}, []modelvalue.Binding{})
}

var modelConstant1 = modelvalue.Constant(modelExpr71)

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant1(scope)
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check6", nil
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary6", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper6", nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr134, modelExpr135)
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build6", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria6", nil
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10LaunchVerificationExecution::LaunchExample", []modelvalue.Binding{{Name: "input", Expr: modelExpr70}, {Name: "check", Expr: modelExpr132}, {Name: "functions", Expr: modelExpr133}, {Name: "build", Expr: modelExpr136}, {Name: "criteria", Expr: modelExpr137}}, []modelvalue.Binding{})
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour5", nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case5", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour5", nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr148}, {Name: "modelRevision", Expr: modelExpr149}, {Name: "criteria", Expr: modelExpr150}, {Name: "checkId", Expr: modelExpr151}, {Name: "functions", Expr: modelExpr152}, {Name: "buildId", Expr: modelExpr153}}, []modelvalue.Binding{})
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other observations", nil
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr145}, {Name: "caseId", Expr: modelExpr146}, {Name: "target", Expr: modelExpr147}, {Name: "cause", Expr: modelExpr154}, {Name: "observations", Expr: modelExpr155}}, []modelvalue.Binding{})
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-behaviour", nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case5", nil
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-case", nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-revision", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-criteria", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-check", nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-function", nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other-build", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr160}, {Name: "modelRevision", Expr: modelExpr161}, {Name: "criteria", Expr: modelExpr162}, {Name: "checkId", Expr: modelExpr163}, {Name: "functions", Expr: modelExpr164}, {Name: "buildId", Expr: modelExpr165}}, []modelvalue.Binding{})
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other behaviour observations", nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr157}, {Name: "caseId", Expr: modelExpr158}, {Name: "target", Expr: modelExpr159}, {Name: "cause", Expr: modelExpr166}, {Name: "observations", Expr: modelExpr167}}, []modelvalue.Binding{})
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour5", nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case5", nil
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "case5", nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision5", nil
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria5", nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check5", nil
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary5", nil
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper5", nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr177, modelExpr178)
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build5", nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationTarget", []modelvalue.Binding{{Name: "caseId", Expr: modelExpr172}, {Name: "modelRevision", Expr: modelExpr173}, {Name: "criteria", Expr: modelExpr174}, {Name: "checkId", Expr: modelExpr175}, {Name: "functions", Expr: modelExpr176}, {Name: "buildId", Expr: modelExpr179}}, []modelvalue.Binding{})
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "resolve 5", nil
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::ResolutionEvidence", []modelvalue.Binding{{Name: "behaviour", Expr: modelExpr169}, {Name: "caseId", Expr: modelExpr170}, {Name: "target", Expr: modelExpr171}, {Name: "cause", Expr: modelExpr180}, {Name: "observations", Expr: modelExpr181}}, []modelvalue.Binding{})
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr144, modelExpr156, modelExpr168)
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "launch 5", nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build5", nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "normal", nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 5", nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 5", nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr189, modelExpr190)
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::EndedExecution", []modelvalue.Binding{{Name: "actualBuild", Expr: modelExpr186}, {Name: "termination", Expr: modelExpr187}, {Name: "observations", Expr: modelExpr188}}, []modelvalue.Binding{})
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Attempt::RunnerEvidence", []modelvalue.Binding{{Name: "launchCause", Expr: modelExpr183}, {Name: "launchObservations", Expr: modelExpr184}, {Name: "ended", Expr: modelExpr185}, {Name: "determination", Expr: modelExpr191}, {Name: "reason", Expr: modelExpr192}}, []modelvalue.Binding{})
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "behaviour 5", nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "output 5", nil
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr196, modelExpr197)
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "revision5", nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build5", nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "replyVerdict", Expr: modelExpr194}, {Name: "observations", Expr: modelExpr195}, {Name: "cause", Expr: modelExpr198}, {Name: "modelRevision", Expr: modelExpr199}, {Name: "testedBuild", Expr: modelExpr200}}, []modelvalue.Binding{})
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selectedBehaviour", Expr: modelExpr141}, {Name: "selectedCase", Expr: modelExpr142}, {Name: "resolutions", Expr: modelExpr143}, {Name: "runner", Expr: modelExpr182}, {Name: "expected", Expr: modelExpr193}}, []modelvalue.Binding{})
}

var modelConstant2 = modelvalue.Constant(modelExpr140)

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant2(scope)
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "check5", nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "primary5", nil
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "helper5", nil
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr203, modelExpr204)
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "build5", nil
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "criteria5", nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10LaunchVerificationExecution::LaunchExample", []modelvalue.Binding{{Name: "input", Expr: modelExpr139}, {Name: "check", Expr: modelExpr201}, {Name: "functions", Expr: modelExpr202}, {Name: "build", Expr: modelExpr205}, {Name: "criteria", Expr: modelExpr206}}, []modelvalue.Binding{})
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "accepted", nil
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "", nil
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC01Simulation::UC01SimulationEvidence", []modelvalue.Binding{{Name: "scenario", Expr: modelExpr208}, {Name: "outcome", Expr: modelExpr209}, {Name: "reason", Expr: modelExpr210}}, []modelvalue.Binding{})
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "blocked", nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario evidence is for a different revision", nil
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution timed out", nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution is unavailable", nil
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agreed simulation did not complete with expected behaviour", nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr230)
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "completed", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr229, modelExpr231)
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedBehaviourObserved", modelExpr234)
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr233)
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr228, modelExpr232)
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr237)
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr236, modelExpr238)
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr241)
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr240, modelExpr242)
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr249)
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr251)
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr248, modelExpr250)
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr254)
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr256)
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr253, modelExpr255)
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr247, modelExpr252)
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr259)
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr261)
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr258, modelExpr260)
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr246, modelExpr257)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr245)
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedRevision", modelExpr263)
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetRevision")
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "left", Expr: modelExpr262}, {Name: "right", Expr: modelExpr264}})
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr244)
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requester")
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "engineer", nil
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr266, modelExpr267)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scenario")
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRevision")
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executeRequestedSimulation")
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidence", modelExpr273)
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agent", nil
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr276)
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr279)
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr278, modelExpr280)
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr282, modelExpr283)
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr287)
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr286, modelExpr288, modelExpr289)
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr285}, {Name: "unresolvedSelection", Expr: modelExpr290}, {Name: "unresolvedCategories", Expr: modelExpr291}}, []modelvalue.Binding{})
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr293}, {Name: "unresolvedSelection", Expr: modelExpr294}, {Name: "unresolvedCategories", Expr: modelExpr295}}, []modelvalue.Binding{})
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr298)
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr302)
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr301, modelExpr303)
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr300(scope)
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr297, modelExpr299)
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr305)
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr311)
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr310)
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr309, modelExpr312, modelExpr313)
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr317)
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr316)
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr315, modelExpr318, modelExpr319)
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr323)
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr322)
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr321, modelExpr324, modelExpr325)
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr329)
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr328)
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr327, modelExpr330, modelExpr331)
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr335)
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr334)
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr333, modelExpr336, modelExpr337)
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr308, modelExpr314, modelExpr320, modelExpr326, modelExpr332)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr307)
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr338}})
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr340}, {Name: "unresolvedSelection", Expr: modelExpr341}, {Name: "unresolvedCategories", Expr: modelExpr342}}, []modelvalue.Binding{})
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr347)
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr346)
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr350)
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr349)
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr353)
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr352)
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr356)
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr355)
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr359)
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr358)
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr344}, {Name: "folders", Expr: modelExpr345}, {Name: "modules", Expr: modelExpr348}, {Name: "internalParts", Expr: modelExpr351}, {Name: "interfaces", Expr: modelExpr354}, {Name: "dependencies", Expr: modelExpr357}}, []modelvalue.Binding{})
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr363)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr362)
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr366)
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr365)
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr370)
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr369)
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr373)
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr372)
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr368, modelExpr371, modelExpr374)
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr378)
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr377)
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr381)
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr380)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr376, modelExpr379, modelExpr382)
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr386)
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
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr388)
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr384, modelExpr387, modelExpr390)
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr394)
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr393)
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr398)
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr397)
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr400)
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr396, modelExpr399)
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr392, modelExpr395, modelExpr401)
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr405)
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr404)
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr408)
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr407)
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr403, modelExpr406, modelExpr409)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr413)
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr412)
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr416)
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr415)
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr411, modelExpr414, modelExpr417)
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr421)
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr420)
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr424)
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr423)
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr419, modelExpr422, modelExpr425)
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr429)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr428)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr432)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr431)
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr427, modelExpr430, modelExpr433)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr437)
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr436)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr440)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr439)
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr435, modelExpr438, modelExpr441)
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr361}, {Name: "hasFailure", Expr: modelExpr364}, {Name: "why", Expr: modelExpr367}, {Name: "selection", Expr: modelExpr375}, {Name: "categories", Expr: modelExpr383}, {Name: "correctUse", Expr: modelExpr391}, {Name: "folders", Expr: modelExpr402}, {Name: "modules", Expr: modelExpr410}, {Name: "internalParts", Expr: modelExpr418}, {Name: "interfaces", Expr: modelExpr426}, {Name: "dependencies", Expr: modelExpr434}}, []modelvalue.Binding{})
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr443)
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr445)
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr447)
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr450)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr449)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr452)
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr457)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr459)
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr461)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr467)
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr466)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr470)
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr469)
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr465, modelExpr468)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr473)
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr472)
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr464, modelExpr471)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr476)
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr475)
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr463, modelExpr474)
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr480)
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr479)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr483)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr482)
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr478, modelExpr481)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr486)
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr488)
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr490)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr492)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Lifecycle::CompletedReview", []modelvalue.Binding{{Name: "material", Expr: modelExpr485}, {Name: "missingDesign", Expr: modelExpr487}, {Name: "missingLinks", Expr: modelExpr489}, {Name: "blocker", Expr: modelExpr491}}, []modelvalue.Binding{})
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "boundSelection")
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr496)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr495)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr503, modelExpr504)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr502)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr501(scope)
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr499, modelExpr500)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr498)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedDesign", modelExpr506)
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr509)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr511)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr508, modelExpr510)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr505}, {Name: "resolved", Expr: modelExpr507}})
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedLinks", modelExpr514)
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr516)
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr513}, {Name: "resolved", Expr: modelExpr515}})
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr518)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolved", modelExpr520)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr523)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr525)
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC08Lifecycle::ExerciseResult", []modelvalue.Binding{{Name: "reason", Expr: modelExpr522}, {Name: "observations", Expr: modelExpr524}}, []modelvalue.Binding{})
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr530)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr529)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr533)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr532)
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr528, modelExpr531)
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr537)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr536)
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr540)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr539)
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr535, modelExpr538)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr544)
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr543)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr547)
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr546)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr542, modelExpr545)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr550)
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr549)
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr553)
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr552)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr556)
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr555)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr560)
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr559)
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr564)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr563)
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr562)
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr558, modelExpr561)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr569)
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr568)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr567)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr572)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr571)
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr566, modelExpr570)
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr577)
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr576)
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr575)
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr581)
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr580)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr579)
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr574, modelExpr578)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr584)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr583)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr586)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr589)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr593)
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr595)
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr597)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr599)
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr601)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr603)
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr605)
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr608)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr610)
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr613)
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr615)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "criteria")
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr619)
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr622)
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr621)
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "criteria", modelExpr624)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "report")
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr627)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "available")
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr630}, {Name: "observations", Expr: modelExpr631}, {Name: "cause", Expr: modelExpr632}, {Name: "modelRevision", Expr: modelExpr633}, {Name: "testedBuild", Expr: modelExpr634}}, []modelvalue.Binding{})
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr629)
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr636)
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr640)
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr638, modelExpr639)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr635}, {Name: "available", Expr: modelExpr637}})
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr642)
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr644)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr648)
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr646, modelExpr647)
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr650)
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr653)
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "checkId", modelExpr655)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr657)
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr661)
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolutions", modelExpr660)
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr664)
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runner", modelExpr663)
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr667)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedBehaviour", modelExpr666)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr670)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedCase", modelExpr669)
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr674)
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr673)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "checkId", modelExpr672)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr678)
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr677)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr676)
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr682)
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr681)
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr680)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr687)
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evaluate", modelExpr686)
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "assess", modelExpr685)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedCriteria", modelExpr684)
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureStarted")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr691)
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedCheck")
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "check", modelExpr700)
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr698, modelExpr699)
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr705)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr707)
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr704, modelExpr706)
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr712, modelExpr713)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr711(scope)
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr709, modelExpr710)
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr703, modelExpr708)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr702)
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedFunctions")
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr716)
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr714}, {Name: "expected", Expr: modelExpr715}})
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr697, modelExpr701)
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedBuild")
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "build", modelExpr720)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr718, modelExpr719)
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr696, modelExpr717)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedCriteria")
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "criteria", modelExpr724)
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr722, modelExpr723)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr695, modelExpr721)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr694, modelExpr725, modelExpr726)
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr690, modelExpr692, modelExpr693)
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr729)
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr732)
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr731, modelExpr733)
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr728, modelExpr730)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr736)
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr739)
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr738, modelExpr740)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr735, modelExpr737)
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr743)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr746)
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr745, modelExpr747)
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr742, modelExpr744)
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr749)
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolutions", modelExpr751)
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runner", modelExpr753)
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr755)
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr757)
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr761)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr760)
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr764)
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr766)
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr763, modelExpr765)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr759, modelExpr762)
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr768, modelExpr769)
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr774)
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr773)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build unavailable", nil
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build differs from selected build", nil
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr772, modelExpr775, modelExpr776)
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr780)
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr778, modelExpr779)
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr771}, {Name: "available", Expr: modelExpr777}})
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr784)
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelRevision", modelExpr787)
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr789)
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr782}, {Name: "observations", Expr: modelExpr783}, {Name: "cause", Expr: modelExpr785}, {Name: "modelRevision", Expr: modelExpr786}, {Name: "testedBuild", Expr: modelExpr788}}, []modelvalue.Binding{})
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr795)
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr793, modelExpr794)
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr791}, {Name: "available", Expr: modelExpr792}})
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr798)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr797, modelExpr799)
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr802)
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr801)
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "cause", modelExpr806)
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr808)
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr805}, {Name: "available", Expr: modelExpr807}})
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "selection does not resolve uniquely", nil
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr812)
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr810}, {Name: "available", Expr: modelExpr811}})
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr819)
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "behaviour")
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr818, modelExpr820)
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr823)
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "caseId")
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr822, modelExpr824)
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr817, modelExpr821)
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr816(scope)
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr814, modelExpr815)
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr827)
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr826)
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr830)
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr829)
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr834)
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr833)
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedBehaviour")
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedCase")
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr839)
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "execute")
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr841)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC01Simulation::ExecuteSimulation\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}], \"finals\": [2], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::ExecuteSimulation\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue\"}}, {\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue\"}}]}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"accepted\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::accepted\"}, {\"name\": \"blocked\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::blocked\"}, {\"name\": \"completed\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::completed\"}, {\"name\": \"disposition\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::disposition\"}, {\"name\": \"expectedBehaviourObserved\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::expectedBehaviourObserved\"}, {\"name\": \"failed\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::failed\"}, {\"name\": \"observedRevision\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::observedRevision\"}, {\"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::requested\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::targetRevision\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::timedOut\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::timedOut\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::unavailable\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::unavailable\"}], \"writes\": [{\"name\": \"outcome\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::outcome\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::reason\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runScenario\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"]}], \"scope\": \"SysengUC01Simulation::ExecuteSimulation\"}, \"SysengUC01Simulation::RunEarlySimulation\": {\"attributes\": [{\"name\": \"requester\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 3, \"target\": 5}, {\"source\": 4, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation___4014_pguard\"}, \"source\": 5, \"target\": 0}, {\"else\": true, \"source\": 5, \"target\": 2}], \"finals\": [2], \"initial\": 4, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::RunEarlySimulation\", \"nodes\": [{\"features\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::currentRevision\"}, {\"name\": \"scenario\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::scenario\"}], \"writes\": [{\"local\": true, \"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::requested\"}, {\"name\": \"runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::targetRevision\"}]}, \"id\": 0, \"kind\": \"action usage\", \"name\": \"executeRequestedSimulation\", \"performs\": [\"SysengUC01Simulation::ExecuteSimulation\"], \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executeRequestedSimulation\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}], \"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"reportScenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"clearPrevious\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"engineer\", \"symbol\": \"SysengUC01Drafts::UC01Actor::engineer\"}, {\"name\": \"requester\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::requester\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"requestRoute\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requester\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"currentRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"earlyEvidence\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue\"}}], \"scope\": \"SysengUC01Simulation::RunEarlySimulation\"}, \"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC07Workflow::ReviewExistingDesignWorkflow\": {\"attributes\": [{\"name\": \"missingDesign\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"missingLinks\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [4, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readSelection\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::readSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportBlocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"material\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::resolved\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveMaterial\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"missingDesign\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"missingLinks\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"architecture\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::architecture\"}, {\"name\": \"establishedLinks\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::establishedLinks\"}, {\"name\": \"expectedDesign\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedDesign\"}, {\"name\": \"expectedLinks\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedLinks\"}, {\"name\": \"interfaces\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::interfaces\"}, {\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"missingDesign\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingDesign\"}, {\"name\": \"missingLinks\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingLinks\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"identifyGaps\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"presentReview\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::presentReview\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"direction\": \"out\", \"name\": \"material\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::ReviewMaterial\"]}, {\"direction\": \"out\", \"name\": \"missingDesign\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"missingLinks\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\"}, \"SysengUC08Exercise::CheckExercisePrerequisite\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\"}, \"SysengUC08Exercise::CheckScenarioStart\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckScenarioStart\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckScenarioStart\"}, \"SysengUC08Exercise::ExecuteScenario\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"stopCause\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ExecuteScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observed\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}, {\"direction\": \"out\", \"name\": \"stopCause\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ExecuteScenario\"}, \"SysengUC08Exercise::ResolveScenario\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"resolvedScenario\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ResolveScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"resolvedScenario\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ResolveScenario\"}, \"SysengUC08Workflow::ExerciseScenarioWorkflow\": {\"attributes\": [{\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard\"}, \"source\": 10, \"target\": 13}, {\"else\": true, \"source\": 10, \"target\": 11}, {\"source\": 11, \"target\": 12}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard\"}, \"source\": 14, \"target\": 17}, {\"else\": true, \"source\": 14, \"target\": 15}, {\"source\": 15, \"target\": 16}, {\"source\": 17, \"target\": 18}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard\"}, \"source\": 18, \"target\": 19}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard\"}, \"source\": 18, \"target\": 21}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard\"}, \"source\": 18, \"target\": 23}, {\"source\": 19, \"target\": 20}, {\"source\": 21, \"target\": 22}, {\"source\": 23, \"target\": 24}], \"finals\": [4, 8, 12, 16, 20, 22, 24], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"performs\": [\"SysengUC08Exercise::CheckExercisePrerequisite\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection::selection\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"performs\": [\"SysengUC08Exercise::ResolveScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::selection\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}]}, \"id\": 10, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 11, \"kind\": \"action usage\", \"name\": \"reportMissingInput\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\"}, {\"footprint\": {}, \"id\": 12, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::selection\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"checkStartBehaviour\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"behaviourRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reportMissingBehaviour\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\"}, {\"footprint\": {}, \"id\": 16, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::selection\"}]}, \"id\": 17, \"kind\": \"action usage\", \"name\": \"runScenario\", \"performs\": [\"SysengUC08Exercise::ExecuteScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}]}, \"id\": 18, \"kind\": \"decision\", \"name\": \"runRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 19, \"kind\": \"action usage\", \"name\": \"reportLaunchFailure\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\"}, {\"footprint\": {}, \"id\": 20, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}]}, \"id\": 21, \"kind\": \"action usage\", \"name\": \"returnCompleted\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\"}, {\"footprint\": {}, \"id\": 22, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 23, \"kind\": \"action usage\", \"name\": \"reportInterruption\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\"}, {\"footprint\": {}, \"id\": 24, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observations\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\"}, \"SysengUC10Assessment::AssessExecution\": {\"attributes\": [{\"name\": \"criteria\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Assessment::AssessExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__collect___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"collect\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___403_pvalue\"}}], \"features\": [{\"direction\": \"in\", \"name\": \"selectedCriteria\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"execution\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__execution_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"criteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::criteria\"}, {\"name\": \"determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Assessment::AssessExecution::determination\"}, {\"local\": true, \"name\": \"execution\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::execution\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Assessment::AssessExecution::reason\"}, {\"local\": true, \"name\": \"selectedCriteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::selectedCriteria\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"out\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC10Assessment::AssessExecution\"}, \"SysengUC10Execution::ExecuteSelectedCheck\": {\"attributes\": [{\"name\": \"prior\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck___408_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"launch\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportNoStart\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"checkId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"functions\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"buildId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"buildId\"}, {\"name\": \"checkId\"}, {\"name\": \"functions\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"buildId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::buildId\"}, {\"local\": true, \"name\": \"checkId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::checkId\"}, {\"local\": true, \"name\": \"functions\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::functions\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"startCheck\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"criteria\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"criteria\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::criteria\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::runner\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"evaluate\", \"performs\": [\"SysengUC10Assessment::AssessExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue\"}}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"reason\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue\"}}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"determination\"}, {\"name\": \"ended\"}, {\"name\": \"evaluate\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"determination\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::determination\"}, {\"local\": true, \"name\": \"ended\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::ended\"}, {\"local\": true, \"name\": \"priorObservations\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::priorObservations\"}, {\"local\": true, \"name\": \"reason\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::reason\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::target\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"report\", \"performs\": [\"SysengUC10Report::ReportEndedExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"report\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"finish\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"in\", \"name\": \"prior\", \"optional\": true, \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\"}, \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"captureStarted\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__beginScope___400_pvalue\"}}], \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedBehaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedCase_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__resolutions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__runner_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"], \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedCheck\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedFunctions\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedBuild\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedCriteria\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"observe\", \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::observe\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC10LaunchVerificationExecution::LaunchExample\"]}, {\"direction\": \"out\", \"name\": \"observedCheck\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedFunctions\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observedBuild\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observedCriteria\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureStarted\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__verdict_pvalue\"}}], \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\"}, \"SysengUC10Report::ReportEndedExecution\": {\"attributes\": [{\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"priorObservations\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4010_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4016_pguard\"}, \"source\": 4, \"target\": 5}, {\"else\": true, \"source\": 4, \"target\": 7}, {\"source\": 5, \"target\": 6}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 6, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Report::ReportEndedExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"buildId\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"attribution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportAttribution\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {\"reads\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"inconclusive\", \"symbol\": \"SysengUC10Evidence::VerificationVerdict::inconclusive\"}]}, \"id\": 4, \"kind\": \"decision\", \"name\": \"criterionResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reason\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportInsufficient\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"modelRevision\"}, {\"name\": \"observations\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportConclusive\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"in\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Report::ReportEndedExecution\"}, \"SysengUC10Resolution::ResolveSelection\": {\"attributes\": [{\"name\": \"behaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"caseId\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4012_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4020_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Resolution::ResolveSelection\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"behaviour\"}, {\"name\": \"behaviour\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::behaviour\"}, {\"name\": \"candidate\"}, {\"name\": \"caseId\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::caseId\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::resolutions\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"countRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnresolved\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"inspectTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::inspectTarget\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"target\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"availability\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"cause\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::selected\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Resolution::ResolveSelection\"}, \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\": {\"attributes\": [{\"name\": \"selectedBehaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"selectedCase\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::resolutions\"}, {\"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedBehaviour\"}, {\"name\": \"selectedCase\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedCase\"}], \"writes\": [{\"local\": true, \"name\": \"behaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::behaviour\"}, {\"local\": true, \"name\": \"caseId\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::caseId\"}, {\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::resolutions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC10Resolution::ResolveSelection\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue\"}}, {\"direction\": \"in\", \"name\": \"prior\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"name\": \"observations\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::runner\"}, {\"name\": \"selected\"}, {\"name\": \"target\"}], \"writes\": [{\"local\": true, \"name\": \"prior\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::prior\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::runner\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::target\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"execute\", \"performs\": [\"SysengUC10Execution::ExecuteSelectedCheck\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"execute\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnReply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\": {\"attributes\": [{\"name\": \"boundSelection\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Lifecycle::CompletedReview\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::present\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__present_pguard\"}, \"name\": \"present\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::blockReview\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard\"}, \"name\": \"blockReview\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"], \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"boundSelection\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::boundSelection\"}], \"writes\": [{\"local\": true, \"name\": \"selected\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run::selected\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC07Workflow::ReviewExistingDesignWorkflow\"], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"blocker\"}, {\"name\": \"material\"}, {\"name\": \"missingDesign\"}, {\"name\": \"missingLinks\"}, {\"name\": \"run\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"reviewing\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"reviewPresented\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewPresented\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blockerReported\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::blockerReported\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\": {\"attributes\": [{\"name\": \"invocation\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Lifecycle::VerificationInvocation\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::pass\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard\"}, \"name\": \"pass\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::fail\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard\"}, \"name\": \"fail\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::concludeInconclusive\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard\"}, \"name\": \"concludeInconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::behaviour\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::caseId\"}, {\"name\": \"invocation\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::invocation\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::resolutions\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::runner\"}], \"writes\": [{\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::resolutions\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::runner\"}, {\"local\": true, \"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedBehaviour\"}, {\"local\": true, \"name\": \"selectedCase\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedCase\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}, \"own\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"verifying\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"passed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::passed\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"failed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::failed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"inconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::inconclusive\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submitted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Lifecycle::ExerciseResult\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::rejectStart\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard\"}, \"name\": \"rejectStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::finishExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard\"}, \"name\": \"finishExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interruptExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard\"}, \"name\": \"interruptExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submitted\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC08Workflow::ExerciseScenarioWorkflow\"], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"observations\"}, {\"name\": \"reason\"}, {\"name\": \"run\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"blockedBeforeStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::blockedBeforeStart\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"completed\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::completed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"interrupted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interrupted\"}]}}, \"providers\": [\"SysengUC08Exercise::CheckExercisePrerequisite\", \"SysengUC08Exercise::CheckScenarioStart\", \"SysengUC08Exercise::ExecuteScenario\", \"SysengUC08Exercise::ResolveScenario\"], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC1001(t *testing.T) {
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
		{"success", "Stage9UC10LaunchFixtures__successfulLaunch_pvalue", "{\"captureComplete\": true, \"captureStarted\": true, \"observedBuild\": \"build5\", \"observedCheck\": \"check5\", \"observedCriteria\": \"criteria5\", \"observedFunctions\": [\"primary5\", \"helper5\"], \"verdict\": \"pass\"}", "{\"events\": [\"acceptTarget\", \"assess\", \"collect\", \"evaluate\", \"execute\", \"finish\", \"identify\", \"inspectTarget\", \"report\", \"reportAttribution\", \"reportConclusive\", \"reportInsufficient\", \"reportMissing\", \"reportNoStart\", \"reportUnresolved\", \"resolve\", \"returnFailure\", \"returnReply\", \"startCheck\"], \"steps\": [\"identify\", \"resolve\", \"inspectTarget\", \"acceptTarget\", \"execute\", \"startCheck\", \"evaluate\", \"collect\", \"assess\", \"report\", \"reportConclusive\", \"finish\", \"returnReply\"]}"}, {"failed", "Stage9UC10LaunchFixtures__failingLaunch_pvalue", "{\"captureComplete\": true, \"captureStarted\": true, \"observedBuild\": \"build6\", \"observedCheck\": \"check6\", \"observedCriteria\": \"criteria6\", \"observedFunctions\": [\"primary6\", \"helper6\"], \"verdict\": \"pass\"}", "{\"events\": [\"acceptTarget\", \"assess\", \"collect\", \"evaluate\", \"execute\", \"finish\", \"identify\", \"inspectTarget\", \"report\", \"reportAttribution\", \"reportConclusive\", \"reportInsufficient\", \"reportMissing\", \"reportNoStart\", \"reportUnresolved\", \"resolve\", \"returnFailure\", \"returnReply\", \"startCheck\"], \"steps\": [\"identify\", \"resolve\", \"inspectTarget\", \"acceptTarget\", \"execute\", \"startCheck\", \"evaluate\", \"collect\", \"assess\", \"report\", \"reportConclusive\", \"finish\", \"returnReply\"]}"}, {"earlyConclusive", "Stage9UC10LaunchFixtures__earlyLaunch_pvalue", "{\"captureComplete\": true, \"captureStarted\": true, \"observedBuild\": \"build7\", \"observedCheck\": \"check7\", \"observedCriteria\": \"criteria7\", \"observedFunctions\": [\"primary7\", \"helper7\"], \"verdict\": \"pass\"}", "{\"events\": [\"acceptTarget\", \"assess\", \"collect\", \"evaluate\", \"execute\", \"finish\", \"identify\", \"inspectTarget\", \"report\", \"reportAttribution\", \"reportConclusive\", \"reportInsufficient\", \"reportMissing\", \"reportNoStart\", \"reportUnresolved\", \"resolve\", \"returnFailure\", \"returnReply\", \"startCheck\"], \"steps\": [\"identify\", \"resolve\", \"inspectTarget\", \"acceptTarget\", \"execute\", \"startCheck\", \"evaluate\", \"collect\", \"assess\", \"report\", \"reportConclusive\", \"finish\", \"returnReply\"]}"},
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
			result, err := program.Run(ctx, "SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour", slots, providers)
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
