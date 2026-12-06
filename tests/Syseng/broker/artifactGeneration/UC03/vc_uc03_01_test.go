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
	"Stage9UC03Fixtures__comparisonAmbiguous_pvalue":                                                                         modelExpr0,
	"Stage9UC03Fixtures__comparisonCombinedGaps_pvalue":                                                                      modelExpr56,
	"Stage9UC03Fixtures__comparisonCorrectedModel_pvalue":                                                                    modelExpr94,
	"Stage9UC03Fixtures__comparisonCorrectedSelection_pvalue":                                                                modelExpr150,
	"Stage9UC03Fixtures__comparisonGapRetry_pvalue":                                                                          modelExpr206,
	"Stage9UC03Fixtures__comparisonMissingDependencies_pvalue":                                                               modelExpr247,
	"Stage9UC03Fixtures__comparisonMissingFolders_pvalue":                                                                    modelExpr283,
	"Stage9UC03Fixtures__comparisonMissingInterfaces_pvalue":                                                                 modelExpr319,
	"Stage9UC03Fixtures__comparisonMissingModules_pvalue":                                                                    modelExpr355,
	"Stage9UC03Fixtures__comparisonMissingParts_pvalue":                                                                      modelExpr391,
	"Stage9UC03Fixtures__comparisonModelRetry_pvalue":                                                                        modelExpr427,
	"Stage9UC03Fixtures__comparisonNewGap_pvalue":                                                                            modelExpr209,
	"Stage9UC03Fixtures__comparisonSelectionRetry_pvalue":                                                                    modelExpr430,
	"Stage9UC03Fixtures__comparisonUnmatched_pvalue":                                                                         modelExpr432,
	"Stage9UC03Fixtures__comparisonUnreadable_pvalue":                                                                        modelExpr487,
	"Stage9UC03Fixtures__setupAmbiguous_pvalue":                                                                              modelExpr523,
	"Stage9UC03Fixtures__setupCombinedGaps_pvalue":                                                                           modelExpr579,
	"Stage9UC03Fixtures__setupCorrectedModel_pvalue":                                                                         modelExpr617,
	"Stage9UC03Fixtures__setupCorrectedSelection_pvalue":                                                                     modelExpr673,
	"Stage9UC03Fixtures__setupGapRetry_pvalue":                                                                               modelExpr729,
	"Stage9UC03Fixtures__setupMissingDependencies_pvalue":                                                                    modelExpr770,
	"Stage9UC03Fixtures__setupMissingFolders_pvalue":                                                                         modelExpr806,
	"Stage9UC03Fixtures__setupMissingInterfaces_pvalue":                                                                      modelExpr842,
	"Stage9UC03Fixtures__setupMissingModules_pvalue":                                                                         modelExpr878,
	"Stage9UC03Fixtures__setupMissingParts_pvalue":                                                                           modelExpr914,
	"Stage9UC03Fixtures__setupModelRetry_pvalue":                                                                             modelExpr950,
	"Stage9UC03Fixtures__setupNewGap_pvalue":                                                                                 modelExpr732,
	"Stage9UC03Fixtures__setupSelectionRetry_pvalue":                                                                         modelExpr953,
	"Stage9UC03Fixtures__setupUnmatched_pvalue":                                                                              modelExpr955,
	"Stage9UC03Fixtures__setupUnreadable_pvalue":                                                                             modelExpr1010,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue":                                                      modelExpr1046,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0":                                     modelExpr1050,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue":                                          modelExpr1051,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0":                                     modelExpr1052,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue":                                          modelExpr1053,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0":                         modelExpr1054,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue":                              modelExpr1055,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0":                         modelExpr1056,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue":                              modelExpr1057,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0":             modelExpr1058,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue":                  modelExpr1059,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0":             modelExpr1060,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue":                  modelExpr1061,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0": modelExpr1062,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue":      modelExpr1063,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0": modelExpr1064,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue":      modelExpr1065,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition":              modelExpr1066,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition":                          modelExpr1074,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition":                                      modelExpr1078,
	"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition":                                                  modelExpr1082,
	"SysengUC01Simulation__RunEarlySimulation___4014_pguard":                                                                 modelExpr1104,
	"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue":                                                   modelExpr1107,
	"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue":                                                         modelExpr1108,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue":                                 modelExpr1109,
	"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue":                            modelExpr1110,
	"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue":                                                  modelExpr1111,
	"SysengUC01Simulation__RunEarlySimulation__requester_pvalue":                                                             modelExpr1113,
	"SysengUC03Admission__IdentifyComponent___4011_pguard":                                                                   modelExpr1114,
	"SysengUC03Admission__IdentifyComponent___4019_pguard":                                                                   modelExpr1116,
	"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue":                                                   modelExpr1120,
	"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue":                                                   modelExpr1123,
	"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue":                                                  modelExpr1131,
	"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue":                                                  modelExpr1135,
	"SysengUC03Assessment__AssessComponent___4011_pguard":                                                                    modelExpr1143,
	"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue":                                                   modelExpr1145,
	"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue":                                                   modelExpr1178,
	"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue":                                                    modelExpr1182,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard":                                                   modelExpr1199,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr1204,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue":                     modelExpr1206,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue":                      modelExpr1208,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue":                       modelExpr1210,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue":                     modelExpr1212,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue":                                                modelExpr1214,
	"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard":                                                           modelExpr1215,
	"SysengUC03VerificationExecution__ExerciseWorkflow__capture___400_pvalue":                                                modelExpr1220,
	"SysengUC03VerificationExecution__ExerciseWorkflow__capture___401_pvalue":                                                modelExpr1222,
	"SysengUC03VerificationExecution__ExerciseWorkflow__capture___402_pvalue":                                                modelExpr1224,
	"SysengUC03VerificationExecution__ExerciseWorkflow__capture___403_pvalue":                                                modelExpr1226,
	"SysengUC03VerificationExecution__ExerciseWorkflow__capture___404_pvalue":                                                modelExpr1228,
	"SysengUC03VerificationExecution__ExerciseWorkflow__observe__example_pvalue":                                             modelExpr1229,
	"SysengUC03VerificationExecution__ExerciseWorkflow__verdict_pvalue":                                                      modelExpr1230,
	"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue":                                            modelExpr1318,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue":                                     modelExpr1400,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue":                                      modelExpr1402,
	"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue":                                    modelExpr1404,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__firstSubmission__example_pvalue":                              modelExpr1406,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___400_pvalue":                                          modelExpr1408,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___401_pvalue":                                          modelExpr1410,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___402_pvalue":                                          modelExpr1412,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__secondSubmission__example_pvalue":                             modelExpr1417,
	"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__verdict_pvalue":                                               modelExpr1419,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard":                                                   modelExpr1440,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue":                             modelExpr1443,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue":                               modelExpr1445,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue":                                     modelExpr1446,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue":                                modelExpr1447,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue":                                             modelExpr1448,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue":                                             modelExpr1450,
	"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue":                                     modelExpr1452,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard":                                                   modelExpr1454,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue":                      modelExpr1459,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue":                      modelExpr1461,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue":                         modelExpr1463,
	"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard":                                                           modelExpr1464,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard":                                                   modelExpr1469,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard":                                                    modelExpr1472,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue":                                    modelExpr1475,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue":                               modelExpr1486,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue":                                 modelExpr1488,
	"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue":                                    modelExpr1490,
	"SysengUC05Generation__GenerateSupportedFiles___4011_pguard":                                                             modelExpr1492,
	"SysengUC05Generation__GenerateSupportedFiles___4019_pguard":                                                             modelExpr1494,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue":                                               modelExpr1496,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue":                                               modelExpr1506,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0":                                          modelExpr1516,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue":                                               modelExpr1517,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0":                                          modelExpr1519,
	"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue":                                               modelExpr1520,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_ptarget_pa0":                                          modelExpr1522,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue":                                               modelExpr1523,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_ptarget_pa0":                                          modelExpr1524,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_pvalue":                                               modelExpr1525,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_ptarget_pa0":                                          modelExpr1526,
	"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_pvalue":                                               modelExpr1527,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0":                                         modelExpr1534,
	"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue":                                              modelExpr1535,
	"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue":                                                             modelExpr1536,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0":                                        modelExpr1538,
	"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue":                                             modelExpr1539,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard":                                                    modelExpr1544,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard":                                                  modelExpr1555,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue":                     modelExpr1561,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue":                          modelExpr1563,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard":                                                     modelExpr1564,
	"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue":                                                modelExpr1574,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow___408_pguard":                                                            modelExpr1575,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue":                                                 modelExpr1580,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue":                                        modelExpr1582,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue":                                       modelExpr1584,
	"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue":                                              modelExpr1596,
}

func modelExpr2(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr5(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr7(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr9(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr10(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr8(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr9, modelExpr10)
}

func modelExpr6(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr7}, {Name: "entries", Expr: modelExpr8}}, []modelvalue.Binding{})
}

func modelExpr12(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr13(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr11(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr12}, {Name: "entries", Expr: modelExpr13}}, []modelvalue.Binding{})
}

func modelExpr15(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr16(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr14(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr15}, {Name: "entries", Expr: modelExpr16}}, []modelvalue.Binding{})
}

func modelExpr18(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr19(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr17(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr18}, {Name: "entries", Expr: modelExpr19}}, []modelvalue.Binding{})
}

func modelExpr21(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr22(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr20(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr21}, {Name: "entries", Expr: modelExpr22}}, []modelvalue.Binding{})
}

func modelExpr4(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr5}, {Name: "folders", Expr: modelExpr6}, {Name: "modules", Expr: modelExpr11}, {Name: "internalParts", Expr: modelExpr14}, {Name: "interfaces", Expr: modelExpr17}, {Name: "dependencies", Expr: modelExpr20}}, []modelvalue.Binding{})
}

func modelExpr24(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr26(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr28(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr29(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr27(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr28, modelExpr29)
}

func modelExpr25(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr26}, {Name: "entries", Expr: modelExpr27}}, []modelvalue.Binding{})
}

func modelExpr31(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr32(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr30(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr31}, {Name: "entries", Expr: modelExpr32}}, []modelvalue.Binding{})
}

func modelExpr34(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr35(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr33(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr34}, {Name: "entries", Expr: modelExpr35}}, []modelvalue.Binding{})
}

func modelExpr37(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr38(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr36(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr37}, {Name: "entries", Expr: modelExpr38}}, []modelvalue.Binding{})
}

func modelExpr40(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr41(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr39(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr40}, {Name: "entries", Expr: modelExpr41}}, []modelvalue.Binding{})
}

func modelExpr23(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr24}, {Name: "folders", Expr: modelExpr25}, {Name: "modules", Expr: modelExpr30}, {Name: "internalParts", Expr: modelExpr33}, {Name: "interfaces", Expr: modelExpr36}, {Name: "dependencies", Expr: modelExpr39}}, []modelvalue.Binding{})
}

func modelExpr3(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr4, modelExpr23)
}

func modelExpr1(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr2}, {Name: "components", Expr: modelExpr3}}, []modelvalue.Binding{})
}

func modelExpr42(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr43(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr45(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr46(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr47(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr48(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr49(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr50(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr51(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr52(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr53(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr54(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr55(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr44(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr45}, {Name: "hasFailure", Expr: modelExpr46}, {Name: "why", Expr: modelExpr47}, {Name: "selection", Expr: modelExpr48}, {Name: "categories", Expr: modelExpr49}, {Name: "correctUse", Expr: modelExpr50}, {Name: "folders", Expr: modelExpr51}, {Name: "modules", Expr: modelExpr52}, {Name: "internalParts", Expr: modelExpr53}, {Name: "interfaces", Expr: modelExpr54}, {Name: "dependencies", Expr: modelExpr55}}, []modelvalue.Binding{})
}

func modelExpr0(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr1}, {Name: "selectionKey", Expr: modelExpr42}, {Name: "intendedUse", Expr: modelExpr43}, {Name: "expected", Expr: modelExpr44}}, []modelvalue.Binding{})
}

func modelExpr58(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr60(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr62(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr64(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr65(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr63(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr64, modelExpr65)
}

func modelExpr61(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr62}, {Name: "entries", Expr: modelExpr63}}, []modelvalue.Binding{})
}

func modelExpr67(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr68(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr66(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr67}, {Name: "entries", Expr: modelExpr68}}, []modelvalue.Binding{})
}

func modelExpr70(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr71(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr69(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr70}, {Name: "entries", Expr: modelExpr71}}, []modelvalue.Binding{})
}

func modelExpr73(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr74(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr72(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr73}, {Name: "entries", Expr: modelExpr74}}, []modelvalue.Binding{})
}

func modelExpr76(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr77(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr75(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr76}, {Name: "entries", Expr: modelExpr77}}, []modelvalue.Binding{})
}

func modelExpr59(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr60}, {Name: "folders", Expr: modelExpr61}, {Name: "modules", Expr: modelExpr66}, {Name: "internalParts", Expr: modelExpr69}, {Name: "interfaces", Expr: modelExpr72}, {Name: "dependencies", Expr: modelExpr75}}, []modelvalue.Binding{})
}

func modelExpr57(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr58}, {Name: "components", Expr: modelExpr59}}, []modelvalue.Binding{})
}

func modelExpr78(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr79(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr81(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr82(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr83(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr84(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr86(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr87(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr85(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr86, modelExpr87)
}

func modelExpr88(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr89(scope modelvalue.Scope) (modelvalue.Value, error) {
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

func modelExpr80(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr81}, {Name: "hasFailure", Expr: modelExpr82}, {Name: "why", Expr: modelExpr83}, {Name: "selection", Expr: modelExpr84}, {Name: "categories", Expr: modelExpr85}, {Name: "correctUse", Expr: modelExpr88}, {Name: "folders", Expr: modelExpr89}, {Name: "modules", Expr: modelExpr90}, {Name: "internalParts", Expr: modelExpr91}, {Name: "interfaces", Expr: modelExpr92}, {Name: "dependencies", Expr: modelExpr93}}, []modelvalue.Binding{})
}

func modelExpr56(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr57}, {Name: "selectionKey", Expr: modelExpr78}, {Name: "intendedUse", Expr: modelExpr79}, {Name: "expected", Expr: modelExpr80}}, []modelvalue.Binding{})
}

func modelExpr96(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr99(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr101}, {Name: "entries", Expr: modelExpr102}}, []modelvalue.Binding{})
}

func modelExpr104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr104}, {Name: "entries", Expr: modelExpr105}}, []modelvalue.Binding{})
}

func modelExpr107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr107}, {Name: "entries", Expr: modelExpr108}}, []modelvalue.Binding{})
}

func modelExpr110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr110}, {Name: "entries", Expr: modelExpr111}}, []modelvalue.Binding{})
}

func modelExpr113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr113}, {Name: "entries", Expr: modelExpr114}}, []modelvalue.Binding{})
}

func modelExpr98(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr99}, {Name: "folders", Expr: modelExpr100}, {Name: "modules", Expr: modelExpr103}, {Name: "internalParts", Expr: modelExpr106}, {Name: "interfaces", Expr: modelExpr109}, {Name: "dependencies", Expr: modelExpr112}}, []modelvalue.Binding{})
}

func modelExpr116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr120, modelExpr121)
}

func modelExpr117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr118}, {Name: "entries", Expr: modelExpr119}}, []modelvalue.Binding{})
}

func modelExpr123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr123}, {Name: "entries", Expr: modelExpr124}}, []modelvalue.Binding{})
}

func modelExpr126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr126}, {Name: "entries", Expr: modelExpr127}}, []modelvalue.Binding{})
}

func modelExpr129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr129}, {Name: "entries", Expr: modelExpr130}}, []modelvalue.Binding{})
}

func modelExpr132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr132}, {Name: "entries", Expr: modelExpr133}}, []modelvalue.Binding{})
}

func modelExpr115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr116}, {Name: "folders", Expr: modelExpr117}, {Name: "modules", Expr: modelExpr122}, {Name: "internalParts", Expr: modelExpr125}, {Name: "interfaces", Expr: modelExpr128}, {Name: "dependencies", Expr: modelExpr131}}, []modelvalue.Binding{})
}

func modelExpr97(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr98, modelExpr115)
}

func modelExpr95(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr96}, {Name: "components", Expr: modelExpr97}}, []modelvalue.Binding{})
}

func modelExpr134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr144, modelExpr145)
}

