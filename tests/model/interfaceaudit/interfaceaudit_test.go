package interfaceaudit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const exportTimeout = 300 * time.Second

const (
	systemOwner  = "SysengSystem::Syseng"
	brokerOwner  = "SysengBrokerArchitecture::LocalBroker"
	adapterOwner = "SysengProjectServices::ModelAdapter"
	provider     = "SysengDesktopDeployment::UC08ScenarioExecutionProvider"
	nativePrefix = "SysengUC08NativeExecutionInterface::"
	nativePort   = nativePrefix + "NativeScenarioExecutionPort"
	cliOwner     = "SysengHostArchitecture::EngineerCli"
	guiOwner     = "SysengHostArchitecture::EngineerWorkspace"
	contracts    = "SysengWorkflowContracts::"
)

type node map[string]any

type modelGraph struct {
	byID map[string]node
}

type exportResult struct {
	exitCode int
	stdout   string
	stderr   string
}

type exportRunner func(context.Context, string, string, []string) (exportResult, error)

var delegated = stringSet(
	"codexRequests", "claudeCodeRequests", "codexAttempts", "claudeCodeAttempts", "humanDecisions", "engineerRequests",
)

var outerPaths = map[string]map[string][2]string{
	systemOwner: {
		"workspaceReview":       {"workspace.reviews", "broker.engineerDecisions"},
		"workspaceWorkflow":     {"workspace.workflows", "broker.engineerWorkflows"},
		"codexMcp":              {"codexProfile.mcp", "codexAdapter.client"},
		"claudeCodeMcp":         {"claudeCodeProfile.mcp", "claudeCodeAdapter.client"},
		"codexDispatch":         {"codexAdapter.broker", "broker.codexTools"},
		"claudeCodeDispatch":    {"claudeCodeAdapter.broker", "broker.claudeCodeTools"},
		"codexObservation":      {"codexProfile.observation", "broker.codexObservations"},
		"claudeCodeObservation": {"claudeCodeProfile.observation", "broker.claudeCodeObservations"},
		"engineerReview":        {"engineerCli.broker", "broker.engineerDecisions"},
		"engineerWorkflow":      {"engineerCli.workflows", "broker.engineerWorkflows"},
	},
	brokerOwner: {
		"codexRequests":            {"codexTools", "gateway.agentTools"},
		"claudeCodeRequests":       {"claudeCodeTools", "gateway.agentTools"},
		"codexAttempts":            {"codexObservations", "gateway.hostObservations"},
		"claudeCodeAttempts":       {"claudeCodeObservations", "gateway.hostObservations"},
		"humanDecisions":           {"engineerDecisions", "designControl.reviews"},
		"engineerRequests":         {"engineerWorkflows", "gateway.engineerWork"},
		"designOperations":         {"gateway.design", "designControl.work"},
		"planningOperations":       {"gateway.plans", "planning.work"},
		"generationOperations":     {"gateway.generation", "artifactGeneration.work"},
		"reviewOperations":         {"gateway.review", "modelReviewAndExecution.work"},
		"evidenceOperations":       {"gateway.evidence", "codeEvidence.work"},
		"governedRecords":          {"gateway.records", "projectRecords.access"},
		"governedModelAccess":      {"gateway.modelAccess", "modelAdapter.access"},
		"governedRepositoryAccess": {"gateway.repositoryAccess", "repositoryAdapter.access"},
		"governedCheckExecution":   {"gateway.checks", "testRunner.execute"},
	},
}

