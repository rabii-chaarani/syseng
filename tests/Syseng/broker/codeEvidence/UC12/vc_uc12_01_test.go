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
	"Stage9UC12Fixtures__addedDependency_pvalue":                                                                     modelExpr0,
	"Stage9UC12Fixtures__alternativeWitness_pvalue":                                                                  modelExpr41,
	"Stage9UC12Fixtures__clarifiedChange_pvalue":                                                                     modelExpr102,
	"Stage9UC12Fixtures__completedChange_pvalue":                                                                     modelExpr131,
	"Stage9UC12Fixtures__emptyChange_pvalue":                                                                         modelExpr174,
	"Stage9UC12Fixtures__mixedEvidence_pvalue":                                                                       modelExpr198,
	"Stage9UC12Fixtures__remainingRepository_pvalue":                                                                 modelExpr247,
	"Stage9UC12Fixtures__removedEndpoint_pvalue":                                                                     modelExpr276,
	"Stage9UC12Fixtures__removedRoute_pvalue":                                                                        modelExpr310,
	"Stage9UC12Fixtures__replacedRoute_pvalue":                                                                       modelExpr339,
	"Stage9UC12Fixtures__unresolvedChange_pvalue":                                                                    modelExpr376,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                           modelExpr400,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                           modelExpr402,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                           modelExpr406,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                           modelExpr409,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                          modelExpr417,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                          modelExpr421,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                            modelExpr429,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                           modelExpr431,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                           modelExpr464,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                            modelExpr468,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                    modelExpr485,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                             modelExpr567,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                              modelExpr569,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                            modelExpr571,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                           modelExpr573,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                     modelExpr576,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                       modelExpr578,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                             modelExpr579,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                        modelExpr580,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                     modelExpr581,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                     modelExpr583,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                             modelExpr585,
	"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue":                                                  modelExpr587,
	"SysengUC06Context__BuildContext__reply___400_pvalue":                                                            modelExpr601,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard":                                          modelExpr612,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard":                                   modelExpr617,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue":                             modelExpr622,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue": modelExpr623,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue": modelExpr625,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue":     modelExpr627,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue":      modelExpr629,
	"SysengUC06Selection__ResolveFeature___4017_pguard":                                                              modelExpr631,
	"SysengUC06Selection__ResolveFeature___4018_pguard":                                                              modelExpr633,
	"SysengUC06Selection__ResolveFeature___409_pguard":                                                               modelExpr637,
	"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue":                                              modelExpr639,
	"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue":                                                modelExpr640,
	"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue":                                              modelExpr641,
	"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue":                                             modelExpr642,
	"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue":                                                modelExpr649,
	"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard":                                                   modelExpr652,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue":                                modelExpr655,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue":                                modelExpr657,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue":                                       modelExpr659,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue":                                      modelExpr660,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue":                               modelExpr662,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue":                                     modelExpr664,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard":                                                    modelExpr666,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr668,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue":          modelExpr670,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue":           modelExpr671,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue":           modelExpr672,
	"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard":                                                     modelExpr673,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue":                                 modelExpr675,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue":                                        modelExpr677,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue":                                           modelExpr715,
	"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard":                                                       modelExpr724,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue":                                            modelExpr728,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue":                                            modelExpr731,
	"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue":                                               modelExpr732,
	"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue":                                  modelExpr734,
	"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue":                                      modelExpr736,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard":                                                  modelExpr743,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":             modelExpr753,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue":             modelExpr772,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue":          modelExpr773,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard":                                                   modelExpr774,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue":                                              modelExpr782,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue":                                              modelExpr819,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue":                                              modelExpr825,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue":                                           modelExpr839,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue":                                           modelExpr842,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue":                                           modelExpr848,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue":                                            modelExpr862,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue":                                            modelExpr875,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue":                                        modelExpr915,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue":                                        modelExpr920,
	"SysengUC12Assessment__AssessDependencies___4013_pguard":                                                         modelExpr925,
	"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue":                                          modelExpr930,
	"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue":                                           modelExpr936,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue":                                       modelExpr942,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue":                                       modelExpr1006,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue":                                       modelExpr1012,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue":              modelExpr1025,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue":           modelExpr1027,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue":       modelExpr1028,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard":                                                  modelExpr1029,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard":                                                   modelExpr1035,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue":                                  modelExpr1040,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue":                                  modelExpr1045,
	"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue":                                 modelExpr1066,
	"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue":                                          modelExpr1073,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                       modelExpr1081,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                       modelExpr1084,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                       modelExpr1087,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                       modelExpr1090,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                       modelExpr1094,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue":                                       modelExpr1106,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue":                                       modelExpr1118,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue":                                       modelExpr1121,
	"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue":                            modelExpr1122,
	"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue":                        modelExpr1124,
	"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                              modelExpr1126,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue":                                      modelExpr1194,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue":                                        modelExpr1196,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue":                           modelExpr1198,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue":                                         modelExpr1200,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue":                                     modelExpr1202,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue":                                 modelExpr1203,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue":                modelExpr1204,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue":           modelExpr1211,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue":             modelExpr1212,
	"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard":                                                        modelExpr1213,
	"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard":                                                      modelExpr1217,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue":                                        modelExpr1221,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue":                                        modelExpr1248,
	"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue":                                              modelExpr1262,
	"SysengUC13Workflow__LocateEditTargets___4013_pguard":                                                            modelExpr1270,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue":                                               modelExpr1272,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue":                                               modelExpr1274,
	"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue":                                                  modelExpr1276,
	"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue":                                      modelExpr1277,
	"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue":                                             modelExpr1278,
	"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue":                                           modelExpr1279,
	"SysengUC14Examination__ExamineSources___407_pguard":                                                             modelExpr1280,
	"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue":                                       modelExpr1285,
	"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue":                                  modelExpr1286,
	"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition":                                          modelExpr1287,
	"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue":                                  modelExpr1290,
	"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition":                                          modelExpr1293,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0":                               modelExpr1296,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard":                                                     modelExpr1299,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0":                             modelExpr1302,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard":                                                   modelExpr1305,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue":                                      modelExpr1312,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0":                      modelExpr1313,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard":                                            modelExpr1316,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue":              modelExpr1323,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue":                  modelExpr1330,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue":                  modelExpr1332,
	"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue":                                 modelExpr1334,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard":                                                modelExpr1357,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard":                                                modelExpr1360,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard":                                                modelExpr1363,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard":                                                modelExpr1367,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue":                      modelExpr1371,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue":                                     modelExpr1373,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue":                                             modelExpr1374,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue":              modelExpr1375,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue":                          modelExpr1379,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue":                          modelExpr1381,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue":                         modelExpr1384,
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr3, modelExpr4, modelExpr5, modelExpr6)
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr8}, {Name: "origin", Expr: modelExpr9}, {Name: "affected", Expr: modelExpr10}}, []modelvalue.Binding{})
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr2}, {Name: "relations", Expr: modelExpr7}}, []modelvalue.Binding{})
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr16}, {Name: "origin", Expr: modelExpr17}, {Name: "affected", Expr: modelExpr18}}, []modelvalue.Binding{})
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr12}, {Name: "evidencedElements", Expr: modelExpr13}, {Name: "superseded", Expr: modelExpr14}, {Name: "relations", Expr: modelExpr15}}, []modelvalue.Binding{})
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr24, modelExpr25)
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr27, modelExpr28, modelExpr29, modelExpr30, modelExpr31, modelExpr32, modelExpr33)
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr35, modelExpr36, modelExpr37, modelExpr38, modelExpr39)
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr20}, {Name: "targetsMissing", Expr: modelExpr21}, {Name: "relationsMissing", Expr: modelExpr22}, {Name: "effects", Expr: modelExpr23}, {Name: "witnessNodes", Expr: modelExpr26}, {Name: "witnessRelations", Expr: modelExpr34}, {Name: "partial", Expr: modelExpr40}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr1}, {Name: "submittedChange", Expr: modelExpr11}, {Name: "expected", Expr: modelExpr19}}, []modelvalue.Binding{})
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr44, modelExpr45, modelExpr46, modelExpr47)
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr50}, {Name: "origin", Expr: modelExpr51}, {Name: "affected", Expr: modelExpr52}}, []modelvalue.Binding{})
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ac", nil
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr54}, {Name: "origin", Expr: modelExpr55}, {Name: "affected", Expr: modelExpr56}}, []modelvalue.Binding{})
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BD-unresolved", nil
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr58}, {Name: "origin", Expr: modelExpr59}, {Name: "affected", Expr: modelExpr60}}, []modelvalue.Binding{})
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "cd", nil
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "D", nil
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr62}, {Name: "origin", Expr: modelExpr63}, {Name: "affected", Expr: modelExpr64}}, []modelvalue.Binding{})
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "da", nil
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "D", nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr66}, {Name: "origin", Expr: modelExpr67}, {Name: "affected", Expr: modelExpr68}}, []modelvalue.Binding{})
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr49, modelExpr53, modelExpr57, modelExpr61, modelExpr65)
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr43}, {Name: "relations", Expr: modelExpr48}}, []modelvalue.Binding{})
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr70}, {Name: "evidencedElements", Expr: modelExpr71}, {Name: "superseded", Expr: modelExpr72}, {Name: "relations", Expr: modelExpr73}}, []modelvalue.Binding{})
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "BD-unresolved", nil
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr80(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr81(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "D", nil
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr79, modelExpr80, modelExpr81)
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:D", nil
}

