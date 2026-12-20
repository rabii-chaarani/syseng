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
	"Stage9UC11Fixtures__clarified_pvalue":                                                                           modelExpr0,
	"Stage9UC11Fixtures__pathSubset_pvalue":                                                                          modelExpr35,
	"Stage9UC11Fixtures__repositoryA_pvalue":                                                                         modelExpr88,
	"Stage9UC11Fixtures__repositoryB_pvalue":                                                                         modelExpr155,
	"Stage9UC11Fixtures__runGap_pvalue":                                                                              modelExpr195,
	"Stage9UC11Fixtures__unavailableState_pvalue":                                                                    modelExpr234,
	"Stage9UC11Fixtures__unresolvedPath_pvalue":                                                                      modelExpr255,
	"Stage9UC11Fixtures__updateGap_pvalue":                                                                           modelExpr295,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                           modelExpr334,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                           modelExpr336,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                           modelExpr340,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                           modelExpr343,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                          modelExpr351,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                          modelExpr355,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                            modelExpr363,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                           modelExpr365,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                           modelExpr398,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                            modelExpr402,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                    modelExpr419,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                             modelExpr501,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                              modelExpr503,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                            modelExpr505,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                           modelExpr507,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                     modelExpr510,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                       modelExpr512,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                             modelExpr513,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                        modelExpr514,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                     modelExpr515,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                     modelExpr517,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                             modelExpr519,
	"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue":                                                  modelExpr521,
	"SysengUC06Context__BuildContext__reply___400_pvalue":                                                            modelExpr535,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard":                                          modelExpr546,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard":                                   modelExpr551,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue":                             modelExpr556,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue": modelExpr557,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue": modelExpr559,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue":     modelExpr561,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue":      modelExpr563,
	"SysengUC06Selection__ResolveFeature___4017_pguard":                                                              modelExpr565,
	"SysengUC06Selection__ResolveFeature___4018_pguard":                                                              modelExpr567,
	"SysengUC06Selection__ResolveFeature___409_pguard":                                                               modelExpr571,
	"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue":                                              modelExpr573,
	"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue":                                                modelExpr574,
	"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue":                                              modelExpr575,
	"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue":                                             modelExpr576,
	"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue":                                                modelExpr583,
	"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard":                                                   modelExpr586,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue":                                modelExpr589,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue":                                modelExpr591,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue":                                       modelExpr593,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue":                                      modelExpr594,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue":                               modelExpr596,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue":                                     modelExpr598,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard":                                                    modelExpr600,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr602,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue":          modelExpr604,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue":           modelExpr605,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue":           modelExpr606,
	"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard":                                                     modelExpr607,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue":                                 modelExpr609,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue":                                        modelExpr611,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue":                                           modelExpr649,
	"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard":                                                       modelExpr658,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue":                                            modelExpr662,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue":                                            modelExpr665,
	"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue":                                               modelExpr666,
	"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue":                                  modelExpr668,
	"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue":                                      modelExpr670,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard":                                                  modelExpr677,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr687,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue":             modelExpr706,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue":          modelExpr707,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard":                                                   modelExpr708,
	"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                       modelExpr716,
	"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                       modelExpr788,
	"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                       modelExpr790,
	"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                       modelExpr792,
	"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                       modelExpr794,
	"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__changedPaths_pvalue":                               modelExpr795,
	"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__repositoryState_pvalue":                            modelExpr797,
	"SysengUC11VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                              modelExpr799,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue":                                              modelExpr887,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue":                                              modelExpr924,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue":                                              modelExpr930,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue":                                           modelExpr944,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue":                                           modelExpr947,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue":                                           modelExpr953,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue":                                            modelExpr967,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue":                                            modelExpr980,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue":                                        modelExpr1020,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue":                                        modelExpr1025,
	"SysengUC12Assessment__AssessDependencies___4013_pguard":                                                         modelExpr1030,
	"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue":                                          modelExpr1035,
	"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue":                                           modelExpr1041,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue":                                       modelExpr1047,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue":                                       modelExpr1111,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue":                                       modelExpr1117,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue":              modelExpr1130,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue":           modelExpr1132,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue":       modelExpr1133,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard":                                                  modelExpr1134,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard":                                                   modelExpr1140,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue":                                  modelExpr1145,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue":                                  modelExpr1150,
	"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue":                                 modelExpr1171,
	"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue":                                          modelExpr1178,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue":                                      modelExpr1186,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue":                                        modelExpr1188,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue":                           modelExpr1190,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue":                                         modelExpr1192,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue":                                     modelExpr1194,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue":                                 modelExpr1195,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue":                modelExpr1196,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue":           modelExpr1203,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue":             modelExpr1204,
	"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard":                                                        modelExpr1205,
	"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard":                                                      modelExpr1209,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue":                                        modelExpr1213,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue":                                        modelExpr1240,
	"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue":                                              modelExpr1254,
	"SysengUC13Workflow__LocateEditTargets___4013_pguard":                                                            modelExpr1262,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue":                                               modelExpr1264,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue":                                               modelExpr1266,
	"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue":                                                  modelExpr1268,
	"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue":                                      modelExpr1269,
	"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue":                                             modelExpr1270,
	"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue":                                           modelExpr1271,
	"SysengUC14Examination__ExamineSources___407_pguard":                                                             modelExpr1272,
	"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue":                                       modelExpr1277,
	"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue":                                  modelExpr1278,
	"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition":                                          modelExpr1279,
	"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue":                                  modelExpr1282,
	"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition":                                          modelExpr1285,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0":                               modelExpr1288,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard":                                                     modelExpr1291,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0":                             modelExpr1294,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard":                                                   modelExpr1297,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue":                                      modelExpr1304,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0":                      modelExpr1305,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard":                                            modelExpr1308,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue":              modelExpr1315,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue":                  modelExpr1322,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue":                  modelExpr1324,
	"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue":                                 modelExpr1326,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard":                                                modelExpr1349,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard":                                                modelExpr1352,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard":                                                modelExpr1355,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard":                                                modelExpr1359,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue":                      modelExpr1363,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue":                                     modelExpr1365,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue":                                             modelExpr1366,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue":              modelExpr1367,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue":                          modelExpr1371,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue":                          modelExpr1373,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue":                         modelExpr1376,
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new", nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "replacement", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr8}, {Name: "basis", Expr: modelExpr9}}, []modelvalue.Binding{})
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr5}, {Name: "updateLinks", Expr: modelExpr6}, {Name: "runLinks", Expr: modelExpr7}, {Name: "updateGaps", Expr: modelExpr10}, {Name: "runGaps", Expr: modelExpr11}}, []modelvalue.Binding{})
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr13}, {Name: "updateLinks", Expr: modelExpr14}, {Name: "runLinks", Expr: modelExpr15}, {Name: "updateGaps", Expr: modelExpr16}, {Name: "runGaps", Expr: modelExpr17}}, []modelvalue.Binding{})
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr4, modelExpr12)
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr19}, {Name: "reason", Expr: modelExpr20}}, []modelvalue.Binding{})
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr2}, {Name: "paths", Expr: modelExpr3}, {Name: "pathFailures", Expr: modelExpr18}, {Name: "unavailableReason", Expr: modelExpr21}}, []modelvalue.Binding{})
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new:replacement", nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr24}, {Name: "runIds", Expr: modelExpr25}, {Name: "updates", Expr: modelExpr26}, {Name: "runs", Expr: modelExpr27}, {Name: "unresolved", Expr: modelExpr28}, {Name: "updateGaps", Expr: modelExpr29}, {Name: "runGaps", Expr: modelExpr30}, {Name: "emptyUpdates", Expr: modelExpr31}, {Name: "emptyRuns", Expr: modelExpr32}, {Name: "partialUpdates", Expr: modelExpr33}, {Name: "partialRuns", Expr: modelExpr34}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr1}, {Name: "changedPaths", Expr: modelExpr22}, {Name: "expected", Expr: modelExpr23}}, []modelvalue.Binding{})
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr43}, {Name: "basis", Expr: modelExpr44}}, []modelvalue.Binding{})
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "update", nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "deleted API", nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr46}, {Name: "basis", Expr: modelExpr47}}, []modelvalue.Binding{})
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr42, modelExpr45)
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "deleted API", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr50}, {Name: "basis", Expr: modelExpr51}}, []modelvalue.Binding{})
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr53}, {Name: "basis", Expr: modelExpr54}}, []modelvalue.Binding{})
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr49, modelExpr52)
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr40}, {Name: "updateLinks", Expr: modelExpr41}, {Name: "runLinks", Expr: modelExpr48}, {Name: "updateGaps", Expr: modelExpr55}, {Name: "runGaps", Expr: modelExpr56}}, []modelvalue.Binding{})
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr60}, {Name: "basis", Expr: modelExpr61}}, []modelvalue.Binding{})
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr58}, {Name: "updateLinks", Expr: modelExpr59}, {Name: "runLinks", Expr: modelExpr62}, {Name: "updateGaps", Expr: modelExpr63}, {Name: "runGaps", Expr: modelExpr64}}, []modelvalue.Binding{})
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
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

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr66}, {Name: "updateLinks", Expr: modelExpr67}, {Name: "runLinks", Expr: modelExpr68}, {Name: "updateGaps", Expr: modelExpr69}, {Name: "runGaps", Expr: modelExpr70}}, []modelvalue.Binding{})
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr39, modelExpr57, modelExpr65)
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr72}, {Name: "reason", Expr: modelExpr73}}, []modelvalue.Binding{})
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr37}, {Name: "paths", Expr: modelExpr38}, {Name: "pathFailures", Expr: modelExpr71}, {Name: "unavailableReason", Expr: modelExpr74}}, []modelvalue.Binding{})
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:other", nil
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
	return nil, nil
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr77}, {Name: "runIds", Expr: modelExpr78}, {Name: "updates", Expr: modelExpr79}, {Name: "runs", Expr: modelExpr80}, {Name: "unresolved", Expr: modelExpr81}, {Name: "updateGaps", Expr: modelExpr82}, {Name: "runGaps", Expr: modelExpr83}, {Name: "emptyUpdates", Expr: modelExpr84}, {Name: "emptyRuns", Expr: modelExpr85}, {Name: "partialUpdates", Expr: modelExpr86}, {Name: "partialRuns", Expr: modelExpr87}}, []modelvalue.Binding{})
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr36}, {Name: "changedPaths", Expr: modelExpr75}, {Name: "expected", Expr: modelExpr76}}, []modelvalue.Binding{})
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr96}, {Name: "basis", Expr: modelExpr97}}, []modelvalue.Binding{})
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "update", nil
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "deleted API", nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr99}, {Name: "basis", Expr: modelExpr100}}, []modelvalue.Binding{})
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr95, modelExpr98)
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "deleted API", nil
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr103}, {Name: "basis", Expr: modelExpr104}}, []modelvalue.Binding{})
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr106}, {Name: "basis", Expr: modelExpr107}}, []modelvalue.Binding{})
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr102, modelExpr105)
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr93}, {Name: "updateLinks", Expr: modelExpr94}, {Name: "runLinks", Expr: modelExpr101}, {Name: "updateGaps", Expr: modelExpr108}, {Name: "runGaps", Expr: modelExpr109}}, []modelvalue.Binding{})
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr113}, {Name: "basis", Expr: modelExpr114}}, []modelvalue.Binding{})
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

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr111}, {Name: "updateLinks", Expr: modelExpr112}, {Name: "runLinks", Expr: modelExpr115}, {Name: "updateGaps", Expr: modelExpr116}, {Name: "runGaps", Expr: modelExpr117}}, []modelvalue.Binding{})
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr119}, {Name: "updateLinks", Expr: modelExpr120}, {Name: "runLinks", Expr: modelExpr121}, {Name: "updateGaps", Expr: modelExpr122}, {Name: "runGaps", Expr: modelExpr123}}, []modelvalue.Binding{})
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr92, modelExpr110, modelExpr118)
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr125}, {Name: "reason", Expr: modelExpr126}}, []modelvalue.Binding{})
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr90}, {Name: "paths", Expr: modelExpr91}, {Name: "pathFailures", Expr: modelExpr124}, {Name: "unavailableReason", Expr: modelExpr127}}, []modelvalue.Binding{})
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr129, modelExpr130, modelExpr131)
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "update", nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr134, modelExpr135)
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr137, modelExpr138)
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:other", nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:removed", nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "update:deleted API", nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr140, modelExpr141, modelExpr142)
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:deleted API", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run:removed", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr144, modelExpr145)
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr151, modelExpr152)
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr133}, {Name: "runIds", Expr: modelExpr136}, {Name: "updates", Expr: modelExpr139}, {Name: "runs", Expr: modelExpr143}, {Name: "unresolved", Expr: modelExpr146}, {Name: "updateGaps", Expr: modelExpr147}, {Name: "runGaps", Expr: modelExpr148}, {Name: "emptyUpdates", Expr: modelExpr149}, {Name: "emptyRuns", Expr: modelExpr150}, {Name: "partialUpdates", Expr: modelExpr153}, {Name: "partialRuns", Expr: modelExpr154}}, []modelvalue.Binding{})
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr89}, {Name: "changedPaths", Expr: modelExpr128}, {Name: "expected", Expr: modelExpr132}}, []modelvalue.Binding{})
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new", nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "replacement", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr163}, {Name: "basis", Expr: modelExpr164}}, []modelvalue.Binding{})
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr160}, {Name: "updateLinks", Expr: modelExpr161}, {Name: "runLinks", Expr: modelExpr162}, {Name: "updateGaps", Expr: modelExpr165}, {Name: "runGaps", Expr: modelExpr166}}, []modelvalue.Binding{})
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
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

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr168}, {Name: "updateLinks", Expr: modelExpr169}, {Name: "runLinks", Expr: modelExpr170}, {Name: "updateGaps", Expr: modelExpr171}, {Name: "runGaps", Expr: modelExpr172}}, []modelvalue.Binding{})
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr159, modelExpr167)
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr174}, {Name: "reason", Expr: modelExpr175}}, []modelvalue.Binding{})
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr157}, {Name: "paths", Expr: modelExpr158}, {Name: "pathFailures", Expr: modelExpr173}, {Name: "unavailableReason", Expr: modelExpr176}}, []modelvalue.Binding{})
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other", nil
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr178, modelExpr179, modelExpr180)
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new", nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "new:replacement", nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "other:path unresolved", nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr190, modelExpr191)
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr182}, {Name: "runIds", Expr: modelExpr183}, {Name: "updates", Expr: modelExpr184}, {Name: "runs", Expr: modelExpr185}, {Name: "unresolved", Expr: modelExpr186}, {Name: "updateGaps", Expr: modelExpr187}, {Name: "runGaps", Expr: modelExpr188}, {Name: "emptyUpdates", Expr: modelExpr189}, {Name: "emptyRuns", Expr: modelExpr192}, {Name: "partialUpdates", Expr: modelExpr193}, {Name: "partialRuns", Expr: modelExpr194}}, []modelvalue.Binding{})
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr156}, {Name: "changedPaths", Expr: modelExpr177}, {Name: "expected", Expr: modelExpr181}}, []modelvalue.Binding{})
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "R", nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr203}, {Name: "basis", Expr: modelExpr204}}, []modelvalue.Binding{})
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run evidence timeout", nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr200}, {Name: "updateLinks", Expr: modelExpr201}, {Name: "runLinks", Expr: modelExpr202}, {Name: "updateGaps", Expr: modelExpr205}, {Name: "runGaps", Expr: modelExpr206}}, []modelvalue.Binding{})
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr208}, {Name: "updateLinks", Expr: modelExpr209}, {Name: "runLinks", Expr: modelExpr210}, {Name: "updateGaps", Expr: modelExpr211}, {Name: "runGaps", Expr: modelExpr212}}, []modelvalue.Binding{})
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr199, modelExpr207)
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr214}, {Name: "reason", Expr: modelExpr215}}, []modelvalue.Binding{})
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr197}, {Name: "paths", Expr: modelExpr198}, {Name: "pathFailures", Expr: modelExpr213}, {Name: "unavailableReason", Expr: modelExpr216}}, []modelvalue.Binding{})
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr218, modelExpr219)
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run:removed", nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed:run evidence timeout", nil
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr229, modelExpr230)
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr221}, {Name: "runIds", Expr: modelExpr222}, {Name: "updates", Expr: modelExpr223}, {Name: "runs", Expr: modelExpr224}, {Name: "unresolved", Expr: modelExpr225}, {Name: "updateGaps", Expr: modelExpr226}, {Name: "runGaps", Expr: modelExpr227}, {Name: "emptyUpdates", Expr: modelExpr228}, {Name: "emptyRuns", Expr: modelExpr231}, {Name: "partialUpdates", Expr: modelExpr232}, {Name: "partialRuns", Expr: modelExpr233}}, []modelvalue.Binding{})
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr196}, {Name: "changedPaths", Expr: modelExpr217}, {Name: "expected", Expr: modelExpr220}}, []modelvalue.Binding{})
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "offline", nil
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr239}, {Name: "reason", Expr: modelExpr240}}, []modelvalue.Binding{})
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "state unavailable", nil
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr236}, {Name: "paths", Expr: modelExpr237}, {Name: "pathFailures", Expr: modelExpr238}, {Name: "unavailableReason", Expr: modelExpr241}}, []modelvalue.Binding{})
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed:state unavailable", nil
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr244}, {Name: "runIds", Expr: modelExpr245}, {Name: "updates", Expr: modelExpr246}, {Name: "runs", Expr: modelExpr247}, {Name: "unresolved", Expr: modelExpr248}, {Name: "updateGaps", Expr: modelExpr249}, {Name: "runGaps", Expr: modelExpr250}, {Name: "emptyUpdates", Expr: modelExpr251}, {Name: "emptyRuns", Expr: modelExpr252}, {Name: "partialUpdates", Expr: modelExpr253}, {Name: "partialRuns", Expr: modelExpr254}}, []modelvalue.Binding{})
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr235}, {Name: "changedPaths", Expr: modelExpr242}, {Name: "expected", Expr: modelExpr243}}, []modelvalue.Binding{})
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "U", nil
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr262}, {Name: "basis", Expr: modelExpr263}}, []modelvalue.Binding{})
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr265}, {Name: "basis", Expr: modelExpr266}}, []modelvalue.Binding{})
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing update evidence", nil
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr260}, {Name: "updateLinks", Expr: modelExpr261}, {Name: "runLinks", Expr: modelExpr264}, {Name: "updateGaps", Expr: modelExpr267}, {Name: "runGaps", Expr: modelExpr268}}, []modelvalue.Binding{})
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr270}, {Name: "updateLinks", Expr: modelExpr271}, {Name: "runLinks", Expr: modelExpr272}, {Name: "updateGaps", Expr: modelExpr273}, {Name: "runGaps", Expr: modelExpr274}}, []modelvalue.Binding{})
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr259, modelExpr269)
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr276}, {Name: "reason", Expr: modelExpr277}}, []modelvalue.Binding{})
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr257}, {Name: "paths", Expr: modelExpr258}, {Name: "pathFailures", Expr: modelExpr275}, {Name: "unavailableReason", Expr: modelExpr278}}, []modelvalue.Binding{})
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr280, modelExpr281, modelExpr282)
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:removed", nil
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run:removed", nil
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost:path timeout", nil
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed:missing update evidence", nil
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr284}, {Name: "runIds", Expr: modelExpr285}, {Name: "updates", Expr: modelExpr286}, {Name: "runs", Expr: modelExpr287}, {Name: "unresolved", Expr: modelExpr288}, {Name: "updateGaps", Expr: modelExpr289}, {Name: "runGaps", Expr: modelExpr290}, {Name: "emptyUpdates", Expr: modelExpr291}, {Name: "emptyRuns", Expr: modelExpr292}, {Name: "partialUpdates", Expr: modelExpr293}, {Name: "partialRuns", Expr: modelExpr294}}, []modelvalue.Binding{})
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr256}, {Name: "changedPaths", Expr: modelExpr279}, {Name: "expected", Expr: modelExpr283}}, []modelvalue.Binding{})
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "U", nil
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr302}, {Name: "basis", Expr: modelExpr303}}, []modelvalue.Binding{})
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::TestLink", []modelvalue.Binding{{Name: "testId", Expr: modelExpr305}, {Name: "basis", Expr: modelExpr306}}, []modelvalue.Binding{})
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing update evidence", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr300}, {Name: "updateLinks", Expr: modelExpr301}, {Name: "runLinks", Expr: modelExpr304}, {Name: "updateGaps", Expr: modelExpr307}, {Name: "runGaps", Expr: modelExpr308}}, []modelvalue.Binding{})
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::PathTestEvidence", []modelvalue.Binding{{Name: "path", Expr: modelExpr310}, {Name: "updateLinks", Expr: modelExpr311}, {Name: "runLinks", Expr: modelExpr312}, {Name: "updateGaps", Expr: modelExpr313}, {Name: "runGaps", Expr: modelExpr314}}, []modelvalue.Binding{})
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr299, modelExpr309)
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "lost", nil
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path timeout", nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr316}, {Name: "reason", Expr: modelExpr317}}, []modelvalue.Binding{})
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ChangeEvidence", []modelvalue.Binding{{Name: "stateId", Expr: modelExpr297}, {Name: "paths", Expr: modelExpr298}, {Name: "pathFailures", Expr: modelExpr315}, {Name: "unavailableReason", Expr: modelExpr318}}, []modelvalue.Binding{})
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed", nil
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr320, modelExpr321)
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both", nil
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run", nil
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "both:removed", nil
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "run:removed", nil
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "removed:missing update evidence", nil
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty", nil
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr323}, {Name: "runIds", Expr: modelExpr324}, {Name: "updates", Expr: modelExpr325}, {Name: "runs", Expr: modelExpr326}, {Name: "unresolved", Expr: modelExpr327}, {Name: "updateGaps", Expr: modelExpr328}, {Name: "runGaps", Expr: modelExpr329}, {Name: "emptyUpdates", Expr: modelExpr330}, {Name: "emptyRuns", Expr: modelExpr331}, {Name: "partialUpdates", Expr: modelExpr332}, {Name: "partialRuns", Expr: modelExpr333}}, []modelvalue.Binding{})
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "repositoryState", Expr: modelExpr296}, {Name: "changedPaths", Expr: modelExpr319}, {Name: "expected", Expr: modelExpr322}}, []modelvalue.Binding{})
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr335)
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr338)
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr337, modelExpr339)
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr341, modelExpr342)
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr346)
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr345, modelExpr347, modelExpr348)
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr344}, {Name: "unresolvedSelection", Expr: modelExpr349}, {Name: "unresolvedCategories", Expr: modelExpr350}}, []modelvalue.Binding{})
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr352}, {Name: "unresolvedSelection", Expr: modelExpr353}, {Name: "unresolvedCategories", Expr: modelExpr354}}, []modelvalue.Binding{})
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr357)
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr361)
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr360, modelExpr362)
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr359(scope)
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr356, modelExpr358)
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr364)
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr370)
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr369)
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr368, modelExpr371, modelExpr372)
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr376)
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr375)
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr374, modelExpr377, modelExpr378)
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr382)
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr381)
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr380, modelExpr383, modelExpr384)
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr388)
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr387)
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr386, modelExpr389, modelExpr390)
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr394)
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr393)
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr392, modelExpr395, modelExpr396)
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr367, modelExpr373, modelExpr379, modelExpr385, modelExpr391)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr366)
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr397}})
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr399}, {Name: "unresolvedSelection", Expr: modelExpr400}, {Name: "unresolvedCategories", Expr: modelExpr401}}, []modelvalue.Binding{})
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr406)
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr405)
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr409)
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr408)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr412)
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr411)
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr415)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr414)
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr418)
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr417)
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr403}, {Name: "folders", Expr: modelExpr404}, {Name: "modules", Expr: modelExpr407}, {Name: "internalParts", Expr: modelExpr410}, {Name: "interfaces", Expr: modelExpr413}, {Name: "dependencies", Expr: modelExpr416}}, []modelvalue.Binding{})
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr422)
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr421)
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr425)
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr424)
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr429)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr428)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr432)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr431)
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
	return modelvalue.Project(scope, "failure", modelExpr437)
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr436)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr440)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr439)
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr435, modelExpr438, modelExpr441)
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr445)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr444)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr448)
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr447)
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr443, modelExpr446, modelExpr449)
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr453)
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr452)
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr457)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr456)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr459)
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr455, modelExpr458)
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr451, modelExpr454, modelExpr460)
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr464)
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr463)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr467)
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr466)
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr462, modelExpr465, modelExpr468)
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr472)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr471)
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr475)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr474)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr470, modelExpr473, modelExpr476)
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr480)
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr479)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr483)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr482)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr478, modelExpr481, modelExpr484)
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr488)
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr487)
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr491)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr490)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr486, modelExpr489, modelExpr492)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr496)
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr495)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr499)
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr498)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr494, modelExpr497, modelExpr500)
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr420}, {Name: "hasFailure", Expr: modelExpr423}, {Name: "why", Expr: modelExpr426}, {Name: "selection", Expr: modelExpr434}, {Name: "categories", Expr: modelExpr442}, {Name: "correctUse", Expr: modelExpr450}, {Name: "folders", Expr: modelExpr461}, {Name: "modules", Expr: modelExpr469}, {Name: "internalParts", Expr: modelExpr477}, {Name: "interfaces", Expr: modelExpr485}, {Name: "dependencies", Expr: modelExpr493}}, []modelvalue.Binding{})
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr502)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr504)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr506)
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr509)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr508)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr511)
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr516)
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr518)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr520)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr523)
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "symptoms")
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observation", modelExpr529)
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr527, modelExpr528)
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr532)
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr534)
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr531, modelExpr533)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr526, modelExpr530)
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr525(scope)
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "relation", modelExpr522, modelExpr524)
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actions", modelExpr537)
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr539)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr541)
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr543)
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "compareSymptoms")
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "supported", modelExpr545)
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC06Evidence::InvestigationContext", []modelvalue.Binding{{Name: "actions", Expr: modelExpr536}, {Name: "outcomes", Expr: modelExpr538}, {Name: "functions", Expr: modelExpr540}, {Name: "gaps", Expr: modelExpr542}, {Name: "comparisons", Expr: modelExpr544}}, []modelvalue.Binding{})
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr548)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr550)
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr547, modelExpr549)
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr553)
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr555)
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr552, modelExpr554)
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr558)
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr560)
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "features", modelExpr562)
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr564)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr566)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr569)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ">", modelExpr568, modelExpr570)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr572)
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ambiguous selection", nil
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing selection", nil
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching feature", nil
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr581)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr580, modelExpr582)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr579(scope)
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr577, modelExpr578)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr584, modelExpr585)
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr588)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr587)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr590)
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "symptoms", modelExpr592)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr595)
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr597)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "collectContext")
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr599)
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr601)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runTrace")
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr603)
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedCandidates")
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEndpoints")
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedSelection")
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr608)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr610}}, []modelvalue.Binding{})
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointKind", modelExpr615)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr614, modelExpr616)
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr623)
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr626)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr628)
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr625, modelExpr627)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr622, modelExpr624)
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr621(scope)
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr619, modelExpr620)
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr631)
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr630(scope)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr618, modelExpr629)
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr638)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr641)
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr643)
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr640, modelExpr642)
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr637, modelExpr639)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr636(scope)
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr634, modelExpr635)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr646)
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr645(scope)
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr633, modelExpr644)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr613, modelExpr617, modelExpr632)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr612)
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "endpoint", Expr: modelExpr647}, {Name: "candidates", Expr: modelExpr648}})
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr651)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "knownOutside", modelExpr654)
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr656)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr653, modelExpr655, modelExpr657)
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "traceGapFor", Expr: modelExpr650}, {Name: "outsideScopeFor", Expr: modelExpr652}}, []modelvalue.Binding{})
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr660)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr659, modelExpr661)
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr663, modelExpr664)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr667)
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "clarificationFor", Expr: modelExpr669}}, []modelvalue.Binding{})
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoints")
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr675)
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr674, modelExpr676)
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr673(scope)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "endpoint", modelExpr671, modelExpr672)
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr680)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr683)
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr682)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr679, modelExpr681)
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr686)
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr685)
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr678, modelExpr684)
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr689)
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr691)
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedPaths", modelExpr693)
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateEvidenceGaps", modelExpr695)
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidenceGaps", modelExpr697)
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyUpdates", modelExpr699)
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyRuns", modelExpr701)
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr703)
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr705)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Reply::SelectionReply", []modelvalue.Binding{{Name: "testsToUpdate", Expr: modelExpr688}, {Name: "testsToRun", Expr: modelExpr690}, {Name: "unresolvedPaths", Expr: modelExpr692}, {Name: "updateEvidenceGaps", Expr: modelExpr694}, {Name: "runEvidenceGaps", Expr: modelExpr696}, {Name: "establishedEmptyUpdates", Expr: modelExpr698}, {Name: "establishedEmptyRuns", Expr: modelExpr700}, {Name: "updatesIncomplete", Expr: modelExpr702}, {Name: "runsIncomplete", Expr: modelExpr704}}, []modelvalue.Binding{})
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedPaths")
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedState")
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr710)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr713)
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr715)
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr712, modelExpr714)
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr709, modelExpr711)
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr719)
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr718)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr722)
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr721)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selected")
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "bases", modelExpr729)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr734)
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return ":", nil
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr733, modelExpr735)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "basis")
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr732, modelExpr736)
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr731(scope)
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "basis", modelExpr728, modelExpr730)
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr727(scope)
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "result", modelExpr725, modelExpr726)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr724)
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr738)
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "selected", Expr: modelExpr737}})
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr741)
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "selected", Expr: modelExpr740}})
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr749)
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return ":", nil
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr748, modelExpr750)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr752)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr747, modelExpr751)
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr746(scope)
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "gap", modelExpr744, modelExpr745)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr743)
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedPaths", modelExpr754)
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "unresolved", Expr: modelExpr753}})
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "paths")
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "updating")
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr763)
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr765)
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr761, modelExpr762, modelExpr764)
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr770)
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return ":", nil
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr769, modelExpr771)
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr768, modelExpr772)
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr767(scope)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "gap", modelExpr760, modelExpr766)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr759(scope)
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "evidence", modelExpr757, modelExpr758)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr756)
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateEvidenceGaps", modelExpr774)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "paths", Expr: modelExpr773}, {Name: "updating", Expr: modelExpr775}})
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidenceGaps", modelExpr778)
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "paths", Expr: modelExpr777}, {Name: "updating", Expr: modelExpr779}})
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyUpdates", modelExpr781)
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyRuns", modelExpr783)
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr785)
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr787)
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "updateIds", Expr: modelExpr717}, {Name: "runIds", Expr: modelExpr720}, {Name: "updates", Expr: modelExpr723}, {Name: "runs", Expr: modelExpr739}, {Name: "unresolved", Expr: modelExpr742}, {Name: "updateGaps", Expr: modelExpr755}, {Name: "runGaps", Expr: modelExpr776}, {Name: "emptyUpdates", Expr: modelExpr780}, {Name: "emptyRuns", Expr: modelExpr782}, {Name: "partialUpdates", Expr: modelExpr784}, {Name: "partialRuns", Expr: modelExpr786}}, []modelvalue.Binding{})
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateIds", modelExpr789)
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runIds", modelExpr791)
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolved", modelExpr793)
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "changedPaths", modelExpr796)
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "repositoryState", modelExpr798)
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr801)
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr819)
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr821)
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr818, modelExpr820)
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr826, modelExpr827)
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr825(scope)
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr823, modelExpr824)
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr817, modelExpr822)
}

