package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/rabii-chaarani/syseng/tests/model/internal/owner"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func rootPath(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}
func write(t *testing.T, root, path string, data []byte) {
	t.Helper()
	target := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, root, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExactSites(t *testing.T) {
	p, err := installed(rootPath(t))
	if err != nil {
		t.Fatal(err)
	}
	const save = "SysengUC02Save::SaveAndReturn::saveCandidate"
	var target node
	for _, r := range p.ActionBindings {
		if field(child(r, "site"), "scope") == save {
			target = child(r, "site")
			break
		}
	}
	var rows []node
	actions := map[string]string{}
	for _, r := range p.ActionBindings {
		if reflect.DeepEqual(r["site"], target) {
			rows = append(rows, r)
			actions[field(r, "model")] = field(r, "model")
		}
	}
	if len(rows) != 2 {
		t.Fatal(len(rows))
	}
	calls := 0
	check := func(current []node, observed ...string) assessment {
		calls = 0
		result, err := assess(rows, current, actions, []witness{{[]string{save}, func([]node) ([]string, error) { calls++; return observed, nil }}})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if r := check(rows); calls != 1 || !slices.Equal(r.UnassessedCallbacks, []string{save}) {
		t.Fatal(r)
	}
	if r := check(rows, save); !slices.Equal(r.WitnessedCallbacks, []string{save}) || len(r.UnmatchedActions) != 0 || len(r.MatchedRows) != 2 {
		t.Fatal(r)
	}
	clone := func() []node {
		var out []node
		b, _ := json.Marshal(rows)
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	for k, v := range map[string]any{"model": "Other__SavePlanningCandidate", "occurrence": []any{"different", "broker", "planning"}} {
		current := clone()
		for _, r := range current {
			if r["kind"] == "provider-dispatch" {
				r[k] = v
			}
		}
		if r := check(current); calls != 0 || len(r.MatchedRows) != 0 || len(r.UnmatchedActions) != 2 || len(r.UnmatchedSites) == 0 {
			t.Fatal(r)
		}
	}
	extra := clone()
	for _, r := range extra {
		r["route"] = "anotherRoute"
	}
	if r := check(append(rows, extra...)); calls != 0 || !slices.Equal(r.UnassessedCallbacks, []string{save}) {
		t.Fatal(r)
	}
}
func TestGeneratedPins(t *testing.T) {
	root := rootPath(t)
	if _, err := checked(root, manifestFile, strings.Repeat("0", 64)); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatal(err)
	}
	temp := t.TempDir()
	p, err := installed(root)
	if err != nil {
		t.Fatal(err)
	}
	write(t, temp, manifestFile, read(t, root, manifestFile))
	for name := range p.Files {
		write(t, temp, name, read(t, root, name))
	}
	if _, err := installed(temp); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{public, "\n"}, {"src/Syseng/internal/contractbase/types.gen.go", "\n"}, {public, " "}, {broker, " "}, {"src/Syseng/broker/designControl/workflow/provider_bindings.gen.go", ""}} {
		original := read(t, temp, c[0])
		changed := append(bytes.Clone(original), c[1]...)
		if c[1] == "" {
			changed = bytes.ReplaceAll(original, []byte("::admitExecution"), []byte("::launchScenario"))
		}
		write(t, temp, c[0], changed)
		if _, err := installed(temp); err == nil || !strings.Contains(err.Error(), "changed evidence: "+c[0]) {
			t.Fatal(c, err)
		}
		write(t, temp, c[0], original)
	}
}
func TestParserChangesInputDigest(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"go.mod", "go.sum", manifestFile} {
		write(t, root, name, nil)
	}
	const file = "planning/go_binding_parser.go.txt"
	write(t, root, file, []byte("original"))
	before, err := inputDigest(root)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, file, []byte("changed"))
	after, err := inputDigest(root)
	if err != nil || before == after {
		t.Fatal(err)
	}
}
func TestChangedGuard(t *testing.T) {
	root := t.TempDir()
	paths := []string{"model/order.sysml"}
	source := "action def Order { first start; then decide entry; if true then done; }"
	write(t, root, paths[0], []byte(source))
	revision, _, err := snapshot(root, "", paths)
	if err != nil {
		t.Fatal(err)
	}
	write(t, root, paths[0], []byte(strings.Replace(source, "true", "false", 1)))
	if err := requireSnapshot(root, revision, paths); err == nil || !strings.Contains(err.Error(), "snapshot") {
		t.Fatal(err)
	}
}
func TestNoFallback(t *testing.T) {
	for _, revision := range []string{revpin.SYS17, revpin.SharedUseCases, revpin.SharedRequirements, revpin.SharedCases, revpin.ReviewRouting, revpin.DecisionLifecycle, revpin.WorkspaceArchitecture, revpin.WorkspaceInterfaces, revpin.PortableWorkspace, revpin.WorkspaceOrder, revpin.MCPUseCases, revpin.WorkspaceCases, revpin.WorkspaceBehaviour, revpin.ModelViewer, revpin.EnrolledViewer, revpin.ExaminationViewer} {
		if !useCurrent(revision, false) || useCurrent(revision, true) {
			t.Fatal("wrong gate for", revision)
		}
	}
	if !useCurrent(revpin.SYS14, false) || useCurrent(revpin.SYS14, true) || !useCurrent(currentModel, false) || useCurrent(currentModel, true) || useCurrent(strings.Repeat("f", 64), false) || useCurrent("7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd", false) {
		t.Fatal("wrong gate")
	}
	calls := 0
	c := commands{docPin: dispositionHash, modelPin: pr1Model,
		export: func(context.Context, settings) ([]node, error) { return []node{{"@id": "entry"}}, nil },
		current: func(_ context.Context, s settings) (report, error) {
			calls++
			if s.sysml != "pinned-sysml" || s.goTool != "pinned-go" || s.revision != revpin.ExaminationViewer {
				t.Fatal(s)
			}
			return report{}, errors.New("bad current inputs")
		},
		legacy: func(context.Context, settings, bool) ([]node, error) { t.Fatal("retried legacy"); return nil, nil }}
	for _, pr1 := range []bool{false, true} {
		if status, err := c.run(t.Context(), settings{root: rootPath(t), sysml: "pinned-sysml", goTool: "pinned-go"}, pr1, false, io.Discard); status != 2 || err == nil {
			t.Fatal(status, err)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestOwnerCredit(t *testing.T) {
	const action = "SysengUC01GovernedDraftReplyOrder::OrderGovernedDraftEditAndReply::settleReply"
	const impact = "SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence"
	g := inventory{byID: map[string]node{"a": {"qualifiedName": action}, "b": {"qualifiedName": impact}, "c": {"qualifiedName": "Other::alreadyBound"}}, actions: set{"a": true, "b": true, "c": true}}
	a := audit{Rows: []node{{"kind": "interpreted", "model": "c"}}, Revision: currentModel, Owners: map[string]string{"a": action}, Output: io.Discard}
	if gaps := a.findings(g, nil); len(gaps) != 1 || !strings.Contains(gaps[0], "1 production action") || !strings.Contains(gaps[0], impact) || strings.Contains(gaps[0], "settleReply") {
		t.Fatal(gaps)
	}
	for _, test := range [][2]string{{currentModel, "b"}, {currentModel, "c"}, {currentModel, "stale"}, {"old", "a"}} {
		a.Revision = test[0]
		a.Owners = map[string]string{test[1]: action}
		if !strings.Contains(strings.ToLower(strings.Join(a.findings(g, nil), " ")), "invalid") {
			t.Fatal(test)
		}
	}
}
func TestReceiptClosure(t *testing.T) {
	var r report
	r.UnmatchedSites = []owner.Group{{"installed": {}, "current": {{"site": node{"scope": "missing"}}}}}
	check := func(n int) {
		t.Helper()
		if got := currentGaps(r, owner.SiteSignature); len(got) != n {
			t.Fatal(got)
		}
	}
	check(1)
	r.UnmatchedSites = nil
	r.UnassessedCallbacks = []string{"test::missing"}
	check(1)
	r.UnmatchedActions = []string{"old"}
	r.Unresolved = []string{}
	r.UnmatchedSites = []owner.Group{{"installed": {}, "current": {{}}}}
	check(2)
	r.Unresolved = []string{"still missing"}
	check(3)
	r.UnassessedCallbacks = nil
	r.UnmatchedSites = []owner.Group{{}}
	r.UnmatchedActions = []string{"SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence"}
	r.Unresolved = r.UnmatchedActions
	check(2)
	r.UnmatchedSites = []owner.Group{{"installed": {}, "current": {{"model": "a", "target": "perform"}, {"model": "b", "target": "invoke"}}}}
	r.Unresolved = []string{}
	r.UnmatchedActions = []string{"a"}
	signature := func(v any) string {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		return hash(b)
	}
	pin := signature(r.UnmatchedSites)
	r.Impact = owner.Receipt{SiteDigest: pin, Sites: []string{signature(r.UnmatchedSites[0])}}
	if gaps := currentGaps(r, pin); len(gaps) != 0 {
		t.Fatal(gaps)
	}
	r.UnmatchedSites[0]["current"] = r.UnmatchedSites[0]["current"][:1]
	if len(currentGaps(r, pin)) == 0 {
		t.Fatal("credited missing nested call")
	}
}

func TestMalformedRelationships(t *testing.T) {
	for _, n := range []node{
		{"@type": "SatisfyRequirementUsage", "subject": node{"@id": ""}, "owner": node{"@id": "fallback"}},
		{"@type": "SatisfyRequirementUsage", "subject": []any{node{"@id": "wrong"}}},
		{"@type": "Dependency", "client": nil},
		{"@type": "Dependency", "client": node{"@id": "wrong"}},
		{"@type": "Dependency", "supplier": []any{node{}}},
	} {
		n["@id"] = "relationship"
		if _, err := index([]node{n}); err == nil {
			t.Fatal(n)
		}
	}
}

func TestInstalledProviderInventory(t *testing.T) {
	root := rootPath(t)
	p, err := installed(root)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Families map[string][]struct{ Scope string }
	}
	if err := json.Unmarshal(read(t, root, "tests/model/internal/owner/cases.json"), &data); err != nil {
		t.Fatal(err)
	}
	scopes := set{}
	var governed []string
	for _, r := range p.ActionBindings {
		if r["kind"] != "provider-dispatch" {
			continue
		}
		s := field(child(r, "site"), "scope")
		scopes[s] = true
		if strings.HasPrefix(s, "SysengUC01Governed") {
			governed = append(governed, s)
		}
	}
	var draft []string
	for _, s := range data.Families["DRAFT"] {
		draft = append(draft, s.Scope)
	}
	slices.Sort(governed)
	slices.Sort(draft)
	if len(governed) != 11 || !slices.Equal(draft, governed) {
		t.Fatal(draft, governed)
	}
	for family, want := range map[string]int{"EARLY": 5, "FIRST": 4} {
		got := set{}
		for _, s := range data.Families[family] {
			if scopes[s.Scope] {
				got[s.Scope] = true
			}
		}
		if len(got) != want {
			t.Fatal(got)
		}
	}
}

func TestMalformedSites(t *testing.T) {
	for _, wrong := range []string{"occurrence", "location", "model", "scope", "route", "graph", "kind"} {
		site := node{"graph": "G", "scope": "S", "location": []any{"nodes", 1.0}}
		row := node{"site": site, "occurrence": []any{"part"}, "model": "id", "route": "R", "kind": "interpreted"}
		if _, ok := site[wrong]; ok {
			site[wrong] = true
		} else {
			row[wrong] = true
		}
		if _, _, err := group([]node{row}, map[siteKey]bool{}); err == nil {
			t.Fatal(wrong)
		}
	}
	repeated := node{"@id": "repeated", "@type": "ActionUsage"}
	if _, err := index([]node{repeated, repeated}); err == nil {
		t.Fatal("duplicate ID")
	}
}
