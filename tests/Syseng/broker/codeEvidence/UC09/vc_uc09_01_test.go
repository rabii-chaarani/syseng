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
	"Stage9UC09Fixtures__actionSelection_pvalue":                                                                     modelExpr0,
	"Stage9UC09Fixtures__freshAfterRefusal_pvalue":                                                                   modelExpr60,
	"Stage9UC09Fixtures__functionSelection_pvalue":                                                                   modelExpr120,
	"Stage9UC09Fixtures__inScope_pvalue":                                                                             modelExpr180,
	"Stage9UC09Fixtures__missing_pvalue":                                                                             modelExpr238,
	"Stage9UC09Fixtures__outOfScope_pvalue":                                                                          modelExpr298,
	"Stage9UC09Fixtures__unknownScope_pvalue":                                                                        modelExpr358,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                           modelExpr416,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                           modelExpr418,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                           modelExpr422,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                           modelExpr425,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                          modelExpr433,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                          modelExpr437,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                            modelExpr445,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                           modelExpr447,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                           modelExpr480,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                            modelExpr484,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                    modelExpr501,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                             modelExpr583,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                              modelExpr585,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                            modelExpr587,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                           modelExpr589,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                     modelExpr592,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                       modelExpr594,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                             modelExpr595,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                        modelExpr596,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                     modelExpr597,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                     modelExpr599,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                             modelExpr601,
	"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue":                                                  modelExpr603,
	"SysengUC06Context__BuildContext__reply___400_pvalue":                                                            modelExpr617,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard":                                          modelExpr628,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard":                                   modelExpr633,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue":                             modelExpr638,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue": modelExpr639,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue": modelExpr641,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue":     modelExpr643,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue":      modelExpr645,
	"SysengUC06Selection__ResolveFeature___4017_pguard":                                                              modelExpr647,
	"SysengUC06Selection__ResolveFeature___4018_pguard":                                                              modelExpr649,
	"SysengUC06Selection__ResolveFeature___409_pguard":                                                               modelExpr653,
	"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue":                                              modelExpr655,
	"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue":                                                modelExpr656,
	"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue":                                              modelExpr657,
	"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue":                                             modelExpr658,
	"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue":                                                modelExpr665,
	"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard":                                                   modelExpr668,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue":                                modelExpr671,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue":                                modelExpr673,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue":                                       modelExpr675,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue":                                      modelExpr676,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue":                               modelExpr678,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue":                                     modelExpr680,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard":                                                    modelExpr682,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr684,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue":          modelExpr686,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue":           modelExpr687,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue":           modelExpr688,
	"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard":                                                     modelExpr689,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue":                                 modelExpr691,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue":                                        modelExpr693,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue":                                           modelExpr731,
	"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                       modelExpr740,
	"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                       modelExpr743,
	"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                       modelExpr746,
	"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                       modelExpr749,
	"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                       modelExpr752,
	"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__candidates_pvalue":                                 modelExpr753,
	"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__endpoints_pvalue":                                  modelExpr755,
	"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__selection_pvalue":                                  modelExpr757,
	"SysengUC09VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                              modelExpr759,
	"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard":                                                       modelExpr801,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue":                                            modelExpr805,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue":                                            modelExpr808,
	"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue":                                               modelExpr809,
	"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue":                                  modelExpr811,
	"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue":                                      modelExpr813,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard":                                                  modelExpr820,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr830,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue":             modelExpr849,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue":          modelExpr850,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard":                                                   modelExpr851,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue":                                              modelExpr859,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue":                                              modelExpr896,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue":                                              modelExpr902,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue":                                           modelExpr916,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue":                                           modelExpr919,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue":                                           modelExpr925,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue":                                            modelExpr939,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue":                                            modelExpr952,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue":                                        modelExpr992,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue":                                        modelExpr997,
	"SysengUC12Assessment__AssessDependencies___4013_pguard":                                                         modelExpr1002,
	"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue":                                          modelExpr1007,
	"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue":                                           modelExpr1013,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue":                                       modelExpr1019,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue":                                       modelExpr1083,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue":                                       modelExpr1089,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue":              modelExpr1102,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue":           modelExpr1104,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue":       modelExpr1105,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard":                                                  modelExpr1106,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard":                                                   modelExpr1112,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue":                                  modelExpr1117,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue":                                  modelExpr1122,
	"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue":                                 modelExpr1143,
	"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue":                                          modelExpr1150,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue":                                      modelExpr1158,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue":                                        modelExpr1160,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue":                           modelExpr1162,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue":                                         modelExpr1164,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue":                                     modelExpr1166,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue":                                 modelExpr1167,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue":                modelExpr1168,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue":           modelExpr1175,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue":             modelExpr1176,
	"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard":                                                        modelExpr1177,
	"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard":                                                      modelExpr1181,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue":                                        modelExpr1185,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue":                                        modelExpr1212,
	"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue":                                              modelExpr1226,
	"SysengUC13Workflow__LocateEditTargets___4013_pguard":                                                            modelExpr1234,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue":                                               modelExpr1236,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue":                                               modelExpr1238,
	"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue":                                                  modelExpr1240,
	"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue":                                      modelExpr1241,
	"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue":                                             modelExpr1242,
	"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue":                                           modelExpr1243,
	"SysengUC14Examination__ExamineSources___407_pguard":                                                             modelExpr1244,
	"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue":                                       modelExpr1249,
	"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue":                                  modelExpr1250,
	"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition":                                          modelExpr1251,
	"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue":                                  modelExpr1254,
	"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition":                                          modelExpr1257,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0":                               modelExpr1260,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard":                                                     modelExpr1263,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0":                             modelExpr1266,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard":                                                   modelExpr1269,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue":                                      modelExpr1276,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0":                      modelExpr1277,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard":                                            modelExpr1280,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue":              modelExpr1287,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue":                  modelExpr1294,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue":                  modelExpr1296,
	"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue":                                 modelExpr1298,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard":                                                modelExpr1321,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard":                                                modelExpr1324,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard":                                                modelExpr1327,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard":                                                modelExpr1331,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue":                      modelExpr1335,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue":                                     modelExpr1337,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue":                                             modelExpr1338,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue":              modelExpr1339,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue":                          modelExpr1343,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue":                          modelExpr1345,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue":                         modelExpr1348,
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr4}, {Name: "endpointId", Expr: modelExpr5}, {Name: "endpointKind", Expr: modelExpr6}, {Name: "knownOutside", Expr: modelExpr7}}, []modelvalue.Binding{})
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr9}, {Name: "endpointId", Expr: modelExpr10}, {Name: "endpointKind", Expr: modelExpr11}, {Name: "knownOutside", Expr: modelExpr12}}, []modelvalue.Binding{})
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr14}, {Name: "endpointId", Expr: modelExpr15}, {Name: "endpointKind", Expr: modelExpr16}, {Name: "knownOutside", Expr: modelExpr17}}, []modelvalue.Binding{})
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr19}, {Name: "endpointId", Expr: modelExpr20}, {Name: "endpointKind", Expr: modelExpr21}, {Name: "knownOutside", Expr: modelExpr22}}, []modelvalue.Binding{})
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr24}, {Name: "endpointId", Expr: modelExpr25}, {Name: "endpointKind", Expr: modelExpr26}, {Name: "knownOutside", Expr: modelExpr27}}, []modelvalue.Binding{})
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr3, modelExpr8, modelExpr13, modelExpr18, modelExpr23)
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr30}, {Name: "actionId", Expr: modelExpr31}, {Name: "establishedInScope", Expr: modelExpr32}}, []modelvalue.Binding{})
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr34}, {Name: "actionId", Expr: modelExpr35}, {Name: "establishedInScope", Expr: modelExpr36}}, []modelvalue.Binding{})
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr38}, {Name: "actionId", Expr: modelExpr39}, {Name: "establishedInScope", Expr: modelExpr40}}, []modelvalue.Binding{})
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr42}, {Name: "actionId", Expr: modelExpr43}, {Name: "establishedInScope", Expr: modelExpr44}}, []modelvalue.Binding{})
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr46}, {Name: "actionId", Expr: modelExpr47}, {Name: "establishedInScope", Expr: modelExpr48}}, []modelvalue.Binding{})
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr50}, {Name: "actionId", Expr: modelExpr51}, {Name: "establishedInScope", Expr: modelExpr52}}, []modelvalue.Binding{})
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr29, modelExpr33, modelExpr37, modelExpr41, modelExpr45, modelExpr49)
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr55, modelExpr56)
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr54}, {Name: "clarificationFor", Expr: modelExpr57}, {Name: "traceGapFor", Expr: modelExpr58}, {Name: "outsideScopeFor", Expr: modelExpr59}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr1}, {Name: "endpoints", Expr: modelExpr2}, {Name: "candidates", Expr: modelExpr28}, {Name: "expected", Expr: modelExpr53}}, []modelvalue.Binding{})
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr64}, {Name: "endpointId", Expr: modelExpr65}, {Name: "endpointKind", Expr: modelExpr66}, {Name: "knownOutside", Expr: modelExpr67}}, []modelvalue.Binding{})
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr69}, {Name: "endpointId", Expr: modelExpr70}, {Name: "endpointKind", Expr: modelExpr71}, {Name: "knownOutside", Expr: modelExpr72}}, []modelvalue.Binding{})
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr74}, {Name: "endpointId", Expr: modelExpr75}, {Name: "endpointKind", Expr: modelExpr76}, {Name: "knownOutside", Expr: modelExpr77}}, []modelvalue.Binding{})
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr80(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr81(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr79}, {Name: "endpointId", Expr: modelExpr80}, {Name: "endpointKind", Expr: modelExpr81}, {Name: "knownOutside", Expr: modelExpr82}}, []modelvalue.Binding{})
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr84}, {Name: "endpointId", Expr: modelExpr85}, {Name: "endpointKind", Expr: modelExpr86}, {Name: "knownOutside", Expr: modelExpr87}}, []modelvalue.Binding{})
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr63, modelExpr68, modelExpr73, modelExpr78, modelExpr83)
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr90}, {Name: "actionId", Expr: modelExpr91}, {Name: "establishedInScope", Expr: modelExpr92}}, []modelvalue.Binding{})
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr94}, {Name: "actionId", Expr: modelExpr95}, {Name: "establishedInScope", Expr: modelExpr96}}, []modelvalue.Binding{})
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr98}, {Name: "actionId", Expr: modelExpr99}, {Name: "establishedInScope", Expr: modelExpr100}}, []modelvalue.Binding{})
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr102}, {Name: "actionId", Expr: modelExpr103}, {Name: "establishedInScope", Expr: modelExpr104}}, []modelvalue.Binding{})
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr106}, {Name: "actionId", Expr: modelExpr107}, {Name: "establishedInScope", Expr: modelExpr108}}, []modelvalue.Binding{})
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr110}, {Name: "actionId", Expr: modelExpr111}, {Name: "establishedInScope", Expr: modelExpr112}}, []modelvalue.Binding{})
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr89, modelExpr93, modelExpr97, modelExpr101, modelExpr105, modelExpr109)
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr115, modelExpr116)
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr114}, {Name: "clarificationFor", Expr: modelExpr117}, {Name: "traceGapFor", Expr: modelExpr118}, {Name: "outsideScopeFor", Expr: modelExpr119}}, []modelvalue.Binding{})
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr61}, {Name: "endpoints", Expr: modelExpr62}, {Name: "candidates", Expr: modelExpr88}, {Name: "expected", Expr: modelExpr113}}, []modelvalue.Binding{})
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr124}, {Name: "endpointId", Expr: modelExpr125}, {Name: "endpointKind", Expr: modelExpr126}, {Name: "knownOutside", Expr: modelExpr127}}, []modelvalue.Binding{})
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr129}, {Name: "endpointId", Expr: modelExpr130}, {Name: "endpointKind", Expr: modelExpr131}, {Name: "knownOutside", Expr: modelExpr132}}, []modelvalue.Binding{})
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr134}, {Name: "endpointId", Expr: modelExpr135}, {Name: "endpointKind", Expr: modelExpr136}, {Name: "knownOutside", Expr: modelExpr137}}, []modelvalue.Binding{})
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr139}, {Name: "endpointId", Expr: modelExpr140}, {Name: "endpointKind", Expr: modelExpr141}, {Name: "knownOutside", Expr: modelExpr142}}, []modelvalue.Binding{})
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr144}, {Name: "endpointId", Expr: modelExpr145}, {Name: "endpointKind", Expr: modelExpr146}, {Name: "knownOutside", Expr: modelExpr147}}, []modelvalue.Binding{})
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr123, modelExpr128, modelExpr133, modelExpr138, modelExpr143)
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr150}, {Name: "actionId", Expr: modelExpr151}, {Name: "establishedInScope", Expr: modelExpr152}}, []modelvalue.Binding{})
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr154}, {Name: "actionId", Expr: modelExpr155}, {Name: "establishedInScope", Expr: modelExpr156}}, []modelvalue.Binding{})
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr158}, {Name: "actionId", Expr: modelExpr159}, {Name: "establishedInScope", Expr: modelExpr160}}, []modelvalue.Binding{})
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr162}, {Name: "actionId", Expr: modelExpr163}, {Name: "establishedInScope", Expr: modelExpr164}}, []modelvalue.Binding{})
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr166}, {Name: "actionId", Expr: modelExpr167}, {Name: "establishedInScope", Expr: modelExpr168}}, []modelvalue.Binding{})
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr170}, {Name: "actionId", Expr: modelExpr171}, {Name: "establishedInScope", Expr: modelExpr172}}, []modelvalue.Binding{})
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr149, modelExpr153, modelExpr157, modelExpr161, modelExpr165, modelExpr169)
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr175, modelExpr176)
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr174}, {Name: "clarificationFor", Expr: modelExpr177}, {Name: "traceGapFor", Expr: modelExpr178}, {Name: "outsideScopeFor", Expr: modelExpr179}}, []modelvalue.Binding{})
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr121}, {Name: "endpoints", Expr: modelExpr122}, {Name: "candidates", Expr: modelExpr148}, {Name: "expected", Expr: modelExpr173}}, []modelvalue.Binding{})
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing", nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr184}, {Name: "endpointId", Expr: modelExpr185}, {Name: "endpointKind", Expr: modelExpr186}, {Name: "knownOutside", Expr: modelExpr187}}, []modelvalue.Binding{})
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr189}, {Name: "endpointId", Expr: modelExpr190}, {Name: "endpointKind", Expr: modelExpr191}, {Name: "knownOutside", Expr: modelExpr192}}, []modelvalue.Binding{})
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr194}, {Name: "endpointId", Expr: modelExpr195}, {Name: "endpointKind", Expr: modelExpr196}, {Name: "knownOutside", Expr: modelExpr197}}, []modelvalue.Binding{})
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr199}, {Name: "endpointId", Expr: modelExpr200}, {Name: "endpointKind", Expr: modelExpr201}, {Name: "knownOutside", Expr: modelExpr202}}, []modelvalue.Binding{})
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr204}, {Name: "endpointId", Expr: modelExpr205}, {Name: "endpointKind", Expr: modelExpr206}, {Name: "knownOutside", Expr: modelExpr207}}, []modelvalue.Binding{})
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr183, modelExpr188, modelExpr193, modelExpr198, modelExpr203)
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr210}, {Name: "actionId", Expr: modelExpr211}, {Name: "establishedInScope", Expr: modelExpr212}}, []modelvalue.Binding{})
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr214}, {Name: "actionId", Expr: modelExpr215}, {Name: "establishedInScope", Expr: modelExpr216}}, []modelvalue.Binding{})
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr218}, {Name: "actionId", Expr: modelExpr219}, {Name: "establishedInScope", Expr: modelExpr220}}, []modelvalue.Binding{})
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr222}, {Name: "actionId", Expr: modelExpr223}, {Name: "establishedInScope", Expr: modelExpr224}}, []modelvalue.Binding{})
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr226}, {Name: "actionId", Expr: modelExpr227}, {Name: "establishedInScope", Expr: modelExpr228}}, []modelvalue.Binding{})
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr230}, {Name: "actionId", Expr: modelExpr231}, {Name: "establishedInScope", Expr: modelExpr232}}, []modelvalue.Binding{})
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr209, modelExpr213, modelExpr217, modelExpr221, modelExpr225, modelExpr229)
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing", nil
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr234}, {Name: "clarificationFor", Expr: modelExpr235}, {Name: "traceGapFor", Expr: modelExpr236}, {Name: "outsideScopeFor", Expr: modelExpr237}}, []modelvalue.Binding{})
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr181}, {Name: "endpoints", Expr: modelExpr182}, {Name: "candidates", Expr: modelExpr208}, {Name: "expected", Expr: modelExpr233}}, []modelvalue.Binding{})
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr242}, {Name: "endpointId", Expr: modelExpr243}, {Name: "endpointKind", Expr: modelExpr244}, {Name: "knownOutside", Expr: modelExpr245}}, []modelvalue.Binding{})
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr247}, {Name: "endpointId", Expr: modelExpr248}, {Name: "endpointKind", Expr: modelExpr249}, {Name: "knownOutside", Expr: modelExpr250}}, []modelvalue.Binding{})
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr252}, {Name: "endpointId", Expr: modelExpr253}, {Name: "endpointKind", Expr: modelExpr254}, {Name: "knownOutside", Expr: modelExpr255}}, []modelvalue.Binding{})
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr257}, {Name: "endpointId", Expr: modelExpr258}, {Name: "endpointKind", Expr: modelExpr259}, {Name: "knownOutside", Expr: modelExpr260}}, []modelvalue.Binding{})
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr262}, {Name: "endpointId", Expr: modelExpr263}, {Name: "endpointKind", Expr: modelExpr264}, {Name: "knownOutside", Expr: modelExpr265}}, []modelvalue.Binding{})
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr241, modelExpr246, modelExpr251, modelExpr256, modelExpr261)
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr268}, {Name: "actionId", Expr: modelExpr269}, {Name: "establishedInScope", Expr: modelExpr270}}, []modelvalue.Binding{})
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr272}, {Name: "actionId", Expr: modelExpr273}, {Name: "establishedInScope", Expr: modelExpr274}}, []modelvalue.Binding{})
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr276}, {Name: "actionId", Expr: modelExpr277}, {Name: "establishedInScope", Expr: modelExpr278}}, []modelvalue.Binding{})
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr280}, {Name: "actionId", Expr: modelExpr281}, {Name: "establishedInScope", Expr: modelExpr282}}, []modelvalue.Binding{})
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr284}, {Name: "actionId", Expr: modelExpr285}, {Name: "establishedInScope", Expr: modelExpr286}}, []modelvalue.Binding{})
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr288}, {Name: "actionId", Expr: modelExpr289}, {Name: "establishedInScope", Expr: modelExpr290}}, []modelvalue.Binding{})
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr267, modelExpr271, modelExpr275, modelExpr279, modelExpr283, modelExpr287)
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr293, modelExpr294)
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr292}, {Name: "clarificationFor", Expr: modelExpr295}, {Name: "traceGapFor", Expr: modelExpr296}, {Name: "outsideScopeFor", Expr: modelExpr297}}, []modelvalue.Binding{})
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr239}, {Name: "endpoints", Expr: modelExpr240}, {Name: "candidates", Expr: modelExpr266}, {Name: "expected", Expr: modelExpr291}}, []modelvalue.Binding{})
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr302}, {Name: "endpointId", Expr: modelExpr303}, {Name: "endpointKind", Expr: modelExpr304}, {Name: "knownOutside", Expr: modelExpr305}}, []modelvalue.Binding{})
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr307}, {Name: "endpointId", Expr: modelExpr308}, {Name: "endpointKind", Expr: modelExpr309}, {Name: "knownOutside", Expr: modelExpr310}}, []modelvalue.Binding{})
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr312}, {Name: "endpointId", Expr: modelExpr313}, {Name: "endpointKind", Expr: modelExpr314}, {Name: "knownOutside", Expr: modelExpr315}}, []modelvalue.Binding{})
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr317}, {Name: "endpointId", Expr: modelExpr318}, {Name: "endpointKind", Expr: modelExpr319}, {Name: "knownOutside", Expr: modelExpr320}}, []modelvalue.Binding{})
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr322}, {Name: "endpointId", Expr: modelExpr323}, {Name: "endpointKind", Expr: modelExpr324}, {Name: "knownOutside", Expr: modelExpr325}}, []modelvalue.Binding{})
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr301, modelExpr306, modelExpr311, modelExpr316, modelExpr321)
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr328}, {Name: "actionId", Expr: modelExpr329}, {Name: "establishedInScope", Expr: modelExpr330}}, []modelvalue.Binding{})
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr332}, {Name: "actionId", Expr: modelExpr333}, {Name: "establishedInScope", Expr: modelExpr334}}, []modelvalue.Binding{})
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr336}, {Name: "actionId", Expr: modelExpr337}, {Name: "establishedInScope", Expr: modelExpr338}}, []modelvalue.Binding{})
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr340}, {Name: "actionId", Expr: modelExpr341}, {Name: "establishedInScope", Expr: modelExpr342}}, []modelvalue.Binding{})
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr344}, {Name: "actionId", Expr: modelExpr345}, {Name: "establishedInScope", Expr: modelExpr346}}, []modelvalue.Binding{})
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr348}, {Name: "actionId", Expr: modelExpr349}, {Name: "establishedInScope", Expr: modelExpr350}}, []modelvalue.Binding{})
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr327, modelExpr331, modelExpr335, modelExpr339, modelExpr343, modelExpr347)
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr353, modelExpr354)
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr352}, {Name: "clarificationFor", Expr: modelExpr355}, {Name: "traceGapFor", Expr: modelExpr356}, {Name: "outsideScopeFor", Expr: modelExpr357}}, []modelvalue.Binding{})
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr299}, {Name: "endpoints", Expr: modelExpr300}, {Name: "candidates", Expr: modelExpr326}, {Name: "expected", Expr: modelExpr351}}, []modelvalue.Binding{})
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "function", nil
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr362}, {Name: "endpointId", Expr: modelExpr363}, {Name: "endpointKind", Expr: modelExpr364}, {Name: "knownOutside", Expr: modelExpr365}}, []modelvalue.Binding{})
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "action", nil
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr367}, {Name: "endpointId", Expr: modelExpr368}, {Name: "endpointKind", Expr: modelExpr369}, {Name: "knownOutside", Expr: modelExpr370}}, []modelvalue.Binding{})
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr372}, {Name: "endpointId", Expr: modelExpr373}, {Name: "endpointKind", Expr: modelExpr374}, {Name: "knownOutside", Expr: modelExpr375}}, []modelvalue.Binding{})
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "outside", nil
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "actionEndpoint", nil
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr377}, {Name: "endpointId", Expr: modelExpr378}, {Name: "endpointKind", Expr: modelExpr379}, {Name: "knownOutside", Expr: modelExpr380}}, []modelvalue.Binding{})
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unknown", nil
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceEndpoint", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr382}, {Name: "endpointId", Expr: modelExpr383}, {Name: "endpointKind", Expr: modelExpr384}, {Name: "knownOutside", Expr: modelExpr385}}, []modelvalue.Binding{})
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr361, modelExpr366, modelExpr371, modelExpr376, modelExpr381)
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr388}, {Name: "actionId", Expr: modelExpr389}, {Name: "establishedInScope", Expr: modelExpr390}}, []modelvalue.Binding{})
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "b", nil
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr392}, {Name: "actionId", Expr: modelExpr393}, {Name: "establishedInScope", Expr: modelExpr394}}, []modelvalue.Binding{})
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "g", nil
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr396}, {Name: "actionId", Expr: modelExpr397}, {Name: "establishedInScope", Expr: modelExpr398}}, []modelvalue.Binding{})
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "f", nil
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "nearby", nil
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr400}, {Name: "actionId", Expr: modelExpr401}, {Name: "establishedInScope", Expr: modelExpr402}}, []modelvalue.Binding{})
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "related", nil
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "a", nil
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr404}, {Name: "actionId", Expr: modelExpr405}, {Name: "establishedInScope", Expr: modelExpr406}}, []modelvalue.Binding{})
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "similar.f", nil
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unrelated", nil
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::RealisationEvidence", []modelvalue.Binding{{Name: "functionId", Expr: modelExpr408}, {Name: "actionId", Expr: modelExpr409}, {Name: "establishedInScope", Expr: modelExpr410}}, []modelvalue.Binding{})
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr387, modelExpr391, modelExpr395, modelExpr399, modelExpr403, modelExpr407)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "in scope", nil
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr412}, {Name: "clarificationFor", Expr: modelExpr413}, {Name: "traceGapFor", Expr: modelExpr414}, {Name: "outsideScopeFor", Expr: modelExpr415}}, []modelvalue.Binding{})
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "selection", Expr: modelExpr359}, {Name: "endpoints", Expr: modelExpr360}, {Name: "candidates", Expr: modelExpr386}, {Name: "expected", Expr: modelExpr411}}, []modelvalue.Binding{})
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr417)
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr420)
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr419, modelExpr421)
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr423, modelExpr424)
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr428)
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr427, modelExpr429, modelExpr430)
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr426}, {Name: "unresolvedSelection", Expr: modelExpr431}, {Name: "unresolvedCategories", Expr: modelExpr432}}, []modelvalue.Binding{})
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr434}, {Name: "unresolvedSelection", Expr: modelExpr435}, {Name: "unresolvedCategories", Expr: modelExpr436}}, []modelvalue.Binding{})
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr439)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr443)
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr442, modelExpr444)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr441(scope)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr438, modelExpr440)
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr446)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr452)
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr451)
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr450, modelExpr453, modelExpr454)
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr458)
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr457)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr456, modelExpr459, modelExpr460)
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr464)
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr463)
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr462, modelExpr465, modelExpr466)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr470)
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr469)
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr468, modelExpr471, modelExpr472)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr476)
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr475)
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr474, modelExpr477, modelExpr478)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr449, modelExpr455, modelExpr461, modelExpr467, modelExpr473)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr448)
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr479}})
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr481}, {Name: "unresolvedSelection", Expr: modelExpr482}, {Name: "unresolvedCategories", Expr: modelExpr483}}, []modelvalue.Binding{})
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr488)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr487)
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr491)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr490)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr494)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr493)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr497)
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr496)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr500)
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr499)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr485}, {Name: "folders", Expr: modelExpr486}, {Name: "modules", Expr: modelExpr489}, {Name: "internalParts", Expr: modelExpr492}, {Name: "interfaces", Expr: modelExpr495}, {Name: "dependencies", Expr: modelExpr498}}, []modelvalue.Binding{})
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr504)
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr503)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr507)
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr506)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr511)
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr510)
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr514)
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr513)
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr509, modelExpr512, modelExpr515)
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr519)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr518)
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr522)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr521)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr517, modelExpr520, modelExpr523)
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr527)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr526)
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr530)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr529)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr525, modelExpr528, modelExpr531)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr535)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr534)
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr539)
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr538)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr541)
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr537, modelExpr540)
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr533, modelExpr536, modelExpr542)
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr546)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr545)
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr549)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr548)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr544, modelExpr547, modelExpr550)
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr554)
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr553)
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr557)
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr556)
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr552, modelExpr555, modelExpr558)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr562)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr561)
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr565)
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr564)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr560, modelExpr563, modelExpr566)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr570)
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr569)
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr573)
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr572)
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr568, modelExpr571, modelExpr574)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr578)
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr577)
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr581)
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr580)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr576, modelExpr579, modelExpr582)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr502}, {Name: "hasFailure", Expr: modelExpr505}, {Name: "why", Expr: modelExpr508}, {Name: "selection", Expr: modelExpr516}, {Name: "categories", Expr: modelExpr524}, {Name: "correctUse", Expr: modelExpr532}, {Name: "folders", Expr: modelExpr543}, {Name: "modules", Expr: modelExpr551}, {Name: "internalParts", Expr: modelExpr559}, {Name: "interfaces", Expr: modelExpr567}, {Name: "dependencies", Expr: modelExpr575}}, []modelvalue.Binding{})
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr584)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr586)
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr588)
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr591)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr590)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr593)
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr598)
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr600)
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr602)
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr605)
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "symptoms")
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observation", modelExpr611)
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr609, modelExpr610)
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr614)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr616)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr613, modelExpr615)
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr608, modelExpr612)
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr607(scope)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "relation", modelExpr604, modelExpr606)
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actions", modelExpr619)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr621)
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr623)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr625)
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "compareSymptoms")
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "supported", modelExpr627)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC06Evidence::InvestigationContext", []modelvalue.Binding{{Name: "actions", Expr: modelExpr618}, {Name: "outcomes", Expr: modelExpr620}, {Name: "functions", Expr: modelExpr622}, {Name: "gaps", Expr: modelExpr624}, {Name: "comparisons", Expr: modelExpr626}}, []modelvalue.Binding{})
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr630)
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr632)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr629, modelExpr631)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr635)
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr637)
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr634, modelExpr636)
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr640)
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr642)
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "features", modelExpr644)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr646)
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr648)
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr651)
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ">", modelExpr650, modelExpr652)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr654)
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ambiguous selection", nil
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing selection", nil
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching feature", nil
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr663)
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr662, modelExpr664)
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr661(scope)
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr659, modelExpr660)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr666, modelExpr667)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr670)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr669)
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr672)
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "symptoms", modelExpr674)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr677)
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr679)
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "collectContext")
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr681)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr683)
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runTrace")
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr685)
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedCandidates")
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEndpoints")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedSelection")
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr690)
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr692}}, []modelvalue.Binding{})
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointKind", modelExpr697)
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr696, modelExpr698)
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr705)
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr708)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr710)
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr707, modelExpr709)
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr704, modelExpr706)
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr703(scope)
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr701, modelExpr702)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr713)
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr712(scope)
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr700, modelExpr711)
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr720)
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr723)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr725)
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr722, modelExpr724)
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr719, modelExpr721)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr718(scope)
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr716, modelExpr717)
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr728)
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr727(scope)
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr715, modelExpr726)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr695, modelExpr699, modelExpr714)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr694)
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "endpoint", Expr: modelExpr729}, {Name: "candidates", Expr: modelExpr730}})
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr733)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "knownOutside", modelExpr736)
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr738)
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr735, modelExpr737, modelExpr739)
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "traceGapFor", Expr: modelExpr732}, {Name: "outsideScopeFor", Expr: modelExpr734}}, []modelvalue.Binding{})
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr742)
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "counterparts", modelExpr741)
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr745)
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarificationFor", modelExpr744)
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr748)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "traceGapFor", modelExpr747)
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr751)
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outsideScopeFor", modelExpr750)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "candidates", modelExpr754)
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpoints", modelExpr756)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr758)
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr761)
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr771)
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr773)
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr770, modelExpr772)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr778, modelExpr779)
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr777(scope)
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr775, modelExpr776)
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr769, modelExpr774)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr768)
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "counterparts")
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr783)
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "counterparts", modelExpr782)
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr780}, {Name: "expected", Expr: modelExpr781}})
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarificationFor")
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr788)
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarificationFor", modelExpr787)
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr785}, {Name: "expected", Expr: modelExpr786}})
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr767, modelExpr784)
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "traceGapFor")
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr793)
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "traceGapFor", modelExpr792)
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr790}, {Name: "expected", Expr: modelExpr791}})
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr766, modelExpr789)
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "outsideScopeFor")
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr798)
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outsideScopeFor", modelExpr797)
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr795}, {Name: "expected", Expr: modelExpr796}})
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr765, modelExpr794)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr764, modelExpr799, modelExpr800)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr760, modelExpr762, modelExpr763)
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr803)
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr802, modelExpr804)
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr806, modelExpr807)
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr810)
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "clarificationFor", Expr: modelExpr812}}, []modelvalue.Binding{})
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoints")
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr818)
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr817, modelExpr819)
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr816(scope)
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "endpoint", modelExpr814, modelExpr815)
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr823)
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr826)
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr825)
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr822, modelExpr824)
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr829)
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr828)
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr821, modelExpr827)
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr832)
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr834)
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedPaths", modelExpr836)
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateEvidenceGaps", modelExpr838)
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidenceGaps", modelExpr840)
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyUpdates", modelExpr842)
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyRuns", modelExpr844)
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr846)
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr848)
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Reply::SelectionReply", []modelvalue.Binding{{Name: "testsToUpdate", Expr: modelExpr831}, {Name: "testsToRun", Expr: modelExpr833}, {Name: "unresolvedPaths", Expr: modelExpr835}, {Name: "updateEvidenceGaps", Expr: modelExpr837}, {Name: "runEvidenceGaps", Expr: modelExpr839}, {Name: "establishedEmptyUpdates", Expr: modelExpr841}, {Name: "establishedEmptyRuns", Expr: modelExpr843}, {Name: "updatesIncomplete", Expr: modelExpr845}, {Name: "runsIncomplete", Expr: modelExpr847}}, []modelvalue.Binding{})
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedPaths")
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedState")
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr853)
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr856)
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr858)
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr855, modelExpr857)
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr852, modelExpr854)
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr862)
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr866, modelExpr867)
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr865)
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr861, modelExpr863, modelExpr864)
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr870)
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr881)
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr880, modelExpr882)
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr879(scope)
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr877, modelExpr878)
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "basis", modelExpr885)
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr884(scope)
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "link", modelExpr876, modelExpr883)
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::SelectedTest", []modelvalue.Binding{{Name: "testId", Expr: modelExpr874}, {Name: "bases", Expr: modelExpr875}}, []modelvalue.Binding{})
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr892)
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr891, modelExpr893)
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr890(scope)
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr888, modelExpr889)
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr887}})
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr873, modelExpr886)
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr869, modelExpr871, modelExpr872)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "key", Expr: modelExpr860}}, modelExpr868)
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr895)
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr894}})
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr901)
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr900)
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr899(scope)
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr897, modelExpr898)
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr909)
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr908)
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr912)
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr911)
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr907, modelExpr910)
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr906(scope)
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr904, modelExpr905)
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr915)
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr914(scope)
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr903, modelExpr913)
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr918)
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr917}})
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr924)
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr923)
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr922(scope)
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr920, modelExpr921)
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr932)
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr931)
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr935)
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr934)
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr930, modelExpr933)
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr929(scope)
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr927, modelExpr928)
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr938)
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr937(scope)
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr926, modelExpr936)
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr942)
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr941)
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr946(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr945(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "paths", modelExpr946)
}

