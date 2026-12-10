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
	"Stage9UC05Fixtures__blockedParts_pvalue":                                                            modelExpr0,
	"Stage9UC05Fixtures__bothInputBlockers_pvalue":                                                       modelExpr18,
	"Stage9UC05Fixtures__completeWithStub_pvalue":                                                        modelExpr33,
	"Stage9UC05Fixtures__correctedRust_pvalue":                                                           modelExpr83,
	"Stage9UC05Fixtures__emptyScope_pvalue":                                                              modelExpr108,
	"Stage9UC05Fixtures__failedEmission_pvalue":                                                          modelExpr121,
	"Stage9UC05Fixtures__mixedParts_pvalue":                                                              modelExpr131,
	"Stage9UC05Fixtures__unreadable_pvalue":                                                              modelExpr166,
	"Stage9UC05Fixtures__unsupportedLanguage_pvalue":                                                     modelExpr184,
	"Stage9UC05Fixtures__wrongText_pvalue":                                                               modelExpr204,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                               modelExpr220,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                               modelExpr222,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                               modelExpr226,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                               modelExpr229,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                              modelExpr237,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                              modelExpr241,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                modelExpr249,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                               modelExpr251,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                               modelExpr284,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                modelExpr288,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard":                               modelExpr305,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue": modelExpr310,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue": modelExpr312,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue":  modelExpr314,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue":   modelExpr316,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue": modelExpr318,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue":                            modelExpr320,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard":                                       modelExpr321,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                        modelExpr326,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                 modelExpr408,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                  modelExpr410,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                modelExpr412,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                               modelExpr414,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":         modelExpr417,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":           modelExpr419,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                 modelExpr420,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":            modelExpr421,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                         modelExpr422,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                         modelExpr424,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                 modelExpr426,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard":                               modelExpr428,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue":  modelExpr433,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue":  modelExpr435,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue":     modelExpr437,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard":                                       modelExpr438,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard":                               modelExpr443,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard":                                modelExpr446,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue":                modelExpr449,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue":           modelExpr460,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue":             modelExpr462,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue":                modelExpr464,
	"SysengUC05Generation__GenerateSupportedFiles___4014_pguard":                                         modelExpr466,
	"SysengUC05Generation__GenerateSupportedFiles___4022_pguard":                                         modelExpr468,
	"SysengUC05Generation__GenerateSupportedFiles___4030_pguard":                                         modelExpr470,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue":                           modelExpr472,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue":                           modelExpr482,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0":                      modelExpr492,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue":                           modelExpr493,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0":                      modelExpr495,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue":                           modelExpr496,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___400_pvalue":                            modelExpr498,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___401_ptarget_pa0":                       modelExpr500,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___401_pvalue":                            modelExpr501,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___402_ptarget_pa0":                       modelExpr503,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___402_pvalue":                            modelExpr504,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___403_ptarget_pa0":                       modelExpr505,
	"SysengUC05Generation__GenerateSupportedFiles__collectFiles___403_pvalue":                            modelExpr506,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue":                           modelExpr519,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0":                     modelExpr571,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue":                          modelExpr572,
	"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue":                                         modelExpr573,
	"SysengUC05Generation__GenerateSupportedFiles__reportEmissionFault___400_pvalue":                     modelExpr575,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0":                    modelExpr576,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue":                         modelExpr577,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard":                                modelExpr582,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard":                              modelExpr593,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue": modelExpr599,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue": modelExpr601,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___402_pvalue": modelExpr603,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___403_pvalue": modelExpr605,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__emission_pvalue":     modelExpr606,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":      modelExpr607,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard":                                 modelExpr608,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__reportExecutionFault_pguard":                          modelExpr618,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue":                            modelExpr620,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___401_pvalue":                            modelExpr622,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                           modelExpr624,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___4010_pvalue":                          modelExpr631,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                           modelExpr632,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                           modelExpr634,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                           modelExpr636,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                           modelExpr638,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue":                           modelExpr640,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue":                           modelExpr642,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue":                           modelExpr644,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___408_pvalue":                           modelExpr646,
	"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___409_pvalue":                           modelExpr648,
	"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__emission_pvalue":                       modelExpr650,
	"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue":                        modelExpr652,
	"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                  modelExpr654,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow___4011_pguard":                                       modelExpr799,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__emission_pvalue":                          modelExpr804,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue":                             modelExpr805,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue":                    modelExpr807,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue":                   modelExpr809,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue":                          modelExpr821,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___401_pvalue":                          modelExpr823,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___402_pvalue":                          modelExpr825,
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
	return "Dependent", nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "model gaps", nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "remainingImplementation", Expr: modelExpr12}, {Name: "affectedParts", Expr: modelExpr13}, {Name: "unresolvedDependencies", Expr: modelExpr14}, {Name: "blockers", Expr: modelExpr15}, {Name: "replyLanguage", Expr: modelExpr16}, {Name: "incomplete", Expr: modelExpr17}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr1}, {Name: "expected", Expr: modelExpr11}}, []modelvalue.Binding{})
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr20}, {Name: "targetLanguage", Expr: modelExpr21}, {Name: "languageUsable", Expr: modelExpr22}, {Name: "parts", Expr: modelExpr23}}, []modelvalue.Binding{})
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr29, modelExpr30)
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "remainingImplementation", Expr: modelExpr25}, {Name: "affectedParts", Expr: modelExpr26}, {Name: "unresolvedDependencies", Expr: modelExpr27}, {Name: "blockers", Expr: modelExpr28}, {Name: "replyLanguage", Expr: modelExpr31}, {Name: "incomplete", Expr: modelExpr32}}, []modelvalue.Binding{})
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr19}, {Name: "expected", Expr: modelExpr24}}, []modelvalue.Binding{})
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr43, modelExpr44)
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr40}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr41}, {Name: "fullFileKeys", Expr: modelExpr42}, {Name: "fallbackFileKeys", Expr: modelExpr45}, {Name: "missingDependencies", Expr: modelExpr46}}, []modelvalue.Binding{})
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Adapter", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Service", nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr48}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr49}, {Name: "fullFileKeys", Expr: modelExpr50}, {Name: "fallbackFileKeys", Expr: modelExpr51}, {Name: "missingDependencies", Expr: modelExpr52}}, []modelvalue.Binding{})
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr39, modelExpr47)
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr35}, {Name: "targetLanguage", Expr: modelExpr36}, {Name: "languageUsable", Expr: modelExpr37}, {Name: "parts", Expr: modelExpr38}}, []modelvalue.Binding{})
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int adapt(void);\n", nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr57}, {Name: "contents", Expr: modelExpr58}}, []modelvalue.Binding{})
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void) { return 1; }\n", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr60}, {Name: "contents", Expr: modelExpr61}}, []modelvalue.Binding{})
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void);\n", nil
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr63}, {Name: "contents", Expr: modelExpr64}}, []modelvalue.Binding{})
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr56, modelExpr59, modelExpr62)
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceEmission", []modelvalue.Binding{{Name: "files", Expr: modelExpr55}}, []modelvalue.Binding{})
}

