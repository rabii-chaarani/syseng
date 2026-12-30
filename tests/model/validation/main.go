// Command validation runs whole-model or standalone complexity checks.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type node = map[string]any

func str(n node, k string) string { s, _ := n[k].(string); return s }
func ref(n node, k string) string { r, _ := n[k].(node); return str(r, "@id") }
func list(n node, k string) []any { a, _ := n[k].([]any); return a }

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
func invoke(deadline time.Duration, bin string, args ...string) ([]byte, string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), deadline)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.WaitDelay = time.Second
	var diag bytes.Buffer
	cmd.Stderr = &diag
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, "", -1, fmt.Errorf("%s exceeded %.0f seconds: %w", bin, deadline.Seconds(), ctx.Err())
	}
	var failure *exec.ExitError
	if errors.As(err, &failure) {
		return out, diag.String(), failure.ExitCode(), nil
	}
	return out, diag.String(), 0, err
}

type model struct {
	sysml, root string
	sources     []string
}

func (m model) export() ([]node, error) { return m.exportWith(invoke) }

func (m model) exportWith(run func(time.Duration, string, ...string) ([]byte, string, int, error)) ([]node, error) {
	path := filepath.Join(m.root, "resolved.json")
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	args := []string{"-no-record-cache", "-convert", "api-json", "-o", path}
	out, diag, status, err := run(300*time.Second, m.sysml, append(args, m.sources...)...)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("OpenSysML export exceeded 300 seconds.")
		}
		return nil, fmt.Errorf("OpenSysML export: %w", err)
	}
	info, err := os.Stat(path)
	if status != 0 || err != nil || !info.Mode().IsRegular() {
		if diag == "" {
			diag = string(out)
		}
		return nil, fmt.Errorf("Could not export the resolved model.\n%s", strings.ReplaceAll(strings.TrimSpace(diag), m.root+"/", ""))
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var graph []node
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if !utf8.Valid(b) || !json.Valid(b) || dec.Decode(&graph) != nil || len(graph) == 0 {
		return nil, errors.New("OpenSysML did not export a model element array.")
	}
	for _, n := range graph {
		if str(n, "@id") == "" || str(n, "@type") == "" {
			return nil, errors.New("invalid graph element")
		}
	}
	return graph, nil
}

const checks = "tests/model/UC01_checks.sysml.txt"

func (m model) validate() (string, []string, error) {
	args := []string{"-no-record-cache", "-validate", "-warnings-as-errors", "-format", "json", "-self-check-package", "SysengRules", filepath.Join(m.root, checks)}
	out, diag, status, err := invoke(30*time.Second, m.sysml, append(args, m.sources...)...)
	if err != nil {
		return "", nil, err
	}
	return m.validationReport(out, diag, status)
}

func (m model) validationReport(out []byte, diag string, status int) (string, []string, error) {
	if !utf8.Valid(out) {
		return "", nil, errors.New("invalid UTF-8 in validation report")
	}
	var data node
	if err := json.Unmarshal(out, &data); err != nil {
		if diag == "" {
			diag = string(out)
		}
		return "", nil, fmt.Errorf("OpenSysML did not return a validation report.\n%s", diag)
	}
	if data == nil {
		return "", nil, errors.New("OpenSysML returned an invalid validation report.")
	}
	var problems []string
	var summary string
	for _, key := range []string{"diagnostics", "checks", "errors"} {
		if _, ok := data[key].([]any); data[key] != nil && !ok {
			return "", nil, fmt.Errorf("invalid validation report %s", key)
		}
	}
	for _, v := range list(data, "diagnostics") {
		d, _ := v.(node)
		severity := str(d, "severity")
		if severity == "" {
			return "", nil, errors.New("missing diagnostic severity")
		}
		if severity != "error" && severity != "warning" {
			continue
		}
		if str(d, "message") == "" || str(d, "code") == "" {
			return "", nil, errors.New("incomplete validation diagnostic")
		}
		var loc []string
		if path := str(d, "file"); path != "" {
			loc = append(loc, strings.TrimPrefix(path, m.root+"/"))
		}
		for _, key := range []string{"line", "column"} {
			if d[key] != nil && d[key] != float64(0) {
				loc = append(loc, fmt.Sprint(d[key]))
			}
		}
		prefix := ""
		if len(loc) > 0 {
			prefix = strings.Join(loc, ":") + ": "
		}
		problems = append(problems, fmt.Sprintf("%serror[%s]: %s", prefix, d["code"], d["message"]))
	}
	for _, v := range list(data, "checks") {
		c, _ := v.(node)
		if str(c, "subject") == "" || str(c, "status") == "" {
			return "", nil, errors.New("incomplete validation check")
		}
		if _, ok := c["lines"].([]any); !ok && c["subject"] == "Self-model check" {
			return "", nil, errors.New("missing self-model check lines")
		}
		for _, raw := range list(c, "lines") {
			line, ok := raw.(string)
			if !ok {
				return "", nil, errors.New("invalid check text")
			}
			if c["status"] != "holds" {
				problems = append(problems, strings.ReplaceAll(line, m.root+"/", ""))
			}
			if c["subject"] == "Self-model check" && summary == "" && strings.HasPrefix(line, "Self-model check:") {
				summary = line
			}
		}
		if c["status"] != "holds" && len(list(c, "lines")) == 0 {
			return "", nil, errors.New("failed validation check without diagnostics")
		}
	}
	if len(problems) > 0 {
		return summary, problems, nil
	}
	if status != 0 || data["exit"] != float64(0) || data["status"] != "holds" || len(list(data, "errors")) > 0 {
		if messages := list(data, "errors"); len(messages) > 0 {
			lines := []string{}
			for _, msg := range messages {
				lines = append(lines, fmt.Sprint(msg))
			}
			diag = strings.Join(lines, "\n")
		}
		if diag == "" {
			diag = string(out)
		}
		return "", nil, fmt.Errorf("OpenSysML validation failed.\n%s", diag)
	}
	if !strings.HasSuffix(summary, ", 0 violations, 0 unevaluated") {
		if summary == "" {
			summary = "The self-model check returned no summary."
		}
		problems = append(problems, "error[self-check]: "+summary)
	}
	return summary, problems, nil
}