func modelExpr949(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr951(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr950(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr951)
}

func modelExpr948(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr949, modelExpr950)
}

func modelExpr947(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr948(scope)
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr945, modelExpr947)
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr940, modelExpr943, modelExpr944)
}

func modelExpr954(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr958(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr962(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr961(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr962)
}

func modelExpr963(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr960(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr961, modelExpr963)
}

func modelExpr959(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr960(scope)
}

func modelExpr957(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "exists", "record", modelExpr958, modelExpr959)
}

func modelExpr956(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr957)
}

func modelExpr955(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr956(scope)
}

func modelExpr953(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr954, modelExpr955)
}

func modelExpr968(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr967(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "pathFailures", modelExpr968)
}

func modelExpr972(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr971(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr972)
}

func modelExpr973(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr970(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr971, modelExpr973)
}

func modelExpr969(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr970(scope)
}

func modelExpr966(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "gap", modelExpr967, modelExpr969)
}

func modelExpr975(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr979(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr978(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr979)
}

func modelExpr977(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr978)
}

func modelExpr981(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr980(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr981)
}

func modelExpr984(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr983(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr984)
}

func modelExpr987(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr988(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr986(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr987, modelExpr988)
}

func modelExpr985(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr986)
}

func modelExpr989(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path unresolved", nil
}