func modelExpr146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr137}, {Name: "hasFailure", Expr: modelExpr138}, {Name: "why", Expr: modelExpr139}, {Name: "selection", Expr: modelExpr140}, {Name: "categories", Expr: modelExpr141}, {Name: "correctUse", Expr: modelExpr142}, {Name: "folders", Expr: modelExpr143}, {Name: "modules", Expr: modelExpr146}, {Name: "internalParts", Expr: modelExpr147}, {Name: "interfaces", Expr: modelExpr148}, {Name: "dependencies", Expr: modelExpr149}}, []modelvalue.Binding{})
}

func modelExpr94(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr95}, {Name: "selectionKey", Expr: modelExpr134}, {Name: "intendedUse", Expr: modelExpr135}, {Name: "expected", Expr: modelExpr136}}, []modelvalue.Binding{})
}

func modelExpr152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr157}, {Name: "entries", Expr: modelExpr158}}, []modelvalue.Binding{})
}

func modelExpr160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr160}, {Name: "entries", Expr: modelExpr161}}, []modelvalue.Binding{})
}

func modelExpr163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr163}, {Name: "entries", Expr: modelExpr164}}, []modelvalue.Binding{})
}

func modelExpr166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr166}, {Name: "entries", Expr: modelExpr167}}, []modelvalue.Binding{})
}

func modelExpr169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr169}, {Name: "entries", Expr: modelExpr170}}, []modelvalue.Binding{})
}

func modelExpr154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr155}, {Name: "folders", Expr: modelExpr156}, {Name: "modules", Expr: modelExpr159}, {Name: "internalParts", Expr: modelExpr162}, {Name: "interfaces", Expr: modelExpr165}, {Name: "dependencies", Expr: modelExpr168}}, []modelvalue.Binding{})
}

func modelExpr172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr176, modelExpr177)
}

func modelExpr173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr174}, {Name: "entries", Expr: modelExpr175}}, []modelvalue.Binding{})
}

func modelExpr179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr179}, {Name: "entries", Expr: modelExpr180}}, []modelvalue.Binding{})
}

func modelExpr182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr182}, {Name: "entries", Expr: modelExpr183}}, []modelvalue.Binding{})
}

func modelExpr185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr185}, {Name: "entries", Expr: modelExpr186}}, []modelvalue.Binding{})
}

func modelExpr188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr188}, {Name: "entries", Expr: modelExpr189}}, []modelvalue.Binding{})
}

func modelExpr171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr172}, {Name: "folders", Expr: modelExpr173}, {Name: "modules", Expr: modelExpr178}, {Name: "internalParts", Expr: modelExpr181}, {Name: "interfaces", Expr: modelExpr184}, {Name: "dependencies", Expr: modelExpr187}}, []modelvalue.Binding{})
}

func modelExpr153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr154, modelExpr171)
}

func modelExpr151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr152}, {Name: "components", Expr: modelExpr153}}, []modelvalue.Binding{})
}

func modelExpr190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr200, modelExpr201)
}

func modelExpr202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr193}, {Name: "hasFailure", Expr: modelExpr194}, {Name: "why", Expr: modelExpr195}, {Name: "selection", Expr: modelExpr196}, {Name: "categories", Expr: modelExpr197}, {Name: "correctUse", Expr: modelExpr198}, {Name: "folders", Expr: modelExpr199}, {Name: "modules", Expr: modelExpr202}, {Name: "internalParts", Expr: modelExpr203}, {Name: "interfaces", Expr: modelExpr204}, {Name: "dependencies", Expr: modelExpr205}}, []modelvalue.Binding{})
}

func modelExpr150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr151}, {Name: "selectionKey", Expr: modelExpr190}, {Name: "intendedUse", Expr: modelExpr191}, {Name: "expected", Expr: modelExpr192}}, []modelvalue.Binding{})
}

var modelConstant0 = modelvalue.Constant(modelExpr56)

func modelExpr207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant0(scope)
}

func modelExpr211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr217, modelExpr218)
}

func modelExpr214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr215}, {Name: "entries", Expr: modelExpr216}}, []modelvalue.Binding{})
}

func modelExpr220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr220}, {Name: "entries", Expr: modelExpr221}}, []modelvalue.Binding{})
}

func modelExpr223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr223}, {Name: "entries", Expr: modelExpr224}}, []modelvalue.Binding{})
}

func modelExpr226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr226}, {Name: "entries", Expr: modelExpr227}}, []modelvalue.Binding{})
}

func modelExpr229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr229}, {Name: "entries", Expr: modelExpr230}}, []modelvalue.Binding{})
}

func modelExpr212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr213}, {Name: "folders", Expr: modelExpr214}, {Name: "modules", Expr: modelExpr219}, {Name: "internalParts", Expr: modelExpr222}, {Name: "interfaces", Expr: modelExpr225}, {Name: "dependencies", Expr: modelExpr228}}, []modelvalue.Binding{})
}

func modelExpr210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr211}, {Name: "components", Expr: modelExpr212}}, []modelvalue.Binding{})
}

func modelExpr231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr239, modelExpr240)
}

func modelExpr241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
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

func modelExpr233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr234}, {Name: "hasFailure", Expr: modelExpr235}, {Name: "why", Expr: modelExpr236}, {Name: "selection", Expr: modelExpr237}, {Name: "categories", Expr: modelExpr238}, {Name: "correctUse", Expr: modelExpr241}, {Name: "folders", Expr: modelExpr242}, {Name: "modules", Expr: modelExpr243}, {Name: "internalParts", Expr: modelExpr244}, {Name: "interfaces", Expr: modelExpr245}, {Name: "dependencies", Expr: modelExpr246}}, []modelvalue.Binding{})
}

func modelExpr209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr210}, {Name: "selectionKey", Expr: modelExpr231}, {Name: "intendedUse", Expr: modelExpr232}, {Name: "expected", Expr: modelExpr233}}, []modelvalue.Binding{})
}

var modelConstant1 = modelvalue.Constant(modelExpr209)

func modelExpr208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant1(scope)
}

func modelExpr206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr207}, {Name: "corrected", Expr: modelExpr208}}, []modelvalue.Binding{})
}

func modelExpr249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr255, modelExpr256)
}

func modelExpr252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr253}, {Name: "entries", Expr: modelExpr254}}, []modelvalue.Binding{})
}

func modelExpr258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr258}, {Name: "entries", Expr: modelExpr259}}, []modelvalue.Binding{})
}

func modelExpr261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr261}, {Name: "entries", Expr: modelExpr262}}, []modelvalue.Binding{})
}

func modelExpr264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr264}, {Name: "entries", Expr: modelExpr265}}, []modelvalue.Binding{})
}

func modelExpr267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr267}, {Name: "entries", Expr: modelExpr268}}, []modelvalue.Binding{})
}

func modelExpr250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr251}, {Name: "folders", Expr: modelExpr252}, {Name: "modules", Expr: modelExpr257}, {Name: "internalParts", Expr: modelExpr260}, {Name: "interfaces", Expr: modelExpr263}, {Name: "dependencies", Expr: modelExpr266}}, []modelvalue.Binding{})
}

func modelExpr248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr249}, {Name: "components", Expr: modelExpr250}}, []modelvalue.Binding{})
}

func modelExpr269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr272}, {Name: "hasFailure", Expr: modelExpr273}, {Name: "why", Expr: modelExpr274}, {Name: "selection", Expr: modelExpr275}, {Name: "categories", Expr: modelExpr276}, {Name: "correctUse", Expr: modelExpr277}, {Name: "folders", Expr: modelExpr278}, {Name: "modules", Expr: modelExpr279}, {Name: "internalParts", Expr: modelExpr280}, {Name: "interfaces", Expr: modelExpr281}, {Name: "dependencies", Expr: modelExpr282}}, []modelvalue.Binding{})
}

func modelExpr247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr248}, {Name: "selectionKey", Expr: modelExpr269}, {Name: "intendedUse", Expr: modelExpr270}, {Name: "expected", Expr: modelExpr271}}, []modelvalue.Binding{})
}

func modelExpr285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr291, modelExpr292)
}

func modelExpr288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr289}, {Name: "entries", Expr: modelExpr290}}, []modelvalue.Binding{})
}

func modelExpr294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr294}, {Name: "entries", Expr: modelExpr295}}, []modelvalue.Binding{})
}

func modelExpr297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr297}, {Name: "entries", Expr: modelExpr298}}, []modelvalue.Binding{})
}

func modelExpr300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr300}, {Name: "entries", Expr: modelExpr301}}, []modelvalue.Binding{})
}

func modelExpr303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr303}, {Name: "entries", Expr: modelExpr304}}, []modelvalue.Binding{})
}

func modelExpr286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr287}, {Name: "folders", Expr: modelExpr288}, {Name: "modules", Expr: modelExpr293}, {Name: "internalParts", Expr: modelExpr296}, {Name: "interfaces", Expr: modelExpr299}, {Name: "dependencies", Expr: modelExpr302}}, []modelvalue.Binding{})
}

func modelExpr284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr285}, {Name: "components", Expr: modelExpr286}}, []modelvalue.Binding{})
}

func modelExpr305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr308}, {Name: "hasFailure", Expr: modelExpr309}, {Name: "why", Expr: modelExpr310}, {Name: "selection", Expr: modelExpr311}, {Name: "categories", Expr: modelExpr312}, {Name: "correctUse", Expr: modelExpr313}, {Name: "folders", Expr: modelExpr314}, {Name: "modules", Expr: modelExpr315}, {Name: "internalParts", Expr: modelExpr316}, {Name: "interfaces", Expr: modelExpr317}, {Name: "dependencies", Expr: modelExpr318}}, []modelvalue.Binding{})
}

func modelExpr283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr284}, {Name: "selectionKey", Expr: modelExpr305}, {Name: "intendedUse", Expr: modelExpr306}, {Name: "expected", Expr: modelExpr307}}, []modelvalue.Binding{})
}

func modelExpr321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr327, modelExpr328)
}

func modelExpr324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr325}, {Name: "entries", Expr: modelExpr326}}, []modelvalue.Binding{})
}

func modelExpr330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr330}, {Name: "entries", Expr: modelExpr331}}, []modelvalue.Binding{})
}

func modelExpr333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr333}, {Name: "entries", Expr: modelExpr334}}, []modelvalue.Binding{})
}

func modelExpr336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr336}, {Name: "entries", Expr: modelExpr337}}, []modelvalue.Binding{})
}

func modelExpr339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr339}, {Name: "entries", Expr: modelExpr340}}, []modelvalue.Binding{})
}

func modelExpr322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr323}, {Name: "folders", Expr: modelExpr324}, {Name: "modules", Expr: modelExpr329}, {Name: "internalParts", Expr: modelExpr332}, {Name: "interfaces", Expr: modelExpr335}, {Name: "dependencies", Expr: modelExpr338}}, []modelvalue.Binding{})
}

func modelExpr320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr321}, {Name: "components", Expr: modelExpr322}}, []modelvalue.Binding{})
}

func modelExpr341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr344}, {Name: "hasFailure", Expr: modelExpr345}, {Name: "why", Expr: modelExpr346}, {Name: "selection", Expr: modelExpr347}, {Name: "categories", Expr: modelExpr348}, {Name: "correctUse", Expr: modelExpr349}, {Name: "folders", Expr: modelExpr350}, {Name: "modules", Expr: modelExpr351}, {Name: "internalParts", Expr: modelExpr352}, {Name: "interfaces", Expr: modelExpr353}, {Name: "dependencies", Expr: modelExpr354}}, []modelvalue.Binding{})
}

func modelExpr319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr320}, {Name: "selectionKey", Expr: modelExpr341}, {Name: "intendedUse", Expr: modelExpr342}, {Name: "expected", Expr: modelExpr343}}, []modelvalue.Binding{})
}

func modelExpr357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr363, modelExpr364)
}

func modelExpr360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr361}, {Name: "entries", Expr: modelExpr362}}, []modelvalue.Binding{})
}

func modelExpr366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr366}, {Name: "entries", Expr: modelExpr367}}, []modelvalue.Binding{})
}

func modelExpr369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr369}, {Name: "entries", Expr: modelExpr370}}, []modelvalue.Binding{})
}

func modelExpr372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr372}, {Name: "entries", Expr: modelExpr373}}, []modelvalue.Binding{})
}

func modelExpr375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr375}, {Name: "entries", Expr: modelExpr376}}, []modelvalue.Binding{})
}

func modelExpr358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr359}, {Name: "folders", Expr: modelExpr360}, {Name: "modules", Expr: modelExpr365}, {Name: "internalParts", Expr: modelExpr368}, {Name: "interfaces", Expr: modelExpr371}, {Name: "dependencies", Expr: modelExpr374}}, []modelvalue.Binding{})
}

func modelExpr356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr357}, {Name: "components", Expr: modelExpr358}}, []modelvalue.Binding{})
}

func modelExpr377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr380}, {Name: "hasFailure", Expr: modelExpr381}, {Name: "why", Expr: modelExpr382}, {Name: "selection", Expr: modelExpr383}, {Name: "categories", Expr: modelExpr384}, {Name: "correctUse", Expr: modelExpr385}, {Name: "folders", Expr: modelExpr386}, {Name: "modules", Expr: modelExpr387}, {Name: "internalParts", Expr: modelExpr388}, {Name: "interfaces", Expr: modelExpr389}, {Name: "dependencies", Expr: modelExpr390}}, []modelvalue.Binding{})
}

func modelExpr355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr356}, {Name: "selectionKey", Expr: modelExpr377}, {Name: "intendedUse", Expr: modelExpr378}, {Name: "expected", Expr: modelExpr379}}, []modelvalue.Binding{})
}

func modelExpr393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr399, modelExpr400)
}

func modelExpr396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr397}, {Name: "entries", Expr: modelExpr398}}, []modelvalue.Binding{})
}

func modelExpr402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr402}, {Name: "entries", Expr: modelExpr403}}, []modelvalue.Binding{})
}

func modelExpr405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr405}, {Name: "entries", Expr: modelExpr406}}, []modelvalue.Binding{})
}

func modelExpr408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr408}, {Name: "entries", Expr: modelExpr409}}, []modelvalue.Binding{})
}

func modelExpr411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr411}, {Name: "entries", Expr: modelExpr412}}, []modelvalue.Binding{})
}

func modelExpr394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr395}, {Name: "folders", Expr: modelExpr396}, {Name: "modules", Expr: modelExpr401}, {Name: "internalParts", Expr: modelExpr404}, {Name: "interfaces", Expr: modelExpr407}, {Name: "dependencies", Expr: modelExpr410}}, []modelvalue.Binding{})
}

func modelExpr392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr393}, {Name: "components", Expr: modelExpr394}}, []modelvalue.Binding{})
}

func modelExpr413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr416}, {Name: "hasFailure", Expr: modelExpr417}, {Name: "why", Expr: modelExpr418}, {Name: "selection", Expr: modelExpr419}, {Name: "categories", Expr: modelExpr420}, {Name: "correctUse", Expr: modelExpr421}, {Name: "folders", Expr: modelExpr422}, {Name: "modules", Expr: modelExpr423}, {Name: "internalParts", Expr: modelExpr424}, {Name: "interfaces", Expr: modelExpr425}, {Name: "dependencies", Expr: modelExpr426}}, []modelvalue.Binding{})
}

func modelExpr391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr392}, {Name: "selectionKey", Expr: modelExpr413}, {Name: "intendedUse", Expr: modelExpr414}, {Name: "expected", Expr: modelExpr415}}, []modelvalue.Binding{})
}

var modelConstant2 = modelvalue.Constant(modelExpr0)

func modelExpr428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant2(scope)
}

var modelConstant3 = modelvalue.Constant(modelExpr94)

func modelExpr429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant3(scope)
}

func modelExpr427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr428}, {Name: "corrected", Expr: modelExpr429}}, []modelvalue.Binding{})
}

func modelExpr434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr439}, {Name: "entries", Expr: modelExpr440}}, []modelvalue.Binding{})
}

func modelExpr442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr442}, {Name: "entries", Expr: modelExpr443}}, []modelvalue.Binding{})
}

func modelExpr445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr445}, {Name: "entries", Expr: modelExpr446}}, []modelvalue.Binding{})
}

func modelExpr448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr448}, {Name: "entries", Expr: modelExpr449}}, []modelvalue.Binding{})
}

func modelExpr451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr451}, {Name: "entries", Expr: modelExpr452}}, []modelvalue.Binding{})
}

func modelExpr436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr437}, {Name: "folders", Expr: modelExpr438}, {Name: "modules", Expr: modelExpr441}, {Name: "internalParts", Expr: modelExpr444}, {Name: "interfaces", Expr: modelExpr447}, {Name: "dependencies", Expr: modelExpr450}}, []modelvalue.Binding{})
}

func modelExpr454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr458, modelExpr459)
}

