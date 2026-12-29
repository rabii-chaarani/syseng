package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/rabii-chaarani/syseng/tests/model/internal/owner"
	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
)

type settings struct {
	root, sysml, goTool string
	names, paths        []string
	scratch, revision   string
}
type report struct {
	assessment
	owner.Result
	Unresolved      []string          `json:"unresolvedActions"`
	WithoutEvidence []string          `json:"actionsWithoutOwnerEvidence"`
	CurrentCount    int               `json:"currentBindingCount"`
	MatchedCount    int               `json:"matchedActionCount"`
	Production      int               `json:"productionActions"`
	Graphs          int               `json:"lifecycleGraphs"`
	Limits          map[string]string `json:"branchLimits"`
	Build           node              `json:"goBuild"`
	Runtime         string            `json:"reviewedRuntime"`
	Scope           string            `json:"scope"`
	Revision        string            `json:"model"`
	Installed       string            `json:"installedModel"`
	InputHash       string            `json:"inputs"`
	Go              string            `json:"go"`
	SysML           string            `json:"openSysML"`
}

func resolved(name string) (string, error) {
	file, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	full, err := filepath.Abs(file)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(full)
}

func (s settings) verifyTools(ctx context.Context, p publication) error {
	version, err := exec.CommandContext(ctx, s.goTool, "version").Output()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(s.sysml)
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(version)) != p.Go || hash(data) != p.OpenSysML {
		return errors.New("Expected the pinned Darwin arm64 Go and OpenSysML tools")
	}
	return nil
}

type observations struct {
	Elements, Routes []node
	Rendered         map[string]string
	Graphs           int
	Kinds            []string
	Fingerprint      string
}

func (s settings) compile(ctx context.Context, p publication) (observations, error) {
	var obs observations
	var pin string
	if err := observe(ctx, s.root, node{"operation": "installed", "rows": p.ActionBindings, "sources": p.Sources}, &pin); err != nil {
		return obs, err
	}
	if err := runtimePair(s.revision, pin); err != nil {
		return obs, err
	}
	req := node{"operation": "compile", "go": s.goTool, "sysml": s.sysml, "snapshot": s.scratch, "files": s.paths, "revision": s.revision, "locations": p.Locations, "paths": []string{broker, public}}
	if err := observe(ctx, s.root, req, &obs); err != nil {
		return obs, err
	}
	if obs.Fingerprint != pin {
		return obs, errors.New("Unreviewed current model/runtime pair")
	}
	for _, kind := range obs.Kinds {
		if kind != "actionDef" {
			return obs, errors.New("Unassessed action alias in lifecycle export")
		}
	}
	return obs, nil
}

func (s settings) projection(ctx context.Context, p publication, obs observations) error {
	if !slices.ContainsFunc(obs.Elements, func(n node) bool {
		return name(n) == "SysengUC12Interface::ChangeImpactEvidenceDispatch::completedBaseScope"
	}) {
		return errors.New("Missing UC12 specialized dispatch base scope")
	}
	if _, err := checked(s.root, manifestFile, history); err != nil {
		return err
	}
	live := map[string]string{}
	for _, name := range []string{public, broker, "src/Syseng/broker/codeEvidence/contracts/types.gen.go", "src/Syseng/broker/designControl/contracts/types.gen.go"} {
		pin := p.Files[name]
		if pins[name] != "" {
			pin = pins[name]
		}
		b, err := checked(s.root, name, pin)
		if err != nil {
			return err
		}
		live[name] = string(b)
	}
	payload, err := json.Marshal(node{"Live": live, "Rendered": obs.Rendered, "Revision": s.revision, "Base": p.Model, "BrokerBase": p.Files[broker]})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 300*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.goTool, "run", "./tests/model/projection", "--current", filepath.Join(filepath.Dir(s.goTool), "gofmt"))
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = s.root
	cmd.Stdin = bytes.NewReader(payload)
	if b, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("contract projection: %w: %s", err, b)
	}
	return nil
}