func modelExpr982(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr983, modelExpr985, modelExpr989)
}

func modelExpr976(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr977, modelExpr980, modelExpr982)
}

func modelExpr974(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr975}, {Name: "reason", Expr: modelExpr976}}, []modelvalue.Binding{})
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "failures", Expr: modelExpr966}}, modelExpr974)
}

func modelExpr990(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr991(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr965(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "evidence", Expr: modelExpr990}, {Name: "path", Expr: modelExpr991}})
}

func modelExpr964(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr965(scope)
}

func modelExpr952(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "path", modelExpr953, modelExpr964)
}

func modelExpr994(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr993(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr994)
}

func modelExpr996(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "updateEvidenceGaps")
}

func modelExpr995(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr996)
}

func modelExpr992(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr993, modelExpr995)
}

func modelExpr999(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr998(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr999)
}

func modelExpr1001(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidenceGaps")
}

func modelExpr1000(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1001)
}

func modelExpr997(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr998, modelExpr1000)
}

func modelExpr1004(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr1003(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1004)
}

func modelExpr1006(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr1005(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1006)
}

func modelExpr1002(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1003, modelExpr1005)
}

func modelExpr1008(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1009(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1010(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1011(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1012(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1007(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr1008}, {Name: "downstream", Expr: modelExpr1009}, {Name: "unresolvedTargets", Expr: modelExpr1010}, {Name: "unresolvedRelations", Expr: modelExpr1011}, {Name: "incomplete", Expr: modelExpr1012}}, []modelvalue.Binding{})
}

func modelExpr1014(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1015(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1016(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr1017(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr1018(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1013(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr1014}, {Name: "downstream", Expr: modelExpr1015}, {Name: "unresolvedTargets", Expr: modelExpr1016}, {Name: "unresolvedRelations", Expr: modelExpr1017}, {Name: "incomplete", Expr: modelExpr1018}}, []modelvalue.Binding{})
}

func modelExpr1021(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1020(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1021)
}

func modelExpr1023(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1028(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1030(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1029(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1030)
}

func modelExpr1027(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1028, modelExpr1029)
}

func modelExpr1033(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1032(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1033)
}

func modelExpr1031(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1032)
}

func modelExpr1026(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1027, modelExpr1031)
}

func modelExpr1036(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1038(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1037(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1038)
}

func modelExpr1035(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1036, modelExpr1037)
}

func modelExpr1034(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1035)
}

func modelExpr1025(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1026, modelExpr1034)
}

func modelExpr1024(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1025(scope)
}

func modelExpr1022(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1023, modelExpr1024)
}

