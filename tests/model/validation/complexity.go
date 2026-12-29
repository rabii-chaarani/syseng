package main

import (
	"fmt"
	"os"
	"strings"
)

type score struct {
	routing, nodes, edges, conditions int
	calls                             []string
}

func (s score) total() int { return s.routing + s.conditions }
func label(n node) string {
	if name := str(n, "qualifiedName"); name != "" {
		return name
	}
	return str(n, "@id")
}

func endpoint(n node, key string) (string, error) {
	value := n[key]
	if refs, ok := value.([]any); ok && len(refs) == 1 {
		value = refs[0]
	}
	r, _ := value.(node)
	if str(r, "@id") == "" {
		return "", fmt.Errorf("Expected one %s on %s", key, str(n, "@id"))
	}
	return str(r, "@id"), nil
}

// A single start must reach the entire graph in either traversal direction.
func connected(nodes map[string]bool, next, prev map[string][]string) bool {
	var stack []string
	for id := range nodes {
		if len(prev[id]) == 0 {
			stack = append(stack, id)
		}
	}
	if len(stack) != 1 {
		return false
	}
	visited := map[string]bool{}
	for len(stack) > 0 {
		last := len(stack) - 1
		id := stack[last]
		stack = stack[:last]
		if visited[id] {
			continue
		}
		visited[id] = true
		stack = append(stack, next[id]...)
	}
	return len(visited) == len(nodes)
}
func route(s *score, members []node, name string) error {
	nodes := map[string]bool{}
	var routing []string
	next, prev := map[string][]string{}, map[string][]string{}
	for _, n := range members {
		switch str(n, "@type") {
		case "ActionUsage", "DecisionNode", "MergeNode":
			routing = append(routing, str(n, "@id"))
		case "SuccessionAsUsage", "TransitionUsage":
			from, err := endpoint(n, "source")
			if err != nil {
				return err
			}
			to, err := endpoint(n, "target")
			if err != nil {
				return err
			}
			nodes[from] = true
			nodes[to] = true
			next[from] = append(next[from], to)
			prev[to] = append(prev[to], from)
			s.edges++
		}
	}
	s.nodes = len(nodes)
	if s.edges == 0 {
		if len(routing) > 1 {
			return fmt.Errorf("%s: unsupported control flow (unordered routing nodes)", name)
		}
		s.routing = 1
		return nil
	}
	if !connected(nodes, next, prev) || !connected(nodes, prev, next) {
		return fmt.Errorf("%s: expected one connected routing graph with one entry and one exit", name)
	}
	for _, id := range routing {
		if !nodes[id] {
			return fmt.Errorf("%s: action or control node outside the routing graph", name)
		}
	}
	s.routing = s.edges - s.nodes + 2
	return nil
}
func actionScore(action node, owned map[string][]node) (score, error) {
	var s score
	members := owned[str(action, "@id")]
	direct, succ := map[string]bool{}, map[string]bool{}
	for _, n := range members {
		direct[str(n, "@id")] = true
		if str(n, "@type") == "TransitionUsage" {
			succ[ref(n, "succession")] = true
		}
	}
	pending := append([]node(nil), members...)
	for len(pending) > 0 {
		i := len(pending) - 1
		n := pending[i]
		pending = pending[:i]
		kind, id := str(n, "@type"), str(n, "@id")
		if kind == "ActionDefinition" {
			continue
		}
		switch {
		case kind == "ForkNode" || kind == "JoinNode" || kind == "PerformActionUsage" || kind == "TerminateActionUsage" || strings.HasSuffix(kind, "LoopActionUsage"),
			kind == "TransitionUsage" && !direct[id], kind == "SuccessionAsUsage" && !direct[id] && !succ[id]:
			return s, fmt.Errorf("%s: unsupported control flow (%s)", label(action), kind)
		case kind == "IfActionUsage":
			s.conditions++
		case kind == "ActionUsage":
			for _, v := range list(n, "actionDefinition") {
				a, _ := v.(node)
				s.calls = append(s.calls, str(a, "@id"))
			}
		}
		pending = append(pending, owned[id]...)
	}
	err := route(&s, members, label(action))
	return s, err
}
func expanded(id string, scores map[string]score, ancestors map[string]bool) (int, error) {
	if ancestors[id] {
		return 0, fmt.Errorf("Recursive action call at %s", id)
	}
	s, ok := scores[id]
	if !ok {
		return 0, fmt.Errorf("Missing model action definition for %s", id)
	}
	ancestors[id] = true
	defer delete(ancestors, id)
	total := s.total()
	for _, call := range s.calls {
		v, err := expanded(call, scores, ancestors)
		if err != nil {
			return 0, err
		}
		total += v - 1
	}
	return total, nil
}
func complexity(graph []node) (int, error) {
	owned := map[string][]node{}
	var actions []node
	for _, n := range graph {
		owner := ref(n, "owner")
		owned[owner] = append(owned[owner], n)
		if str(n, "@type") == "ActionDefinition" && n["isLibraryElement"] != true {
			actions = append(actions, n)
		}
	}
	scores := map[string]score{}
	for _, a := range actions {
		s, err := actionScore(a, owned)
		if err != nil {
			return 0, err
		}
		scores[str(a, "@id")] = s
	}
	failures := 0
	for _, a := range actions {
		id := str(a, "@id")
		s := scores[id]
		fmt.Printf("%s: %d (%d routing nodes, %d routing edges, %d inline ifs)\n", label(a), s.total(), s.nodes, s.edges, s.conditions)
		if label(a) == "SysengUC01Workflow::DesignNewSystemWorkflow" {
			n, err := expanded(id, scores, map[string]bool{})
			if err != nil {
				return 0, err
			}
			fmt.Printf("UC01 expanded workflow complexity: %d\n", n)
		}
		if s.total() > 10 {
			line, ok := a["sysx:sourceLine"]
			if !ok {
				line = "?"
			}
			fmt.Fprintf(os.Stderr, "error[workflow-complexity]: %s (line %v) scores %d, maximum 10.\n", label(a), line, s.total())
			failures++
		}
	}
	fmt.Printf("Workflow complexity check: %d action definitions, %d over 10.\n", len(actions), failures)
	return failures, nil
}