func modelExpr90(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr91(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr92(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "D", nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr83, modelExpr84, modelExpr85, modelExpr86, modelExpr87, modelExpr88, modelExpr89, modelExpr90, modelExpr91, modelExpr92)
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ac", nil
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:D", nil
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ac", nil
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "cd", nil
}

func modelExpr93(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr94, modelExpr95, modelExpr96, modelExpr97, modelExpr98, modelExpr99, modelExpr100)
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr75}, {Name: "targetsMissing", Expr: modelExpr76}, {Name: "relationsMissing", Expr: modelExpr77}, {Name: "effects", Expr: modelExpr78}, {Name: "witnessNodes", Expr: modelExpr82}, {Name: "witnessRelations", Expr: modelExpr93}, {Name: "partial", Expr: modelExpr101}}, []modelvalue.Binding{})
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr42}, {Name: "submittedChange", Expr: modelExpr69}, {Name: "expected", Expr: modelExpr74}}, []modelvalue.Binding{})
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr105, modelExpr106, modelExpr107, modelExpr108)
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "xb", nil
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr110}, {Name: "origin", Expr: modelExpr111}, {Name: "affected", Expr: modelExpr112}}, []modelvalue.Binding{})
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr104}, {Name: "relations", Expr: modelExpr109}}, []modelvalue.Binding{})
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr114}, {Name: "evidencedElements", Expr: modelExpr115}, {Name: "superseded", Expr: modelExpr116}, {Name: "relations", Expr: modelExpr117}}, []modelvalue.Binding{})
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr124, modelExpr125, modelExpr126)
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "xb", nil
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr128, modelExpr129)
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr119}, {Name: "targetsMissing", Expr: modelExpr120}, {Name: "relationsMissing", Expr: modelExpr121}, {Name: "effects", Expr: modelExpr122}, {Name: "witnessNodes", Expr: modelExpr123}, {Name: "witnessRelations", Expr: modelExpr127}, {Name: "partial", Expr: modelExpr130}}, []modelvalue.Binding{})
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr103}, {Name: "submittedChange", Expr: modelExpr113}, {Name: "expected", Expr: modelExpr118}}, []modelvalue.Binding{})
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr134, modelExpr135, modelExpr136, modelExpr137)
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr140}, {Name: "origin", Expr: modelExpr141}, {Name: "affected", Expr: modelExpr142}}, []modelvalue.Binding{})
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr144}, {Name: "origin", Expr: modelExpr145}, {Name: "affected", Expr: modelExpr146}}, []modelvalue.Binding{})
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr139, modelExpr143)
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr133}, {Name: "relations", Expr: modelExpr138}}, []modelvalue.Binding{})
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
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

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr148}, {Name: "evidencedElements", Expr: modelExpr149}, {Name: "superseded", Expr: modelExpr150}, {Name: "relations", Expr: modelExpr151}}, []modelvalue.Binding{})
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr157, modelExpr158)
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr160, modelExpr161, modelExpr162, modelExpr163, modelExpr164, modelExpr165, modelExpr166)
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr168, modelExpr169, modelExpr170, modelExpr171, modelExpr172)
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr153}, {Name: "targetsMissing", Expr: modelExpr154}, {Name: "relationsMissing", Expr: modelExpr155}, {Name: "effects", Expr: modelExpr156}, {Name: "witnessNodes", Expr: modelExpr159}, {Name: "witnessRelations", Expr: modelExpr167}, {Name: "partial", Expr: modelExpr173}}, []modelvalue.Binding{})
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr132}, {Name: "submittedChange", Expr: modelExpr147}, {Name: "expected", Expr: modelExpr152}}, []modelvalue.Binding{})
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr177, modelExpr178, modelExpr179, modelExpr180)
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr182}, {Name: "origin", Expr: modelExpr183}, {Name: "affected", Expr: modelExpr184}}, []modelvalue.Binding{})
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr176}, {Name: "relations", Expr: modelExpr181}}, []modelvalue.Binding{})
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr186}, {Name: "evidencedElements", Expr: modelExpr187}, {Name: "superseded", Expr: modelExpr188}, {Name: "relations", Expr: modelExpr189}}, []modelvalue.Binding{})
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr191}, {Name: "targetsMissing", Expr: modelExpr192}, {Name: "relationsMissing", Expr: modelExpr193}, {Name: "effects", Expr: modelExpr194}, {Name: "witnessNodes", Expr: modelExpr195}, {Name: "witnessRelations", Expr: modelExpr196}, {Name: "partial", Expr: modelExpr197}}, []modelvalue.Binding{})
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr175}, {Name: "submittedChange", Expr: modelExpr185}, {Name: "expected", Expr: modelExpr190}}, []modelvalue.Binding{})
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr201, modelExpr202, modelExpr203, modelExpr204)
}

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr207}, {Name: "origin", Expr: modelExpr208}, {Name: "affected", Expr: modelExpr209}}, []modelvalue.Binding{})
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr211}, {Name: "origin", Expr: modelExpr212}, {Name: "affected", Expr: modelExpr213}}, []modelvalue.Binding{})
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "gap", nil
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr215}, {Name: "origin", Expr: modelExpr216}, {Name: "affected", Expr: modelExpr217}}, []modelvalue.Binding{})
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr206, modelExpr210, modelExpr214)
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr200}, {Name: "relations", Expr: modelExpr205}}, []modelvalue.Binding{})
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr220, modelExpr221)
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

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr219}, {Name: "evidencedElements", Expr: modelExpr222}, {Name: "superseded", Expr: modelExpr223}, {Name: "relations", Expr: modelExpr224}}, []modelvalue.Binding{})
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "gap", nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr230, modelExpr231)
}

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr233, modelExpr234, modelExpr235, modelExpr236, modelExpr237, modelExpr238, modelExpr239)
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr241, modelExpr242, modelExpr243, modelExpr244, modelExpr245)
}