func modelExpr1041(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1040(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1041)
}

func modelExpr1042(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1045(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1049(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1053(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1052(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1053)
}

func modelExpr1055(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1054(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1055)
}

func modelExpr1051(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1052, modelExpr1054)
}

func modelExpr1050(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1051(scope)
}

func modelExpr1048(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1049, modelExpr1050)
}

func modelExpr1056(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1047(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1048, modelExpr1056)
}

func modelExpr1059(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1058(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1059)
}

func modelExpr1062(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1061(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr1062)
}

func modelExpr1064(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1063(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1064)
}

func modelExpr1060(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1061, modelExpr1063)
}

func modelExpr1067(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1066(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1067)
}

func modelExpr1069(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1068(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1069)
}

func modelExpr1065(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1066, modelExpr1068)
}

func modelExpr1057(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1058}, {Name: "nodes", Expr: modelExpr1060}, {Name: "relationIds", Expr: modelExpr1065}}, []modelvalue.Binding{})
}

func modelCalc6(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "parentPath", Expr: modelExpr1047}}, modelExpr1057)
}

func modelExpr1070(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1072(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1073(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1071(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1072, modelExpr1073)
}

func modelExpr1046(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1070}, {Name: "edge", Expr: modelExpr1071}})
}

func modelExpr1044(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1045, modelExpr1046)
}

