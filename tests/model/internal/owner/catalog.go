package owner

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
)

//go:embed cases.json
var rawCatalog []byte

const OwnerInputs = "676f2dfee8e8d75782930f588ebecb8e1eac723fb611a467030e9831bd92ee5e"

type site struct{ Action, File, Statement string }
type testCase struct {
	Package, Test string
	Sites         []site
}
type callback struct {
	Scope, File string
	Lines       [3]int
}
type catalog struct {
	Cases    []testCase
	Extra    []string
	Pins     map[string]string
	Families map[string][]callback
	Impact   []site
}

func load() (catalog, error) {
	var data catalog
	if hash(rawCatalog) != "1801d7aa51f7d1ac1eb5adacc369fd3f586b906ceb630fbbe9aa79b7eea59398" {
		return data, errors.New("Unreviewed owner case definitions")
	}
	err := json.Unmarshal(rawCatalog, &data)
	return data, err
}

func identity(actions map[string]string, name string) (string, error) {
	var matches []string
	for id, action := range actions {
		if name == action {
			matches = append(matches, id)
		}
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("Unknown or ambiguous owner action: %s", name)
	}
	return matches[0], nil
}
func inputHash(root string, names []string) (string, error) {
	h := sha256.New()
	for _, name := range names {
		b, err := checked(root, name)
		if err != nil {
			return "", err
		}
		digest := sha256.Sum256(b)
		h.Write([]byte(name + "\x00"))
		h.Write(digest[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
func (c catalog) inputs(root string) (string, error) {
	names := slices.Clone(c.Extra)
	for _, k := range c.Cases {
		for _, v := range k.Sites {
			names = append(names, broker+"/"+v.File)
		}
	}
	slices.Sort(names)
	return inputHash(root, slices.Compact(names))
}
func (c catalog) assess(ctx context.Context, r Runner, actions map[string]string, unmatched []string, pin string) (map[string]Proof, error) {
	actual, err := c.inputs(r.Root)
	if err != nil {
		return nil, err
	}
	if actual != pin {
		return nil, errors.New("Unreviewed owner or behavior test sources")
	}
	proofs := map[string]Proof{}
	for _, k := range c.Cases {
		var owners []string
		for _, s := range k.Sites {
			dir, _, _ := strings.Cut(s.File, "/")
			owners = append(owners, broker+"/"+dir)
		}
		slices.Sort(owners)
		profile, err := r.runCase(ctx, k.Package, k.Test, slices.Compact(owners), nil)
		if err != nil {
			return nil, err
		}
		digest := hash([]byte(profile))
		for _, s := range k.Sites {
			if _, dup := proofs[s.Action]; dup || !slices.Contains(unmatched, s.Action) {
				return nil, fmt.Errorf("Unexpected or duplicate handwritten site: %s", s.Action)
			}
			proof, err := operation(r.Root, profile, s.File, s.Statement)
			if err != nil {
				return nil, err
			}
			proof.Model, err = identity(actions, s.Action)
			if err != nil {
				return nil, err
			}
			proof.Test = k.Package + "/" + k.Test
			proof.Profile = digest
			proofs[s.Action] = proof
		}
	}
	return proofs, nil
}

type CallbackProof struct {
	Test    string      `json:"test"`
	File    string      `json:"file"`
	Source  string      `json:"source"`
	Blocks  map[int]int `json:"blocks"`
	Binder  string      `json:"binder"`
	Profile string      `json:"profile"`
}

func (c catalog) callbackRun(ctx context.Context, r Runner, family string, rows []provider.Binding) (map[string]CallbackProof, error) {
	var pkg, test string
	var replacements map[string]string
	switch family {
	case "EARLY":
		pkg, test = design, "TestAuthenticatedEarlySimulationUsesTypedPortAndRetainsStartOnTerminalLoss"
		if _, err := pinned(r.Root, design+"/early_providers_test.go", "9f9e383edc5c9542a274cf2467bccc3cab38418545adb4a98aa16c3e698233cb"); err != nil {
			return nil, err
		}
	case "FIRST":
		pkg, test = broker, "TestManagedFirstUse/commit_and_recheck"
		var err error
		replacements, err = overlay(r.Root)
		if err != nil {
			return nil, err
		}
	case "DRAFT":
		pkg, test = records, "TestDesignFlow/provider_ack_loss"
		for _, path := range []string{design + "/governed_invocation", design + "/registered_draft", records + "/governed_effect", records + "/draft_flow_test"} {
			if _, err := pinned(r.Root, path+".go", c.Pins[filepath.Base(path)]); err != nil {
				return nil, err
			}
		}
	default:
		return nil, errors.New("Unknown UC01 provider family")
	}
	counts := map[string]int{}
	for _, row := range rows {
		if row["kind"] == "provider-dispatch" {
			s, _ := row["site"].(map[string]any)
			name, _ := s["scope"].(string)
			counts[name]++
		}
	}
	for _, site := range c.Families[family] {
		if counts[site.Scope] != 1 {
			return nil, errors.New("Missing or ambiguous UC01 provider")
		}
	}
	profile, err := r.runCase(ctx, pkg, test, []string{design}, replacements)
	if err != nil {
		return nil, err
	}
	proofs := map[string]CallbackProof{}
	for _, s := range c.Families[family] {
		path := design + "/" + s.File + ".go"
		data, err := pinned(r.Root, path, c.Pins[s.File])
		if err != nil {
			return nil, err
		}
		lines := strings.Split(string(data), "\n")
		name := "Bind"
		for _, part := range strings.Split(s.Scope, "::") {
			name += strings.ToUpper(part[:1]) + part[1:]
		}
		name += "Provider"
		if !strings.HasSuffix(lines[s.Lines[0]-1], name+"(") {
			return nil, fmt.Errorf("Wrong provider registration for %s", s.Scope)
		}
		blocks := map[int]int{}
		for _, n := range s.Lines {
			blocks[n], err = hits(profile, module+path, n, column(lines[n-1]))
			if err != nil {
				return nil, err
			}
		}
		proofs[s.Scope] = CallbackProof{pkg + "/" + test, path, c.Pins[s.File], blocks, name, hash([]byte(profile))}
	}
	return proofs, nil
}
