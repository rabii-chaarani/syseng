// Package provider checks concrete broker callbacks against verified dispatch rows.
package provider

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	module = "github.com/rabii-chaarani/syseng/"
	binder = "site, provider := BindSysengUC02SaveSaveAndReturnSaveCandidateProvider("
	marker = "UC08_PROVIDER_WITNESS "
	scope  = "SysengUC08Workflow::ExerciseScenarioWorkflow::"
)

type Binding map[string]any

type witness struct {
	owner, pkg, file, test string
	sites                  []string
}

var save = witness{"src/Syseng/broker/planning/owner_save.go", "tests/Syseng/broker", "planning_save_receipt_test.go", "TestGovernedPlanningSaveReturnsExactDurablePlan", []string{"SysengUC02Save::SaveAndReturn::saveCandidate"}}
var scenario = witness{"src/Syseng/broker/modelReviewAndExecution/scenario.go", "tests/Syseng/broker/modelReviewAndExecution/UC08", "admitted_scenario_test.go", "TestAdmittedScenarioOwner/completed_repeated_observations", []string{scope + "readModel", scope + "resolveSelection", scope + "checkInputs", scope + "checkStartBehaviour", scope + "runScenario"}}

func (w witness) check(rows []Binding) error {
	counts := map[string]int{}
	for _, r := range rows {
		kind, ok := r["kind"].(string)
		if !ok {
			return errors.New("missing binding kind")
		}
		if kind == "provider-dispatch" {
			site, _ := r["site"].(map[string]any)
			scope, ok := site["scope"].(string)
			if !ok {
				return errors.New("missing dispatch scope")
			}
			counts[scope]++
		}
	}
	for _, site := range w.sites {
		if counts[site] != 1 {
			if w.test == save.test {
				return errors.New("The UC02 owner requires one checked saveCandidate dispatch")
			}
			return errors.New("UC08 owner witness does not match one checked dispatch binding per site")
		}
	}
	return nil
}

func (w witness) events(text string) (int, []string, error) {
	var outputs []string
	passes := 0
	for line := range strings.Lines(text) {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return 0, nil, err
		}
		if event == nil {
			return 0, nil, errors.New("Go owner witness emitted a non-object event")
		}
		if event["Package"] != module+w.pkg || event["Test"] != w.test {
			continue
		}
		switch event["Action"] {
		case "pass":
			passes++
		case "output":
			if w.test == scenario.test {
				raw, present := event["Output"]
				value, ok := raw.(string)
				if !ok && present {
					return 0, nil, errors.New("invalid owner witness output")
				}
				outputs = append(outputs, value)
			}
		}
	}
	return passes, outputs, nil
}

func scenarioObservation(text string) error {
	passes, outputs, err := scenario.events(text)
	if err != nil {
		return err
	}
	var observations [][]string
	for _, output := range outputs {
		if _, body, found := strings.Cut(output, marker); found {
			var sites []string
			if err := json.Unmarshal([]byte(body), &sites); err != nil {
				return err
			}
			observations = append(observations, sites)
		}
	}
	if passes != 1 || len(observations) != 1 || !slices.Equal(observations[0], scenario.sites) {
		return errors.New("UC08 owner callback evidence is missing, duplicated or out of order")
	}
	return nil
}

func position(src string) ([]int, error) {
	lines := strings.Split(src, "\n")
	var matches []int
	for i, line := range lines {
		if strings.TrimSpace(line) == binder {
			matches = append(matches, i)
		}
	}
	if len(matches) != 1 {
		return nil, errors.New("Could not identify the concrete UC02 save callback")
	}
	i := matches[0] + 2
	if i >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i-1]), "func(") || strings.TrimSpace(lines[i]) != "providerCalls++" {
		return nil, errors.New("The checked UC02 save callback shape changed")
	}
	return []int{i + 1, strings.Index(lines[i], "providerCalls++") + 1}, nil
}

