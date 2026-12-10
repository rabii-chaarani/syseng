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
	"Stage9UC10LaunchFixtures__earlyLaunch_pvalue":                                                                          modelExpr0,
	"Stage9UC10LaunchFixtures__failingLaunch_pvalue":                                                                        modelExpr69,
	"Stage9UC10LaunchFixtures__successfulLaunch_pvalue":                                                                     modelExpr138,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                  modelExpr207,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                  modelExpr209,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                  modelExpr213,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                  modelExpr216,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                 modelExpr224,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                 modelExpr228,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                   modelExpr236,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                  modelExpr238,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                  modelExpr271,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                   modelExpr275,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                           modelExpr292,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                    modelExpr374,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                     modelExpr376,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                   modelExpr378,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                  modelExpr380,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                            modelExpr383,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                              modelExpr385,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                    modelExpr386,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                               modelExpr387,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                            modelExpr388,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                            modelExpr390,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                    modelExpr392,
	"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard":                                                             modelExpr394,
	"SysengUC07Lifecycle__ReviewInvocation__present_pguard":                                                                 modelExpr409,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue":                            modelExpr416,
	"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue":                                modelExpr425,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard":                                                        modelExpr426,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue":                                           modelExpr429,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue":                                           modelExpr444,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue":                                          modelExpr449,
	"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue":                                        modelExpr451,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                modelExpr453,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":                     modelExpr458,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard":                                               modelExpr459,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard":                                            modelExpr466,
	"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard":                                                  modelExpr473,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard":                                                            modelExpr480,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard":                                                            modelExpr483,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard":                                                            modelExpr486,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard":                                                            modelExpr489,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard":                                                            modelExpr497,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard":                                                            modelExpr505,
	"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard":                                                             modelExpr514,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue":                                            modelExpr517,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue":                                           modelExpr519,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue":                                    modelExpr520,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue":                                   modelExpr522,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue":                                             modelExpr523,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue":                                         modelExpr524,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue":                                         modelExpr526,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue":                                        modelExpr528,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue":                                     modelExpr530,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue":                                         modelExpr532,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue":                                            modelExpr534,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue":                                           modelExpr536,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue":                                      modelExpr538,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue":                                            modelExpr539,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue":                                            modelExpr541,
	"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue":                                           modelExpr543,
	"SysengUC10Assessment__AssessExecution__assess___402_pvalue":                                                            modelExpr544,
	"SysengUC10Assessment__AssessExecution__assess___403_pvalue":                                                            modelExpr546,
	"SysengUC10Assessment__AssessExecution__assess__execution_pvalue":                                                       modelExpr548,
	"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue":                                                modelExpr549,
	"SysengUC10Assessment__AssessExecution__collect___400_pvalue":                                                           modelExpr550,
	"SysengUC10Execution__ExecuteSelectedCheck___408_pguard":                                                                modelExpr552,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue":                                                  modelExpr555,
	"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue":                                                    modelExpr557,
	"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue":                                                        modelExpr558,
	"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue":                                                 modelExpr560,
	"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue":                                               modelExpr573,
	"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue":                                                       modelExpr575,
	"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue":                                           modelExpr577,
	"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue":                                                      modelExpr581,
	"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue":                                                      modelExpr583,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue":                                                 modelExpr584,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue":                                                 modelExpr586,
	"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue":                                               modelExpr588,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__beginScope___400_pvalue":            modelExpr590,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__resolutions_pvalue":       modelExpr591,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__runner_pvalue":            modelExpr594,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedBehaviour_pvalue": modelExpr597,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedCase_pvalue":      modelExpr600,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___400_pvalue":               modelExpr603,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___401_pvalue":               modelExpr607,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___402_pvalue":               modelExpr611,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___403_pvalue":               modelExpr615,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___404_pvalue":               modelExpr620,
	"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__verdict_pvalue":                     modelExpr621,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard":                                        modelExpr659,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard":                                                        modelExpr666,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard":                                                        modelExpr673,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue":                modelExpr680,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue":                 modelExpr682,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue":                      modelExpr684,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue":           modelExpr686,
	"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue":                modelExpr688,
	"SysengUC10Report__ReportEndedExecution___4010_pguard":                                                                  modelExpr690,
	"SysengUC10Report__ReportEndedExecution___4016_pguard":                                                                  modelExpr699,
	"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue":                                                modelExpr702,
	"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue":                                                 modelExpr713,
	"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue":                                               modelExpr722,
	"SysengUC10Resolution__ResolveSelection___4012_pguard":                                                                  modelExpr728,
	"SysengUC10Resolution__ResolveSelection___4020_pguard":                                                                  modelExpr732,
	"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue":                                                     modelExpr735,
	"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue":                                                    modelExpr736,
	"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue":                                                 modelExpr741,
	"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue":                                                          modelExpr745,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard":                                                       modelExpr757,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue":                                              modelExpr760,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue":                                             modelExpr763,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue":                                             modelExpr764,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue":                                         modelExpr767,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue":                                            modelExpr768,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue":                                       modelExpr769,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue":                                         modelExpr770,
	"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue":                                           modelExpr772,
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
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr208)
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr211)
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr210, modelExpr212)
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr214, modelExpr215)
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr219)
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr218, modelExpr220, modelExpr221)
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr217}, {Name: "unresolvedSelection", Expr: modelExpr222}, {Name: "unresolvedCategories", Expr: modelExpr223}}, []modelvalue.Binding{})
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr225}, {Name: "unresolvedSelection", Expr: modelExpr226}, {Name: "unresolvedCategories", Expr: modelExpr227}}, []modelvalue.Binding{})
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr230)
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr234)
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr233, modelExpr235)
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr232(scope)
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr229, modelExpr231)
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr237)
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr243)
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr242)
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr241, modelExpr244, modelExpr245)
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr249)
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr248)
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr247, modelExpr250, modelExpr251)
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr255)
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr254)
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr253, modelExpr256, modelExpr257)
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr261)
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr260)
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr259, modelExpr262, modelExpr263)
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr267)
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr266)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr265, modelExpr268, modelExpr269)
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr240, modelExpr246, modelExpr252, modelExpr258, modelExpr264)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr239)
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr270}})
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr272}, {Name: "unresolvedSelection", Expr: modelExpr273}, {Name: "unresolvedCategories", Expr: modelExpr274}}, []modelvalue.Binding{})
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr279)
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr278)
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr282)
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr281)
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr285)
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr284)
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr288)
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr287)
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr291)
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr290)
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr276}, {Name: "folders", Expr: modelExpr277}, {Name: "modules", Expr: modelExpr280}, {Name: "internalParts", Expr: modelExpr283}, {Name: "interfaces", Expr: modelExpr286}, {Name: "dependencies", Expr: modelExpr289}}, []modelvalue.Binding{})
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr295)
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr294)
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr298)
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr297)
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr302)
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr301)
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr305)
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr304)
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr300, modelExpr303, modelExpr306)
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr310)
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr309)
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr313)
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr312)
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr308, modelExpr311, modelExpr314)
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr318)
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr317)
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr321)
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr320)
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr316, modelExpr319, modelExpr322)
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr326)
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr325)
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr330)
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr329)
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr332)
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr328, modelExpr331)
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr324, modelExpr327, modelExpr333)
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr337)
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr336)
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr340)
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr339)
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr335, modelExpr338, modelExpr341)
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr345)
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr344)
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr348)
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr347)
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr343, modelExpr346, modelExpr349)
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr353)
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr352)
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr356)
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr355)
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr351, modelExpr354, modelExpr357)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr361)
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr360)
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr364)
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr363)
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr359, modelExpr362, modelExpr365)
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr369)
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr368)
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr372)
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr371)
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr367, modelExpr370, modelExpr373)
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr293}, {Name: "hasFailure", Expr: modelExpr296}, {Name: "why", Expr: modelExpr299}, {Name: "selection", Expr: modelExpr307}, {Name: "categories", Expr: modelExpr315}, {Name: "correctUse", Expr: modelExpr323}, {Name: "folders", Expr: modelExpr334}, {Name: "modules", Expr: modelExpr342}, {Name: "internalParts", Expr: modelExpr350}, {Name: "interfaces", Expr: modelExpr358}, {Name: "dependencies", Expr: modelExpr366}}, []modelvalue.Binding{})
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr375)
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr377)
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr379)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr382)
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr381)
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr384)
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr389)
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr391)
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr393)
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr399)
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr398)
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr402)
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr401)
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr397, modelExpr400)
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr405)
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr404)
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr396, modelExpr403)
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr408)
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr407)
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr395, modelExpr406)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr412)
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr411)
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr415)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr414)
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr410, modelExpr413)
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "material", modelExpr418)
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDesign", modelExpr420)
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingLinks", modelExpr422)
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr424)
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC07Lifecycle::CompletedReview", []modelvalue.Binding{{Name: "material", Expr: modelExpr417}, {Name: "missingDesign", Expr: modelExpr419}, {Name: "missingLinks", Expr: modelExpr421}, {Name: "blocker", Expr: modelExpr423}}, []modelvalue.Binding{})
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "boundSelection")
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr428)
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr427)
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr435, modelExpr436)
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr434)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr433(scope)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr431, modelExpr432)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr430)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedDesign", modelExpr438)
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "architecture", modelExpr441)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr443)
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr440, modelExpr442)
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr437}, {Name: "resolved", Expr: modelExpr439}})
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedLinks", modelExpr446)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "material")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedLinks", modelExpr448)
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr445}, {Name: "resolved", Expr: modelExpr447}})
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readBlocker", modelExpr450)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolved", modelExpr452)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr455)
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr457)
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC08Lifecycle::ExerciseResult", []modelvalue.Binding{{Name: "reason", Expr: modelExpr454}, {Name: "observations", Expr: modelExpr456}}, []modelvalue.Binding{})
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr462)
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr461)
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr465)
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr464)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr460, modelExpr463)
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr469)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr468)
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr472)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr471)
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr467, modelExpr470)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr476)
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr475)
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr479)
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr478)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr474, modelExpr477)
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr482)
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr481)
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr485)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr484)
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr488)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr487)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr492)
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr491)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr496)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr495)
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr494)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr490, modelExpr493)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr501)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr500)
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr499)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr504)
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr503)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr498, modelExpr502)
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr509)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr508)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr507)
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr513)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr512)
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr511)
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr506, modelExpr510)
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr516)
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr515)
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr518)
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr521)
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr525)
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr527)
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stopCause", modelExpr529)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkStartBehaviour")
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr531)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "checkInputs")
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr533)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr535)
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "readModel")
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr537)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runScenario")
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observed", modelExpr540)
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolveSelection")
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolvedScenario", modelExpr542)
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr545)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr547)
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "criteria")
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr551)
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr554)
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr553)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "criteria", modelExpr556)
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "report")
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr559)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "available")
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr562}, {Name: "observations", Expr: modelExpr563}, {Name: "cause", Expr: modelExpr564}, {Name: "modelRevision", Expr: modelExpr565}, {Name: "testedBuild", Expr: modelExpr566}}, []modelvalue.Binding{})
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr561)
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchCause", modelExpr568)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr572)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr570, modelExpr571)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr567}, {Name: "available", Expr: modelExpr569}})
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "determination", modelExpr574)
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "ended", modelExpr576)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "prior")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "launchObservations", modelExpr580)
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr578, modelExpr579)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evaluate")
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr582)
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr585)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "checkId", modelExpr587)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr589)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr593)
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolutions", modelExpr592)
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr596)
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runner", modelExpr595)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr599)
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedBehaviour", modelExpr598)
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "input", modelExpr602)
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedCase", modelExpr601)
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr606)
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr605)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "checkId", modelExpr604)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr610)
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr609)
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr608)
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr614)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "startCheck", modelExpr613)
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr612)
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "execute", modelExpr619)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evaluate", modelExpr618)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "assess", modelExpr617)
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectedCriteria", modelExpr616)
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureStarted")
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr623)
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedCheck")
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "check", modelExpr632)
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr630, modelExpr631)
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr637)
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr639)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr636, modelExpr638)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr644, modelExpr645)
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr643(scope)
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr641, modelExpr642)
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr635, modelExpr640)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr634)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedFunctions")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr648)
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr646}, {Name: "expected", Expr: modelExpr647}})
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr629, modelExpr633)
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedBuild")
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "build", modelExpr652)
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr650, modelExpr651)
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr628, modelExpr649)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedCriteria")
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "criteria", modelExpr656)
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr654, modelExpr655)
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr627, modelExpr653)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr626, modelExpr657, modelExpr658)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr622, modelExpr624, modelExpr625)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr661)
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr664)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr663, modelExpr665)
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr660, modelExpr662)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr668)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr671)
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr670, modelExpr672)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr667, modelExpr669)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr675)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "verdict", modelExpr678)
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr677, modelExpr679)
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr674, modelExpr676)
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr681)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "resolutions", modelExpr683)
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runner", modelExpr685)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr687)
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "invocation")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr689)
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr693)
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr692)
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr696)
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "buildId", modelExpr698)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr695, modelExpr697)
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr691, modelExpr694)
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr700, modelExpr701)
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr706)
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr705)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build unavailable", nil
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tested build differs from selected build", nil
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr704, modelExpr707, modelExpr708)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr712)
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr710, modelExpr711)
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr703}, {Name: "available", Expr: modelExpr709}})
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "determination")
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr716)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "target")
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelRevision", modelExpr719)
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actualBuild", modelExpr721)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC10Evidence::VerificationReply", []modelvalue.Binding{{Name: "verdict", Expr: modelExpr714}, {Name: "observations", Expr: modelExpr715}, {Name: "cause", Expr: modelExpr717}, {Name: "modelRevision", Expr: modelExpr718}, {Name: "testedBuild", Expr: modelExpr720}}, []modelvalue.Binding{})
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reason")
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "priorObservations")
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "ended")
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr727)
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr725, modelExpr726)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr723}, {Name: "available", Expr: modelExpr724}})
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr730)
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr729, modelExpr731)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr734)
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr733)
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "cause", modelExpr738)
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr740)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr737}, {Name: "available", Expr: modelExpr739}})
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "selection does not resolve uniquely", nil
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr744)
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "reason", Expr: modelExpr742}, {Name: "available", Expr: modelExpr743}})
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviour", modelExpr751)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "behaviour")
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr750, modelExpr752)
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "caseId", modelExpr755)
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "caseId")
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr754, modelExpr756)
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr749, modelExpr753)
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr748(scope)
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr746, modelExpr747)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr759)
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr758)
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr762)
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observations", modelExpr761)
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runner")
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr766)
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "target", modelExpr765)
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedBehaviour")
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectedCase")
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolutions")
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr771)
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "execute")
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr773)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC07Workflow::ReviewExistingDesignWorkflow\": {\"attributes\": [{\"name\": \"missingDesign\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"missingLinks\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [4, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readSelection\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::readSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__reportBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readBlocker\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::readBlocker\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportBlocker\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::reportBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"material\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__resolveMaterial___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::resolved\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveMaterial\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::resolveMaterial\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"missingDesign\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"missingLinks\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\", \"value\": {\"id\": \"SysengUC07Workflow__ReviewExistingDesignWorkflow__identifyGaps___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"architecture\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::architecture\"}, {\"name\": \"establishedLinks\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::establishedLinks\"}, {\"name\": \"expectedDesign\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedDesign\"}, {\"name\": \"expectedLinks\", \"symbol\": \"SysengUC07Workflow::SelectedModelEvidence::expectedLinks\"}, {\"name\": \"interfaces\", \"symbol\": \"SysengUC07Workflow::ReviewMaterial::interfaces\"}, {\"name\": \"material\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::material\"}, {\"name\": \"selected\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::selected\"}], \"writes\": [{\"name\": \"missingDesign\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingDesign\"}, {\"name\": \"missingLinks\", \"symbol\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::missingLinks\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"identifyGaps\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::identifyGaps\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"presentReview\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow::presentReview\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"direction\": \"out\", \"name\": \"material\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"SysengUC07Workflow::ReviewMaterial\"]}, {\"direction\": \"out\", \"name\": \"missingDesign\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"missingLinks\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC07Workflow::ReviewExistingDesignWorkflow\"}, \"SysengUC08Exercise::CheckExercisePrerequisite\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckExercisePrerequisite\"}, \"SysengUC08Exercise::CheckScenarioStart\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::CheckScenarioStart\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::CheckScenarioStart\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::CheckScenarioStart\"}, \"SysengUC08Exercise::ExecuteScenario\": {\"attributes\": [{\"name\": \"scenario\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"stopCause\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ExecuteScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observed\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}, {\"direction\": \"out\", \"name\": \"stopCause\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ExecuteScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ExecuteScenario\"}, \"SysengUC08Exercise::ResolveScenario\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"resolvedScenario\", \"types\": [\"ScalarValues::String\"]}], \"kind\": \"actionDef\", \"name\": \"SysengUC08Exercise::ResolveScenario\", \"nodes\": null, \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"resolvedScenario\", \"optional\": true, \"scope\": \"SysengUC08Exercise::ResolveScenario\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC08Exercise::ResolveScenario\"}, \"SysengUC08Workflow::ExerciseScenarioWorkflow\": {\"attributes\": [{\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___409_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4025_pguard\"}, \"source\": 10, \"target\": 13}, {\"else\": true, \"source\": 10, \"target\": 11}, {\"source\": 11, \"target\": 12}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4033_pguard\"}, \"source\": 14, \"target\": 17}, {\"else\": true, \"source\": 14, \"target\": 15}, {\"source\": 15, \"target\": 16}, {\"source\": 17, \"target\": 18}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4041_pguard\"}, \"source\": 18, \"target\": 19}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4042_pguard\"}, \"source\": 18, \"target\": 21}, {\"guard\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow___4043_pguard\"}, \"source\": 18, \"target\": 23}, {\"source\": 19, \"target\": 20}, {\"source\": 21, \"target\": 22}, {\"source\": 23, \"target\": 24}], \"finals\": [4, 8, 12, 16, 20, 22, 24], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__readModel__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"performs\": [\"SysengUC08Exercise::CheckExercisePrerequisite\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"readModel\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::readModel\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__resolveSelection__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection::selection\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"performs\": [\"SysengUC08Exercise::ResolveScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkInputs__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs::selection\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}]}, \"id\": 10, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingInput___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkInputs\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkInputs\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 11, \"kind\": \"action usage\", \"name\": \"reportMissingInput\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingInput\"}, {\"footprint\": {}, \"id\": 12, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__checkStartBehaviour__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour::selection\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"checkStartBehaviour\", \"performs\": [\"SysengUC08Exercise::CheckScenarioStart\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}, {\"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"behaviourRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportMissingBehaviour___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"checkStartBehaviour\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::checkStartBehaviour\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reportMissingBehaviour\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportMissingBehaviour\"}, {\"footprint\": {}, \"id\": 16, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__runScenario__scenario_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::request\"}, {\"name\": \"resolveSelection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::resolveSelection\"}, {\"name\": \"resolvedScenario\"}], \"writes\": [{\"local\": true, \"name\": \"scenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::scenario\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario::selection\"}]}, \"id\": 17, \"kind\": \"action usage\", \"name\": \"runScenario\", \"performs\": [\"SysengUC08Exercise::ExecuteScenario\"], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}]}, \"id\": 18, \"kind\": \"decision\", \"name\": \"runRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportLaunchFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 19, \"kind\": \"action usage\", \"name\": \"reportLaunchFailure\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportLaunchFailure\"}, {\"footprint\": {}, \"id\": 20, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__returnCompleted___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}]}, \"id\": 21, \"kind\": \"action usage\", \"name\": \"returnCompleted\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::returnCompleted\"}, {\"footprint\": {}, \"id\": 22, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observations\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\", \"value\": {\"id\": \"SysengUC08Workflow__ExerciseScenarioWorkflow__reportInterruption___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"observed\"}, {\"name\": \"runScenario\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::runScenario\"}, {\"name\": \"stopCause\"}], \"writes\": [{\"name\": \"observations\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::observations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reason\"}]}, \"id\": 23, \"kind\": \"action usage\", \"name\": \"reportInterruption\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow::reportInterruption\"}, {\"footprint\": {}, \"id\": 24, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observations\", \"optional\": true, \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\", \"types\": [\"SysengUC08Exercise::RunObservations\"]}], \"scope\": \"SysengUC08Workflow::ExerciseScenarioWorkflow\"}, \"SysengUC10Assessment::AssessExecution\": {\"attributes\": [{\"name\": \"criteria\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Assessment::AssessExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__collect___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"collect\", \"scope\": \"SysengUC10Assessment::AssessExecution::collect\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess___403_pvalue\"}}], \"features\": [{\"direction\": \"in\", \"name\": \"selectedCriteria\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__selectedCriteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"execution\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Assessment__AssessExecution__assess__execution_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"criteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::criteria\"}, {\"name\": \"determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Assessment::AssessExecution::ended\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Assessment::AssessExecution::runner\"}], \"writes\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Assessment::AssessExecution::determination\"}, {\"local\": true, \"name\": \"execution\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::execution\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Assessment::AssessExecution::reason\"}, {\"local\": true, \"name\": \"selectedCriteria\", \"symbol\": \"SysengUC10Assessment::AssessExecution::assess::selectedCriteria\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"scope\": \"SysengUC10Assessment::AssessExecution::assess\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"ended\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"out\", \"name\": \"determination\", \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"out\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Assessment::AssessExecution\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC10Assessment::AssessExecution\"}, \"SysengUC10Execution::ExecuteSelectedCheck\": {\"attributes\": [{\"name\": \"prior\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck___408_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"launch\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__reportNoStart___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"launchCause\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportNoStart\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::reportNoStart\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"checkId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__checkId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"functions\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__functions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"buildId\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__startCheck__buildId_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"buildId\"}, {\"name\": \"checkId\"}, {\"name\": \"functions\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"buildId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::buildId\"}, {\"local\": true, \"name\": \"checkId\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::checkId\"}, {\"local\": true, \"name\": \"functions\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck::functions\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"startCheck\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::startCheck\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"criteria\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__criteria_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__evaluate__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"criteria\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"criteria\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::criteria\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate::runner\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"evaluate\", \"performs\": [\"SysengUC10Assessment::AssessExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::EndedExecution\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__ended_pvalue\"}}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__determination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"reason\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__reason_pvalue\"}}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__report__priorObservations_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"determination\"}, {\"name\": \"ended\"}, {\"name\": \"evaluate\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::evaluate\"}, {\"name\": \"launchObservations\"}, {\"name\": \"prior\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::prior\"}, {\"name\": \"reason\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::runner\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::target\"}], \"writes\": [{\"local\": true, \"name\": \"determination\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::determination\"}, {\"local\": true, \"name\": \"ended\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::ended\"}, {\"local\": true, \"name\": \"priorObservations\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::priorObservations\"}, {\"local\": true, \"name\": \"reason\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::reason\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report::target\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"report\", \"performs\": [\"SysengUC10Report::ReportEndedExecution\"], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\", \"value\": {\"id\": \"SysengUC10Execution__ExecuteSelectedCheck__finish___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"report\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::report\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Execution::ExecuteSelectedCheck::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"finish\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck::finish\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"in\", \"name\": \"prior\", \"optional\": true, \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Execution::ExecuteSelectedCheck\"}, \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"captureStarted\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__beginScope___400_pvalue\"}}], \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedBehaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__selectedCase_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__resolutions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__exercise__runner_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"], \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedCheck\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedFunctions\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedBuild\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedCriteria\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__observe___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"observe\", \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour::observe\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC10LaunchVerificationExecution::LaunchExample\"]}, {\"direction\": \"out\", \"name\": \"observedCheck\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedFunctions\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observedBuild\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"observedCriteria\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureStarted\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC10LaunchVerificationExecution__CheckExecutableCheckTargetsLinkedBehaviour__verdict_pvalue\"}}], \"scope\": \"SysengUC10LaunchVerificationExecution::CheckExecutableCheckTargetsLinkedBehaviour\"}, \"SysengUC10Report::ReportEndedExecution\": {\"attributes\": [{\"name\": \"determination\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"name\": \"reason\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"priorObservations\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4010_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC10Report__ReportEndedExecution___4016_pguard\"}, \"source\": 4, \"target\": 5}, {\"else\": true, \"source\": 4, \"target\": 7}, {\"source\": 5, \"target\": 6}, {\"source\": 7, \"target\": 8}], \"finals\": [3, 6, 8], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Report::ReportEndedExecution\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"buildId\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"attribution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportAttribution___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportAttribution\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportAttribution\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {\"reads\": [{\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"inconclusive\", \"symbol\": \"SysengUC10Evidence::VerificationVerdict::inconclusive\"}]}, \"id\": 4, \"kind\": \"decision\", \"name\": \"criterionResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportInsufficient___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"observations\"}, {\"name\": \"priorObservations\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::priorObservations\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reason\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportInsufficient\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportInsufficient\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\", \"value\": {\"id\": \"SysengUC10Report__ReportEndedExecution__reportConclusive___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actualBuild\"}, {\"name\": \"determination\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::determination\"}, {\"name\": \"ended\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::ended\"}, {\"name\": \"modelRevision\"}, {\"name\": \"observations\"}, {\"name\": \"target\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::target\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Report::ReportEndedExecution::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportConclusive\", \"scope\": \"SysengUC10Report::ReportEndedExecution::reportConclusive\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"]}, {\"direction\": \"in\", \"name\": \"ended\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::EndedExecution\"]}, {\"direction\": \"in\", \"name\": \"determination\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationVerdict\"]}, {\"direction\": \"in\", \"name\": \"reason\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"priorObservations\", \"optional\": true, \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Report::ReportEndedExecution\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Report::ReportEndedExecution\"}, \"SysengUC10Resolution::ResolveSelection\": {\"attributes\": [{\"name\": \"behaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"caseId\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4012_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC10Resolution__ResolveSelection___4020_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Resolution::ResolveSelection\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__resolve___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"behaviour\"}, {\"name\": \"behaviour\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::behaviour\"}, {\"name\": \"candidate\"}, {\"name\": \"caseId\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::caseId\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::resolutions\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"scope\": \"SysengUC10Resolution::ResolveSelection::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"countRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportUnresolved___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnresolved\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportUnresolved\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"inspectTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::inspectTarget\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"target\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"availability\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__reportMissing___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"cause\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}, {\"name\": \"observations\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC10Resolution::ResolveSelection::reportMissing\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\", \"value\": {\"id\": \"SysengUC10Resolution__ResolveSelection__acceptTarget___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC10Resolution::ResolveSelection::selected\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptTarget\", \"scope\": \"SysengUC10Resolution::ResolveSelection::acceptTarget\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC10Resolution::ResolveSelection\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Resolution::ResolveSelection\"}, \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\": {\"attributes\": [{\"name\": \"selectedBehaviour\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"selectedCase\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"behaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__behaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"caseId\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__caseId_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__identify__resolutions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::resolutions\"}, {\"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedBehaviour\"}, {\"name\": \"selectedCase\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::selectedCase\"}], \"writes\": [{\"local\": true, \"name\": \"behaviour\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::behaviour\"}, {\"local\": true, \"name\": \"caseId\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::caseId\"}, {\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify::resolutions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC10Resolution::ResolveSelection\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"target\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Evidence::VerificationTarget\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__target_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__runner_pvalue\"}}, {\"direction\": \"in\", \"name\": \"prior\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__execute__prior_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"identify\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::identify\"}, {\"name\": \"observations\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::runner\"}, {\"name\": \"selected\"}, {\"name\": \"target\"}], \"writes\": [{\"local\": true, \"name\": \"prior\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::prior\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::runner\"}, {\"local\": true, \"name\": \"target\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute::target\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"execute\", \"performs\": [\"SysengUC10Execution::ExecuteSelectedCheck\"], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\", \"value\": {\"id\": \"SysengUC10Workflow__VerifyLinkedBehaviourWorkflow__returnReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"execute\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::execute\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnReply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow::returnReply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"]}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"scope\": \"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01DraftEffectInterface::UC01DraftWriteDisposition\", \"SysengUC01DraftValidationInterface::UC01DraftRegistrationDisposition\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01EarlySimulationInterface::EarlySimulationLaunchLane\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01GovernedDraftOrderObservations::UC01DraftWriteObservation\", \"SysengUC01NativeEarlySimulationAnalysis::EarlySimulationMechanism\", \"SysengUC01NativeEarlySimulationAnalysis::MechanismAssessment\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioRetirementCause\", \"SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC05SourceEvidenceInterface::GoModuleStatus\", \"SysengUC05SourceEvidenceInterface::SourceExpressionForm\", \"SysengUC08NativeExecutionInterface::NativeScenarioFrameKind\", \"SysengUC08NativeExecutionInterface::NativeScenarioObservationKind\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\": {\"attributes\": [{\"name\": \"boundSelection\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"types\": [\"SysengUC07Lifecycle::CompletedReview\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::present\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__present_pguard\"}, \"name\": \"present\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC07Lifecycle::ReviewInvocation::blockReview\", \"guard\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__blockReview_pguard\"}, \"name\": \"blockReview\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::designReviewInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selected\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\", \"types\": [\"SysengUC07Workflow::SelectedModelEvidence\"], \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__run__selected_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"boundSelection\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::boundSelection\"}], \"writes\": [{\"local\": true, \"name\": \"selected\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run::selected\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC07Workflow::ReviewExistingDesignWorkflow\"], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC07Lifecycle__ReviewInvocation__reviewing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"blocker\"}, {\"name\": \"material\"}, {\"name\": \"missingDesign\"}, {\"name\": \"missingLinks\"}, {\"name\": \"run\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC07Lifecycle::ReviewInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"reviewing\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"reviewPresented\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::reviewPresented\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blockerReported\", \"scope\": \"SysengUC07Lifecycle::ReviewInvocation::blockerReported\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\": {\"attributes\": [{\"name\": \"invocation\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Lifecycle::VerificationInvocation\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"types\": [\"SysengUC10Evidence::VerificationReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::pass\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__pass_pguard\"}, \"name\": \"pass\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::fail\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__fail_pguard\"}, \"name\": \"fail\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::concludeInconclusive\", \"guard\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__concludeInconclusive_pguard\"}, \"name\": \"concludeInconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::linkedVerificationAttempt::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selectedBehaviour\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedBehaviour_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectedCase\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__selectedCase_pvalue\"}}, {\"direction\": \"in\", \"name\": \"resolutions\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::ResolutionEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__resolutions_pvalue\"}}, {\"direction\": \"in\", \"name\": \"runner\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\", \"types\": [\"SysengUC10Attempt::RunnerEvidence\"], \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__run__runner_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::behaviour\"}, {\"name\": \"caseId\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::caseId\"}, {\"name\": \"invocation\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::invocation\"}, {\"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::resolutions\"}, {\"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationInvocation::runner\"}], \"writes\": [{\"local\": true, \"name\": \"resolutions\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::resolutions\"}, {\"local\": true, \"name\": \"runner\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::runner\"}, {\"local\": true, \"name\": \"selectedBehaviour\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedBehaviour\"}, {\"local\": true, \"name\": \"selectedCase\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run::selectedCase\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC10Workflow::VerifyLinkedBehaviourWorkflow\"], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC10Lifecycle__VerificationAttemptLifecycle__verifying___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}, \"own\": true, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"verifying\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::verifying\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"passed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::passed\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"failed\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::failed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"inconclusive\", \"scope\": \"SysengUC10Lifecycle::VerificationAttemptLifecycle::inconclusive\"}]}, \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submitted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"types\": [\"SysengUC08Lifecycle::ExerciseResult\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::rejectStart\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__rejectStart_pguard\"}, \"name\": \"rejectStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::finishExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__finishExercise_pguard\"}, \"name\": \"finishExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 3}, {\"bodyScope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interruptExercise\", \"guard\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__interruptExercise_pguard\"}, \"name\": \"interruptExercise\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle\", \"source\": 1, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengModelReviewAndExecution::ModelReviewAndExecution::scenarioExerciseInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC08Exercise::ScenarioRequest\"], \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submitted\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC08Workflow::ExerciseScenarioWorkflow\"], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC08Lifecycle__ExerciseInvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"observations\"}, {\"name\": \"reason\"}, {\"name\": \"run\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"blockedBeforeStart\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::blockedBeforeStart\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"completed\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::completed\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"interrupted\", \"scope\": \"SysengUC08Lifecycle::ExerciseInvocationLifecycle::interrupted\"}]}}, \"providers\": [\"SysengUC08Exercise::CheckExercisePrerequisite\", \"SysengUC08Exercise::CheckScenarioStart\", \"SysengUC08Exercise::ExecuteScenario\", \"SysengUC08Exercise::ResolveScenario\"], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01EarlySimulationInterface::EarlySimulationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC01EarlySimulationInterface::RequestEarlySimulation\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC05VerificationExecution::ExpectedReply\": [\"SysengUC05VerificationEvidence::ExpectedSourceGenerationResult\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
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
