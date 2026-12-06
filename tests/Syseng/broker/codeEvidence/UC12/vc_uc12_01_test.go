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
	"Stage9UC12Fixtures__addedDependency_pvalue":                                                                             modelExpr0,
	"Stage9UC12Fixtures__alternativeWitness_pvalue":                                                                          modelExpr41,
	"Stage9UC12Fixtures__clarifiedChange_pvalue":                                                                             modelExpr102,
	"Stage9UC12Fixtures__completedChange_pvalue":                                                                             modelExpr131,
	"Stage9UC12Fixtures__emptyChange_pvalue":                                                                                 modelExpr174,
	"Stage9UC12Fixtures__mixedEvidence_pvalue":                                                                               modelExpr198,
	"Stage9UC12Fixtures__remainingRepository_pvalue":                                                                         modelExpr247,
	"Stage9UC12Fixtures__removedEndpoint_pvalue":                                                                             modelExpr276,
	"Stage9UC12Fixtures__removedRoute_pvalue":                                                                                modelExpr310,
	"Stage9UC12Fixtures__replacedRoute_pvalue":                                                                               modelExpr339,
	"Stage9UC12Fixtures__unresolvedChange_pvalue":                                                                            modelExpr376,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue":                                                      modelExpr400,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0":                                     modelExpr404,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue":                                          modelExpr405,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0":                                     modelExpr406,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue":                                          modelExpr407,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0":                         modelExpr408,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue":                              modelExpr409,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0":                         modelExpr410,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue":                              modelExpr411,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0":             modelExpr412,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue":                  modelExpr413,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0":             modelExpr414,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue":                  modelExpr415,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0": modelExpr416,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue":      modelExpr417,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0": modelExpr418,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue":      modelExpr419,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition":              modelExpr420,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition":                          modelExpr428,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition":                                      modelExpr432,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition":                                                  modelExpr436,
	"SysengUC01Simulation__RunEarlySimulation___4014_pguard":                                                                 modelExpr458,
	"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue":                                                   modelExpr461,
	"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue":                                                         modelExpr462,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue":                                 modelExpr463,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue":                            modelExpr464,
	"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue":                                                  modelExpr465,
	"SysengUC01Simulation__RunEarlySimulation__requester_pvalue":                                                             modelExpr467,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                   modelExpr468,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                   modelExpr470,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                   modelExpr474,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                   modelExpr477,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                  modelExpr485,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                  modelExpr489,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                    modelExpr497,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                   modelExpr499,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                   modelExpr532,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                    modelExpr536,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                            modelExpr553,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                     modelExpr635,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                      modelExpr637,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                    modelExpr639,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                   modelExpr641,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                             modelExpr644,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                               modelExpr646,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                     modelExpr647,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                                modelExpr648,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                             modelExpr649,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                             modelExpr651,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                     modelExpr653,
	"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue":                                                          modelExpr655,
	"SysengUC06Context__BuildContext__reply___400_pvalue":                                                                    modelExpr669,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard":                                                  modelExpr680,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard":                                           modelExpr685,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue":                                     modelExpr690,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue":         modelExpr691,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue":         modelExpr693,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue":             modelExpr695,
	"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue":              modelExpr697,
	"SysengUC06Selection__ResolveFeature___4017_pguard":                                                                      modelExpr699,
	"SysengUC06Selection__ResolveFeature___4018_pguard":                                                                      modelExpr701,
	"SysengUC06Selection__ResolveFeature___409_pguard":                                                                       modelExpr705,
	"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue":                                                      modelExpr707,
	"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue":                                                        modelExpr708,
	"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue":                                                      modelExpr709,
	"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue":                                                     modelExpr710,
	"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue":                                                        modelExpr717,
	"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard":                                                           modelExpr720,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue":                                        modelExpr723,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue":                                        modelExpr725,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue":                                               modelExpr727,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue":                                              modelExpr728,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue":                                       modelExpr730,
	"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue":                                             modelExpr732,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard":                                                            modelExpr734,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr736,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue":                  modelExpr738,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue":                   modelExpr739,
	"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue":                   modelExpr740,
	"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard":                                                             modelExpr741,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue":                                         modelExpr743,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue":                                                modelExpr745,
	"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue":                                                   modelExpr783,
	"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard":                                                               modelExpr792,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue":                                                    modelExpr796,
	"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue":                                                    modelExpr799,
	"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue":                                                       modelExpr800,
	"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue":                                          modelExpr802,
	"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue":                                              modelExpr804,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard":                                                          modelExpr811,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr821,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue":                     modelExpr840,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue":                  modelExpr841,
	"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard":                                                           modelExpr842,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue":                                                      modelExpr850,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue":                                                      modelExpr887,
	"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue":                                                      modelExpr893,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue":                                                   modelExpr907,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue":                                                   modelExpr910,
	"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue":                                                   modelExpr916,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue":                                                    modelExpr930,
	"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue":                                                    modelExpr943,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue":                                                modelExpr983,
	"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue":                                                modelExpr988,
	"SysengUC12Assessment__AssessDependencies___4013_pguard":                                                                 modelExpr993,
	"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue":                                                  modelExpr998,
	"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue":                                                   modelExpr1004,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue":                                               modelExpr1010,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue":                                               modelExpr1074,
	"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue":                                               modelExpr1080,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue":                      modelExpr1093,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue":                   modelExpr1095,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue":               modelExpr1096,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard":                                                          modelExpr1097,
	"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard":                                                           modelExpr1103,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue":                                          modelExpr1108,
	"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue":                                          modelExpr1113,
	"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue":                                         modelExpr1134,
	"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue":                                                  modelExpr1141,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue":                                               modelExpr1149,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue":                                               modelExpr1152,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue":                                               modelExpr1155,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue":                                               modelExpr1158,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue":                                               modelExpr1162,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue":                                               modelExpr1174,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue":                                               modelExpr1186,
	"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue":                                               modelExpr1189,
	"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue":                                    modelExpr1190,
	"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue":                                modelExpr1192,
	"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                                      modelExpr1194,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue":                                              modelExpr1262,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue":                                                modelExpr1264,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue":                                   modelExpr1266,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue":                                                 modelExpr1268,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue":                                             modelExpr1270,
	"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue":                                         modelExpr1271,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue":                        modelExpr1272,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue":                   modelExpr1279,
	"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue":                     modelExpr1280,
	"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard":                                                                modelExpr1281,
	"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard":                                                              modelExpr1285,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue":                                                modelExpr1289,
	"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue":                                                modelExpr1316,
	"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue":                                                      modelExpr1330,
	"SysengUC13Workflow__LocateEditTargets___4013_pguard":                                                                    modelExpr1338,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue":                                                       modelExpr1340,
	"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue":                                                       modelExpr1342,
	"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue":                                                          modelExpr1344,
	"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue":                                              modelExpr1345,
	"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue":                                                     modelExpr1346,
	"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue":                                                   modelExpr1347,
	"SysengUC14Examination__ExamineSources___407_pguard":                                                                     modelExpr1348,
	"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue":                                               modelExpr1353,
	"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue":                                          modelExpr1354,
	"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition":                                                  modelExpr1355,
	"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue":                                          modelExpr1358,
	"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition":                                                  modelExpr1361,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0":                                       modelExpr1364,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard":                                                             modelExpr1367,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0":                                     modelExpr1370,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard":                                                           modelExpr1373,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue":                                              modelExpr1380,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0":                              modelExpr1381,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard":                                                    modelExpr1384,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue":                      modelExpr1391,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue":                          modelExpr1398,
	"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue":                          modelExpr1400,
	"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue":                                         modelExpr1402,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard":                                                        modelExpr1425,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard":                                                        modelExpr1428,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard":                                                        modelExpr1431,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard":                                                        modelExpr1435,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue":                              modelExpr1439,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue":                                             modelExpr1441,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue":                                                     modelExpr1442,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue":                      modelExpr1443,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue":                                  modelExpr1447,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue":                                  modelExpr1449,
	"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue":                                 modelExpr1452,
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
	return modelvalue.Read(scope, "requested")
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "accepted", nil
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "", nil
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC01Simulation::UC01SimulationEvidence", []modelvalue.Binding{{Name: "scenario", Expr: modelExpr401}, {Name: "outcome", Expr: modelExpr402}, {Name: "reason", Expr: modelExpr403}}, []modelvalue.Binding{})
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "blocked", nil
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario evidence is for a different revision", nil
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution timed out", nil
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution is unavailable", nil
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agreed simulation did not complete with expected behaviour", nil
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr423)
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "completed", nil
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr422, modelExpr424)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedBehaviourObserved", modelExpr427)
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr426)
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr421, modelExpr425)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr430)
}

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr429, modelExpr431)
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr434)
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr433, modelExpr435)
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr442)
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr444)
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr441, modelExpr443)
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr447)
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr449)
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr446, modelExpr448)
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr440, modelExpr445)
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr452)
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr454)
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr451, modelExpr453)
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr439, modelExpr450)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr438)
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedRevision", modelExpr456)
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetRevision")
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "left", Expr: modelExpr455}, {Name: "right", Expr: modelExpr457}})
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr437)
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requester")
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "engineer", nil
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr459, modelExpr460)
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scenario")
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRevision")
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executeRequestedSimulation")
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidence", modelExpr466)
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agent", nil
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr469)
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr472)
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr471, modelExpr473)
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr475, modelExpr476)
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr480)
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr479, modelExpr481, modelExpr482)
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr478}, {Name: "unresolvedSelection", Expr: modelExpr483}, {Name: "unresolvedCategories", Expr: modelExpr484}}, []modelvalue.Binding{})
}

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr486}, {Name: "unresolvedSelection", Expr: modelExpr487}, {Name: "unresolvedCategories", Expr: modelExpr488}}, []modelvalue.Binding{})
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr491)
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr495)
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr494, modelExpr496)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr493(scope)
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr490, modelExpr492)
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr498)
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr504)
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr503)
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr502, modelExpr505, modelExpr506)
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr510)
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr509)
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr508, modelExpr511, modelExpr512)
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr516)
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr515)
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr514, modelExpr517, modelExpr518)
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr522)
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr521)
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr520, modelExpr523, modelExpr524)
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr528)
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr527)
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr526, modelExpr529, modelExpr530)
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr501, modelExpr507, modelExpr513, modelExpr519, modelExpr525)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr500)
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr531}})
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr533}, {Name: "unresolvedSelection", Expr: modelExpr534}, {Name: "unresolvedCategories", Expr: modelExpr535}}, []modelvalue.Binding{})
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr540)
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr539)
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr543)
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr542)
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr546)
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr545)
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr549)
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr548)
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr552)
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr551)
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr537}, {Name: "folders", Expr: modelExpr538}, {Name: "modules", Expr: modelExpr541}, {Name: "internalParts", Expr: modelExpr544}, {Name: "interfaces", Expr: modelExpr547}, {Name: "dependencies", Expr: modelExpr550}}, []modelvalue.Binding{})
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr556)
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr555)
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr559)
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr558)
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr563)
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr562)
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr566)
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr565)
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr561, modelExpr564, modelExpr567)
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr571)
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr570)
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr574)
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr573)
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr569, modelExpr572, modelExpr575)
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr579)
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr578)
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr582)
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr581)
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr577, modelExpr580, modelExpr583)
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr587)
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr586)
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr591)
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr590)
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr593)
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr589, modelExpr592)
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr585, modelExpr588, modelExpr594)
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr598)
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr597)
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr601)
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr600)
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr596, modelExpr599, modelExpr602)
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr606)
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr605)
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr609)
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr608)
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr604, modelExpr607, modelExpr610)
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr614)
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr613)
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr617)
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr616)
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr612, modelExpr615, modelExpr618)
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr622)
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr621)
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr625)
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr624)
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr620, modelExpr623, modelExpr626)
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr630)
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr629)
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr633)
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr632)
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr628, modelExpr631, modelExpr634)
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr554}, {Name: "hasFailure", Expr: modelExpr557}, {Name: "why", Expr: modelExpr560}, {Name: "selection", Expr: modelExpr568}, {Name: "categories", Expr: modelExpr576}, {Name: "correctUse", Expr: modelExpr584}, {Name: "folders", Expr: modelExpr595}, {Name: "modules", Expr: modelExpr603}, {Name: "internalParts", Expr: modelExpr611}, {Name: "interfaces", Expr: modelExpr619}, {Name: "dependencies", Expr: modelExpr627}}, []modelvalue.Binding{})
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr636)
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr638)
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr640)
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr643)
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr642)
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr645)
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr650)
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr652)
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr654)
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr657)
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "symptoms")
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observation", modelExpr663)
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr661, modelExpr662)
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr666)
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relation")
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr668)
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr665, modelExpr667)
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr660, modelExpr664)
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr659(scope)
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "relation", modelExpr656, modelExpr658)
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actions", modelExpr671)
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "outcomes", modelExpr673)
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functions", modelExpr675)
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr677)
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "compareSymptoms")
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "supported", modelExpr679)
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC06Evidence::InvestigationContext", []modelvalue.Binding{{Name: "actions", Expr: modelExpr670}, {Name: "outcomes", Expr: modelExpr672}, {Name: "functions", Expr: modelExpr674}, {Name: "gaps", Expr: modelExpr676}, {Name: "comparisons", Expr: modelExpr678}}, []modelvalue.Binding{})
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr682)
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr684)
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr681, modelExpr683)
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "context")
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr687)
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr689)
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr686, modelExpr688)
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr692)
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr694)
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "features", modelExpr696)
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "acceptedSubmission")
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "request", modelExpr698)
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr700)
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr703)
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ">", modelExpr702, modelExpr704)
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr706)
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "ambiguous selection", nil
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "missing selection", nil
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching feature", nil
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr715)
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr714, modelExpr716)
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr713(scope)
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr711, modelExpr712)
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr718, modelExpr719)
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr722)
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr721)
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selected", modelExpr724)
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "symptoms", modelExpr726)
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "features")
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr729)
}

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr731)
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "collectContext")
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "context", modelExpr733)
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr735)
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runTrace")
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr737)
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedCandidates")
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEndpoints")
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedSelection")
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr742)
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "established")
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "counterparts", Expr: modelExpr744}}, []modelvalue.Binding{})
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointKind", modelExpr749)
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "functionEndpoint", nil
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr748, modelExpr750)
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr757)
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr760)
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr762)
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr759, modelExpr761)
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr756, modelExpr758)
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr755(scope)
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr753, modelExpr754)
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr765)
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr764(scope)
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr752, modelExpr763)
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedInScope", modelExpr772)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "actionId", modelExpr775)
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "endpointId", modelExpr777)
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr774, modelExpr776)
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr771, modelExpr773)
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr770(scope)
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr768, modelExpr769)
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "functionId", modelExpr780)
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr779(scope)
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "edge", modelExpr767, modelExpr778)
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr747, modelExpr751, modelExpr766)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr746)
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "endpoint", Expr: modelExpr781}, {Name: "candidates", Expr: modelExpr782}})
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr785)
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "knownOutside", modelExpr788)
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr790)
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr787, modelExpr789, modelExpr791)
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "traceGapFor", Expr: modelExpr784}, {Name: "outsideScopeFor", Expr: modelExpr786}}, []modelvalue.Binding{})
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr794)
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr793, modelExpr795)
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr797, modelExpr798)
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr801)
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC09TraceEvidence::TraceReply", []modelvalue.Binding{{Name: "clarificationFor", Expr: modelExpr803}}, []modelvalue.Binding{})
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoints")
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "endpoint")
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr809)
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr808, modelExpr810)
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr807(scope)
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "endpoint", modelExpr805, modelExpr806)
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr814)
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr817)
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr816)
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr813, modelExpr815)
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr820)
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr819)
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr812, modelExpr818)
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToUpdate", modelExpr823)
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testsToRun", modelExpr825)
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedPaths", modelExpr827)
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateEvidenceGaps", modelExpr829)
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidenceGaps", modelExpr831)
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyUpdates", modelExpr833)
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "establishedEmptyRuns", modelExpr835)
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr837)
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr839)
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Reply::SelectionReply", []modelvalue.Binding{{Name: "testsToUpdate", Expr: modelExpr822}, {Name: "testsToRun", Expr: modelExpr824}, {Name: "unresolvedPaths", Expr: modelExpr826}, {Name: "updateEvidenceGaps", Expr: modelExpr828}, {Name: "runEvidenceGaps", Expr: modelExpr830}, {Name: "establishedEmptyUpdates", Expr: modelExpr832}, {Name: "establishedEmptyRuns", Expr: modelExpr834}, {Name: "updatesIncomplete", Expr: modelExpr836}, {Name: "runsIncomplete", Expr: modelExpr838}}, []modelvalue.Binding{})
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedPaths")
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedState")
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr844)
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updatesIncomplete", modelExpr847)
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retainedReply")
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runsIncomplete", modelExpr849)
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr846, modelExpr848)
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr843, modelExpr845)
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr853)
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr857, modelExpr858)
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr856)
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr852, modelExpr854, modelExpr855)
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr861)
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr872)
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr871, modelExpr873)
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr870(scope)
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr868, modelExpr869)
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "basis", modelExpr876)
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr875(scope)
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "link", modelExpr867, modelExpr874)
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::SelectedTest", []modelvalue.Binding{{Name: "testId", Expr: modelExpr865}, {Name: "bases", Expr: modelExpr866}}, []modelvalue.Binding{})
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "links")
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "link")
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "testId", modelExpr883)
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr882, modelExpr884)
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr881(scope)
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "link", modelExpr879, modelExpr880)
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr878}})
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr864, modelExpr877)
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr860, modelExpr862, modelExpr863)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "key", Expr: modelExpr851}}, modelExpr859)
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr886)
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr885}})
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr892)
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr891)
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr890(scope)
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr888, modelExpr889)
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runGaps", modelExpr900)
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr899)
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runLinks", modelExpr903)
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr902)
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr898, modelExpr901)
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr897(scope)
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr895, modelExpr896)
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr906)
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr905(scope)
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr894, modelExpr904)
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr909)
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "links", Expr: modelExpr908}})
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr915)
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr914)
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr913(scope)
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr911, modelExpr912)
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateGaps", modelExpr923)
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr922)
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "updateLinks", modelExpr926)
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr925)
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr921, modelExpr924)
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr920(scope)
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr918, modelExpr919)
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr929)
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr928(scope)
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "record", modelExpr917, modelExpr927)
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr933)
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr932)
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "paths", modelExpr937)
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr942)
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr940, modelExpr941)
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr939(scope)
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "record", modelExpr936, modelExpr938)
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr931, modelExpr934, modelExpr935)
}