func modelCalc6(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr816)
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateIds", modelExpr829)
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateIds", modelExpr831)
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr828}, {Name: "expected", Expr: modelExpr830}})
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runIds", modelExpr834)
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runIds", modelExpr836)
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr833}, {Name: "expected", Expr: modelExpr835}})
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr815, modelExpr832)
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updates", modelExpr839)
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updates", modelExpr841)
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr838}, {Name: "expected", Expr: modelExpr840}})
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr814, modelExpr837)
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runs", modelExpr844)
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runs", modelExpr846)
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr843}, {Name: "expected", Expr: modelExpr845}})
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr813, modelExpr842)
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolved", modelExpr849)
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolved", modelExpr851)
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr848}, {Name: "expected", Expr: modelExpr850}})
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr812, modelExpr847)
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr854)
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr856)
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr853}, {Name: "expected", Expr: modelExpr855}})
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr811, modelExpr852)
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr859)
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr861)
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr858}, {Name: "expected", Expr: modelExpr860}})
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr810, modelExpr857)
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emptyUpdates", modelExpr864)
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emptyUpdates", modelExpr866)
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr863}, {Name: "expected", Expr: modelExpr865}})
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr809, modelExpr862)
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emptyRuns", modelExpr869)
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "emptyRuns", modelExpr871)
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr868}, {Name: "expected", Expr: modelExpr870}})
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr808, modelExpr867)
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partialUpdates", modelExpr874)
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partialUpdates", modelExpr876)
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr873, modelExpr875)
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr807, modelExpr872)
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partialRuns", modelExpr879)
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partialRuns", modelExpr881)
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr878, modelExpr880)
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr806, modelExpr877)
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr805)
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr884)
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr882}, {Name: "expected", Expr: modelExpr883}})
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr804, modelExpr885, modelExpr886)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr800, modelExpr802, modelExpr803)
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr890)
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr894, modelExpr895)
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr893)
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr889, modelExpr891, modelExpr892)
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr898)
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr909)
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr908, modelExpr910)
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr907(scope)
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr905, modelExpr906)
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "basis", modelExpr913)
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr912(scope)
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "link", modelExpr904, modelExpr911)
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::SelectedTest", []modelvalue.Binding{{Name: "testId", Expr: modelExpr902}, {Name: "bases", Expr: modelExpr903}}, []modelvalue.Binding{})
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr920)
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr919, modelExpr921)
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr918(scope)
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr916, modelExpr917)
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr915}})
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr901, modelExpr914)
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr897, modelExpr899, modelExpr900)
}