func modelExpr246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr226}, {Name: "targetsMissing", Expr: modelExpr227}, {Name: "relationsMissing", Expr: modelExpr228}, {Name: "effects", Expr: modelExpr229}, {Name: "witnessNodes", Expr: modelExpr232}, {Name: "witnessRelations", Expr: modelExpr240}, {Name: "partial", Expr: modelExpr246}}, []modelvalue.Binding{})
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr199}, {Name: "submittedChange", Expr: modelExpr218}, {Name: "expected", Expr: modelExpr225}}, []modelvalue.Binding{})
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr250, modelExpr251, modelExpr252, modelExpr253)
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr249}, {Name: "relations", Expr: modelExpr254}}, []modelvalue.Binding{})
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr260}, {Name: "origin", Expr: modelExpr261}, {Name: "affected", Expr: modelExpr262}}, []modelvalue.Binding{})
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr256}, {Name: "evidencedElements", Expr: modelExpr257}, {Name: "superseded", Expr: modelExpr258}, {Name: "relations", Expr: modelExpr259}}, []modelvalue.Binding{})
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr269, modelExpr270, modelExpr271)
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:B", nil
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr273, modelExpr274)
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr264}, {Name: "targetsMissing", Expr: modelExpr265}, {Name: "relationsMissing", Expr: modelExpr266}, {Name: "effects", Expr: modelExpr267}, {Name: "witnessNodes", Expr: modelExpr268}, {Name: "witnessRelations", Expr: modelExpr272}, {Name: "partial", Expr: modelExpr275}}, []modelvalue.Binding{})
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr248}, {Name: "submittedChange", Expr: modelExpr255}, {Name: "expected", Expr: modelExpr263}}, []modelvalue.Binding{})
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr279, modelExpr280, modelExpr281, modelExpr282)
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr285}, {Name: "origin", Expr: modelExpr286}, {Name: "affected", Expr: modelExpr287}}, []modelvalue.Binding{})
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr289}, {Name: "origin", Expr: modelExpr290}, {Name: "affected", Expr: modelExpr291}}, []modelvalue.Binding{})
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr284, modelExpr288)
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr278}, {Name: "relations", Expr: modelExpr283}}, []modelvalue.Binding{})
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr293}, {Name: "evidencedElements", Expr: modelExpr294}, {Name: "superseded", Expr: modelExpr295}, {Name: "relations", Expr: modelExpr296}}, []modelvalue.Binding{})
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr303, modelExpr304, modelExpr305)
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr307, modelExpr308)
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr298}, {Name: "targetsMissing", Expr: modelExpr299}, {Name: "relationsMissing", Expr: modelExpr300}, {Name: "effects", Expr: modelExpr301}, {Name: "witnessNodes", Expr: modelExpr302}, {Name: "witnessRelations", Expr: modelExpr306}, {Name: "partial", Expr: modelExpr309}}, []modelvalue.Binding{})
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr277}, {Name: "submittedChange", Expr: modelExpr292}, {Name: "expected", Expr: modelExpr297}}, []modelvalue.Binding{})
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr313, modelExpr314, modelExpr315, modelExpr316)
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr319}, {Name: "origin", Expr: modelExpr320}, {Name: "affected", Expr: modelExpr321}}, []modelvalue.Binding{})
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr323}, {Name: "origin", Expr: modelExpr324}, {Name: "affected", Expr: modelExpr325}}, []modelvalue.Binding{})
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr318, modelExpr322)
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr312}, {Name: "relations", Expr: modelExpr317}}, []modelvalue.Binding{})
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr327}, {Name: "evidencedElements", Expr: modelExpr328}, {Name: "superseded", Expr: modelExpr329}, {Name: "relations", Expr: modelExpr330}}, []modelvalue.Binding{})
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr332}, {Name: "targetsMissing", Expr: modelExpr333}, {Name: "relationsMissing", Expr: modelExpr334}, {Name: "effects", Expr: modelExpr335}, {Name: "witnessNodes", Expr: modelExpr336}, {Name: "witnessRelations", Expr: modelExpr337}, {Name: "partial", Expr: modelExpr338}}, []modelvalue.Binding{})
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr311}, {Name: "submittedChange", Expr: modelExpr326}, {Name: "expected", Expr: modelExpr331}}, []modelvalue.Binding{})
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr342, modelExpr343, modelExpr344, modelExpr345)
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr348}, {Name: "origin", Expr: modelExpr349}, {Name: "affected", Expr: modelExpr350}}, []modelvalue.Binding{})
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "bc", nil
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr352}, {Name: "origin", Expr: modelExpr353}, {Name: "affected", Expr: modelExpr354}}, []modelvalue.Binding{})
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr347, modelExpr351)
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr341}, {Name: "relations", Expr: modelExpr346}}, []modelvalue.Binding{})
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr360}, {Name: "origin", Expr: modelExpr361}, {Name: "affected", Expr: modelExpr362}}, []modelvalue.Binding{})
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr356}, {Name: "evidencedElements", Expr: modelExpr357}, {Name: "superseded", Expr: modelExpr358}, {Name: "relations", Expr: modelExpr359}}, []modelvalue.Binding{})
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr369, modelExpr370, modelExpr371)
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:C", nil
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr373, modelExpr374)
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr364}, {Name: "targetsMissing", Expr: modelExpr365}, {Name: "relationsMissing", Expr: modelExpr366}, {Name: "effects", Expr: modelExpr367}, {Name: "witnessNodes", Expr: modelExpr368}, {Name: "witnessRelations", Expr: modelExpr372}, {Name: "partial", Expr: modelExpr375}}, []modelvalue.Binding{})
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr340}, {Name: "submittedChange", Expr: modelExpr355}, {Name: "expected", Expr: modelExpr363}}, []modelvalue.Binding{})
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "C", nil
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr379, modelExpr380, modelExpr381, modelExpr382)
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ab", nil
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "A", nil
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "B", nil
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactRelation", []modelvalue.Binding{{Name: "identity", Expr: modelExpr384}, {Name: "origin", Expr: modelExpr385}, {Name: "affected", Expr: modelExpr386}}, []modelvalue.Binding{})
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::RepositoryEvidence", []modelvalue.Binding{{Name: "elements", Expr: modelExpr378}, {Name: "relations", Expr: modelExpr383}}, []modelvalue.Binding{})
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::SubmittedChange", []modelvalue.Binding{{Name: "targets", Expr: modelExpr388}, {Name: "evidencedElements", Expr: modelExpr389}, {Name: "superseded", Expr: modelExpr390}, {Name: "relations", Expr: modelExpr391}}, []modelvalue.Binding{})
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "X", nil
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::ExpectedReply", []modelvalue.Binding{{Name: "directKeys", Expr: modelExpr393}, {Name: "targetsMissing", Expr: modelExpr394}, {Name: "relationsMissing", Expr: modelExpr395}, {Name: "effects", Expr: modelExpr396}, {Name: "witnessNodes", Expr: modelExpr397}, {Name: "witnessRelations", Expr: modelExpr398}, {Name: "partial", Expr: modelExpr399}}, []modelvalue.Binding{})
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12VerificationExecution::VerificationExample", []modelvalue.Binding{{Name: "submittedRepository", Expr: modelExpr377}, {Name: "submittedChange", Expr: modelExpr387}, {Name: "expected", Expr: modelExpr392}}, []modelvalue.Binding{})
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr401)
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr404)
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr403, modelExpr405)
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr407, modelExpr408)
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr412)
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr411, modelExpr413, modelExpr414)
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr410}, {Name: "unresolvedSelection", Expr: modelExpr415}, {Name: "unresolvedCategories", Expr: modelExpr416}}, []modelvalue.Binding{})
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr418}, {Name: "unresolvedSelection", Expr: modelExpr419}, {Name: "unresolvedCategories", Expr: modelExpr420}}, []modelvalue.Binding{})
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr423)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr427)
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr426, modelExpr428)
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr425(scope)
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr422, modelExpr424)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr430)
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr436)
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr435)
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr434, modelExpr437, modelExpr438)
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr442)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr441)
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr440, modelExpr443, modelExpr444)
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr448)
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr447)
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr446, modelExpr449, modelExpr450)
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr454)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr453)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr452, modelExpr455, modelExpr456)
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr460)
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr459)
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr458, modelExpr461, modelExpr462)
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr433, modelExpr439, modelExpr445, modelExpr451, modelExpr457)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr432)
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr463}})
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr465}, {Name: "unresolvedSelection", Expr: modelExpr466}, {Name: "unresolvedCategories", Expr: modelExpr467}}, []modelvalue.Binding{})
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr472)
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr471)
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr475)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr474)
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr478)
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr477)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr481)
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr480)
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr484)
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr483)
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr469}, {Name: "folders", Expr: modelExpr470}, {Name: "modules", Expr: modelExpr473}, {Name: "internalParts", Expr: modelExpr476}, {Name: "interfaces", Expr: modelExpr479}, {Name: "dependencies", Expr: modelExpr482}}, []modelvalue.Binding{})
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
	return modelvalue.Project(scope, "failure", modelExpr491)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr490)
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr495)
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr494)
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr498)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr497)
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr493, modelExpr496, modelExpr499)
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr503)
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr502)
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr506)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr505)
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr501, modelExpr504, modelExpr507)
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
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr513)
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
	return modelvalue.Project(scope, "structure", modelExpr519)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr518)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr523)
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr522)
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr525)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr521, modelExpr524)
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr517, modelExpr520, modelExpr526)
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr530)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr529)
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr533)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr532)
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr528, modelExpr531, modelExpr534)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr538)
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr537)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr541)
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr540)
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr536, modelExpr539, modelExpr542)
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
	return modelvalue.Project(scope, "internalParts", modelExpr548)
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
	return modelvalue.Project(scope, "interfaces", modelExpr556)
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
	return modelvalue.Project(scope, "dependencies", modelExpr564)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr560, modelExpr563, modelExpr566)
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr486}, {Name: "hasFailure", Expr: modelExpr489}, {Name: "why", Expr: modelExpr492}, {Name: "selection", Expr: modelExpr500}, {Name: "categories", Expr: modelExpr508}, {Name: "correctUse", Expr: modelExpr516}, {Name: "folders", Expr: modelExpr527}, {Name: "modules", Expr: modelExpr535}, {Name: "internalParts", Expr: modelExpr543}, {Name: "interfaces", Expr: modelExpr551}, {Name: "dependencies", Expr: modelExpr559}}, []modelvalue.Binding{})
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr568)
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr570)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr572)
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr575)
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr574)
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr577)
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr582)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr584)
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr586)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr589)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "symptoms")
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observation", modelExpr595)
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr593, modelExpr594)
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr598)
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr600)
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr597, modelExpr599)
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr592, modelExpr596)
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr591(scope)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "relation", modelExpr588, modelExpr590)
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actions", modelExpr603)
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr605)
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr607)
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr609)
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "compareSymptoms")
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "supported", modelExpr611)
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC06Evidence::InvestigationContext", []modelvalue.Binding{{Name: "actions", Expr: modelExpr602}, {Name: "outcomes", Expr: modelExpr604}, {Name: "functions", Expr: modelExpr606}, {Name: "gaps", Expr: modelExpr608}, {Name: "comparisons", Expr: modelExpr610}}, []modelvalue.Binding{})
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr614)
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr616)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr613, modelExpr615)
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr619)
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr621)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr618, modelExpr620)
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr624)
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr626)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "features", modelExpr628)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr630)
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr632)
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr635)
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ">", modelExpr634, modelExpr636)
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr638)
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ambiguous selection", nil
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing selection", nil
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching feature", nil
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr647)
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr646, modelExpr648)
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr645(scope)
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr643, modelExpr644)
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr650, modelExpr651)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr654)
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr653)
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr656)
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "symptoms", modelExpr658)
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr661)
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr663)
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "collectContext")
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr665)
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr667)
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runTrace")
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr669)
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedCandidates")
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEndpoints")
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedSelection")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr674)
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr676}}, []modelvalue.Binding{})
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointKind", modelExpr681)
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr680, modelExpr682)
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr689)
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr692)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr694)
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr691, modelExpr693)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr688, modelExpr690)
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr687(scope)
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr685, modelExpr686)
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr697)
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr696(scope)
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr684, modelExpr695)
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr704)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr707)
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr709)
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr706, modelExpr708)
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr703, modelExpr705)
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr702(scope)
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr700, modelExpr701)
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr712)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr711(scope)
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr699, modelExpr710)
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr679, modelExpr683, modelExpr698)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr678)
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "endpoint", Expr: modelExpr713}, {Name: "candidates", Expr: modelExpr714}})
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr717)
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "knownOutside", modelExpr720)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr722)
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr719, modelExpr721, modelExpr723)
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "traceGapFor", Expr: modelExpr716}, {Name: "outsideScopeFor", Expr: modelExpr718}}, []modelvalue.Binding{})
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr726)
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr725, modelExpr727)
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr729, modelExpr730)
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr733)
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "clarificationFor", Expr: modelExpr735}}, []modelvalue.Binding{})
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoints")
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr741)
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr740, modelExpr742)
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr739(scope)
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "endpoint", modelExpr737, modelExpr738)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr746)
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr749)
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr748)
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr745, modelExpr747)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr752)
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr751)
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr744, modelExpr750)
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr755)
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr757)
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedPaths", modelExpr759)
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateEvidenceGaps", modelExpr761)
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidenceGaps", modelExpr763)
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyUpdates", modelExpr765)
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyRuns", modelExpr767)
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr769)
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr771)
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Reply::SelectionReply", []modelvalue.Binding{{Name: "testsToUpdate", Expr: modelExpr754}, {Name: "testsToRun", Expr: modelExpr756}, {Name: "unresolvedPaths", Expr: modelExpr758}, {Name: "updateEvidenceGaps", Expr: modelExpr760}, {Name: "runEvidenceGaps", Expr: modelExpr762}, {Name: "establishedEmptyUpdates", Expr: modelExpr764}, {Name: "establishedEmptyRuns", Expr: modelExpr766}, {Name: "updatesIncomplete", Expr: modelExpr768}, {Name: "runsIncomplete", Expr: modelExpr770}}, []modelvalue.Binding{})
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedPaths")
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedState")
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr776)
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr779)
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr781)
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr778, modelExpr780)
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr775, modelExpr777)
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr785)
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr789, modelExpr790)
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr788)
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr784, modelExpr786, modelExpr787)
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr793)
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr804)
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr803, modelExpr805)
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr802(scope)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr800, modelExpr801)
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "basis", modelExpr808)
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr807(scope)
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "link", modelExpr799, modelExpr806)
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::SelectedTest", []modelvalue.Binding{{Name: "testId", Expr: modelExpr797}, {Name: "bases", Expr: modelExpr798}}, []modelvalue.Binding{})
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr815)
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr814, modelExpr816)
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr813(scope)
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr811, modelExpr812)
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr810}})
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr796, modelExpr809)
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr792, modelExpr794, modelExpr795)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "key", Expr: modelExpr783}}, modelExpr791)
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr818)
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr817}})
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr824)
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr823)
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr822(scope)
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr820, modelExpr821)
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr832)
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr831)
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr835)
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr834)
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr830, modelExpr833)
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr829(scope)
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr827, modelExpr828)
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr838)
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr837(scope)
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr826, modelExpr836)
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr841)
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr840}})
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr847)
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr846)
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr845(scope)
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr843, modelExpr844)
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr855)
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr854)
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr858)
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr857)
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr853, modelExpr856)
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr852(scope)
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr850, modelExpr851)
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr861)
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr860(scope)
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr849, modelExpr859)
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr865)
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr864)
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "paths", modelExpr869)
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr874)
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr872, modelExpr873)
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr871(scope)
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr868, modelExpr870)
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr863, modelExpr866, modelExpr867)
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr885)
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr884, modelExpr886)
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr883(scope)
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "exists", "record", modelExpr881, modelExpr882)
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr880)
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr879(scope)
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr877, modelExpr878)
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "pathFailures", modelExpr891)
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr895)
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr894, modelExpr896)
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr893(scope)
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "gap", modelExpr890, modelExpr892)
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr902)
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr901)
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr904)
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr907)
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr910, modelExpr911)
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr909)
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path unresolved", nil
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr906, modelExpr908, modelExpr912)
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr900, modelExpr903, modelExpr905)
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr898}, {Name: "reason", Expr: modelExpr899}}, []modelvalue.Binding{})
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "failures", Expr: modelExpr889}}, modelExpr897)
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "evidence", Expr: modelExpr913}, {Name: "path", Expr: modelExpr914}})
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr888(scope)
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "path", modelExpr876, modelExpr887)
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr917)
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "updateEvidenceGaps")
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr919)
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr916, modelExpr918)
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr922)
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidenceGaps")
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr924)
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr921, modelExpr923)
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr927)
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr929)
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr926, modelExpr928)
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr931}, {Name: "downstream", Expr: modelExpr932}, {Name: "unresolvedTargets", Expr: modelExpr933}, {Name: "unresolvedRelations", Expr: modelExpr934}, {Name: "incomplete", Expr: modelExpr935}}, []modelvalue.Binding{})
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr937}, {Name: "downstream", Expr: modelExpr938}, {Name: "unresolvedTargets", Expr: modelExpr939}, {Name: "unresolvedRelations", Expr: modelExpr940}, {Name: "incomplete", Expr: modelExpr941}}, []modelvalue.Binding{})
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr944)
}

