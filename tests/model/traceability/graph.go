package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

type node = map[string]any
type set map[string]bool

func field(n node, k string) string { s, _ := n[k].(string); return s }
func child(n node, k string) node   { v, _ := n[k].(node); return v }
func ref(n node, k string) string   { return field(child(n, k), "@id") }
func refs(n node, k string) []string {
	raw, _ := n[k].([]any)
	var ids []string
	for _, v := range raw {
		r, _ := v.(node)
		ids = append(ids, field(r, "@id"))
	}
	return ids
}
func name(n node) string {
	for _, key := range []string{"qualifiedName", "declaredName", "@id"} {
		if v := field(n, key); v != "" {
			return v
		}
	}
	return ""
}
func label(n node) string {
	if s := field(n, "declaredShortName"); s != "" {
		return s + " " + name(n)
	}
	return name(n)
}

func verificationPackages(root string, paths []string, sourceRoot string) (set, error) {
	re := regexp.MustCompile(`(?m)^\s*package\s+([A-Za-z_]\w*)\s*\{`)
	only := set{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(data) {
			return nil, fmt.Errorf("invalid UTF-8 in %s", path)
		}
		rel, err := filepath.Rel(filepath.Join(root, sourceRoot), path)
		if err != nil {
			return nil, err
		}
		for _, match := range re.FindAllSubmatch(data, -1) {
			key := string(match[1])
			old, seen := only[key]
			only[key] = (!seen || old) && filepath.IsLocal(rel)
		}
	}
	return only, nil
}

type audit struct {
	Output      io.Writer
	Graph       []node
	ModelRoot   string
	Files       []string
	SourceCount int
	Rows        []node
	Meta        *disposition
	Revision    string
	Concrete    []string
	Owners      map[string]string
}
type inventory struct {
	byID                                      map[string]node
	needs, uses, requirements, cases, actions set
}

func index(graph []node) (inventory, error) {
	g := inventory{map[string]node{}, set{}, set{}, set{}, set{}, set{}}
	for _, e := range graph {
		id := field(e, "@id")
		if id == "" || field(e, "@type") == "" {
			return g, errors.New("invalid model element")
		}
		if _, dup := g.byID[id]; dup {
			return g, fmt.Errorf("duplicate graph ID %s", id)
		}
		if err := relationships(e); err != nil {
			return g, err
		}
		g.byID[id] = e
	}
	for id, e := range g.byID {
		if e["sysx:sourceLine"] == nil {
			continue
		}
		switch e["@type"] {
		case "ConcernDefinition", "ConcernUsage":
			g.needs[id] = true
		case "UseCaseDefinition", "UseCaseUsage":
			g.uses[id] = true
		case "VerificationCaseDefinition", "VerificationCaseUsage":
			g.cases[id] = true
		case "RequirementUsage", "RequirementDefinition":
			kind := g.byID[ref(e, "owningMembership")]["@type"]
			if kind != "ObjectiveMembership" && kind != "RequirementVerificationMembership" {
				g.requirements[id] = true
			}
		case "ActionDefinition", "ActionUsage":
			if field(e, "declaredName") != "" || field(e, "declaredShortName") != "" {
				g.actions[id] = true
			}
		}
	}
	return g, nil
}
func (g inventory) targets(n node) []string {
	if id := ref(g.byID[ref(n, "ownedReferenceSubsetting")], "referencedFeature"); id != "" {
		return []string{id}
	}
	return refs(n, "type")
}
func (g inventory) upstream(id string) bool { return g.needs[id] || g.uses[id] || g.requirements[id] }
func (g inventory) subject(n node) (string, error) {
	if id := ref(n, "subject"); id != "" {
		return id, nil
	}
	for _, id := range refs(n, "ownedMembership") {
		e, ok := g.byID[id]
		if !ok {
			return "", fmt.Errorf("unknown membership %s", id)
		}
		if e["@type"] == "SubjectMembership" {
			return "", nil
		}
	}
	owner := ref(n, "owner")
	kind := field(g.byID[owner], "@type")
	if strings.HasSuffix(kind, "Definition") || strings.HasSuffix(kind, "Usage") {
		return owner, nil
	}
	return "", nil
}

type links struct {
	dependencies                map[string][]string
	satisfied, verified, linked set
}

