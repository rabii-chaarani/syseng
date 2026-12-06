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
	"Stage9UC05Fixtures__blockedParts_pvalue":                                                                                modelExpr0,
	"Stage9UC05Fixtures__bothInputBlockers_pvalue":                                                                           modelExpr19,
	"Stage9UC05Fixtures__completeWithStub_pvalue":                                                                            modelExpr35,
	"Stage9UC05Fixtures__correctedRust_pvalue":                                                                               modelExpr66,
	"Stage9UC05Fixtures__emptyScope_pvalue":                                                                                  modelExpr85,
	"Stage9UC05Fixtures__mixedParts_pvalue":                                                                                  modelExpr99,
	"Stage9UC05Fixtures__unreadable_pvalue":                                                                                  modelExpr136,
	"Stage9UC05Fixtures__unsupportedLanguage_pvalue":                                                                         modelExpr155,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue":                                                      modelExpr176,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0":                                     modelExpr180,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue":                                          modelExpr181,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0":                                     modelExpr182,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue":                                          modelExpr183,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0":                         modelExpr184,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue":                              modelExpr185,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0":                         modelExpr186,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue":                              modelExpr187,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0":             modelExpr188,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue":                  modelExpr189,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0":             modelExpr190,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue":                  modelExpr191,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0": modelExpr192,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue":      modelExpr193,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0": modelExpr194,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue":      modelExpr195,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition":              modelExpr196,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition":                          modelExpr204,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition":                                      modelExpr208,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition":                                                  modelExpr212,
	"SysengUC01Simulation__RunEarlySimulation___4014_pguard":                                                                 modelExpr234,
	"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue":                                                   modelExpr237,
	"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue":                                                         modelExpr238,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue":                                 modelExpr239,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue":                            modelExpr240,
	"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue":                                                  modelExpr241,
	"SysengUC01Simulation__RunEarlySimulation__requester_pvalue":                                                             modelExpr243,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                   modelExpr244,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                   modelExpr246,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                   modelExpr250,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                   modelExpr253,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                  modelExpr261,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                  modelExpr265,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                    modelExpr273,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                   modelExpr275,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                   modelExpr308,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                    modelExpr312,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard":                                                   modelExpr329,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr334,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue":                     modelExpr336,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue":                      modelExpr338,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue":                       modelExpr340,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue":                     modelExpr342,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue":                                                modelExpr344,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard":                                                           modelExpr345,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                            modelExpr350,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                     modelExpr432,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                      modelExpr434,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                    modelExpr436,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                   modelExpr438,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                             modelExpr441,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                               modelExpr443,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                     modelExpr444,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                                modelExpr445,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                             modelExpr446,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                             modelExpr448,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                     modelExpr450,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard":                                                   modelExpr452,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue":                      modelExpr457,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue":                      modelExpr459,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue":                         modelExpr461,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard":                                                           modelExpr462,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard":                                                   modelExpr467,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard":                                                    modelExpr470,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue":                                    modelExpr473,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue":                               modelExpr484,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue":                                 modelExpr486,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue":                                    modelExpr488,
	"SysengUC05Generation__GenerateSupportedFiles___4011_pguard":                                                             modelExpr490,
	"SysengUC05Generation__GenerateSupportedFiles___4019_pguard":                                                             modelExpr492,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue":                                               modelExpr494,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue":                                               modelExpr504,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0":                                          modelExpr514,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue":                                               modelExpr515,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0":                                          modelExpr517,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue":                                               modelExpr518,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_ptarget_pa0":                                          modelExpr520,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue":                                               modelExpr521,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_ptarget_pa0":                                          modelExpr522,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_pvalue":                                               modelExpr523,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_ptarget_pa0":                                          modelExpr524,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_pvalue":                                               modelExpr525,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0":                                         modelExpr532,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue":                                              modelExpr533,
	"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue":                                                             modelExpr534,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0":                                        modelExpr536,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue":                                             modelExpr537,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard":                                                    modelExpr542,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard":                                                  modelExpr553,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr559,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":                          modelExpr561,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard":                                                     modelExpr562,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue":                                                modelExpr572,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                               modelExpr573,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                               modelExpr576,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                               modelExpr579,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                               modelExpr582,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                               modelExpr585,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue":                                               modelExpr588,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue":                                               modelExpr591,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue":                                               modelExpr594,
	"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue":                                            modelExpr595,
	"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                                      modelExpr597,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow___408_pguard":                                                            modelExpr657,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue":                                                 modelExpr662,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue":                                        modelExpr664,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue":                                       modelExpr666,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue":                                              modelExpr678,
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr6}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr7}, {Name: "fullFileKeys", Expr: modelExpr8}, {Name: "fallbackFileKeys", Expr: modelExpr9}, {Name: "missingDependencies", Expr: modelExpr10}}, []modelvalue.Binding{})
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr2}, {Name: "targetLanguage", Expr: modelExpr3}, {Name: "languageUsable", Expr: modelExpr4}, {Name: "parts", Expr: modelExpr5}}, []modelvalue.Binding{})
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "model gaps", nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr12}, {Name: "remainingImplementation", Expr: modelExpr13}, {Name: "affectedParts", Expr: modelExpr14}, {Name: "unresolvedDependencies", Expr: modelExpr15}, {Name: "blockers", Expr: modelExpr16}, {Name: "replyLanguage", Expr: modelExpr17}, {Name: "incomplete", Expr: modelExpr18}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr1}, {Name: "expected", Expr: modelExpr11}}, []modelvalue.Binding{})
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr21}, {Name: "targetLanguage", Expr: modelExpr22}, {Name: "languageUsable", Expr: modelExpr23}, {Name: "parts", Expr: modelExpr24}}, []modelvalue.Binding{})
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr31, modelExpr32)
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr26}, {Name: "remainingImplementation", Expr: modelExpr27}, {Name: "affectedParts", Expr: modelExpr28}, {Name: "unresolvedDependencies", Expr: modelExpr29}, {Name: "blockers", Expr: modelExpr30}, {Name: "replyLanguage", Expr: modelExpr33}, {Name: "incomplete", Expr: modelExpr34}}, []modelvalue.Binding{})
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr20}, {Name: "expected", Expr: modelExpr25}}, []modelvalue.Binding{})
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr45, modelExpr46)
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr42}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr43}, {Name: "fullFileKeys", Expr: modelExpr44}, {Name: "fallbackFileKeys", Expr: modelExpr47}, {Name: "missingDependencies", Expr: modelExpr48}}, []modelvalue.Binding{})
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Adapter", nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Service", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr50}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr51}, {Name: "fullFileKeys", Expr: modelExpr52}, {Name: "fallbackFileKeys", Expr: modelExpr53}, {Name: "missingDependencies", Expr: modelExpr54}}, []modelvalue.Binding{})
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr41, modelExpr49)
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr37}, {Name: "targetLanguage", Expr: modelExpr38}, {Name: "languageUsable", Expr: modelExpr39}, {Name: "parts", Expr: modelExpr40}}, []modelvalue.Binding{})
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr57, modelExpr58, modelExpr59)
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr56}, {Name: "remainingImplementation", Expr: modelExpr60}, {Name: "affectedParts", Expr: modelExpr61}, {Name: "unresolvedDependencies", Expr: modelExpr62}, {Name: "blockers", Expr: modelExpr63}, {Name: "replyLanguage", Expr: modelExpr64}, {Name: "incomplete", Expr: modelExpr65}}, []modelvalue.Binding{})
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr36}, {Name: "expected", Expr: modelExpr55}}, []modelvalue.Binding{})
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Rust", nil
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Main", nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "main.rs", nil
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr72}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr73}, {Name: "fullFileKeys", Expr: modelExpr74}, {Name: "fallbackFileKeys", Expr: modelExpr75}, {Name: "missingDependencies", Expr: modelExpr76}}, []modelvalue.Binding{})
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr68}, {Name: "targetLanguage", Expr: modelExpr69}, {Name: "languageUsable", Expr: modelExpr70}, {Name: "parts", Expr: modelExpr71}}, []modelvalue.Binding{})
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "main.rs", nil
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
	return "Rust", nil
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr78}, {Name: "remainingImplementation", Expr: modelExpr79}, {Name: "affectedParts", Expr: modelExpr80}, {Name: "unresolvedDependencies", Expr: modelExpr81}, {Name: "blockers", Expr: modelExpr82}, {Name: "replyLanguage", Expr: modelExpr83}, {Name: "incomplete", Expr: modelExpr84}}, []modelvalue.Binding{})
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr67}, {Name: "expected", Expr: modelExpr77}}, []modelvalue.Binding{})
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr87}, {Name: "targetLanguage", Expr: modelExpr88}, {Name: "languageUsable", Expr: modelExpr89}, {Name: "parts", Expr: modelExpr90}}, []modelvalue.Binding{})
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

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty generation scope", nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr92}, {Name: "remainingImplementation", Expr: modelExpr93}, {Name: "affectedParts", Expr: modelExpr94}, {Name: "unresolvedDependencies", Expr: modelExpr95}, {Name: "blockers", Expr: modelExpr96}, {Name: "replyLanguage", Expr: modelExpr97}, {Name: "incomplete", Expr: modelExpr98}}, []modelvalue.Binding{})
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr86}, {Name: "expected", Expr: modelExpr91}}, []modelvalue.Binding{})
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr106}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr107}, {Name: "fullFileKeys", Expr: modelExpr108}, {Name: "fallbackFileKeys", Expr: modelExpr109}, {Name: "missingDependencies", Expr: modelExpr110}}, []modelvalue.Binding{})
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Adapter", nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Service", nil
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr112}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr113}, {Name: "fullFileKeys", Expr: modelExpr114}, {Name: "fallbackFileKeys", Expr: modelExpr115}, {Name: "missingDependencies", Expr: modelExpr116}}, []modelvalue.Binding{})
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr121, modelExpr122)
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr118}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr119}, {Name: "fullFileKeys", Expr: modelExpr120}, {Name: "fallbackFileKeys", Expr: modelExpr123}, {Name: "missingDependencies", Expr: modelExpr124}}, []modelvalue.Binding{})
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr105, modelExpr111, modelExpr117)
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr101}, {Name: "targetLanguage", Expr: modelExpr102}, {Name: "languageUsable", Expr: modelExpr103}, {Name: "parts", Expr: modelExpr104}}, []modelvalue.Binding{})
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr127, modelExpr128, modelExpr129)
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr126}, {Name: "remainingImplementation", Expr: modelExpr130}, {Name: "affectedParts", Expr: modelExpr131}, {Name: "unresolvedDependencies", Expr: modelExpr132}, {Name: "blockers", Expr: modelExpr133}, {Name: "replyLanguage", Expr: modelExpr134}, {Name: "incomplete", Expr: modelExpr135}}, []modelvalue.Binding{})
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr100}, {Name: "expected", Expr: modelExpr125}}, []modelvalue.Binding{})
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr142}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr143}, {Name: "fullFileKeys", Expr: modelExpr144}, {Name: "fallbackFileKeys", Expr: modelExpr145}, {Name: "missingDependencies", Expr: modelExpr146}}, []modelvalue.Binding{})
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr138}, {Name: "targetLanguage", Expr: modelExpr139}, {Name: "languageUsable", Expr: modelExpr140}, {Name: "parts", Expr: modelExpr141}}, []modelvalue.Binding{})
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr148}, {Name: "remainingImplementation", Expr: modelExpr149}, {Name: "affectedParts", Expr: modelExpr150}, {Name: "unresolvedDependencies", Expr: modelExpr151}, {Name: "blockers", Expr: modelExpr152}, {Name: "replyLanguage", Expr: modelExpr153}, {Name: "incomplete", Expr: modelExpr154}}, []modelvalue.Binding{})
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr137}, {Name: "expected", Expr: modelExpr147}}, []modelvalue.Binding{})
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr164, modelExpr165)
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr161}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr162}, {Name: "fullFileKeys", Expr: modelExpr163}, {Name: "fallbackFileKeys", Expr: modelExpr166}, {Name: "missingDependencies", Expr: modelExpr167}}, []modelvalue.Binding{})
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr157}, {Name: "targetLanguage", Expr: modelExpr158}, {Name: "languageUsable", Expr: modelExpr159}, {Name: "parts", Expr: modelExpr160}}, []modelvalue.Binding{})
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "returnedFiles", Expr: modelExpr169}, {Name: "remainingImplementation", Expr: modelExpr170}, {Name: "affectedParts", Expr: modelExpr171}, {Name: "unresolvedDependencies", Expr: modelExpr172}, {Name: "blockers", Expr: modelExpr173}, {Name: "replyLanguage", Expr: modelExpr174}, {Name: "incomplete", Expr: modelExpr175}}, []modelvalue.Binding{})
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr156}, {Name: "expected", Expr: modelExpr168}}, []modelvalue.Binding{})
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "accepted", nil
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "", nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC01Simulation::UC01SimulationEvidence", []modelvalue.Binding{{Name: "scenario", Expr: modelExpr177}, {Name: "outcome", Expr: modelExpr178}, {Name: "reason", Expr: modelExpr179}}, []modelvalue.Binding{})
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "blocked", nil
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario evidence is for a different revision", nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution timed out", nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution is unavailable", nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agreed simulation did not complete with expected behaviour", nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr199)
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "completed", nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr198, modelExpr200)
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedBehaviourObserved", modelExpr203)
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr202)
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr197, modelExpr201)
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr206)
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr205, modelExpr207)
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr210)
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr209, modelExpr211)
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr218)
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr220)
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr217, modelExpr219)
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr223)
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr225)
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr222, modelExpr224)
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr216, modelExpr221)
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr228)
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr230)
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr227, modelExpr229)
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr215, modelExpr226)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr214)
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedRevision", modelExpr232)
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetRevision")
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "left", Expr: modelExpr231}, {Name: "right", Expr: modelExpr233}})
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr213)
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requester")
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "engineer", nil
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr235, modelExpr236)
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scenario")
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRevision")
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executeRequestedSimulation")
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidence", modelExpr242)
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agent", nil
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr245)
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr248)
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr247, modelExpr249)
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr251, modelExpr252)
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr256)
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr255, modelExpr257, modelExpr258)
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr254}, {Name: "unresolvedSelection", Expr: modelExpr259}, {Name: "unresolvedCategories", Expr: modelExpr260}}, []modelvalue.Binding{})
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr262}, {Name: "unresolvedSelection", Expr: modelExpr263}, {Name: "unresolvedCategories", Expr: modelExpr264}}, []modelvalue.Binding{})
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr267)
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr271)
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr270, modelExpr272)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr269(scope)
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr266, modelExpr268)
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr274)
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr280)
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr279)
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr278, modelExpr281, modelExpr282)
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr286)
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr285)
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr284, modelExpr287, modelExpr288)
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr292)
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr291)
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr290, modelExpr293, modelExpr294)
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr298)
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr297)
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr296, modelExpr299, modelExpr300)
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr304)
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr303)
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr302, modelExpr305, modelExpr306)
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr277, modelExpr283, modelExpr289, modelExpr295, modelExpr301)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr276)
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr307}})
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr309}, {Name: "unresolvedSelection", Expr: modelExpr310}, {Name: "unresolvedCategories", Expr: modelExpr311}}, []modelvalue.Binding{})
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr316)
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr315)
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr319)
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr318)
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr322)
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr321)
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr325)
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr324)
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr328)
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr327)
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr313}, {Name: "folders", Expr: modelExpr314}, {Name: "modules", Expr: modelExpr317}, {Name: "internalParts", Expr: modelExpr320}, {Name: "interfaces", Expr: modelExpr323}, {Name: "dependencies", Expr: modelExpr326}}, []modelvalue.Binding{})
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr331)
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr333)
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr330, modelExpr332)
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr335)
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr337)
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr339)
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedModel", modelExpr341)
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr343)
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr347)
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr349)
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr346, modelExpr348)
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
	return modelvalue.Project(scope, "failure", modelExpr356)
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr355)
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr360)
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr359)
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr363)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr362)
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr358, modelExpr361, modelExpr364)
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr368)
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr367)
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr371)
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr370)
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr366, modelExpr369, modelExpr372)
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr376)
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr375)
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr379)
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr378)
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr374, modelExpr377, modelExpr380)
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr384)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr383)
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr388)
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr387)
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr390)
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr386, modelExpr389)
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr382, modelExpr385, modelExpr391)
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr395)
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr394)
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr398)
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr397)
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr393, modelExpr396, modelExpr399)
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr403)
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr402)
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr406)
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr405)
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr401, modelExpr404, modelExpr407)
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr411)
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr410)
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr414)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr413)
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr409, modelExpr412, modelExpr415)
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr419)
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr418)
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr422)
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr421)
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr417, modelExpr420, modelExpr423)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr427)
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr426)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr430)
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr429)
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr425, modelExpr428, modelExpr431)
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr351}, {Name: "hasFailure", Expr: modelExpr354}, {Name: "why", Expr: modelExpr357}, {Name: "selection", Expr: modelExpr365}, {Name: "categories", Expr: modelExpr373}, {Name: "correctUse", Expr: modelExpr381}, {Name: "folders", Expr: modelExpr392}, {Name: "modules", Expr: modelExpr400}, {Name: "internalParts", Expr: modelExpr408}, {Name: "interfaces", Expr: modelExpr416}, {Name: "dependencies", Expr: modelExpr424}}, []modelvalue.Binding{})
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr433)
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr435)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr437)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr440)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr439)
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr442)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr447)
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr449)
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr451)
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr454)
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr456)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr453, modelExpr455)
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "scaffold", modelExpr458)
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr460)
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr464)
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr466)
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr463, modelExpr465)
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr469)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr468)
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr472)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr471)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr476)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "owningComponents", modelExpr481)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "componentName", modelExpr483)
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr480, modelExpr482)
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::DirectoryPlacement", []modelvalue.Binding{{Name: "segments", Expr: modelExpr479}}, []modelvalue.Binding{})
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr478(scope)
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "component", modelExpr475, modelExpr477)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::RepositoryScaffold", []modelvalue.Binding{{Name: "directories", Expr: modelExpr474}}, []modelvalue.Binding{})
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr485)
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr487)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "deriveScaffold")
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutResult", modelExpr489)
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr491)
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr493)
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr499)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fullFileKeys", modelExpr501)
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr503)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr498, modelExpr500, modelExpr502)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr497(scope)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr495, modelExpr496)
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr510)
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr509)
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr513)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr512)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr508, modelExpr511)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr507(scope)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr505, modelExpr506)
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partName", modelExpr516)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDependencies", modelExpr519)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetLanguage")
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr531)
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr530)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr529(scope)
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr527, modelExpr528)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr526)
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr535}})
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr539)
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty generation scope", nil
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "model gaps", nil
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr538, modelExpr540, modelExpr541)
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr546)
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr549)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr548)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr545, modelExpr547)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr544)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr550}})
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr552)
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr543, modelExpr551)
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr555}})
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr558)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr557)
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr554, modelExpr556)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr560)
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr565)
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr568)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr567)
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr564, modelExpr566)
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr571)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr570)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr563, modelExpr569)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr575)
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr574)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr578)
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "remainingImplementation", modelExpr577)
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr581)
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affectedParts", modelExpr580)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr584)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedDependencies", modelExpr583)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr587)
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr586)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr590)
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "replyLanguage", modelExpr589)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr593)
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr592)
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr596)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr599)
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr612)
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr614)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr611, modelExpr613)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr619, modelExpr620)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr618(scope)
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr616, modelExpr617)
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr610, modelExpr615)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr609)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "returnedFiles")
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr624)
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr623)
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr621}, {Name: "expected", Expr: modelExpr622}})
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "remainingImplementation")
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr629)
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "remainingImplementation", modelExpr628)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr626}, {Name: "expected", Expr: modelExpr627}})
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr608, modelExpr625)
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "affectedParts")
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr634)
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affectedParts", modelExpr633)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr631}, {Name: "expected", Expr: modelExpr632}})
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr607, modelExpr630)
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedDependencies")
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr639)
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedDependencies", modelExpr638)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr636}, {Name: "expected", Expr: modelExpr637}})
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr606, modelExpr635)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blockers")
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr644)
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr643)
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr641}, {Name: "expected", Expr: modelExpr642}})
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr605, modelExpr640)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "replyLanguage")
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr649)
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "replyLanguage", modelExpr648)
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr646}, {Name: "expected", Expr: modelExpr647}})
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr604, modelExpr645)
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "incomplete")
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr654)
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr653)
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr651, modelExpr652)
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr603, modelExpr650)
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr602, modelExpr655, modelExpr656)
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr598, modelExpr600, modelExpr601)
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr659)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr661)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr658, modelExpr660)
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "parts", modelExpr663)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targetLanguage", modelExpr665)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr670)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr669, modelExpr671, modelExpr672)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr675)
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr674, modelExpr676, modelExpr677)
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr668, modelExpr673)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{{Name: "blockers", Expr: modelExpr667}}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr535}})
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "generate")
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr679)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC01Simulation::ExecuteSimulation\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}], \"finals\": [2], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::ExecuteSimulation\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue\"}}, {\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue\"}}]}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"accepted\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::accepted\"}, {\"name\": \"blocked\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::blocked\"}, {\"name\": \"completed\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::completed\"}, {\"name\": \"disposition\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::disposition\"}, {\"name\": \"expectedBehaviourObserved\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::expectedBehaviourObserved\"}, {\"name\": \"failed\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::failed\"}, {\"name\": \"observedRevision\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::observedRevision\"}, {\"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::requested\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::targetRevision\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::timedOut\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::timedOut\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::unavailable\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::unavailable\"}], \"writes\": [{\"name\": \"outcome\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::outcome\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::reason\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runScenario\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"]}], \"scope\": \"SysengUC01Simulation::ExecuteSimulation\"}, \"SysengUC01Simulation::RunEarlySimulation\": {\"attributes\": [{\"name\": \"requester\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 3, \"target\": 5}, {\"source\": 4, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation___4014_pguard\"}, \"source\": 5, \"target\": 0}, {\"else\": true, \"source\": 5, \"target\": 2}], \"finals\": [2], \"initial\": 4, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::RunEarlySimulation\", \"nodes\": [{\"features\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::currentRevision\"}, {\"name\": \"scenario\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::scenario\"}], \"writes\": [{\"local\": true, \"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::requested\"}, {\"name\": \"runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::targetRevision\"}]}, \"id\": 0, \"kind\": \"action usage\", \"name\": \"executeRequestedSimulation\", \"performs\": [\"SysengUC01Simulation::ExecuteSimulation\"], \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executeRequestedSimulation\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}], \"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"reportScenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"clearPrevious\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"engineer\", \"symbol\": \"SysengUC01Drafts::UC01Actor::engineer\"}, {\"name\": \"requester\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::requester\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"requestRoute\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requester\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"currentRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"earlyEvidence\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue\"}}], \"scope\": \"SysengUC01Simulation::RunEarlySimulation\"}, \"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}], \"finals\": [4, 8, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportReadBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"determineLayout\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::determineLayout\"}, {\"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"layoutRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportLayoutBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"componentName\"}, {\"name\": \"components\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::components\"}, {\"name\": \"owningComponents\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"deriveScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"deriveScaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}], \"writes\": [{\"name\": \"scaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::scaffold\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"returnScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"direction\": \"out\", \"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"}, \"SysengUC05Generation::GenerateSupportedFiles\": {\"attributes\": [{\"name\": \"targetLanguage\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"supported\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"name\": \"gaps\", \"optional\": true, \"types\": [\"SysengUC05Evidence::PartEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4019_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 8}, {\"source\": 7, \"target\": 8}, {\"source\": 8, \"target\": 9}], \"finals\": [4, 9], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Generation::GenerateSupportedFiles\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0\"}, \"text\": \"reply.affectedParts\"}, \"kind\": \"assign\", \"name\": \"affectedParts\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0\"}, \"text\": \"reply.unresolvedDependencies\"}, \"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"fallbackFileKeys\"}, {\"name\": \"fullFileKeys\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"missingDependencies\"}, {\"name\": \"p\"}, {\"name\": \"partName\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"affectedParts\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}, {\"name\": \"unresolvedDependencies\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"assessOutputs\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"supportRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0\"}, \"text\": \"reply.blockers\"}, \"kind\": \"assign\", \"name\": \"blockers\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"blockers\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportZeroFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_ptarget_pa0\"}, \"text\": \"reply.returnedFiles\"}, \"kind\": \"assign\", \"name\": \"returnedFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_ptarget_pa0\"}, \"text\": \"reply.replyLanguage\"}, \"kind\": \"assign\", \"name\": \"replyLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_ptarget_pa0\"}, \"text\": \"reply.remainingImplementation\"}, \"kind\": \"assign\", \"name\": \"remainingImplementation\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"p\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}, {\"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::targetLanguage\"}], \"writes\": [{\"name\": \"remainingImplementation\"}, {\"name\": \"replyLanguage\"}, {\"name\": \"returnedFiles\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generateFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"gapRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0\"}, \"text\": \"reply.incomplete\"}, \"kind\": \"assign\", \"name\": \"incomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"incomplete\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"markIncomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"deliver\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::deliver\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"parts\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::PartEvidence\"]}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::GenerationReply\"], \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue\"}}], \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\"}, \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\"}, \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\"}, \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\"}, \"SysengUC05Workflow::GenerateSourceCodeWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow___408_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportInputBlockers\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"parts\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"SysengUC05Evidence::PartEvidence\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"parts\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}, {\"name\": \"targetLanguage\"}], \"writes\": [{\"local\": true, \"name\": \"parts\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::parts\"}, {\"local\": true, \"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::targetLanguage\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generate\", \"performs\": [\"SysengUC05Generation::GenerateSupportedFiles\"], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"generate\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnResult\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Lifecycle::GenerationRequest\"]}, {\"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC03Lifecycle::GenerationRequest\"}}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::currentRequest\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::intendedUse\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::selection\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::submittedModel\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::selectionKey\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"run\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structure\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"structureReturned\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structureReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"failureReported\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failureReported\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submission\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"], \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submission\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::submission\"}], \"writes\": [{\"local\": true, \"name\": \"submitted\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run::submitted\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"run\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"name\": \"scaffold\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blocker\"}, {\"name\": \"scaffold\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffold\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"executing\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"scaffoldReturned\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffoldReturned\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"generationBlocked\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::generationBlocked\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC05Evidence::SourceRequest\"}}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverSupported\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard\"}, \"name\": \"deliverSupported\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverPartial\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard\"}, \"name\": \"deliverPartial\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 4}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reportBlocker\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard\"}, \"name\": \"reportBlocker\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 5}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::currentRequest\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"delivered\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::delivered\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"deliveredIncomplete\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliveredIncomplete\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::blocked\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC0501(t *testing.T) {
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
		{"completeWithStub", "Stage9UC05Fixtures__completeWithStub_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"incomplete\": false, \"remainingImplementation\": [\"adapter.h\"], \"replyLanguage\": \"C\", \"returnedFiles\": [\"core.c\", \"core.h\", \"adapter.h\"], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"correctedRust", "Stage9UC05Fixtures__correctedRust_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": \"Rust\", \"returnedFiles\": [\"main.rs\"], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput", slots, providers)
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