var modelConstant0 = modelvalue.Constant(modelExpr54)

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant0(scope)
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void) { return 1; }\n", nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr69}, {Name: "contents", Expr: modelExpr70}}, []modelvalue.Binding{})
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void);\n", nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr72}, {Name: "contents", Expr: modelExpr73}}, []modelvalue.Binding{})
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int adapt(void);\n", nil
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr75}, {Name: "contents", Expr: modelExpr76}}, []modelvalue.Binding{})
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr68, modelExpr71, modelExpr74)
}

var modelConstant1 = modelvalue.Constant(modelExpr67)

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant1(scope)
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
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
	return "C", nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "files", Expr: modelExpr66}, {Name: "remainingImplementation", Expr: modelExpr77}, {Name: "affectedParts", Expr: modelExpr78}, {Name: "unresolvedDependencies", Expr: modelExpr79}, {Name: "blockers", Expr: modelExpr80}, {Name: "replyLanguage", Expr: modelExpr81}, {Name: "incomplete", Expr: modelExpr82}}, []modelvalue.Binding{})
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr34}, {Name: "emission", Expr: modelExpr53}, {Name: "expected", Expr: modelExpr65}}, []modelvalue.Binding{})
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Rust", nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Main", nil
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "main.rs", nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr89}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr90}, {Name: "fullFileKeys", Expr: modelExpr91}, {Name: "fallbackFileKeys", Expr: modelExpr92}, {Name: "missingDependencies", Expr: modelExpr93}}, []modelvalue.Binding{})
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr85}, {Name: "targetLanguage", Expr: modelExpr86}, {Name: "languageUsable", Expr: modelExpr87}, {Name: "parts", Expr: modelExpr88}}, []modelvalue.Binding{})
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "main.rs", nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fn main() {}\n", nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr96}, {Name: "contents", Expr: modelExpr97}}, []modelvalue.Binding{})
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceEmission", []modelvalue.Binding{{Name: "files", Expr: modelExpr95}}, []modelvalue.Binding{})
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "main.rs", nil
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fn main() {}\n", nil
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr100}, {Name: "contents", Expr: modelExpr101}}, []modelvalue.Binding{})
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
	return "Rust", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "files", Expr: modelExpr99}, {Name: "remainingImplementation", Expr: modelExpr102}, {Name: "affectedParts", Expr: modelExpr103}, {Name: "unresolvedDependencies", Expr: modelExpr104}, {Name: "blockers", Expr: modelExpr105}, {Name: "replyLanguage", Expr: modelExpr106}, {Name: "incomplete", Expr: modelExpr107}}, []modelvalue.Binding{})
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr84}, {Name: "emission", Expr: modelExpr94}, {Name: "expected", Expr: modelExpr98}}, []modelvalue.Binding{})
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr110}, {Name: "targetLanguage", Expr: modelExpr111}, {Name: "languageUsable", Expr: modelExpr112}, {Name: "parts", Expr: modelExpr113}}, []modelvalue.Binding{})
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty generation scope", nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "remainingImplementation", Expr: modelExpr115}, {Name: "affectedParts", Expr: modelExpr116}, {Name: "unresolvedDependencies", Expr: modelExpr117}, {Name: "blockers", Expr: modelExpr118}, {Name: "replyLanguage", Expr: modelExpr119}, {Name: "incomplete", Expr: modelExpr120}}, []modelvalue.Binding{})
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr109}, {Name: "expected", Expr: modelExpr114}}, []modelvalue.Binding{})
}

