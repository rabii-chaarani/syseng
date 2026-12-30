package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	expectedVersion = "sysml v0.13.0"
	documentedCase  = "VC-UC03-03"
)

var verdicts = map[string]string{
	"[VerdictKind::pass]":         "pass",
	"[VerdictKind::fail]":         "fail",
	"[VerdictKind::inconclusive]": "inconclusive",
}

var errTraceEvidenceIdentity = errors.New("Trace evidence does not belong to this case, run or model snapshot")
var errInvalidCLIArguments = errors.New("unexpected positional arguments")

var (
	materializeMarker = regexp.MustCompile("^\\[trace\\] materialize: (beginScope|endScope) #\\d+$")
	assignMarker      = regexp.MustCompile("^\\[trace\\]\\s+stmt assign (captureStarted|captureComplete)$")
	tokenMarker       = regexp.MustCompile("^\\[trace\\] step \\d+: token \\d+@(\\w+)\\b")
)

type orderedObject struct {
	keys   []string
	values map[string]any
}

func newObject() *orderedObject {
	return &orderedObject{values: make(map[string]any)}
}

func (o *orderedObject) Set(key string, value any) {
	if _, exists := o.values[key]; !exists {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *orderedObject) Get(key string) any {
	if o == nil {
		return nil
	}
	return o.values[key]
}

func (o *orderedObject) Has(key string) bool {
	if o == nil {
		return false
	}
	_, exists := o.values[key]
	return exists
}

func (o *orderedObject) Keys() []string {
	if o == nil {
		return nil
	}
	return append([]string(nil), o.keys...)
}

func (o *orderedObject) MarshalJSON() ([]byte, error) {
	var output bytes.Buffer
	output.WriteByte('{')
	for index, key := range o.keys {
		if index > 0 {
			output.WriteByte(',')
		}
		encodedKey, err := marshalNoHTML(key)
		if err != nil {
			return nil, err
		}
		encodedValue, err := marshalNoHTML(o.values[key])
		if err != nil {
			return nil, err
		}
		output.Write(encodedKey)
		output.WriteByte(':')
		output.Write(encodedValue)
	}
	output.WriteByte('}')
	return ensureASCII(output.Bytes()), nil
}

func marshalNoHTML(value any) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(output.Bytes(), []byte{'\n'}), nil
}

func ensureASCII(value []byte) []byte {
	var output bytes.Buffer
	for len(value) > 0 {
		r, size := utf8.DecodeRune(value)
		if r == utf8.RuneError && size == 1 {
			output.WriteByte(value[0])
			value = value[1:]
			continue
		}
		if r <= 0x7f {
			output.WriteRune(r)
		} else if r <= 0xffff {
			fmt.Fprintf(&output, "\\u%04x", r)
		} else {
			pair := utf16.Encode([]rune{r})
			fmt.Fprintf(&output, "\\u%04x\\u%04x", pair[0], pair[1])
		}
		value = value[size:]
	}
	return output.Bytes()
}

func decodeOrdered(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, fmt.Errorf("trailing JSON data")
		}
		return nil, err
	}
	return value, nil
}

func decodeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token := token.(type) {
	case json.Delim:
		switch token {
		case '{':
			object := newObject()
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, fmt.Errorf("expected object key")
				}
				value, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				object.Set(key, value)
			}
			_, err := decoder.Token()
			return object, err
		case '[':
			var values []any
			for decoder.More() {
				value, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				values = append(values, value)
			}
			_, err := decoder.Token()
			return values, err
		}
		return nil, fmt.Errorf("unexpected JSON delimiter %q", token)
	default:
		return token, nil
	}
}

func objectValue(value any) *orderedObject {
	object, _ := value.(*orderedObject)
	return object
}

func mapValue(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func get(value any, key string) any {
	if object, ok := value.(*orderedObject); ok {
		return object.Get(key)
	}
	if object, ok := value.(map[string]any); ok {
		return object[key]
	}
	return nil
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func listValue(value any) []any {
	items, _ := value.([]any)
	return items
}

func truthy(value any) bool {
	switch value := value.(type) {
	case nil:
		return false
	case bool:
		return value
	case string:
		return value != ""
	case json.Number:
		return value != "0"
	case float64:
		return value != 0
	case int:
		return value != 0
	case []any:
		return len(value) != 0
	case *orderedObject:
		return value != nil && len(value.keys) != 0
	case map[string]any:
		return len(value) != 0
	default:
		return true
	}
}

type environment struct {
	root         string
	tests        string
	model        string
	verification string
	scenarios    string
}

func locate() (environment, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return environment{}, fmt.Errorf("cannot locate Stage 9 runner source")
	}
	source, err := filepath.Abs(source)
	if err != nil {
		return environment{}, err
	}
	tests := filepath.Clean(filepath.Join(filepath.Dir(source), ".."))
	root := filepath.Clean(filepath.Join(tests, "..", ".."))
	model := filepath.Join(root, "model")
	return environment{
		root: root, tests: tests, model: model,
		verification: filepath.Join(model, "verification"),
		scenarios:    filepath.Join(tests, "Stage9_scenarios.json"),
	}, nil
}

func modelSources(env environment) ([]string, error) {
	var sources []string
	err := filepath.WalkDir(env.model, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && filepath.Ext(path) == ".sysml" {
			sources = append(sources, path)
		}
		return nil
	})
	sort.Strings(sources)
	return sources, err
}

func fileDigest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:]), nil
}

