// Package modelruntime executes compiled action and state tables.
package modelruntime

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

type expression struct {
	ID string `json:"id"`
}

type pin struct {
	Name      string
	Direction string
	Types     []string
	Optional  bool
	Value     *expression
}

type target struct {
	Base  *expression
	Steps []string
}

type block struct {
	Statements []statement
	Graph      *action
}

type statement struct {
	Kind      string
	Name      string
	Chain     *target
	Value     *expression
	Condition *expression
	Body      *block
	Then      *block
	Else      *block
}

type node struct {
	ID       int
	Kind     string
	Name     string
	Scope    string
	Features []pin
	Performs []string
	Body     []statement
	Block    *block
	Subflow  json.RawMessage
	Accept   json.RawMessage
}

type edge struct {
	Source      int
	Target      int
	Guard       *expression
	Else        bool
	Probability *expression
	Gate        json.RawMessage
}

type action struct {
	Name        string
	Scope       string
	Parameters  []pin
	Attributes  []pin
	Nodes       []node
	Initial     int
	Finals      []int
	Edges       []edge
	Flows       json.RawMessage
	Bindings    json.RawMessage
	Connections json.RawMessage

	nodes map[int]*node
	edges map[int][]edge
}

type behavior struct {
	Scope string
	Body  []statement
}

type vertex struct {
	ID      int
	Kind    string
	Name    string
	Scope   string
	Entry   []behavior
	Do      []behavior
	Exit    []behavior
	Parent  *int
	Region  *int
	Regions json.RawMessage
}

type trigger struct {
	ID         string
	Kind       string
	SignalType string
	Payload    string
	Condition  *expression
}

type transition struct {
	Name    string
	Scope   string
	Source  int
	Target  int
	Trigger *trigger
	Guard   *expression
	Effect  []behavior
	Via     json.RawMessage
}

type machine struct {
	Scope            string
	Machine          int
	Initial          int
	Attributes       []pin
	Vertices         []vertex
	Transitions      []transition
	EntryTransitions []transition
	Regions          json.RawMessage
	Connections      json.RawMessage

	vertices map[int]*vertex
}

type tables struct {
	Actions       map[string]*action
	Machines      map[string]*machine
	Aliases       map[string]string
	Providers     []string
	SiteProviders map[string][]string
	Supertypes    map[string][]string
	Enumerations  []string
}

// Program is an immutable collection of linked behavior tables.
type Program struct {
	table       tables
	expressions map[string]modelvalue.Expr
	linkedSites map[string]bool
}

// Load links generated tables to compiled expressions and validates references.
func Load(encoded string, expressions map[string]modelvalue.Expr) (*Program, error) {
	program := &Program{expressions: maps.Clone(expressions), linkedSites: make(map[string]bool)}
	if err := json.Unmarshal([]byte(encoded), &program.table); err != nil {
		return nil, fmt.Errorf("decode behavior tables: %w", err)
	}
	if err := program.link(); err != nil {
		return nil, err
	}
	program.linkedSites = nil
	return program, nil
}

func (p *Program) link() error {
	for _, name := range p.table.Providers {
		definition := p.table.Actions[name]
		if definition == nil || len(definition.Nodes) != 0 {
			return fmt.Errorf("provider %q requires a bodyless action", name)
		}
	}
	for _, alias := range slices.Sorted(maps.Keys(p.table.Aliases)) {
		if _, _, err := p.action(alias); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.table.Actions)) {
		graph := p.table.Actions[name]
		if graph == nil {
			return fmt.Errorf("missing action table for %q", name)
		}
		if len(graph.Nodes) == 0 && !slices.Contains(p.table.Providers, name) && p.table.Aliases[name] == "" {
			return fmt.Errorf("action %q has no graph, alias, or provider signature", name)
		}
		if err := p.linkAction(graph, name); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(p.table.Machines)) {
		if err := p.linkMachine(p.table.Machines[name], name); err != nil {
			return err
		}
	}
	for _, site := range slices.Sorted(maps.Keys(p.table.SiteProviders)) {
		if !p.linkedSites[site] {
			return fmt.Errorf("provider binding %q has no compiled action site", site)
		}
	}
	return nil
}

