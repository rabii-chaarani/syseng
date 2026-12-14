package main

import (
	"database/sql"
	"encoding/hex"
	"fmt"
	"maps"
	"strings"
)

// Resolve identities after every rule has contributed its nodes. A supplier
// changing version rewires consumers without mutating their original evidence.
func (p *graphPlan) versioned(tx *sql.Tx) error {
	paths := map[string]string{}
	for _, id := range sortedIDs(p.nodes) {
		n := p.nodes[id]
		if n.Kind != "green" || !p.retained[id] {
			continue
		}
		var old string
		if err := tx.QueryRow("SELECT identity FROM plan_nodes WHERE id=?", id).Scan(&old); err != nil {
			return err
		}
		if old == n.Identity {
			continue
		}
		next := id + "." + n.Identity[:16]
		paths[id] = next
		paths[id+".red"] = next + ".red"
	}
	for id, next := range paths {
		n := p.nodes[id]
		n.ID = next
		p.nodes[next] = n
		delete(p.nodes, id)
	}
	for pair, reason := range maps.Clone(p.edges) {
		consumer, producer := pair[0], pair[1]
		if v := paths[consumer]; v != "" {
			consumer = v
		}
		if v := paths[producer]; v != "" {
			producer = v
		}
		if consumer != pair[0] || producer != pair[1] {
			delete(p.edges, pair)
			p.depend(consumer, producer, reason)
		}
	}
	return p.findSuccessors(tx)
}

func (p *graphPlan) findSuccessors(tx *sql.Tx) error {
	active, err := stringsByRow(tx, "SELECT id FROM plan_nodes WHERE active=1 AND kind IN ('red','green') ORDER BY id")
	if err != nil {
		return err
	}
	for _, old := range active {
		if _, same := p.nodes[old]; same {
			continue
		}
		key := logicalID(old)
		for _, candidate := range sortedIDs(p.nodes) {
			if logicalID(candidate) == key {
				if p.report.Successors == nil {
					p.report.Successors = map[string]string{}
				}
				p.report.Successors[old] = candidate
			}
		}
	}
	return nil
}

func logicalID(id string) string {
	core, red := strings.CutSuffix(id, ".red")
	if i := strings.LastIndex(core, "."); i >= 0 && len(core[i+1:]) == 16 {
		if _, err := hex.DecodeString(core[i+1:]); err == nil {
			core = core[:i]
		}
	}
	if red {
		return core + ".red"
	}
	return core
}

// Attribute new concrete provider sites to the model occurrence. Unrecognised
// allocations must be resolved before assembly instead of guessing an owner.
func (p *graphPlan) providers(bindings []providerSite) {
	for _, b := range bindings {
		if b.Kind != "provider-dispatch" {
			continue
		}
		consumer := p.consumerOf(b.Occurrence)
		if _, ok := p.tasks[consumer]; !ok {
			continue
		}
		if b.Site.Scope == "" || b.Route == "" || len(b.Occurrence) == 0 {
			p.resolve(consumer, "unallocated provider "+hashValue(b), "Identify the exact model provider, owner and consumer for "+b.Model)
			continue
		}
		proof := fmt.Sprintf("Verify %s on %s through %s with correlated production provider evidence.", b.Site.Scope, strings.Join(b.Occurrence, "/"), b.Route)
		p.resolve(consumer, "provider "+b.Site.Scope, proof)
	}
}

type providerSite struct {
	Kind, Model, Route string
	Occurrence         []string
	Site               struct{ Scope string }
	Table              struct{ Path, Symbol string }
}