func modelExpr1074(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1043(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1044}, {Name: "relations", Expr: modelExpr1074}})
}

func modelExpr1039(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1040, modelExpr1042, modelExpr1043)
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "keys", Expr: modelExpr1020}, {Name: "eligible", Expr: modelExpr1022}}, modelExpr1039)
}

func modelExpr1076(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1079(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1080(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1081(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1078(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1079}, {Name: "nodes", Expr: modelExpr1080}, {Name: "relationIds", Expr: modelExpr1081}}, []modelvalue.Binding{})
}

func modelExpr1077(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1078(scope)
}

func modelExpr1075(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "key", modelExpr1076, modelExpr1077)
}

func modelExpr1082(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1019(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1075}, {Name: "relations", Expr: modelExpr1082}})
}

func modelExpr1084(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1088(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1087(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1088)
}

func modelExpr1086(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1087)
}

func modelExpr1085(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1086(scope)
}

func modelExpr1083(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1084, modelExpr1085)
}

func modelExpr1091(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1096(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1095(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1096)
}

func modelExpr1098(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1097(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1098)
}

func modelExpr1094(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1095, modelExpr1097)
}

func modelExpr1101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1101)
}

func modelExpr1099(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1100)
}

func modelExpr1093(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1094, modelExpr1099)
}

