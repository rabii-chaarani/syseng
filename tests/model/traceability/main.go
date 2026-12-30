// Command traceability audits links and concrete execution evidence from the same snapshot.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/tests/model/internal/owner"
	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
)

type commands struct {
	export           func(context.Context, settings) ([]node, error)
	current          func(context.Context, settings) (report, error)
	legacy           func(context.Context, settings, bool) ([]node, error)
	check            func(audit) (int, error)
	modelPin, docPin string
}

func export(ctx context.Context, s settings) ([]node, error) {
	file := filepath.Join(filepath.Dir(s.scratch), "model.json")
	args := []string{"-no-record-cache", "-convert", "api-json", "-o", file}
	cmd := exec.CommandContext(ctx, s.sysml, append(args, s.paths...)...)
	cmd.Dir = s.root
	if b, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, b)
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	token, err := dec.Token()
	if err != nil || token != json.Delim('[') {
		return nil, errors.New("expected model array")
	}
	var elements []node
	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		if !utf8.Valid(raw) {
			return nil, errors.New("invalid UTF-8 in exported graph")
		}
		var n node
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, err
		}
		if field(n, "@id") == "" || field(n, "@type") == "" {
			return nil, errors.New("invalid graph element")
		}
		// The full API export includes source documents and library bodies.
		// Retain the fields used for linkage and action attribution only.
		selected := node{}
		for _, key := range []string{"@id", "@type", "owner", "sysx:sourceLine", "declaredName", "declaredShortName", "qualifiedName", "owningMembership", "ownedReferenceSubsetting", "referencedFeature", "memberElement", "subject", "client", "supplier", "isNegated", "ownedMembership", "type"} {
			if value, ok := n[key]; ok {
				selected[key] = value
			}
		}
		elements = append(elements, selected)
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after graph")
	}
	return elements, nil
}
func legacy(ctx context.Context, s settings, scoped bool) ([]node, error) {
	var rows []node
	err := observe(ctx, s.root, node{"operation": "legacy", "sysml": s.sysml, "go": s.goTool, "pr1": scoped, "revision": s.revision}, &rows)
	return rows, err
}
func currentGaps(r report, pin string) []string {
	var gaps []string
	if len(r.UnmatchedSites) > 0 && !owner.Confirmed(r.UnmatchedSites, r.Impact, pin) {
		gaps = append(gaps, fmt.Sprintf("%d lifecycle sites lack current execution evidence.", len(r.UnmatchedSites)))
	}
	if len(r.UnassessedCallbacks) > 0 {
		gaps = append(gaps, fmt.Sprintf("%d provider callbacks lack execution evidence.", len(r.UnassessedCallbacks)))
	}
	missing := r.Unresolved
	if missing == nil {
		missing = r.UnmatchedActions
	}
	if len(missing) > 0 {
		gaps = append(gaps, fmt.Sprintf("%d production actions lack current binding evidence.", len(missing)))
	}
	return gaps
}
func showCurrent(w io.Writer, r report) bool {
	fmt.Fprintf(w, "Current evidence for %s, runtime %s\n", r.Revision, r.Runtime)
	fmt.Fprintf(w, "Handwritten owner operations exercised: %d of %d outside the installed tables.\n", len(r.Operations), len(r.UnmatchedActions))
	fmt.Fprintf(w, "Installed inventory differences: %d lifecycle sites, %d absent actions.\n", len(r.UnmatchedSites), len(r.UnmatchedActions))
	fmt.Fprintf(w, "Enriched UC12 occurrence groups witnessed: %d.\n", len(r.Impact.Sites))
	for action, limit := range r.Limits {
		fmt.Fprintf(w, "  %s: %s\n", action, limit)
	}
	for _, name := range r.WithoutEvidence {
		fmt.Fprintf(w, "  No separate execution witness: %s\n", name)
	}
	gaps := currentGaps(r, owner.SiteSignature)
	for _, gap := range gaps {
		fmt.Fprintln(w, "- "+gap)
	}
	return len(gaps) > 0
}
func useCurrent(model string, pr1 bool) bool { return !pr1 && revpin.Projection(model) == currentModel }
func matches(model string, d *disposition, approved string) bool {
	return d != nil && model == approved && d.ApprovedModelSha256 == approved
}
func (c commands) run(ctx context.Context, s settings, pr1, diagnostic bool, out io.Writer) (int, error) {
	dir, err := os.MkdirTemp("", "syseng-traceability-")
	if err != nil {
		return 2, err
	}
	defer os.RemoveAll(dir)
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return 2, err
	}
	s.names, err = modelFiles(s.root)
	if err != nil {
		return 2, err
	}
	if len(s.names) == 0 {
		return 2, errors.New("No SysML model files found.")
	}
	s.scratch = filepath.Join(dir, "snapshot")
	s.revision, s.paths, err = snapshot(s.root, s.scratch, s.names)
	if err != nil {
		return 2, fmt.Errorf("Could not read the resolved model: %w", err)
	}
	if diagnostic {
		r, err := c.current(ctx, s)
		if err != nil {
			return 2, fmt.Errorf("Invalid binding evidence: %w", err)
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		if err := enc.Encode(r); err != nil {
			return 2, err
		}
		if len(currentGaps(r, owner.SiteSignature)) > 0 {
			return 1, nil
		}
		return 0, nil
	}
	graph, err := c.export(ctx, s)
	if err != nil {
		return 2, fmt.Errorf("Could not read the resolved model: %w", err)
	}
	if len(graph) == 0 {
		return 2, errors.New("OpenSysML exported an empty model.")
	}
	a := audit{Output: out, Graph: graph, ModelRoot: s.scratch, Files: s.paths, Revision: s.revision}
	if pr1 {
		a.Meta, err = loadDisposition(filepath.Join(s.root, "docs/pr1-action-binding-dispositions.json"), c.docPin)
		if err != nil {
			return 2, fmt.Errorf("Could not verify the PR #1 disposition: %w", err)
		}
		if !matches(s.revision, a.Meta, c.modelPin) {
			return 2, errors.New("The PR #1 disposition applies only to its exact approved model and disposition hashes.")
		}
	}
	var r report
	current := useCurrent(s.revision, pr1)
	if current {
		r, err = c.current(ctx, s)
		a.Rows = r.MatchedRows
		a.Concrete = r.WitnessedCallbacks
		a.Owners = r.Qualified
	} else {
		a.Rows, err = c.legacy(ctx, s, pr1)
		if err == nil && !pr1 {
			for _, id := range []string{"UC08", "UC02"} {
				var sites []string
				sites, err = provider.Verify(ctx, s.root, s.goTool, id, a.Rows)
				if err != nil {
					break
				}
				a.Concrete = append(a.Concrete, sites...)
			}
			if err == nil {
				paths, e := modelFiles(s.root)
				if e != nil {
					return 2, e
				}
				if requireSnapshot(s.root, s.revision, paths) != nil {
					err = errors.New("The model changed during traceability verification")
				}
			}
		}
	}
	if err != nil {
		return 2, fmt.Errorf("Could not verify Go action binding evidence: %w", err)
	}
	source, err := files(s.root, "src", func(n string) bool { return n != ".gitkeep" })
	if err != nil {
		return 2, err
	}
	a.SourceCount = len(source)
	fmt.Fprintf(out, "Whole-model traceability audit of %d SysML files\n", len(s.paths))
	status, err := c.check(a)
	if err != nil {
		return 2, err
	}
	if current && showCurrent(out, r) {
		status = 1
	}
	return status, nil
}
func main() {
	sysml := flag.String("sysml", "sysml", "OpenSysML executable")
	goName := flag.String("go", "go", "Pinned Go executable")
	pr1 := flag.Bool("pr1-baseline", false, "apply only the reviewed PR #1 disposition")
	diag := flag.Bool("current-bindings", false, "emit the current binding evidence as JSON")
	flag.Parse()
	if flag.NArg() != 0 || (*pr1 && *diag) {
		flag.Usage()
		os.Exit(2)
	}
	root, err := os.Getwd()
	if err == nil {
		root, err = filepath.EvalSymlinks(root)
	}
	var s settings
	s.root = root
	if err == nil {
		s.sysml, err = resolved(*sysml)
	}
	if err == nil {
		s.goTool, err = resolved(*goName)
	}
	status := 2
	if err == nil {
		commands := commands{export, func(ctx context.Context, s settings) (report, error) { return s.current(ctx) }, legacy, audit.check, pr1Model, dispositionHash}
		status, err = commands.run(context.Background(), s, *pr1, *diag, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(status)
}