func (p *Program) action(name string) (string, *action, error) {
	seen := map[string]bool{}
	for p.table.Aliases[name] != "" && !seen[name] {
		seen[name] = true
		name = p.table.Aliases[name]
	}
	if seen[name] {
		return name, nil, fmt.Errorf("cyclic action alias %q", name)
	}
	if graph := p.table.Actions[name]; graph != nil {
		return name, graph, nil
	}
	return name, nil, fmt.Errorf("unknown action %q", name)
}

func (p *Program) linkAction(graph *action, scope string) error {
	if graph.Scope != "" {
		scope = graph.Scope
	}
	if present(graph.Flows) || present(graph.Bindings) || present(graph.Connections) {
		return fmt.Errorf("%s: unsupported action flow or binding table", scope)
	}
	if err := p.linkPins(graph.Parameters, scope); err != nil {
		return err
	}
	if err := p.linkPins(graph.Attributes, scope); err != nil {
		return err
	}
	if len(graph.Nodes) == 0 {
		return nil
	}
	graph.nodes = make(map[int]*node, len(graph.Nodes))
	graph.edges = make(map[int][]edge)
	for i := range graph.Nodes {
		step := &graph.Nodes[i]
		if graph.nodes[step.ID] != nil {
			return fmt.Errorf("%s: duplicate node %d", scope, step.ID)
		}
		graph.nodes[step.ID] = step
		if err := p.linkNode(step, scope); err != nil {
			return err
		}
	}
	if graph.nodes[graph.Initial] == nil {
		return fmt.Errorf("%s: missing initial node %d", scope, graph.Initial)
	}
	for _, id := range graph.Finals {
		if graph.nodes[id] == nil {
			return fmt.Errorf("%s: missing final node %d", scope, id)
		}
	}
	for _, link := range graph.Edges {
		if graph.nodes[link.Source] == nil || graph.nodes[link.Target] == nil {
			return fmt.Errorf("%s: unresolved succession %d to %d", scope, link.Source, link.Target)
		}
		if link.Probability != nil || present(link.Gate) {
			return fmt.Errorf("%s: unsupported weighted succession or object flow", scope)
		}
		if err := p.linkExpr(link.Guard, scope); err != nil {
			return err
		}
		graph.edges[link.Source] = append(graph.edges[link.Source], link)
	}
	return nil
}

func (p *Program) linkNode(step *node, scope string) error {
	scope = stepScope(step, scope)
	switch step.Kind {
	case "start", "end", "decision", "merge":
		if len(step.Features)+len(step.Body)+len(step.Performs) > 0 ||
			step.Block != nil || present(step.Subflow) || present(step.Accept) {
			return fmt.Errorf("%s: control node %q cannot carry an action payload", scope, step.Kind)
		}
		return nil
	case "action", "action usage":
	default:
		return fmt.Errorf("%s: unsupported action node %q", scope, step.Kind)
	}
	if present(step.Subflow) || present(step.Accept) || len(step.Performs) > 1 {
		return fmt.Errorf("%s: unsupported action node payload", scope)
	}
	if len(step.Performs) == 1 {
		if _, _, err := p.action(step.Performs[0]); err != nil {
			return fmt.Errorf("%s: %w", scope, err)
		}
	}
	if outputs, required := p.table.SiteProviders[scope]; required {
		p.linkedSites[scope] = true
		if len(step.Performs) != 0 {
			return fmt.Errorf("%s: an inline provider cannot replace a performed behavior", scope)
		}
		for _, name := range outputs {
			if !slices.ContainsFunc(step.Features, func(f pin) bool {
				return f.Name == name && f.Direction == "out"
			}) {
				return fmt.Errorf("%s: provider output %q is not a declared output pin", scope, name)
			}
		}
	}
	if err := p.linkPins(step.Features, scope); err != nil {
		return err
	}
	if err := p.linkBody(step.Body, scope); err != nil {
		return err
	}
	return p.linkBlock(step.Block, scope)
}