func modelExpr1092(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1093(scope)
}

func modelExpr1090(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1091, modelExpr1092)
}

func modelExpr1089(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1090)
}

func modelExpr1103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1103)
}

func modelExpr1104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1108)
}

func modelExpr1111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1111)
}

func modelExpr1109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1110)
}

func modelExpr1106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1107, modelExpr1109)
}

func modelExpr1114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1114)
}

func modelExpr1116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1116)
}

func modelExpr1112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1113, modelExpr1115)
}

func modelExpr1119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "elements", modelExpr1119)
}

func modelExpr1121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidencedElements", modelExpr1121)
}

func modelExpr1117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1118, modelExpr1120)
}

func modelExpr1125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1125)
}

func modelExpr1131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "superseded", modelExpr1131)
}

func modelExpr1133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1133)
}

func modelExpr1129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1130, modelExpr1132)
}

func modelExpr1128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1129)
}

func modelExpr1138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1138)
}

func modelExpr1136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1137)
}

func modelExpr1140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1140)
}

func modelExpr1135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1136, modelExpr1139)
}

func modelExpr1134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1135)
}

func modelExpr1127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1128, modelExpr1134)
}

func modelExpr1126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1127(scope)
}

func modelExpr1123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1124, modelExpr1126)
}

func modelExpr1142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1142)
}

func modelExpr1122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1123, modelExpr1141)
}

func modelExpr1145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1145)
}

func modelExpr1148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1148, modelExpr1149)
}

func modelExpr1146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1147(scope)
}

func modelExpr1143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1144, modelExpr1146)
}

func modelExpr1152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1152)
}

func modelExpr1156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1156, modelExpr1157)
}

func modelExpr1154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1155)
}

func modelExpr1153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1154(scope)
}

func modelExpr1150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1151, modelExpr1153)
}

func modelExpr1159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1159)
}

func modelExpr1161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "live", modelExpr1161)
}

func modelExpr1163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1163)
}

func modelExpr1165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr1164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1165)
}

func modelExpr1166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedChange")
}

func modelExpr1167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedRepository")
}

func modelExpr1170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1170)
}

func modelExpr1172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1172)
}

func modelExpr1174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1174)
}

func modelExpr1168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC13Lifecycle::EditTargetReply", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1169}, {Name: "targets", Expr: modelExpr1171}, {Name: "gaps", Expr: modelExpr1173}}, []modelvalue.Binding{})
}

func modelExpr1175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1179)
}

func modelExpr1180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1178, modelExpr1180)
}

func modelExpr1183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1183)
}

func modelExpr1184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1182, modelExpr1184)
}

func modelExpr1190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1190)
}

func modelExpr1188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1189)
}

func modelExpr1193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1193)
}

func modelExpr1191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1192)
}

func modelExpr1187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1188, modelExpr1191)
}

func modelExpr1194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "intended edit unspecified", nil
}

func modelExpr1195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1187, modelExpr1194, modelExpr1195)
}

func modelExpr1197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1197)
}

func modelExpr1200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1200)
}

func modelExpr1205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1209)
}

func modelExpr1210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "role")
}

func modelExpr1207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1208, modelExpr1210)
}

func modelExpr1206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1207(scope)
}

func modelExpr1204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1205, modelExpr1206)
}

func modelExpr1203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1204)
}

func modelExpr1211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr1203, modelExpr1211)
}

func modelExpr1201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1202(scope)
}

func modelExpr1198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "role", modelExpr1199, modelExpr1201)
}

func modelExpr1185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1186, modelExpr1196, modelExpr1198)
}

func modelExpr1213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "other")
}

func modelExpr1221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1222)
}

func modelExpr1224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1224)
}

func modelExpr1220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1221, modelExpr1223)
}

func modelExpr1219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1220(scope)
}

func modelExpr1217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "other", modelExpr1218, modelExpr1219)
}

func modelExpr1216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1217)
}

func modelExpr1225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1216, modelExpr1225)
}

func modelExpr1214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1215(scope)
}

func modelExpr1212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1213, modelExpr1214)
}

func modelExpr1227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryEvidence")
}

func modelExpr1231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1231)
}

func modelExpr1233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1233)
}

func modelExpr1229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1230, modelExpr1232)
}

func modelExpr1228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1229(scope)
}

func modelExpr1226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1227, modelExpr1228)
}

func modelExpr1235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1235)
}

func modelExpr1237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1237)
}

func modelExpr1239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1239)
}

func modelExpr1240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedIntent")
}

func modelExpr1241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEvidence")
}

func modelExpr1242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1246)
}

func modelExpr1248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1248)
}

func modelExpr1244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1245, modelExpr1247)
}

func modelExpr1249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Requested snapshot inaccessible. Supply access to the requested snapshot.", nil
}

func modelExpr1253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1253)
}

func modelExpr1251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1252)
}

func modelExpr1255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr1256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Ambiguous scope. Identify the intended code elements.", nil
}

func modelExpr1254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1255, modelExpr1256)
}

func modelExpr1259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1259)
}

func modelExpr1257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1258)
}

func modelExpr1262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1262)
}

func modelExpr1260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1261(scope)
}

func modelExpr1265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1265)
}

func modelExpr1263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1264)
}

func modelExpr1268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1268)
}

func modelExpr1266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1267(scope)
}

func modelExpr1272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1272)
}

func modelExpr1270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1271)
}

func modelExpr1275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1275)
}

func modelExpr1273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1274)
}

func modelExpr1269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1270, modelExpr1273)
}

func modelExpr1276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1279)
}

func modelExpr1277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1278(scope)
}

func modelExpr1283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1283)
}

func modelExpr1281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1282)
}

func modelExpr1286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1286)
}

func modelExpr1284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1285)
}

func modelExpr1280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1281, modelExpr1284)
}

func modelExpr1289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1289)
}

func modelExpr1291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1291)
}

func modelExpr1293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1293)
}

func modelExpr1287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Lifecycle::CompletedRun", []modelvalue.Binding{{Name: "evidence", Expr: modelExpr1288}, {Name: "clarification", Expr: modelExpr1290}, {Name: "presentations", Expr: modelExpr1292}}, []modelvalue.Binding{})
}

func modelExpr1295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "examination", modelExpr1295)
}

func modelExpr1297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submissions", modelExpr1297)
}

func modelExpr1300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr1300)
}

func modelExpr1303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1303)
}

func modelExpr1304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr1307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1307)
}

func modelExpr1308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr1309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "incomplete", nil
}

func modelExpr1305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1306, modelExpr1308, modelExpr1309)
}

func modelExpr1301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1302, modelExpr1304, modelExpr1305)
}

func modelExpr1311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "findings", modelExpr1311)
}

func modelExpr1315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1315)
}

func modelExpr1317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1317)
}

func modelExpr1313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1314, modelExpr1316)
}

func modelExpr1318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr1320)
}

func modelExpr1312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1313, modelExpr1318, modelExpr1319)
}

func modelExpr1298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Validation::ValidationReply", []modelvalue.Binding{{Name: "contents", Expr: modelExpr1299}, {Name: "status", Expr: modelExpr1301}, {Name: "findings", Expr: modelExpr1310}, {Name: "blocker", Expr: modelExpr1312}}, []modelvalue.Binding{})
}

func modelExpr1323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1323)
}

func modelExpr1321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1322)
}

func modelExpr1326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1326)
}

func modelExpr1324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1325)
}

func modelExpr1328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1330)
}

func modelExpr1327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<=", modelExpr1328, modelExpr1329)
}

func modelExpr1332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1334)
}

func modelExpr1331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<", modelExpr1332, modelExpr1333)
}

func modelExpr1336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1336)
}

func modelExpr1337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examination")
}

func modelExpr1338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "presentations")
}

func modelExpr1342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitExactDraft")
}

func modelExpr1341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1342)
}

func modelExpr1339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1340, modelExpr1341)
}

func modelExpr1344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1344)
}

func modelExpr1346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1346, modelExpr1347)
}