func modelExpr455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr456}, {Name: "entries", Expr: modelExpr457}}, []modelvalue.Binding{})
}

func modelExpr461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr461}, {Name: "entries", Expr: modelExpr462}}, []modelvalue.Binding{})
}

func modelExpr464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr464}, {Name: "entries", Expr: modelExpr465}}, []modelvalue.Binding{})
}

func modelExpr467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr467}, {Name: "entries", Expr: modelExpr468}}, []modelvalue.Binding{})
}

func modelExpr470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr470}, {Name: "entries", Expr: modelExpr471}}, []modelvalue.Binding{})
}

func modelExpr453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr454}, {Name: "folders", Expr: modelExpr455}, {Name: "modules", Expr: modelExpr460}, {Name: "internalParts", Expr: modelExpr463}, {Name: "interfaces", Expr: modelExpr466}, {Name: "dependencies", Expr: modelExpr469}}, []modelvalue.Binding{})
}

func modelExpr435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr436, modelExpr453)
}

func modelExpr433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr434}, {Name: "components", Expr: modelExpr435}}, []modelvalue.Binding{})
}

func modelExpr472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Unknown", nil
}

func modelExpr473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Unknown", nil
}

func modelExpr479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr475}, {Name: "hasFailure", Expr: modelExpr476}, {Name: "why", Expr: modelExpr477}, {Name: "selection", Expr: modelExpr478}, {Name: "categories", Expr: modelExpr479}, {Name: "correctUse", Expr: modelExpr480}, {Name: "folders", Expr: modelExpr481}, {Name: "modules", Expr: modelExpr482}, {Name: "internalParts", Expr: modelExpr483}, {Name: "interfaces", Expr: modelExpr484}, {Name: "dependencies", Expr: modelExpr485}}, []modelvalue.Binding{})
}

func modelExpr432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr433}, {Name: "selectionKey", Expr: modelExpr472}, {Name: "intendedUse", Expr: modelExpr473}, {Name: "expected", Expr: modelExpr474}}, []modelvalue.Binding{})
}

var modelConstant4 = modelvalue.Constant(modelExpr432)

func modelExpr431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant4(scope)
}

var modelConstant5 = modelvalue.Constant(modelExpr150)

func modelExpr486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant5(scope)
}

func modelExpr430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr431}, {Name: "corrected", Expr: modelExpr486}}, []modelvalue.Binding{})
}

func modelExpr489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr495, modelExpr496)
}

func modelExpr492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr493}, {Name: "entries", Expr: modelExpr494}}, []modelvalue.Binding{})
}

func modelExpr498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr498}, {Name: "entries", Expr: modelExpr499}}, []modelvalue.Binding{})
}

func modelExpr501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr501}, {Name: "entries", Expr: modelExpr502}}, []modelvalue.Binding{})
}

func modelExpr504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr504}, {Name: "entries", Expr: modelExpr505}}, []modelvalue.Binding{})
}

func modelExpr507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr507}, {Name: "entries", Expr: modelExpr508}}, []modelvalue.Binding{})
}

func modelExpr490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr491}, {Name: "folders", Expr: modelExpr492}, {Name: "modules", Expr: modelExpr497}, {Name: "internalParts", Expr: modelExpr500}, {Name: "interfaces", Expr: modelExpr503}, {Name: "dependencies", Expr: modelExpr506}}, []modelvalue.Binding{})
}

func modelExpr488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr489}, {Name: "components", Expr: modelExpr490}}, []modelvalue.Binding{})
}

func modelExpr509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "comparison", nil
}

func modelExpr512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr512}, {Name: "hasFailure", Expr: modelExpr513}, {Name: "why", Expr: modelExpr514}, {Name: "selection", Expr: modelExpr515}, {Name: "categories", Expr: modelExpr516}, {Name: "correctUse", Expr: modelExpr517}, {Name: "folders", Expr: modelExpr518}, {Name: "modules", Expr: modelExpr519}, {Name: "internalParts", Expr: modelExpr520}, {Name: "interfaces", Expr: modelExpr521}, {Name: "dependencies", Expr: modelExpr522}}, []modelvalue.Binding{})
}

func modelExpr487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr488}, {Name: "selectionKey", Expr: modelExpr509}, {Name: "intendedUse", Expr: modelExpr510}, {Name: "expected", Expr: modelExpr511}}, []modelvalue.Binding{})
}

func modelExpr525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr532, modelExpr533)
}

func modelExpr529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr530}, {Name: "entries", Expr: modelExpr531}}, []modelvalue.Binding{})
}

func modelExpr535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr535}, {Name: "entries", Expr: modelExpr536}}, []modelvalue.Binding{})
}

func modelExpr538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr538}, {Name: "entries", Expr: modelExpr539}}, []modelvalue.Binding{})
}

func modelExpr541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr541}, {Name: "entries", Expr: modelExpr542}}, []modelvalue.Binding{})
}

func modelExpr544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr544}, {Name: "entries", Expr: modelExpr545}}, []modelvalue.Binding{})
}

func modelExpr527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr528}, {Name: "folders", Expr: modelExpr529}, {Name: "modules", Expr: modelExpr534}, {Name: "internalParts", Expr: modelExpr537}, {Name: "interfaces", Expr: modelExpr540}, {Name: "dependencies", Expr: modelExpr543}}, []modelvalue.Binding{})
}

func modelExpr547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr551, modelExpr552)
}

func modelExpr548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr549}, {Name: "entries", Expr: modelExpr550}}, []modelvalue.Binding{})
}

func modelExpr554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr554}, {Name: "entries", Expr: modelExpr555}}, []modelvalue.Binding{})
}

func modelExpr557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr557}, {Name: "entries", Expr: modelExpr558}}, []modelvalue.Binding{})
}

func modelExpr560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr560}, {Name: "entries", Expr: modelExpr561}}, []modelvalue.Binding{})
}

func modelExpr563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr563}, {Name: "entries", Expr: modelExpr564}}, []modelvalue.Binding{})
}

func modelExpr546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr547}, {Name: "folders", Expr: modelExpr548}, {Name: "modules", Expr: modelExpr553}, {Name: "internalParts", Expr: modelExpr556}, {Name: "interfaces", Expr: modelExpr559}, {Name: "dependencies", Expr: modelExpr562}}, []modelvalue.Binding{})
}

func modelExpr526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr527, modelExpr546)
}

func modelExpr524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr525}, {Name: "components", Expr: modelExpr526}}, []modelvalue.Binding{})
}

func modelExpr565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr568}, {Name: "hasFailure", Expr: modelExpr569}, {Name: "why", Expr: modelExpr570}, {Name: "selection", Expr: modelExpr571}, {Name: "categories", Expr: modelExpr572}, {Name: "correctUse", Expr: modelExpr573}, {Name: "folders", Expr: modelExpr574}, {Name: "modules", Expr: modelExpr575}, {Name: "internalParts", Expr: modelExpr576}, {Name: "interfaces", Expr: modelExpr577}, {Name: "dependencies", Expr: modelExpr578}}, []modelvalue.Binding{})
}

func modelExpr523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr524}, {Name: "selectionKey", Expr: modelExpr565}, {Name: "intendedUse", Expr: modelExpr566}, {Name: "expected", Expr: modelExpr567}}, []modelvalue.Binding{})
}

func modelExpr581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr587, modelExpr588)
}

func modelExpr584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr585}, {Name: "entries", Expr: modelExpr586}}, []modelvalue.Binding{})
}

func modelExpr590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr590}, {Name: "entries", Expr: modelExpr591}}, []modelvalue.Binding{})
}

func modelExpr593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr593}, {Name: "entries", Expr: modelExpr594}}, []modelvalue.Binding{})
}

func modelExpr596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr596}, {Name: "entries", Expr: modelExpr597}}, []modelvalue.Binding{})
}

func modelExpr599(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr600(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr598(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr599}, {Name: "entries", Expr: modelExpr600}}, []modelvalue.Binding{})
}

func modelExpr582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr583}, {Name: "folders", Expr: modelExpr584}, {Name: "modules", Expr: modelExpr589}, {Name: "internalParts", Expr: modelExpr592}, {Name: "interfaces", Expr: modelExpr595}, {Name: "dependencies", Expr: modelExpr598}}, []modelvalue.Binding{})
}

func modelExpr580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr581}, {Name: "components", Expr: modelExpr582}}, []modelvalue.Binding{})
}

func modelExpr601(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr602(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr604(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr605(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr606(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr607(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr609(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr610(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr608(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr609, modelExpr610)
}

func modelExpr611(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr612(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr613(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr614(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr615(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr616(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr603(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr604}, {Name: "hasFailure", Expr: modelExpr605}, {Name: "why", Expr: modelExpr606}, {Name: "selection", Expr: modelExpr607}, {Name: "categories", Expr: modelExpr608}, {Name: "correctUse", Expr: modelExpr611}, {Name: "folders", Expr: modelExpr612}, {Name: "modules", Expr: modelExpr613}, {Name: "internalParts", Expr: modelExpr614}, {Name: "interfaces", Expr: modelExpr615}, {Name: "dependencies", Expr: modelExpr616}}, []modelvalue.Binding{})
}

func modelExpr579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr580}, {Name: "selectionKey", Expr: modelExpr601}, {Name: "intendedUse", Expr: modelExpr602}, {Name: "expected", Expr: modelExpr603}}, []modelvalue.Binding{})
}

func modelExpr619(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr622(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr624(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr625(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr623(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr624}, {Name: "entries", Expr: modelExpr625}}, []modelvalue.Binding{})
}

func modelExpr627(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr628(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr626(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr627}, {Name: "entries", Expr: modelExpr628}}, []modelvalue.Binding{})
}

func modelExpr630(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr631(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr629(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr630}, {Name: "entries", Expr: modelExpr631}}, []modelvalue.Binding{})
}

func modelExpr633(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr634(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr632(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr633}, {Name: "entries", Expr: modelExpr634}}, []modelvalue.Binding{})
}

func modelExpr636(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr637(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr635(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr636}, {Name: "entries", Expr: modelExpr637}}, []modelvalue.Binding{})
}

func modelExpr621(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr622}, {Name: "folders", Expr: modelExpr623}, {Name: "modules", Expr: modelExpr626}, {Name: "internalParts", Expr: modelExpr629}, {Name: "interfaces", Expr: modelExpr632}, {Name: "dependencies", Expr: modelExpr635}}, []modelvalue.Binding{})
}

func modelExpr639(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr641(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr643(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr644(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr642(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr643, modelExpr644)
}

func modelExpr640(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr641}, {Name: "entries", Expr: modelExpr642}}, []modelvalue.Binding{})
}

func modelExpr646(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr647(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr645(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr646}, {Name: "entries", Expr: modelExpr647}}, []modelvalue.Binding{})
}

func modelExpr649(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr650(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr648(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr649}, {Name: "entries", Expr: modelExpr650}}, []modelvalue.Binding{})
}

func modelExpr652(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr653(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr651(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr652}, {Name: "entries", Expr: modelExpr653}}, []modelvalue.Binding{})
}

func modelExpr655(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr656(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr654(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr655}, {Name: "entries", Expr: modelExpr656}}, []modelvalue.Binding{})
}

func modelExpr638(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr639}, {Name: "folders", Expr: modelExpr640}, {Name: "modules", Expr: modelExpr645}, {Name: "internalParts", Expr: modelExpr648}, {Name: "interfaces", Expr: modelExpr651}, {Name: "dependencies", Expr: modelExpr654}}, []modelvalue.Binding{})
}

func modelExpr620(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr621, modelExpr638)
}

func modelExpr618(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr619}, {Name: "components", Expr: modelExpr620}}, []modelvalue.Binding{})
}

func modelExpr657(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr658(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr660(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr661(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr662(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr663(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr664(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr665(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr667(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr668(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr666(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr667, modelExpr668)
}

func modelExpr669(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr670(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr671(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr672(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr659(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr660}, {Name: "hasFailure", Expr: modelExpr661}, {Name: "why", Expr: modelExpr662}, {Name: "selection", Expr: modelExpr663}, {Name: "categories", Expr: modelExpr664}, {Name: "correctUse", Expr: modelExpr665}, {Name: "folders", Expr: modelExpr666}, {Name: "modules", Expr: modelExpr669}, {Name: "internalParts", Expr: modelExpr670}, {Name: "interfaces", Expr: modelExpr671}, {Name: "dependencies", Expr: modelExpr672}}, []modelvalue.Binding{})
}

func modelExpr617(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr618}, {Name: "selectionKey", Expr: modelExpr657}, {Name: "intendedUse", Expr: modelExpr658}, {Name: "expected", Expr: modelExpr659}}, []modelvalue.Binding{})
}

func modelExpr675(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr678(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr680(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr681(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr679(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr680}, {Name: "entries", Expr: modelExpr681}}, []modelvalue.Binding{})
}

func modelExpr683(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr684(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr682(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr683}, {Name: "entries", Expr: modelExpr684}}, []modelvalue.Binding{})
}

func modelExpr686(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr687(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr685(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr686}, {Name: "entries", Expr: modelExpr687}}, []modelvalue.Binding{})
}

func modelExpr689(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr690(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr688(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr689}, {Name: "entries", Expr: modelExpr690}}, []modelvalue.Binding{})
}

func modelExpr692(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr693(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr691(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr692}, {Name: "entries", Expr: modelExpr693}}, []modelvalue.Binding{})
}

func modelExpr677(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr678}, {Name: "folders", Expr: modelExpr679}, {Name: "modules", Expr: modelExpr682}, {Name: "internalParts", Expr: modelExpr685}, {Name: "interfaces", Expr: modelExpr688}, {Name: "dependencies", Expr: modelExpr691}}, []modelvalue.Binding{})
}

func modelExpr695(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr697(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr699(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr700(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr698(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr699, modelExpr700)
}

func modelExpr696(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr697}, {Name: "entries", Expr: modelExpr698}}, []modelvalue.Binding{})
}

func modelExpr702(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr703(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr701(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr702}, {Name: "entries", Expr: modelExpr703}}, []modelvalue.Binding{})
}

func modelExpr705(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr706(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr704(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr705}, {Name: "entries", Expr: modelExpr706}}, []modelvalue.Binding{})
}

func modelExpr708(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr709(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr707(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr708}, {Name: "entries", Expr: modelExpr709}}, []modelvalue.Binding{})
}

func modelExpr711(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr712(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr710(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr711}, {Name: "entries", Expr: modelExpr712}}, []modelvalue.Binding{})
}

func modelExpr694(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr695}, {Name: "folders", Expr: modelExpr696}, {Name: "modules", Expr: modelExpr701}, {Name: "internalParts", Expr: modelExpr704}, {Name: "interfaces", Expr: modelExpr707}, {Name: "dependencies", Expr: modelExpr710}}, []modelvalue.Binding{})
}

func modelExpr676(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr677, modelExpr694)
}

func modelExpr674(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr675}, {Name: "components", Expr: modelExpr676}}, []modelvalue.Binding{})
}

func modelExpr713(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr714(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr716(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr717(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr718(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr719(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr720(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr721(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr723(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr724(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr722(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr723, modelExpr724)
}

func modelExpr725(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr726(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr727(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr728(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr715(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr716}, {Name: "hasFailure", Expr: modelExpr717}, {Name: "why", Expr: modelExpr718}, {Name: "selection", Expr: modelExpr719}, {Name: "categories", Expr: modelExpr720}, {Name: "correctUse", Expr: modelExpr721}, {Name: "folders", Expr: modelExpr722}, {Name: "modules", Expr: modelExpr725}, {Name: "internalParts", Expr: modelExpr726}, {Name: "interfaces", Expr: modelExpr727}, {Name: "dependencies", Expr: modelExpr728}}, []modelvalue.Binding{})
}

func modelExpr673(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr674}, {Name: "selectionKey", Expr: modelExpr713}, {Name: "intendedUse", Expr: modelExpr714}, {Name: "expected", Expr: modelExpr715}}, []modelvalue.Binding{})
}

var modelConstant6 = modelvalue.Constant(modelExpr579)

func modelExpr730(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant6(scope)
}

func modelExpr734(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr736(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr738(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr740(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr741(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr739(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr740, modelExpr741)
}

func modelExpr737(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr738}, {Name: "entries", Expr: modelExpr739}}, []modelvalue.Binding{})
}

func modelExpr743(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr744(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr742(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr743}, {Name: "entries", Expr: modelExpr744}}, []modelvalue.Binding{})
}

func modelExpr746(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr747(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr745(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr746}, {Name: "entries", Expr: modelExpr747}}, []modelvalue.Binding{})
}

func modelExpr749(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr750(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr748(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr749}, {Name: "entries", Expr: modelExpr750}}, []modelvalue.Binding{})
}

func modelExpr752(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr753(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr751(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr752}, {Name: "entries", Expr: modelExpr753}}, []modelvalue.Binding{})
}

func modelExpr735(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr736}, {Name: "folders", Expr: modelExpr737}, {Name: "modules", Expr: modelExpr742}, {Name: "internalParts", Expr: modelExpr745}, {Name: "interfaces", Expr: modelExpr748}, {Name: "dependencies", Expr: modelExpr751}}, []modelvalue.Binding{})
}

func modelExpr733(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr734}, {Name: "components", Expr: modelExpr735}}, []modelvalue.Binding{})
}