func (g inventory) links() (links, error) {
	l := links{map[string][]string{}, set{}, set{}, set{}}
	for _, n := range g.byID {
		switch n["@type"] {
		case "Dependency":
			for _, client := range refs(n, "client") {
				if !g.upstream(client) {
					continue
				}
				for _, supplier := range refs(n, "supplier") {
					if g.upstream(supplier) {
						l.dependencies[client] = append(l.dependencies[client], supplier)
					}
				}
			}
		case "SatisfyRequirementUsage":
			if n["isNegated"] != false {
				continue
			}
			id, err := g.subject(n)
			if err != nil {
				return l, err
			}
			if g.byID[id] != nil {
				for _, target := range g.targets(n) {
					if g.requirements[target] {
						l.satisfied[target] = true
					}
				}
			}
		case "RequirementVerificationMembership":
			member, ok := g.byID[ref(n, "memberElement")]
			if !ok {
				return l, errors.New("unknown verification member")
			}
			owner := ref(n, "owner")
			for depth := 0; g.byID[owner] != nil && !g.cases[owner]; depth++ {
				if depth >= len(g.byID) {
					return l, errors.New("cyclic verification ownership")
				}
				owner = ref(g.byID[owner], "owner")
			}
			if g.cases[owner] {
				for _, target := range g.targets(member) {
					if g.requirements[target] {
						l.verified[target] = true
						l.linked[owner] = true
					}
				}
			}
		}
	}
	return l, nil
}
func (l links) reach(id string) set {
	result := set{}
	stack := append([]string(nil), l.dependencies[id]...)
	for len(stack) > 0 {
		i := len(stack) - 1
		key := stack[i]
		stack = stack[:i]
		if !result[key] {
			result[key] = true
			stack = append(stack, l.dependencies[key]...)
		}
	}
	return result
}
func (a audit) check() (int, error) {
	g, err := index(a.Graph)
	if err != nil {
		return 2, err
	}
	l, err := g.links()
	if err != nil {
		return 2, err
	}
	upstream, withNeed := set{}, set{}
	for _, group := range []set{g.requirements, g.uses} {
		for id := range group {
			for target := range l.reach(id) {
				if g.requirements[id] {
					upstream[target] = true
				}
				if g.needs[target] {
					withNeed[id] = true
				}
			}
		}
	}
	var gaps []string
	coverage := func(title string, group, covered set, missing string) {
		count := 0
		for _, n := range a.Graph {
			id := field(n, "@id")
			if !group[id] {
				continue
			}
			if covered[id] {
				count++
			} else {
				gaps = append(gaps, label(n)+" has no "+missing+".")
			}
		}
		fmt.Fprintf(a.Output, "%s: %d/%d\n", title, count, len(group))
	}
	coverage("Needs linked to requirements", g.needs, upstream, "requirement trace")
	coverage("Use cases linked to needs", g.uses, withNeed, "need trace")
	coverage("Use cases linked to requirements", g.uses, upstream, "requirement trace")
	coverage("Requirements linked to needs", g.requirements, withNeed, "need trace")
	coverage("Requirements linked to a design satisfier", g.requirements, l.satisfied, "positive satisfaction link")
	coverage("Requirements linked to verification", g.requirements, l.verified, "verification link")
	coverage("Verification cases linked to requirements", g.cases, l.linked, "verified requirement")
	fmt.Fprintf(a.Output, "Implementation inventory: %d named model actions, %d files under src/.\n", len(g.actions), a.SourceCount)
	if a.Rows == nil {
		gaps = append(gaps, "Go action binding evidence was not supplied.")
	} else {
		src := "model/verification"
		if a.Meta != nil {
			src = a.Meta.VerificationOnlyDisposition.SourceRoot
		}
		packages, err := verificationPackages(a.ModelRoot, a.Files, src)
		if err != nil {
			return 2, err
		}
		gaps = append(gaps, a.findings(g, packages)...)
	}
	if len(gaps) > 0 {
		fmt.Fprintf(a.Output, "\nOpen traceability findings: %d\n", len(gaps))
		for _, gap := range gaps {
			fmt.Fprintln(a.Output, "- "+gap)
		}
		return 1, nil
	}
	if a.Meta != nil {
		fmt.Fprintln(a.Output, "PR #1 BIND-2 scoped disposition: PASS. The default full product gate remains open.")
	}
	return 0, nil
}

// Missing subjects permit implicit satisfaction by the owning feature. An
// invalid explicit subject must never fall through to that implicit rule.
func relationships(e node) error {
	invalid := func(key string) error { return fmt.Errorf("invalid %s reference on %s", key, field(e, "@id")) }
	for _, key := range []string{"owner", "owningMembership", "ownedReferenceSubsetting", "referencedFeature", "memberElement", "subject"} {
		if e[key] != nil && ref(e, key) == "" {
			return invalid(key)
		}
	}
	var fields []string
	switch e["@type"] {
	case "Dependency":
		fields = []string{"client", "supplier"}
	case "SatisfyRequirementUsage":
		fields = []string{"ownedMembership", "type"}
	case "RequirementDefinition", "RequirementUsage":
		fields = []string{"type"}
	}
	for _, key := range fields {
		if _, present := e[key]; !present {
			continue
		}
		refs, ok := e[key].([]any)
		if !ok {
			return invalid(key)
		}
		for _, item := range refs {
			obj, _ := item.(node)
			if field(obj, "@id") == "" {
				return invalid(key)
			}
		}
	}
	return nil
}
