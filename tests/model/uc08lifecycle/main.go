package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const pinnedSysMLVersion = "sysml v0.13.0"

type lifecycleCase struct {
	name, model, mode, state, reason string
	actions                          []string
}

var lifecycleCases = []lifecycleCase{
	{"denied", "unreadable", "fast", "blockedBeforeStart", "read failure", nil},
	{"refused", "M", "launchRefused", "blockedBeforeStart", "gateway refused launch", nil},
	{"early", "M", "immediateStop", "interrupted", "execution interrupted at start", nil},
	{"emptyRun", "M", "empty", "completed", "", nil},
	{"fastRun", "M", "fast", "completed", "", []string{"begin", "finish"}},
	{"slowRun", "M", "slow", "completed", "", []string{"begin", "sample", "sample", "finish"}},
	{"later", "M", "missingLater", "interrupted", "missing downstream behaviour", []string{"begin"}},
	{"timeout", "M", "timedOut", "interrupted", "timer interrupted execution", []string{"begin", "sample"}},
	{"retry", "corrected", "fast", "completed", "", []string{"begin", "finish"}},
}

type sysmlReport struct {
	Checks      []checkResult   `json:"checks"`
	Diagnostics []diagnostic    `json:"diagnostics"`
	Errors      json.RawMessage `json:"errors"`
	Exit        int             `json:"exit"`
}

type checkResult struct {
	Subject string        `json:"subject"`
	Status  string        `json:"status"`
	Lines   []string      `json:"lines"`
	Values  []resultValue `json:"values"`
}

type resultValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type diagnostic struct {
	Message string `json:"message"`
}

type invocation struct {
	report   sysmlReport
	stdout   string
	stderr   string
	exitCode int
}

type evidenceRecord struct {
	Command       []string `json:"command"`
	Executable    string   `json:"executable"`
	Fixture       string   `json:"fixture"`
	FixtureSHA256 string   `json:"fixture_sha256"`
	Exit          int      `json:"exit"`
	Stdout        string   `json:"stdout"`
	Stderr        string   `json:"stderr"`
}

func main() {
	modelRoot := flag.String("model-root", ".", "repository root containing the selected model")
	sysmlPath := flag.String("sysml", "sysml", "pinned OpenSysML executable")
	flag.Parse()
	if err := verify(*modelRoot, *sysmlPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func verify(modelRoot, sysmlPath string) error {
	root, err := filepath.Abs(modelRoot)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "model")); err != nil {
		return fmt.Errorf("model root %q has no model directory: %w", root, err)
	}
	if err := checkSysMLVersion(sysmlPath); err != nil {
		return err
	}
	contracts := filepath.Join(root, "model/behaviour/workflows/UC08/UC08_exercise.sysml")
	base, err := os.ReadFile(contracts)
	if err != nil {
		return err
	}
	fixture, err := buildFixture(string(base))
	if err != nil {
		return err
	}
	sources, err := modelSources(root, contracts)
	if err != nil {
		return err
	}

	flags := []string{"-trace", "-schedule", "declared"}
	for _, c := range lifecycleCases {
		flags = append(flags, "-instantiate", "UC08LifeTrace::"+c.name)
	}
	flags = append(flags, "-action", "UC08LifeTrace::drive", "-advance", "3")
	drive, err := runSysML(sysmlPath, "drive", sources, flags, fixture)
	if err != nil {
		return err
	}
	if err := requireSuccess("nine coexisting lifecycle instances", drive); err != nil {
		return err
	}
	if err := verifySummary(drive.report.Checks[0]); err != nil {
		return err
	}

	for _, c := range lifecycleCases {
		flags := []string{"-trace", "-state", "UC08LifeTrace::" + c.name + "State", "-advance", "2"}
		trace, err := runSysML(sysmlPath, "state-"+c.name, sources, flags, fixture)
		if err != nil {
			return err
		}
		if err := verifyTrace(c, trace); err != nil {
			return err
		}
	}

	faulty, err := malformedResultFixture(fixture)
	if err != nil {
		return err
	}
	fault, err := runSysML(sysmlPath, "malformed", sources,
		[]string{"-trace", "-state", "UC08LifeTrace::emptyRunState", "-advance", "2"}, faulty)
	if err != nil {
		return err
	}
	if err := verifyMalformedGuard(fault); err != nil {
		return err
	}
	fmt.Printf("%d UC08 lifecycle instances and malformed-reply guard check passed\n", len(lifecycleCases))
	return nil
}