func metric(data []byte) (node, int, error) {
	var report node
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if !utf8.Valid(data) || !json.Valid(data) || dec.Decode(&report) != nil {
		return nil, 0, errors.New("invalid MCI report")
	}
	score, ok := report["complexityIndex"].(json.Number)
	n, err := score.Int64()
	if !ok || err != nil || n < 0 || n > 100 {
		return nil, 0, fmt.Errorf("invalid MCI score %v", report["complexityIndex"])
	}
	for _, key := range []string{"rating", "extensionVersion", "serverVersion"} {
		if str(report, key) == "" {
			return nil, 0, fmt.Errorf("missing MCI %s", key)
		}
	}
	return report, int(n), nil
}

func (m model) mci() (int, error) {
	failures := 0
	for _, source := range m.sources {
		path, err := filepath.Rel(m.root, source)
		if err != nil {
			return 0, err
		}
		out, diag, status, err := invoke(35*time.Second, "node", "tests/model/report_sysml_mci.cjs", source)
		var report node
		if err == nil && status != 0 {
			if diag == "" {
				diag = fmt.Sprintf("report exited %d", status)
			}
			err = errors.New(strings.TrimSpace(diag))
		}
		var score int
		if err == nil {
			report, score, err = metric(out)
		}
		if err != nil {
			return 0, fmt.Errorf("Model Complexity Index unavailable for %s: %w", path, err)
		}
		fmt.Printf("Model Complexity Index for %s: %d/100 (%s, extension %s, language server %s).\n", path, score, report["rating"], report["extensionVersion"], report["serverVersion"])
		if score >= 50 {
			fmt.Fprintf(os.Stderr, "%s: error[model-complexity-index]: MCI %d must be below 50.\n", path, score)
			failures++
		}
	}
	return failures, nil
}

func run(sysml string, only, cyclomatic bool) (int, error) {
	root, err := os.MkdirTemp("", "syseng-model-validation-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(root)
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return 0, err
	}
	m := model{sysml: sysml, root: root}
	err = filepath.WalkDir("model", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".sysml") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dest := filepath.Join(root, path)
		m.sources = append(m.sources, dest)
		return writeFile(dest, b)
	})
	if err != nil {
		return 0, err
	}
	if len(m.sources) == 0 {
		return 0, errors.New("No SysML model files found.")
	}
	slices.Sort(m.sources)
	if only && !cyclomatic {
		return m.mci()
	}
	if !only {
		b, err := os.ReadFile(checks)
		if err != nil {
			return 0, err
		}
		if err := writeFile(filepath.Join(root, checks), b); err != nil {
			return 0, err
		}
		summary, problems, err := m.validate()
		if err != nil {
			return 0, err
		}
		if len(problems) > 0 {
			fmt.Fprintln(os.Stderr, strings.Join(problems, "\n"))
			return 1, nil
		}
		fmt.Println(summary)
	}
	graph, err := m.export()
	if err != nil {
		return 0, err
	}
	failures := 0
	if !cyclomatic {
		failures, err = m.mci()
		if err != nil {
			return 0, err
		}
	}
	if !only {
		n, err := m.imports(graph)
		if err != nil {
			return 0, err
		}
		failures += n
	}
	if cyclomatic {
		n, err := complexity(graph)
		return failures + n, err
	}
	return failures, nil
}
func main() {
	sysml := flag.String("sysml", "sysml", "OpenSysML executable")
	only := flag.Bool("complexity-only", false, "run only the standalone complexity check")
	cyclomatic := flag.Bool("cyclomatic", false, "score action routing instead of MCI")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	failures, err := run(*sysml, *only, *cyclomatic)
	if err != nil {
		kind := "model-validation"
		if *only {
			kind = "workflow-complexity"
		}
		fmt.Fprintf(os.Stderr, "error[%s]: %v\n", kind, err)
		os.Exit(2)
	}
	if failures > 0 {
		os.Exit(1)
	}
	os.Exit(0)
}