func modelCalc7(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "key", Expr: modelExpr888}}, modelExpr896)
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr923)
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr922}})
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr929)
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr928)
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr927(scope)
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr925, modelExpr926)
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr937)
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr936)
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr940)
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr939)
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr935, modelExpr938)
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr934(scope)
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr932, modelExpr933)
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr943)
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr942(scope)
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr931, modelExpr941)
}

func modelExpr946(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr945(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr946)
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr945}})
}

func modelExpr948(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr952(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr951(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr952)
}

func modelExpr950(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr951)
}

func modelExpr949(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr950(scope)
}

func modelExpr947(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr948, modelExpr949)
}

func modelExpr955(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr960(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr959(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr960)
}

func modelExpr958(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr959)
}

func modelExpr963(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr962(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr963)
}

func modelExpr961(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr962)
}

func modelExpr957(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr958, modelExpr961)
}

func modelExpr956(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr957(scope)
}

func modelExpr954(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr955, modelExpr956)
}

func modelExpr966(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr965(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr966)
}

func modelExpr964(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr965(scope)
}

func modelExpr953(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr954, modelExpr964)
}

func modelExpr970(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr969(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr970)
}

func modelExpr968(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr969)
}

func modelExpr971(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr974(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr973(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "paths", modelExpr974)
}

func modelExpr977(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr979(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr978(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr979)
}

func modelExpr976(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr977, modelExpr978)
}

func modelExpr975(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr976(scope)
}

func modelExpr972(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr973, modelExpr975)
}