func modelDigest(env environment, sources []string) (string, error) {
	digest := sha256.New()
	for _, path := range sources {
		relative, err := filepath.Rel(env.root, path)
		if err != nil {
			return "", err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		fileHash := sha256.Sum256(data)
		digest.Write([]byte(filepath.ToSlash(relative)))
		digest.Write([]byte{0})
		digest.Write(fileHash[:])
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func fixturesFor(env environment, scope *orderedObject) ([]string, error) {
	fixture := stringValue(scope.Get("fixture"))
	if fixture == "" {
		return nil, fmt.Errorf("scenario scope is missing its fixture")
	}
	paths := []string{filepath.Join(env.tests, filepath.FromSlash(fixture))}
	for _, dependency := range listValue(scope.Get("fixtureDependencies")) {
		paths = append(paths, filepath.Join(env.tests, filepath.FromSlash(stringValue(dependency))))
	}
	return paths, nil
}

func fixtureDigest(env environment, scope *orderedObject) (string, error) {
	fixtures, err := fixturesFor(env, scope)
	if err != nil {
		return "", err
	}
	paths := append([]string{env.scenarios}, fixtures...)
	if provider := objectValue(scope.Get("provider")); provider != nil {
		paths = append(paths, filepath.Join(env.tests, filepath.FromSlash(stringValue(get(provider, "bindings")))))
	}
	digest := sha256.New()
	for _, path := range paths {
		relative, err := filepath.Rel(env.root, path)
		if err != nil {
			return "", err
		}
		fileHash, err := fileDigest(path)
		if err != nil {
			return "", err
		}
		decodedHash, err := hex.DecodeString(fileHash)
		if err != nil {
			return "", err
		}
		digest.Write([]byte(filepath.ToSlash(relative)))
		digest.Write([]byte{0})
		digest.Write(decodedHash)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func resolveSysML() (string, string, error) {
	path, err := exec.LookPath("sysml")
	if err != nil {
		return "", "", fmt.Errorf("OpenSysML executable sysml is not on PATH: %w", err)
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	result, err := exec.Command(path, "--version").Output()
	if err != nil {
		return "", "", fmt.Errorf("could not read OpenSysML version: %w", err)
	}
	version := strings.SplitN(string(result), "\n", 2)[0]
	if version != expectedVersion {
		return "", "", fmt.Errorf("Stage 9 requires OpenSysML 0.13.0, found %s", version)
	}
	tool, err := fileDigest(path)
	return path, tool, err
}

func exportGraph(env environment, sysml string, sources []string) ([]map[string]any, error) {
	directory, err := os.MkdirTemp("", "syseng-stage9-bindings-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(directory)
	output := filepath.Join(directory, "resolved.json")
	_ = os.Remove(output)
	arguments := []string{sysml, "-no-record-cache", "-convert", "api-json", "-o", output}
	arguments = append(arguments, sources...)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	command.Dir = env.root
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("OpenSysML export exceeded 300 seconds")
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return nil, fmt.Errorf("Could not export the resolved model.\n%s", strings.ReplaceAll(detail, directory+"/", ""))
	}
	if _, err := os.Stat(output); err != nil {
		return nil, fmt.Errorf("Could not export the resolved model.\n%s", strings.TrimSpace(stderr.String()))
	}
	data, err := os.ReadFile(output)
	if err != nil {
		return nil, err
	}
	var graph []map[string]any
	if err := json.Unmarshal(data, &graph); err != nil {
		return nil, err
	}
	if len(graph) == 0 {
		return nil, fmt.Errorf("OpenSysML did not export a model element array")
	}
	return graph, nil
}

func graphMap(graph []map[string]any) map[string]map[string]any {
	result := make(map[string]map[string]any, len(graph))
	for _, element := range graph {
		result[stringValue(element["@id"])] = element
	}
	return result
}

func ownerID(value any) (string, bool, error) {
	if !truthy(value) {
		return "", false, nil
	}
	owner, ok := value.(map[string]any)
	if !ok {
		return "", false, fmt.Errorf("modeled owner must be an object")
	}
	id, exists := owner["@id"]
	if !exists || !truthy(id) {
		return "", false, nil
	}
	ownerID, ok := id.(string)
	if !ok {
		return "", false, fmt.Errorf("modeled owner @id must be a string")
	}
	return ownerID, true, nil
}

func resolvedName(element map[string]any, graph map[string]map[string]any) (string, error) {
	var parts []string
	seen := make(map[string]bool)
	for element != nil && stringValue(element["declaredName"]) != "" {
		id := stringValue(element["@id"])
		if seen[id] {
			break
		}
		seen[id] = true
		parts = append(parts, stringValue(element["declaredName"]))
		owner, ok, err := ownerID(element["owner"])
		if err != nil {
			return "", err
		}
		if !ok {
			break
		}
		element = graph[owner]
	}
	for left, right := 0, len(parts)-1; left < right; left, right = left+1, right-1 {
		parts[left], parts[right] = parts[right], parts[left]
	}
	return strings.Join(parts, "::"), nil
}

func executionLinks(graph []map[string]any) []map[string]any {
	var links []map[string]any
	for _, element := range graph {
		if stringValue(element["@type"]) == "Dependency" &&
			strings.HasPrefix(stringValue(element["declaredName"]), "modeledVerification") {
			links = append(links, element)
		}
	}
	return links
}

func modeledBindings(env environment, graph []map[string]any, required map[string]bool, supplied []map[string]any) (*orderedObject, map[string]bool, error) {
	canonical := make(map[string]bool)
	caseByElement := make(map[string]string)
	for _, element := range graph {
		caseID := stringValue(element["declaredShortName"])
		if stringValue(element["@type"]) != "VerificationCaseDefinition" || !strings.HasPrefix(caseID, "VC-") {
			continue
		}
		if canonical[caseID] {
			return nil, nil, fmt.Errorf("Duplicate canonical case %s", caseID)
		}
		canonical[caseID] = true
		caseByElement[stringValue(element["@id"])] = caseID
	}
	links := supplied
	if links == nil {
		links = executionLinks(graph)
	}
	byID := graphMap(graph)
	bindings := newObject()
	for _, link := range links {
		clientID, err := singleReferenceID(link["client"])
		if err != nil {
			return nil, nil, fmt.Errorf("Modeled verification needs exactly one case and one procedure")
		}
		supplierID, err := singleReferenceID(link["supplier"])
		if err != nil {
			return nil, nil, fmt.Errorf("Modeled verification needs exactly one case and one procedure")
		}
		caseID := caseByElement[clientID]
		supplier := byID[supplierID]
		if !required[caseID] || caseID == documentedCase || bindings.Get(caseID) != nil {
			return nil, nil, fmt.Errorf("Unexpected or duplicate modeled verification case %s", caseID)
		}
		if stringValue(get(supplier, "@type")) != "AnalysisCaseDefinition" {
			return nil, nil, fmt.Errorf("%s must link to an analysis definition", caseID)
		}
		ownerID, hasOwner, err := ownerID(get(supplier, "owner"))
		if err != nil {
			return nil, nil, err
		}
		var owner map[string]any
		if hasOwner {
			owner = byID[ownerID]
		}
		document := stringValue(get(owner, "sysx:sourceDocument"))
		if document == "" {
			document = stringValue(get(supplier, "sysx:sourceDocument"))
		}
		parts := strings.Split(caseID, "-")
		if document == "" || len(parts) < 2 || !underExecutionUnit(env, document, parts[1]) {
			return nil, nil, fmt.Errorf("%s must link to its verification execution unit, got %s", caseID, document)
		}
		name, err := resolvedName(supplier, byID)
		if err != nil {
			return nil, nil, err
		}
		bindings.Set(caseID, name)
	}
	if !sameKeys(bindings.keys, required) {
		missing := missingKeys(bindings.keys, required)
		return nil, nil, fmt.Errorf("Missing modeled verification cases %v", missing)
	}
	return bindings, canonical, nil
}

func singleReferenceID(value any) (string, error) {
	references, ok := value.([]any)
	if !ok || len(references) != 1 {
		return "", fmt.Errorf("expected a one-element reference array")
	}
	reference, ok := references[0].(map[string]any)
	if !ok {
		return "", fmt.Errorf("expected a reference object")
	}
	id, ok := reference["@id"].(string)
	if !ok || id == "" {
		return "", fmt.Errorf("reference has no nonempty string @id")
	}
	return id, nil
}

func underExecutionUnit(env environment, document, useCase string) bool {
	path := document
	if !filepath.IsAbs(path) {
		path = filepath.Join(env.root, filepath.FromSlash(path))
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	expected := filepath.Join(env.verification, useCase)
	relative, err := filepath.Rel(expected, path)
	if err != nil || relative == "." || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return false
	}
	return strings.HasPrefix(filepath.Base(path), useCase+"_execution")
}

func sameKeys(keys []string, required map[string]bool) bool {
	if len(keys) != len(required) {
		return false
	}
	for _, key := range keys {
		if !required[key] {
			return false
		}
	}
	return true
}

func missingKeys(keys []string, required map[string]bool) []string {
	present := make(map[string]bool, len(keys))
	for _, key := range keys {
		present[key] = true
	}
	var missing []string
	for key := range required {
		if !present[key] {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	return missing
}

func checkMappingControls(env environment, graph []map[string]any, required map[string]bool) error {
	links := executionLinks(graph)
	if len(links) < 2 {
		return fmt.Errorf("not enough modeled-verification links for controls")
	}
	missing := append([]map[string]any(nil), links[1:]...)
	duplicate := append(append([]map[string]any(nil), links...), links[0])
	first := links[0]
	clientID, err := singleReferenceID(first["client"])
	if err != nil {
		return fmt.Errorf("first modeled-verification link has no unique client")
	}
	supplierID, err := singleReferenceID(first["supplier"])
	if err != nil {
		return fmt.Errorf("first modeled-verification link has no unique supplier")
	}
	wrongLink := cloneLink(first)
	wrongLink["supplier"] = []any{map[string]any{"@id": clientID}}
	wrongType := append([]map[string]any{wrongLink}, links[1:]...)
	badClientShape := cloneLinks(links)
	badClientShape[0]["client"] = map[string]any{"@id": clientID}
	badClientID := cloneLinks(links)
	badClientID[0]["client"] = []any{map[string]any{"@id": ""}}
	badSupplierShape := cloneLinks(links)
	badSupplierShape[0]["supplier"] = map[string]any{"@id": supplierID}
	badSupplierID := cloneLinks(links)
	badSupplierID[0]["supplier"] = []any{map[string]any{}}
	badSupplierCount := cloneLinks(links)
	badSupplierCount[0]["supplier"] = append(referenceValues(first["supplier"]), referenceValues(first["supplier"])...)
	for _, invalid := range [][]map[string]any{
		missing, duplicate, wrongType, badClientShape, badClientID, badSupplierShape, badSupplierID, badSupplierCount,
	} {
		if _, _, err := modeledBindings(env, graph, required, invalid); err == nil {
			return fmt.Errorf("accepted a missing, duplicate or wrong-type verification mapping")
		}
	}
	return nil
}

func cloneLink(link map[string]any) map[string]any {
	copy := make(map[string]any, len(link))
	for key, value := range link {
		copy[key] = value
	}
	return copy
}

func cloneLinks(links []map[string]any) []map[string]any {
	copies := make([]map[string]any, len(links))
	for index, link := range links {
		copies[index] = cloneLink(link)
	}
	return copies
}

func referenceValues(value any) []any {
	references, _ := value.([]any)
	return append([]any(nil), references...)
}

type evidenceIdentity struct {
	caseID   string
	scenario string
	command  []string
	model    string
	fixture  string
	tool     string
	report   string
}

type evidence struct {
	caseID   string
	scenario string
	command  []string
	model    string
	fixture  string
	tool     string
	report   string
}

type solverResult struct {
	exitCode int
	stdout   string
	stderr   string
}

type traceMarker struct {
	index int
	name  string
}

func (e evidence) identity() evidenceIdentity {
	reportHash := sha256.Sum256([]byte(e.report))
	return evidenceIdentity{
		caseID: e.caseID, scenario: e.scenario, command: append([]string(nil), e.command...),
		model: e.model, fixture: e.fixture, tool: e.tool, report: hex.EncodeToString(reportHash[:]),
	}
}

func (e evidence) check() (map[string]any, error) {
	report, err := parseObject([]byte(e.report))
	if err != nil {
		return nil, err
	}
	checks := listValue(report["checks"])
	if len(checks) != 1 {
		return nil, fmt.Errorf("%s: expected one solver check", e.caseID)
	}
	check := mapValue(checks[0])
	if check == nil {
		return nil, fmt.Errorf("%s: solver check is not an object", e.caseID)
	}
	return check, nil
}

func (e evidence) values() (*orderedObject, error) {
	check, err := e.check()
	if err != nil {
		return nil, err
	}
	pins, ok := check["values"].([]any)
	if !ok {
		return nil, fmt.Errorf("%s: observation values must be an array", e.caseID)
	}
	values := newObject()
	for _, item := range pins {
		pin := mapValue(item)
		if pin == nil {
			return nil, fmt.Errorf("%s: invalid observation pin", e.caseID)
		}
		name, ok := pin["name"].(string)
		if !ok {
			return nil, fmt.Errorf("%s: observation pin has no string name", e.caseID)
		}
		value, present := pin["value"]
		if !present {
			return nil, fmt.Errorf("%s: observation pin %s has no value", e.caseID, name)
		}
		if _, duplicate := values.values[name]; duplicate {
			return nil, fmt.Errorf("%s: duplicate observation pin", e.caseID)
		}
		values.Set(name, value)
	}
	return values, nil
}

func (e evidence) verdict() (string, error) {
	values, err := e.values()
	if err != nil {
		return "", err
	}
	value := stringValue(values.Get("verdict"))
	verdict, ok := verdicts[value]
	if !ok {
		return "", fmt.Errorf("%s: unrecognized verdict %q", e.caseID, value)
	}
	return verdict, nil
}

func (e evidence) summary() (*orderedObject, error) {
	values, err := e.values()
	if err != nil {
		return nil, err
	}
	verdict, err := e.verdict()
	if err != nil {
		return nil, err
	}
	identity := e.identity()
	summary := newObject()
	summary.Set("case", e.caseID)
	summary.Set("scenario", e.scenario)
	summary.Set("command", e.command)
	summary.Set("model_sha256", e.model)
	summary.Set("fixture_sha256", e.fixture)
	summary.Set("tool_sha256", e.tool)
	summary.Set("report_sha256", identity.report)
	summary.Set("verdict", verdict)
	summary.Set("observations", values)
	return summary, nil
}

func parseObject(data []byte) (map[string]any, error) {
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func execute(env environment, sysml, caseID string, scope, scenario *orderedObject,
	procedure, revision, tool string) (evidence, error) {
	scenarioName, nameOK := scenario.Get("name").(string)
	arguments, argumentsOK := scenario.Get("args").(string)
	if !nameOK || scenarioName == "" || !scenario.Has("args") || !argumentsOK {
		return evidence{}, fmt.Errorf("%s: scenario name must be nonempty and args must be a string", caseID)
	}
	fixtureHash, err := fixtureDigest(env, scope)
	if err != nil {
		return evidence{}, err
	}
	fixtures, err := fixturesFor(env, scope)
	if err != nil {
		return evidence{}, err
	}
	subject := stringValue(scope.Get("subject"))
	var flags []string
	if truthy(scope.Get("timed")) {
		flags = []string{"-trace", "-schedule", "declared"}
	}
	modelPaths, source, err := boundProvider(env, scope)
	if err != nil {
		return evidence{}, err
	}
	call := procedure + "(" + arguments + ") " + subject
	command := []string{sysml, "-no-record-cache", "-warnings-as-errors", "-format", "json",
		"-instantiate", subject}
	command = append(command, flags...)
	command = append(command, "-analysis", call)
	command = append(command, modelPaths...)
	command = append(command, fixtures...)
	if source != "" {
		command = append(command, "-")
	}
	result, err := runSysML(command, source)
	if err != nil {
		return evidence{}, err
	}
	report, err := parseObject([]byte(result.stdout))
	if err != nil {
		return evidence{}, fmt.Errorf("%s %s failed to execute\n%s\n%s", caseID,
			scenarioName, result.stderr, result.stdout)
	}
	if result.exitCode != 0 || numeric(report["exit"]) != 0 ||
		truthy(report["errors"]) || truthy(report["diagnostics"]) {
		detail := report["diagnostics"]
		if !truthy(detail) {
			detail = report["errors"]
		}
		if !truthy(detail) {
			detail = report["checks"]
		}
		return evidence{}, fmt.Errorf("%s %s failed to execute\n%s\n%v", caseID,
			scenarioName, result.stderr, detail)
	}
	checks := listValue(report["checks"])
	if len(checks) != 1 {
		return evidence{}, fmt.Errorf("%s %s: expected one solver check", caseID,
			scenarioName)
	}
	check := mapValue(checks[0])
	checkSubject := stringValue(check["subject"])
	if !strings.HasPrefix(checkSubject, procedure+"(") || check["status"] != "holds" {
		return evidence{}, fmt.Errorf("%s %s: unexpected solver report %s", caseID,
			scenarioName, checkSubject)
	}
	item := evidence{
		caseID: caseID, scenario: stringValue(scenario.Get("name")),
		command: command, model: revision, fixture: fixtureHash, tool: tool, report: result.stdout,
	}
	if _, err := item.verdict(); err != nil {
		return evidence{}, err
	}
	currentFixtureHash, err := fixtureDigest(env, scope)
	if err != nil {
		return evidence{}, err
	}
	if currentFixtureHash != fixtureHash {
		return evidence{}, fmt.Errorf("%s: fixture changed during execution", caseID)
	}
	return item, nil
}

func numeric(value any) float64 {
	switch value := value.(type) {
	case float64:
		return value
	case json.Number:
		number, _ := value.Float64()
		return number
	case int:
		return float64(value)
	default:
		return -1
	}
}

func boundProvider(env environment, scope *orderedObject) ([]string, string, error) {
	if !scope.Has("provider") {
		return []string{env.model}, "", nil
	}
	provider := objectValue(scope.Get("provider"))
	if provider == nil {
		return nil, "", fmt.Errorf("provider must be an object")
	}
	workflowName, err := requiredObjectString(provider, "workflow", "provider")
	if err != nil {
		return nil, "", err
	}
	bindingsName, err := requiredObjectString(provider, "bindings", "provider")
	if err != nil {
		return nil, "", err
	}
	workflow := filepath.Join(env.root, filepath.FromSlash(workflowName))
	sourceBytes, err := os.ReadFile(workflow)
	if err != nil {
		return nil, "", err
	}
	source := string(sourceBytes)
	bindingsPath := filepath.Join(env.tests, filepath.FromSlash(bindingsName))
	bindingBytes, err := os.ReadFile(bindingsPath)
	if err != nil {
		return nil, "", err
	}
	bindingsValue, err := decodeOrdered(bindingBytes)
	if err != nil {
		return nil, "", err
	}
	bindings := objectValue(bindingsValue)
	if bindings == nil {
		return nil, "", fmt.Errorf("provider bindings must be an object")
	}
	for _, action := range bindings.Keys() {
		body, ok := bindings.Get(action).(string)
		if action == "" || !ok {
			return nil, "", fmt.Errorf("provider binding %s body must be a string", action)
		}
		source, err = bindBoundary(source, action, body)
		if err != nil {
			return nil, "", fmt.Errorf("provider binding %s: %w", action, err)
		}
	}
	sources, err := modelSources(env)
	if err != nil {
		return nil, "", err
	}
	modelPaths := make([]string, 0, len(sources))
	for _, path := range sources {
		if path != workflow {
			modelPaths = append(modelPaths, path)
		}
	}
	return modelPaths, source, nil
}

func bindBoundary(source, action, body string) (string, error) {
	pattern := "(\\baction " + regexp.QuoteMeta(action) + "\\s*:[^{}]+\\{[^{}]*)(\\})"
	matcher, err := regexp.Compile(pattern)
	if err != nil {
		return "", err
	}
	matches := matcher.FindAllStringSubmatchIndex(source, -1)
	if len(matches) != 1 {
		return "", fmt.Errorf("expected one provider boundary, found %d", len(matches))
	}
	match := matches[0]
	return source[:match[0]] + source[match[2]:match[3]] + "\n" + body + "\n        " +
		source[match[4]:match[5]] + source[match[1]:], nil
}

func runSysML(command []string, source string) (solverResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, command[0], command[1:]...)
	process.Stdin = strings.NewReader(source)
	var stdout, stderr bytes.Buffer
	process.Stdout = &stdout
	process.Stderr = &stderr
	err := process.Run()
	result := solverResult{stdout: stdout.String(), stderr: stderr.String()}
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return solverResult{}, fmt.Errorf("OpenSysML command exceeded 60 seconds")
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			result.exitCode = exit.ExitCode()
		} else {
			return solverResult{}, err
		}
	}
	if evidenceDirectory := os.Getenv("SYSENG_VERIFICATION_EVIDENCE_DIR"); evidenceDirectory != "" {
		if err := saveExecutionEvidence(evidenceDirectory, command, source, result); err != nil {
			return solverResult{}, err
		}
	}
	return result, nil
}

func saveExecutionEvidence(directory string, command []string, source string, result solverResult) error {
	if err := os.MkdirAll(directory, 0o777); err != nil {
		return err
	}
	executable, err := exec.LookPath(command[0])
	if err != nil {
		return err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return err
	}
	executable, err = filepath.Abs(executable)
	if err != nil {
		return err
	}
	fixtureHash := sha256.Sum256([]byte(source))
	record := newObject()
	record.Set("command", command)
	record.Set("executable", executable)
	record.Set("fixture", source)
	record.Set("fixture_sha256", hex.EncodeToString(fixtureHash[:]))
	record.Set("exit", result.exitCode)
	record.Set("stdout", result.stdout)
	record.Set("stderr", result.stderr)
	data, err := marshalNoHTML(record)
	if err != nil {
		return err
	}
	path, err := os.CreateTemp(directory, "check_modeled_verification-*.json")
	if err != nil {
		return err
	}
	name := path.Name()
	if _, err := path.Write(data); err != nil {
		path.Close()
		os.Remove(name)
		return err
	}
	return path.Close()
}

func boundedTrace(item evidence, names []string) (bool, []string, error) {
	check, err := item.check()
	if err != nil {
		return false, nil, err
	}
	lines, err := strictStringArray(check["lines"], item.caseID+" trace lines")
	if err != nil {
		return false, nil, err
	}
	values, err := item.values()
	if err != nil {
		return false, nil, err
	}
	declared := values.Has("captureStarted")
	pattern := materializeMarker
	expected := []string{"beginScope", "endScope"}
	if declared {
		pattern = assignMarker
		expected = []string{"captureStarted", "captureComplete"}
	}
	var markers []traceMarker
	for index, line := range lines {
		if match := pattern.FindStringSubmatch(line); match != nil {
			markers = append(markers, traceMarker{index: index, name: match[1]})
		}
	}
	if value := stringValue(values.Get("captureComplete")); value != "true" ||
		(declared && stringValue(values.Get("captureStarted")) != "true") ||
		!reflect.DeepEqual(markerNames(markers), expected) {
		return false, []string{}, nil
	}
	wanted := make(map[string]bool, len(names))
	for _, name := range names {
		wanted[name] = true
	}
	steps := make([]string, 0)
	for _, line := range lines[markers[0].index+1 : markers[1].index] {
		if match := tokenMarker.FindStringSubmatch(line); match != nil && wanted[match[1]] {
			steps = append(steps, match[1])
		}
	}
	return true, steps, nil
}

func stringSlice(value any) []string {
	values := listValue(value)
	result := make([]string, len(values))
	for index, item := range values {
		result[index] = stringValue(item)
	}
	return result
}

func markerNames(markers []traceMarker) []string {
	names := make([]string, len(markers))
	for index, item := range markers {
		names[index] = item.name
	}
	return names
}

func scoreTrace(env environment, sysml string, scope *orderedObject, item evidence,
	receipt evidenceIdentity, expectedSteps []string) (evidence, []string, error) {
	if !reflect.DeepEqual(item.identity(), receipt) {
		return evidence{}, nil, errTraceEvidenceIdentity
	}
	if item.model == "" {
		return evidence{}, nil, fmt.Errorf("Trace evidence does not belong to this case, run or model snapshot")
	}
	currentModelSources, err := modelSources(env)
	if err != nil {
		return evidence{}, nil, err
	}
	currentModel, err := modelDigest(env, currentModelSources)
	if err != nil {
		return evidence{}, nil, err
	}
	currentFixture, err := fixtureDigest(env, scope)
	if err != nil {
		return evidence{}, nil, err
	}
	currentTool, err := fileDigest(sysml)
	if err != nil {
		return evidence{}, nil, err
	}
	if item.model != currentModel || item.fixture != currentFixture || item.tool != currentTool {
		return evidence{}, nil, fmt.Errorf("Trace evidence does not belong to this case, run or model snapshot")
	}
	trace := objectValue(scope.Get("trace"))
	names := stringSlice(trace.Get("events"))
	complete, steps, err := boundedTrace(item, names)
	if err != nil {
		return evidence{}, nil, err
	}
	arguments := strconvBool(complete) + ", " + eventArgument(steps)
	if expectedSteps != nil {
		arguments += ", " + eventArgument(expectedSteps)
	}
	scenario := newObject()
	scenario.Set("name", item.scenario+" trace")
	scenario.Set("args", arguments)
	judged, err := execute(env, sysml, item.caseID, scope, scenario,
		stringValue(trace.Get("evaluator")), item.model, item.tool)
	return judged, steps, err
}

func strconvBool(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func eventArgument(events []string) string {
	quoted := make([]string, len(events))
	for index, event := range events {
		encoded, _ := marshalNoHTML(event)
		quoted[index] = string(ensureASCII(encoded))
	}
	return "(" + strings.Join(quoted, ", ") + ")"
}

func changedTrace(item evidence, transform func([]string) []string) (evidence, error) {
	report, err := decodeOrdered([]byte(item.report))
	if err != nil {
		return evidence{}, err
	}
	checks := listValue(get(report, "checks"))
	if len(checks) != 1 {
		return evidence{}, fmt.Errorf("trace source has no unique check")
	}
	check := objectValue(checks[0])
	if check == nil {
		return evidence{}, fmt.Errorf("trace source check must be an object")
	}
	lines, err := strictStringArray(check.Get("lines"), item.caseID+" trace lines")
	if err != nil {
		return evidence{}, err
	}
	lines = transform(lines)
	check.Set("lines", lines)
	encoded, err := marshalNoHTML(report)
	if err != nil {
		return evidence{}, err
	}
	item.report = string(encoded)
	return item, nil
}

func checkTraceControls(env environment, sysml string, scope *orderedObject, item evidence) error {
	trace := objectValue(scope.Get("trace"))
	names := stringSlice(trace.Get("events"))
	altered := func(lines []string, reverse bool) []string {
		var indices []int
		for index, line := range lines {
			if match := tokenMarker.FindStringSubmatch(line); match != nil && contains(names, match[1]) {
				indices = append(indices, index)
			}
		}
		if reverse {
			for left, right := 0, len(indices)-1; left < right; left, right = left+1, right-1 {
				lines[indices[left]], lines[indices[right]] = lines[indices[right]], lines[indices[left]]
			}
		} else if len(indices) > 0 {
			index := indices[0]
			lines = append(lines, "")
			copy(lines[index+1:], lines[index:])
			lines[index] = lines[index+1]
		}
		return lines
	}
	controls := []struct {
		label     string
		transform func([]string) []string
		expected  string
	}{
		{"reordered", func(lines []string) []string { return altered(lines, true) }, "fail"},
		{"duplicate", func(lines []string) []string { return altered(lines, false) }, "fail"},
		{"truncated", func(lines []string) []string {
			var kept []string
			for _, line := range lines {
				if !strings.Contains(line, "materialize: endScope") {
					kept = append(kept, line)
				}
			}
			return kept
		}, "inconclusive"},
	}
	for _, control := range controls {
		changed, err := changedTrace(item, control.transform)
		if err != nil {
			return err
		}
		judged, _, err := scoreTrace(env, sysml, scope, changed, changed.identity(), nil)
		if err != nil {
			return err
		}
		verdict, err := judged.verdict()
		if err != nil {
			return err
		}
		if verdict != control.expected {
			return fmt.Errorf("%s trace control: verdict %s, want %s", control.label, verdict, control.expected)
		}
	}
	receipt := item.identity()
	different := item
	different.scenario = "different run"
	_, _, err := scoreTrace(env, sysml, scope, different, receipt, nil)
	if err := requireIdentityError(err); err != nil {
		return err
	}
	return nil
}

func requireIdentityError(err error) error {
	if errors.Is(err, errTraceEvidenceIdentity) {
		return nil
	}
	if err == nil {
		return fmt.Errorf("accepted trace evidence under a different invocation identity")
	}
	return fmt.Errorf("wrong-invocation control returned unrelated error: %w", err)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func run() error {
	reportPath := flag.String("report", "", "write a Stage 9 evidence report to FILE")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("%w: %s", errInvalidCLIArguments, strings.Join(flag.Args(), " "))
	}
	env, err := locate()
	if err != nil {
		return err
	}
	scenarioBytes, err := os.ReadFile(env.scenarios)
	if err != nil {
		return err
	}
	enrollmentValue, err := decodeOrdered(scenarioBytes)
	if err != nil {
		return err
	}
	enrollment := objectValue(enrollmentValue)
	if enrollment == nil {
		return fmt.Errorf("Stage 9 scenario registry must be an object")
	}
	scenarioCount, err := validateRegistry(env, enrollment)
	if err != nil {
		return err
	}
	required := make(map[string]bool, len(enrollment.keys))
	for _, caseID := range enrollment.keys {
		required[caseID] = true
	}
	sysml, tool, err := resolveSysML()
	if err != nil {
		return err
	}
	sources, err := modelSources(env)
	if err != nil {
		return err
	}
	revision, err := modelDigest(env, sources)
	if err != nil {
		return err
	}
	graph, err := exportGraph(env, sysml, sources)
	if err != nil {
		return err
	}
	bindings, canonicalCases, err := modeledBindings(env, graph, required, nil)
	if err != nil {
		return err
	}
	if len(canonicalCases) != 63 || !sameKeys(enrollment.keys, subtractSet(canonicalCases, documentedCase)) {
		return fmt.Errorf("Expected one modeled or documented disposition for each of the 63 canonical cases")
	}
	if err := checkMappingControls(env, graph, required); err != nil {
		return err
	}
	graph = nil

	results := newObject()
	completedScenarios := 0
	for _, caseID := range enrollment.keys {
		scope := objectValue(enrollment.Get(caseID))
		procedure := stringValue(bindings.Get(caseID))
		scenarios := listValue(scope.Get("scenarios"))
		records := make([]any, 0, len(scenarios))
		for _, rawScenario := range scenarios {
			scenario := objectValue(rawScenario)
			item, err := execute(env, sysml, caseID, scope, scenario, procedure, revision, tool)
			if err != nil {
				return err
			}
			expected := stringValue(scenario.Get("verdict"))
			if expected == "" {
				expected = "pass"
			}
			verdict, err := item.verdict()
			if err != nil {
				return err
			}
			if verdict != expected {
				return fmt.Errorf("%s %s: verdict %s, want %s; observations %s",
					caseID, item.scenario, verdict, expected, observationText(item))
			}
			record, err := item.summary()
			if err != nil {
				return err
			}
			if trace := objectValue(scope.Get("trace")); trace != nil {
				var expectedSteps []string
				if raw, present := traceExpected(scenario); present {
					expectedSteps = stringSlice(raw)
				}
				judged, steps, err := scoreTrace(env, sysml, scope, item, item.identity(), expectedSteps)
				if err != nil {
					return err
				}
				traceVerdict, err := judged.verdict()
				if err != nil {
					return err
				}
				if traceVerdict != expected {
					return fmt.Errorf("%s %s: trace verdict %s, want %s; observations %s",
						caseID, item.scenario, traceVerdict, expected, observationText(judged))
				}
				judgment, err := judged.summary()
				if err != nil {
					return err
				}
				traceRecord := newObject()
				traceRecord.Set("steps", steps)
				traceRecord.Set("judgment", judgment)
				record.Set("trace", traceRecord)
				if caseID == "VC-UC02-10" {
					if err := checkTraceControls(env, sysml, scope, item); err != nil {
						return err
					}
				}
			}
			records = append(records, record)
			completedScenarios++
		}
		results.Set(caseID, records)
		fmt.Printf("%s: %d modeled scenarios checked\n", caseID, len(records))
	}
	if completedScenarios != scenarioCount {
		return fmt.Errorf("Executed %d modeled scenarios, expected all %d registered scenarios",
			completedScenarios, scenarioCount)
	}
	fmt.Printf("Stage 9: %d modeled scenarios checked across %d cases\n", completedScenarios, len(enrollment.keys))
	currentSources, err := modelSources(env)
	if err != nil {
		return err
	}
	currentRevision, err := modelDigest(env, currentSources)
	if err != nil {
		return err
	}
	currentTool, err := fileDigest(sysml)
	if err != nil {
		return err
	}
	if currentRevision != revision || currentTool != tool {
		return fmt.Errorf("The reviewed model or tool changed during the run")
	}
	if *reportPath != "" {
		report := newObject()
		report.Set("model_sha256", revision)
		report.Set("tool_sha256", tool)
		report.Set("tool_version", expectedVersion)
		report.Set("canonical_cases", sortedSet(canonicalCases))
		report.Set("bindings", bindings)
		report.Set("results", results)
		data, err := prettyJSON(report)
		if err != nil {
			return err
		}
		if err := os.WriteFile(*reportPath, data, 0o666); err != nil {
			return err
		}
	}
	return nil
}

func traceExpected(scenario *orderedObject) (any, bool) {
	for _, key := range scenario.Keys() {
		if key == "expectedTrace" {
			value := scenario.Get(key)
			return value, value != nil
		}
	}
	return nil, false
}

func observationText(item evidence) string {
	values, err := item.values()
	if err != nil {
		return "<invalid>"
	}
	encoded, err := marshalNoHTML(values)
	if err != nil {
		return "<unencodable>"
	}
	return string(encoded)
}

func validateRegistry(env environment, enrollment *orderedObject) (int, error) {
	scenarioCount := 0
	for _, caseID := range enrollment.Keys() {
		scope := objectValue(enrollment.Get(caseID))
		if scope == nil {
			return 0, fmt.Errorf("%s: scenario scope must be an object", caseID)
		}
		for _, key := range []string{"fixture", "subject"} {
			value := scope.Get(key)
			text, ok := value.(string)
			if !ok || text == "" {
				return 0, fmt.Errorf("%s: %s must be a nonempty string", caseID, key)
			}
		}
		fixturePaths, err := fixturesFor(env, scope)
		if err != nil {
			return 0, err
		}
		for _, path := range fixturePaths {
			if _, err := os.Stat(path); err != nil {
				return 0, fmt.Errorf("%s: fixture %s: %w", caseID, path, err)
			}
		}
		if scope.Has("fixtureDependencies") {
			if _, err := strictStringArray(scope.Get("fixtureDependencies"), caseID+" fixtureDependencies"); err != nil {
				return 0, err
			}
		}
		if scope.Has("timed") {
			if _, ok := scope.Get("timed").(bool); !ok {
				return 0, fmt.Errorf("%s: timed must be a boolean", caseID)
			}
		}
		scenarios, ok := scope.Get("scenarios").([]any)
		if !scope.Has("scenarios") || !ok {
			return 0, fmt.Errorf("%s: scenarios must be an array", caseID)
		}
		scenarioCount += len(scenarios)
		for index, rawScenario := range scenarios {
			scenario := objectValue(rawScenario)
			if scenario == nil {
				return 0, fmt.Errorf("%s scenario %d must be an object", caseID, index+1)
			}
			name, nameOK := scenario.Get("name").(string)
			if !scenario.Has("name") || !nameOK || name == "" {
				return 0, fmt.Errorf("%s scenario %d: name must be a nonempty string", caseID, index+1)
			}
			if _, argsOK := scenario.Get("args").(string); !scenario.Has("args") || !argsOK {
				return 0, fmt.Errorf("%s scenario %d: args must be a string", caseID, index+1)
			}
			if scenario.Has("verdict") {
				verdict, ok := scenario.Get("verdict").(string)
				if !ok || (verdict != "pass" && verdict != "fail" && verdict != "inconclusive") {
					return 0, fmt.Errorf("%s scenario %d: invalid explicit verdict", caseID, index+1)
				}
			}
			if scenario.Has("expectedTrace") && scenario.Get("expectedTrace") != nil {
				if _, err := strictStringArray(scenario.Get("expectedTrace"), caseID+" expectedTrace"); err != nil {
					return 0, err
				}
			}
		}
		if scope.Has("trace") {
			trace := objectValue(scope.Get("trace"))
			if trace == nil {
				return 0, fmt.Errorf("%s: trace must be an object", caseID)
			}
			evaluator, ok := trace.Get("evaluator").(string)
			if !ok || evaluator == "" {
				return 0, fmt.Errorf("%s: trace evaluator must be a nonempty string", caseID)
			}
			if _, err := strictStringArray(trace.Get("events"), caseID+" trace events"); err != nil {
				return 0, err
			}
		}
		if scope.Has("provider") {
			provider := objectValue(scope.Get("provider"))
			if provider == nil {
				return 0, fmt.Errorf("%s: provider must be an object", caseID)
			}
			workflow, err := requiredObjectString(provider, "workflow", caseID+" provider")
			if err != nil {
				return 0, err
			}
			bindings, err := requiredObjectString(provider, "bindings", caseID+" provider")
			if err != nil {
				return 0, err
			}
			workflowPath := filepath.Join(env.root, filepath.FromSlash(workflow))
			if _, err := os.ReadFile(workflowPath); err != nil {
				return 0, fmt.Errorf("%s: provider workflow: %w", caseID, err)
			}
			bindingBytes, err := os.ReadFile(filepath.Join(env.tests, filepath.FromSlash(bindings)))
			if err != nil {
				return 0, fmt.Errorf("%s: provider bindings: %w", caseID, err)
			}
			bindingValue, err := decodeOrdered(bindingBytes)
			if err != nil {
				return 0, fmt.Errorf("%s: provider bindings: %w", caseID, err)
			}
			bindingObject := objectValue(bindingValue)
			if bindingObject == nil {
				return 0, fmt.Errorf("%s: provider bindings must be an object", caseID)
			}
			for _, action := range bindingObject.Keys() {
				if action == "" {
					return 0, fmt.Errorf("%s: provider binding action must be nonempty", caseID)
				}
				if _, ok := bindingObject.Get(action).(string); !ok {
					return 0, fmt.Errorf("%s: provider binding %s body must be a string", caseID, action)
				}
			}
		}
	}
	return scenarioCount, nil
}

func requiredObjectString(object *orderedObject, key, label string) (string, error) {
	value, ok := object.Get(key).(string)
	if !object.Has(key) || !ok || value == "" {
		return "", fmt.Errorf("%s: %s must be a nonempty string", label, key)
	}
	return value, nil
}

func strictStringArray(value any, label string) ([]string, error) {
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array of strings", label)
	}
	result := make([]string, len(items))
	for index, item := range items {
		text, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s item %d must be a string", label, index+1)
		}
		result[index] = text
	}
	return result, nil
}

func keysOfSet(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}

func subtractSet(values map[string]bool, excluded string) map[string]bool {
	result := make(map[string]bool, len(values))
	for value := range values {
		if value != excluded {
			result[value] = true
		}
	}
	return result
}

func sortedSet(values map[string]bool) []string {
	keys := keysOfSet(values)
	sort.Strings(keys)
	return keys
}

func prettyJSON(value any) ([]byte, error) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return ensureASCII(output.Bytes()), nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(commandExitCode(err))
	}
}

func commandExitCode(err error) int {
	if errors.Is(err, errInvalidCLIArguments) {
		return 2
	}
	return 1
}