func modelExpr945(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "changedPaths")
}

func modelExpr949(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolved")
}

func modelExpr953(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "record")
}

func modelExpr952(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr953)
}

func modelExpr954(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr951(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr952, modelExpr954)
}

func modelExpr950(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr951(scope)
}

func modelExpr948(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "exists", "record", modelExpr949, modelExpr950)
}

func modelExpr947(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr948)
}

func modelExpr946(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr947(scope)
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "path", modelExpr945, modelExpr946)
}

func modelExpr959(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr958(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "pathFailures", modelExpr959)
}

func modelExpr963(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gap")
}

func modelExpr962(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "path", modelExpr963)
}

func modelExpr964(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr961(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr962, modelExpr964)
}

func modelExpr960(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr961(scope)
}

func modelExpr957(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "gap", modelExpr958, modelExpr960)
}

func modelExpr966(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr970(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr969(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr970)
}

func modelExpr968(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr969)
}

func modelExpr972(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr971(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unavailableReason", modelExpr972)
}

func modelExpr975(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr974(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr975)
}

func modelExpr978(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failures")
}

func modelExpr979(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr977(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr978, modelExpr979)
}

func modelExpr976(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr977)
}

func modelExpr980(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path unresolved", nil
}

func modelExpr973(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr974, modelExpr976, modelExpr980)
}