func (s settings) production(obs observations) (map[string]string, error) {
	packages, err := verificationPackages(s.scratch, s.paths, "model/verification")
	if err != nil {
		return nil, err
	}
	actions := map[string]string{}
	for _, e := range obs.Elements {
		if e["@type"] != "ActionDefinition" && e["@type"] != "ActionUsage" || e["sysx:sourceLine"] == nil || field(e, "declaredName") == "" && field(e, "declaredShortName") == "" {
			continue
		}
		pkg, _, _ := strings.Cut(field(e, "qualifiedName"), "::")
		if !packages[pkg] {
			actions[field(e, "@id")] = name(e)
		}
	}
	if len(actions) == 0 || len(obs.Routes) == 0 {
		return nil, errors.New("No current production actions or lifecycle routes")
	}
	return actions, nil
}
func (s settings) witnesses(ctx context.Context) []witness {
	var result []witness
	for _, id := range []string{"UC02", "UC08"} {
		result = append(result, witness{provider.Sites(id), func(rows []node) ([]string, error) { return provider.Verify(ctx, s.root, s.goTool, id, rows) }})
	}
	return result
}

func (s settings) current(ctx context.Context) (report, error) {
	var result report
	for k, v := range map[string]string{"GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local"} {
		if err := os.Setenv(k, v); err != nil {
			return result, err
		}
	}
	before, err := inputDigest(s.root)
	if err != nil {
		return result, err
	}
	p, err := installed(s.root)
	if err != nil {
		return result, err
	}
	if err := s.verifyTools(ctx, p); err != nil {
		return result, err
	}
	if err := requireSnapshot(s.scratch, s.revision, s.names); err != nil {
		return result, err
	}
	live, err := modelFiles(s.root)
	if err != nil {
		return result, err
	}
	if err := requireSnapshot(s.root, s.revision, live); err != nil {
		return result, err
	}
	obs, err := s.compile(ctx, p)
	if err != nil {
		return result, err
	}
	if err := s.projection(ctx, p, obs); err != nil {
		return result, err
	}
	actions, err := s.production(obs)
	if err != nil {
		return result, err
	}
	result.assessment, err = assess(p.ActionBindings, obs.Routes, actions, s.witnesses(ctx))
	if err != nil {
		return result, err
	}
	r := owner.Runner{Root: s.root, Go: s.goTool, SysML: s.sysml}
	result.Result, err = r.Audit(ctx, owner.Input{Actions: actions, MatchedRows: result.MatchedRows, UnmatchedSites: result.UnmatchedSites, UnmatchedActions: result.UnmatchedActions})
	if err != nil {
		return result, err
	}
	for site := range result.Callbacks {
		result.WitnessedCallbacks = append(result.WitnessedCallbacks, site)
	}
	slices.Sort(result.WitnessedCallbacks)
	result.UnassessedCallbacks = slices.DeleteFunc(result.UnassessedCallbacks, func(site string) bool { _, ok := result.Callbacks[site]; return ok })
	result.Unresolved = []string{}
	result.WithoutEvidence = []string{}
	qualified := slices.Collect(maps.Values(result.Qualified))
	for _, action := range result.UnmatchedActions {
		if !slices.Contains(qualified, action) {
			result.Unresolved = append(result.Unresolved, action)
		}
		if _, ok := result.Operations[action]; !ok {
			result.WithoutEvidence = append(result.WithoutEvidence, action)
		}
	}
	ids := set{}
	for _, row := range result.MatchedRows {
		ids[field(row, "model")] = true
	}
	result.MatchedCount = len(ids)
	for id := range result.Qualified {
		ids[id] = true
	}
	result.CurrentCount = len(ids)
	result.Limits = map[string]string{"settleReply": "Authorized terminal no-write reply only."}
	out, err := exec.CommandContext(ctx, s.goTool, "env", "-json", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOWORK").Output()
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(out, &result.Build); err != nil {
		return result, err
	}
	if err := requireSnapshot(s.scratch, s.revision, s.names); err != nil {
		return result, err
	}
	after, err := inputDigest(s.root)
	if err != nil {
		return result, err
	}
	if err := observe(ctx, s.root, node{"operation": "runtime"}, &result.Runtime); err != nil {
		return result, err
	}
	if before != after || result.Runtime != reviewedRuntime {
		return result, errors.New("Inputs changed during the binding audit")
	}
	result.Scope = "Static table correspondence and scoped operation witnesses. No claim of deployed route or guard parity."
	result.Revision = s.revision
	result.Installed = p.Model
	result.InputHash = before
	result.Go = p.Go
	result.SysML = p.OpenSysML
	result.Production = len(actions)
	result.Graphs = obs.Graphs
	return result, nil
}

func runtimePair(revision, pin string) error {
	if pin != reviewedRuntime || revision != currentModel {
		return errors.New("Unreviewed current model/runtime pair")
	}
	return nil
}