func modelExpr967(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr968, modelExpr971, modelExpr972)
}

func modelExpr982(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr986(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr990(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr989(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr990)
}

func modelExpr991(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr988(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr989, modelExpr991)
}

func modelExpr987(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr988(scope)
}

func modelExpr985(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "exists", "record", modelExpr986, modelExpr987)
}

func modelExpr984(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr985)
}

func modelExpr983(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr984(scope)
}

func modelExpr981(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr982, modelExpr983)
}

func modelExpr996(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr995(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "pathFailures", modelExpr996)
}

func modelExpr1000(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr999(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr1000)
}

func modelExpr1001(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr998(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr999, modelExpr1001)
}

func modelExpr997(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr998(scope)
}

func modelExpr994(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "gap", modelExpr995, modelExpr997)
}

func modelExpr1003(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr1007(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1006(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr1007)
}

func modelExpr1005(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1006)
}

func modelExpr1009(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1008(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr1009)
}

func modelExpr1012(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr1011(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1012)
}

func modelExpr1015(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr1016(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1014(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1015, modelExpr1016)
}

func modelExpr1013(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr1014)
}

func modelExpr1017(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path unresolved", nil
}

func modelExpr1010(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1011, modelExpr1013, modelExpr1017)
}

func modelExpr1004(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1005, modelExpr1008, modelExpr1010)
}