var modelConstant2 = modelvalue.Constant(modelExpr33)

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant2(scope)
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr123)
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant0(scope)
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr126)
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "emitter failed", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceEmission", []modelvalue.Binding{{Name: "files", Expr: modelExpr125}, {Name: "failure", Expr: modelExpr127}}, []modelvalue.Binding{})
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "emitter failed", nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "executionFault", Expr: modelExpr129}, {Name: "incomplete", Expr: modelExpr130}}, []modelvalue.Binding{})
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr122}, {Name: "emission", Expr: modelExpr124}, {Name: "expected", Expr: modelExpr128}}, []modelvalue.Binding{})
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr138}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr139}, {Name: "fullFileKeys", Expr: modelExpr140}, {Name: "fallbackFileKeys", Expr: modelExpr141}, {Name: "missingDependencies", Expr: modelExpr142}}, []modelvalue.Binding{})
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Adapter", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Service", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr144}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr145}, {Name: "fullFileKeys", Expr: modelExpr146}, {Name: "fallbackFileKeys", Expr: modelExpr147}, {Name: "missingDependencies", Expr: modelExpr148}}, []modelvalue.Binding{})
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr153, modelExpr154)
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr150}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr151}, {Name: "fullFileKeys", Expr: modelExpr152}, {Name: "fallbackFileKeys", Expr: modelExpr155}, {Name: "missingDependencies", Expr: modelExpr156}}, []modelvalue.Binding{})
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr137, modelExpr143, modelExpr149)
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr133}, {Name: "targetLanguage", Expr: modelExpr134}, {Name: "languageUsable", Expr: modelExpr135}, {Name: "parts", Expr: modelExpr136}}, []modelvalue.Binding{})
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant0(scope)
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant1(scope)
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "files", Expr: modelExpr159}, {Name: "remainingImplementation", Expr: modelExpr160}, {Name: "affectedParts", Expr: modelExpr161}, {Name: "unresolvedDependencies", Expr: modelExpr162}, {Name: "blockers", Expr: modelExpr163}, {Name: "replyLanguage", Expr: modelExpr164}, {Name: "incomplete", Expr: modelExpr165}}, []modelvalue.Binding{})
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr132}, {Name: "emission", Expr: modelExpr157}, {Name: "expected", Expr: modelExpr158}}, []modelvalue.Binding{})
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Dependent", nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Protocol", nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr172}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr173}, {Name: "fullFileKeys", Expr: modelExpr174}, {Name: "fallbackFileKeys", Expr: modelExpr175}, {Name: "missingDependencies", Expr: modelExpr176}}, []modelvalue.Binding{})
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr168}, {Name: "targetLanguage", Expr: modelExpr169}, {Name: "languageUsable", Expr: modelExpr170}, {Name: "parts", Expr: modelExpr171}}, []modelvalue.Binding{})
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "remainingImplementation", Expr: modelExpr178}, {Name: "affectedParts", Expr: modelExpr179}, {Name: "unresolvedDependencies", Expr: modelExpr180}, {Name: "blockers", Expr: modelExpr181}, {Name: "replyLanguage", Expr: modelExpr182}, {Name: "incomplete", Expr: modelExpr183}}, []modelvalue.Binding{})
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr167}, {Name: "expected", Expr: modelExpr177}}, []modelvalue.Binding{})
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Independent", nil
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr193, modelExpr194)
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::PartEvidence", []modelvalue.Binding{{Name: "partName", Expr: modelExpr190}, {Name: "behaviourAndDependenciesSpecified", Expr: modelExpr191}, {Name: "fullFileKeys", Expr: modelExpr192}, {Name: "fallbackFileKeys", Expr: modelExpr195}, {Name: "missingDependencies", Expr: modelExpr196}}, []modelvalue.Binding{})
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceRequest", []modelvalue.Binding{{Name: "modelReadable", Expr: modelExpr186}, {Name: "targetLanguage", Expr: modelExpr187}, {Name: "languageUsable", Expr: modelExpr188}, {Name: "parts", Expr: modelExpr189}}, []modelvalue.Binding{})
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "remainingImplementation", Expr: modelExpr198}, {Name: "affectedParts", Expr: modelExpr199}, {Name: "unresolvedDependencies", Expr: modelExpr200}, {Name: "blockers", Expr: modelExpr201}, {Name: "replyLanguage", Expr: modelExpr202}, {Name: "incomplete", Expr: modelExpr203}}, []modelvalue.Binding{})
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr185}, {Name: "expected", Expr: modelExpr197}}, []modelvalue.Binding{})
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant2(scope)
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr206)
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.c", nil
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void) { return 0; }\n", nil
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr210}, {Name: "contents", Expr: modelExpr211}}, []modelvalue.Binding{})
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "core.h", nil
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int ready(void);\n", nil
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr213}, {Name: "contents", Expr: modelExpr214}}, []modelvalue.Binding{})
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "adapter.h", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "int adapt(void);\n", nil
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengWorkflowContracts::SourceFile", []modelvalue.Binding{{Name: "path", Expr: modelExpr216}, {Name: "contents", Expr: modelExpr217}}, []modelvalue.Binding{})
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr209, modelExpr212, modelExpr215)
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::SourceEmission", []modelvalue.Binding{{Name: "files", Expr: modelExpr208}}, []modelvalue.Binding{})
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant2(scope)
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr219)
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "request", Expr: modelExpr205}, {Name: "emission", Expr: modelExpr207}, {Name: "expected", Expr: modelExpr218}}, []modelvalue.Binding{})
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr221)
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr224)
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr223, modelExpr225)
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr227, modelExpr228)
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr232)
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr231, modelExpr233, modelExpr234)
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr230}, {Name: "unresolvedSelection", Expr: modelExpr235}, {Name: "unresolvedCategories", Expr: modelExpr236}}, []modelvalue.Binding{})
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr238}, {Name: "unresolvedSelection", Expr: modelExpr239}, {Name: "unresolvedCategories", Expr: modelExpr240}}, []modelvalue.Binding{})
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr243)
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr247)
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr246, modelExpr248)
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr245(scope)
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr242, modelExpr244)
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr250)
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr256)
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr255)
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr254, modelExpr257, modelExpr258)
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr262)
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr261)
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr260, modelExpr263, modelExpr264)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr268)
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr267)
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr266, modelExpr269, modelExpr270)
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr274)
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr273)
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr272, modelExpr275, modelExpr276)
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr280)
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr279)
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr278, modelExpr281, modelExpr282)
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr253, modelExpr259, modelExpr265, modelExpr271, modelExpr277)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr252)
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr283}})
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr285}, {Name: "unresolvedSelection", Expr: modelExpr286}, {Name: "unresolvedCategories", Expr: modelExpr287}}, []modelvalue.Binding{})
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr292)
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr291)
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr295)
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr294)
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr298)
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr297)
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr301)
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr300)
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr304)
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr303)
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr289}, {Name: "folders", Expr: modelExpr290}, {Name: "modules", Expr: modelExpr293}, {Name: "internalParts", Expr: modelExpr296}, {Name: "interfaces", Expr: modelExpr299}, {Name: "dependencies", Expr: modelExpr302}}, []modelvalue.Binding{})
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr307)
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr309)
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr306, modelExpr308)
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr311)
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr313)
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr315)
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedModel", modelExpr317)
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr319)
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr323)
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr325)
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr322, modelExpr324)
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr329)
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr328)
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr332)
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr331)
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr336)
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr335)
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr339)
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr338)
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr334, modelExpr337, modelExpr340)
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr344)
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr343)
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr347)
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr346)
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr342, modelExpr345, modelExpr348)
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr352)
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr351)
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr355)
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr354)
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr350, modelExpr353, modelExpr356)
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr360)
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr359)
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr364)
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr363)
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr366)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr362, modelExpr365)
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr358, modelExpr361, modelExpr367)
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr371)
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr370)
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr374)
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr373)
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr369, modelExpr372, modelExpr375)
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr379)
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr378)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr382)
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr381)
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr377, modelExpr380, modelExpr383)
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr387)
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr386)
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr390)
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr389)
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr385, modelExpr388, modelExpr391)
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
	return modelvalue.Project(scope, "interfaces", modelExpr397)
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
	return modelvalue.Project(scope, "dependencies", modelExpr405)
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr401, modelExpr404, modelExpr407)
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr327}, {Name: "hasFailure", Expr: modelExpr330}, {Name: "why", Expr: modelExpr333}, {Name: "selection", Expr: modelExpr341}, {Name: "categories", Expr: modelExpr349}, {Name: "correctUse", Expr: modelExpr357}, {Name: "folders", Expr: modelExpr368}, {Name: "modules", Expr: modelExpr376}, {Name: "internalParts", Expr: modelExpr384}, {Name: "interfaces", Expr: modelExpr392}, {Name: "dependencies", Expr: modelExpr400}}, []modelvalue.Binding{})
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr409)
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr411)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr413)
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr416)
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr415)
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr418)
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr423)
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr425)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr427)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr430)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr432)
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr429, modelExpr431)
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "scaffold", modelExpr434)
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr436)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr440)
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr442)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr439, modelExpr441)
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr445)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr444)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr448)
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr447)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr452)
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "owningComponents", modelExpr457)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "componentName", modelExpr459)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr456, modelExpr458)
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::DirectoryPlacement", []modelvalue.Binding{{Name: "segments", Expr: modelExpr455}}, []modelvalue.Binding{})
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr454(scope)
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "component", modelExpr451, modelExpr453)
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::RepositoryScaffold", []modelvalue.Binding{{Name: "directories", Expr: modelExpr450}}, []modelvalue.Binding{})
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr461)
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr463)
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "deriveScaffold")
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutResult", modelExpr465)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr467)
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executionFault")
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr469)
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr471)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr477)
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fullFileKeys", modelExpr479)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr481)
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr476, modelExpr478, modelExpr480)
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr475(scope)
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr473, modelExpr474)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr488)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr487)
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr491)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr490)
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr486, modelExpr489)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr485(scope)
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr483, modelExpr484)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partName", modelExpr494)
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDependencies", modelExpr497)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr499)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "files")
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr502)
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetLanguage")
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr513)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr512)
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr511(scope)
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr509, modelExpr510)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr508)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "files")
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr517)
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr516, modelExpr518)
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr515(scope)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr507, modelExpr514)
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr522)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "source emission is missing", nil
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr527)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr526)
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr529)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "paths")
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr535)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr538)
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr537)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr534, modelExpr536)
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "paths")
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr546)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr550)
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr549, modelExpr551)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr548(scope)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "file", modelExpr545, modelExpr547)
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr544)
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr543, modelExpr552)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr542(scope)
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "path", modelExpr540, modelExpr541)
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr533, modelExpr539)
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr555)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "paths")
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr565)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr563, modelExpr564)
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr562(scope)
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr560, modelExpr561)
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr559)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr558, modelExpr566)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr557(scope)
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "file", modelExpr554, modelExpr556)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr532, modelExpr553)
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "emitted files do not match assessed paths", nil
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr531, modelExpr567, modelExpr568)
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr525, modelExpr528, modelExpr530)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr521, modelExpr523, modelExpr524)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr520)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "paths", Expr: modelExpr569}, {Name: "emission", Expr: modelExpr570}})
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr574}})
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr579)
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty generation scope", nil
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "model gaps", nil
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr578, modelExpr580, modelExpr581)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr586)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr589)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr588)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr585, modelExpr587)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr584)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr590}})
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr592)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr583, modelExpr591)
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr595}})
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr598)
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr597)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr594, modelExpr596)
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr600)
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr602)
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "executionFault", modelExpr604)
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "pendingEmission")
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr611)
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr614)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr613)
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr610, modelExpr612)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr617)
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr616)
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr609, modelExpr615)
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executionFault")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr619)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "input")
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr621)
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "input")
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emission", modelExpr623)
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr627)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr626)
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr629)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr574}})
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr625, modelExpr628, modelExpr630)
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr633)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "executionFault", modelExpr635)
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr637)
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "remainingImplementation", modelExpr639)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affectedParts", modelExpr641)
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedDependencies", modelExpr643)
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr645)
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "replyLanguage", modelExpr647)
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr649)
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emission", modelExpr651)
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr653)
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr656)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "executionFault", modelExpr663)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr662)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr668)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "files")
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr670)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr667, modelExpr669)
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr673)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr672)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr666, modelExpr671)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr678)
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr680)
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr677, modelExpr679)
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr685, modelExpr686)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr684(scope)
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr682, modelExpr683)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr676, modelExpr681)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr675)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executionFault")
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "executionFault", modelExpr689)
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr687}, {Name: "expected", Expr: modelExpr688}})
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr665, modelExpr674)
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr692)
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executionFault")
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr703)
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr709)
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr711)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr708, modelExpr710)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr723)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "want")
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr725)
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr722, modelExpr724)
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr728)
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "want")
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr730)
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr727, modelExpr729)
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr721, modelExpr726)
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr720(scope)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "want", modelExpr718, modelExpr719)
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr717)
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr716, modelExpr731)
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr715(scope)
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "file", modelExpr713, modelExpr714)
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr707, modelExpr712)
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr743)
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "want")
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr745)
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr742, modelExpr744)
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "file")
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr748)
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "want")
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr750)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr747, modelExpr749)
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr741, modelExpr746)
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr740(scope)
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "file", modelExpr738, modelExpr739)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr737)
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr736, modelExpr751)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr735(scope)
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "want", modelExpr733, modelExpr734)
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr706, modelExpr732)
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr705)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "files")
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr754)
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr752}, {Name: "expected", Expr: modelExpr753}})
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr702, modelExpr704)
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr757)
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr760)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr759)
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr756}, {Name: "expected", Expr: modelExpr758}})
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr701, modelExpr755)
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "remainingImplementation", modelExpr763)
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "remainingImplementation", modelExpr765)
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr762}, {Name: "expected", Expr: modelExpr764}})
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr700, modelExpr761)
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affectedParts", modelExpr768)
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affectedParts", modelExpr770)
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr767}, {Name: "expected", Expr: modelExpr769}})
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr699, modelExpr766)
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedDependencies", modelExpr773)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedDependencies", modelExpr775)
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr772}, {Name: "expected", Expr: modelExpr774}})
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr698, modelExpr771)
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr778)
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr780)
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr777}, {Name: "expected", Expr: modelExpr779}})
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr697, modelExpr776)
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "replyLanguage", modelExpr783)
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "replyLanguage", modelExpr785)
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr782}, {Name: "expected", Expr: modelExpr784}})
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr696, modelExpr781)
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr788)
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr790)
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr787, modelExpr789)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr695, modelExpr786)
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr691, modelExpr693, modelExpr694)
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr661, modelExpr664, modelExpr690)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr660)
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr792)
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr794)
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "files")
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executionFault")
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "expected", Expr: modelExpr791}, {Name: "reply", Expr: modelExpr793}, {Name: "files", Expr: modelExpr795}, {Name: "executionFault", Expr: modelExpr796}})
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr659, modelExpr797, modelExpr798)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr655, modelExpr657, modelExpr658)
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr801)
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr803)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr800, modelExpr802)
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "emission")
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "parts", modelExpr806)
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targetLanguage", modelExpr808)
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr813)
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr812, modelExpr814, modelExpr815)
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr818)
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr817, modelExpr819, modelExpr820)
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr811, modelExpr816)
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{{Name: "blockers", Expr: modelExpr810}}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr574}})
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "generate")
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr822)
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "generate")
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "files", modelExpr824)
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "generate")
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "executionFault", modelExpr826)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}], \"finals\": [4, 8, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportReadBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"determineLayout\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::determineLayout\"}, {\"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"layoutRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportLayoutBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"componentName\"}, {\"name\": \"components\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::components\"}, {\"name\": \"owningComponents\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"deriveScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"deriveScaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}], \"writes\": [{\"name\": \"scaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::scaffold\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"returnScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"direction\": \"out\", \"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"}, \"SysengUC05Generation::GenerateSupportedFiles\": {\"attributes\": [{\"name\": \"targetLanguage\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"executionFault\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"supported\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"name\": \"gaps\", \"optional\": true, \"types\": [\"SysengUC05Evidence::PartEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4014_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4022_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4030_pguard\"}, \"source\": 10, \"target\": 11}, {\"else\": true, \"source\": 10, \"target\": 12}, {\"source\": 11, \"target\": 12}, {\"source\": 12, \"target\": 13}], \"finals\": [4, 8, 13], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Generation::GenerateSupportedFiles\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0\"}, \"text\": \"reply.affectedParts\"}, \"kind\": \"assign\", \"name\": \"affectedParts\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0\"}, \"text\": \"reply.unresolvedDependencies\"}, \"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"fallbackFileKeys\"}, {\"name\": \"fullFileKeys\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"missingDependencies\"}, {\"name\": \"p\"}, {\"name\": \"partName\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"affectedParts\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}, {\"name\": \"unresolvedDependencies\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"assessOutputs\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"supportRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0\"}, \"text\": \"reply.blockers\"}, \"kind\": \"assign\", \"name\": \"blockers\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"blockers\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportZeroFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"executionFault\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"emission\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::emission\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}], \"writes\": [{\"name\": \"executionFault\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::executionFault\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generateFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\"}, {\"footprint\": {\"reads\": [{\"name\": \"executionFault\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::executionFault\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"emissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportEmissionFault\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportEmissionFault___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportEmissionFault\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportEmissionFault\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"files\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::collectFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___401_ptarget_pa0\"}, \"text\": \"reply.returnedFiles\"}, \"kind\": \"assign\", \"name\": \"returnedFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::collectFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___402_ptarget_pa0\"}, \"text\": \"reply.replyLanguage\"}, \"kind\": \"assign\", \"name\": \"replyLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::collectFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___403_ptarget_pa0\"}, \"text\": \"reply.remainingImplementation\"}, \"kind\": \"assign\", \"name\": \"remainingImplementation\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::collectFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__collectFiles___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"emission\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::emission\"}, {\"name\": \"files\"}, {\"name\": \"files\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::files\"}, {\"name\": \"p\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"path\"}, {\"name\": \"path\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}, {\"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::targetLanguage\"}], \"writes\": [{\"name\": \"files\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::files\"}, {\"name\": \"remainingImplementation\"}, {\"name\": \"replyLanguage\"}, {\"name\": \"returnedFiles\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"collectFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::collectFiles\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}]}, \"id\": 10, \"kind\": \"decision\", \"name\": \"gapRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0\"}, \"text\": \"reply.incomplete\"}, \"kind\": \"assign\", \"name\": \"incomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"incomplete\"}]}, \"id\": 11, \"kind\": \"action usage\", \"name\": \"markIncomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\"}, {\"footprint\": {}, \"id\": 12, \"kind\": \"action usage\", \"name\": \"deliver\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::deliver\"}, {\"footprint\": {}, \"id\": 13, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"parts\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::PartEvidence\"]}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"emission\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::SourceEmission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::GenerationReply\"], \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue\"}}, {\"direction\": \"out\", \"name\": \"files\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"direction\": \"out\", \"name\": \"executionFault\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\"}, \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\": {\"attributes\": [{\"direction\": \"\", \"name\": \"observedReply\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"emission\", \"types\": [\"SysengUC05Evidence::SourceEmission\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__emission_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"files\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"executionFault\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___408_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___409_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___4010_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"files\", \"optional\": true, \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"direction\": \"out\", \"name\": \"executionFault\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckCompleteSupportedSourceOutput\"}, \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\": {\"attributes\": [{\"direction\": \"\", \"name\": \"observedReply\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"emission\", \"types\": [\"SysengUC05Evidence::SourceEmission\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__emission_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"files\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"executionFault\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___408_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___409_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___4010_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"files\", \"optional\": true, \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"direction\": \"out\", \"name\": \"executionFault\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckPartialAndZeroFileGeneration\"}, \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\": {\"attributes\": [{\"direction\": \"\", \"name\": \"observedReply\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"emission\", \"types\": [\"SysengUC05Evidence::SourceEmission\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__exercise__emission_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"files\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"executionFault\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"returnedFiles\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"remainingImplementation\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"affectedParts\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blockers\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"replyLanguage\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___408_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"incomplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___409_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__endScope___4010_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC05VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC05VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"returnedFiles\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"remainingImplementation\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"affectedParts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"unresolvedDependencies\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"blockers\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"replyLanguage\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"incomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"files\", \"optional\": true, \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"direction\": \"out\", \"name\": \"executionFault\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC05VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC05VerificationExecutionCases::CheckUnusableCodeGenerationInputs\"}, \"SysengUC05Workflow::GenerateSourceCodeWorkflow\": {\"attributes\": [{\"name\": \"executionFault\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportInputBlockers\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"parts\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"SysengUC05Evidence::PartEvidence\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue\"}}, {\"direction\": \"in\", \"name\": \"emission\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"SysengUC05Evidence::SourceEmission\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__emission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"emission\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::emission\"}, {\"name\": \"parts\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}, {\"name\": \"targetLanguage\"}], \"writes\": [{\"local\": true, \"name\": \"emission\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::emission\"}, {\"local\": true, \"name\": \"parts\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::parts\"}, {\"local\": true, \"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::targetLanguage\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generate\", \"performs\": [\"SysengUC05Generation::GenerateSupportedFiles\"], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"files\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"executionFault\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___402_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executionFault\"}, {\"name\": \"files\"}, {\"name\": \"generate\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"executionFault\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::executionFault\"}, {\"name\": \"files\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::files\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnResult\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"direction\": \"in\", \"name\": \"emission\", \"optional\": true, \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::SourceEmission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}, {\"direction\": \"out\", \"name\": \"files\", \"optional\": true, \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"direction\": \"out\", \"name\": \"executionFault\", \"optional\": true, \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01DraftEffectInterface::UC01DraftWriteDisposition\", \"SysengUC01DraftValidationInterface::UC01DraftRegistrationDisposition\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01EarlySimulationInterface::EarlySimulationLaunchLane\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01GovernedDraftOrderObservations::UC01DraftWriteObservation\", \"SysengUC01NativeEarlySimulationAnalysis::EarlySimulationMechanism\", \"SysengUC01NativeEarlySimulationAnalysis::MechanismAssessment\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioRetirementCause\", \"SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC05SourceEvidenceInterface::GoModuleStatus\", \"SysengUC05SourceEvidenceInterface::SourceExpressionForm\", \"SysengUC08NativeExecutionInterface::NativeScenarioFrameKind\", \"SysengUC08NativeExecutionInterface::NativeScenarioObservationKind\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Lifecycle::GenerationRequest\"]}, {\"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC03Lifecycle::GenerationRequest\"}}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::currentRequest\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::intendedUse\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::selection\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::submittedModel\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::selectionKey\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"run\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structure\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"structureReturned\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structureReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"failureReported\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failureReported\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submission\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"], \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submission\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::submission\"}], \"writes\": [{\"local\": true, \"name\": \"submitted\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run::submitted\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"run\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"name\": \"scaffold\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blocker\"}, {\"name\": \"scaffold\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffold\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"executing\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"scaffoldReturned\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffoldReturned\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"generationBlocked\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::generationBlocked\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"name\": \"pendingEmission\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::SourceEmission\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}, {\"name\": \"files\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengWorkflowContracts::SourceFile\"]}, {\"name\": \"executionFault\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"pendingEmission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___401_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"input\", \"signalType\": \"SysengUC05Lifecycle::SourceInvocationInput\"}}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverSupported\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard\"}, \"name\": \"deliverSupported\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverPartial\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard\"}, \"name\": \"deliverPartial\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 4}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reportBlocker\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard\"}, \"name\": \"reportBlocker\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 5}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reportExecutionFault\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__reportExecutionFault_pguard\"}, \"name\": \"reportExecutionFault\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 6}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"emission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC05Evidence::SourceEmission\"], \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__emission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::currentRequest\"}, {\"name\": \"pendingEmission\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::pendingEmission\"}], \"writes\": [{\"local\": true, \"name\": \"emission\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run::emission\"}, {\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"files\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"executionFault\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"pendingEmission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___403_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executionFault\"}, {\"name\": \"files\"}, {\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"executionFault\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::executionFault\"}, {\"name\": \"files\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::files\"}, {\"name\": \"pendingEmission\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::pendingEmission\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"delivered\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::delivered\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"deliveredIncomplete\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliveredIncomplete\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::blocked\"}, {\"id\": 6, \"kind\": \"state\", \"name\": \"executionFailed\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::executionFailed\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01EarlySimulationInterface::EarlySimulationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC01EarlySimulationInterface::RequestEarlySimulation\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC05VerificationExecution::ExpectedReply\": [\"SysengUC05VerificationEvidence::ExpectedSourceGenerationResult\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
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
		{"completeWithStub", "Stage9UC05Fixtures__completeWithStub_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"executionFault\": null, \"files\": 3, \"incomplete\": false, \"remainingImplementation\": [\"adapter.h\"], \"replyLanguage\": \"C\", \"returnedFiles\": [\"adapter.h\", \"core.c\", \"core.h\"], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"wrongText", "Stage9UC05Fixtures__wrongText_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"executionFault\": null, \"files\": 3, \"incomplete\": false, \"remainingImplementation\": [\"adapter.h\"], \"replyLanguage\": \"C\", \"returnedFiles\": [\"core.c\", \"core.h\", \"adapter.h\"], \"unresolvedDependencies\": [], \"verdict\": \"fail\"}", "null"}, {"failedEmission", "Stage9UC05Fixtures__failedEmission_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"executionFault\": \"emitter failed\", \"files\": 0, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": [], \"returnedFiles\": [], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"}, {"correctedRust", "Stage9UC05Fixtures__correctedRust_pvalue", "{\"affectedParts\": [], \"blockers\": [], \"captureComplete\": true, \"executionFault\": null, \"files\": 1, \"incomplete\": false, \"remainingImplementation\": [], \"replyLanguage\": \"Rust\", \"returnedFiles\": [\"main.rs\"], \"unresolvedDependencies\": [], \"verdict\": \"pass\"}", "null"},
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
				if slot == "files" {
					if _, present := result.Slots[slot]; !present {
						t.Fatal("files observation is missing")
					}
					var count int
					if err := json.Unmarshal(want, &count); err != nil {
						t.Fatal(err)
					}
					var files modelvalue.Sequence
					switch value := raw.(type) {
					case nil:
					case modelvalue.Sequence:
						files = value
					case modelvalue.Record:
						files = modelvalue.Sequence{value}
					default:
						t.Fatalf("files observation is %T, want SourceFile records", value)
					}
					if len(files) != count {
						t.Fatalf("files observation contains %d records, want %d", len(files), count)
					}
					for i, file := range files {
						record, ok := file.(modelvalue.Record)
						if !ok || record.Type != "SysengWorkflowContracts::SourceFile" {
							t.Fatalf("files observation at %d is %#v, want a SourceFile record", i, file)
						}
					}
					continue
				}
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