func modelExpr754(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr755(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr757(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr758(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr759(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr760(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr762(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr763(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr761(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr762, modelExpr763)
}

func modelExpr764(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr765(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr766(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr767(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr768(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr769(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr756(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr757}, {Name: "hasFailure", Expr: modelExpr758}, {Name: "why", Expr: modelExpr759}, {Name: "selection", Expr: modelExpr760}, {Name: "categories", Expr: modelExpr761}, {Name: "correctUse", Expr: modelExpr764}, {Name: "folders", Expr: modelExpr765}, {Name: "modules", Expr: modelExpr766}, {Name: "internalParts", Expr: modelExpr767}, {Name: "interfaces", Expr: modelExpr768}, {Name: "dependencies", Expr: modelExpr769}}, []modelvalue.Binding{})
}

func modelExpr732(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr733}, {Name: "selectionKey", Expr: modelExpr754}, {Name: "intendedUse", Expr: modelExpr755}, {Name: "expected", Expr: modelExpr756}}, []modelvalue.Binding{})
}

var modelConstant7 = modelvalue.Constant(modelExpr732)

func modelExpr731(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant7(scope)
}

func modelExpr729(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr730}, {Name: "corrected", Expr: modelExpr731}}, []modelvalue.Binding{})
}

func modelExpr772(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr774(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr776(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr778(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr779(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr777(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr778, modelExpr779)
}

func modelExpr775(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr776}, {Name: "entries", Expr: modelExpr777}}, []modelvalue.Binding{})
}

func modelExpr781(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr782(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr780(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr781}, {Name: "entries", Expr: modelExpr782}}, []modelvalue.Binding{})
}

func modelExpr784(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr785(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr783(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr784}, {Name: "entries", Expr: modelExpr785}}, []modelvalue.Binding{})
}

func modelExpr787(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr788(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr786(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr787}, {Name: "entries", Expr: modelExpr788}}, []modelvalue.Binding{})
}

func modelExpr790(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr791(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr789(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr790}, {Name: "entries", Expr: modelExpr791}}, []modelvalue.Binding{})
}

func modelExpr773(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr774}, {Name: "folders", Expr: modelExpr775}, {Name: "modules", Expr: modelExpr780}, {Name: "internalParts", Expr: modelExpr783}, {Name: "interfaces", Expr: modelExpr786}, {Name: "dependencies", Expr: modelExpr789}}, []modelvalue.Binding{})
}

func modelExpr771(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr772}, {Name: "components", Expr: modelExpr773}}, []modelvalue.Binding{})
}

func modelExpr792(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr793(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr795(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr796(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr797(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr798(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr799(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr800(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr801(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr802(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr803(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr804(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr805(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr794(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr795}, {Name: "hasFailure", Expr: modelExpr796}, {Name: "why", Expr: modelExpr797}, {Name: "selection", Expr: modelExpr798}, {Name: "categories", Expr: modelExpr799}, {Name: "correctUse", Expr: modelExpr800}, {Name: "folders", Expr: modelExpr801}, {Name: "modules", Expr: modelExpr802}, {Name: "internalParts", Expr: modelExpr803}, {Name: "interfaces", Expr: modelExpr804}, {Name: "dependencies", Expr: modelExpr805}}, []modelvalue.Binding{})
}

func modelExpr770(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr771}, {Name: "selectionKey", Expr: modelExpr792}, {Name: "intendedUse", Expr: modelExpr793}, {Name: "expected", Expr: modelExpr794}}, []modelvalue.Binding{})
}

func modelExpr808(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr810(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr812(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr814(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr815(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr813(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr814, modelExpr815)
}

func modelExpr811(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr812}, {Name: "entries", Expr: modelExpr813}}, []modelvalue.Binding{})
}

func modelExpr817(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr818(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr816(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr817}, {Name: "entries", Expr: modelExpr818}}, []modelvalue.Binding{})
}

func modelExpr820(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr821(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr819(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr820}, {Name: "entries", Expr: modelExpr821}}, []modelvalue.Binding{})
}

func modelExpr823(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr824(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr822(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr823}, {Name: "entries", Expr: modelExpr824}}, []modelvalue.Binding{})
}

func modelExpr826(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr827(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr825(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr826}, {Name: "entries", Expr: modelExpr827}}, []modelvalue.Binding{})
}

func modelExpr809(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr810}, {Name: "folders", Expr: modelExpr811}, {Name: "modules", Expr: modelExpr816}, {Name: "internalParts", Expr: modelExpr819}, {Name: "interfaces", Expr: modelExpr822}, {Name: "dependencies", Expr: modelExpr825}}, []modelvalue.Binding{})
}

func modelExpr807(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr808}, {Name: "components", Expr: modelExpr809}}, []modelvalue.Binding{})
}

func modelExpr828(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr829(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr831(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr832(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr833(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr834(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr835(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr836(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr837(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr838(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr839(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr840(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr841(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr830(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr831}, {Name: "hasFailure", Expr: modelExpr832}, {Name: "why", Expr: modelExpr833}, {Name: "selection", Expr: modelExpr834}, {Name: "categories", Expr: modelExpr835}, {Name: "correctUse", Expr: modelExpr836}, {Name: "folders", Expr: modelExpr837}, {Name: "modules", Expr: modelExpr838}, {Name: "internalParts", Expr: modelExpr839}, {Name: "interfaces", Expr: modelExpr840}, {Name: "dependencies", Expr: modelExpr841}}, []modelvalue.Binding{})
}

func modelExpr806(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr807}, {Name: "selectionKey", Expr: modelExpr828}, {Name: "intendedUse", Expr: modelExpr829}, {Name: "expected", Expr: modelExpr830}}, []modelvalue.Binding{})
}

func modelExpr844(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr846(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr848(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr850(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr851(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr849(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr850, modelExpr851)
}

func modelExpr847(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr848}, {Name: "entries", Expr: modelExpr849}}, []modelvalue.Binding{})
}

func modelExpr853(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr854(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr852(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr853}, {Name: "entries", Expr: modelExpr854}}, []modelvalue.Binding{})
}

func modelExpr856(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr857(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr855(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr856}, {Name: "entries", Expr: modelExpr857}}, []modelvalue.Binding{})
}

func modelExpr859(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr860(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr858(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr859}, {Name: "entries", Expr: modelExpr860}}, []modelvalue.Binding{})
}

func modelExpr862(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr863(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr861(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr862}, {Name: "entries", Expr: modelExpr863}}, []modelvalue.Binding{})
}

func modelExpr845(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr846}, {Name: "folders", Expr: modelExpr847}, {Name: "modules", Expr: modelExpr852}, {Name: "internalParts", Expr: modelExpr855}, {Name: "interfaces", Expr: modelExpr858}, {Name: "dependencies", Expr: modelExpr861}}, []modelvalue.Binding{})
}

func modelExpr843(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr844}, {Name: "components", Expr: modelExpr845}}, []modelvalue.Binding{})
}

func modelExpr864(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr865(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr867(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr868(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr869(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr870(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr871(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr872(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr873(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr874(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr875(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr876(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr877(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr866(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr867}, {Name: "hasFailure", Expr: modelExpr868}, {Name: "why", Expr: modelExpr869}, {Name: "selection", Expr: modelExpr870}, {Name: "categories", Expr: modelExpr871}, {Name: "correctUse", Expr: modelExpr872}, {Name: "folders", Expr: modelExpr873}, {Name: "modules", Expr: modelExpr874}, {Name: "internalParts", Expr: modelExpr875}, {Name: "interfaces", Expr: modelExpr876}, {Name: "dependencies", Expr: modelExpr877}}, []modelvalue.Binding{})
}

func modelExpr842(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr843}, {Name: "selectionKey", Expr: modelExpr864}, {Name: "intendedUse", Expr: modelExpr865}, {Name: "expected", Expr: modelExpr866}}, []modelvalue.Binding{})
}

func modelExpr880(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr882(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr884(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr886(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr887(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr885(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr886, modelExpr887)
}

func modelExpr883(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr884}, {Name: "entries", Expr: modelExpr885}}, []modelvalue.Binding{})
}

func modelExpr889(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr890(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr888(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr889}, {Name: "entries", Expr: modelExpr890}}, []modelvalue.Binding{})
}

func modelExpr892(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr893(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr891(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr892}, {Name: "entries", Expr: modelExpr893}}, []modelvalue.Binding{})
}

func modelExpr895(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr896(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr894(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr895}, {Name: "entries", Expr: modelExpr896}}, []modelvalue.Binding{})
}

func modelExpr898(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr899(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr897(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr898}, {Name: "entries", Expr: modelExpr899}}, []modelvalue.Binding{})
}

func modelExpr881(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr882}, {Name: "folders", Expr: modelExpr883}, {Name: "modules", Expr: modelExpr888}, {Name: "internalParts", Expr: modelExpr891}, {Name: "interfaces", Expr: modelExpr894}, {Name: "dependencies", Expr: modelExpr897}}, []modelvalue.Binding{})
}

func modelExpr879(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr880}, {Name: "components", Expr: modelExpr881}}, []modelvalue.Binding{})
}

func modelExpr900(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr901(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr903(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr904(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr905(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr906(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr907(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr908(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr909(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr910(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr911(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr912(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr913(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr902(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr903}, {Name: "hasFailure", Expr: modelExpr904}, {Name: "why", Expr: modelExpr905}, {Name: "selection", Expr: modelExpr906}, {Name: "categories", Expr: modelExpr907}, {Name: "correctUse", Expr: modelExpr908}, {Name: "folders", Expr: modelExpr909}, {Name: "modules", Expr: modelExpr910}, {Name: "internalParts", Expr: modelExpr911}, {Name: "interfaces", Expr: modelExpr912}, {Name: "dependencies", Expr: modelExpr913}}, []modelvalue.Binding{})
}

func modelExpr878(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr879}, {Name: "selectionKey", Expr: modelExpr900}, {Name: "intendedUse", Expr: modelExpr901}, {Name: "expected", Expr: modelExpr902}}, []modelvalue.Binding{})
}

func modelExpr916(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr918(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr920(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr922(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr923(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr921(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr922, modelExpr923)
}

func modelExpr919(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr920}, {Name: "entries", Expr: modelExpr921}}, []modelvalue.Binding{})
}

func modelExpr925(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr926(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr924(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr925}, {Name: "entries", Expr: modelExpr926}}, []modelvalue.Binding{})
}

func modelExpr928(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr929(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr927(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr928}, {Name: "entries", Expr: modelExpr929}}, []modelvalue.Binding{})
}

func modelExpr931(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr932(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr930(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr931}, {Name: "entries", Expr: modelExpr932}}, []modelvalue.Binding{})
}

func modelExpr934(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr935(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr933(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr934}, {Name: "entries", Expr: modelExpr935}}, []modelvalue.Binding{})
}

func modelExpr917(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr918}, {Name: "folders", Expr: modelExpr919}, {Name: "modules", Expr: modelExpr924}, {Name: "internalParts", Expr: modelExpr927}, {Name: "interfaces", Expr: modelExpr930}, {Name: "dependencies", Expr: modelExpr933}}, []modelvalue.Binding{})
}

func modelExpr915(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr916}, {Name: "components", Expr: modelExpr917}}, []modelvalue.Binding{})
}

func modelExpr936(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr937(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr939(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr940(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr941(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr942(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr943(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr944(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr945(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr946(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr947(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr948(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr949(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr938(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr939}, {Name: "hasFailure", Expr: modelExpr940}, {Name: "why", Expr: modelExpr941}, {Name: "selection", Expr: modelExpr942}, {Name: "categories", Expr: modelExpr943}, {Name: "correctUse", Expr: modelExpr944}, {Name: "folders", Expr: modelExpr945}, {Name: "modules", Expr: modelExpr946}, {Name: "internalParts", Expr: modelExpr947}, {Name: "interfaces", Expr: modelExpr948}, {Name: "dependencies", Expr: modelExpr949}}, []modelvalue.Binding{})
}

func modelExpr914(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr915}, {Name: "selectionKey", Expr: modelExpr936}, {Name: "intendedUse", Expr: modelExpr937}, {Name: "expected", Expr: modelExpr938}}, []modelvalue.Binding{})
}

var modelConstant8 = modelvalue.Constant(modelExpr523)

func modelExpr951(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant8(scope)
}

var modelConstant9 = modelvalue.Constant(modelExpr617)

func modelExpr952(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant9(scope)
}

func modelExpr950(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr951}, {Name: "corrected", Expr: modelExpr952}}, []modelvalue.Binding{})
}

func modelExpr957(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr960(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Other", nil
}

func modelExpr962(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr963(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr961(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr962}, {Name: "entries", Expr: modelExpr963}}, []modelvalue.Binding{})
}

func modelExpr965(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr966(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr964(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr965}, {Name: "entries", Expr: modelExpr966}}, []modelvalue.Binding{})
}

func modelExpr968(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr969(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr967(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr968}, {Name: "entries", Expr: modelExpr969}}, []modelvalue.Binding{})
}

func modelExpr971(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr972(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr970(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr971}, {Name: "entries", Expr: modelExpr972}}, []modelvalue.Binding{})
}

func modelExpr974(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr975(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr973(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr974}, {Name: "entries", Expr: modelExpr975}}, []modelvalue.Binding{})
}

func modelExpr959(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr960}, {Name: "folders", Expr: modelExpr961}, {Name: "modules", Expr: modelExpr964}, {Name: "internalParts", Expr: modelExpr967}, {Name: "interfaces", Expr: modelExpr970}, {Name: "dependencies", Expr: modelExpr973}}, []modelvalue.Binding{})
}

func modelExpr977(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr979(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr981(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr982(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr980(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr981, modelExpr982)
}

func modelExpr978(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr979}, {Name: "entries", Expr: modelExpr980}}, []modelvalue.Binding{})
}

func modelExpr984(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr985(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr983(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr984}, {Name: "entries", Expr: modelExpr985}}, []modelvalue.Binding{})
}

func modelExpr987(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr988(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr986(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr987}, {Name: "entries", Expr: modelExpr988}}, []modelvalue.Binding{})
}

func modelExpr990(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr991(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr989(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr990}, {Name: "entries", Expr: modelExpr991}}, []modelvalue.Binding{})
}

func modelExpr993(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr994(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr992(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr993}, {Name: "entries", Expr: modelExpr994}}, []modelvalue.Binding{})
}

func modelExpr976(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr977}, {Name: "folders", Expr: modelExpr978}, {Name: "modules", Expr: modelExpr983}, {Name: "internalParts", Expr: modelExpr986}, {Name: "interfaces", Expr: modelExpr989}, {Name: "dependencies", Expr: modelExpr992}}, []modelvalue.Binding{})
}

func modelExpr958(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr959, modelExpr976)
}

func modelExpr956(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr957}, {Name: "components", Expr: modelExpr958}}, []modelvalue.Binding{})
}

func modelExpr995(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Unknown", nil
}

func modelExpr996(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr998(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr999(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1000(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr1001(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Unknown", nil
}

func modelExpr1002(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1003(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1004(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1005(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1006(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1007(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1008(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr997(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr998}, {Name: "hasFailure", Expr: modelExpr999}, {Name: "why", Expr: modelExpr1000}, {Name: "selection", Expr: modelExpr1001}, {Name: "categories", Expr: modelExpr1002}, {Name: "correctUse", Expr: modelExpr1003}, {Name: "folders", Expr: modelExpr1004}, {Name: "modules", Expr: modelExpr1005}, {Name: "internalParts", Expr: modelExpr1006}, {Name: "interfaces", Expr: modelExpr1007}, {Name: "dependencies", Expr: modelExpr1008}}, []modelvalue.Binding{})
}

func modelExpr955(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr956}, {Name: "selectionKey", Expr: modelExpr995}, {Name: "intendedUse", Expr: modelExpr996}, {Name: "expected", Expr: modelExpr997}}, []modelvalue.Binding{})
}

var modelConstant10 = modelvalue.Constant(modelExpr955)

func modelExpr954(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant10(scope)
}

var modelConstant11 = modelvalue.Constant(modelExpr673)

func modelExpr1009(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelConstant11(scope)
}

func modelExpr953(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationRetry::RetryExample", []modelvalue.Binding{{Name: "initial", Expr: modelExpr954}, {Name: "corrected", Expr: modelExpr1009}}, []modelvalue.Binding{})
}

func modelExpr1012(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1014(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr1016(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1018(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "src", nil
}

func modelExpr1019(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "tests", nil
}

func modelExpr1017(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1018, modelExpr1019)
}

func modelExpr1015(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1016}, {Name: "entries", Expr: modelExpr1017}}, []modelvalue.Binding{})
}

func modelExpr1021(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1022(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr1020(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1021}, {Name: "entries", Expr: modelExpr1022}}, []modelvalue.Binding{})
}

func modelExpr1024(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1025(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Worker", nil
}

func modelExpr1023(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1024}, {Name: "entries", Expr: modelExpr1025}}, []modelvalue.Binding{})
}

func modelExpr1027(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1028(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1026(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1027}, {Name: "entries", Expr: modelExpr1028}}, []modelvalue.Binding{})
}