func modelExpr1002(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr1003}, {Name: "reason", Expr: modelExpr1004}}, []modelvalue.Binding{})
}

func modelCalc8(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "failures", Expr: modelExpr994}}, modelExpr1002)
}

func modelExpr1018(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr1019(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr993(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc8(scope, []modelvalue.Binding{{Name: "evidence", Expr: modelExpr1018}, {Name: "path", Expr: modelExpr1019}})
}

func modelExpr992(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr993(scope)
}

func modelExpr980(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "path", modelExpr981, modelExpr992)
}

func modelExpr1022(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr1021(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1022)
}

func modelExpr1024(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "updateEvidenceGaps")
}

func modelExpr1023(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1024)
}

func modelExpr1020(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1021, modelExpr1023)
}

func modelExpr1027(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr1026(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1027)
}

func modelExpr1029(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidenceGaps")
}

func modelExpr1028(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1029)
}

func modelExpr1025(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1026, modelExpr1028)
}

func modelExpr1032(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr1031(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1032)
}

func modelExpr1034(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr1033(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1034)
}

func modelExpr1030(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1031, modelExpr1033)
}

func modelExpr1036(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1037(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1038(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1039(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1040(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1035(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr1036}, {Name: "downstream", Expr: modelExpr1037}, {Name: "unresolvedTargets", Expr: modelExpr1038}, {Name: "unresolvedRelations", Expr: modelExpr1039}, {Name: "incomplete", Expr: modelExpr1040}}, []modelvalue.Binding{})
}

func modelExpr1042(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1043(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1044(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr1045(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr1046(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1041(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr1042}, {Name: "downstream", Expr: modelExpr1043}, {Name: "unresolvedTargets", Expr: modelExpr1044}, {Name: "unresolvedRelations", Expr: modelExpr1045}, {Name: "incomplete", Expr: modelExpr1046}}, []modelvalue.Binding{})
}

func modelExpr1049(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1048(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1049)
}

func modelExpr1051(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1056(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1058(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1057(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1058)
}

func modelExpr1055(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1056, modelExpr1057)
}

func modelExpr1061(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1060(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1061)
}

func modelExpr1059(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1060)
}

func modelExpr1054(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1055, modelExpr1059)
}

func modelExpr1064(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1066(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1065(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1066)
}

func modelExpr1063(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1064, modelExpr1065)
}

func modelExpr1062(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1063)
}

func modelExpr1053(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1054, modelExpr1062)
}

func modelExpr1052(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1053(scope)
}

func modelExpr1050(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1051, modelExpr1052)
}

func modelExpr1069(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1068(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1069)
}

func modelExpr1070(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1073(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1077(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1081(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1080(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1081)
}

func modelExpr1083(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1082(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1083)
}

func modelExpr1079(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1080, modelExpr1082)
}

func modelExpr1078(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1079(scope)
}

func modelExpr1076(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1077, modelExpr1078)
}

func modelExpr1084(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1075(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1076, modelExpr1084)
}

func modelExpr1087(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1086(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1087)
}

func modelExpr1090(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1089(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr1090)
}

func modelExpr1092(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1091(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1092)
}

func modelExpr1088(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1089, modelExpr1091)
}

func modelExpr1095(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1094(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1095)
}

func modelExpr1097(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1096(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1097)
}

func modelExpr1093(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1094, modelExpr1096)
}

func modelExpr1085(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1086}, {Name: "nodes", Expr: modelExpr1088}, {Name: "relationIds", Expr: modelExpr1093}}, []modelvalue.Binding{})
}

func modelCalc10(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "parentPath", Expr: modelExpr1075}}, modelExpr1085)
}

func modelExpr1098(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1099(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1100, modelExpr1101)
}

func modelExpr1074(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc10(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1098}, {Name: "edge", Expr: modelExpr1099}})
}

func modelExpr1072(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1073, modelExpr1074)
}

func modelExpr1102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1071(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc9(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1072}, {Name: "relations", Expr: modelExpr1102}})
}

func modelExpr1067(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1068, modelExpr1070, modelExpr1071)
}

func modelCalc9(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "keys", Expr: modelExpr1048}, {Name: "eligible", Expr: modelExpr1050}}, modelExpr1067)
}

func modelExpr1104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1107}, {Name: "nodes", Expr: modelExpr1108}, {Name: "relationIds", Expr: modelExpr1109}}, []modelvalue.Binding{})
}

func modelExpr1105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1106(scope)
}

func modelExpr1103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "key", modelExpr1104, modelExpr1105)
}

func modelExpr1110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1047(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc9(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1103}, {Name: "relations", Expr: modelExpr1110}})
}