func saveObservation(text, profile, source string) error {
	passes, _, err := save.events(text)
	if err != nil {
		return err
	}
	if passes != 1 {
		return errors.New("The retained UC02 SQLite acceptance test did not pass exactly once")
	}
	lines := strings.Split(strings.TrimSuffix(profile, "\n"), "\n")
	if lines[0] != "mode: count" {
		return errors.New("The UC02 witness requires a count coverage profile")
	}
	pos, err := position(source)
	if err != nil {
		return err
	}
	var hits []int
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) != 3 || !strings.Contains(fields[0], ":") {
			return fmt.Errorf("invalid coverage record %q", line)
		}
		bounds, ok := strings.CutPrefix(fields[0], module+save.owner+":")
		if !ok {
			continue
		}
		var a, b, c, d int
		if _, err := fmt.Sscanf(bounds, "%d.%d,%d.%d", &a, &b, &c, &d); err != nil || bounds != fmt.Sprintf("%d.%d,%d.%d", a, b, c, d) {
			return fmt.Errorf("invalid bounds %s", bounds)
		}
		if slices.Compare([]int{a, b}, pos) <= 0 && slices.Compare(pos, []int{c, d}) < 0 {
			n, err := strconv.Atoi(fields[2])
			if err != nil {
				return err
			}
			hits = append(hits, n)
		}
	}
	if !slices.Equal(hits, []int{1}) {
		return errors.New("The UC02 owner callback did not execute exactly once")
	}
	return nil
}

func (w witness) fingerprint(root string) ([3][32]byte, error) {
	var hashes [3][32]byte
	for i, name := range []string{w.owner, w.pkg + "/" + w.file, ".opensysml-go.json"} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return hashes, err
		}
		hashes[i] = sha256.Sum256(data)
	}
	return hashes, nil
}

func (w witness) run(ctx context.Context, root, goTool string) error {
	before, err := w.fingerprint(root)
	if err != nil {
		return err
	}
	args := []string{"test", "-json", "-count=1", "-run", "^" + strings.ReplaceAll(w.test, "/", "$/^") + "$"}
	var profile string
	label := "UC08"
	if w.test == save.test {
		label = "UC02"
		dir, err := os.MkdirTemp("", "syseng-uc02-save-witness-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		profile = filepath.Join(dir, "callback.cover")
		args = append(args, "-mod=readonly", "-covermode=count", "-coverpkg=./src/Syseng/broker/planning", "-coverprofile="+profile)
	}
	ctx, cancel := context.WithTimeout(ctx, 180*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, goTool, append(args, "./"+w.pkg)...)
	cmd.Dir = root
	out, execErr := cmd.Output()
	after, err := w.fingerprint(root)
	if err != nil {
		return err
	}
	if execErr != nil || before != after {
		return fmt.Errorf("%s production owner witness failed or its checked inputs changed", label)
	}
	if profile == "" {
		return scenarioObservation(string(out))
	}
	coverage, err := os.ReadFile(profile)
	if err != nil {
		return err
	}
	source, err := os.ReadFile(filepath.Join(root, w.owner))
	if err != nil {
		return err
	}
	if sha256.Sum256(source) != before[0] {
		return errors.New("UC02 owner changed after coverage collection")
	}
	return saveObservation(string(out), string(coverage), string(source))
}

// Verify checks one eligible owner. A missing owner receives no credit.
func Verify(ctx context.Context, root, goTool, owner string, rows []Binding) ([]string, error) {
	w := save
	switch owner {
	case "UC02":
	case "UC08":
		w = scenario
	default:
		return nil, fmt.Errorf("unknown callback owner %q", owner)
	}
	info, err := os.Stat(filepath.Join(root, w.owner))
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid owner %s", w.owner)
	}
	if err := w.check(rows); err != nil {
		return nil, err
	}
	if err := w.run(ctx, root, goTool); err != nil {
		return nil, err
	}
	return slices.Clone(w.sites), nil
}