func modelExpr1030(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1031(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Base", nil
}

func modelExpr1029(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::CategoryEvidence", []modelvalue.Binding{{Name: "complete", Expr: modelExpr1030}, {Name: "entries", Expr: modelExpr1031}}, []modelvalue.Binding{})
}

func modelExpr1013(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentEvidence", []modelvalue.Binding{{Name: "selectionKey", Expr: modelExpr1014}, {Name: "folders", Expr: modelExpr1015}, {Name: "modules", Expr: modelExpr1020}, {Name: "internalParts", Expr: modelExpr1023}, {Name: "interfaces", Expr: modelExpr1026}, {Name: "dependencies", Expr: modelExpr1029}}, []modelvalue.Binding{})
}

func modelExpr1011(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::SubmittedModel", []modelvalue.Binding{{Name: "readable", Expr: modelExpr1012}, {Name: "components", Expr: modelExpr1013}}, []modelvalue.Binding{})
}

func modelExpr1032(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "Core", nil
}

func modelExpr1033(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "setup", nil
}

func modelExpr1035(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1036(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1037(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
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

func modelExpr1041(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1042(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1043(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1044(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1045(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1034(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr1035}, {Name: "hasFailure", Expr: modelExpr1036}, {Name: "why", Expr: modelExpr1037}, {Name: "selection", Expr: modelExpr1038}, {Name: "categories", Expr: modelExpr1039}, {Name: "correctUse", Expr: modelExpr1040}, {Name: "folders", Expr: modelExpr1041}, {Name: "modules", Expr: modelExpr1042}, {Name: "internalParts", Expr: modelExpr1043}, {Name: "interfaces", Expr: modelExpr1044}, {Name: "dependencies", Expr: modelExpr1045}}, []modelvalue.Binding{})
}

func modelExpr1010(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::VerificationExample", []modelvalue.Binding{{Name: "modelInput", Expr: modelExpr1011}, {Name: "selectionKey", Expr: modelExpr1032}, {Name: "intendedUse", Expr: modelExpr1033}, {Name: "expected", Expr: modelExpr1034}}, []modelvalue.Binding{})
}

func modelExpr1047(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1048(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "accepted", nil
}

func modelExpr1049(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "", nil
}

func modelExpr1046(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC01Simulation::UC01SimulationEvidence", []modelvalue.Binding{{Name: "scenario", Expr: modelExpr1047}, {Name: "outcome", Expr: modelExpr1048}, {Name: "reason", Expr: modelExpr1049}}, []modelvalue.Binding{})
}

func modelExpr1050(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1051(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "blocked", nil
}

func modelExpr1052(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1053(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario evidence is for a different revision", nil
}

func modelExpr1054(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1055(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr1056(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1057(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution timed out", nil
}

func modelExpr1058(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1059(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr1060(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1061(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "scenario execution is unavailable", nil
}

func modelExpr1062(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1063(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "failed", nil
}

func modelExpr1064(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "runEvidence")
}

func modelExpr1065(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agreed simulation did not complete with expected behaviour", nil
}

func modelExpr1069(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1068(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr1069)
}

func modelExpr1070(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "completed", nil
}

func modelExpr1067(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "!=", modelExpr1068, modelExpr1070)
}

func modelExpr1073(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1072(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expectedBehaviourObserved", modelExpr1073)
}

func modelExpr1071(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1072)
}

func modelExpr1066(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "or", modelExpr1067, modelExpr1071)
}

func modelExpr1076(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1075(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr1076)
}

func modelExpr1077(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unavailable", nil
}

func modelExpr1074(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1075, modelExpr1077)
}

func modelExpr1080(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1079(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "disposition", modelExpr1080)
}

func modelExpr1081(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "timedOut", nil
}

func modelExpr1078(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1079, modelExpr1081)
}

func modelExpr1088(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr1087(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr1088)
}

func modelExpr1090(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr1089(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "stageName", modelExpr1090)
}

func modelExpr1086(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1087, modelExpr1089)
}

func modelExpr1093(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr1092(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr1093)
}

func modelExpr1095(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr1094(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "revisionKey", modelExpr1095)
}

func modelExpr1091(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1092, modelExpr1094)
}

func modelExpr1085(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1086, modelExpr1091)
}

func modelExpr1098(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "left")
}

func modelExpr1097(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr1098)
}

func modelExpr1100(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "right")
}

func modelExpr1099(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fingerprint", modelExpr1100)
}

func modelExpr1096(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1097, modelExpr1099)
}

func modelExpr1084(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1085, modelExpr1096)
}

func modelCalc0(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1084)
}

func modelExpr1102(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requested")
}

func modelExpr1101(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedRevision", modelExpr1102)
}

func modelExpr1103(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetRevision")
}

func modelExpr1083(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc0(scope, []modelvalue.Binding{{Name: "left", Expr: modelExpr1101}, {Name: "right", Expr: modelExpr1103}})
}

func modelExpr1082(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1083)
}

func modelExpr1105(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "requester")
}

func modelExpr1106(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "engineer", nil
}

func modelExpr1104(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1105, modelExpr1106)
}

func modelExpr1107(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1108(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1109(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scenario")
}

func modelExpr1110(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRevision")
}

func modelExpr1112(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "executeRequestedSimulation")
}

func modelExpr1111(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "runEvidence", modelExpr1112)
}

func modelExpr1113(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "agent", nil
}

func modelExpr1115(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr1114(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readable", modelExpr1115)
}

func modelExpr1118(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr1117(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1118)
}

func modelExpr1119(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1116(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1117, modelExpr1119)
}

func modelExpr1121(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr1122(scope modelvalue.Scope) (modelvalue.Value, error) {
	return int64(1), nil
}

func modelExpr1120(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "index", modelExpr1121, modelExpr1122)
}

func modelExpr1126(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "matches")
}

func modelExpr1125(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1126)
}

func modelExpr1127(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "no matching component", nil
}

func modelExpr1128(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "multiple matching components", nil
}

func modelExpr1124(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1125, modelExpr1127, modelExpr1128)
}

func modelExpr1129(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr1130(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1123(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr1124}, {Name: "unresolvedSelection", Expr: modelExpr1129}, {Name: "unresolvedCategories", Expr: modelExpr1130}}, []modelvalue.Binding{})
}

func modelExpr1132(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr1133(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1134(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1131(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr1132}, {Name: "unresolvedSelection", Expr: modelExpr1133}, {Name: "unresolvedCategories", Expr: modelExpr1134}}, []modelvalue.Binding{})
}

func modelExpr1137(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submittedModel")
}

func modelExpr1136(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr1137)
}

func modelExpr1141(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "candidate")
}

func modelExpr1140(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr1141)
}

func modelExpr1142(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selection")
}

func modelExpr1139(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1140, modelExpr1142)
}

func modelExpr1138(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1139(scope)
}

func modelExpr1135(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "candidate", modelExpr1136, modelExpr1138)
}

func modelExpr1144(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr1143(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1144)
}

func modelExpr1150(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1149(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr1150)
}

func modelExpr1148(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1149)
}

func modelExpr1151(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1152(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "folders", nil
}

func modelExpr1147(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1148, modelExpr1151, modelExpr1152)
}

func modelExpr1156(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1155(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1156)
}

func modelExpr1154(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1155)
}

func modelExpr1157(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1158(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "modules", nil
}

func modelExpr1153(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1154, modelExpr1157, modelExpr1158)
}

func modelExpr1162(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1161(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr1162)
}

func modelExpr1160(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1161)
}

func modelExpr1163(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1164(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "internal parts", nil
}

func modelExpr1159(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1160, modelExpr1163, modelExpr1164)
}

func modelExpr1168(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1167(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr1168)
}

func modelExpr1166(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1167)
}

func modelExpr1169(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1170(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "interfaces", nil
}

func modelExpr1165(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1166, modelExpr1169, modelExpr1170)
}

func modelExpr1174(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1173(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr1174)
}

func modelExpr1172(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "complete", modelExpr1173)
}

func modelExpr1175(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1176(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "dependencies", nil
}

func modelExpr1171(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1172, modelExpr1175, modelExpr1176)
}

func modelExpr1146(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1147, modelExpr1153, modelExpr1159, modelExpr1165, modelExpr1171)
}

func modelCalc1(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1146)
}

func modelExpr1177(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1145(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc1(scope, []modelvalue.Binding{{Name: "component", Expr: modelExpr1177}})
}

func modelExpr1179(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unresolved categories", nil
}

func modelExpr1180(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1181(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "unresolved")
}

func modelExpr1178(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::GenerationFailure", []modelvalue.Binding{{Name: "reason", Expr: modelExpr1179}, {Name: "unresolvedSelection", Expr: modelExpr1180}, {Name: "unresolvedCategories", Expr: modelExpr1181}}, []modelvalue.Binding{})
}

func modelExpr1183(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "purpose")
}

func modelExpr1186(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1185(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr1186)
}

func modelExpr1184(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr1185)
}

func modelExpr1189(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1188(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1189)
}

func modelExpr1187(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr1188)
}

func modelExpr1192(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1191(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr1192)
}

func modelExpr1190(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr1191)
}

func modelExpr1195(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1194(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr1195)
}

func modelExpr1193(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr1194)
}

func modelExpr1198(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1197(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr1198)
}

func modelExpr1196(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "entries", modelExpr1197)
}

func modelExpr1182(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03Structure::ComponentStructure", []modelvalue.Binding{{Name: "intendedUse", Expr: modelExpr1183}, {Name: "folders", Expr: modelExpr1184}, {Name: "modules", Expr: modelExpr1187}, {Name: "internalParts", Expr: modelExpr1190}, {Name: "interfaces", Expr: modelExpr1193}, {Name: "dependencies", Expr: modelExpr1196}}, []modelvalue.Binding{})
}

func modelExpr1201(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr1200(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1201)
}

func modelExpr1203(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr1202(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1203)
}

func modelExpr1199(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1200, modelExpr1202)
}

func modelExpr1205(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1204(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1205)
}

func modelExpr1207(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1206(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1207)
}

func modelExpr1209(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1208(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr1209)
}

func modelExpr1211(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1210(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "submittedModel", modelExpr1211)
}

func modelExpr1213(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1212(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr1213)
}

func modelExpr1214(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1217(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "structure")
}

func modelExpr1216(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1217)
}

func modelExpr1219(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "failure")
}

func modelExpr1218(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1219)
}

func modelExpr1215(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1216, modelExpr1218)
}

func modelExpr1221(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observe")
}

func modelExpr1220(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedReply", modelExpr1221)
}

func modelExpr1223(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr1222(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasStructure", modelExpr1223)
}

func modelExpr1225(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr1224(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "categories", modelExpr1225)
}

func modelExpr1227(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr1226(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1227)
}

func modelExpr1228(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1229(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1232(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr1231(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1232)
}

func modelExpr1233(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr1248(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1247(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasStructure", modelExpr1248)
}

func modelExpr1250(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1249(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasStructure", modelExpr1250)
}

func modelExpr1246(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1247, modelExpr1249)
}

func modelExpr1253(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1252(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasFailure", modelExpr1253)
}

func modelExpr1255(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1254(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasFailure", modelExpr1255)
}

func modelExpr1251(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1252, modelExpr1254)
}

func modelExpr1245(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1246, modelExpr1251)
}

func modelExpr1260(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1259(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1260)
}

func modelExpr1262(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1261(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "size", modelExpr1262)
}

func modelExpr1258(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1259, modelExpr1261)
}

func modelExpr1264(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1267(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1268(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identity")
}

func modelExpr1266(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "includes", modelExpr1267, modelExpr1268)
}

func modelExpr1265(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1266(scope)
}

func modelExpr1263(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "forAll", "identity", modelExpr1264, modelExpr1265)
}

func modelExpr1257(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1258, modelExpr1263)
}

func modelCalc3(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1257)
}

func modelExpr1270(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1269(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "why", modelExpr1270)
}

func modelExpr1272(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1271(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "why", modelExpr1272)
}

func modelExpr1256(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1269}, {Name: "expected", Expr: modelExpr1271}})
}

func modelExpr1244(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1245, modelExpr1256)
}

func modelExpr1275(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1274(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr1275)
}

func modelExpr1277(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1276(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selection", modelExpr1277)
}

func modelExpr1273(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1274}, {Name: "expected", Expr: modelExpr1276}})
}

func modelExpr1243(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1244, modelExpr1273)
}

func modelExpr1280(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1279(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "categories", modelExpr1280)
}

func modelExpr1282(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1281(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "categories", modelExpr1282)
}

func modelExpr1278(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1279}, {Name: "expected", Expr: modelExpr1281}})
}

func modelExpr1242(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1243, modelExpr1278)
}

func modelExpr1285(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1284(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "correctUse", modelExpr1285)
}

func modelExpr1287(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1286(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "correctUse", modelExpr1287)
}

func modelExpr1283(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1284, modelExpr1286)
}

func modelExpr1241(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1242, modelExpr1283)
}

func modelExpr1290(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1289(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr1290)
}

func modelExpr1292(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1291(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr1292)
}

func modelExpr1288(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1289}, {Name: "expected", Expr: modelExpr1291}})
}

func modelExpr1240(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1241, modelExpr1288)
}

func modelExpr1295(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1294(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1295)
}

func modelExpr1297(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1296(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1297)
}

func modelExpr1293(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1294}, {Name: "expected", Expr: modelExpr1296}})
}

func modelExpr1239(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1240, modelExpr1293)
}

func modelExpr1300(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1299(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr1300)
}

func modelExpr1302(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1301(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr1302)
}

func modelExpr1298(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1299}, {Name: "expected", Expr: modelExpr1301}})
}

func modelExpr1238(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1239, modelExpr1298)
}

func modelExpr1305(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1304(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr1305)
}

func modelExpr1307(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1306(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr1307)
}

func modelExpr1303(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1304}, {Name: "expected", Expr: modelExpr1306}})
}

func modelExpr1237(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1238, modelExpr1303)
}

func modelExpr1310(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "actual")
}

func modelExpr1309(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr1310)
}

func modelExpr1312(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "expected")
}

func modelExpr1311(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr1312)
}

func modelExpr1308(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc3(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1309}, {Name: "expected", Expr: modelExpr1311}})
}

func modelExpr1236(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1237, modelExpr1308)
}

func modelCalc2(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1236)
}

func modelExpr1313(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "observedReply")
}

func modelExpr1315(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1314(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1315)
}

func modelExpr1235(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1313}, {Name: "expected", Expr: modelExpr1314}})
}

func modelExpr1316(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr1317(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr1234(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1235, modelExpr1316, modelExpr1317)
}

func modelExpr1230(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1231, modelExpr1233, modelExpr1234)
}

func modelExpr1321(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1320(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1321)
}

func modelExpr1319(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1320)
}

func modelExpr1324(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1323(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1324)
}

func modelExpr1322(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1323)
}

func modelExpr1328(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1327(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1328)
}

func modelExpr1326(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1327)
}

func modelExpr1331(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1330(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1331)
}

func modelExpr1329(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reason", modelExpr1330)
}

func modelExpr1332(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1325(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1326, modelExpr1329, modelExpr1332)
}

func modelExpr1336(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1335(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1336)
}

func modelExpr1334(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1335)
}

func modelExpr1339(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1338(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1339)
}

func modelExpr1337(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedSelection", modelExpr1338)
}

func modelExpr1340(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1333(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1334, modelExpr1337, modelExpr1340)
}

func modelExpr1344(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1343(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1344)
}

func modelExpr1342(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1343)
}

func modelExpr1347(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1346(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1347)
}

func modelExpr1345(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "unresolvedCategories", modelExpr1346)
}