func modelExpr1112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1116)
}

func modelExpr1114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1115)
}

func modelExpr1113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1114(scope)
}

func modelExpr1111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1112, modelExpr1113)
}

func modelExpr1119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1124)
}

func modelExpr1126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1126)
}

func modelExpr1122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1123, modelExpr1125)
}

func modelExpr1129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1129)
}

func modelExpr1127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1128)
}

func modelExpr1121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1122, modelExpr1127)
}

func modelExpr1120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1121(scope)
}

func modelExpr1118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1119, modelExpr1120)
}

func modelExpr1117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1118)
}

func modelExpr1131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1131)
}

func modelExpr1132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1136)
}

func modelExpr1139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1139)
}

func modelExpr1137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1138)
}

func modelExpr1134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1135, modelExpr1137)
}

func modelExpr1142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1142)
}

func modelExpr1144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1144)
}

func modelExpr1140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1141, modelExpr1143)
}

func modelExpr1147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "elements", modelExpr1147)
}

func modelExpr1149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidencedElements", modelExpr1149)
}

func modelExpr1145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1146, modelExpr1148)
}

func modelExpr1153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1153)
}

func modelExpr1159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "superseded", modelExpr1159)
}

func modelExpr1161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1161)
}

func modelExpr1157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1158, modelExpr1160)
}

func modelExpr1156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1157)
}

func modelExpr1166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1166)
}

func modelExpr1164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1165)
}

func modelExpr1168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1168)
}

func modelExpr1163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1164, modelExpr1167)
}

func modelExpr1162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1163)
}

func modelExpr1155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1156, modelExpr1162)
}

func modelExpr1154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1155(scope)
}

func modelExpr1151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1152, modelExpr1154)
}

func modelExpr1170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1170)
}

func modelExpr1150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1151, modelExpr1169)
}

func modelExpr1173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1173)
}

func modelExpr1176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1176, modelExpr1177)
}

func modelExpr1174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1175(scope)
}

func modelExpr1171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1172, modelExpr1174)
}

func modelExpr1180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1180)
}

func modelExpr1184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1184, modelExpr1185)
}

func modelExpr1182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1183)
}

func modelExpr1181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1182(scope)
}

func modelExpr1178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1179, modelExpr1181)
}

func modelExpr1187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1187)
}

func modelExpr1189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "live", modelExpr1189)
}

func modelExpr1191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1191)
}

func modelExpr1193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr1192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1193)
}

func modelExpr1194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedChange")
}

func modelExpr1195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedRepository")
}

func modelExpr1198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1198)
}

func modelExpr1200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1200)
}

func modelExpr1202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1202)
}

func modelExpr1196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC13Lifecycle::EditTargetReply", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1197}, {Name: "targets", Expr: modelExpr1199}, {Name: "gaps", Expr: modelExpr1201}}, []modelvalue.Binding{})
}

func modelExpr1203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1207)
}

func modelExpr1208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1206, modelExpr1208)
}

func modelExpr1211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1211)
}

func modelExpr1212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1210, modelExpr1212)
}

func modelExpr1218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1218)
}

func modelExpr1216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1217)
}

func modelExpr1221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1221)
}

func modelExpr1219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1220)
}

func modelExpr1215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1216, modelExpr1219)
}

func modelExpr1222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "intended edit unspecified", nil
}

func modelExpr1223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1215, modelExpr1222, modelExpr1223)
}

func modelExpr1225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1225)
}

func modelExpr1228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1228)
}

func modelExpr1233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1237)
}

func modelExpr1238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "role")
}

func modelExpr1235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1236, modelExpr1238)
}

func modelExpr1234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1235(scope)
}

func modelExpr1232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1233, modelExpr1234)
}

func modelExpr1231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1232)
}

func modelExpr1239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr1231, modelExpr1239)
}

func modelExpr1229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1230(scope)
}

func modelExpr1226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "role", modelExpr1227, modelExpr1229)
}

func modelExpr1213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1214, modelExpr1224, modelExpr1226)
}

func modelExpr1241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "other")
}

func modelExpr1249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1250)
}

func modelExpr1252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1252)
}

func modelExpr1248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1249, modelExpr1251)
}

func modelExpr1247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1248(scope)
}

func modelExpr1245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "other", modelExpr1246, modelExpr1247)
}

func modelExpr1244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1245)
}

func modelExpr1253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1244, modelExpr1253)
}

func modelExpr1242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1243(scope)
}

func modelExpr1240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1241, modelExpr1242)
}

func modelExpr1255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryEvidence")
}

func modelExpr1259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1259)
}

func modelExpr1261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1261)
}

func modelExpr1257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1258, modelExpr1260)
}

func modelExpr1256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1257(scope)
}

func modelExpr1254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1255, modelExpr1256)
}

func modelExpr1263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1263)
}

func modelExpr1265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1265)
}

func modelExpr1267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1267)
}

func modelExpr1268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedIntent")
}

func modelExpr1269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEvidence")
}

func modelExpr1270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1274)
}

func modelExpr1276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1276)
}

func modelExpr1272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1273, modelExpr1275)
}

func modelExpr1277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Requested snapshot inaccessible. Supply access to the requested snapshot.", nil
}

func modelExpr1281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1281)
}

func modelExpr1279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1280)
}

func modelExpr1283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr1284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Ambiguous scope. Identify the intended code elements.", nil
}

func modelExpr1282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1283, modelExpr1284)
}

func modelExpr1287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1287)
}

func modelExpr1285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1286)
}

func modelExpr1290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1290)
}

func modelExpr1288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1289(scope)
}

func modelExpr1293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1293)
}

func modelExpr1291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1292)
}

func modelExpr1296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1296)
}

func modelExpr1294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1295(scope)
}

func modelExpr1300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1300)
}

func modelExpr1298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1299)
}

func modelExpr1303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1303)
}

func modelExpr1301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1302)
}

func modelExpr1297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1298, modelExpr1301)
}

func modelExpr1304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1307)
}

func modelExpr1305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1306(scope)
}

func modelExpr1311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1311)
}

func modelExpr1309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1310)
}

func modelExpr1314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1314)
}

func modelExpr1312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1313)
}

func modelExpr1308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1309, modelExpr1312)
}

func modelExpr1317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1317)
}

func modelExpr1319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1319)
}

func modelExpr1321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1321)
}

func modelExpr1315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Lifecycle::CompletedRun", []modelvalue.Binding{{Name: "evidence", Expr: modelExpr1316}, {Name: "clarification", Expr: modelExpr1318}, {Name: "presentations", Expr: modelExpr1320}}, []modelvalue.Binding{})
}

func modelExpr1323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "examination", modelExpr1323)
}

func modelExpr1325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submissions", modelExpr1325)
}

func modelExpr1328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr1328)
}

func modelExpr1331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1331)
}

func modelExpr1332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr1335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1335)
}

func modelExpr1336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr1337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "incomplete", nil
}

func modelExpr1333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1334, modelExpr1336, modelExpr1337)
}

func modelExpr1329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1330, modelExpr1332, modelExpr1333)
}

func modelExpr1339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "findings", modelExpr1339)
}

func modelExpr1343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1343)
}

func modelExpr1345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1345)
}

func modelExpr1341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1342, modelExpr1344)
}

func modelExpr1346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr1348)
}

func modelExpr1340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1341, modelExpr1346, modelExpr1347)
}

func modelExpr1326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Validation::ValidationReply", []modelvalue.Binding{{Name: "contents", Expr: modelExpr1327}, {Name: "status", Expr: modelExpr1329}, {Name: "findings", Expr: modelExpr1338}, {Name: "blocker", Expr: modelExpr1340}}, []modelvalue.Binding{})
}

func modelExpr1351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1351)
}

func modelExpr1349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1350)
}

func modelExpr1354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1354)
}

func modelExpr1352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1353)
}

func modelExpr1356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1358)
}

func modelExpr1355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<=", modelExpr1356, modelExpr1357)
}

func modelExpr1360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1362)
}

func modelExpr1359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<", modelExpr1360, modelExpr1361)
}

func modelExpr1364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1364)
}

func modelExpr1365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examination")
}

func modelExpr1366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "presentations")
}

func modelExpr1370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitExactDraft")
}

func modelExpr1369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1370)
}

func modelExpr1367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1368, modelExpr1369)
}

func modelExpr1372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1372)
}

func modelExpr1374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1374, modelExpr1375)
}