func modelExpr967(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr968, modelExpr971, modelExpr973)
}

func modelExpr965(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC11Evidence::ResolutionGap", []modelvalue.Binding{{Name: "path", Expr: modelExpr966}, {Name: "reason", Expr: modelExpr967}}, []modelvalue.Binding{})
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "failures", Expr: modelExpr957}}, modelExpr965)
}

func modelExpr981(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryState")
}

func modelExpr982(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "path")
}

func modelExpr956(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "evidence", Expr: modelExpr981}, {Name: "path", Expr: modelExpr982}})
}

func modelExpr955(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr956(scope)
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "path", modelExpr944, modelExpr955)
}

func modelExpr985(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr984(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr985)
}

func modelExpr987(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "updateEvidenceGaps")
}

func modelExpr986(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr987)
}

func modelExpr983(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr984, modelExpr986)
}

func modelExpr990(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedPaths")
}

func modelExpr989(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr990)
}

func modelExpr992(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidenceGaps")
}

func modelExpr991(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr992)
}

func modelExpr988(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr989, modelExpr991)
}

func modelExpr995(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr994(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr995)
}

func modelExpr997(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr996(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr997)
}

func modelExpr993(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr994, modelExpr996)
}

func modelExpr999(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1000(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1001(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1002(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1003(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr998(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr999}, {Name: "downstream", Expr: modelExpr1000}, {Name: "unresolvedTargets", Expr: modelExpr1001}, {Name: "unresolvedRelations", Expr: modelExpr1002}, {Name: "incomplete", Expr: modelExpr1003}}, []modelvalue.Binding{})
}

func modelExpr1005(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1006(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "downstream")
}

func modelExpr1007(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedTargets")
}

func modelExpr1008(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolvedRelations")
}

func modelExpr1009(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1004(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Assessment::ImpactReport", []modelvalue.Binding{{Name: "direct", Expr: modelExpr1005}, {Name: "downstream", Expr: modelExpr1006}, {Name: "unresolvedTargets", Expr: modelExpr1007}, {Name: "unresolvedRelations", Expr: modelExpr1008}, {Name: "incomplete", Expr: modelExpr1009}}, []modelvalue.Binding{})
}

func modelExpr1012(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1011(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1012)
}

func modelExpr1014(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1019(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1021(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1020(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1021)
}

func modelExpr1018(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1019, modelExpr1020)
}

func modelExpr1024(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1023(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1024)
}

func modelExpr1022(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1023)
}

func modelExpr1017(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1018, modelExpr1022)
}

func modelExpr1027(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "keys")
}

func modelExpr1029(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1028(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1029)
}

func modelExpr1026(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1027, modelExpr1028)
}

func modelExpr1025(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1026)
}

func modelExpr1016(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1017, modelExpr1025)
}

func modelExpr1015(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1016(scope)
}

func modelExpr1013(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1014, modelExpr1015)
}

func modelExpr1032(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1031(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1032)
}

func modelExpr1033(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1036(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1040(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1044(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1043(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1044)
}

func modelExpr1046(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1045(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1046)
}

func modelExpr1042(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1043, modelExpr1045)
}

func modelExpr1041(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1042(scope)
}

func modelExpr1039(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1040, modelExpr1041)
}

func modelExpr1047(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1038(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1039, modelExpr1047)
}

func modelExpr1050(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1049(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1050)
}

func modelExpr1053(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1052(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr1053)
}

func modelExpr1055(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1054(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1055)
}

func modelExpr1051(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1052, modelExpr1054)
}

func modelExpr1058(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parentPath")
}

func modelExpr1057(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1058)
}

func modelExpr1060(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1059(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1060)
}

func modelExpr1056(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1057, modelExpr1059)
}

func modelExpr1048(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1049}, {Name: "nodes", Expr: modelExpr1051}, {Name: "relationIds", Expr: modelExpr1056}}, []modelvalue.Binding{})
}

func modelCalc6(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "parentPath", Expr: modelExpr1038}}, modelExpr1048)
}

func modelExpr1061(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1063(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "eligible")
}

func modelExpr1064(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1062(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1063, modelExpr1064)
}

func modelExpr1037(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc6(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1061}, {Name: "edge", Expr: modelExpr1062}})
}

func modelExpr1035(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1036, modelExpr1037)
}

func modelExpr1065(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relations")
}

func modelExpr1034(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1035}, {Name: "relations", Expr: modelExpr1065}})
}

func modelExpr1030(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1031, modelExpr1033, modelExpr1034)
}

func modelCalc5(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{{Name: "keys", Expr: modelExpr1011}, {Name: "eligible", Expr: modelExpr1013}}, modelExpr1030)
}

func modelExpr1067(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "direct")
}

func modelExpr1070(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1071(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1072(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1069(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC12Evidence::ImpactPath", []modelvalue.Binding{{Name: "effect", Expr: modelExpr1070}, {Name: "nodes", Expr: modelExpr1071}, {Name: "relationIds", Expr: modelExpr1072}}, []modelvalue.Binding{})
}

func modelExpr1068(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1069(scope)
}

func modelExpr1066(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "key", modelExpr1067, modelExpr1068)
}

func modelExpr1073(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1010(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc5(scope, []modelvalue.Binding{{Name: "reached", Expr: modelExpr1066}, {Name: "relations", Expr: modelExpr1073}})
}

func modelExpr1075(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1079(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1078(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1079)
}

func modelExpr1077(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1078)
}

func modelExpr1076(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1077(scope)
}

func modelExpr1074(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1075, modelExpr1076)
}

func modelExpr1082(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "live")
}

func modelExpr1087(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reached")
}

func modelExpr1086(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1087)
}

func modelExpr1089(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1088(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "origin", modelExpr1089)
}

func modelExpr1085(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1086, modelExpr1088)
}

func modelExpr1092(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1091(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "affected", modelExpr1092)
}

func modelExpr1090(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1091)
}

func modelExpr1084(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1085, modelExpr1090)
}

func modelExpr1083(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1084(scope)
}

func modelExpr1081(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1082, modelExpr1083)
}

func modelExpr1080(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1081)
}

func modelExpr1094(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1093(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1094)
}

func modelExpr1095(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1096(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1099(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1098(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1099)
}

func modelExpr1102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1102)
}

func modelExpr1100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1101)
}

func modelExpr1097(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1098, modelExpr1100)
}

func modelExpr1105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1105)
}

func modelExpr1107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "retained")
}

func modelExpr1106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1107)
}

func modelExpr1103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1104, modelExpr1106)
}

func modelExpr1110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "elements", modelExpr1110)
}

func modelExpr1112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidencedElements", modelExpr1112)
}

func modelExpr1108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1109, modelExpr1111)
}

func modelExpr1116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repository")
}

func modelExpr1115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1116)
}

