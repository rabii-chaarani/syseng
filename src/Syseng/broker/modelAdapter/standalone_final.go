package modeladapter

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	"maps"
	"path/filepath"
	"strings"
)

// QualifyStandalone checks a deployment-pinned inventory against the actual
// approved bytes. The scenario driver is included in validation, but excluded
// from the design queries. Only an agreed run may launch its action.
func QualifyStandalone(ctx context.Context, sysml, scratch string, q st.Qualification, files []bc.SourceFile, run bool) ([]map[string]string, error) {
	if len(files) < 2 || len(files) != len(q.Files) || q.Rules == "" || len(q.Queries) == 0 || q.ExpectedTrace == "" || len(q.Scenarios) == 0 || scratch == "" {
		return nil, errors.New("incomplete qualification")
	}
	paths, problems := standaloneDesignSourcePaths(files)
	if len(problems) != 0 {
		return nil, errors.New(problems[0])
	}
	tool, err := (Adapter{SysML: sysml}).pinnedSysML()
	if err != nil {
		return nil, err
	}
	for i, f := range files {
		if f.Path != q.Files[i].Path || fmt.Sprintf("%x", sha256.Sum256([]byte(f.Contents))) != q.Files[i].SHA256 {
			return nil, errors.New("approved file differs from reviewed inventory")
		}
	}
	var outcomes []map[string]string
	_, err = withStandaloneWorkspace(scratch, files, paths, func(root string, sources []string) ([]string, error) {
		if findings, e := checkStandaloneSources(ctx, tool, root, sources, paths, true); e != nil || len(findings) > 0 {
			return findings, fmt.Errorf("assembly validation failed: %v %v", findings, e)
		}
		rules := filepath.Join(root, "qualification.sysml")
		if e := createStagedFile(rules, []byte(q.Rules), 0400); e != nil {
			return nil, e
		}
		invoke := func(args []string, paths []string) ([]byte, error) {
			args = append([]string{"-strict", "-no-record-cache", "-warnings-as-errors"}, args...)
			out, stderr, e := runWorker(ctx, root, "", tool, append(args, paths...)...)
			if e != nil {
				return nil, errors.New(commandFailure("standalone qualification", stderr, e))
			}
			return out, ctx.Err()
		}
		if _, e := invoke([]string{"-validate", "-self-check"}, sources); e != nil {
			return nil, e
		}
		design := append([]string{rules}, sources[:len(sources)-1]...)
		if _, e := invoke([]string{"-validate", "-self-check-package", "SysengRules"}, design); e != nil {
			return nil, e
		}
		var args []string
		for _, query := range q.Queries {
			args = append(args, "-run-query", query)
		}
		report, e := invoke(args, design)
		if e != nil {
			return nil, e
		}
		if string(report) != q.ExpectedTrace {
			return nil, fmt.Errorf("current traces differ from the reviewed design (%x)", sha256.Sum256(report))
		}
		if !run {
			return nil, nil
		}
		for _, scenario := range q.Scenarios {
			data, e := invoke([]string{"-schedule", scenario.Schedule, "-json", "-action", scenario.Name}, sources)
			if e != nil {
				return nil, e
			}
			values, e := scenarioValues(data, scenario)
			if e != nil {
				return nil, e
			}
			outcomes = append(outcomes, values)
		}
		return nil, nil
	})
	return outcomes, err
}

func scenarioValues(data []byte, scenario st.Scenario) (map[string]string, error) {
	var result struct {
		Status string
		Exit   int
		Checks []struct {
			Subject, Status string
			Values          []struct{ Name, Value string }
		}
	}
	if json.Unmarshal(data, &result) != nil || result.Exit != 0 || result.Status != "holds" || len(result.Checks) != 1 || result.Checks[0].Subject != scenario.Name || result.Checks[0].Status != "holds" {
		return nil, errors.New("invalid simulation observation")
	}
	values := map[string]string{}
	for _, v := range result.Checks[0].Values {
		if strings.Contains(v.Name, ".") {
			continue
		}
		if _, duplicate := values[v.Name]; duplicate || v.Name == "" {
			return nil, errors.New("ambiguous simulation observation")
		}
		values[v.Name] = v.Value
	}
	if len(values) == 0 || !maps.Equal(values, scenario.Expected) {
		return nil, errors.New("simulation differs from the independent expectation")
	}
	return values, nil
}