func (p *Program) linkPins(pins []pin, scope string) error {
	for _, feature := range pins {
		if feature.Name == "" {
			return fmt.Errorf("%s: unnamed pin", scope)
		}
		if err := p.linkExpr(feature.Value, scope); err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) linkExpr(ref *expression, scope string) error {
	if ref != nil && (ref.ID == "" || p.expressions[ref.ID] == nil) {
		return fmt.Errorf("%s: missing compiled expression %q", scope, ref.ID)
	}
	return nil
}

func (p *Program) linkBlock(body *block, scope string) error {
	if body == nil {
		return nil
	}
	if body.Graph != nil {
		if err := p.linkAction(body.Graph, scope); err != nil {
			return err
		}
	}
	return p.linkBody(body.Statements, scope)
}

func (p *Program) linkBody(body []statement, scope string) error {
	for _, stmt := range body {
		switch stmt.Kind {
		case "assign":
			if stmt.Name == "" || stmt.Value == nil || (stmt.Chain != nil && stmt.Chain.Base == nil) {
				return fmt.Errorf("%s: incomplete assignment", scope)
			}
			if err := p.linkExpr(stmt.Value, scope); err != nil {
				return err
			}
			if stmt.Chain != nil {
				if err := p.linkExpr(stmt.Chain.Base, scope); err != nil {
					return err
				}
			}
		case "if":
			if stmt.Condition == nil || stmt.Then == nil {
				return fmt.Errorf("%s: incomplete conditional statement", scope)
			}
			if err := p.linkExpr(stmt.Condition, scope); err != nil {
				return err
			}
			if err := p.linkBlock(stmt.Then, scope); err != nil {
				return err
			}
			if err := p.linkBlock(stmt.Else, scope); err != nil {
				return err
			}
		case "block":
			if err := p.linkBlock(stmt.Body, scope); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: unsupported statement %q", scope, stmt.Kind)
		}
	}
	return nil
}

func (p *Program) linkMachine(graph *machine, scope string) error {
	if graph == nil || present(graph.Regions) || present(graph.Connections) {
		return fmt.Errorf("%s: missing state table or unsupported state regions or connections", scope)
	}
	graph.vertices = make(map[int]*vertex, len(graph.Vertices))
	for i := range graph.Vertices {
		vertex := &graph.Vertices[i]
		if graph.vertices[vertex.ID] != nil || vertex.Parent != nil || vertex.Region != nil ||
			vertex.Kind != "state" || present(vertex.Regions) {
			return fmt.Errorf("%s: duplicate or unsupported state vertex %q", scope, vertex.Name)
		}
		graph.vertices[vertex.ID] = vertex
		for _, activities := range [][]behavior{vertex.Entry, vertex.Do, vertex.Exit} {
			if err := p.linkBehaviors(activities, scope); err != nil {
				return err
			}
		}
	}
	if graph.vertices[graph.Machine] == nil || graph.vertices[graph.Initial] == nil {
		return fmt.Errorf("%s: missing machine or initial vertex", scope)
	}
	if err := p.linkPins(graph.Attributes, scope); err != nil {
		return err
	}
	for _, entry := range graph.EntryTransitions {
		if err := p.linkTransition(graph, entry, scope, true); err != nil {
			return err
		}
	}
	for _, link := range graph.Transitions {
		if err := p.linkTransition(graph, link, scope, false); err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) linkTransition(graph *machine, link transition, scope string, entry bool) error {
	if graph.vertices[link.Target] == nil || (!entry && graph.vertices[link.Source] == nil) ||
		present(link.Via) || (entry && link.Trigger != nil) {
		return fmt.Errorf("%s: unsupported or unresolved state transition %q", scope, link.Name)
	}
	if err := p.linkExpr(link.Guard, scope); err != nil {
		return err
	}
	if t := link.Trigger; t != nil {
		switch t.Kind {
		case "accept":
			if t.SignalType == "" {
				return fmt.Errorf("%s: transition %q has no signal type", scope, link.Name)
			}
		case "change":
			if err := p.linkExpr(t.condition(), scope); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: unsupported trigger %q", scope, t.Kind)
		}
	}
	return p.linkBehaviors(link.Effect, scope)
}

func (p *Program) linkBehaviors(activities []behavior, scope string) error {
	for _, item := range activities {
		if err := p.linkBody(item.Body, scope); err != nil {
			return err
		}
	}
	return nil
}

func (t trigger) condition() *expression {
	if t.Condition != nil && t.Condition.ID != "" {
		return t.Condition
	}
	return &expression{ID: t.ID}
}

func present(value json.RawMessage) bool {
	return len(value) > 0 && string(value) != "null" && string(value) != "[]"
}

func stepScope(step *node, fallback string) string {
	if step.Scope != "" {
		return step.Scope
	}
	return fallback + "::" + step.Name
}