func modelExpr946(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr951(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr953(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr952(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr953)
}

func modelExpr950(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr951, modelExpr952)
}

func modelExpr956(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr955(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr956)
}

func modelExpr954(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr955)
}

func modelExpr949(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr950, modelExpr954)
}

func modelExpr959(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr961(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr960(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr961)
}

func modelExpr958(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr959, modelExpr960)
}

func modelExpr957(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr958)
}

func modelExpr948(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr949, modelExpr957)
}

func modelExpr947(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr948(scope)
}

func modelExpr945(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr946, modelExpr947)
}

func modelExpr964(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr963(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr964)
}

func modelExpr965(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr968(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr972(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr976(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr975(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr976)
}

func modelExpr978(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr977(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr978)
}

func modelExpr974(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr975, modelExpr977)
}

func modelExpr973(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr974(scope)
}

func modelExpr971(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr972, modelExpr973)
}

func modelExpr979(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr970(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr971, modelExpr979)
}

func modelExpr982(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr981(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr982)
}

func modelExpr985(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr984(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr985)
}

func modelExpr987(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr986(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr987)
}

func modelExpr983(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr984, modelExpr986)
}

func modelExpr990(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr989(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr990)
}

func modelExpr992(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr991(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr992)
}

func modelExpr988(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr989, modelExpr991)
}

