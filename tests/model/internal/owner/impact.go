package owner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	examinationBuild    = "9b31f1de9c20f065683991e7046b9f44f1f5c82b160e277c224da02db25a0923"
	enrolledViewerBuild = "88998ef491ff0bcd289c755e26ad62f03daf28884e46a782a2510633df63e3a4"
	viewerBuild         = "02ad57ae871d2b608970bf51128c898931088b2a73edb9c5a71c6c9e881c1a39"
	sys14Build          = "61c3852909ddd0670a158a0724384a4b562291354c8a4f8c76b3865af166fbd9"
	SiteSignature       = "2dd7084d9099498ff5f46f03f8cd5ff97d21a6f1966e596fa74f29d06714eced"
	build               = "32179c8ab79bf94920d32bbc28e0da26c3e08118bff0e801c0355c7133f09089"
	trace               = "TestRunImpactEvidenceAssessmentPreservesWorkflowTraceScopes"
	impactPackage       = broker + "/codeEvidence"
)

type Group map[string][]map[string]any

func signature(value any) string {
	var data bytes.Buffer
	enc := json.NewEncoder(&data)
	enc.SetEscapeHTML(false)
	if enc.Encode(value) != nil {
		return ""
	}
	return hash(bytes.TrimSuffix(data.Bytes(), []byte("\n")))
}
func reviewedBuild(root string) (string, error) {
	names := []string{"go.mod", "go.sum"}
	for _, folder := range []string{"src/Syseng", native} {
		err := filepath.WalkDir(filepath.Join(root, folder), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, ".go") {
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				names = append(names, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	// WalkDir visits siblings in filename order, as sorted path components do.
	return inputHash(root, names)
}

type Receipt struct {
	Build        string            `json:"build"`
	Cases        map[string]string `json:"cases"`
	Trace        string            `json:"trace"`
	TraceProfile string            `json:"traceProfile"`
	SiteDigest   string            `json:"siteDigest"`
	Sites        []string          `json:"sites"`
}

func checkDispatch(root, profile, mode string) error {
	for _, s := range [][2]string{
		{"evidence_request.go", "owner = evidence.RunImpactEvidenceOwner"},
		{"codeEvidence/impact_evidence_owner.go", "reply := input.reply(request.Kind, dispatch.RepositoryEvidenceScope, assessment.terminal)"},
		{"evidence_dispatch.go", "return publish(fence, r)"},
	} {
		proof, err := operation(root, profile, s[0], s[1])
		if err != nil {
			return err
		}
		if proof.BlockHits != 1 {
			return fmt.Errorf("Unconfirmed UC12 dispatch or publication: %s", mode)
		}
	}
	return nil
}

func (c catalog) execute(ctx context.Context, r Runner, actual string) (map[string]Proof, Receipt, error) {
	receipt := Receipt{Build: actual, Cases: map[string]string{}, Trace: impactPackage + "/" + trace, SiteDigest: SiteSignature}
	expected := build
	if r.Revision == revpin.ExaminationViewer {
		expected = examinationBuild
	} else if r.Revision == revpin.EnrolledViewer {
		expected = enrolledViewerBuild
	} else if r.Revision == revpin.ModelViewer {
		expected = viewerBuild
	} else if revpin.UsesSYS14Runtime(r.Revision) {
		expected = sys14Build
	}
	if actual != expected {
		return nil, receipt, errors.New("Unreviewed UC12 build or verification source")
	}
	r.SysML = ""
	profile, err := r.runCase(ctx, impactPackage, trace, []string{impactPackage}, nil)
	if err != nil {
		return nil, receipt, err
	}
	receipt.TraceProfile = hash([]byte(profile))
	traversal := c.Impact[3]
	step, err := operation(r.Root, profile, traversal.File, traversal.Statement)
	if err != nil {
		return nil, receipt, err
	}
	if step.BlockHits != 3 {
		return nil, receipt, errors.New("Missing or repeated UC12 traversal")
	}
	evidence := map[string]Proof{}
	modes := []string{"proposed", "completed", "inner_partial", "evidence_partial", "changed", "denied", "cancelled", "retry", "other_head", "missing_base"}
	for i, mode := range modes {
		test := "TestUC12ProtectedImpact/" + mode
		profile, err := r.runCase(ctx, native, test, []string{broker, impactPackage}, nil)
		if err != nil {
			return nil, receipt, err
		}
		receipt.Cases[mode] = hash([]byte(profile))
		if i >= 4 {
			continue
		}
		if err := checkDispatch(r.Root, profile, mode); err != nil {
			return nil, receipt, err
		}
		exclude := "::reportPartial"
		if strings.HasSuffix(mode, "partial") {
			exclude = "::reportComplete"
		}
		for _, s := range c.Impact {
			if strings.HasSuffix(s.Action, exclude) {
				continue
			}
			p, err := operation(r.Root, profile, s.File, s.Statement)
			if err != nil {
				return nil, receipt, err
			}
			if p.BlockHits != 1 {
				return nil, receipt, fmt.Errorf("Repeated UC12 owner effect: %s", s.Action)
			}
			if _, ok := evidence[s.Action]; !ok {
				p.Test = native + "/" + test
				p.Profile = receipt.Cases[mode]
				evidence[s.Action] = p
			}
		}
	}
	return evidence, receipt, nil
}

func requireSites(groups []Group, pin string) error {
	if signature(groups) != pin {
		return errors.New("Unreviewed UC12 occurrence, route, model or nested table")
	}
	return nil
}

func (c catalog) verifyImpact(ctx context.Context, r Runner, input Input) (map[string]Proof, Receipt, error) {
	groups := input.UnmatchedSites
	if err := requireSites(groups, SiteSignature); err != nil {
		return nil, Receipt{}, err
	}
	live, expected := map[string]bool{}, map[string]bool{}
	for _, g := range groups {
		for _, row := range g["current"] {
			id, _ := row["model"].(string)
			live[id] = true
		}
	}
	for _, row := range input.MatchedRows {
		id, _ := row["model"].(string)
		delete(live, id)
	}
	ids := map[string]string{}
	for _, s := range c.Impact {
		id, err := identity(input.Actions, s.Action)
		if err != nil {
			return nil, Receipt{}, err
		}
		if !slices.Contains(input.UnmatchedActions, s.Action) {
			return nil, Receipt{}, errors.New("UC12 action identities do not match the enriched occurrence")
		}
		ids[s.Action] = id
		expected[id] = true
	}
	if !maps.Equal(live, expected) {
		return nil, Receipt{}, errors.New("UC12 action identities do not match the enriched occurrence")
	}
	actual, err := reviewedBuild(r.Root)
	if err != nil {
		return nil, Receipt{}, err
	}
	proofs, receipt, err := c.execute(ctx, r, actual)
	if err != nil {
		return nil, Receipt{}, err
	}
	if len(proofs) != len(ids) {
		return nil, Receipt{}, errors.New("Missing UC12 owner proof")
	}
	for name, id := range ids {
		p, ok := proofs[name]
		if !ok {
			return nil, Receipt{}, errors.New("Missing UC12 owner proof")
		}
		p.Model = id
		proofs[name] = p
	}
	for _, group := range groups {
		receipt.Sites = append(receipt.Sites, signature(group))
	}
	return proofs, receipt, nil
}

// Confirmed requires both the reviewed whole occurrence and each ordered group digest.
func Confirmed(groups []Group, receipt Receipt, pin string) bool {
	if signature(groups) != pin || receipt.SiteDigest != pin || len(receipt.Sites) != len(groups) {
		return false
	}
	for i, g := range groups {
		if receipt.Sites[i] != signature(g) {
			return false
		}
	}
	return true
}