func stringSet(values ...string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func repositoryRoot() string {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot locate interface audit tests")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(source), "../../.."))
}

func modelSources(t *testing.T, root string) []string {
	t.Helper()
	var sources []string
	err := filepath.WalkDir(filepath.Join(root, "model"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && filepath.Ext(path) == ".sysml" {
			sources = append(sources, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(sources)
	return sources
}

func sysmlPath() string {
	if value := os.Getenv("SYSML"); value != "" {
		return value
	}
	return "sysml"
}

func runOpenSysML(ctx context.Context, executable, root string, args []string) (exportResult, error) {
	command := exec.CommandContext(ctx, executable, args...)
	command.Dir = root
	var stdout, stderr strings.Builder
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	result := exportResult{stdout: stdout.String(), stderr: stderr.String()}
	if err == nil {
		return result, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		result.exitCode = exitError.ExitCode()
		return result, nil
	}
	return result, err
}

func exportGraph(parent context.Context, executable, root, snapshot string, sources []string, run exportRunner) (modelGraph, error) {
	output := filepath.Join(snapshot, "resolved.json")
	if err := os.Remove(output); err != nil && !errors.Is(err, os.ErrNotExist) {
		return modelGraph{}, err
	}
	ctx, cancel := context.WithTimeout(parent, exportTimeout)
	defer cancel()
	args := []string{"-no-record-cache", "-convert", "api-json", "-o", output}
	args = append(args, sources...)
	if run == nil {
		run = runOpenSysML
	}
	result, err := run(ctx, executable, root, args)
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return modelGraph{}, fmt.Errorf("OpenSysML export exceeded %d seconds.", int(exportTimeout.Seconds()))
	}
	if err != nil {
		return modelGraph{}, fmt.Errorf("Could not export the resolved model.\n%w", err)
	}
	info, statErr := os.Stat(output)
	if result.exitCode != 0 || statErr != nil || !info.Mode().IsRegular() {
		detail := strings.TrimSpace(result.stderr)
		if detail == "" {
			detail = strings.TrimSpace(result.stdout)
		}
		detail = strings.ReplaceAll(detail, snapshot+string(os.PathSeparator), "")
		return modelGraph{}, fmt.Errorf("Could not export the resolved model.\n%s", detail)
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return modelGraph{}, fmt.Errorf("could not read exported model: %w", err)
	}
	var nodes []node
	if err := json.Unmarshal(data, &nodes); err != nil {
		return modelGraph{}, err
	}
	if len(nodes) == 0 {
		return modelGraph{}, errors.New("OpenSysML did not export a model element array.")
	}
	byID := make(map[string]node, len(nodes))
	for _, item := range nodes {
		id := stringField(item, "@id")
		if id == "" {
			return modelGraph{}, errors.New("OpenSysML exported an element without an ID.")
		}
		if stringField(item, "@type") == "" {
			return modelGraph{}, fmt.Errorf("OpenSysML exported element %s without a valid type.", id)
		}
		byID[id] = item
	}
	return modelGraph{byID: byID}, nil
}

func stringField(item node, field string) string {
	value, _ := item[field].(string)
	return value
}

func reference(item node, field string) string {
	value, _ := item[field].(map[string]any)
	return stringField(value, "@id")
}

func references(item node, field string) ([]string, error) {
	value := item[field]
	if value == nil {
		return nil, nil
	}
	rows, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s.%s is not an API reference array", stringField(item, "qualifiedName"), field)
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ref, ok := row.(map[string]any)
		if !ok || stringField(ref, "@id") == "" {
			return nil, fmt.Errorf("%s.%s contains an invalid reference", stringField(item, "qualifiedName"), field)
		}
		ids = append(ids, stringField(ref, "@id"))
	}
	return ids, nil
}

func oneReference(item node, field string) (string, error) {
	ids, err := references(item, field)
	if err != nil {
		return "", err
	}
	if len(ids) != 1 {
		return "", fmt.Errorf("%s.%s has %d references, want 1", stringField(item, "qualifiedName"), field, len(ids))
	}
	return ids[0], nil
}

func graphNode(g modelGraph, id string) (node, error) {
	item, ok := g.byID[id]
	if !ok {
		return nil, fmt.Errorf("missing graph element %s", id)
	}
	return item, nil
}

func graphNodeNamed(g modelGraph, qualifiedName string) (node, error) {
	var found node
	for _, item := range g.byID {
		if stringField(item, "qualifiedName") == qualifiedName {
			if found != nil {
				return nil, fmt.Errorf("duplicate qualified name %s", qualifiedName)
			}
			found = item
		}
	}
	if found == nil {
		return nil, fmt.Errorf("missing qualified name %s", qualifiedName)
	}
	return found, nil
}

func connectionEndpoint(g modelGraph, connector node, side string) (node, error) {
	endID, err := oneReference(connector, side)
	if err != nil {
		return nil, err
	}
	end, err := graphNode(g, endID)
	if err != nil {
		return nil, err
	}
	if target := reference(end, "featureTarget"); target != "" {
		return graphNode(g, target)
	}
	return end, nil
}

func portSignature(g modelGraph, port node, conjugate map[string]string) (string, bool, error) {
	if stringField(port, "@type") != "PortUsage" {
		return "", false, fmt.Errorf("%s is not a PortUsage", stringField(port, "qualifiedName"))
	}
	portType, err := oneReference(port, "portDefinition")
	if err != nil {
		return "", false, err
	}
	definitionID := portType
	if conjugate[portType] != "" {
		definitionID = conjugate[portType]
	}
	definition, err := graphNode(g, definitionID)
	if err != nil {
		return "", false, err
	}
	if !strings.HasPrefix(stringField(definition, "qualifiedName"), "Syseng") {
		return "", false, fmt.Errorf("%s is not a Syseng port definition", stringField(port, "qualifiedName"))
	}
	members, err := references(definition, "ownedMember")
	if err != nil {
		return "", false, err
	}
	directions := map[string]bool{}
	for _, id := range members {
		member, err := graphNode(g, id)
		if err != nil {
			return "", false, err
		}
		if stringField(member, "@type") == "ItemUsage" {
			directions[stringField(member, "direction")] = true
		}
	}
	if len(directions) != 2 || !directions["in"] || !directions["out"] {
		return "", false, fmt.Errorf("%s has directions %v, want in and out", stringField(definition, "qualifiedName"), directions)
	}
	return definitionID, conjugate[portType] != "", nil
}

func membershipVisibility(g modelGraph, item node) (string, error) {
	membershipID := reference(item, "owningMembership")
	membership, err := graphNode(g, membershipID)
	if err != nil {
		return "", err
	}
	return stringField(membership, "visibility"), nil
}

func checkNativeRoute(g modelGraph, connector, source, target node, portType string) error {
	if stringField(connector, "qualifiedName") != adapterOwner+"::nativeExecution" ||
		stringField(source, "qualifiedName") != adapterOwner+"::nativeScenario" ||
		stringField(target, "qualifiedName") != provider+"::execute" {
		return errors.New("native route uses an unexpected connector or endpoint")
	}
	port, err := graphNode(g, portType)
	if err != nil {
		return err
	}
	if stringField(port, "qualifiedName") != nativePort {
		return fmt.Errorf("native route uses port type %s", stringField(port, "qualifiedName"))
	}
	targetPort, err := oneReference(target, "portDefinition")
	if err != nil || targetPort != portType {
		return errors.New("native provider port has the wrong type")
	}
	for _, item := range []node{connector, source} {
		visibility, err := membershipVisibility(g, item)
		if err != nil || visibility != "private" {
			return fmt.Errorf("native route element %s is not private", stringField(item, "qualifiedName"))
		}
	}
	sources, err := references(connector, "source")
	if err != nil || !slices.Equal(sources, []string{stringField(source, "@id")}) {
		return errors.New("native connector source does not match the adapter port")
	}
	endID, err := oneReference(connector, "target")
	if err != nil {
		return err
	}
	chain, err := graphNode(g, endID)
	if err != nil {
		return err
	}
	path, err := references(chain, "chainingFeature")
	if err != nil || len(path) != 2 || path[1] != stringField(target, "@id") {
		return errors.New("native connector does not select the UC08 provider instance")
	}
	instance, err := graphNode(g, path[0])
	if err != nil {
		return err
	}
	partDefinition, err := oneReference(instance, "partDefinition")
	if err != nil || stringField(instance, "qualifiedName") != adapterOwner+"::scenarioExecution" || partDefinition != reference(target, "owner") {
		return errors.New("native route does not traverse the declared scenario execution part")
	}
	return nil
}

func outerPath(g modelGraph, connector, port node, side, owner string) (string, error) {
	endID, err := oneReference(connector, side)
	if err != nil {
		return "", err
	}
	if endID == stringField(port, "@id") {
		portOwner, err := graphNode(g, reference(port, "owner"))
		if err != nil || stringField(portOwner, "qualifiedName") != owner {
			return "", fmt.Errorf("%s is not owned by %s", stringField(port, "qualifiedName"), owner)
		}
		return stringField(port, "declaredName"), nil
	}
	end, err := graphNode(g, endID)
	if err != nil {
		return "", err
	}
	path, err := references(end, "chainingFeature")
	if err != nil || len(path) != 2 || path[1] != stringField(port, "@id") {
		return "", fmt.Errorf("%s has an invalid connector path", stringField(connector, "qualifiedName"))
	}
	instance, err := graphNode(g, path[0])
	if err != nil {
		return "", err
	}
	instanceOwner, err := graphNode(g, reference(instance, "owner"))
	if err != nil || stringField(instanceOwner, "qualifiedName") != owner {
		return "", fmt.Errorf("%s is not owned by %s", stringField(instance, "qualifiedName"), owner)
	}
	partDefinition, err := oneReference(instance, "partDefinition")
	if err != nil || partDefinition != reference(port, "owner") {
		return "", fmt.Errorf("%s has the wrong part definition", stringField(instance, "qualifiedName"))
	}
	return stringField(instance, "declaredName") + "." + stringField(port, "declaredName"), nil
}

func itemPorts(g modelGraph, qualifiedName string) (map[string]node, error) {
	definition, err := graphNodeNamed(g, qualifiedName)
	if err != nil {
		return nil, err
	}
	members, err := references(definition, "ownedMember")
	if err != nil {
		return nil, err
	}
	ports := map[string]node{}
	for _, id := range members {
		member, err := graphNode(g, id)
		if err != nil {
			return nil, err
		}
		if stringField(member, "@type") == "ItemUsage" {
			ports[stringField(member, "declaredName")] = member
		}
	}
	return ports, nil
}

func checkConnections(g modelGraph) (int, error) {
	conjugate := map[string]string{}
	for _, item := range g.byID {
		if stringField(item, "@type") == "PortDefinition" {
			if target := reference(item, "conjugatedPortDefinition"); target != "" {
				conjugate[target] = stringField(item, "@id")
			}
		}
	}
	routes := map[string][2]string{}
	for _, connector := range g.byID {
		if stringField(connector, "@type") != "ConnectionUsage" {
			continue
		}
		owner, err := graphNode(g, reference(connector, "owner"))
		if err != nil {
			return 0, err
		}
		ownerName := stringField(owner, "qualifiedName")
		if ownerName != systemOwner && ownerName != brokerOwner && ownerName != adapterOwner {
			continue
		}
		source, err := connectionEndpoint(g, connector, "source")
		if err != nil {
			return 0, err
		}
		target, err := connectionEndpoint(g, connector, "target")
		if err != nil {
			return 0, err
		}
		sourceType, sourceConjugated, err := portSignature(g, source, conjugate)
		if err != nil {
			return 0, err
		}
		targetType, targetConjugated, err := portSignature(g, target, conjugate)
		if err != nil {
			return 0, err
		}
		name := stringField(connector, "declaredName")
		if sourceType != targetType {
			return 0, fmt.Errorf("%s connects incompatible ports", stringField(connector, "qualifiedName"))
		}
		if (sourceConjugated == targetConjugated) != (ownerName == brokerOwner && delegated[name]) {
			return 0, fmt.Errorf("%s uses incompatible port directions", stringField(connector, "qualifiedName"))
		}
		if ownerName == adapterOwner {
			if err := checkNativeRoute(g, connector, source, target, sourceType); err != nil {
				return 0, err
			}
		} else {
			sourcePath, err := outerPath(g, connector, source, "source", ownerName)
			if err != nil {
				return 0, err
			}
			targetPath, err := outerPath(g, connector, target, "target", ownerName)
			if err != nil {
				return 0, err
			}
			if stringField(connector, "qualifiedName") != ownerName+"::"+name {
				return 0, fmt.Errorf("%s is not named under its owning part", stringField(connector, "qualifiedName"))
			}
			if expected, ok := outerPaths[ownerName][name]; !ok || expected != [2]string{sourcePath, targetPath} {
				return 0, fmt.Errorf("%s connects unexpected instance paths %q and %q", stringField(connector, "qualifiedName"), sourcePath, targetPath)
			}
		}
		qualified := stringField(connector, "qualifiedName")
		if _, duplicate := routes[qualified]; duplicate {
			return 0, fmt.Errorf("duplicate connection %s", qualified)
		}
		routes[qualified] = [2]string{stringField(source, "qualifiedName"), stringField(target, "qualifiedName")}
	}
	if _, ok := routes[adapterOwner+"::nativeExecution"]; !ok {
		return 0, errors.New("native execution connection is missing")
	}
	if len(routes) != 26 {
		return 0, fmt.Errorf("got %d connections, want 26", len(routes))
	}
	if routes[systemOwner+"::workspaceReview"] != [2]string{guiOwner + "::reviews", brokerOwner + "::engineerDecisions"} ||
		routes[systemOwner+"::workspaceWorkflow"] != [2]string{guiOwner + "::workflows", brokerOwner + "::engineerWorkflows"} ||
		routes[systemOwner+"::engineerReview"] != [2]string{cliOwner + "::broker", brokerOwner + "::engineerDecisions"} ||
		routes[systemOwner+"::engineerWorkflow"] != [2]string{cliOwner + "::workflows", brokerOwner + "::engineerWorkflows"} ||
		routes[brokerOwner+"::engineerRequests"] != [2]string{brokerOwner + "::engineerWorkflows", "SysengOperationGateway::OperationGateway::engineerWork"} {
		return 0, errors.New("engineer workflow routes do not match the catalog")
	}
	if err := checkNativePortFields(g); err != nil {
		return 0, err
	}
	if err := checkProviderExchangeFields(g); err != nil {
		return 0, err
	}
	return len(routes), nil
}

func checkNativePortFields(g modelGraph) error {
	ports, err := itemPorts(g, nativePort)
	if err != nil {
		return err
	}
	expected := map[string][2]string{
		"launch":   {"in", "NativeScenarioLaunch"},
		"cancel":   {"in", "NativeScenarioCancel"},
		"evidence": {"out", "NativeScenarioFrame"},
	}
	if len(ports) != len(expected) {
		return fmt.Errorf("native port fields %v do not match %v", mapKeys(ports), mapKeys(expected))
	}
	for name, want := range expected {
		field, ok := ports[name]
		if !ok || stringField(field, "direction") != want[0] {
			return fmt.Errorf("native field %s has wrong direction", name)
		}
		definition, err := oneReference(field, "itemDefinition")
		if err != nil {
			return err
		}
		itemType, err := graphNode(g, definition)
		if err != nil || stringField(itemType, "qualifiedName") != nativePrefix+want[1] {
			return fmt.Errorf("native field %s has wrong item type", name)
		}
	}
	return nil
}

func checkProviderExchangeFields(g modelGraph) error {
	workflow, err := itemPorts(g, "SysengWorkflowDispatchInterface::WorkflowDispatchPort")
	if err != nil {
		return err
	}
	exchanges := map[string]map[string]string{
		"SysengModelEvidenceInterface::ModelEvidencePort":                 {"request": "modelRequest", "result": "modelEvidence"},
		"SysengRepositoryEvidenceInterface::RepositoryEvidencePort":       {"request": "repositoryRequest", "result": "repositoryEvidence"},
		"SysengRecordsInterface::ProjectRecordsPort":                      {"selection": "recordSelection", "records": "projectRecords", "update": "recordUpdate", "commit": "commitReceipt"},
		"SysengVerificationExecutionInterface::VerificationExecutionPort": {"target": "checkTarget", "result": "runnerEvidence"},
	}
	for providerName, fields := range exchanges {
		ports, err := itemPorts(g, providerName)
		if err != nil {
			return err
		}
		for providerField, ownerField := range fields {
			provided, ok := ports[providerField]
			if !ok {
				return fmt.Errorf("missing provider field %s.%s", providerName, providerField)
			}
			owned, ok := workflow[ownerField]
			if !ok {
				return fmt.Errorf("missing gateway field %s", ownerField)
			}
			providedTypes, err := references(provided, "itemDefinition")
			if err != nil {
				return err
			}
			ownedTypes, err := references(owned, "itemDefinition")
			if err != nil {
				return err
			}
			if !slices.Equal(providedTypes, ownedTypes) {
				return fmt.Errorf("%s has a different item definition", ownerField)
			}
			if !((stringField(provided, "direction") == "in" && stringField(owned, "direction") == "out") ||
				(stringField(provided, "direction") == "out" && stringField(owned, "direction") == "in")) {
				return fmt.Errorf("%s has incompatible exchange directions", ownerField)
			}
		}
	}
	runnerTypeID, err := oneReference(workflow["runnerEvidence"], "itemDefinition")
	if err != nil {
		return err
	}
	runnerType, err := graphNode(g, runnerTypeID)
	if err != nil {
		return err
	}
	runnerMembers, err := references(runnerType, "ownedMember")
	if err != nil {
		return err
	}
	runnerFields := map[string]bool{}
	for _, id := range runnerMembers {
		field, err := graphNode(g, id)
		if err != nil {
			return err
		}
		if stringField(field, "@type") == "ItemUsage" || stringField(field, "@type") == "AttributeUsage" {
			runnerFields[stringField(field, "declaredName")] = true
		}
	}
	if !equalStrings(runnerFields, stringSet("launchCause", "launchObservations", "ended")) {
		return fmt.Errorf("runner evidence fields %v", mapKeys(runnerFields))
	}
	policyPorts, err := itemPorts(g, "SysengRecordsInterface::ProjectRecordsResult")
	if err != nil {
		return err
	}
	policyID, err := oneReference(policyPorts["policy"], "itemDefinition")
	if err != nil {
		return err
	}
	policy, err := graphNode(g, policyID)
	if err != nil {
		return err
	}
	policyMembers, err := references(policy, "ownedMember")
	if err != nil {
		return err
	}
	policyFields := map[string]bool{}
	for _, id := range policyMembers {
		field, err := graphNode(g, id)
		if err != nil {
			return err
		}
		policyFields[stringField(field, "declaredName")] = true
	}
	for _, name := range []string{"attemptId", "operation", "policyRevision"} {
		if !policyFields[name] {
			return fmt.Errorf("project policy is missing %s", name)
		}
	}
	if policyFields["toolAvailable"] || policyFields["actualRoute"] {
		return errors.New("project policy contains live tool route data")
	}
	selectionPorts, err := itemPorts(g, "SysengRecordsInterface::RecordSelection")
	if err != nil {
		return err
	}
	attempt, ok := selectionPorts["attempt"]
	if !ok {
		return errors.New("project records selection has no attempt")
	}
	attemptID, err := oneReference(attempt, "itemDefinition")
	if err != nil {
		return err
	}
	attemptType, err := graphNode(g, attemptID)
	if err != nil || stringField(attemptType, "qualifiedName") != "SysengUC15Interface::AgentAttempt" {
		return errors.New("project records attempt type is not UC15 AgentAttempt")
	}
	return nil
}

const workspace = "SysengWorkspaceInterface::"

func checkCatalog(g modelGraph, root string) error {
	byName := map[string]node{}
	parents := map[string]map[string]bool{}
	for _, item := range g.byID {
		if name := stringField(item, "qualifiedName"); name != "" {
			byName[name] = item
		}
		if stringField(item, "@type") == "Subclassification" {
			specific, general := reference(item, "specific"), reference(item, "general")
			if specific != "" && general != "" {
				if parents[specific] == nil {
					parents[specific] = map[string]bool{}
				}
				parents[specific][general] = true
			}
		}
	}
	ancestors := func(id string) map[string]bool {
		found := map[string]bool{}
		pending := make([]string, 0, len(parents[id]))
		for parent := range parents[id] {
			pending = append(pending, parent)
		}
		for len(pending) > 0 {
			parent := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			if !found[parent] {
				found[parent] = true
				for ancestor := range parents[parent] {
					pending = append(pending, ancestor)
				}
			}
		}
		return found
	}
	protected := stringSet(
		contracts+"AuthenticatedCaller", "SysengUC15Interface::AgentAttempt", "SysengUC15Effect::AttemptConditions",
		"SysengUC02Attempt::PlanningAttempt", "SysengUC02Attempt::RequestEvidence", "SysengUC10Attempt::RunnerEvidence",
		"SysengUC01Drafts::UC01ApprovalReply", "SysengUC01Checks::UC01ValidationAttempt",
		"SysengUC14Validation::Submission", "SysengRecordsInterface::StoreReceipt",
	)
	trustedNames := stringSet(
		"callerId", "principalId", "projectId", "role", "responder", "attemptId", "actualRoute",
		"saveSucceeded", "checkedInputs", "actualBuild", "allChecksSucceeded", "stepPermits", "toolAvailable",
	)
	checkCallerFields := func(item node) error {
		pending := []string{stringField(item, "@id")}
		visited := map[string]bool{}
		for len(pending) > 0 {
			id := pending[len(pending)-1]
			pending = pending[:len(pending)-1]
			current, ok := g.byID[id]
			if !ok || visited[id] || current["isLibraryElement"] == true {
				continue
			}
			visited[id] = true
			name := stringField(current, "qualifiedName")
			if protected[name] {
				return fmt.Errorf("caller fields depend on protected type %s", name)
			}
			for parent := range parents[id] {
				pending = append(pending, parent)
			}
			members, err := references(current, "ownedMember")
			if err != nil {
				return err
			}
			for _, memberID := range members {
				member, err := graphNode(g, memberID)
				if err != nil {
					return err
				}
				kind := stringField(member, "@type")
				if kind == "ItemUsage" || kind == "AttributeUsage" {
					name := stringField(member, "declaredName")
					if trustedNames[name] {
						return fmt.Errorf("caller fields contain trusted field %s", stringField(member, "qualifiedName"))
					}
					types, err := references(member, "type")
					if err != nil {
						return err
					}
					pending = append(pending, types...)
				}
			}
		}
		return nil
	}

	agentBase, err := nameID(byName, contracts+"AgentCall")
	if err != nil {
		return err
	}
	engineerBase, err := nameID(byName, contracts+"EngineerCall")
	if err != nil {
		return err
	}
	replyBase, err := nameID(byName, contracts+"WorkflowReply")
	if err != nil {
		return err
	}
	catalogBytes, err := os.ReadFile(filepath.Join(root, "docs/interfaces.md"))
	if err != nil {
		return err
	}
	items := map[string]bool{}
	useCases := map[int]bool{}
	guiCalls := map[string]struct {
		uc                        int
		channel, operation, reply string
	}{
		workspace + "StartExamination":                        {14, "GUI", "startExamination", workspace + "WorkspaceStatus"},
		workspace + "ReadExamination":                         {14, "GUI", "readExamination", workspace + "WorkspaceStatus"},
		workspace + "ReadWorkspace":                           {1, "GUI", "readWorkspace", workspace + "WorkspaceStatus"},
		workspace + "TraceModel":                              {9, "GUI", "traceModel", workspace + "ModelTrace"},
		"SysengEngineerTraceInterfaces::TraceCorrespondences": {9, "CLI / GUI", "syseng trace", "SysengEngineerTraceInterfaces::CorrespondenceReply"},
	}
	agentUCs := intSet(1, 2, 3, 4, 5, 11, 12, 13, 14)
	engineerUCs := intSet(2, 6, 7, 8, 9, 10)
	for lineNumber, line := range strings.Split(string(catalogBytes), "\n") {
		if !strings.HasPrefix(line, "| UC") {
			continue
		}
		columns := strings.Split(line, "|")
		if len(columns) != 8 {
			return fmt.Errorf("invalid interface catalog row at line %d", lineNumber+1)
		}
		fields := make([]string, 6)
		for i := range fields {
			fields[i] = strings.TrimSpace(columns[i+1])
		}
		use, channel, requestName, replyName, trace := fields[0], fields[1], strings.Trim(fields[3], "`"), strings.Trim(fields[4], "`"), fields[5]
		uc, err := strconv.Atoi(strings.TrimPrefix(use, "UC"))
		if err != nil {
			return fmt.Errorf("invalid use case %q: %w", use, err)
		}
		request, ok := byName[requestName]
		if !ok {
			return fmt.Errorf("unknown request type %s", requestName)
		}
		reply, ok := byName[replyName]
		if !ok {
			return fmt.Errorf("unknown reply type %s", replyName)
		}
		requestID, replyID := stringField(request, "@id"), stringField(reply, "@id")
		roles := ancestors(requestID)
		spec, gui := guiCalls[requestName]
		if gui != strings.Contains(channel, "GUI") || gui && (channel != spec.channel ||
			strings.Trim(fields[2], "`") != spec.operation || uc != spec.uc || replyName != spec.reply) {
			return fmt.Errorf("unexpected GUI mapping for %s", requestName)
		}
		if gui {
			delete(guiCalls, requestName)
		}
		isAgent, isEngineer := strings.Contains(channel, "MCP"), gui || strings.Contains(channel, "CLI")
		if roles[agentBase] != isAgent || roles[engineerBase] != isEngineer {
			return fmt.Errorf("catalog channel does not match request type %s", requestName)
		}
		if isAgent && !agentUCs[uc] {
			return fmt.Errorf("agent channel is not allowed for UC%d", uc)
		}
		if isEngineer && !gui && !engineerUCs[uc] && !(uc == 1 && requestName == "SysengUC01EarlySimulationInterface::RequestEarlySimulation") {
			return fmt.Errorf("engineer channel is not allowed for UC%d", uc)
		}
		if !ancestors(replyID)[replyBase] {
			return fmt.Errorf("reply type %s does not inherit WorkflowReply", replyName)
		}
		if !strings.Contains(trace, fmt.Sprintf("R-UC%02d", uc)) || !strings.Contains(trace, fmt.Sprintf("VC-UC%02d", uc)) {
			return fmt.Errorf("catalog row %s lacks requirement or verification trace", use)
		}
		if err := checkCallerFields(request); err != nil {
			return err
		}
		if items[requestID] {
			return fmt.Errorf("duplicate request type %s", requestName)
		}
		items[requestID], useCases[uc] = true, true
	}
	if len(guiCalls) != 0 {
		return fmt.Errorf("missing GUI operations: %v", guiCalls)
	}
	public := map[string]bool{}
	for id, item := range g.byID {
		if stringField(item, "@type") == "ItemDefinition" && item["isAbstract"] != true {
			lineage := ancestors(id)
			if lineage[agentBase] || lineage[engineerBase] {
				public[id] = true
			}
		}
	}
	if !equalStrings(public, items) {
		return fmt.Errorf("catalog request types differ from public types; missing %v unexpected %v", difference(public, items), difference(items, public))
	}
	wantUseCases := map[int]bool{}
	for uc := range agentUCs {
		wantUseCases[uc] = true
	}
	for uc := range engineerUCs {
		wantUseCases[uc] = true
	}
	if !equalInts(useCases, wantUseCases) {
		return fmt.Errorf("catalog use cases %v want %v", intKeys(useCases), intKeys(wantUseCases))
	}
	const reviewPackage = "SysengUC01ReviewInterface::"
	reviewBase, err := nameID(byName, reviewPackage+"ReviewCommand")
	if err != nil {
		return err
	}
	for _, command := range []string{reviewPackage + "ReadReviewOffer", reviewPackage + "DecideReviewOffer", reviewPackage + "ReopenApprovedStage", workspace + "ReadApprovalPoints", workspace + "ReplaceApprovalPoints"} {
		review, ok := byName[command]
		if !ok {
			return fmt.Errorf("missing protected review command %s", command)
		}
		lineage := ancestors(stringField(review, "@id"))
		if !lineage[reviewBase] || lineage[agentBase] || lineage[engineerBase] {
			return fmt.Errorf("protected review command %s has invalid authority", command)
		}
		if err := checkCallerFields(review); err != nil {
			return err
		}
	}
	if !strings.Contains(string(catalogBytes), "R-UC15-01–04") || !strings.Contains(string(catalogBytes), "VC-UC15-01–04") {
		return errors.New("catalog is missing the UC15 requirement or verification range")
	}
	return nil
}

func nameID(byName map[string]node, name string) (string, error) {
	item, ok := byName[name]
	if !ok {
		return "", fmt.Errorf("missing type %s", name)
	}
	return stringField(item, "@id"), nil
}

func intSet(values ...int) map[int]bool {
	set := make(map[int]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func equalStrings(left, right map[string]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for value := range left {
		if !right[value] {
			return false
		}
	}
	return true
}

func equalInts(left, right map[int]bool) bool {
	if len(left) != len(right) {
		return false
	}
	for value := range left {
		if !right[value] {
			return false
		}
	}
	return true
}

func difference(left, right map[string]bool) []string {
	var values []string
	for value := range left {
		if !right[value] {
			values = append(values, value)
		}
	}
	slices.Sort(values)
	return values
}

func mapKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func intKeys(values map[int]bool) []int {
	keys := make([]int, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func modelGraphCache(t *testing.T) modelGraph {
	t.Helper()
	globalModelCache.once.Do(func() {
		root := repositoryRoot()
		g, err := exportGraph(context.Background(), sysmlPath(), root, t.TempDir(), modelSources(t, root), nil)
		if err != nil {
			globalModelCache.err = err
			return
		}
		globalModelCache.graph = g
	})
	if globalModelCache.err != nil {
		t.Fatal(globalModelCache.err)
	}
	return globalModelCache.graph
}

var globalModelCache struct {
	once  sync.Once
	graph modelGraph
	err   error
}

func TestExportFailureNeverReusesOutput(t *testing.T) {
	for _, control := range []struct {
		name    string
		status  int
		payload *string
	}{{"nonzero with stale-shaped output", 1, stringPointer("[{}]")}, {"success without output", 0, nil}, {"success with malformed output", 0, stringPointer("[")}, {"success with empty graph", 0, stringPointer("[]")}, {"missing element type", 0, stringPointer(`[{"@id":"1"}]`)}, {"invalid element type", 0, stringPointer(`[{"@id":"1","@type":1}]`)}} {
		t.Run(control.name, func(t *testing.T) {
			snapshot := t.TempDir()
			output := filepath.Join(snapshot, "resolved.json")
			if err := os.WriteFile(output, []byte("[{}]"), 0600); err != nil {
				t.Fatal(err)
			}
			runner := func(_ context.Context, _ string, _ string, args []string) (exportResult, error) {
				out := outputArgument(t, args)
				if control.payload != nil {
					if err := os.WriteFile(out, []byte(*control.payload), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return exportResult{exitCode: control.status, stderr: "export failed"}, nil
			}
			if _, err := exportGraph(context.Background(), "sysml", snapshot, snapshot, nil, runner); err == nil {
				t.Fatal("failed export was accepted")
			}
			if control.payload == nil {
				if _, err := os.Stat(output); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("stale export remained after failure: %v", err)
				}
			}
		})
	}
}

func TestExportTimeoutReportsStageAndDeadline(t *testing.T) {
	root := t.TempDir()
	runner := func(ctx context.Context, _ string, _ string, _ []string) (exportResult, error) {
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) < exportTimeout-2*time.Second {
			t.Fatalf("export deadline was not 300 seconds: %v %v", deadline, ok)
		}
		return exportResult{}, context.DeadlineExceeded
	}
	_, err := exportGraph(context.Background(), "sysml", root, root, []string{"private.sysml"}, runner)
	if err == nil || !strings.Contains(err.Error(), "export exceeded 300 seconds") || strings.Contains(err.Error(), "private.sysml") {
		t.Fatalf("unexpected timeout report %v", err)
	}
}

func TestCheckConnectionsCompleteTopology(t *testing.T) {
	count, err := checkConnections(modelGraphCache(t))
	if err != nil {
		t.Fatal(err)
	}
	if count != 26 {
		t.Fatalf("got %d typed connections, want 26", count)
	}
}

func TestCheckCatalogAuthority(t *testing.T) {
	if err := checkCatalog(modelGraphCache(t), repositoryRoot()); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceCatalogRejectsChangedRoute(t *testing.T) {
	g := modelGraphCache(t)
	text, err := os.ReadFile(filepath.Join(repositoryRoot(), "docs/interfaces.md"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "docs"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, change := range [][2]string{{"MCP | `syseng_design`", "GUI | `startDesign`"}, {"GUI | `startExamination`", "MCP | `startExamination`"}, {"GUI | `traceModel`", "GUI | `readWorkspace`"}, {"CLI / GUI | `syseng trace`", "GUI | `syseng trace`"}} {
		altered := strings.Replace(string(text), change[0], change[1], 1)
		if altered == string(text) {
			t.Fatal("missing source row", change[0])
		}
		if err := os.WriteFile(filepath.Join(root, "docs/interfaces.md"), []byte(altered), 0600); err != nil {
			t.Fatal(err)
		}
		if err := checkCatalog(g, root); err == nil {
			t.Errorf("accepted altered operation %s", change[1])
		}
	}
}

func TestCheckConnectionsRejectsMissingOrDuplicateLink(t *testing.T) {
	base := modelGraphCache(t)
	link, err := graphNodeNamed(base, adapterOwner+"::nativeExecution")
	if err != nil {
		t.Fatal(err)
	}
	for _, duplicate := range []bool{false, true} {
		t.Run(fmt.Sprintf("duplicate=%t", duplicate), func(t *testing.T) {
			g := cloneGraph(base)
			if duplicate {
				copy := cloneNode(link)
				copy["@id"] = "extra"
				g.byID["extra"] = copy
			} else {
				delete(g.byID, stringField(link, "@id"))
			}
			if _, err := checkConnections(g); err == nil {
				t.Fatal("invalid topology was accepted")
			}
		})
	}
}

func TestCheckConnectionsRejectsPeerPathCrossing(t *testing.T) {
	base := modelGraphCache(t)
	codex, err := graphNodeNamed(base, systemOwner+"::codexMcp")
	if err != nil {
		t.Fatal(err)
	}
	claude, err := graphNodeNamed(base, systemOwner+"::claudeCodeMcp")
	if err != nil {
		t.Fatal(err)
	}
	for _, sides := range [][]string{{"source", "target"}, {"target"}} {
		name := strings.Join(sides, "+")
		t.Run(name, func(t *testing.T) {
			g := cloneGraph(base)
			for _, side := range sides {
				codexEnd, err := oneReference(codex, side)
				if err != nil {
					t.Fatal(err)
				}
				claudeEnd, err := oneReference(claude, side)
				if err != nil {
					t.Fatal(err)
				}
				other, err := graphNode(g, claudeEnd)
				if err != nil {
					t.Fatal(err)
				}
				changed, err := graphNode(g, codexEnd)
				if err != nil {
					t.Fatal(err)
				}
				changed = cloneNode(changed)
				changed["chainingFeature"] = other["chainingFeature"]
				g.byID[codexEnd] = changed
			}
			if _, err := checkConnections(g); err == nil {
				t.Fatal("cross-host peer link was accepted")
			}
		})
	}
}

func TestCheckConnectionsRejectsCrossedGui(t *testing.T) {
	g := cloneGraph(modelGraphCache(t))
	gui, err := graphNodeNamed(g, systemOwner+"::workspaceReview")
	if err != nil {
		t.Fatal(err)
	}
	cli, err := graphNodeNamed(g, systemOwner+"::engineerReview")
	if err != nil {
		t.Fatal(err)
	}
	crossed := cloneNode(gui)
	crossed["source"] = cli["source"]
	g.byID[stringField(gui, "@id")] = crossed
	if _, err := checkConnections(g); err == nil {
		t.Fatal("accepted the CLI endpoint in place of the graphical workspace")
	}
}

func TestCheckConnectionsRejectsInvalidNativeRoute(t *testing.T) {
	base := modelGraphCache(t)
	link, err := graphNodeNamed(base, adapterOwner+"::nativeExecution")
	if err != nil {
		t.Fatal(err)
	}
	sourceID, err := oneReference(link, "source")
	if err != nil {
		t.Fatal(err)
	}
	targetEndID, err := oneReference(link, "target")
	if err != nil {
		t.Fatal(err)
	}
	source, _ := graphNode(base, sourceID)
	targetEnd, _ := graphNode(base, targetEndID)
	port, err := graphNode(base, reference(targetEnd, "featureTarget"))
	if err != nil {
		t.Fatal(err)
	}
	connectorMembership := reference(link, "owningMembership")
	sourceMembership := reference(source, "owningMembership")
	cases := []struct {
		name   string
		id     string
		field  string
		change any
	}{{"public connector", connectorMembership, "visibility", "public"}, {"public source", sourceMembership, "visibility", "public"}, {"wrong source port type", sourceID, "portDefinition", port["portDefinition"]}, {"wrong target instance path", targetEndID, "chainingFeature", func() any {
		refs, _ := references(targetEnd, "chainingFeature")
		if len(refs) < 2 {
			return []any{}
		}
		return toReferences(refs[1:])
	}()}, {"reversed connector", stringField(link, "@id"), "target", link["source"]}}
	for _, control := range cases {
		t.Run(control.name, func(t *testing.T) {
			g := cloneGraph(base)
			original, err := graphNode(g, control.id)
			if err != nil {
				t.Fatal(err)
			}
			changed := cloneNode(original)
			changed[control.field] = control.change
			g.byID[control.id] = changed
			if _, err := checkConnections(g); err == nil {
				t.Fatal("invalid native route was accepted")
			}
		})
	}
}

func TestCheckConnectionsRejectsNativeDirectionAndTypeChanges(t *testing.T) {
	base := modelGraphCache(t)
	ports, err := itemPorts(base, nativePort)
	if err != nil {
		t.Fatal(err)
	}
	launch, cancel := ports["launch"], ports["cancel"]
	for _, control := range []struct {
		name   string
		field  string
		change any
	}{{"direction", "direction", "out"}, {"item type", "itemDefinition", cancel["itemDefinition"]}} {
		t.Run(control.name, func(t *testing.T) {
			g := cloneGraph(base)
			changed := cloneNode(launch)
			changed[control.field] = control.change
			g.byID[stringField(launch, "@id")] = changed
			if _, err := checkConnections(g); err == nil {
				t.Fatal("invalid native command field was accepted")
			}
		})
	}
}

func TestCheckConnectionsRejectsGatewayProviderTypeChanges(t *testing.T) {
	base := modelGraphCache(t)
	workflow, err := itemPorts(base, "SysengWorkflowDispatchInterface::WorkflowDispatchPort")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := itemPorts(base, "SysengModelEvidenceInterface::ModelEvidencePort")
	if err != nil {
		t.Fatal(err)
	}
	for _, control := range []struct {
		name string
		item node
		bad  node
	}{{"provider type", provider["request"], provider["result"]}, {"gateway type", workflow["modelRequest"], workflow["modelEvidence"]}} {
		t.Run(control.name, func(t *testing.T) {
			g := cloneGraph(base)
			changed := cloneNode(control.item)
			changed["itemDefinition"] = control.bad["itemDefinition"]
			g.byID[stringField(control.item, "@id")] = changed
			if _, err := checkConnections(g); err == nil {
				t.Fatal("mismatched gateway/provider item type was accepted")
			}
		})
	}
}

func cloneGraph(g modelGraph) modelGraph {
	copy := modelGraph{byID: make(map[string]node, len(g.byID))}
	for id, item := range g.byID {
		copy.byID[id] = item
	}
	return copy
}

func cloneNode(item node) node {
	copy := make(node, len(item))
	for key, value := range item {
		copy[key] = value
	}
	return copy
}

func stringPointer(value string) *string { return &value }

func outputArgument(t *testing.T, args []string) string {
	t.Helper()
	for index := 0; index+1 < len(args); index++ {
		if args[index] == "-o" {
			return args[index+1]
		}
	}
	t.Fatal("export command has no output path")
	return ""
}

func toReferences(ids []string) []any {
	refs := make([]any, len(ids))
	for index, id := range ids {
		refs[index] = map[string]any{"@id": id}
	}
	return refs
}
