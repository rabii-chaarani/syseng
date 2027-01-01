package owner

import (
	"context"
	"encoding/json"
	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T) (string, catalog) {
	t.Helper()
	root, err := filepath.Abs("../../../..")
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	c, err := load()
	if err != nil {
		t.Fatal(err)
	}
	return root, c
}
func TestReviewedOwnerInputs(t *testing.T) {
	root, c := fixture(t)
	if actual, err := c.inputs(root); err != nil || actual != OwnerInputs {
		t.Fatal(actual, err)
	}
	c.Cases = []testCase{{"tests/owner", "TestOwner", []site{{"Action", "owner.go", "observe()"}}}}
	root = testRoot(t)
	names := append(slices.Clone(c.Extra), broker+"/owner.go")
	if len(names) != 18 {
		t.Fatal(names)
	}
	for _, name := range names {
		put(t, root, name, "original")
	}
	baseline, err := c.inputs(root)
	if err != nil {
		t.Fatal(err)
	}
	r := Runner{Root: root, Go: "go", SysML: "unused", start: func(context.Context, []string, []string) (string, error) {
		t.Fatal("ran with unreviewed inputs")
		return "", nil
	}}
	for _, name := range names {
		put(t, root, name, "different")
		if _, err := c.assess(t.Context(), r, map[string]string{"id": "Action"}, []string{"Action"}, baseline); err == nil || !strings.Contains(err.Error(), "Unreviewed owner") {
			t.Fatal(name, err)
		}
		put(t, root, name, "original")
	}
}
func TestCallbackFamilies(t *testing.T) {
	root, c := fixture(t)
	b, err := os.ReadFile(filepath.Join(root, ".opensysml-go.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ ActionBindings []provider.Binding }
	if err = json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	var draft []string
	for _, r := range m.ActionBindings {
		if r["kind"] != "provider-dispatch" {
			continue
		}
		name := r["site"].(map[string]any)["scope"].(string)
		counts[name]++
		if strings.HasPrefix(name, "SysengUC01Governed") {
			draft = append(draft, name)
		}
	}
	if len(draft) != 11 {
		t.Fatal(draft)
	}
	for group, size := range map[string]int{"EARLY": 5, "FIRST": 4, "DRAFT": 11} {
		sites := c.Families[group]
		if len(sites) != size {
			t.Fatal(group, sites)
		}
		seen := map[string]bool{}
		for _, s := range sites {
			if counts[s.Scope] != 1 || seen[s.Scope] {
				t.Fatal(s.Scope)
			}
			seen[s.Scope] = true
			if group == "DRAFT" && !slices.Contains(draft, s.Scope) {
				t.Fatal(s.Scope)
			}
			if group != "DRAFT" && (strings.Contains(s.Scope, "GovernedDraft") || strings.Contains(s.Scope, "GovernedValidation")) {
				t.Fatal(s.Scope)
			}
		}
		for _, bad := range [][]provider.Binding{nil, append(slices.Clone(m.ActionBindings), m.ActionBindings...)} {
			if _, err := c.callbackRun(t.Context(), Runner{Root: root, Go: "unused"}, group, bad); err == nil || !strings.Contains(err.Error(), "ambiguous") {
				t.Fatal(group, err)
			}
		}
	}
}
func TestReviewedOperations(t *testing.T) {
	_, c := fixture(t)
	const projection = "SysengUC01ScenarioAgreementRetirement::ProjectScenario"
	const owner = "SysengUC01ScenarioRetirementOwner::"
	const settle = "SysengUC01GovernedDraftReplyOrder::OrderGovernedDraftEditAndReply::settleReply"
	var want, got []string
	for cause, qualifier := range map[string]string{"Reopening": "Authorized", "Supersession": "Committed"} {
		a := projection + cause
		b := owner + "Apply" + qualifier + "Scenario" + cause
		want = append(want, a, a+"::observe"+cause, b, b+"::project", b+"::invalidate")
	}
	for name, step := range map[string]string{"DispatchWitnessedScenarioRetirement": "deliverNotice", "InvalidateWitnessedAuthority": "invalidateAuthority"} {
		want = append(want, owner+name, owner+name+"::"+step)
	}
	terminal := 0
	for _, k := range c.Cases {
		for _, s := range k.Sites {
			if strings.HasPrefix(s.Action, projection) || strings.HasPrefix(s.Action, owner) {
				got = append(got, s.Action)
			}
			if s.Action == settle {
				terminal++
				if k.Test != "TestNativeMissingInventoryPreservesHead" || s.File != "gateway/source_publication_write.go" {
					t.Fatal(k)
				}
			}
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if terminal != 1 || !slices.Equal(got, want) {
		t.Fatal(terminal, got)
	}
}
func TestUniqueActionIdentity(t *testing.T) {
	const name = "SysengUC01GovernedDraftEffectOrder::OrderGovernedDraftEdit"
	if id, err := identity(map[string]string{"id": name}, name); err != nil || id != "id" {
		t.Fatal(id, err)
	}
	for _, bad := range []map[string]string{{}, {"id": name + "::missing"}, {"first": name, "second": name}} {
		if _, err := identity(bad, name); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestReviewedSelection(t *testing.T) {
	root, c := fixture(t)
	if digest, err := reviewedBuild(root); err != nil || digest != examinationBuild {
		t.Fatal(digest, err)
	}
	result, err := c.qualified(map[string]Proof{"SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence": {Model: "only", Test: "TestMilestone5UC12OwnerStagesPartialWhenOnlyChangeEvidenceIsMissing"}})
	if err != nil || len(result) != 0 {
		t.Fatal(result, err)
	}
	c.Cases[0].Test = "TestOther"
	if _, err := c.qualified(nil); err == nil || !strings.Contains(err.Error(), "Unreviewed") {
		t.Fatal(err)
	}
	r := Runner{Root: root, start: func(context.Context, []string, []string) (string, error) {
		t.Fatal("executed unreviewed build")
		return "", nil
	}}
	for _, pair := range [][2]string{
		{revpin.WorkspaceOrder, viewerBuild}, {revpin.ModelViewer, enrolledViewerBuild}, {revpin.EnrolledViewer, viewerBuild},
		{revpin.EnrolledViewer, examinationBuild}, {revpin.ExaminationViewer, enrolledViewerBuild},
	} {
		model, source := pair[0], pair[1]
		r.Revision = model
		if _, _, err := c.execute(t.Context(), r, source); err == nil || !strings.Contains(err.Error(), "Unreviewed UC12") {
			t.Fatal("mismatched model and build accepted", model, source)
		}
	}
	if _, _, err := c.execute(t.Context(), r, "unreviewed"); err == nil || !strings.Contains(err.Error(), "Unreviewed UC12") {
		t.Fatal(err)
	}
}
func TestImpactSignature(t *testing.T) {
	rows := []Group{{"installed": {}, "current": {}}}
	for i, target := range []string{"perform", "invoke"} {
		table := map[string]any{}
		if i == 1 {
			table["symbol"] = "shared"
		}
		rows[0]["current"] = append(rows[0]["current"], map[string]any{"model": []string{"a", "b"}[i], "target": target, "occurrence": []string{"owner"}, "route": "enriched", "site": map[string]any{"scope": "trace", "graph": "wrapper", "location": []any{"nodes", 1}}, "kind": "interpreted", "table": table})
	}
	pin := signature(rows)
	if err := requireSites(rows, pin); err != nil {
		t.Fatal(err)
	}
	check := func(changed []Group) {
		if signature(changed) == pin {
			t.Fatal(changed)
		}
		if err := requireSites(changed, pin); err == nil || !strings.Contains(err.Error(), "UC12 occurrence") {
			t.Fatal(err)
		}
	}
	check([]Group{})
	check([]Group{rows[0], rows[0]})
	check([]Group{{"installed": {}, "current": rows[0]["current"][:1]}})
	first := rows[0]["current"][0]
	for k, old := range first {
		first[k] = "different"
		check(rows)
		first[k] = old
	}
}

func TestCallbackEligibility(t *testing.T) {
	sites := []callback{{Scope: "save"}}
	row := provider.Binding{"kind": "provider-dispatch", "site": map[string]any{"scope": "save"}}
	input := Input{MatchedRows: []provider.Binding{row}}
	if !eligible(input, sites) {
		t.Fatal("ignored matched dispatch")
	}
	for _, side := range []string{"current", "installed"} {
		input.UnmatchedSites = []Group{{side: {map[string]any(row)}}}
		if eligible(input, sites) {
			t.Fatal("credited ambiguous " + side)
		}
	}
	input = Input{MatchedRows: []provider.Binding{row, row}}
	if eligible(input, sites) || eligible(Input{}, sites) {
		t.Fatal("credited missing or duplicate match")
	}
}

func TestQualifiedOwnerCredit(t *testing.T) {
	_, c := fixture(t)
	const settle = "SysengUC01GovernedDraftReplyOrder::OrderGovernedDraftEditAndReply::settleReply"
	const impact = "SysengUC12ChangeEvidence::AssessChangeImpactWithEvidence"
	evidence := map[string]Proof{settle: {Model: "a"}, impact: {Model: "b"}}
	got, err := c.qualified(evidence)
	if err != nil || len(got) != 1 || got["a"] != settle {
		t.Fatal(got, err)
	}
	c.Cases = []testCase{{records, "TestOther", []site{{settle, "other.go", "return nil"}}}}
	if _, err := c.qualified(evidence); err == nil || !strings.Contains(err.Error(), "Unreviewed") {
		t.Fatal(err)
	}
}

func TestReviewerPinTracksModel(t *testing.T) {
	const legacy = "5e60d86dcbd2660129599812f3340d1b7d6487ece9dcc750f480b4ab15a010c2"
	const workspace = "478f6e43a64be1ebc1ac12fabacd0a35314df82c5084ed1f2e0b31a3c5e9baa5"
	for model, want := range map[string]string{revpin.SYS14: legacy, revpin.EnrolledViewer: legacy, revpin.ExaminationViewer: workspace} {
		if reviewerPin(model) != want {
			t.Fatalf("unexpected reviewer for %s", model)
		}
	}
	root, _ := fixture(t)
	const path = "src/Syseng/engineerCli/standalone_review_darwin_arm64.m"
	if _, err := pinned(root, path, reviewerPin(revpin.ExaminationViewer)); err != nil {
		t.Fatal(err)
	}
	if _, err := pinned(root, path, reviewerPin(revpin.EnrolledViewer)); err == nil {
		t.Fatal("accepted current reviewer with legacy model")
	}
}
