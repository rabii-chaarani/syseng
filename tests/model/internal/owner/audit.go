package owner

import (
	"context"
	"errors"
	revpin "github.com/rabii-chaarani/syseng/tests/model/internal/revision"
	"maps"
	"slices"

	"github.com/rabii-chaarani/syseng/tests/model/internal/provider"
)

type Input struct {
	Actions          map[string]string
	MatchedRows      []provider.Binding
	UnmatchedSites   []Group
	UnmatchedActions []string
}
type Result struct {
	StandaloneFinal map[string]string        `json:"standaloneFinal,omitempty"`
	Callbacks       map[string]CallbackProof `json:"callbackEvidence"`
	Operations      map[string]Proof         `json:"ownerOperations"`
	Legacy          map[string]Proof         `json:"legacyImpactOperations"`
	Impact          Receipt                  `json:"enrichedImpact"`
	Qualified       map[string]string        `json:"qualifiedOwners"`
	Inputs          string                   `json:"ownerInputs"`
}

func (c catalog) qualified(proofs map[string]Proof) (map[string]string, error) {
	var rows [][5]string
	eligible := map[string]bool{}
	for _, k := range c.Cases {
		if k.Package != records {
			continue
		}
		for _, s := range k.Sites {
			rows = append(rows, [5]string{k.Package, k.Test, s.Action, s.File, s.Statement})
			eligible[s.Action] = true
		}
	}
	slices.SortFunc(rows, func(a, b [5]string) int { return slices.Compare(a[:], b[:]) })
	if signature(rows) != "5433c7d8fe7c10638cdfb84550cf92e2321a33b00db0861c4c1572f952b72826" {
		return nil, errors.New("Unreviewed current owner operation or test selection")
	}
	owners := map[string]string{}
	for name, proof := range proofs {
		if !eligible[name] {
			continue
		}
		if _, ok := owners[proof.Model]; ok {
			return nil, errors.New("Duplicate current owner action ID")
		}
		owners[proof.Model] = name
	}
	return owners, nil
}

func (r Runner) Audit(ctx context.Context, in Input) (Result, error) {
	c, err := load()
	if err != nil {
		return Result{}, err
	}
	result := Result{Callbacks: map[string]CallbackProof{}, Legacy: map[string]Proof{}, Inputs: OwnerInputs}
	if revpin.UsesSYS14Runtime(r.Revision) {
		if _, err := pinned(r.Root, "src/Syseng/engineerCli/standalone_review_darwin_arm64.m", reviewerPin(r.Revision)); err != nil {
			return Result{}, err
		}
		result.StandaloneFinal = map[string]string{}
		for _, test := range []string{"TestStandaloneFinalRecovery", "TestStandaloneFinalRejectsUnboundEvidence"} {
			profile, err := r.runCase(ctx, design, test, []string{design}, nil)
			if err != nil {
				return Result{}, err
			}
			result.StandaloneFinal[test] = hash([]byte(profile))
		}
	}
	for _, family := range []string{"EARLY", "FIRST", "DRAFT"} {
		if !eligible(in, c.Families[family]) {
			continue
		}
		callbacks, err := c.callbackRun(ctx, r, family, in.MatchedRows)
		if err != nil {
			return Result{}, err
		}
		maps.Copy(result.Callbacks, callbacks)
	}
	result.Operations, err = c.assess(ctx, r, in.Actions, in.UnmatchedActions, OwnerInputs)
	if err != nil {
		return Result{}, err
	}
	result.Qualified, err = c.qualified(result.Operations)
	if err != nil {
		return Result{}, err
	}
	impact, receipt, err := c.verifyImpact(ctx, r, in)
	if err != nil {
		return Result{}, err
	}
	result.Impact = receipt
	for name, proof := range impact {
		old, ok := result.Operations[name]
		if !ok {
			return Result{}, errors.New("Missing legacy impact proof")
		}
		if _, ok := result.Qualified[proof.Model]; ok {
			return Result{}, errors.New("Duplicate impact action credit")
		}
		result.Legacy[name] = old
		result.Operations[name] = proof
		result.Qualified[proof.Model] = name
	}
	return result, nil
}

// A single matched dispatch is insufficient if either inventory contains
// another occurrence of the same provider in an unmatched group.
func eligible(input Input, sites []callback) bool {
	counts := map[string]int{}
	for _, row := range input.MatchedRows {
		if row["kind"] == "provider-dispatch" {
			site, _ := row["site"].(map[string]any)
			name, _ := site["scope"].(string)
			counts[name]++
		}
	}
	for _, group := range input.UnmatchedSites {
		for _, side := range []string{"installed", "current"} {
			for _, row := range group[side] {
				if row["kind"] == "provider-dispatch" {
					site, _ := row["site"].(map[string]any)
					name, _ := site["scope"].(string)
					delete(counts, name)
				}
			}
		}
	}
	for _, s := range sites {
		if counts[s.Scope] != 1 {
			return false
		}
	}
	return true
}

func reviewerPin(model string) string {
	if model == revpin.ExaminationViewer {
		return "478f6e43a64be1ebc1ac12fabacd0a35314df82c5084ed1f2e0b31a3c5e9baa5"
	}
	return "5e60d86dcbd2660129599812f3340d1b7d6487ece9dcc750f480b4ab15a010c2"
}