func modelExpr1377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1377, modelExpr1378)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC06Context::BuildContext\": {\"attributes\": [{\"name\": \"symptoms\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Context::BuildContext\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"types\": [\"SysengUC06Evidence::SymptomRelation\"]}], \"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"expected\"}, {\"name\": \"observation\"}, {\"name\": \"outcomes\"}, {\"name\": \"relation\"}, {\"name\": \"relations\"}, {\"name\": \"symptoms\", \"symbol\": \"SysengUC06Context::BuildContext::symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"compareSymptoms\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext::reply\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__reply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actions\"}, {\"name\": \"compareSymptoms\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"functions\"}, {\"name\": \"gaps\"}, {\"name\": \"outcomes\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Context::BuildContext::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC06Context::BuildContext::reply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"in\", \"name\": \"symptoms\", \"optional\": true, \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Context::BuildContext\"}, \"SysengUC06Selection::ResolveFeature\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___409_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4017_pguard\"}, \"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4018_pguard\"}, \"source\": 5, \"target\": 8}, {\"else\": true, \"source\": 5, \"target\": 10}, {\"source\": 6, \"target\": 7}, {\"source\": 8, \"target\": 9}, {\"source\": 10, \"target\": 11}], \"finals\": [3, 7, 9, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Selection::ResolveFeature\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"presence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Selection::ResolveFeature::features\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reportUnmatched\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"reportAmbiguous\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selected\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"selectFeature\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC06Selection::ResolveFeature\"}, \"SysengUC06Workflow::InvestigateFeatureWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"selection\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::features\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC06Selection::ResolveFeature\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolved\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::clarification\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnClarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue\"}}, {\"direction\": \"in\", \"name\": \"symptoms\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}, {\"name\": \"symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::evidence\"}, {\"local\": true, \"name\": \"symptoms\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::symptoms\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"collectContext\", \"performs\": [\"SysengUC06Context::BuildContext\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"collectContext\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"name\": \"context\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::context\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnContext\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\"}, \"SysengUC09ResolvedTrace::AssessResolvedTrace\": {\"attributes\": [{\"name\": \"established\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"established\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::evidence\"}], \"writes\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"qualifyLinks\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\"}, {\"footprint\": {\"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"linkResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"presentCounterparts\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"knownOutside\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportGap\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\"}, \"SysengUC09Workflow::TraceSelectionWorkflow\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\"}, {\"name\": \"endpoints\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::endpoints\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"requestClarification\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue\"}}, {\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::candidates\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}], \"writes\": [{\"local\": true, \"name\": \"endpoint\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::endpoint\"}, {\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::evidence\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC09ResolvedTrace::AssessResolvedTrace\"], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"present\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"endpoints\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"candidates\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\"}, \"SysengUC11VerificationExecutionCases::CheckChangedFileTestSelections\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11VerificationExecutionCases::CheckChangedFileTestSelections\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__changedPaths_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedUpdateIds\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedRunIds\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedPathGaps\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC11VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC11VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedUpdateIds\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedRunIds\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedPathGaps\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC11VerificationExecutionCases::CheckChangedFileTestSelections\"}, \"SysengUC11VerificationExecutionCases::CheckTestSelectionGapsAndRetention\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11VerificationExecutionCases::CheckTestSelectionGapsAndRetention\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__exercise__changedPaths_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedUpdateIds\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedRunIds\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedPathGaps\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC11VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC11VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC11VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedUpdateIds\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedRunIds\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedPathGaps\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC11VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC11VerificationExecutionCases::CheckTestSelectionGapsAndRetention\"}, \"SysengUC11Workflow::SelectTestsForChange\": {\"attributes\": [{\"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyUpdates\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyRuns\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"updatesIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"runsIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"resolved\", \"optional\": true, \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 4, \"target\": 5}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11Workflow::SelectTestsForChange\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"resolved\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedPaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"changedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::changedPaths\"}, {\"name\": \"path\"}, {\"name\": \"paths\"}, {\"name\": \"record\"}, {\"name\": \"repositoryState\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::repositoryState\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unavailableReason\"}], \"writes\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolvePaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToUpdate\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"updateEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"updateGaps\"}, {\"name\": \"updateLinks\"}, {\"name\": \"updateLinks\"}], \"writes\": [{\"name\": \"establishedEmptyUpdates\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyUpdates\"}, {\"name\": \"testsToUpdate\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToUpdate\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToRun\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"runGaps\"}, {\"name\": \"runLinks\"}, {\"name\": \"runLinks\"}], \"writes\": [{\"name\": \"establishedEmptyRuns\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyRuns\"}, {\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"testsToRun\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToRun\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"assessRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}], \"writes\": [{\"name\": \"runsIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runsIncomplete\"}, {\"name\": \"updatesIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updatesIncomplete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnSelections\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"testsToUpdate\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"testsToRun\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"unresolvedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ResolutionGap\"]}, {\"direction\": \"out\", \"name\": \"updateEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"runEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyUpdates\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyRuns\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC11Workflow::SelectTestsForChange\"}, \"SysengUC12Assessment::AssessDependencies\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"reached\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"downstream\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"unresolvedRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC12Assessment__AssessDependencies___4013_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Assessment::AssessDependencies\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reached\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"downstream\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedRelations\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"affected\"}, {\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"edge\"}, {\"name\": \"effect\"}, {\"name\": \"key\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::live\"}, {\"name\": \"origin\"}, {\"name\": \"p\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"relationIds\"}], \"writes\": [{\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"traceDependencies\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resultRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnPartial\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Assessment::AssessDependencies\"}, \"SysengUC12Resolution::ResolveImpactInputs\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"known\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Resolution::ResolveImpactInputs\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"known\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"live\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"edge\"}, {\"name\": \"elements\"}, {\"name\": \"evidencedElements\"}, {\"name\": \"identity\"}, {\"name\": \"relations\"}, {\"name\": \"relations\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::repository\"}, {\"name\": \"superseded\"}], \"writes\": [{\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::live\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"bindSubmittedEvidence\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"resolveChange\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"direct\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::direct\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"establishDirectEffects\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}], \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\"}, \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedChange\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedChange\"}, {\"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedRepository\"}], \"writes\": [{\"local\": true, \"name\": \"change\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::change\"}, {\"local\": true, \"name\": \"repository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::repository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC12Resolution::ResolveImpactInputs\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"direct\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue\"}}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue\"}}, {\"direction\": \"in\", \"name\": \"live\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\"}, {\"name\": \"live\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"name\": \"unresolvedTargets\"}], \"writes\": [{\"local\": true, \"name\": \"direct\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::direct\"}, {\"local\": true, \"name\": \"live\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::live\"}, {\"local\": true, \"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC12Assessment::AssessDependencies\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\", \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"name\": \"report\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"}, \"SysengUC13Resolution::ResolveEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"candidates\", \"optional\": true, \"types\": [\"SysengUC13Evidence::EditEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Resolution::ResolveEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"candidates\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::repositoryEvidence\"}, {\"name\": \"requiredRoles\"}], \"writes\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"matchRoles\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}, {\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"openQuestions\"}, {\"name\": \"other\"}, {\"name\": \"requiredRoles\"}, {\"name\": \"role\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUniqueness\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC13Resolution::ResolveEditTargets\"}, \"SysengUC13Workflow::LocateEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"complete\", \"types\": [\"ScalarValues::Boolean\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC13Workflow__LocateEditTargets___4013_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}], \"finals\": [5, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Workflow::LocateEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedEvidence\"}, {\"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedIntent\"}], \"writes\": [{\"local\": true, \"name\": \"intent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::intent\"}, {\"local\": true, \"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::repositoryEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC13Resolution::ResolveEditTargets\"], \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"gaps\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"prepareReply\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"route\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnIncomplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC13Workflow::LocateEditTargets\"}, \"SysengUC14Examination::ExamineSources\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC14Examination__ExamineSources___407_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}], \"finals\": [3, 5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Examination::ExamineSources\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"admission\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Examination::ExamineSources::evidence\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examineScopedSources\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue\"}}]}}, {\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue\"}}]}}], \"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"reportBlocked\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC14Examination::ExamineSources\"}, \"SysengUC14Validation::ValidateSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Validation::ValidateSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkSubmittedContents\", \"scope\": \"SysengUC14Validation::ValidateSubmission::checkSubmittedContents\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\", \"value\": {\"id\": \"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"allChecksSucceeded\", \"symbol\": \"SysengUC14Validation::Submission::allChecksSucceeded\"}, {\"name\": \"blocker\", \"symbol\": \"SysengUC14Validation::Submission::blocker\"}, {\"name\": \"contents\", \"symbol\": \"SysengUC14Validation::Submission::contents\"}, {\"name\": \"findings\", \"symbol\": \"SysengUC14Validation::Submission::findings\"}, {\"name\": \"submission\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::submission\"}, {\"name\": \"violationEstablished\", \"symbol\": \"SysengUC14Validation::Submission::violationEstablished\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"returnValidationToAgent\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Validation::ValidateSubmission\"}, \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"position\", \"types\": [\"ScalarValues::Integer\"], \"unit\": \"1\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard\"}, \"source\": 7, \"target\": 8}, {\"else\": true, \"source\": 7, \"target\": 9}, {\"source\": 8, \"target\": 10}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard\"}, \"source\": 11, \"target\": 12}, {\"else\": true, \"source\": 11, \"target\": 5}, {\"source\": 12, \"target\": 13}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard\"}, \"source\": 14, \"target\": 15}, {\"else\": true, \"source\": 14, \"target\": 5}, {\"source\": 15, \"target\": 10}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"requestScopedEvidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::requestScopedEvidence\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"examination\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examination\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine::request\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examine\", \"performs\": [\"SysengUC14Examination::ExamineSources\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"evidenceRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"askEngineerForInformation\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnEvidenceToAgent\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}, {\"name\": \"gaps\"}]}, \"id\": 7, \"kind\": \"decision\", \"name\": \"drafting\"}, {\"footprint\": {\"control\": [10]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"draftWithExplicitGaps\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftWithExplicitGaps\"}, {\"footprint\": {\"control\": [10]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"draftSupportedModel\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftSupportedModel\"}, {\"footprint\": {\"control\": [10]}, \"id\": 10, \"kind\": \"merge\", \"name\": \"draftReady\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 11, \"kind\": \"decision\", \"name\": \"submissionAvailable\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"submission\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft::submission\"}]}, \"id\": 12, \"kind\": \"action usage\", \"name\": \"submitExactDraft\", \"performs\": [\"SysengUC14Validation::ValidateSubmission\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"presentations\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}, {\"name\": \"reply\"}, {\"name\": \"submitExactDraft\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}], \"writes\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"presentDraftEvidenceGapsAndStatus\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"review\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"position\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue\"}}], \"footprint\": {\"control\": [10], \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}], \"writes\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reviseFromCorrections\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"in\", \"name\": \"submissions\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"presentations\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01DraftEffectInterface::UC01DraftWriteDisposition\", \"SysengUC01DraftValidationInterface::UC01DraftRegistrationDisposition\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01EarlySimulationInterface::EarlySimulationLaunchLane\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01GovernedDraftOrderObservations::UC01DraftWriteObservation\", \"SysengUC01NativeEarlySimulationAnalysis::EarlySimulationMechanism\", \"SysengUC01NativeEarlySimulationAnalysis::MechanismAssessment\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioRetirementCause\", \"SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC05SourceEvidenceInterface::GoModuleStatus\", \"SysengUC05SourceEvidenceInterface::SourceExpressionForm\", \"SysengUC08NativeExecutionInterface::NativeScenarioFrameKind\", \"SysengUC08NativeExecutionInterface::NativeScenarioObservationKind\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\": {\"attributes\": [{\"name\": \"repository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"name\": \"change\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"name\": \"retained\", \"optional\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::change\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::repository\"}], \"writes\": [{\"local\": true, \"name\": \"submittedChange\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedChange\"}, {\"local\": true, \"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedRepository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retained\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"report\"}, {\"name\": \"run\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}], \"writes\": [{\"name\": \"retained\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::retained\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"assessing\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::completeReported\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"partialReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partialReported\"}]}, \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::ModellingInvocation\"]}, {\"name\": \"result\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::CompletedRun\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC14Lifecycle::ModellingInvocation\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::block\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard\"}, \"name\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 3, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::returnEvidence\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard\"}, \"name\": \"returnEvidence\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 4, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::deliver\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard\"}, \"name\": \"deliver\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 5, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"ready\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::ready\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submissions\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::currentRequest\"}, {\"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::examination\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::examination\"}, {\"local\": true, \"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::submissions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"result\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"clarification\"}, {\"name\": \"evidence\"}, {\"name\": \"presentations\"}, {\"name\": \"run\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}], \"writes\": [{\"name\": \"result\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::result\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"captureOutputs\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}, \"own\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}], \"name\": \"execute\", \"nodes\": [\"run\", \"captureOutputs\"], \"owner\": 2, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"running\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::blocked\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"evidenceReturned\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::evidenceReturned\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"reviewDelivered\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::reviewDelivered\"}]}, \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\": {\"attributes\": [{\"name\": \"intent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Lifecycle::EditTargetReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::exact\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard\"}, \"name\": \"exact\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::partial\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evidence\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::intent\"}], \"writes\": [{\"local\": true, \"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedEvidence\"}, {\"local\": true, \"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedIntent\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC13Workflow::LocateEditTargets\"], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"complete\"}, {\"name\": \"gaps\"}, {\"name\": \"run\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::completeReply\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"incompleteReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::incompleteReply\"}]}, \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"acceptedSubmission\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Lifecycle::InvestigationSubmission\"]}, {\"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}, {\"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"acceptedSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"submission\", \"signalType\": \"SysengUC06Lifecycle::InvestigationSubmission\"}}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarify\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard\"}, \"name\": \"clarify\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::deliverContext\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard\"}, \"name\": \"deliverContext\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"acceptedSubmission\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::acceptedSubmission\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::request\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::features\"}, {\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC06Workflow::InvestigateFeatureWorkflow\"], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"context\"}, {\"name\": \"run\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarification\"}, {\"name\": \"context\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"investigating\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"clarificationReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarificationReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"contextReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::contextReturned\"}]}, \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"name\": \"submittedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Reply::SelectionReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedPaths\"}, {\"name\": \"submittedState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedState\"}], \"writes\": [{\"local\": true, \"name\": \"changedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::changedPaths\"}, {\"local\": true, \"name\": \"repositoryState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::repositoryState\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"establishedEmptyRuns\"}, {\"name\": \"establishedEmptyUpdates\"}, {\"name\": \"run\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"runEvidenceGaps\"}, {\"name\": \"runsIncomplete\"}, {\"name\": \"testsToRun\"}, {\"name\": \"testsToUpdate\"}, {\"name\": \"unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\"}, {\"name\": \"updatesIncomplete\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"returnedComplete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedComplete\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"returnedPartial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedPartial\"}]}, \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedSelection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"submittedEndpoints\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"name\": \"submittedCandidates\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answer\", \"guard\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard\"}, \"name\": \"answer\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"source\": 1, \"target\": 2}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedCandidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedCandidates\"}, {\"name\": \"submittedEndpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedEndpoints\"}, {\"name\": \"submittedSelection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedSelection\"}], \"writes\": [{\"local\": true, \"name\": \"candidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::candidates\"}, {\"local\": true, \"name\": \"endpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::endpoints\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runTrace\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"runTrace\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"runTrace\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"answered\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answered\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01EarlySimulationInterface::EarlySimulationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC01EarlySimulationInterface::RequestEarlySimulation\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC05VerificationExecution::ExpectedReply\": [\"SysengUC05VerificationEvidence::ExpectedSourceGenerationResult\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC1101(t *testing.T) {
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
		{"repositoryA", "Stage9UC11Fixtures__repositoryA_pvalue", "{\"captureComplete\": true, \"observedPathGaps\": [], \"observedReply\": {\"$record\": true}, \"observedRunIds\": [\"both\", \"run\"], \"observedUpdateIds\": [\"both\", \"update\"], \"verdict\": \"pass\"}", "null"}, {"repositoryB", "Stage9UC11Fixtures__repositoryB_pvalue", "{\"captureComplete\": true, \"observedPathGaps\": [\"other:path unresolved\"], \"observedReply\": {\"$record\": true}, \"observedRunIds\": [\"new\"], \"observedUpdateIds\": [], \"verdict\": \"pass\"}", "null"}, {"pathSubset", "Stage9UC11Fixtures__pathSubset_pvalue", "{\"captureComplete\": true, \"observedPathGaps\": [], \"observedReply\": {\"$record\": true}, \"observedRunIds\": [], \"observedUpdateIds\": [\"both\"], \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC11VerificationExecutionCases::CheckChangedFileTestSelections", slots, providers)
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