func modelExpr1122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "superseded", modelExpr1122)
}

func modelExpr1124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1124)
}

func modelExpr1120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1121, modelExpr1123)
}

func modelExpr1119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1120)
}

func modelExpr1129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1129)
}

func modelExpr1127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1128)
}

func modelExpr1131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "edge")
}

func modelExpr1130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "identity", modelExpr1131)
}

func modelExpr1126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1127, modelExpr1130)
}

func modelExpr1125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1126)
}

func modelExpr1118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1119, modelExpr1125)
}

func modelExpr1117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1118(scope)
}

func modelExpr1114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "edge", modelExpr1115, modelExpr1117)
}

func modelExpr1133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relations", modelExpr1133)
}

func modelExpr1113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1114, modelExpr1132)
}

func modelExpr1136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1136)
}

func modelExpr1139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1139, modelExpr1140)
}

func modelExpr1137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1138(scope)
}

func modelExpr1134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1135, modelExpr1137)
}

func modelExpr1143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "change")
}

func modelExpr1142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1143)
}

func modelExpr1147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "known")
}

func modelExpr1148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "key")
}

func modelExpr1146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1147, modelExpr1148)
}

func modelExpr1145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1146)
}

func modelExpr1144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1145(scope)
}

func modelExpr1141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "key", modelExpr1142, modelExpr1144)
}

func modelExpr1151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1151)
}

func modelExpr1149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1150)
}

func modelExpr1154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1154)
}

func modelExpr1152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1153)
}

func modelExpr1157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1157)
}

func modelExpr1155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedRelations", modelExpr1156)
}

func modelExpr1161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1161)
}

func modelExpr1159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1160)
}

func modelExpr1158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1159)
}

func modelExpr1165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1165)
}

func modelExpr1163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1164)
}

func modelExpr1169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:", nil
}

func modelExpr1171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1171)
}

func modelExpr1168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1169, modelExpr1170)
}

func modelExpr1173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "nodes", modelExpr1173)
}

func modelExpr1167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1168, modelExpr1172)
}

func modelExpr1166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1167(scope)
}

func modelExpr1162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr1163, modelExpr1166)
}

func modelExpr1177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1177)
}

func modelExpr1175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "downstream", modelExpr1176)
}

func modelExpr1181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "path:", nil
}

func modelExpr1183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effect", modelExpr1183)
}

func modelExpr1180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1181, modelExpr1182)
}

func modelExpr1185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationIds", modelExpr1185)
}

func modelExpr1179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1180, modelExpr1184)
}

func modelExpr1178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1179(scope)
}

func modelExpr1174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr1175, modelExpr1178)
}

func modelExpr1188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1188)
}

func modelExpr1186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1187)
}

func modelExpr1189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedChange", modelExpr1191)
}

func modelExpr1193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedRepository", modelExpr1193)
}

func modelExpr1196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr1195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1196)
}

func modelExpr1197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr1209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1209)
}

func modelExpr1211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1211)
}

func modelExpr1207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1208, modelExpr1210)
}

func modelExpr1213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr1215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1216, modelExpr1217)
}

func modelExpr1214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1215(scope)
}

func modelExpr1212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr1213, modelExpr1214)
}

func modelExpr1206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1207, modelExpr1212)
}

func modelCalc7(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1206)
}

func modelExpr1218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "directKeys")
}

func modelExpr1221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1221)
}

func modelExpr1219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "directKeys", modelExpr1220)
}

func modelExpr1205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1218}, {Name: "expected", Expr: modelExpr1219}})
}

func modelExpr1223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetsMissing")
}

func modelExpr1226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1226)
}

func modelExpr1224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targetsMissing", modelExpr1225)
}

func modelExpr1222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1223}, {Name: "expected", Expr: modelExpr1224}})
}

func modelExpr1204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1205, modelExpr1222)
}

func modelExpr1228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "relationsMissing")
}

func modelExpr1231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1231)
}

func modelExpr1229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "relationsMissing", modelExpr1230)
}

func modelExpr1227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc7(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1228}, {Name: "expected", Expr: modelExpr1229}})
}

func modelExpr1203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1204, modelExpr1227)
}

func modelExpr1235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1235)
}

func modelExpr1237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1237)
}

func modelExpr1239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1239, modelExpr1240)
}

func modelExpr1233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1234, modelExpr1236, modelExpr1238)
}

func modelCalc8(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1233)
}

func modelExpr1241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "effects")
}

func modelExpr1244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1244)
}

func modelExpr1242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "effects", modelExpr1243)
}

func modelExpr1232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc8(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1241}, {Name: "expected", Expr: modelExpr1242}})
}

func modelExpr1202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1203, modelExpr1232)
}

func modelExpr1246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "witnessNodes")
}

func modelExpr1249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1249)
}

func modelExpr1247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "witnessNodes", modelExpr1248)
}

func modelExpr1245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc8(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1246}, {Name: "expected", Expr: modelExpr1247}})
}

func modelExpr1201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1202, modelExpr1245)
}

func modelExpr1251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "witnessRelations")
}

func modelExpr1254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1254)
}

func modelExpr1252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "witnessRelations", modelExpr1253)
}

func modelExpr1250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc8(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1251}, {Name: "expected", Expr: modelExpr1252}})
}

func modelExpr1200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1201, modelExpr1250)
}

func modelExpr1256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "partial")
}

func modelExpr1259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1259)
}

func modelExpr1257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partial", modelExpr1258)
}

func modelExpr1255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1256, modelExpr1257)
}

func modelExpr1199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1200, modelExpr1255)
}

func modelExpr1260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr1261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr1198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1199, modelExpr1260, modelExpr1261)
}

func modelExpr1194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1195, modelExpr1197, modelExpr1198)
}

func modelExpr1263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "direct", modelExpr1263)
}

func modelExpr1265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "live", modelExpr1265)
}

func modelExpr1267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedTargets", modelExpr1267)
}

func modelExpr1269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assess")
}

func modelExpr1268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "report", modelExpr1269)
}

func modelExpr1270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedChange")
}

func modelExpr1271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedRepository")
}

func modelExpr1274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1274)
}

func modelExpr1276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1276)
}

func modelExpr1278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1278)
}

func modelExpr1272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC13Lifecycle::EditTargetReply", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1273}, {Name: "targets", Expr: modelExpr1275}, {Name: "gaps", Expr: modelExpr1277}}, []modelvalue.Binding{})
}

func modelExpr1279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1283)
}

func modelExpr1284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1282, modelExpr1284)
}

func modelExpr1287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1287)
}

func modelExpr1288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1286, modelExpr1288)
}

func modelExpr1294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1294)
}

func modelExpr1292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1293)
}

func modelExpr1297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1297)
}

func modelExpr1295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1296)
}

func modelExpr1291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1292, modelExpr1295)
}

func modelExpr1298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "intended edit unspecified", nil
}

func modelExpr1299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1291, modelExpr1298, modelExpr1299)
}

func modelExpr1301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "openQuestions", modelExpr1301)
}

func modelExpr1304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1304)
}

func modelExpr1309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1313)
}

func modelExpr1314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "role")
}

func modelExpr1311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1312, modelExpr1314)
}

func modelExpr1310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1311(scope)
}

func modelExpr1308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1309, modelExpr1310)
}

func modelExpr1307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1308)
}

func modelExpr1315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr1307, modelExpr1315)
}

func modelExpr1305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1306(scope)
}

func modelExpr1302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "role", modelExpr1303, modelExpr1305)
}

func modelExpr1289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1290, modelExpr1300, modelExpr1302)
}

func modelExpr1317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidates")
}

func modelExpr1326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "other")
}

func modelExpr1325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1326)
}

func modelExpr1328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1328)
}

func modelExpr1324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1325, modelExpr1327)
}

func modelExpr1323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1324(scope)
}

func modelExpr1321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "other", modelExpr1322, modelExpr1323)
}

func modelExpr1320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1321)
}

func modelExpr1329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1320, modelExpr1329)
}

func modelExpr1318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1319(scope)
}

func modelExpr1316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1317, modelExpr1318)
}

func modelExpr1331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "repositoryEvidence")
}

func modelExpr1335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intent")
}

func modelExpr1334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "requiredRoles", modelExpr1335)
}

func modelExpr1337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "e")
}

func modelExpr1336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "editRole", modelExpr1337)
}

func modelExpr1333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1334, modelExpr1336)
}

func modelExpr1332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1333(scope)
}

func modelExpr1330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "e", modelExpr1331, modelExpr1332)
}

func modelExpr1339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1339)
}

func modelExpr1341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targets", modelExpr1341)
}

func modelExpr1343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "resolve")
}

func modelExpr1342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1343)
}

func modelExpr1344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedIntent")
}

func modelExpr1345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedEvidence")
}

func modelExpr1346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1350)
}

func modelExpr1352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1352)
}

func modelExpr1348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1349, modelExpr1351)
}

func modelExpr1353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Requested snapshot inaccessible. Supply access to the requested snapshot.", nil
}

func modelExpr1357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "accessible", modelExpr1357)
}

func modelExpr1355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1356)
}