func modelExpr980(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr981}, {Name: "nodes", Expr: modelExpr983}, {Name: "relationIds", Expr: modelExpr988}}, []modelvalue.Binding{})
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "parentPath", Expr: modelExpr970}}, modelExpr980)
}

func modelExpr993(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr995(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr996(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr994(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr995, modelExpr996)
}

func modelExpr969(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr993}, {Name: "edge", Expr: modelExpr994}})
}

func modelExpr967(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr968, modelExpr969)
}

func modelExpr997(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr966(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr967}, {Name: "relations", Expr: modelExpr997}})
}

func modelExpr962(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr963, modelExpr965, modelExpr966)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "keys", Expr: modelExpr943}, {Name: "eligible", Expr: modelExpr945}}, modelExpr962)
}

func modelExpr999(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1002(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1003(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1004(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1001(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1002}, {Name: "nodes", Expr: modelExpr1003}, {Name: "relationIds", Expr: modelExpr1004}}, []modelvalue.Binding{})
}

func modelExpr1000(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1001(scope)
}

func modelExpr998(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "key", modelExpr999, modelExpr1000)
}

func modelExpr1005(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr998}, {Name: "relations", Expr: modelExpr1005}})
}

func modelExpr1007(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1011(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1010(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1011)
}

func modelExpr1009(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1010)
}

func modelExpr1008(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1009(scope)
}

func modelExpr1006(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1007, modelExpr1008)
}

func modelExpr1014(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1019(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1018(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1019)
}

func modelExpr1021(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1020(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1021)
}

func modelExpr1017(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1018, modelExpr1020)
}

func modelExpr1024(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1023(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1024)
}

func modelExpr1022(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1023)
}

func modelExpr1016(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1017, modelExpr1022)
}

func modelExpr1015(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1016(scope)
}

func modelExpr1013(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1014, modelExpr1015)
}

func modelExpr1012(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1013)
}

func modelExpr1026(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1025(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1026)
}

func modelExpr1027(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1028(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1031(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1030(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1031)
}

func modelExpr1034(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1033(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1034)
}

func modelExpr1032(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1033)
}

func modelExpr1029(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1030, modelExpr1032)
}

func modelExpr1037(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1036(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1037)
}

func modelExpr1039(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1038(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1039)
}

func modelExpr1035(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1036, modelExpr1038)
}

func modelExpr1042(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1041(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "elements", modelExpr1042)
}

func modelExpr1044(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1043(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidencedElements", modelExpr1044)
}

func modelExpr1040(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1041, modelExpr1043)
}

func modelExpr1048(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1047(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1048)
}

func modelExpr1054(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1053(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "superseded", modelExpr1054)
}

func modelExpr1056(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1055(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1056)
}

func modelExpr1052(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1053, modelExpr1055)
}

func modelExpr1051(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1052)
}

func modelExpr1061(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1060(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1061)
}

func modelExpr1059(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1060)
}

func modelExpr1063(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1062(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1063)
}

func modelExpr1058(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1059, modelExpr1062)
}

func modelExpr1057(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1058)
}

func modelExpr1050(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1051, modelExpr1057)
}

func modelExpr1049(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1050(scope)
}

func modelExpr1046(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1047, modelExpr1049)
}

func modelExpr1065(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1064(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1065)
}

func modelExpr1045(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1046, modelExpr1064)
}

func modelExpr1068(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1067(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1068)
}

func modelExpr1071(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1072(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1070(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1071, modelExpr1072)
}

func modelExpr1069(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1070(scope)
}

func modelExpr1066(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1067, modelExpr1069)
}

func modelExpr1075(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1074(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1075)
}

func modelExpr1079(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1080(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1078(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1079, modelExpr1080)
}

func modelExpr1077(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1078)
}

func modelExpr1076(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1077(scope)
}

func modelExpr1073(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1074, modelExpr1076)
}

func modelExpr1083(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1082(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1083)
}

func modelExpr1081(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1082)
}

func modelExpr1086(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1085(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1086)
}

func modelExpr1084(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1085)
}

func modelExpr1089(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1088(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1089)
}

func modelExpr1087(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedRelations", modelExpr1088)
}

func modelExpr1093(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1092(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1093)
}

func modelExpr1091(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1092)
}

func modelExpr1090(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1091)
}

func modelExpr1097(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1096(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1097)
}

func modelExpr1095(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1096)
}

func modelExpr1101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:", nil
}

func modelExpr1103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1103)
}

func modelExpr1100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1101, modelExpr1102)
}

func modelExpr1105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr1105)
}

func modelExpr1099(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1100, modelExpr1104)
}

func modelExpr1098(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1099(scope)
}

func modelExpr1094(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr1095, modelExpr1098)
}

func modelExpr1109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1109)
}

func modelExpr1107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1108)
}

func modelExpr1113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:", nil
}

func modelExpr1115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1115)
}

func modelExpr1112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1113, modelExpr1114)
}

func modelExpr1117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1117)
}

func modelExpr1111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1112, modelExpr1116)
}

func modelExpr1110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1111(scope)
}

func modelExpr1106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr1107, modelExpr1110)
}

func modelExpr1120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1120)
}

func modelExpr1118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1119)
}

func modelExpr1121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedChange", modelExpr1123)
}

func modelExpr1125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedRepository", modelExpr1125)
}

func modelExpr1128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr1127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1128)
}

func modelExpr1129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr1141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1141)
}

func modelExpr1143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1143)
}

func modelExpr1139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1140, modelExpr1142)
}

func modelExpr1145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr1147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1148, modelExpr1149)
}

func modelExpr1146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1147(scope)
}

func modelExpr1144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr1145, modelExpr1146)
}

func modelExpr1138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1139, modelExpr1144)
}

func modelCalc6(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1138)
}

func modelExpr1150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "directKeys")
}

func modelExpr1153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1153)
}

func modelExpr1151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "directKeys", modelExpr1152)
}

func modelExpr1137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1150}, {Name: "expected", Expr: modelExpr1151}})
}

func modelExpr1155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetsMissing")
}

func modelExpr1158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1158)
}

func modelExpr1156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targetsMissing", modelExpr1157)
}

func modelExpr1154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1155}, {Name: "expected", Expr: modelExpr1156}})
}

func modelExpr1136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1137, modelExpr1154)
}

func modelExpr1160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relationsMissing")
}

func modelExpr1163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1163)
}

func modelExpr1161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationsMissing", modelExpr1162)
}

func modelExpr1159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1160}, {Name: "expected", Expr: modelExpr1161}})
}

func modelExpr1135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1136, modelExpr1159)
}

func modelExpr1167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1167)
}

func modelExpr1169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1169)
}

func modelExpr1171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1171, modelExpr1172)
}

func modelExpr1165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1166, modelExpr1168, modelExpr1170)
}

func modelCalc7(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1165)
}

func modelExpr1173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "effects")
}

func modelExpr1176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1176)
}

func modelExpr1174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effects", modelExpr1175)
}

func modelExpr1164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1173}, {Name: "expected", Expr: modelExpr1174}})
}

func modelExpr1134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1135, modelExpr1164)
}

func modelExpr1178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "witnessNodes")
}