func modelExpr1348(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1341(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1342, modelExpr1345, modelExpr1348)
}

func modelExpr1352(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1351(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1352)
}

func modelExpr1350(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1351)
}

func modelExpr1356(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1355(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1356)
}

func modelExpr1354(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr1355)
}

func modelExpr1358(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1357(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr1358)
}

func modelExpr1353(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "==", modelExpr1354, modelExpr1357)
}

func modelExpr1359(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1349(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1350, modelExpr1353, modelExpr1359)
}

func modelExpr1363(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1362(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1363)
}

func modelExpr1361(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1362)
}

func modelExpr1366(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1365(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1366)
}

func modelExpr1364(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "folders", modelExpr1365)
}

func modelExpr1367(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1360(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1361, modelExpr1364, modelExpr1367)
}

func modelExpr1371(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1370(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1371)
}

func modelExpr1369(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1370)
}

func modelExpr1374(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1373(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1374)
}

func modelExpr1372(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modules", modelExpr1373)
}

func modelExpr1375(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1368(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1369, modelExpr1372, modelExpr1375)
}

func modelExpr1379(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1378(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1379)
}

func modelExpr1377(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1378)
}

func modelExpr1382(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1381(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1382)
}

func modelExpr1380(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "internalParts", modelExpr1381)
}

func modelExpr1383(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1376(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1377, modelExpr1380, modelExpr1383)
}

func modelExpr1387(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1386(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1387)
}

func modelExpr1385(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1386)
}

func modelExpr1390(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1389(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1390)
}

func modelExpr1388(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "interfaces", modelExpr1389)
}

func modelExpr1391(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1384(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1385, modelExpr1388, modelExpr1391)
}

func modelExpr1395(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1394(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1395)
}

func modelExpr1393(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1394)
}

func modelExpr1398(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "exercise")
}

func modelExpr1397(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1398)
}

func modelExpr1396(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "dependencies", modelExpr1397)
}

func modelExpr1399(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1392(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1393, modelExpr1396, modelExpr1399)
}

func modelExpr1318(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC03VerificationExamples::ReplyObservation", []modelvalue.Binding{{Name: "hasStructure", Expr: modelExpr1319}, {Name: "hasFailure", Expr: modelExpr1322}, {Name: "why", Expr: modelExpr1325}, {Name: "selection", Expr: modelExpr1333}, {Name: "categories", Expr: modelExpr1341}, {Name: "correctUse", Expr: modelExpr1349}, {Name: "folders", Expr: modelExpr1360}, {Name: "modules", Expr: modelExpr1368}, {Name: "internalParts", Expr: modelExpr1376}, {Name: "interfaces", Expr: modelExpr1384}, {Name: "dependencies", Expr: modelExpr1392}}, []modelvalue.Binding{})
}

func modelExpr1401(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1400(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "intendedUse", modelExpr1401)
}

func modelExpr1403(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1402(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelInput", modelExpr1403)
}

func modelExpr1405(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "example")
}

func modelExpr1404(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "selectionKey", modelExpr1405)
}

func modelExpr1407(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "pair")
}

func modelExpr1406(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "initial", modelExpr1407)
}

func modelExpr1409(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "firstSubmission")
}

func modelExpr1408(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedReply", modelExpr1409)
}

func modelExpr1411(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "secondSubmission")
}

func modelExpr1410(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "observedReply", modelExpr1411)
}

func modelExpr1414(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "initialReply")
}

func modelExpr1413(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1414)
}

func modelExpr1416(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "correctedReply")
}

func modelExpr1415(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1416)
}

func modelExpr1412(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1413, modelExpr1415)
}

func modelExpr1418(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "pair")
}

func modelExpr1417(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "corrected", modelExpr1418)
}

func modelExpr1421(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "captureComplete")
}

func modelExpr1420(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1421)
}

func modelExpr1422(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "inconclusive", nil
}

func modelExpr1427(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "initialReply")
}

func modelExpr1426(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "hasFailure", modelExpr1427)
}

func modelExpr1429(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "initialReply")
}

func modelExpr1432(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "pair")
}

func modelExpr1431(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "initial", modelExpr1432)
}

func modelExpr1430(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1431)
}

func modelExpr1428(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1429}, {Name: "expected", Expr: modelExpr1430}})
}

func modelExpr1425(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1426, modelExpr1428)
}

func modelExpr1434(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "correctedReply")
}

func modelExpr1437(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "pair")
}

func modelExpr1436(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "corrected", modelExpr1437)
}

func modelExpr1435(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "expected", modelExpr1436)
}

func modelExpr1433(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc2(scope, []modelvalue.Binding{{Name: "actual", Expr: modelExpr1434}, {Name: "expected", Expr: modelExpr1435}})
}

func modelExpr1424(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1425, modelExpr1433)
}

func modelExpr1438(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "pass", nil
}

func modelExpr1439(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "fail", nil
}

func modelExpr1423(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1424, modelExpr1438, modelExpr1439)
}

func modelExpr1419(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1420, modelExpr1422, modelExpr1423)
}

func modelExpr1442(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr1441(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr1442)
}

func modelExpr1440(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1441)
}

func modelExpr1444(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr1443(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "component", modelExpr1444)
}

func modelExpr1445(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "intendedUse")
}

func modelExpr1446(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "selectionKey")
}

func modelExpr1447(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "modelInput")
}

func modelExpr1449(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr1448(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "structure", modelExpr1449)
}

func modelExpr1451(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "assessCategories")
}

func modelExpr1450(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1451)
}

func modelExpr1453(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "identify")
}

func modelExpr1452(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "failure", modelExpr1453)
}

func modelExpr1456(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr1455(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1456)
}

func modelExpr1458(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr1457(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1458)
}

func modelExpr1454(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1455, modelExpr1457)
}

func modelExpr1460(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1459(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "scaffold", modelExpr1460)
}

func modelExpr1462(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1461(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blocker", modelExpr1462)
}

func modelExpr1463(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submission")
}

func modelExpr1466(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "scaffold")
}

func modelExpr1465(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1466)
}

func modelExpr1468(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "blocker")
}

func modelExpr1467(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1468)
}

func modelExpr1464(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1465, modelExpr1467)
}

func modelExpr1471(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr1470(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr1471)
}

func modelExpr1469(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1470)
}

func modelExpr1474(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr1473(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr1474)
}

func modelExpr1472(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1473)
}

func modelExpr1478(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr1477(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "components", modelExpr1478)
}

func modelExpr1483(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1482(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "owningComponents", modelExpr1483)
}

func modelExpr1485(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "component")
}

func modelExpr1484(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "componentName", modelExpr1485)
}

func modelExpr1481(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1482, modelExpr1484)
}

func modelExpr1480(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::DirectoryPlacement", []modelvalue.Binding{{Name: "segments", Expr: modelExpr1481}}, []modelvalue.Binding{})
}

func modelExpr1479(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1480(scope)
}

func modelExpr1476(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "component", modelExpr1477, modelExpr1479)
}

func modelExpr1475(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC04Workflow::RepositoryScaffold", []modelvalue.Binding{{Name: "directories", Expr: modelExpr1476}}, []modelvalue.Binding{})
}

func modelExpr1487(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr1486(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutDiagnostic", modelExpr1487)
}

func modelExpr1489(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "submitted")
}

func modelExpr1488(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "readDiagnostic", modelExpr1489)
}

func modelExpr1491(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "deriveScaffold")
}

func modelExpr1490(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "layoutResult", modelExpr1491)
}

func modelExpr1493(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr1492(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1493)
}

func modelExpr1495(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1494(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1495)
}

func modelExpr1497(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr1501(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1500(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr1501)
}

func modelExpr1503(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1502(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fullFileKeys", modelExpr1503)
}

func modelExpr1505(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1504(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr1505)
}

func modelExpr1499(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1500, modelExpr1502, modelExpr1504)
}

func modelExpr1498(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1499(scope)
}

func modelExpr1496(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "collect", "p", modelExpr1497, modelExpr1498)
}

func modelExpr1507(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr1512(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1511(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr1512)
}

func modelExpr1510(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1511)
}

func modelExpr1515(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1514(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr1515)
}

func modelExpr1513(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1514)
}

func modelExpr1509(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1510, modelExpr1513)
}

func modelExpr1508(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1509(scope)
}

func modelExpr1506(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1507, modelExpr1508)
}

func modelExpr1516(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1518(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1517(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "partName", modelExpr1518)
}

func modelExpr1519(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1521(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "gaps")
}

func modelExpr1520(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "missingDependencies", modelExpr1521)
}

func modelExpr1522(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1523(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "supported")
}

func modelExpr1524(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1525(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "targetLanguage")
}

func modelExpr1526(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1529(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr1533(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "p")
}

func modelExpr1532(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "behaviourAndDependenciesSpecified", modelExpr1533)
}

func modelExpr1531(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1532)
}

func modelExpr1530(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelExpr1531(scope)
}

func modelExpr1528(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Collect(scope, "select", "p", modelExpr1529, modelExpr1530)
}

func modelExpr1527(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "fallbackFileKeys", modelExpr1528)
}

func modelExpr1534(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1535(scope modelvalue.Scope) (modelvalue.Value, error) {
	return true, nil
}

func modelExpr1537(scope modelvalue.Scope) (modelvalue.Value, error) {
	return false, nil
}

func modelExpr1536(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr1537}})
}

func modelExpr1538(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1541(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "parts")
}

func modelExpr1540(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1541)
}

func modelExpr1542(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "empty generation scope", nil
}

func modelExpr1543(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "model gaps", nil
}

func modelExpr1539(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1540, modelExpr1542, modelExpr1543)
}

func modelExpr1548(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1547(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1548)
}

func modelExpr1551(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "result")
}

func modelExpr1550(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr1551)
}

func modelExpr1549(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1550)
}

func modelExpr1546(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1547, modelExpr1549)
}

func modelCalc4(scope modelvalue.Scope, args []modelvalue.Binding) (modelvalue.Value, error) {
	return modelvalue.Calculate(scope, args, []modelvalue.Binding{}, modelExpr1546)
}

func modelExpr1552(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1545(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr1552}})
}

func modelExpr1554(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1553(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1554)
}

func modelExpr1544(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1545, modelExpr1553)
}

func modelExpr1557(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1556(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelCalc4(scope, []modelvalue.Binding{{Name: "result", Expr: modelExpr1557}})
}

func modelExpr1560(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1559(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "incomplete", modelExpr1560)
}

func modelExpr1558(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "not", modelExpr1559)
}

func modelExpr1555(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1556, modelExpr1558)
}

func modelExpr1562(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "run")
}

func modelExpr1561(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1562)
}

func modelExpr1563(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "currentRequest")
}

func modelExpr1567(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1566(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1567)
}

func modelExpr1570(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1569(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "returnedFiles", modelExpr1570)
}

func modelExpr1568(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "isEmpty", modelExpr1569)
}

func modelExpr1565(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1566, modelExpr1568)
}

func modelExpr1573(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "reply")
}

func modelExpr1572(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "blockers", modelExpr1573)
}

func modelExpr1571(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "notEmpty", modelExpr1572)
}

func modelExpr1564(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1565, modelExpr1571)
}

func modelExpr1574(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1577(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1576(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr1577)
}

func modelExpr1579(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1578(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr1579)
}

func modelExpr1575(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "and", modelExpr1576, modelExpr1578)
}

func modelExpr1581(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1580(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "parts", modelExpr1581)
}

func modelExpr1583(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1582(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "targetLanguage", modelExpr1583)
}

func modelExpr1588(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1587(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "modelReadable", modelExpr1588)
}

func modelExpr1589(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1590(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unreadable model", nil
}

func modelExpr1586(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1587, modelExpr1589, modelExpr1590)
}

func modelExpr1593(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "request")
}

func modelExpr1592(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "languageUsable", modelExpr1593)
}

func modelExpr1594(scope modelvalue.Scope) (modelvalue.Value, error) {
	return nil, nil
}

func modelExpr1595(scope modelvalue.Scope) (modelvalue.Value, error) {
	return "unusable target language", nil
}

func modelExpr1591(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, "if", modelExpr1592, modelExpr1594, modelExpr1595)
}

func modelExpr1585(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Apply(scope, ",", modelExpr1586, modelExpr1591)
}

func modelExpr1584(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Construct(scope, "SysengUC05Evidence::GenerationReply", []modelvalue.Binding{{Name: "blockers", Expr: modelExpr1585}}, []modelvalue.Binding{{Name: "incomplete", Expr: modelExpr1537}})
}

func modelExpr1597(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Read(scope, "generate")
}

func modelExpr1596(scope modelvalue.Scope) (modelvalue.Value, error) {
	return modelvalue.Project(scope, "reply", modelExpr1597)
}

