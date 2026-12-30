package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"maps"
	"os"
	"slices"
	"strings"
)

const (
	dispositionHash = "ea505cc09b982643684140ba6fdae13707e771aded2fa373eab4efcb2147e74f"
	currentModel    = revpin.Installed
	pr1Model        = "9af7d00cc3709ecc34f5fb422a950e9812d860e32a37cc1a3c5123767e7c944b"
)

type disposition struct {
	ApprovedModelSha256         string
	ExpectedEvidence            map[string]int
	VerificationOnlyDisposition struct {
		SourceRoot                string
		ExpectedMissingActions    int
		ProductionBindingsAllowed *bool
	}
	ApprovedMissingActions       []string
	ProviderDispatchDeferrals    []struct{ SiteScope, ModelElement string }
	ProviderDispatchTargetSymbol string
}

func loadDisposition(path, pin string) (*disposition, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
		return nil, errors.New("The PR #1 disposition does not match the reviewed disposition bytes.")
	}
	var d disposition
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

type counts struct {
	missing                                        set
	production, covered, verification, interpreted int
	providers                                      []node
}

func (a audit) findings(g inventory, packages set) []string {
	var gaps []string
	add := func(f string, args ...any) { gaps = append(gaps, fmt.Sprintf(f, args...)) }
	bound := set{}
	c := counts{missing: set{}}
	unknown := 0
	for _, row := range a.Rows {
		bound[field(row, "model")] = true
		switch row["kind"] {
		case "provider-dispatch":
			c.providers = append(c.providers, row)
		case "interpreted":
			c.interpreted++
		default:
			unknown++
		}
	}
	wrong, stale := 0, 0
	for id := range g.actions {
		pkg, _, _ := strings.Cut(field(g.byID[id], "qualifiedName"), "::")
		if packages[pkg] {
			c.verification++
			if bound[id] {
				wrong++
			}
			continue
		}
		c.production++
		if bound[id] {
			c.covered++
		} else {
			c.missing[id] = true
		}
	}
	for id := range bound {
		if !g.actions[id] {
			stale++
		}
	}
	fmt.Fprintf(a.Output, "Production action bindings: %d/%d distinct actions from %d Go rows.\n", c.covered, c.production, len(a.Rows))
	fmt.Fprintf(a.Output, "Verification-only actions: %d in packages declared only under model/verification/.\n", c.verification)
	if stale > 0 {
		add("Go action evidence refers to %d stale model action ID(s).", stale)
	}
	if unknown > 0 {
		add("Go action evidence has %d row(s) with an unsupported binding kind.", unknown)
	}
	if wrong > 0 {
		add("%d verification-only action(s) have a production Go binding.", wrong)
	}
	if len(a.Owners) > 0 {
		valid := useCurrent(a.Revision, a.Meta != nil)
		for id, owner := range a.Owners {
			if !c.missing[id] || name(g.byID[id]) != owner {
				valid = false
			}
		}
		if valid {
			for id := range a.Owners {
				delete(c.missing, id)
			}
			fmt.Fprintf(a.Output, "Current implementation bindings: %d/%d including %d reviewed owner operations.\n", c.production-len(c.missing), c.production, len(a.Owners))
		} else {
			add("Invalid current owner binding identity or revision.")
		}
	}
	if a.Meta != nil {
		return append(gaps, a.scoped(g, c)...)
	}
	if len(c.missing) > 0 {
		var names []string
		for id := range c.missing {
			names = append(names, name(g.byID[id]))
		}
		slices.Sort(names)
		add("%d production action(s) have no verified Go binding: %s.", len(names), strings.Join(names, ", "))
	}
	var unproved []string
	for _, row := range c.providers {
		scope := field(child(row, "site"), "scope")
		if !slices.Contains(a.Concrete, scope) {
			unproved = append(unproved, scope)
		}
	}
	for _, scope := range slices.Sorted(slices.Values(a.Concrete)) {
		fmt.Fprintf(a.Output, "Verified concrete provider binding: %s.\n", scope)
	}
	if len(unproved) > 0 {
		slices.Sort(unproved)
		add("%d provider-dispatch site(s) lack concrete callback bindings: %s.", len(unproved), strings.Join(unproved, ", "))
	}
	return gaps
}
func (a audit) scoped(g inventory, c counts) []string {
	d := a.Meta
	var gaps []string
	add := func(s string) { gaps = append(gaps, s) }
	v := d.VerificationOnlyDisposition
	e := d.ExpectedEvidence
	if v.SourceRoot != "model/verification" {
		add("The PR #1 verification-only disposition must remain scoped to model/verification.")
	}
	if v.ExpectedMissingActions != e["verificationOnlyActions"] {
		add("The PR #1 verification-only action count is inconsistent.")
	}
	if v.ProductionBindingsAllowed == nil || *v.ProductionBindingsAllowed {
		add("The PR #1 verification-only disposition cannot allow production bindings.")
	}
	if d.ApprovedModelSha256 != a.Revision {
		add("The PR #1 disposition does not apply: the current model SHA-256 differs from its approved snapshot.")
	}
	for _, test := range []struct {
		key, title string
		actual     int
	}{
		{"authoredActions", "authored actions", len(g.actions)}, {"verificationOnlyActions", "verification-only actions", c.verification},
		{"productionActions", "production actions", c.production}, {"bindingRows", "verified Go binding rows", len(a.Rows)},
		{"interpretedRows", "interpreted rows", c.interpreted}, {"providerDispatchRows", "provider-dispatch rows", len(c.providers)},
		{"distinctBoundProductionActions", "distinct bound production actions", c.covered},
	} {
		if test.actual != e[test.key] {
			add(fmt.Sprintf("Expected %d %s; found %d.", e[test.key], test.title, test.actual))
		}
	}
	missing, allowed := set{}, set{}
	for id := range c.missing {
		missing[field(g.byID[id], "qualifiedName")] = true
	}
	for _, s := range d.ApprovedMissingActions {
		allowed[s] = true
	}
	if missing[""] || !maps.Equal(missing, allowed) {
		var delta []string
		for k := range missing {
			if !allowed[k] {
				if k == "" {
					k = "None"
				}
				delta = append(delta, k)
			}
		}
		for k := range allowed {
			if !missing[k] {
				delta = append(delta, k)
			}
		}
		slices.Sort(delta)
		add("Production action gaps differ from the approved PR #1 set: " + strings.Join(delta, ", ") + ".")
	}
	actual, want := map[[2]string]int{}, map[[2]string]int{}
	badTarget := false
	for _, r := range c.providers {
		actual[[2]string{field(child(r, "site"), "scope"), field(g.byID[field(r, "model")], "qualifiedName")}]++
		if field(child(r, "target"), "symbol") != d.ProviderDispatchTargetSymbol {
			badTarget = true
		}
	}
	for _, item := range d.ProviderDispatchDeferrals {
		want[[2]string{item.SiteScope, item.ModelElement}]++
	}
	if !maps.Equal(actual, want) {
		add("Provider-dispatch sites or modeled callback elements differ from the approved PR #1 deferrals.")
	}
	if badTarget {
		add("A provider-dispatch target differs from the approved PR #1 deferral.")
	}
	return gaps
}