func modelExpr1181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1181)
}

func modelExpr1179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "witnessNodes", modelExpr1180)
}

func modelExpr1177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1178}, {Name: "expected", Expr: modelExpr1179}})
}

func modelExpr1133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1134, modelExpr1177)
}

func modelExpr1183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "witnessRelations")
}

func modelExpr1186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1186)
}

func modelExpr1184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "witnessRelations", modelExpr1185)
}

func modelExpr1182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1183}, {Name: "expected", Expr: modelExpr1184}})
}

func modelExpr1132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1133, modelExpr1182)
}

func modelExpr1188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "partial")
}

func modelExpr1191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1191)
}

func modelExpr1189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partial", modelExpr1190)
}

func modelExpr1187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1188, modelExpr1189)
}

func modelExpr1131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1132, modelExpr1187)
}

func modelExpr1192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr1193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr1130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1131, modelExpr1192, modelExpr1193)
}

func modelExpr1126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1127, modelExpr1129, modelExpr1130)
}

func modelExpr1195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1195)
}

func modelExpr1197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "live", modelExpr1197)
}

func modelExpr1199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1199)
}

func modelExpr1201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr1200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1201)
}

func modelExpr1202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedChange")
}

func modelExpr1203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedRepository")
}

func modelExpr1206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1206)
}

func modelExpr1208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1208)
}

func modelExpr1210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1210)
}

func modelExpr1204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC13Lifecycle::EditTargetReply", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1205}, {Name: "targets", Expr: modelExpr1207}, {Name: "gaps", Expr: modelExpr1209}}, []modelvalue.Binding{})
}

func modelExpr1211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1215)
}

func modelExpr1216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1214, modelExpr1216)
}

func modelExpr1219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1219)
}

func modelExpr1220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1218, modelExpr1220)
}

func modelExpr1226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1226)
}

func modelExpr1224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1225)
}

func modelExpr1229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1229)
}

func modelExpr1227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1228)
}

func modelExpr1223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1224, modelExpr1227)
}

func modelExpr1230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "intended edit unspecified", nil
}

func modelExpr1231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1223, modelExpr1230, modelExpr1231)
}

func modelExpr1233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1233)
}

func modelExpr1236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1236)
}

func modelExpr1241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1245)
}

func modelExpr1246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "role")
}

func modelExpr1243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1244, modelExpr1246)
}

func modelExpr1242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1243(scope)
}

func modelExpr1240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1241, modelExpr1242)
}

func modelExpr1239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1240)
}

func modelExpr1247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr1239, modelExpr1247)
}

func modelExpr1237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1238(scope)
}

func modelExpr1234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "role", modelExpr1235, modelExpr1237)
}

func modelExpr1221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1222, modelExpr1232, modelExpr1234)
}

func modelExpr1249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "other")
}

func modelExpr1257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1258)
}

func modelExpr1260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1260)
}

func modelExpr1256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1257, modelExpr1259)
}

func modelExpr1255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1256(scope)
}

func modelExpr1253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "other", modelExpr1254, modelExpr1255)
}

func modelExpr1252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1253)
}

func modelExpr1261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1252, modelExpr1261)
}

func modelExpr1250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1251(scope)
}

func modelExpr1248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1249, modelExpr1250)
}

func modelExpr1263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryEvidence")
}

func modelExpr1267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1267)
}

func modelExpr1269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1269)
}

func modelExpr1265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1266, modelExpr1268)
}

func modelExpr1264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1265(scope)
}

func modelExpr1262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1263, modelExpr1264)
}

func modelExpr1271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1271)
}

func modelExpr1273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1273)
}

func modelExpr1275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1275)
}

func modelExpr1276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedIntent")
}

func modelExpr1277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEvidence")
}

func modelExpr1278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1282)
}

func modelExpr1284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1284)
}

func modelExpr1280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1281, modelExpr1283)
}

func modelExpr1285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Requested snapshot inaccessible. Supply access to the requested snapshot.", nil
}

func modelExpr1289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1289)
}

func modelExpr1287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1288)
}

func modelExpr1291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr1292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Ambiguous scope. Identify the intended code elements.", nil
}

func modelExpr1290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1291, modelExpr1292)
}

func modelExpr1295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1295)
}

func modelExpr1293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1294)
}

func modelExpr1298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1298)
}

func modelExpr1296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1297(scope)
}

func modelExpr1301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1301)
}

func modelExpr1299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1300)
}

func modelExpr1304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1304)
}

func modelExpr1302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1303(scope)
}

func modelExpr1308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1308)
}

func modelExpr1306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1307)
}

func modelExpr1311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1311)
}

func modelExpr1309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1310)
}

func modelExpr1305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1306, modelExpr1309)
}

func modelExpr1312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1315)
}

func modelExpr1313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1314(scope)
}

func modelExpr1319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1319)
}

func modelExpr1317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1318)
}

func modelExpr1322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1322)
}

func modelExpr1320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1321)
}

func modelExpr1316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1317, modelExpr1320)
}

func modelExpr1325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1325)
}

func modelExpr1327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1327)
}

func modelExpr1329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1329)
}

func modelExpr1323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Lifecycle::CompletedRun", []modelvalue.Binding{{Name: "evidence", Expr: modelExpr1324}, {Name: "clarification", Expr: modelExpr1326}, {Name: "presentations", Expr: modelExpr1328}}, []modelvalue.Binding{})
}

func modelExpr1331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "examination", modelExpr1331)
}

func modelExpr1333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submissions", modelExpr1333)
}

func modelExpr1336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr1336)
}

func modelExpr1339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1339)
}

func modelExpr1340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr1343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1343)
}

func modelExpr1344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr1345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "incomplete", nil
}

func modelExpr1341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1342, modelExpr1344, modelExpr1345)
}

func modelExpr1337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1338, modelExpr1340, modelExpr1341)
}

func modelExpr1347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "findings", modelExpr1347)
}

func modelExpr1351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1351)
}

func modelExpr1353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1353)
}

func modelExpr1349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1350, modelExpr1352)
}

func modelExpr1354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr1356)
}

func modelExpr1348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1349, modelExpr1354, modelExpr1355)
}

func modelExpr1334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Validation::ValidationReply", []modelvalue.Binding{{Name: "contents", Expr: modelExpr1335}, {Name: "status", Expr: modelExpr1337}, {Name: "findings", Expr: modelExpr1346}, {Name: "blocker", Expr: modelExpr1348}}, []modelvalue.Binding{})
}

func modelExpr1359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1359)
}

func modelExpr1357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1358)
}

func modelExpr1362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1362)
}

func modelExpr1360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1361)
}

func modelExpr1364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1366)
}

func modelExpr1363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<=", modelExpr1364, modelExpr1365)
}

func modelExpr1368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1370)
}

func modelExpr1367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<", modelExpr1368, modelExpr1369)
}

func modelExpr1372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1372)
}

func modelExpr1373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examination")
}

func modelExpr1374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "presentations")
}

func modelExpr1378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitExactDraft")
}

func modelExpr1377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1378)
}

func modelExpr1375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1376, modelExpr1377)
}

func modelExpr1380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1380)
}

func modelExpr1382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1382, modelExpr1383)
}