func verificationProgram() (*modelruntime.Program, error) {
	return modelruntime.Load("{\"actions\": {\"SysengUC01Simulation::ExecuteSimulation\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}], \"finals\": [2], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::ExecuteSimulation\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___400_pvalue\"}}, {\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400_pcondition\"}, \"else\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"statements\": [{\"condition\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400_pcondition\"}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2182+311\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2304+189\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1947+546\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#2012+169\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1723+770\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1785+161\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___401___400___400___401_pvalue\"}}]}}]}, \"kind\": \"if\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\", \"then\": {\"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"statements\": [{\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_ptarget_pa0\"}, \"text\": \"runEvidence.outcome\"}, \"kind\": \"assign\", \"name\": \"outcome\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___400_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_ptarget_pa0\"}, \"text\": \"runEvidence.reason\"}, \"kind\": \"assign\", \"name\": \"reason\", \"scope\": \"model/behaviour/workflows/UC01/simulations/UC01_simulation.sysml#1545+177\", \"value\": {\"id\": \"SysengUC01Simulation__ExecuteSimulation__runScenario___401___400___401_pvalue\"}}]}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"accepted\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::accepted\"}, {\"name\": \"blocked\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::blocked\"}, {\"name\": \"completed\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::completed\"}, {\"name\": \"disposition\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::disposition\"}, {\"name\": \"expectedBehaviourObserved\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::expectedBehaviourObserved\"}, {\"name\": \"failed\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::failed\"}, {\"name\": \"observedRevision\", \"symbol\": \"SysengUC01Simulation::UC01AgreedScenario::observedRevision\"}, {\"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::requested\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::targetRevision\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::timedOut\"}, {\"name\": \"timedOut\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::timedOut\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Drafts::UC01Outcome::unavailable\"}, {\"name\": \"unavailable\", \"symbol\": \"SysengUC01Simulation::UC01ExecutionState::unavailable\"}], \"writes\": [{\"name\": \"outcome\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::outcome\"}, {\"name\": \"reason\", \"symbol\": \"SysengUC01Simulation::UC01SimulationEvidence::reason\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"runScenario\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation::runScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"runEvidence\", \"scope\": \"SysengUC01Simulation::ExecuteSimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"]}], \"scope\": \"SysengUC01Simulation::ExecuteSimulation\"}, \"SysengUC01Simulation::RunEarlySimulation\": {\"attributes\": [{\"name\": \"requester\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 3, \"target\": 5}, {\"source\": 4, \"target\": 3}, {\"guard\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation___4014_pguard\"}, \"source\": 5, \"target\": 0}, {\"else\": true, \"source\": 5, \"target\": 2}], \"finals\": [2], \"initial\": 4, \"kind\": \"actionDef\", \"name\": \"SysengUC01Simulation::RunEarlySimulation\", \"nodes\": [{\"features\": [{\"direction\": \"in\", \"name\": \"requested\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__requested_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__executeRequestedSimulation__targetRevision_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::currentRevision\"}, {\"name\": \"scenario\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::scenario\"}], \"writes\": [{\"local\": true, \"name\": \"requested\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::requested\"}, {\"name\": \"runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"targetRevision\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation::targetRevision\"}]}, \"id\": 0, \"kind\": \"action usage\", \"name\": \"executeRequestedSimulation\", \"performs\": [\"SysengUC01Simulation::ExecuteSimulation\"], \"scope\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__reportScenario___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"executeRequestedSimulation\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::executeRequestedSimulation\"}, {\"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}, {\"local\": true, \"name\": \"runEvidence\", \"symbol\": \"SysengUC01Simulation::ExecuteSimulation::runEvidence\"}], \"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"reportScenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::reportScenario\"}, {\"footprint\": {}, \"id\": 2, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"earlyEvidence\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\", \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__clearPrevious___400_pvalue\"}}], \"footprint\": {\"writes\": [{\"name\": \"earlyEvidence\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::earlyEvidence\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"clearPrevious\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation::clearPrevious\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {\"reads\": [{\"name\": \"engineer\", \"symbol\": \"SysengUC01Drafts::UC01Actor::engineer\"}, {\"name\": \"requester\", \"symbol\": \"SysengUC01Simulation::RunEarlySimulation::requester\"}]}, \"id\": 5, \"kind\": \"decision\", \"name\": \"requestRoute\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"requester\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01Actor\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__requester_pvalue\"}}, {\"direction\": \"in\", \"name\": \"scenario\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01AgreedScenario\"]}, {\"direction\": \"in\", \"name\": \"currentRevision\", \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Drafts::UC01RevisionBinding\"]}, {\"direction\": \"out\", \"name\": \"earlyEvidence\", \"optional\": true, \"scope\": \"SysengUC01Simulation::RunEarlySimulation\", \"types\": [\"SysengUC01Simulation::UC01SimulationEvidence\"], \"value\": {\"id\": \"SysengUC01Simulation__RunEarlySimulation__earlyEvidence_pvalue\"}}], \"scope\": \"SysengUC01Simulation::RunEarlySimulation\"}, \"SysengUC03Admission::IdentifyComponent\": {\"attributes\": [{\"name\": \"selection\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"matches\", \"optional\": true, \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC03Admission__IdentifyComponent___4019_pguard\"}, \"source\": 6, \"target\": 9}, {\"else\": true, \"source\": 6, \"target\": 7}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}], \"finals\": [4, 8, 10], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Admission::IdentifyComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkReadability\", \"scope\": \"SysengUC03Admission::IdentifyComponent::checkReadability\"}, {\"footprint\": {\"reads\": [{\"name\": \"readable\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"modelRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportUnreadable___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportUnreadable\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportUnreadable\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"matches\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__resolveSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"candidate\"}, {\"name\": \"components\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}, {\"name\": \"selectionKey\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::submittedModel\"}], \"writes\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"resolveSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::resolveSelection\"}, {\"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"selectionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__reportSelection___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::selection\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::failure\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::reportSelection\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"component\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\", \"value\": {\"id\": \"SysengUC03Admission__IdentifyComponent__acceptSelection___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"matches\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::matches\"}], \"writes\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Admission::IdentifyComponent::component\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"acceptSelection\", \"scope\": \"SysengUC03Admission::IdentifyComponent::acceptSelection\"}, {\"footprint\": {}, \"id\": 10, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"component\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Admission::IdentifyComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Admission::IdentifyComponent\"}, \"SysengUC03Assessment::AssessComponent\": {\"attributes\": [{\"name\": \"purpose\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"name\": \"unresolved\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Assessment__AssessComponent___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}], \"finals\": [4, 6], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Assessment::AssessComponent\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"unresolved\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__checkMemberships___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}], \"writes\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkMemberships\", \"scope\": \"SysengUC03Assessment::AssessComponent::checkMemberships\"}, {\"footprint\": {\"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"categoryRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__reportCategories___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"unresolved\", \"symbol\": \"SysengUC03Assessment::AssessComponent::unresolved\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportCategories\", \"scope\": \"SysengUC03Assessment::AssessComponent::reportCategories\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\", \"value\": {\"id\": \"SysengUC03Assessment__AssessComponent__returnStructure___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\", \"symbol\": \"SysengUC03Assessment::AssessComponent::component\"}, {\"name\": \"dependencies\"}, {\"name\": \"entries\"}, {\"name\": \"folders\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"purpose\", \"symbol\": \"SysengUC03Assessment::AssessComponent::purpose\"}], \"writes\": [{\"name\": \"structure\", \"symbol\": \"SysengUC03Assessment::AssessComponent::structure\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"returnStructure\", \"scope\": \"SysengUC03Assessment::AssessComponent::returnStructure\"}, {\"footprint\": {}, \"id\": 6, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"]}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Assessment::AssessComponent\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Assessment::AssessComponent\"}, \"SysengUC03VerificationExecutionCases::CheckBlockedGenerationReport\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationExecutionCases::CheckBlockedGenerationReport\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"], \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__observe__example_pvalue\"}}], \"id\": 1, \"kind\": \"action usage\", \"name\": \"observe\", \"performs\": [\"SysengUC03VerificationObservation::ObserveSubmission\"], \"scope\": \"SysengUC03VerificationExecution::ExerciseWorkflow::observe\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedStructure\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedCategories\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedModules\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___404_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"capture\", \"scope\": \"SysengUC03VerificationExecution::ExerciseWorkflow::capture\"}, {\"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"observedStructure\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedCategories\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedModules\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC03VerificationExecutionCases::CheckBlockedGenerationReport\"}, \"SysengUC03VerificationExecutionCases::CheckReturnedComponentStructure\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationExecutionCases::CheckReturnedComponentStructure\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"], \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__observe__example_pvalue\"}}], \"id\": 1, \"kind\": \"action usage\", \"name\": \"observe\", \"performs\": [\"SysengUC03VerificationObservation::ObserveSubmission\"], \"scope\": \"SysengUC03VerificationExecution::ExerciseWorkflow::observe\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedStructure\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedCategories\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___402_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"observedModules\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___403_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__capture___404_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"capture\", \"scope\": \"SysengUC03VerificationExecution::ExerciseWorkflow::capture\"}, {\"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"observedStructure\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedCategories\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"many\": true, \"name\": \"observedModules\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC03VerificationExecution__ExerciseWorkflow__verdict_pvalue\"}}], \"scope\": \"SysengUC03VerificationExecutionCases::CheckReturnedComponentStructure\"}, \"SysengUC03VerificationObservation::ObserveSubmission\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"beginScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::beginScope\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__exercise__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"intendedUse\"}, {\"name\": \"modelInput\"}, {\"name\": \"selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise::selectionKey\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"exercise\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\", \"value\": {\"id\": \"SysengUC03VerificationObservation__ObserveSubmission__endScope___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"dependencies\"}, {\"name\": \"example\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::example\"}, {\"name\": \"exercise\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::exercise\"}, {\"name\": \"failure\"}, {\"name\": \"folders\"}, {\"name\": \"intendedUse\"}, {\"name\": \"intendedUse\"}, {\"name\": \"interfaces\"}, {\"name\": \"internalParts\"}, {\"name\": \"modules\"}, {\"name\": \"reason\"}, {\"name\": \"structure\"}, {\"name\": \"unresolvedCategories\"}, {\"name\": \"unresolvedSelection\"}], \"writes\": [{\"name\": \"observedReply\", \"symbol\": \"SysengUC03VerificationObservation::ObserveSubmission::observedReply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"endScope\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission::endScope\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"example\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"]}, {\"direction\": \"out\", \"name\": \"observedReply\", \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}], \"scope\": \"SysengUC03VerificationObservation::ObserveSubmission\"}, \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission\": {\"attributes\": [], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}], \"finals\": [4], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission\", \"nodes\": [{\"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"], \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__firstSubmission__example_pvalue\"}}], \"id\": 1, \"kind\": \"action usage\", \"name\": \"firstSubmission\", \"performs\": [\"SysengUC03VerificationObservation::ObserveSubmission\"], \"scope\": \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission::firstSubmission\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"example\", \"types\": [\"SysengUC03VerificationExamples::VerificationExample\"], \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__secondSubmission__example_pvalue\"}}], \"id\": 2, \"kind\": \"action usage\", \"name\": \"secondSubmission\", \"performs\": [\"SysengUC03VerificationObservation::ObserveSubmission\"], \"scope\": \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission::secondSubmission\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"initialReply\", \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"correctedReply\", \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___401_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"captureComplete\", \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__record___402_pvalue\"}}], \"id\": 3, \"kind\": \"action usage\", \"name\": \"record\", \"scope\": \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission::record\"}, {\"id\": 4, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"pair\", \"types\": [\"SysengUC03VerificationRetry::RetryExample\"]}, {\"direction\": \"out\", \"name\": \"initialReply\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"correctedReply\", \"types\": [\"SysengUC03VerificationExamples::ReplyObservation\"]}, {\"direction\": \"out\", \"name\": \"captureComplete\", \"types\": [\"ScalarValues::Boolean\"]}, {\"direction\": \"out\", \"name\": \"verdict\", \"types\": [\"VerificationCases::VerdictKind\"], \"value\": {\"id\": \"SysengUC03VerificationRetry__CheckRetryUsesNewSubmission__verdict_pvalue\"}}], \"scope\": \"SysengUC03VerificationRetry::CheckRetryUsesNewSubmission\"}, \"SysengUC03Workflow::GenerateComponentStructureWorkflow\": {\"attributes\": [{\"name\": \"selectionKey\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"intendedUse\", \"types\": [\"SysengUC03Structure::StructureUse\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow___4011_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submittedModel\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__submittedModel_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selection\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__identify__selection_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"modelInput\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::modelInput\"}, {\"name\": \"selectionKey\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::selectionKey\"}], \"writes\": [{\"local\": true, \"name\": \"selection\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::selection\"}, {\"local\": true, \"name\": \"submittedModel\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify::submittedModel\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"identify\", \"performs\": [\"SysengUC03Admission::IdentifyComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"footprint\": {\"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"admissionRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__returnFailure___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"returnFailure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::returnFailure\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"component\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::ComponentEvidence\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__component_pvalue\"}}, {\"direction\": \"in\", \"name\": \"purpose\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__assessCategories__purpose_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"identify\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::identify\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::intendedUse\"}], \"writes\": [{\"local\": true, \"name\": \"component\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::component\"}, {\"local\": true, \"name\": \"purpose\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories::purpose\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"assessCategories\", \"performs\": [\"SysengUC03Assessment::AssessComponent\"], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\", \"value\": {\"id\": \"SysengUC03Workflow__GenerateComponentStructureWorkflow__reply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"assessCategories\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::assessCategories\"}, {\"name\": \"failure\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::structure\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"reply\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow::reply\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::SubmittedModel\"]}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::StructureUse\"]}, {\"direction\": \"out\", \"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"direction\": \"out\", \"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"scope\": \"SysengUC03Workflow::GenerateComponentStructureWorkflow\"}, \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\": {\"attributes\": [{\"name\": \"blocker\", \"types\": [\"ScalarValues::String\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___409_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow___4017_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 9}, {\"source\": 7, \"target\": 8}, {\"source\": 9, \"target\": 10}, {\"source\": 10, \"target\": 11}], \"finals\": [4, 8, 11], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"readModel\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::readModel\"}, {\"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"readRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportReadBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"readDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::readDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportReadBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportReadBlocker\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"footprint\": {}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"determineLayout\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::determineLayout\"}, {\"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"layoutRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__reportLayoutBlocker___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"layoutDiagnostic\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::layoutDiagnostic\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::blocker\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"reportLayoutBlocker\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::reportLayoutBlocker\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__deriveScaffold___401_pvalue\"}}], \"features\": [{\"direction\": \"out\", \"name\": \"layoutResult\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"component\"}, {\"name\": \"componentName\"}, {\"name\": \"components\", \"symbol\": \"SysengUC04Workflow::ScaffoldSubmission::components\"}, {\"name\": \"owningComponents\"}, {\"name\": \"submitted\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::submitted\"}], \"writes\": [{\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}]}, \"id\": 9, \"kind\": \"action usage\", \"name\": \"deriveScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\", \"value\": {\"id\": \"SysengUC04Workflow__GenerateRepositoryScaffoldWorkflow__returnScaffold___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"deriveScaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}, {\"local\": true, \"name\": \"layoutResult\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::deriveScaffold::layoutResult\"}], \"writes\": [{\"name\": \"scaffold\", \"symbol\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::scaffold\"}]}, \"id\": 10, \"kind\": \"action usage\", \"name\": \"returnScaffold\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow::returnScaffold\"}, {\"footprint\": {}, \"id\": 11, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"direction\": \"out\", \"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"direction\": \"out\", \"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\", \"types\": [\"ScalarValues::String\"]}], \"scope\": \"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"}, \"SysengUC05Generation::GenerateSupportedFiles\": {\"attributes\": [{\"name\": \"targetLanguage\", \"types\": [\"ScalarValues::String\"]}, {\"name\": \"supported\", \"optional\": true, \"types\": [\"ScalarValues::String\"]}, {\"name\": \"gaps\", \"optional\": true, \"types\": [\"SysengUC05Evidence::PartEvidence\"]}], \"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4011_pguard\"}, \"source\": 2, \"target\": 3}, {\"else\": true, \"source\": 2, \"target\": 5}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"guard\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles___4019_pguard\"}, \"source\": 6, \"target\": 7}, {\"else\": true, \"source\": 6, \"target\": 8}, {\"source\": 7, \"target\": 8}, {\"source\": 8, \"target\": 9}], \"finals\": [4, 9], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Generation::GenerateSupportedFiles\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"supported\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"gaps\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_ptarget_pa0\"}, \"text\": \"reply.affectedParts\"}, \"kind\": \"assign\", \"name\": \"affectedParts\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_ptarget_pa0\"}, \"text\": \"reply.unresolvedDependencies\"}, \"kind\": \"assign\", \"name\": \"unresolvedDependencies\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__assessOutputs___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"fallbackFileKeys\"}, {\"name\": \"fullFileKeys\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"missingDependencies\"}, {\"name\": \"p\"}, {\"name\": \"partName\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"affectedParts\"}, {\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}, {\"name\": \"unresolvedDependencies\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"assessOutputs\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::assessOutputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"supportRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_ptarget_pa0\"}, \"text\": \"reply.blockers\"}, \"kind\": \"assign\", \"name\": \"blockers\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reportZeroFiles___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"blockers\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportZeroFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::reportZeroFiles\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_ptarget_pa0\"}, \"text\": \"reply.returnedFiles\"}, \"kind\": \"assign\", \"name\": \"returnedFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___401_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_ptarget_pa0\"}, \"text\": \"reply.replyLanguage\"}, \"kind\": \"assign\", \"name\": \"replyLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___402_pvalue\"}}, {\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_ptarget_pa0\"}, \"text\": \"reply.remainingImplementation\"}, \"kind\": \"assign\", \"name\": \"remainingImplementation\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__generateFiles___403_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"behaviourAndDependenciesSpecified\"}, {\"name\": \"p\"}, {\"name\": \"parts\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::parts\"}, {\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}, {\"name\": \"supported\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::supported\"}, {\"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::targetLanguage\"}], \"writes\": [{\"name\": \"remainingImplementation\"}, {\"name\": \"replyLanguage\"}, {\"name\": \"returnedFiles\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generateFiles\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::generateFiles\"}, {\"footprint\": {\"reads\": [{\"name\": \"gaps\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::gaps\"}]}, \"id\": 6, \"kind\": \"decision\", \"name\": \"gapRoute\"}, {\"body\": [{\"chain\": {\"base\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_ptarget_pa0\"}, \"text\": \"reply.incomplete\"}, \"kind\": \"assign\", \"name\": \"incomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\", \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__markIncomplete___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Generation::GenerateSupportedFiles::reply\"}], \"writes\": [{\"name\": \"incomplete\"}]}, \"id\": 7, \"kind\": \"action usage\", \"name\": \"markIncomplete\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::markIncomplete\"}, {\"footprint\": {}, \"id\": 8, \"kind\": \"action usage\", \"name\": \"deliver\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles::deliver\"}, {\"footprint\": {}, \"id\": 9, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"parts\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::PartEvidence\"]}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"ScalarValues::String\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\", \"types\": [\"SysengUC05Evidence::GenerationReply\"], \"value\": {\"id\": \"SysengUC05Generation__GenerateSupportedFiles__reply_pvalue\"}}], \"scope\": \"SysengUC05Generation::GenerateSupportedFiles\"}, \"SysengUC05Workflow::GenerateSourceCodeWorkflow\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"guard\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow___408_pguard\"}, \"source\": 2, \"target\": 5}, {\"else\": true, \"source\": 2, \"target\": 3}, {\"source\": 3, \"target\": 4}, {\"source\": 5, \"target\": 6}, {\"source\": 6, \"target\": 7}], \"finals\": [4, 7], \"initial\": 0, \"kind\": \"actionDef\", \"name\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"footprint\": {}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"checkInputs\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::checkInputs\"}, {\"footprint\": {\"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}]}, \"id\": 2, \"kind\": \"decision\", \"name\": \"inputRoute\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__reportInputBlockers___400_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"languageUsable\"}, {\"name\": \"modelReadable\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 3, \"kind\": \"action usage\", \"name\": \"reportInputBlockers\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reportInputBlockers\"}, {\"footprint\": {}, \"id\": 4, \"kind\": \"end\", \"name\": \"done\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"parts\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"SysengUC05Evidence::PartEvidence\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__parts_pvalue\"}}, {\"direction\": \"in\", \"name\": \"targetLanguage\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__generate__targetLanguage_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"parts\"}, {\"name\": \"request\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::request\"}, {\"name\": \"targetLanguage\"}], \"writes\": [{\"local\": true, \"name\": \"parts\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::parts\"}, {\"local\": true, \"name\": \"targetLanguage\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate::targetLanguage\"}]}, \"id\": 5, \"kind\": \"action usage\", \"name\": \"generate\", \"performs\": [\"SysengUC05Generation::GenerateSupportedFiles\"], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\", \"value\": {\"id\": \"SysengUC05Workflow__GenerateSourceCodeWorkflow__returnResult___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"generate\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::generate\"}, {\"name\": \"reply\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::reply\"}]}, \"id\": 6, \"kind\": \"action usage\", \"name\": \"returnResult\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow::returnResult\"}, {\"footprint\": {}, \"id\": 7, \"kind\": \"end\", \"name\": \"done\"}], \"parameters\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"direction\": \"out\", \"name\": \"reply\", \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"scope\": \"SysengUC05Workflow::GenerateSourceCodeWorkflow\"}}, \"aliases\": {}, \"enumerations\": [\"SysengDesktopDeployment::BrokerTransport\", \"SysengDesktopDeployment::WorkerCleanup\", \"SysengDesktopQualification::QualificationVerdict\", \"SysengEngineerReviewInterfaces::ScenarioOutcome\", \"SysengModelEvidenceInterface::ModelEvidenceOperation\", \"SysengPlanningTypes::PlanningOutcome\", \"SysengUC01Checks::UC01CheckKind\", \"SysengUC01Checks::UC01ValidationState\", \"SysengUC01Drafts::UC01Actor\", \"SysengUC01Drafts::UC01Decision\", \"SysengUC01Drafts::UC01ModelPart\", \"SysengUC01Drafts::UC01Outcome\", \"SysengUC01Feedback::UC01FeedbackKind\", \"SysengUC01Simulation::UC01ExecutionState\", \"SysengUC02Attempt::CallRoute\", \"SysengUC02EvidenceOrder::PlanningOrderDisposition\", \"SysengUC02EvidenceOrder::RevisionDisposition\", \"SysengUC02EvidenceOrder::RulesDisposition\", \"SysengUC02Observations::AcquisitionStatus\", \"SysengUC02PlanningInputReads::AcceptedPlanningReadPhase\", \"SysengUC02PlanningInputReads::PlanningInputReadKind\", \"SysengUC02PlanningInputReads::PlanningInputReadStatus\", \"SysengUC02StoreReceipts::PlanningSaveEvidenceDisposition\", \"SysengUC02StoreReceipts::PlanningStoreDisposition\", \"SysengUC02TrustedEvents::PlanningInvocationAuthority\", \"SysengUC02TrustedEvents::PlanningRequestEffectAuthority\", \"SysengUC02TrustedSettlement::PlanningEffectObservation\", \"SysengUC02TrustedSettlement::PlanningSettlement\", \"SysengUC03Structure::StructureUse\", \"SysengUC08ScenarioEvidence::ScenarioExecutionStatus\", \"SysengUC08ScenarioEvidence::ScenarioPreparationOutcome\", \"SysengUC09TraceEvidence::EndpointKind\", \"SysengUC10Evidence::VerificationVerdict\", \"SysengWorkflowContracts::CallerRole\", \"SysengWorkflowDispatchInterface::EffectKind\"], \"machines\": {\"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Lifecycle::GenerationRequest\"]}, {\"name\": \"structure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::ComponentStructure\"]}, {\"name\": \"failure\", \"optional\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"types\": [\"SysengUC03Structure::GenerationFailure\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__submit___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC03Lifecycle::GenerationRequest\"}}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle\", \"source\": 2, \"target\": 4}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::componentStructureInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"modelInput\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::SubmittedModel\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__modelInput_pvalue\"}}, {\"direction\": \"in\", \"name\": \"selectionKey\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"ScalarValues::String\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__selectionKey_pvalue\"}}, {\"direction\": \"in\", \"name\": \"intendedUse\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC03Structure::StructureUse\"], \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__run__intendedUse_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::currentRequest\"}, {\"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::intendedUse\"}, {\"name\": \"selection\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::selection\"}, {\"name\": \"submittedModel\", \"symbol\": \"SysengUC03Lifecycle::GenerationRequest::submittedModel\"}], \"writes\": [{\"local\": true, \"name\": \"intendedUse\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::intendedUse\"}, {\"local\": true, \"name\": \"modelInput\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::modelInput\"}, {\"local\": true, \"name\": \"selectionKey\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run::selectionKey\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC03Workflow::GenerateComponentStructureWorkflow\"], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"structure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"failure\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC03Lifecycle__UC03InvocationLifecycle__evaluating___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"failure\"}, {\"name\": \"run\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::run\"}, {\"name\": \"structure\"}], \"writes\": [{\"name\": \"failure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failure\"}, {\"name\": \"structure\", \"symbol\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structure\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"structureReturned\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::structureReturned\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"failureReported\", \"scope\": \"SysengUC03Lifecycle::UC03InvocationLifecycle::failureReported\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\": {\"attributes\": [{\"name\": \"submission\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"]}, {\"name\": \"scaffold\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"SysengUC04Workflow::RepositoryScaffold\"]}, {\"name\": \"blocker\", \"optional\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"types\": [\"ScalarValues::String\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::succeed\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__succeed_pguard\"}, \"name\": \"succeed\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 2}, {\"bodyScope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blockGeneration\", \"guard\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__blockGeneration_pguard\"}, \"name\": \"blockGeneration\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle\", \"source\": 1, \"target\": 3}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::repositoryScaffoldInvocation::lifecycle\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"submitted\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\", \"types\": [\"SysengUC04Workflow::ScaffoldSubmission\"], \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__run__submitted_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"submission\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::submission\"}], \"writes\": [{\"local\": true, \"name\": \"submitted\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run::submitted\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC04Workflow::GenerateRepositoryScaffoldWorkflow\"], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"scaffold\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___400_pvalue\"}}, {\"kind\": \"assign\", \"name\": \"blocker\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC04Lifecycle__UC04InvocationLifecycle__executing___400__evaluate__retainReply___401_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"blocker\"}, {\"name\": \"run\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::run\"}, {\"name\": \"scaffold\"}], \"writes\": [{\"name\": \"blocker\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::blocker\"}, {\"name\": \"scaffold\", \"symbol\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffold\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}, \"own\": true, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 1, \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}], \"id\": 1, \"kind\": \"state\", \"name\": \"executing\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::executing\"}, {\"id\": 2, \"kind\": \"state\", \"name\": \"scaffoldReturned\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::scaffoldReturned\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"generationBlocked\", \"scope\": \"SysengUC04Lifecycle::UC04InvocationLifecycle::generationBlocked\"}]}, \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\": {\"attributes\": [{\"name\": \"currentRequest\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::SourceRequest\"]}, {\"name\": \"reply\", \"optional\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"types\": [\"SysengUC05Evidence::GenerationReply\"]}], \"entryTransitions\": [{\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"target\": 1}], \"initial\": 1, \"kind\": \"stateUsage\", \"machine\": 0, \"name\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\", \"transitions\": [{\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\", \"effect\": [{\"body\": [{\"body\": {\"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"statements\": [{\"kind\": \"assign\", \"name\": \"currentRequest\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__submit___400___400_pvalue\"}}]}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit::\"}], \"owner\": 1, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::submit\"}], \"name\": \"submit\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 1, \"target\": 2, \"trigger\": {\"kind\": \"accept\", \"payload\": \"request\", \"signalType\": \"SysengUC05Evidence::SourceRequest\"}}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverSupported\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverSupported_pguard\"}, \"name\": \"deliverSupported\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 3}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliverPartial\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__deliverPartial_pguard\"}, \"name\": \"deliverPartial\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 4}, {\"bodyScope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reportBlocker\", \"guard\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__reportBlocker_pguard\"}, \"name\": \"reportBlocker\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle\", \"source\": 2, \"target\": 5}], \"vertices\": [{\"id\": 0, \"kind\": \"state\", \"name\": \"lifecycle\", \"scope\": \"SysengArtifactGeneration::ArtifactGeneration::sourceGenerationInvocation::lifecycle\"}, {\"id\": 1, \"kind\": \"state\", \"name\": \"awaitingSubmission\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::awaitingSubmission\"}, {\"entry\": [{\"body\": [{\"body\": {\"graph\": {\"edges\": [{\"source\": 0, \"target\": 1}, {\"source\": 1, \"target\": 2}, {\"source\": 2, \"target\": 3}], \"finals\": [3], \"initial\": 0, \"kind\": \"\", \"name\": \"\", \"nodes\": [{\"footprint\": {}, \"id\": 0, \"kind\": \"start\", \"name\": \"start\"}, {\"features\": [{\"direction\": \"in\", \"name\": \"request\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\", \"types\": [\"SysengUC05Evidence::SourceRequest\"], \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__run__request_pvalue\"}}], \"footprint\": {\"dynamic\": true, \"reads\": [{\"name\": \"currentRequest\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::currentRequest\"}], \"writes\": [{\"local\": true, \"name\": \"request\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run::request\"}]}, \"id\": 1, \"kind\": \"action usage\", \"name\": \"run\", \"performs\": [\"SysengUC05Workflow::GenerateSourceCodeWorkflow\"], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}, {\"body\": [{\"kind\": \"assign\", \"name\": \"reply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\", \"value\": {\"id\": \"SysengUC05Lifecycle__UC05InvocationLifecycle__evaluating___400__evaluate__retainReply___400_pvalue\"}}], \"footprint\": {\"reads\": [{\"name\": \"reply\"}, {\"name\": \"run\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::run\"}], \"writes\": [{\"name\": \"reply\", \"symbol\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::reply\"}]}, \"id\": 2, \"kind\": \"action usage\", \"name\": \"retainReply\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate::retainReply\"}, {\"footprint\": {}, \"id\": 3, \"kind\": \"end\", \"name\": \"done\"}], \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}, \"own\": true, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\", \"stated\": true, \"statements\": []}, \"kind\": \"block\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating::evaluate\"}], \"name\": \"evaluate\", \"nodes\": [\"run\", \"retainReply\"], \"owner\": 2, \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}], \"id\": 2, \"kind\": \"state\", \"name\": \"evaluating\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::evaluating\"}, {\"id\": 3, \"kind\": \"state\", \"name\": \"delivered\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::delivered\"}, {\"id\": 4, \"kind\": \"state\", \"name\": \"deliveredIncomplete\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::deliveredIncomplete\"}, {\"id\": 5, \"kind\": \"state\", \"name\": \"blocked\", \"scope\": \"SysengUC05Lifecycle::UC05InvocationLifecycle::blocked\"}]}}, \"providers\": [], \"supertypes\": {\"SysengArtifactInterfaces::ComponentStructureReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::GenerateComponentStructure\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateScaffold\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::GenerateSource\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengArtifactInterfaces::ScaffoldReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengArtifactInterfaces::SourceGenerationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC05Evidence::GenerationReply\"], \"SysengChangeInterfaces::AssessChangeImpact\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::ChangeImpactReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC12Assessment::ImpactReport\"], \"SysengChangeInterfaces::EditLocationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC13Lifecycle::EditTargetReply\"], \"SysengChangeInterfaces::LocateEditTargets\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::SelectTests\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengChangeInterfaces::TestSelectionReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC11Reply::SelectionReply\"], \"SysengDesktopDeployment::MacOSAppleSilicon\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengDesktopDeployment::WindowsX64\": [\"SysengDesktopDeployment::DesktopDeployment\"], \"SysengEngineerReviewInterfaces::DesignReviewReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC07Lifecycle::CompletedReview\"], \"SysengEngineerReviewInterfaces::ExerciseScenario\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC08Exercise::ScenarioRequest\"], \"SysengEngineerReviewInterfaces::InvestigateFeature\": [\"SysengWorkflowContracts::EngineerCall\", \"SysengUC06Evidence::InvestigationRequest\"], \"SysengEngineerReviewInterfaces::InvestigationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengEngineerReviewInterfaces::ReviewDesign\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerReviewInterfaces::ScenarioExerciseReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC08Lifecycle::ExerciseResult\"], \"SysengEngineerTraceInterfaces::CorrespondenceReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC09TraceEvidence::TraceReply\"], \"SysengEngineerTraceInterfaces::LinkedVerificationReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC10Evidence::VerificationReply\"], \"SysengEngineerTraceInterfaces::TraceCorrespondences\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengEngineerTraceInterfaces::VerifyLinkedBehaviour\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengPlanningTypes::NewPlanningCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::PlanningFollowUp\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengPlanningTypes::ResolvedPlanningModel\": [\"SysengModelTypes::ResolvedSysMLModel\"], \"SysengPlanningTypes::ResolvedPlanningRule\": [\"SysengPlanningTypes::ConfiguredPlanningRule\"], \"SysengUC01Interface::DesignCall\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC01Interface::DesignReply\": [\"SysengWorkflowContracts::WorkflowReply\", \"SysengUC01Orchestration::UC01DesignResult\"], \"SysengUC01ReviewInterface::DecideReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReadReviewOffer\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC01ReviewInterface::ReopenApprovedStage\": [\"SysengUC01ReviewInterface::ReviewCommand\"], \"SysengUC02Attempt::RequestEvidence\": [\"SysengPlanningTypes::PlanningRecord\"], \"SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject\": [\"SysengUC02Execution::PlanningExercise\"], \"SysengUC02Dispatch::ContinuePlanning\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Dispatch::DispatchedCall\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02Dispatch::StartPlanning\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02Dispatch::DispatchedCall\"], \"SysengUC02Execution::PlanningExercise\": [\"SysengSystem::Syseng\"], \"SysengUC02Interface::ConfigurePlanningRules\": [\"SysengWorkflowContracts::EngineerCall\"], \"SysengUC02Interface::ContinuePlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::PlanningFollowUp\"], \"SysengUC02Interface::PlanningReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::PlanningRuleReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC02Interface::StartPlanning\": [\"SysengWorkflowContracts::AgentCall\", \"SysengWorkflowContracts::EngineerCall\", \"SysengPlanningTypes::NewPlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningAdmission\": [\"SysengPlanningTypes::PlanningCall\"], \"SysengUC02TrustedEvents::TrustedPlanningContinuation\": [\"SysengPlanningTypes::PlanningFollowUp\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC02TrustedEvents::TrustedPlanningStart\": [\"SysengPlanningTypes::NewPlanningCall\", \"SysengUC02TrustedEvents::TrustedPlanningAdmission\"], \"SysengUC14Interface::DraftValidationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExaminationReply\": [\"SysengWorkflowContracts::WorkflowReply\"], \"SysengUC14Interface::ExamineCodebase\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengUC14Interface::ValidateDrafts\": [\"SysengWorkflowContracts::AgentCall\"], \"SysengWorkflowContracts::AgentCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::EngineerCall\": [\"SysengWorkflowContracts::WorkflowCall\"], \"SysengWorkflowContracts::ModelSelection\": [\"SysengWorkflowContracts::SnapshotSelection\"]}}", modelExpressions)
}