func checkSysMLVersion(sysmlPath string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, sysmlPath, "-version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("OpenSysML version check failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	firstLine := strings.SplitN(string(output), "\n", 2)[0]
	if strings.TrimSuffix(firstLine, "\r") != pinnedSysMLVersion {
		return fmt.Errorf("OpenSysML must be pinned to %s; got %q", pinnedSysMLVersion, strings.TrimSpace(string(output)))
	}
	return nil
}

func modelSources(root, exclude string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(filepath.Join(root, "model"), func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".sysml" || filepath.Clean(path) == filepath.Clean(exclude) {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func buildFixture(contract string) (string, error) {
	const importLine = "    private import ScalarValues::String;"
	if strings.Count(contract, importLine) != 1 {
		return "", errors.New("UC08 exercise contract import changed; update the native fixture deliberately")
	}
	contract = strings.Replace(contract, importLine,
		importLine+"\n    private import SequenceFunctions::isEmpty;", 1)
	providers := []struct{ name, body string }{
		{"CheckExercisePrerequisite", `assign blocker := if selection.modelKey == "unreadable" ? "read failure" else ();`},
		{"ResolveScenario", `assign blocker := (); assign resolvedScenario := selection.scenarioKey;`},
		{"CheckScenarioStart", `assign blocker := ();`},
		{"ExecuteScenario", scenarioExecutor},
	}
	for _, provider := range providers {
		var err error
		contract, err = injectActionBody(contract, provider.name, provider.body)
		if err != nil {
			return "", err
		}
	}
	var source strings.Builder
	source.WriteString(contract)
	source.WriteString("\npackage UC08LifeTrace {\n")
	source.WriteString("    private import SysengUC08Lifecycle::*;\n    private import SysengUC08Exercise::*;\n")
	source.WriteString("    private import ScalarValues::*;\n    private import SequenceFunctions::*;\n")
	for _, c := range lifecycleCases {
		request := requestValue(c)
		fmt.Fprintf(&source, "part %s { exhibit state life : ExerciseInvocationLifecycle { in item :>> submitted = %s; } }\n", c.name, request)
		fmt.Fprintf(&source, "state %sState : ExerciseInvocationLifecycle { in item :>> submitted = %s; }\n", c.name, request)
	}
	source.WriteString("action drive {\n")
	for _, c := range lifecycleCases {
		fmt.Fprintf(&source, "out attribute %s_reason : String[*];\n", c.name)
		fmt.Fprintf(&source, "out attribute %s_hasRecord : Boolean;\n", c.name)
		fmt.Fprintf(&source, "out attribute %s_actions : String[*] ordered nonunique;\n", c.name)
		fmt.Fprintf(&source, "out attribute %s_states : String[*];\n", c.name)
		fmt.Fprintf(&source, "out attribute %s_outputs : String[*];\n", c.name)
	}
	source.WriteString("out attribute bothInFlight : Boolean;\nfirst start;\n")
	source.WriteString("then action during { assign bothInFlight := fastRun.life.reply->isEmpty() and slowRun.life.reply->isEmpty(); }\n")
	source.WriteString("then accept after 2 [SI::s]; then action inspect {\n")
	for _, c := range lifecycleCases {
		fmt.Fprintf(&source, "assign %s_reason := %s.life.reply.reason;\n", c.name, c.name)
		fmt.Fprintf(&source, "assign %s_hasRecord := %s.life.reply.observations->notEmpty();\n", c.name, c.name)
		fmt.Fprintf(&source, "assign %s_actions := %s.life.reply.observations.actionOrder;\n", c.name, c.name)
		fmt.Fprintf(&source, "assign %s_states := %s.life.reply.observations.stateChanges;\n", c.name, c.name)
		fmt.Fprintf(&source, "assign %s_outputs := %s.life.reply.observations.outputs;\n", c.name, c.name)
	}
	source.WriteString("}\nthen done;\n}\n}\n")
	return source.String(), nil
}

func injectActionBody(source, name, body string) (string, error) {
	marker := "    action def " + name + " {"
	start := strings.Index(source, marker)
	if start < 0 || strings.Count(source, marker) != 1 {
		return "", fmt.Errorf("expected one UC08 action definition %s", name)
	}
	relativeEnd := strings.Index(source[start:], "\n    }")
	if relativeEnd < 0 {
		return "", fmt.Errorf("UC08 action definition %s has no simple closing boundary", name)
	}
	end := start + relativeEnd
	return source[:end] + "\n        " + body + source[end:], nil
}

func requestValue(c lifecycleCase) string {
	return "new ScenarioRequest(modelKey = " + strconv.Quote(c.model) +
		", scenarioKey = \"S\", suppliedInputs = (" + strconv.Quote(c.mode) + "))"
}

const scenarioExecutor = `attribute journal : String[*] ordered nonunique;
        first start;
        then accept after 1 [SI::s];
        then decide;
            if selection.suppliedInputs == "launchRefused" then refusedLaunch;
            if selection.suppliedInputs == "immediateStop" then stopped;
            if selection.suppliedInputs == "empty" then recordEvidence;
            else beginScenario;
        action beginScenario { assign journal := ("begin"); }
        then decide;
            if selection.suppliedInputs == "missingLater" then stopped;
            if selection.suppliedInputs == "fast" then finishScenario;
            else sampleOnce;
        action sampleOnce { assign journal := (journal, "sample"); }
        then decide;
            if selection.suppliedInputs == "timedOut" then stopped;
            else sampleAgain;
        action sampleAgain { assign journal := (journal, "sample"); }
        then finishScenario;
        action finishScenario { assign journal := (journal, "finish"); }
        then recordEvidence;
        action stopped {
            assign stopCause := if selection.suppliedInputs == "missingLater" ? "missing downstream behaviour"
                else if selection.suppliedInputs == "timedOut" ? "timer interrupted execution"
                else "execution interrupted at start";
        }
        then recordEvidence;
        action refusedLaunch { assign stopCause := "gateway refused launch"; }
        then done;
        action recordEvidence {
            assign observed := new RunObservations(actionOrder = journal,
                stateChanges = if journal->isEmpty() ? () else ("entered " + scenario + " " + selection.suppliedInputs),
                outputs = if journal->isEmpty() ? () else (selection.modelKey + " " + selection.suppliedInputs));
        }
        then done;`

func malformedResultFixture(source string) (string, error) {
	const valid = "assign observed := new RunObservations("
	if strings.Count(source, valid) != 1 {
		return "", errors.New("UC08 fixture recordEvidence assignment changed unexpectedly")
	}
	return strings.Replace(source, valid, "assign observed := if true ? () else new RunObservations(", 1), nil
}

func runSysML(sysmlPath, label string, modelFiles, flags []string, source string) (invocation, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	args := append([]string{"-no-record-cache", "-warnings-as-errors", "-format", "json"}, flags...)
	args = append(args, modelFiles...)
	args = append(args, "-")
	executable, err := exec.LookPath(sysmlPath)
	if err != nil {
		return invocation{}, fmt.Errorf("locate OpenSysML executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	cmd := exec.CommandContext(ctx, sysmlPath, args...)
	cmd.Stdin = strings.NewReader(source)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	result := invocation{stdout: stdout.String(), stderr: stderr.String()}
	if err != nil {
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) {
			return result, fmt.Errorf("run OpenSysML: %w", err)
		}
		result.exitCode = exitError.ExitCode()
	}
	if dir := os.Getenv("SYSENG_VERIFICATION_EVIDENCE_DIR"); dir != "" {
		if err := writeEvidence(dir, label, executable, args, source, result); err != nil {
			return result, err
		}
	}
	if err := json.Unmarshal(stdout.Bytes(), &result.report); err != nil {
		return result, fmt.Errorf("decode OpenSysML JSON (exit %d): %w\n%s\n%s", result.exitCode, err, result.stdout, result.stderr)
	}
	return result, nil
}

func writeEvidence(dir, label, executable string, args []string, source string, result invocation) error {
	hash := sha256.Sum256([]byte(source))
	record, err := json.MarshalIndent(evidenceRecord{
		Command:       append([]string{executable}, args...),
		Executable:    executable,
		Fixture:       source,
		FixtureSHA256: fmt.Sprintf("%x", hash),
		Exit:          result.exitCode,
		Stdout:        result.stdout,
		Stderr:        result.stderr,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create verification evidence directory: %w", err)
	}
	file, err := os.CreateTemp(dir, "uc08-lifecycle-"+label+"-*.json")
	if err != nil {
		return fmt.Errorf("create native verification evidence in %s: %w", dir, err)
	}
	if _, err := file.Write(record); err != nil {
		file.Close()
		os.Remove(file.Name())
		return fmt.Errorf("write native verification evidence %s: %w", file.Name(), err)
	}
	if err := file.Close(); err != nil {
		os.Remove(file.Name())
		return fmt.Errorf("close native verification evidence %s: %w", file.Name(), err)
	}
	return nil
}

func requireSuccess(name string, result invocation) error {
	if result.exitCode == 0 && result.report.Exit == 0 && len(result.report.Diagnostics) == 0 && len(result.report.Checks) == 1 && result.report.Checks[0].Status == "holds" {
		return nil
	}
	return fmt.Errorf("%s failed (exit %d): %s", name, result.exitCode, failureDetails(result.report, result.stderr))
}

func verifySummary(check checkResult) error {
	want := map[string]any{"bothInFlight": true}
	for _, c := range lifecycleCases {
		want[c.name+"_reason"] = stringList(c.reason)
		want[c.name+"_hasRecord"] = c.state != "blockedBeforeStart"
		want[c.name+"_actions"] = c.actions
		states, outputs := []string(nil), []string(nil)
		if len(c.actions) > 0 {
			states = []string{"entered S " + c.mode}
			outputs = []string{c.model + " " + c.mode}
		}
		want[c.name+"_states"], want[c.name+"_outputs"] = states, outputs
	}
	values := make(map[string]string, len(check.Values))
	for _, value := range check.Values {
		values[value.Name] = value.Value
	}
	for name, expected := range want {
		encoded, ok := values[name]
		if !ok {
			return fmt.Errorf("lifecycle summary omitted %s", name)
		}
		var got any
		if err := json.Unmarshal([]byte(encoded), &got); err != nil {
			return fmt.Errorf("decode lifecycle summary %s: %w", name, err)
		}
		if !matches(got, expected) {
			return fmt.Errorf("lifecycle summary %s: got %#v, want %#v", name, got, expected)
		}
	}
	return nil
}

func stringList(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func matches(got, want any) bool {
	expected, isSequence := want.([]string)
	if !isSequence {
		return reflect.DeepEqual(got, want)
	}
	var actual []string
	switch value := got.(type) {
	case nil:
	case string:
		actual = []string{value}
	case []any:
		for _, item := range value {
			text, ok := item.(string)
			if !ok {
				return false
			}
			actual = append(actual, text)
		}
	default:
		return false
	}
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		if actual[i] != expected[i] {
			return false
		}
	}
	return true
}

func verifyTrace(c lifecycleCase, result invocation) error {
	if err := requireSuccess("trace "+c.name, result); err != nil {
		return err
	}
	check := result.report.Checks[0]
	if check.Subject != "UC08LifeTrace::"+c.name+"State" {
		return fmt.Errorf("trace %s subject: got %q", c.name, check.Subject)
	}
	lines := strings.Join(check.Lines, "\n")
	moves := transitionPattern.FindAllStringSubmatch(lines, -1)
	if len(moves) != 1 || moves[0][1] != "evaluating" || moves[0][2] != c.state || !strings.Contains(lines, "Current state: "+c.state) {
		return fmt.Errorf("trace %s ended in unexpected state: %s", c.name, lines)
	}
	leaf := map[string]string{"blockedBeforeStart": "reportUnreadable", "completed": "returnCompleted", "interrupted": "reportInterruption"}[c.state]
	if c.mode == "launchRefused" {
		leaf = "reportLaunchFailure"
	}
	path := []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario", leaf}
	if leaf == "reportUnreadable" {
		path = []string{"readModel", leaf}
	}
	var tokens []string
	for _, match := range tokenPattern.FindAllStringSubmatch(lines, -1) {
		tokens = append(tokens, match[1])
	}
	visible := map[string]bool{}
	for _, step := range []string{"readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario", "reportUnreadable", "reportLaunchFailure", "returnCompleted", "reportInterruption"} {
		visible[step] = true
	}
	var observedPath, actions []string
	for _, token := range tokens {
		if visible[token] {
			observedPath = append(observedPath, token)
		}
		if action, ok := map[string]string{"beginScenario": "begin", "sampleOnce": "sample", "sampleAgain": "sample", "finishScenario": "finish"}[token]; ok {
			actions = append(actions, action)
		}
	}
	if !reflect.DeepEqual(observedPath, path) {
		return fmt.Errorf("trace %s action path: got %v, want %v", c.name, observedPath, path)
	}
	if !reflect.DeepEqual(actions, c.actions) {
		return fmt.Errorf("trace %s scenario actions: got %v, want %v", c.name, actions, c.actions)
	}
	if strings.Count(lines, "stmt assign reply") != 1 {
		return fmt.Errorf("trace %s did not retain exactly one reply", c.name)
	}
	reply, transition := strings.Index(lines, "stmt assign reply"), strings.Index(lines, "transition: evaluating")
	terminal := strings.Index(lines, "@"+leaf)
	if terminal < 0 || reply <= terminal || transition <= reply {
		return fmt.Errorf("trace %s reply was not retained between the outcome and terminal transition", c.name)
	}
	return nil
}

func verifyMalformedGuard(result invocation) error {
	if result.exitCode == 0 || result.report.Exit == 0 {
		return errors.New("malformed launch result was accepted")
	}
	if !strings.Contains(failureDetails(result.report, result.stderr), "decision node runRoute has no true guard") {
		return fmt.Errorf("malformed result failed for the wrong reason: %s", failureDetails(result.report, result.stderr))
	}
	return nil
}

func failureDetails(report sysmlReport, stderr string) string {
	var details strings.Builder
	for _, diagnostic := range report.Diagnostics {
		details.WriteString(diagnostic.Message + "\n")
	}
	for _, check := range report.Checks {
		if check.Status != "holds" {
			details.WriteString(check.Subject + "\n" + strings.Join(check.Lines, "\n") + "\n")
		}
	}
	if raw := strings.TrimSpace(string(report.Errors)); raw != "" {
		details.WriteString(raw + "\n")
	}
	if raw := strings.TrimSpace(stderr); raw != "" {
		details.WriteString(raw)
	}
	return strings.TrimSpace(details.String())
}

var (
	transitionPattern = regexp.MustCompile(`transition: (\w+) -> (\w+)`)
	tokenPattern      = regexp.MustCompile(`token \d+@(\w+)`)
)