func modelExpr1385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1385, modelExpr1386)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC06Context::BuildContext\": {\"attributes\": [{\"name\": \"symptoms\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Context::BuildContext\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"types\": [\"SysengUC06Evidence::SymptomRelation\"]}], \"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"expected\"}, {\"name\": \"observation\"}, {\"name\": \"outcomes\"}, {\"name\": \"relation\"}, {\"name\": \"relations\"}, {\"name\": \"symptoms\", \"symbol\": \"SysengUC06Context::BuildContext::symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"compareSymptoms\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext::reply\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__reply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actions\"}, {\"name\": \"compareSymptoms\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"functions\"}, {\"name\": \"gaps\"}, {\"name\": \"outcomes\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Context::BuildContext::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC06Context::BuildContext::reply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"in\", \"name\": \"symptoms\", \"optional\": true, \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Context::BuildContext\"}, \"SysengUC06Selection::ResolveFeature\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___409_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4017_pguard\"}, \"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4018_pguard\"}, \"source\": 5, \"target\": 8}, {\"else\": true, \"source\": 5, \"target\": 10}, {\"source\": 6, \"target\": 7}, {\"source\": 8, \"target\": 9}, {\"source\": 10, \"target\": 11}], \"finals\": [3, 7, 9, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Selection::ResolveFeature\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"presence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Selection::ResolveFeature::features\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reportUnmatched\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"reportAmbiguous\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selected\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"selectFeature\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC06Selection::ResolveFeature\"}, \"SysengUC06Workflow::InvestigateFeatureWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"selection\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::features\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC06Selection::ResolveFeature\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolved\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::clarification\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnClarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue\"}}, {\"direction\": \"in\", \"name\": \"symptoms\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}, {\"name\": \"symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::evidence\"}, {\"local\": true, \"name\": \"symptoms\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::symptoms\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"collectContext\", \"performs\": [\"SysengUC06Context::BuildContext\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"collectContext\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"name\": \"context\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::context\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnContext\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\"}, \"SysengUC09ResolvedTrace::AssessResolvedTrace\": {\"attributes\": [{\"name\": \"established\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"established\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::evidence\"}], \"writes\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"qualifyLinks\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\"}, {\"footprint\": {\"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"linkResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"presentCounterparts\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"knownOutside\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportGap\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\"}, \"SysengUC09Workflow::TraceSelectionWorkflow\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\"}, {\"name\": \"endpoints\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::endpoints\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"requestClarification\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue\"}}, {\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::candidates\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}], \"writes\": [{\"local\": true, \"name\": \"endpoint\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::endpoint\"}, {\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::evidence\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC09ResolvedTrace::AssessResolvedTrace\"], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"present\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"endpoints\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"candidates\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\"}, \"SysengUC11Workflow::SelectTestsForChange\": {\"attributes\": [{\"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyUpdates\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyRuns\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"updatesIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"runsIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"resolved\", \"optional\": true, \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 4, \"target\": 5}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11Workflow::SelectTestsForChange\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"resolved\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedPaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"changedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::changedPaths\"}, {\"name\": \"path\"}, {\"name\": \"paths\"}, {\"name\": \"record\"}, {\"name\": \"repositoryState\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::repositoryState\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unavailableReason\"}], \"writes\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolvePaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToUpdate\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"updateEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"updateGaps\"}, {\"name\": \"updateLinks\"}, {\"name\": \"updateLinks\"}], \"writes\": [{\"name\": \"establishedEmptyUpdates\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyUpdates\"}, {\"name\": \"testsToUpdate\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToUpdate\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToRun\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"runGaps\"}, {\"name\": \"runLinks\"}, {\"name\": \"runLinks\"}], \"writes\": [{\"name\": \"establishedEmptyRuns\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyRuns\"}, {\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"testsToRun\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToRun\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"assessRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}], \"writes\": [{\"name\": \"runsIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runsIncomplete\"}, {\"name\": \"updatesIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updatesIncomplete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnSelections\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"testsToUpdate\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"testsToRun\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"unresolvedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ResolutionGap\"]}, {\"direction\": \"out\", \"name\": \"updateEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"runEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyUpdates\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyRuns\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC11Workflow::SelectTestsForChange\"}, \"SysengUC12Assessment::AssessDependencies\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"reached\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"downstream\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"unresolvedRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC12Assessment__AssessDependencies___4013_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Assessment::AssessDependencies\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reached\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"downstream\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedRelations\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"affected\"}, {\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"edge\"}, {\"name\": \"effect\"}, {\"name\": \"key\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::live\"}, {\"name\": \"origin\"}, {\"name\": \"p\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"relationIds\"}], \"writes\": [{\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"traceDependencies\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resultRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnPartial\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Assessment::AssessDependencies\"}, \"SysengUC12Resolution::ResolveImpactInputs\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"known\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Resolution::ResolveImpactInputs\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"known\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"live\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"edge\"}, {\"name\": \"elements\"}, {\"name\": \"evidencedElements\"}, {\"name\": \"identity\"}, {\"name\": \"relations\"}, {\"name\": \"relations\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::repository\"}, {\"name\": \"superseded\"}], \"writes\": [{\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::live\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"bindSubmittedEvidence\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"resolveChange\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"direct\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::direct\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"establishDirectEffects\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}], \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\"}, \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"directKeys\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targetsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"relationsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"effects\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessNodes\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessRelations\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"partial\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC12VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"directKeys\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"targetsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"relationsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"effects\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessNodes\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"partial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\"}, \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"directKeys\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targetsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"relationsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"effects\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessNodes\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessRelations\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"partial\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC12VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"directKeys\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"targetsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"relationsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"effects\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessNodes\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"partial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\"}, \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedChange\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedChange\"}, {\"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedRepository\"}], \"writes\": [{\"local\": true, \"name\": \"change\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::change\"}, {\"local\": true, \"name\": \"repository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::repository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC12Resolution::ResolveImpactInputs\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"direct\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue\"}}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue\"}}, {\"direction\": \"in\", \"name\": \"live\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\"}, {\"name\": \"live\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"name\": \"unresolvedTargets\"}], \"writes\": [{\"local\": true, \"name\": \"direct\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::direct\"}, {\"local\": true, \"name\": \"live\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::live\"}, {\"local\": true, \"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC12Assessment::AssessDependencies\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\", \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"name\": \"report\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"}, \"SysengUC13Resolution::ResolveEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"candidates\", \"optional\": true, \"types\": [\"SysengUC13Evidence::EditEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Resolution::ResolveEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"candidates\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::repositoryEvidence\"}, {\"name\": \"requiredRoles\"}], \"writes\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"matchRoles\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}, {\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"openQuestions\"}, {\"name\": \"other\"}, {\"name\": \"requiredRoles\"}, {\"name\": \"role\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUniqueness\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC13Resolution::ResolveEditTargets\"}, \"SysengUC13Workflow::LocateEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"complete\", \"types\": [\"ScalarValues::Boolean\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC13Workflow__LocateEditTargets___4013_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}], \"finals\": [5, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Workflow::LocateEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedEvidence\"}, {\"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedIntent\"}], \"writes\": [{\"local\": true, \"name\": \"intent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::intent\"}, {\"local\": true, \"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::repositoryEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC13Resolution::ResolveEditTargets\"], \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"gaps\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"prepareReply\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"route\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnIncomplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC13Workflow::LocateEditTargets\"}, \"SysengUC14Examination::ExamineSources\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC14Examination__ExamineSources___407_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}], \"finals\": [3, 5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Examination::ExamineSources\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"admission\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Examination::ExamineSources::evidence\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examineScopedSources\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue\"}}]}}, {\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue\"}}]}}], \"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"reportBlocked\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC14Examination::ExamineSources\"}, \"SysengUC14Validation::ValidateSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Validation::ValidateSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkSubmittedContents\", \"scope\": \"SysengUC14Validation::ValidateSubmission::checkSubmittedContents\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\", \"value\": {\"id\": \"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"allChecksSucceeded\", \"symbol\": \"SysengUC14Validation::Submission::allChecksSucceeded\"}, {\"name\": \"blocker\", \"symbol\": \"SysengUC14Validation::Submission::blocker\"}, {\"name\": \"contents\", \"symbol\": \"SysengUC14Validation::Submission::contents\"}, {\"name\": \"findings\", \"symbol\": \"SysengUC14Validation::Submission::findings\"}, {\"name\": \"submission\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::submission\"}, {\"name\": \"violationEstablished\", \"symbol\": \"SysengUC14Validation::Submission::violationEstablished\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"returnValidationToAgent\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Validation::ValidateSubmission\"}, \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"position\", \"types\": [\"ScalarValues::Integer\"], \"unit\": \"1\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard\"}, \"source\": 7, \"target\": 8}, {\"else\": true, \"source\": 7, \"target\": 9}, {\"source\": 8, \"target\": 10}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard\"}, \"source\": 11, \"target\": 12}, {\"else\": true, \"source\": 11, \"target\": 5}, {\"source\": 12, \"target\": 13}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard\"}, \"source\": 14, \"target\": 15}, {\"else\": true, \"source\": 14, \"target\": 5}, {\"source\": 15, \"target\": 10}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"requestScopedEvidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::requestScopedEvidence\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"examination\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examination\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine::request\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examine\", \"performs\": [\"SysengUC14Examination::ExamineSources\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"evidenceRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"askEngineerForInformation\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnEvidenceToAgent\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}, {\"name\": \"gaps\"}]}, \"id\": 7, \"kind\": \"decision\", \"name\": \"drafting\"}, {\"footprint\": {\"control\": [10]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"draftWithExplicitGaps\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftWithExplicitGaps\"}, {\"footprint\": {\"control\": [10]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"draftSupportedModel\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftSupportedModel\"}, {\"footprint\": {\"control\": [10]}, \"id\": 10, \"kind\": \"merge\", \"name\": \"draftReady\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 11, \"kind\": \"decision\", \"name\": \"submissionAvailable\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"submission\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft::submission\"}]}, \"id\": 12, \"kind\": \"action usage\", \"name\": \"submitExactDraft\", \"performs\": [\"SysengUC14Validation::ValidateSubmission\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"presentations\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}, {\"name\": \"reply\"}, {\"name\": \"submitExactDraft\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}], \"writes\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"presentDraftEvidenceGapsAndStatus\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"review\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"position\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue\"}}], \"footprint\": {\"control\": [10], \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}], \"writes\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reviseFromCorrections\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"in\", \"name\": \"submissions\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"presentations\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01DraftEffectInterface::UC01DraftWriteDisposition\", \"SysengUC01DraftValidationInterface::UC01DraftRegistrationDisposition\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01EarlySimulationInterface::EarlySimulationLaunchLane\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01GovernedDraftOrderObservations::UC01DraftWriteObservation\", \"SysengUC01NativeEarlySimulationAnalysis::EarlySimulationMechanism\", \"SysengUC01NativeEarlySimulationAnalysis::MechanismAssessment\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioAgreementOutcome\", \"SysengUC01ScenarioAgreementEvidence::UC01ScenarioRetirementCause\", \"SysengUC01ScenarioReviewPayloads::UC01ScenarioReviewRoute\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC05SourceEvidenceInterface::GoModuleStatus\", \"SysengUC05SourceEvidenceInterface::SourceExpressionForm\", \"SysengUC08NativeExecutionInterface::NativeScenarioFrameKind\", \"SysengUC08NativeExecutionInterface::NativeScenarioObservationKind\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\": {\"attributes\": [{\"name\": \"repository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"name\": \"change\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"name\": \"retained\", \"optional\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::change\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::repository\"}], \"writes\": [{\"local\": true, \"name\": \"submittedChange\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedChange\"}, {\"local\": true, \"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedRepository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retained\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"report\"}, {\"name\": \"run\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}], \"writes\": [{\"name\": \"retained\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::retained\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"assessing\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::completeReported\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"partialReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partialReported\"}]}, \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::ModellingInvocation\"]}, {\"name\": \"result\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::CompletedRun\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC14Lifecycle::ModellingInvocation\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::block\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard\"}, \"name\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 3, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::returnEvidence\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard\"}, \"name\": \"returnEvidence\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 4, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::deliver\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard\"}, \"name\": \"deliver\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 5, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"ready\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::ready\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submissions\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::currentRequest\"}, {\"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::examination\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::examination\"}, {\"local\": true, \"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::submissions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"result\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"clarification\"}, {\"name\": \"evidence\"}, {\"name\": \"presentations\"}, {\"name\": \"run\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}], \"writes\": [{\"name\": \"result\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::result\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"captureOutputs\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}, \"own\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}], \"name\": \"execute\", \"nodes\": [\"run\", \"captureOutputs\"], \"owner\": 2, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"running\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::blocked\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"evidenceReturned\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::evidenceReturned\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"reviewDelivered\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::reviewDelivered\"}]}, \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\": {\"attributes\": [{\"name\": \"intent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Lifecycle::EditTargetReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::exact\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard\"}, \"name\": \"exact\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::partial\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evidence\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::intent\"}], \"writes\": [{\"local\": true, \"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedEvidence\"}, {\"local\": true, \"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedIntent\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC13Workflow::LocateEditTargets\"], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"complete\"}, {\"name\": \"gaps\"}, {\"name\": \"run\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::completeReply\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"incompleteReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::incompleteReply\"}]}, \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"acceptedSubmission\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Lifecycle::InvestigationSubmission\"]}, {\"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}, {\"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"acceptedSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"submission\", \"signalType\": \"SysengUC06Lifecycle::InvestigationSubmission\"}}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarify\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard\"}, \"name\": \"clarify\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::deliverContext\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard\"}, \"name\": \"deliverContext\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"acceptedSubmission\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::acceptedSubmission\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::request\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::features\"}, {\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC06Workflow::InvestigateFeatureWorkflow\"], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"context\"}, {\"name\": \"run\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarification\"}, {\"name\": \"context\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"investigating\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"clarificationReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarificationReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"contextReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::contextReturned\"}]}, \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"name\": \"submittedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Reply::SelectionReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedPaths\"}, {\"name\": \"submittedState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedState\"}], \"writes\": [{\"local\": true, \"name\": \"changedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::changedPaths\"}, {\"local\": true, \"name\": \"repositoryState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::repositoryState\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"establishedEmptyRuns\"}, {\"name\": \"establishedEmptyUpdates\"}, {\"name\": \"run\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"runEvidenceGaps\"}, {\"name\": \"runsIncomplete\"}, {\"name\": \"testsToRun\"}, {\"name\": \"testsToUpdate\"}, {\"name\": \"unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\"}, {\"name\": \"updatesIncomplete\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"returnedComplete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedComplete\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"returnedPartial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedPartial\"}]}, \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedSelection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"submittedEndpoints\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"name\": \"submittedCandidates\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answer\", \"guard\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard\"}, \"name\": \"answer\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"source\": 1, \"target\": 2}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedCandidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedCandidates\"}, {\"name\": \"submittedEndpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedEndpoints\"}, {\"name\": \"submittedSelection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedSelection\"}], \"writes\": [{\"local\": true, \"name\": \"candidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::candidates\"}, {\"local\": true, \"name\": \"endpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::endpoints\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runTrace\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"runTrace\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"runTrace\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"answered\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answered\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01EarlySimulationInterface::EarlySimulationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC01EarlySimulationInterface::RequestEarlySimulation\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC05VerificationExecution::ExpectedReply\": [\"SysengUC05VerificationEvidence::ExpectedSourceGenerationResult\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC1201(t *testing.T) {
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
		{"addedDependency", "Stage9UC12Fixtures__addedDependency_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"A\"], \"effects\": [\"B\", \"C\"], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [\"path:B\", \"A\", \"B\", \"path:C\", \"A\", \"B\", \"C\"], \"witnessRelations\": [\"path:B\", \"ab\", \"path:C\", \"ab\", \"bc\"]}", "null"}, {"remainingRepository", "Stage9UC12Fixtures__remainingRepository_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"A\"], \"effects\": [\"B\"], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [\"path:B\", \"A\", \"B\"], \"witnessRelations\": [\"path:B\", \"ab\"]}", "null"}, {"completedChange", "Stage9UC12Fixtures__completedChange_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"A\"], \"effects\": [\"B\", \"C\"], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [\"path:B\", \"A\", \"B\", \"path:C\", \"A\", \"B\", \"C\"], \"witnessRelations\": [\"path:B\", \"ab\", \"path:C\", \"ab\", \"bc\"]}", "null"}, {"removedEndpoint", "Stage9UC12Fixtures__removedEndpoint_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"B\"], \"effects\": [\"C\"], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [\"path:C\", \"B\", \"C\"], \"witnessRelations\": [\"path:C\", \"bc\"]}", "null"}, {"removedRoute", "Stage9UC12Fixtures__removedRoute_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"A\"], \"effects\": [], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [], \"witnessRelations\": []}", "null"}, {"replacedRoute", "Stage9UC12Fixtures__replacedRoute_pvalue", "{\"captureComplete\": true, \"directKeys\": [\"A\"], \"effects\": [\"C\"], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [\"path:C\", \"A\", \"C\"], \"witnessRelations\": [\"path:C\", \"ab\"]}", "null"}, {"emptyChange", "Stage9UC12Fixtures__emptyChange_pvalue", "{\"captureComplete\": true, \"directKeys\": [], \"effects\": [], \"partial\": false, \"relationsMissing\": [], \"targetsMissing\": [], \"verdict\": \"pass\", \"witnessNodes\": [], \"witnessRelations\": []}", "null"},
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
			result, err := program.Run(ctx, "SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths", slots, providers)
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