func modelExpr1349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1349, modelExpr1350)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC06Context::BuildContext\": {\"attributes\": [{\"name\": \"symptoms\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Context::BuildContext\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"types\": [\"SysengUC06Evidence::SymptomRelation\"]}], \"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"expected\"}, {\"name\": \"observation\"}, {\"name\": \"outcomes\"}, {\"name\": \"relation\"}, {\"name\": \"relations\"}, {\"name\": \"symptoms\", \"symbol\": \"SysengUC06Context::BuildContext::symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"compareSymptoms\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext::reply\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__reply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actions\"}, {\"name\": \"compareSymptoms\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"functions\"}, {\"name\": \"gaps\"}, {\"name\": \"outcomes\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Context::BuildContext::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC06Context::BuildContext::reply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"in\", \"name\": \"symptoms\", \"optional\": true, \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Context::BuildContext\"}, \"SysengUC06Selection::ResolveFeature\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___409_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4017_pguard\"}, \"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4018_pguard\"}, \"source\": 5, \"target\": 8}, {\"else\": true, \"source\": 5, \"target\": 10}, {\"source\": 6, \"target\": 7}, {\"source\": 8, \"target\": 9}, {\"source\": 10, \"target\": 11}], \"finals\": [3, 7, 9, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Selection::ResolveFeature\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"presence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Selection::ResolveFeature::features\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reportUnmatched\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"reportAmbiguous\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selected\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"selectFeature\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC06Selection::ResolveFeature\"}, \"SysengUC06Workflow::InvestigateFeatureWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"selection\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::features\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC06Selection::ResolveFeature\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolved\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::clarification\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnClarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue\"}}, {\"direction\": \"in\", \"name\": \"symptoms\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}, {\"name\": \"symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::evidence\"}, {\"local\": true, \"name\": \"symptoms\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::symptoms\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"collectContext\", \"performs\": [\"SysengUC06Context::BuildContext\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"collectContext\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"name\": \"context\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::context\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnContext\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\"}, \"SysengUC09ResolvedTrace::AssessResolvedTrace\": {\"attributes\": [{\"name\": \"established\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"established\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::evidence\"}], \"writes\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"qualifyLinks\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\"}, {\"footprint\": {\"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"linkResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"presentCounterparts\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"knownOutside\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportGap\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\"}, \"SysengUC09VerificationExecutionCases::CheckBidirectionalFunctionActionTraces\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09VerificationExecutionCases::CheckBidirectionalFunctionActionTraces\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__candidates_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"counterparts\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarificationFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"traceGapFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"outsideScopeFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC09VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"counterparts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"clarificationFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"traceGapFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"outsideScopeFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC09VerificationExecutionCases::CheckBidirectionalFunctionActionTraces\"}, \"SysengUC09VerificationExecutionCases::CheckTraceSelectionAndCorrespondenceGaps\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09VerificationExecutionCases::CheckTraceSelectionAndCorrespondenceGaps\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__exercise__candidates_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"counterparts\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarificationFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"traceGapFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"outsideScopeFor\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC09VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC09VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"counterparts\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"clarificationFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"traceGapFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"outsideScopeFor\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC09VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC09VerificationExecutionCases::CheckTraceSelectionAndCorrespondenceGaps\"}, \"SysengUC09Workflow::TraceSelectionWorkflow\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\"}, {\"name\": \"endpoints\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::endpoints\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"requestClarification\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue\"}}, {\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::candidates\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}], \"writes\": [{\"local\": true, \"name\": \"endpoint\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::endpoint\"}, {\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::evidence\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC09ResolvedTrace::AssessResolvedTrace\"], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"present\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"endpoints\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"candidates\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\"}, \"SysengUC11Workflow::SelectTestsForChange\": {\"attributes\": [{\"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyUpdates\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyRuns\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"updatesIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"runsIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"resolved\", \"optional\": true, \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 4, \"target\": 5}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11Workflow::SelectTestsForChange\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"resolved\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedPaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"changedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::changedPaths\"}, {\"name\": \"path\"}, {\"name\": \"paths\"}, {\"name\": \"record\"}, {\"name\": \"repositoryState\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::repositoryState\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unavailableReason\"}], \"writes\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolvePaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToUpdate\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"updateEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"updateGaps\"}, {\"name\": \"updateLinks\"}, {\"name\": \"updateLinks\"}], \"writes\": [{\"name\": \"establishedEmptyUpdates\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyUpdates\"}, {\"name\": \"testsToUpdate\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToUpdate\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToRun\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"runGaps\"}, {\"name\": \"runLinks\"}, {\"name\": \"runLinks\"}], \"writes\": [{\"name\": \"establishedEmptyRuns\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyRuns\"}, {\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"testsToRun\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToRun\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"assessRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}], \"writes\": [{\"name\": \"runsIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runsIncomplete\"}, {\"name\": \"updatesIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updatesIncomplete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnSelections\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"testsToUpdate\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"testsToRun\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"unresolvedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ResolutionGap\"]}, {\"direction\": \"out\", \"name\": \"updateEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"runEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyUpdates\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyRuns\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC11Workflow::SelectTestsForChange\"}, \"SysengUC12Assessment::AssessDependencies\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"reached\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"downstream\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"unresolvedRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC12Assessment__AssessDependencies___4013_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Assessment::AssessDependencies\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reached\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"downstream\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedRelations\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"affected\"}, {\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"edge\"}, {\"name\": \"effect\"}, {\"name\": \"key\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::live\"}, {\"name\": \"origin\"}, {\"name\": \"p\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"relationIds\"}], \"writes\": [{\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"traceDependencies\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resultRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnPartial\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Assessment::AssessDependencies\"}, \"SysengUC12Resolution::ResolveImpactInputs\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"known\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Resolution::ResolveImpactInputs\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"known\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"live\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"edge\"}, {\"name\": \"elements\"}, {\"name\": \"evidencedElements\"}, {\"name\": \"identity\"}, {\"name\": \"relations\"}, {\"name\": \"relations\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::repository\"}, {\"name\": \"superseded\"}], \"writes\": [{\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::live\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"bindSubmittedEvidence\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"resolveChange\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"direct\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::direct\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"establishDirectEffects\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}], \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\"}, \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedChange\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedChange\"}, {\"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedRepository\"}], \"writes\": [{\"local\": true, \"name\": \"change\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::change\"}, {\"local\": true, \"name\": \"repository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::repository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC12Resolution::ResolveImpactInputs\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"direct\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue\"}}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue\"}}, {\"direction\": \"in\", \"name\": \"live\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\"}, {\"name\": \"live\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"name\": \"unresolvedTargets\"}], \"writes\": [{\"local\": true, \"name\": \"direct\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::direct\"}, {\"local\": true, \"name\": \"live\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::live\"}, {\"local\": true, \"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC12Assessment::AssessDependencies\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\", \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"name\": \"report\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"}, \"SysengUC13Resolution::ResolveEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"candidates\", \"optional\": true, \"types\": [\"SysengUC13Evidence::EditEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Resolution::ResolveEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"candidates\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::repositoryEvidence\"}, {\"name\": \"requiredRoles\"}], \"writes\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"matchRoles\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}, {\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"openQuestions\"}, {\"name\": \"other\"}, {\"name\": \"requiredRoles\"}, {\"name\": \"role\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUniqueness\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC13Resolution::ResolveEditTargets\"}, \"SysengUC13Workflow::LocateEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"complete\", \"types\": [\"ScalarValues::Boolean\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC13Workflow__LocateEditTargets___4013_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}], \"finals\": [5, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Workflow::LocateEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedEvidence\"}, {\"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedIntent\"}], \"writes\": [{\"local\": true, \"name\": \"intent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::intent\"}, {\"local\": true, \"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::repositoryEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC13Resolution::ResolveEditTargets\"], \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"gaps\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"prepareReply\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"route\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnIncomplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC13Workflow::LocateEditTargets\"}, \"SysengUC14Examination::ExamineSources\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC14Examination__ExamineSources___407_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}], \"finals\": [3, 5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Examination::ExamineSources\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"admission\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Examination::ExamineSources::evidence\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examineScopedSources\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue\"}}]}}, {\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue\"}}]}}], \"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"reportBlocked\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC14Examination::ExamineSources\"}, \"SysengUC14Validation::ValidateSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Validation::ValidateSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkSubmittedContents\", \"scope\": \"SysengUC14Validation::ValidateSubmission::checkSubmittedContents\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\", \"value\": {\"id\": \"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"allChecksSucceeded\", \"symbol\": \"SysengUC14Validation::Submission::allChecksSucceeded\"}, {\"name\": \"blocker\", \"symbol\": \"SysengUC14Validation::Submission::blocker\"}, {\"name\": \"contents\", \"symbol\": \"SysengUC14Validation::Submission::contents\"}, {\"name\": \"findings\", \"symbol\": \"SysengUC14Validation::Submission::findings\"}, {\"name\": \"submission\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::submission\"}, {\"name\": \"violationEstablished\", \"symbol\": \"SysengUC14Validation::Submission::violationEstablished\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"returnValidationToAgent\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Validation::ValidateSubmission\"}, \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"position\", \"types\": [\"ScalarValues::Integer\"], \"unit\": \"1\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard\"}, \"source\": 7, \"target\": 8}, {\"else\": true, \"source\": 7, \"target\": 9}, {\"source\": 8, \"target\": 10}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard\"}, \"source\": 11, \"target\": 12}, {\"else\": true, \"source\": 11, \"target\": 5}, {\"source\": 12, \"target\": 13}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard\"}, \"source\": 14, \"target\": 15}, {\"else\": true, \"source\": 14, \"target\": 5}, {\"source\": 15, \"target\": 10}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"requestScopedEvidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::requestScopedEvidence\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"examination\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examination\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine::request\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examine\", \"performs\": [\"SysengUC14Examination::ExamineSources\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"evidenceRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"askEngineerForInformation\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnEvidenceToAgent\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}, {\"name\": \"gaps\"}]}, \"id\": 7, \"kind\": \"decision\", \"name\": \"drafting\"}, {\"footprint\": {\"control\": [10]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"draftWithExplicitGaps\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftWithExplicitGaps\"}, {\"footprint\": {\"control\": [10]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"draftSupportedModel\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftSupportedModel\"}, {\"footprint\": {\"control\": [10]}, \"id\": 10, \"kind\": \"merge\", \"name\": \"draftReady\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 11, \"kind\": \"decision\", \"name\": \"submissionAvailable\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"submission\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft::submission\"}]}, \"id\": 12, \"kind\": \"action usage\", \"name\": \"submitExactDraft\", \"performs\": [\"SysengUC14Validation::ValidateSubmission\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"presentations\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}, {\"name\": \"reply\"}, {\"name\": \"submitExactDraft\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}], \"writes\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"presentDraftEvidenceGapsAndStatus\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"review\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"position\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue\"}}], \"footprint\": {\"control\": [10], \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}], \"writes\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reviseFromCorrections\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"in\", \"name\": \"submissions\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"presentations\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01DraftEffectInterface::UC01DraftWriteDisposition\", \"SysengUC01DraftValidationInterface::UC01DraftRegistrationDisposition\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01EarlySimulationInterface::EarlySimulationLaunchLane\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01GovernedDraftOrderObservations::UC01DraftWriteObservation\", \"SysengUC01NativeEarlySimulationAnalysis::EarlySimulationMechanism\", \"SysengUC01NativeEarlySimulationAnalysis::MechanismAssessment\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioRetirementCause\", \"SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC05SourceEvidenceInterface::GoModuleStatus\", \"SysengUC05SourceEvidenceInterface::SourceExpressionForm\", \"SysengUC08NativeExecutionInterface::NativeScenarioFrameKind\", \"SysengUC08NativeExecutionInterface::NativeScenarioObservationKind\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\": {\"attributes\": [{\"name\": \"repository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"name\": \"change\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"name\": \"retained\", \"optional\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::change\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::repository\"}], \"writes\": [{\"local\": true, \"name\": \"submittedChange\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedChange\"}, {\"local\": true, \"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedRepository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retained\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"report\"}, {\"name\": \"run\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}], \"writes\": [{\"name\": \"retained\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::retained\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"assessing\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::completeReported\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"partialReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partialReported\"}]}, \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::ModellingInvocation\"]}, {\"name\": \"result\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::CompletedRun\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC14Lifecycle::ModellingInvocation\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::block\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard\"}, \"name\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 3, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::returnEvidence\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard\"}, \"name\": \"returnEvidence\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 4, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::deliver\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard\"}, \"name\": \"deliver\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 5, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"ready\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::ready\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submissions\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::currentRequest\"}, {\"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::examination\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::examination\"}, {\"local\": true, \"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::submissions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"result\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"clarification\"}, {\"name\": \"evidence\"}, {\"name\": \"presentations\"}, {\"name\": \"run\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}], \"writes\": [{\"name\": \"result\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::result\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"captureOutputs\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}, \"own\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}], \"name\": \"execute\", \"nodes\": [\"run\", \"captureOutputs\"], \"owner\": 2, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"running\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::blocked\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"evidenceReturned\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::evidenceReturned\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"reviewDelivered\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::reviewDelivered\"}]}, \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\": {\"attributes\": [{\"name\": \"intent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Lifecycle::EditTargetReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::exact\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard\"}, \"name\": \"exact\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::partial\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evidence\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::intent\"}], \"writes\": [{\"local\": true, \"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedEvidence\"}, {\"local\": true, \"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedIntent\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC13Workflow::LocateEditTargets\"], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"complete\"}, {\"name\": \"gaps\"}, {\"name\": \"run\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::completeReply\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"incompleteReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::incompleteReply\"}]}, \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"acceptedSubmission\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Lifecycle::InvestigationSubmission\"]}, {\"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}, {\"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"acceptedSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"submission\", \"signalType\": \"SysengUC06Lifecycle::InvestigationSubmission\"}}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarify\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard\"}, \"name\": \"clarify\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::deliverContext\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard\"}, \"name\": \"deliverContext\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"acceptedSubmission\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::acceptedSubmission\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::request\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::features\"}, {\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC06Workflow::InvestigateFeatureWorkflow\"], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"context\"}, {\"name\": \"run\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarification\"}, {\"name\": \"context\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"investigating\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"clarificationReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarificationReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"contextReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::contextReturned\"}]}, \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"name\": \"submittedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Reply::SelectionReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedPaths\"}, {\"name\": \"submittedState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedState\"}], \"writes\": [{\"local\": true, \"name\": \"changedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::changedPaths\"}, {\"local\": true, \"name\": \"repositoryState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::repositoryState\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"establishedEmptyRuns\"}, {\"name\": \"establishedEmptyUpdates\"}, {\"name\": \"run\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"runEvidenceGaps\"}, {\"name\": \"runsIncomplete\"}, {\"name\": \"testsToRun\"}, {\"name\": \"testsToUpdate\"}, {\"name\": \"unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\"}, {\"name\": \"updatesIncomplete\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"returnedComplete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedComplete\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"returnedPartial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedPartial\"}]}, \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedSelection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"submittedEndpoints\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"name\": \"submittedCandidates\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answer\", \"guard\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard\"}, \"name\": \"answer\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"source\": 1, \"target\": 2}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedCandidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedCandidates\"}, {\"name\": \"submittedEndpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedEndpoints\"}, {\"name\": \"submittedSelection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedSelection\"}], \"writes\": [{\"local\": true, \"name\": \"candidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::candidates\"}, {\"local\": true, \"name\": \"endpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::endpoints\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runTrace\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"runTrace\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"runTrace\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"answered\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answered\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01EarlySimulationInterface::EarlySimulationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC01EarlySimulationInterface::RequestEarlySimulation\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC05VerificationExecution::ExpectedReply\": [\"SysengUC05VerificationEvidence::ExpectedSourceGenerationResult\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC0901(t *testing.T) {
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
		{"functionSelection", "Stage9UC09Fixtures__functionSelection_pvalue", "{\"captureComplete\": true, \"clarificationFor\": [], \"counterparts\": [\"a\", \"b\"], \"outsideScopeFor\": [], \"traceGapFor\": [], \"verdict\": \"pass\"}", "null"}, {"actionSelection", "Stage9UC09Fixtures__actionSelection_pvalue", "{\"captureComplete\": true, \"clarificationFor\": [], \"counterparts\": [\"f\", \"g\"], \"outsideScopeFor\": [], \"traceGapFor\": [], \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC09VerificationExecutionCases::CheckBidirectionalFunctionActionTraces", slots, providers)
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