func modelExpr1359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "clarification")
}

func modelExpr1360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Ambiguous scope. Identify the intended code elements.", nil
}

func modelExpr1358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1359, modelExpr1360)
}

func modelExpr1363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clearScope", modelExpr1363)
}

func modelExpr1361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1362)
}

func modelExpr1366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1366)
}

func modelExpr1364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1365(scope)
}

func modelExpr1369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1369)
}

func modelExpr1367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1368)
}

func modelExpr1372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1372)
}

func modelExpr1370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1371(scope)
}

func modelExpr1376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1376)
}

func modelExpr1374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1375)
}

func modelExpr1379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1379)
}

func modelExpr1377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1378)
}

func modelExpr1373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1374, modelExpr1377)
}

func modelExpr1380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1383)
}

func modelExpr1381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1382(scope)
}

func modelExpr1387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1387)
}

func modelExpr1385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1386)
}

func modelExpr1390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1390)
}

func modelExpr1388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1389)
}

func modelExpr1384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1385, modelExpr1388)
}

func modelExpr1393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1393)
}

func modelExpr1395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1395)
}

func modelExpr1397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "presentations", modelExpr1397)
}

func modelExpr1391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Lifecycle::CompletedRun", []modelvalue.Binding{{Name: "evidence", Expr: modelExpr1392}, {Name: "clarification", Expr: modelExpr1394}, {Name: "presentations", Expr: modelExpr1396}}, []modelvalue.Binding{})
}

func modelExpr1399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "examination", modelExpr1399)
}

func modelExpr1401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submissions", modelExpr1401)
}

func modelExpr1404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "contents", modelExpr1404)
}

func modelExpr1407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1407)
}

func modelExpr1408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr1411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1411)
}

func modelExpr1412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "passed", nil
}

func modelExpr1413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "incomplete", nil
}

func modelExpr1409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1410, modelExpr1412, modelExpr1413)
}

func modelExpr1405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1406, modelExpr1408, modelExpr1409)
}

func modelExpr1415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "findings", modelExpr1415)
}

func modelExpr1419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "violationEstablished", modelExpr1419)
}

func modelExpr1421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "allChecksSucceeded", modelExpr1421)
}

func modelExpr1417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1418, modelExpr1420)
}

func modelExpr1422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr1424)
}

func modelExpr1416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1417, modelExpr1422, modelExpr1423)
}

func modelExpr1402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC14Validation::ValidationReply", []modelvalue.Binding{{Name: "contents", Expr: modelExpr1403}, {Name: "status", Expr: modelExpr1405}, {Name: "findings", Expr: modelExpr1414}, {Name: "blocker", Expr: modelExpr1416}}, []modelvalue.Binding{})
}

func modelExpr1427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1427)
}

func modelExpr1425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1426)
}

func modelExpr1430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "evidence")
}

func modelExpr1429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "gaps", modelExpr1430)
}

func modelExpr1428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1429)
}

func modelExpr1432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1434)
}

func modelExpr1431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<=", modelExpr1432, modelExpr1433)
}

func modelExpr1436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1438)
}

func modelExpr1435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "<", modelExpr1436, modelExpr1437)
}

func modelExpr1440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "clarification", modelExpr1440)
}

func modelExpr1441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examination")
}

func modelExpr1442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "presentations")
}

func modelExpr1446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitExactDraft")
}

func modelExpr1445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1446)
}

func modelExpr1443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1444, modelExpr1445)
}

func modelExpr1448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "examine")
}

func modelExpr1447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "evidence", modelExpr1448)
}

func modelExpr1450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "+", modelExpr1450, modelExpr1451)
}

func modelExpr1453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submissions")
}

func modelExpr1454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "position")
}