func TestVCUC0301(t *testing.T) {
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
		{"setupCorrectedSelection", "Stage9UC03Fixtures__setupCorrectedSelection_pvalue", "{\"captureComplete\": true, \"observedCategories\": [], \"observedModules\": [\"Core\"], \"observedReply\": {\"$record\": true}, \"observedStructure\": true, \"verdict\": \"pass\"}", "null"}, {"setupCorrectedModel", "Stage9UC03Fixtures__setupCorrectedModel_pvalue", "{\"captureComplete\": true, \"observedCategories\": [], \"observedModules\": [\"Core\"], \"observedReply\": {\"$record\": true}, \"observedStructure\": true, \"verdict\": \"pass\"}", "null"}, {"comparisonCorrectedSelection", "Stage9UC03Fixtures__comparisonCorrectedSelection_pvalue", "{\"captureComplete\": true, \"observedCategories\": [], \"observedModules\": [\"Core\"], \"observedReply\": {\"$record\": true}, \"observedStructure\": true, \"verdict\": \"pass\"}", "null"}, {"comparisonCorrectedModel", "Stage9UC03Fixtures__comparisonCorrectedModel_pvalue", "{\"captureComplete\": true, \"observedCategories\": [], \"observedModules\": [\"Core\"], \"observedReply\": {\"$record\": true}, \"observedStructure\": true, \"verdict\": \"pass\"}", "null"},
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
			result, err := program.Run(ctx, "SysengUC03VerificationExecutionCases::CheckReturnedComponentStructure", slots, providers)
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