func modelExpr1452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1453, modelExpr1454)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC01Simulation::ExecuteSimulation\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}], \"finals\": [2], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::ExecuteSimulation\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue\"}}, {\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue\"}}]}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"accepted\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::accepted\"}, {\"name\": \"blocked\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::blocked\"}, {\"name\": \"completed\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::completed\"}, {\"name\": \"disposition\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::disposition\"}, {\"name\": \"expectedBehaviourObserved\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::expectedBehaviourObserved\"}, {\"name\": \"failed\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::failed\"}, {\"name\": \"observedRevision\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::observedRevision\"}, {\"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::requested\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::targetRevision\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::timedOut\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::timedOut\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::unavailable\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::unavailable\"}], \"writes\": [{\"name\": \"outcome\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::outcome\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::reason\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runScenario\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"]}], \"scope\": \"SysengUC01Simulation::ExecuteSimulation\"}, \"SysengUC01Simulation::RunEarlySimulation\": {\"attributes\": [{\"name\": \"requester\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 3, \"target\": 5}, {\"source\": 4, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation___4014_pguard\"}, \"source\": 5, \"target\": 0}, {\"else\": true, \"source\": 5, \"target\": 2}], \"finals\": [2], \"initial\": 4, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::RunEarlySimulation\", \"nodes\": [{\"features\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::currentRevision\"}, {\"name\": \"scenario\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::scenario\"}], \"writes\": [{\"local\": true, \"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::requested\"}, {\"name\": \"runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::targetRevision\"}]}, \"id\": 0, \"kind\": \"action usage\", \"name\": \"executeRequestedSimulation\", \"performs\": [\"SysengUC01Simulation::ExecuteSimulation\"], \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executeRequestedSimulation\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}], \"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"reportScenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"clearPrevious\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"engineer\", \"symbol\": \"SysengUC01Drafts::UC01Actor::engineer\"}, {\"name\": \"requester\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::requester\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"requestRoute\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requester\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"currentRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"earlyEvidence\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue\"}}], \"scope\": \"SysengUC01Simulation::RunEarlySimulation\"}, \"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC06Context::BuildContext\": {\"attributes\": [{\"name\": \"symptoms\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Context::BuildContext\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__compareSymptoms___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"supported\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\", \"types\": [\"SysengUC06Evidence::SymptomRelation\"]}], \"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"expected\"}, {\"name\": \"observation\"}, {\"name\": \"outcomes\"}, {\"name\": \"relation\"}, {\"name\": \"relations\"}, {\"name\": \"symptoms\", \"symbol\": \"SysengUC06Context::BuildContext::symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"compareSymptoms\", \"scope\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext::reply\", \"value\": {\"id\": \"SysengUC06Context__BuildContext__reply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"actions\"}, {\"name\": \"compareSymptoms\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC06Context::BuildContext::evidence\"}, {\"name\": \"functions\"}, {\"name\": \"gaps\"}, {\"name\": \"outcomes\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}, {\"local\": true, \"name\": \"supported\", \"symbol\": \"SysengUC06Context::BuildContext::compareSymptoms::supported\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Context::BuildContext::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC06Context::BuildContext::reply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"in\", \"name\": \"symptoms\", \"optional\": true, \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"scope\": \"SysengUC06Context::BuildContext\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Context::BuildContext\"}, \"SysengUC06Selection::ResolveFeature\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___409_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4017_pguard\"}, \"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC06Selection__ResolveFeature___4018_pguard\"}, \"source\": 5, \"target\": 8}, {\"else\": true, \"source\": 5, \"target\": 10}, {\"source\": 6, \"target\": 7}, {\"source\": 8, \"target\": 9}, {\"source\": 10, \"target\": 11}], \"finals\": [3, 7, 9, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Selection::ResolveFeature\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"presence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportMissing___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"reportMissing\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportMissing\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Selection::ResolveFeature::features\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC06Selection::ResolveFeature::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportUnmatched___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reportUnmatched\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportUnmatched\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__reportAmbiguous___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Selection::ResolveFeature::clarification\"}]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"reportAmbiguous\", \"scope\": \"SysengUC06Selection::ResolveFeature::reportAmbiguous\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"selected\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\", \"value\": {\"id\": \"SysengUC06Selection__ResolveFeature__selectFeature___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC06Selection::ResolveFeature::matches\"}], \"writes\": [{\"name\": \"selected\", \"symbol\": \"SysengUC06Selection::ResolveFeature::selected\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"selectFeature\", \"scope\": \"SysengUC06Selection::ResolveFeature::selectFeature\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"selected\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Selection::ResolveFeature\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC06Selection::ResolveFeature\"}, \"SysengUC06Workflow::InvestigateFeatureWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow___4010_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__resolve__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"selection\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::features\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC06Selection::ResolveFeature\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"footprint\": {\"reads\": [{\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolved\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnClarification___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::clarification\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnClarification\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__evidence_pvalue\"}}, {\"direction\": \"in\", \"name\": \"symptoms\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__collectContext__symptoms_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::request\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::resolve\"}, {\"name\": \"selected\"}, {\"name\": \"symptoms\"}], \"writes\": [{\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::evidence\"}, {\"local\": true, \"name\": \"symptoms\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext::symptoms\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"collectContext\", \"performs\": [\"SysengUC06Context::BuildContext\"], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\", \"value\": {\"id\": \"SysengUC06Workflow__InvestigateFeatureWorkflow__returnContext___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"collectContext\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::collectContext\"}, {\"name\": \"context\"}], \"writes\": [{\"name\": \"context\", \"symbol\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::context\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnContext\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow::returnContext\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"]}, {\"direction\": \"in\", \"name\": \"features\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}], \"scope\": \"SysengUC06Workflow::InvestigateFeatureWorkflow\"}, \"SysengUC09ResolvedTrace::AssessResolvedTrace\": {\"attributes\": [{\"name\": \"established\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace___4010_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"established\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__qualifyLinks___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"evidence\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::evidence\"}], \"writes\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"qualifyLinks\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::qualifyLinks\"}, {\"footprint\": {\"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"linkResult\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__presentCounterparts___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"established\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::established\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"presentCounterparts\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::presentCounterparts\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\", \"value\": {\"id\": \"SysengUC09ResolvedTrace__AssessResolvedTrace__reportGap___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"endpoint\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::endpoint\"}, {\"name\": \"knownOutside\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reply\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"reportGap\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace::reportGap\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09ResolvedTrace::AssessResolvedTrace\"}, \"SysengUC09Workflow::TraceSelectionWorkflow\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"endpoint\"}, {\"name\": \"endpoints\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::endpoints\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resolution\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__requestClarification___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"selection\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::selection\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"requestClarification\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::requestClarification\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"endpoint\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__endpoint_pvalue\"}}, {\"direction\": \"in\", \"name\": \"evidence\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__assess__evidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::candidates\"}, {\"name\": \"matches\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::matches\"}], \"writes\": [{\"local\": true, \"name\": \"endpoint\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::endpoint\"}, {\"local\": true, \"name\": \"evidence\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess::evidence\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC09ResolvedTrace::AssessResolvedTrace\"], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\", \"value\": {\"id\": \"SysengUC09Workflow__TraceSelectionWorkflow__present___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::assess\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC09Workflow::TraceSelectionWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"present\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow::present\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"endpoints\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"direction\": \"in\", \"name\": \"candidates\", \"optional\": true, \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"scope\": \"SysengUC09Workflow::TraceSelectionWorkflow\"}, \"SysengUC11Workflow::SelectTestsForChange\": {\"attributes\": [{\"name\": \"changedPaths\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyUpdates\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"establishedEmptyRuns\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"updatesIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"runsIncomplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"name\": \"resolved\", \"optional\": true, \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 4, \"target\": 5}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC11Workflow::SelectTestsForChange\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"resolved\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedPaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__resolvePaths___401_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"changedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::changedPaths\"}, {\"name\": \"path\"}, {\"name\": \"paths\"}, {\"name\": \"record\"}, {\"name\": \"repositoryState\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::repositoryState\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unavailableReason\"}], \"writes\": [{\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolvePaths\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::resolvePaths\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToUpdate\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"updateEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessUpdates___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"updateGaps\"}, {\"name\": \"updateLinks\"}, {\"name\": \"updateLinks\"}], \"writes\": [{\"name\": \"establishedEmptyUpdates\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyUpdates\"}, {\"name\": \"testsToUpdate\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToUpdate\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUpdates\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessUpdates\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"testsToRun\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runEvidenceGaps\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"establishedEmptyRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__assessRuns___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"path\"}, {\"name\": \"record\"}, {\"name\": \"resolved\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::resolved\"}, {\"name\": \"runGaps\"}, {\"name\": \"runLinks\"}, {\"name\": \"runLinks\"}], \"writes\": [{\"name\": \"establishedEmptyRuns\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::establishedEmptyRuns\"}, {\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"testsToRun\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::testsToRun\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"assessRuns\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::assessRuns\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\", \"value\": {\"id\": \"SysengUC11Workflow__SelectTestsForChange__returnSelections___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"runEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runEvidenceGaps\"}, {\"name\": \"unresolvedPaths\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updateEvidenceGaps\"}], \"writes\": [{\"name\": \"runsIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::runsIncomplete\"}, {\"name\": \"updatesIncomplete\", \"symbol\": \"SysengUC11Workflow::SelectTestsForChange::updatesIncomplete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnSelections\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange::returnSelections\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"testsToUpdate\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"testsToRun\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::SelectedTest\"]}, {\"direction\": \"out\", \"name\": \"unresolvedPaths\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::ResolutionGap\"]}, {\"direction\": \"out\", \"name\": \"updateEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"runEvidenceGaps\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"SysengUC11Evidence::PathTestEvidence\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyUpdates\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"establishedEmptyRuns\", \"optional\": true, \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"updatesIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"runsIncomplete\", \"scope\": \"SysengUC11Workflow::SelectTestsForChange\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC11Workflow::SelectTestsForChange\"}, \"SysengUC12Assessment::AssessDependencies\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"reached\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"downstream\", \"optional\": true, \"types\": [\"SysengUC12Evidence::ImpactPath\"]}, {\"name\": \"unresolvedRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC12Assessment__AssessDependencies___4013_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Assessment::AssessDependencies\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reached\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"downstream\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"unresolvedRelations\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__traceDependencies___402_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"affected\"}, {\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"edge\"}, {\"name\": \"effect\"}, {\"name\": \"key\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::live\"}, {\"name\": \"origin\"}, {\"name\": \"p\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"relationIds\"}], \"writes\": [{\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"reached\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::reached\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"traceDependencies\", \"scope\": \"SysengUC12Assessment::AssessDependencies::traceDependencies\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"resultRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnPartial___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}, {\"name\": \"unresolvedRelations\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedRelations\"}, {\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::unresolvedTargets\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnPartial\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnPartial\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\", \"value\": {\"id\": \"SysengUC12Assessment__AssessDependencies__returnComplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::direct\"}, {\"name\": \"downstream\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::downstream\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Assessment::AssessDependencies::report\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC12Assessment::AssessDependencies::returnComplete\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Assessment::AssessDependencies\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Assessment::AssessDependencies\"}, \"SysengUC12Resolution::ResolveImpactInputs\": {\"attributes\": [{\"name\": \"direct\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"unresolvedTargets\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"known\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Resolution::ResolveImpactInputs\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"known\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"live\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__bindSubmittedEvidence___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"edge\"}, {\"name\": \"elements\"}, {\"name\": \"evidencedElements\"}, {\"name\": \"identity\"}, {\"name\": \"relations\"}, {\"name\": \"relations\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::repository\"}, {\"name\": \"superseded\"}], \"writes\": [{\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"live\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::live\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"bindSubmittedEvidence\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::bindSubmittedEvidence\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__resolveChange___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"resolveChange\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::resolveChange\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"direct\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\", \"value\": {\"id\": \"SysengUC12Resolution__ResolveImpactInputs__establishDirectEffects___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::change\"}, {\"name\": \"key\"}, {\"name\": \"known\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::known\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"direct\", \"symbol\": \"SysengUC12Resolution::ResolveImpactInputs::direct\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"establishDirectEffects\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs::establishDirectEffects\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"direct\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"unresolvedTargets\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"live\", \"optional\": true, \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"]}], \"scope\": \"SysengUC12Resolution::ResolveImpactInputs\"}, \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"directKeys\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targetsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"relationsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"effects\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessNodes\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessRelations\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"partial\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC12VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"directKeys\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"targetsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"relationsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"effects\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessNodes\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"partial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC12VerificationExecutionCases::CheckChangeImpactAndDependencyPaths\"}, \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__exercise__submittedChange_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"directKeys\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targetsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"relationsMissing\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"effects\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessNodes\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___404_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"witnessRelations\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___405_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"partial\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___406_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__endScope___407_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC12VerificationExecution::ExerciseWorkflow::endScope\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC12VerificationExecution::VerificationExample\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"directKeys\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"targetsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"relationsMissing\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"effects\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessNodes\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"witnessRelations\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"partial\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC12VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC12VerificationExecutionCases::CheckImpactGapsAndRetention\"}, \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__repository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"change\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__resolve__change_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedChange\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedChange\"}, {\"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::submittedRepository\"}], \"writes\": [{\"local\": true, \"name\": \"change\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::change\"}, {\"local\": true, \"name\": \"repository\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve::repository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC12Resolution::ResolveImpactInputs\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"direct\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__direct_pvalue\"}}, {\"direction\": \"in\", \"name\": \"unresolvedTargets\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__unresolvedTargets_pvalue\"}}, {\"direction\": \"in\", \"name\": \"live\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\", \"types\": [\"SysengUC12Evidence::ImpactRelation\"], \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__assess__live_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"direct\"}, {\"name\": \"live\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::resolve\"}, {\"name\": \"unresolvedTargets\"}], \"writes\": [{\"local\": true, \"name\": \"direct\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::direct\"}, {\"local\": true, \"name\": \"live\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::live\"}, {\"local\": true, \"name\": \"unresolvedTargets\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess::unresolvedTargets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assess\", \"performs\": [\"SysengUC12Assessment::AssessDependencies\"], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\", \"value\": {\"id\": \"SysengUC12Workflow__AssessCodeChangeImpactWorkflow__reply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assess\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::assess\"}, {\"name\": \"report\"}], \"writes\": [{\"name\": \"report\", \"symbol\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::report\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow::reply\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"direction\": \"out\", \"name\": \"report\", \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"scope\": \"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"}, \"SysengUC13Resolution::ResolveEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"candidates\", \"optional\": true, \"types\": [\"SysengUC13Evidence::EditEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Resolution::ResolveEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"candidates\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__matchRoles___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::repositoryEvidence\"}, {\"name\": \"requiredRoles\"}], \"writes\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"matchRoles\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::matchRoles\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\", \"value\": {\"id\": \"SysengUC13Resolution__ResolveEditTargets__assessUniqueness___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidates\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::candidates\"}, {\"name\": \"e\"}, {\"name\": \"editRole\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::intent\"}, {\"name\": \"openQuestions\"}, {\"name\": \"other\"}, {\"name\": \"requiredRoles\"}, {\"name\": \"role\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Resolution::ResolveEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"assessUniqueness\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets::assessUniqueness\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Resolution::ResolveEditTargets\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC13Resolution::ResolveEditTargets\"}, \"SysengUC13Workflow::LocateEditTargets\": {\"attributes\": [{\"name\": \"gaps\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"complete\", \"types\": [\"ScalarValues::Boolean\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC13Workflow__LocateEditTargets___4013_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}], \"finals\": [5, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC13Workflow::LocateEditTargets\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"intent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__intent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"repositoryEvidence\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__resolve__repositoryEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedEvidence\"}, {\"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::submittedIntent\"}], \"writes\": [{\"local\": true, \"name\": \"intent\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::intent\"}, {\"local\": true, \"name\": \"repositoryEvidence\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve::repositoryEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"resolve\", \"performs\": [\"SysengUC13Resolution::ResolveEditTargets\"], \"scope\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"targets\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__prepareReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"gaps\"}, {\"name\": \"resolve\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::resolve\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}, {\"name\": \"targets\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::targets\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"prepareReply\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::prepareReply\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::gaps\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"route\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnComplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"returnComplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnComplete\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\", \"value\": {\"id\": \"SysengUC13Workflow__LocateEditTargets__returnIncomplete___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"complete\", \"symbol\": \"SysengUC13Workflow::LocateEditTargets::complete\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnIncomplete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets::returnIncomplete\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"targets\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"direction\": \"out\", \"name\": \"gaps\", \"optional\": true, \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"complete\", \"scope\": \"SysengUC13Workflow::LocateEditTargets\", \"types\": [\"ScalarValues::Boolean\"]}], \"scope\": \"SysengUC13Workflow::LocateEditTargets\"}, \"SysengUC14Examination::ExamineSources\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"guard\": {\"id\": \"SysengUC14Examination__ExamineSources___407_pguard\"}, \"source\": 1, \"target\": 2}, {\"else\": true, \"source\": 1, \"target\": 4}, {\"source\": 2, \"target\": 3}, {\"source\": 4, \"target\": 5}], \"finals\": [3, 5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Examination::ExamineSources\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}]}, \"id\": 1, \"kind\": \"decision\", \"name\": \"admission\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__examineScopedSources___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Examination::ExamineSources::evidence\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examineScopedSources\", \"scope\": \"SysengUC14Examination::ExamineSources::examineScopedSources\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1208+132\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___400___400___400_pvalue\"}}]}}, {\"condition\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401_pcondition\"}, \"kind\": \"if\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\", \"then\": {\"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"statements\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"model/behaviour/workflows/UC14/UC14_examination.sysml#1379+129\", \"value\": {\"id\": \"SysengUC14Examination__ExamineSources__reportBlocked___401___400___400_pvalue\"}}]}}], \"footprint\": {\"reads\": [{\"name\": \"accessible\", \"symbol\": \"SysengUC14Examination::Examination::accessible\"}, {\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}, {\"name\": \"clearScope\", \"symbol\": \"SysengUC14Examination::Examination::clearScope\"}, {\"name\": \"request\", \"symbol\": \"SysengUC14Examination::ExamineSources::request\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Examination::ExamineSources::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"reportBlocked\", \"scope\": \"SysengUC14Examination::ExamineSources::reportBlocked\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Examination::ExamineSources\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC14Examination::ExamineSources\"}, \"SysengUC14Validation::ValidateSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Validation::ValidateSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkSubmittedContents\", \"scope\": \"SysengUC14Validation::ValidateSubmission::checkSubmittedContents\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\", \"value\": {\"id\": \"SysengUC14Validation__ValidateSubmission__returnValidationToAgent___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"allChecksSucceeded\", \"symbol\": \"SysengUC14Validation::Submission::allChecksSucceeded\"}, {\"name\": \"blocker\", \"symbol\": \"SysengUC14Validation::Submission::blocker\"}, {\"name\": \"contents\", \"symbol\": \"SysengUC14Validation::Submission::contents\"}, {\"name\": \"findings\", \"symbol\": \"SysengUC14Validation::Submission::findings\"}, {\"name\": \"submission\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::submission\"}, {\"name\": \"violationEstablished\", \"symbol\": \"SysengUC14Validation::Submission::violationEstablished\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC14Validation::ValidateSubmission::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"returnValidationToAgent\", \"scope\": \"SysengUC14Validation::ValidateSubmission::returnValidationToAgent\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC14Validation::ValidateSubmission\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Validation::ValidateSubmission\"}, \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\": {\"attributes\": [{\"name\": \"clarification\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"position\", \"types\": [\"ScalarValues::Integer\"], \"unit\": \"1\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__position_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4014_pguard\"}, \"source\": 3, \"target\": 4}, {\"else\": true, \"source\": 3, \"target\": 6}, {\"source\": 4, \"target\": 5}, {\"source\": 6, \"target\": 7}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4022_pguard\"}, \"source\": 7, \"target\": 8}, {\"else\": true, \"source\": 7, \"target\": 9}, {\"source\": 8, \"target\": 10}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4031_pguard\"}, \"source\": 11, \"target\": 12}, {\"else\": true, \"source\": 11, \"target\": 5}, {\"source\": 12, \"target\": 13}, {\"source\": 13, \"target\": 14}, {\"guard\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow___4038_pguard\"}, \"source\": 14, \"target\": 15}, {\"else\": true, \"source\": 14, \"target\": 5}, {\"source\": 15, \"target\": 10}], \"finals\": [5], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"requestScopedEvidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::requestScopedEvidence\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__examine__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"examination\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examination\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine::request\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"examine\", \"performs\": [\"SysengUC14Examination::ExamineSources\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}]}, \"id\": 3, \"kind\": \"decision\", \"name\": \"evidenceRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__askEngineerForInformation___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::clarification\"}]}, \"id\": 4, \"kind\": \"action usage\", \"name\": \"askEngineerForInformation\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::askEngineerForInformation\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"evidence\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__returnEvidenceToAgent___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"evidence\"}, {\"name\": \"examine\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::examine\"}], \"writes\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnEvidenceToAgent\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::returnEvidenceToAgent\"}, {\"footprint\": {\"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::evidence\"}, {\"name\": \"gaps\"}]}, \"id\": 7, \"kind\": \"decision\", \"name\": \"drafting\"}, {\"footprint\": {\"control\": [10]}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"draftWithExplicitGaps\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftWithExplicitGaps\"}, {\"footprint\": {\"control\": [10]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"draftSupportedModel\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::draftSupportedModel\"}, {\"footprint\": {\"control\": [10]}, \"id\": 10, \"kind\": \"merge\", \"name\": \"draftReady\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 11, \"kind\": \"decision\", \"name\": \"submissionAvailable\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submission\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__submitExactDraft__submission_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"submission\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft::submission\"}]}, \"id\": 12, \"kind\": \"action usage\", \"name\": \"submitExactDraft\", \"performs\": [\"SysengUC14Validation::ValidateSubmission\"], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"presentations\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__presentDraftEvidenceGapsAndStatus___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}, {\"name\": \"reply\"}, {\"name\": \"submitExactDraft\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submitExactDraft\"}], \"writes\": [{\"name\": \"presentations\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentations\"}]}, \"id\": 13, \"kind\": \"action usage\", \"name\": \"presentDraftEvidenceGapsAndStatus\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::presentDraftEvidenceGapsAndStatus\"}, {\"footprint\": {\"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::submissions\"}]}, \"id\": 14, \"kind\": \"decision\", \"name\": \"review\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"position\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\", \"value\": {\"id\": \"SysengUC14Workflow__ModelExistingCodebaseWorkflow__reviseFromCorrections___400_pvalue\"}}], \"footprint\": {\"control\": [10], \"reads\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}], \"writes\": [{\"name\": \"position\", \"symbol\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::position\"}]}, \"id\": 15, \"kind\": \"action usage\", \"name\": \"reviseFromCorrections\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow::reviseFromCorrections\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"in\", \"name\": \"submissions\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::Submission\"]}, {\"direction\": \"out\", \"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Examination::Examination\"]}, {\"direction\": \"out\", \"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"presentations\", \"optional\": true, \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\", \"types\": [\"SysengUC14Validation::ValidationReply\"]}], \"scope\": \"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\": {\"attributes\": [{\"name\": \"repository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"]}, {\"name\": \"change\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"]}, {\"name\": \"retained\", \"optional\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"types\": [\"SysengUC12Assessment::ImpactReport\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::changeImpactInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedRepository\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::RepositoryEvidence\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedRepository_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedChange\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\", \"types\": [\"SysengUC12Evidence::SubmittedChange\"], \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__run__submittedChange_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"change\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::change\"}, {\"name\": \"repository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::repository\"}], \"writes\": [{\"local\": true, \"name\": \"submittedChange\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedChange\"}, {\"local\": true, \"name\": \"submittedRepository\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run::submittedRepository\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC12Workflow::AssessCodeChangeImpactWorkflow\"], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retained\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC12Lifecycle__UC12InvocationLifecycle__assessing___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"report\"}, {\"name\": \"run\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::run\"}], \"writes\": [{\"name\": \"retained\", \"symbol\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::retained\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"assessing\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::assessing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::completeReported\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"partialReported\", \"scope\": \"SysengUC12Lifecycle::UC12InvocationLifecycle::partialReported\"}]}, \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::ModellingInvocation\"]}, {\"name\": \"result\", \"optional\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"types\": [\"SysengUC14Lifecycle::CompletedRun\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC14Lifecycle::ModellingInvocation\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::block\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block_pguard\"}, \"name\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 3, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__block___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::returnEvidence\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence_pguard\"}, \"name\": \"returnEvidence\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 4, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__returnEvidence___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}, {\"bodyScope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::deliver\", \"guard\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver_pguard\"}, \"name\": \"deliver\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle\", \"source\": 2, \"target\": 5, \"trigger\": {\"condition\": {\"text\": \"result->notEmpty()\"}, \"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__deliver___40trigger___400_pvalue_pa0\", \"kind\": \"change\"}}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::codebaseModellingInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"ready\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::ready\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"examination\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Examination::Examination\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__examination_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submissions\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\", \"types\": [\"SysengUC14Validation::Submission\"], \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__run__submissions_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::currentRequest\"}, {\"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::examination\"}, {\"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::ModellingInvocation::submissions\"}], \"writes\": [{\"local\": true, \"name\": \"examination\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::examination\"}, {\"local\": true, \"name\": \"submissions\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run::submissions\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC14Workflow::ModelExistingCodebaseWorkflow\"], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"result\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\", \"value\": {\"id\": \"SysengUC14Lifecycle__UC14InvocationLifecycle__running___400__execute__captureOutputs___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"clarification\"}, {\"name\": \"evidence\"}, {\"name\": \"presentations\"}, {\"name\": \"run\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::run\"}], \"writes\": [{\"name\": \"result\", \"symbol\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::result\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"captureOutputs\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute::captureOutputs\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}, \"own\": true, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running::execute\"}], \"name\": \"execute\", \"nodes\": [\"run\", \"captureOutputs\"], \"owner\": 2, \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"running\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::running\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::blocked\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"evidenceReturned\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::evidenceReturned\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"reviewDelivered\", \"scope\": \"SysengUC14Lifecycle::UC14InvocationLifecycle::reviewDelivered\"}]}, \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\": {\"attributes\": [{\"name\": \"intent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditIntent\"]}, {\"name\": \"evidence\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Evidence::EditEvidence\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"types\": [\"SysengUC13Lifecycle::EditTargetReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::exact\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__exact_pguard\"}, \"name\": \"exact\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC13Lifecycle::EditTargetInvocation::partial\", \"guard\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::editTargetInvocation::lifecycle\"}, {\"do\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedIntent\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditIntent\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedIntent_pvalue\"}}, {\"direction\": \"in\", \"name\": \"submittedEvidence\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\", \"types\": [\"SysengUC13Evidence::EditEvidence\"], \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__run__submittedEvidence_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"evidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evidence\"}, {\"name\": \"intent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::intent\"}], \"writes\": [{\"local\": true, \"name\": \"submittedEvidence\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedEvidence\"}, {\"local\": true, \"name\": \"submittedIntent\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run::submittedIntent\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC13Workflow::LocateEditTargets\"], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC13Lifecycle__EditTargetInvocation__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"complete\"}, {\"name\": \"gaps\"}, {\"name\": \"run\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::run\"}, {\"name\": \"targets\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC13Lifecycle::EditTargetInvocation::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"completeReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::completeReply\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"incompleteReply\", \"scope\": \"SysengUC13Lifecycle::EditTargetInvocation::incompleteReply\"}]}, \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"acceptedSubmission\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Lifecycle::InvestigationSubmission\"]}, {\"name\": \"context\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"SysengUC06Evidence::InvestigationContext\"]}, {\"name\": \"clarification\", \"optional\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"acceptedSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__dispatch___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch::\"}], \"owner\": 1, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::dispatch\"}], \"name\": \"dispatch\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"submission\", \"signalType\": \"SysengUC06Lifecycle::InvestigationSubmission\"}}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarify\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__clarify_pguard\"}, \"name\": \"clarify\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::deliverContext\", \"guard\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__deliverContext_pguard\"}, \"name\": \"deliverContext\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::investigationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::InvestigationRequest\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__request_pvalue\"}}, {\"direction\": \"in\", \"name\": \"features\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\", \"types\": [\"SysengUC06Evidence::FeatureEvidence\"], \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__run__features_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"acceptedSubmission\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::acceptedSubmission\"}, {\"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::features\"}, {\"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationSubmission::request\"}], \"writes\": [{\"local\": true, \"name\": \"features\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::features\"}, {\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC06Workflow::InvestigateFeatureWorkflow\"], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"context\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"clarification\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC06Lifecycle__InvestigationInvocationLifecycle__investigating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"clarification\"}, {\"name\": \"context\"}, {\"name\": \"run\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::run\"}], \"writes\": [{\"name\": \"clarification\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarification\"}, {\"name\": \"context\", \"symbol\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::context\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"investigating\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::investigating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"clarificationReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::clarificationReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"contextReturned\", \"scope\": \"SysengUC06Lifecycle::InvestigationInvocationLifecycle::contextReturned\"}]}, \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"]}, {\"name\": \"submittedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"types\": [\"SysengUC11Reply::SelectionReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::complete\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__complete_pguard\"}, \"name\": \"complete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::partial\", \"guard\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__partial_pguard\"}, \"name\": \"partial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::testSelectionInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"repositoryState\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC11Evidence::ChangeEvidence\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__repositoryState_pvalue\"}}, {\"direction\": \"in\", \"name\": \"changedPaths\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__run__changedPaths_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedPaths\"}, {\"name\": \"submittedState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::submittedState\"}], \"writes\": [{\"local\": true, \"name\": \"changedPaths\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::changedPaths\"}, {\"local\": true, \"name\": \"repositoryState\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run::repositoryState\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC11Workflow::SelectTestsForChange\"], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC11Lifecycle__UC11InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"establishedEmptyRuns\"}, {\"name\": \"establishedEmptyUpdates\"}, {\"name\": \"run\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"runEvidenceGaps\"}, {\"name\": \"runsIncomplete\"}, {\"name\": \"testsToRun\"}, {\"name\": \"testsToUpdate\"}, {\"name\": \"unresolvedPaths\"}, {\"name\": \"updateEvidenceGaps\"}, {\"name\": \"updatesIncomplete\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"returnedComplete\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedComplete\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"returnedPartial\", \"scope\": \"SysengUC11Lifecycle::UC11InvocationLifecycle::returnedPartial\"}]}, \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submittedSelection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"submittedEndpoints\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"]}, {\"name\": \"submittedCandidates\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"]}, {\"name\": \"retainedReply\", \"optional\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"types\": [\"SysengUC09TraceEvidence::TraceReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answer\", \"guard\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__answer_pguard\"}, \"name\": \"answer\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle\", \"source\": 1, \"target\": 2}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengCodeEvidence::CodeEvidence::traceInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__selection_pvalue\"}}, {\"direction\": \"in\", \"name\": \"endpoints\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::TraceEndpoint\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__endpoints_pvalue\"}}, {\"direction\": \"in\", \"name\": \"candidates\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\", \"types\": [\"SysengUC09TraceEvidence::RealisationEvidence\"], \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__runTrace__candidates_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submittedCandidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedCandidates\"}, {\"name\": \"submittedEndpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedEndpoints\"}, {\"name\": \"submittedSelection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::submittedSelection\"}], \"writes\": [{\"local\": true, \"name\": \"candidates\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::candidates\"}, {\"local\": true, \"name\": \"endpoints\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::endpoints\"}, {\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace::selection\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runTrace\", \"performs\": [\"SysengUC09Workflow::TraceSelectionWorkflow\"], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"retainedReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC09Lifecycle__UC09InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"runTrace\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::runTrace\"}], \"writes\": [{\"name\": \"retainedReply\", \"symbol\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::retainedReply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"runTrace\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::evaluating\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"answered\", \"scope\": \"SysengUC09Lifecycle::UC09InvocationLifecycle::answered\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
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
