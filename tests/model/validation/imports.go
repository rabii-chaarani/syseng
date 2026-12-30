package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type location struct {
	path         string
	line, column int
}
type statement struct {
	location
	start, end int
	elem       node
	key        string
}

func offset(lines [][]byte, line, col int) (int, error) {
	if line < 1 || line > len(lines) || col < 1 || col > len(lines[line-1])+1 {
		return 0, fmt.Errorf("OpenSysML reported an invalid import position at line %d, column %d.", line, col)
	}
	pos := col - 1
	for _, b := range lines[:line-1] {
		pos += len(b)
	}
	return pos, nil
}
func (m model) source(n node, index map[string]node) (string, error) {
	owner := n
	for depth := 0; owner != nil && depth <= len(index); depth++ {
		if path := str(owner, "sysx:sourceDocument"); path != "" {
			if !filepath.IsAbs(path) {
				path = filepath.Join(m.root, path)
			}
			path, err := filepath.EvalSymlinks(path)
			if err != nil {
				return "", err
			}
			if !slices.Contains(m.sources, path) {
				return "", fmt.Errorf("OpenSysML reported an import outside the model sources at %s.", path)
			}
			return path, nil
		}
		owner = index[ref(owner, "owner")]
	}
	if len(m.sources) == 1 {
		return m.sources[0], nil
	}
	return "", fmt.Errorf("OpenSysML did not identify the source file of import %s.", str(n, "@id"))
}
func number(n node, key string) int { v, _ := strconv.Atoi(fmt.Sprint(n[key])); return v }
func (m model) statements(graph []node) ([]statement, error) {
	index := map[string]node{}
	for _, n := range graph {
		index[str(n, "@id")] = n
	}
	files := map[string][][]byte{}
	var statements []statement
	for _, n := range graph {
		kind := str(n, "@type")
		if (kind != "MembershipImport" && kind != "NamespaceImport") || n["isImplied"] == true {
			continue
		}
		targets := list(n, "target")
		if len(targets) == 0 {
			return nil, fmt.Errorf("The resolved graph has no target for import %s.", str(n, "@id"))
		}
		var ids []string
		for _, v := range targets {
			target, _ := v.(node)
			if str(target, "@id") == "" {
				return nil, fmt.Errorf("invalid target on %s", str(n, "@id"))
			}
			ids = append(ids, str(target, "@id"))
		}
		path, err := m.source(n, index)
		if err != nil {
			return nil, err
		}
		if files[path] == nil {
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			lines := bytes.SplitAfter(data, []byte("\n"))
			if len(lines[len(lines)-1]) == 0 {
				lines = lines[:len(lines)-1]
			}
			files[path] = lines
		}
		relative, err := filepath.Rel(m.root, path)
		if err != nil {
			return nil, err
		}
		loc := location{relative, number(n, "sysx:sourceLine"), number(n, "sysx:sourceColumn")}
		a, err := offset(files[path], loc.line, loc.column)
		if err != nil {
			return nil, err
		}
		b, err := offset(files[path], number(n, "sysx:sourceEndLine"), number(n, "sysx:sourceEndColumn"))
		if err != nil {
			return nil, err
		}
		if b <= a {
			return nil, fmt.Errorf("OpenSysML reported an empty source range for import %s.", str(n, "@id"))
		}
		for _, key := range []string{"visibility", "isRecursive", "isImportAll"} {
			if n[key] == nil {
				return nil, fmt.Errorf("missing import property %s", key)
			}
		}
		key, err := json.Marshal([]any{relative, ref(n, "owner"), kind, ids, n["visibility"], n["isRecursive"], n["isImportAll"]})
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement{loc, a, b, n, string(key)})
	}
	slices.SortFunc(statements, func(a, b statement) int {
		if a.path != b.path {
			return strings.Compare(a.path, b.path)
		}
		return a.start - b.start
	})
	return statements, nil
}
func (s statement) mask(root string) ([]byte, string, error) {
	path := filepath.Join(root, s.path)
	original, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	if s.end > len(original) {
		return nil, "", fmt.Errorf("invalid import range in %s", path)
	}
	masked := bytes.Clone(original)
	for i := s.start; i < s.end; i++ {
		if masked[i] != '\n' && masked[i] != '\r' {
			masked[i] = ' '
		}
	}
	return original, strings.Join(strings.Fields(string(original[s.start:s.end])), " "), os.WriteFile(path, masked, 0600)
}
func (s statement) report(code, clause string) {
	fmt.Fprintf(os.Stderr, "%s:%d:%d: error[%s]: %s\n", s.path, s.line, s.column, code, clause)
}

func omittedNodes(graph []node, removed node) map[string]bool {
	omitted := map[string]bool{}
	if removed == nil {
		return omitted
	}
	children := map[string][]string{}
	id := str(removed, "@id")
	owner := ref(removed, "owner")
	pending := []string{id}
	for _, n := range graph {
		parent := ref(n, "owner")
		children[parent] = append(children[parent], str(n, "@id"))
		if str(n, "@type") == "OwningMembership" && ref(n, "memberElement") == id {
			pending = append(pending, str(n, "@id"))
		}
	}
	for len(pending) > 0 {
		current := pending[0]
		pending = pending[1:]
		if !omitted[current] {
			omitted[current] = true
			pending = append(pending, children[current]...)
		}
	}
	for _, n := range graph {
		if str(n, "@id") != owner || str(n, "@type") != "Namespace" || n["sysx:sourceLine"] != nil {
			continue
		}
		for _, v := range list(n, "ownedRelationship") {
			child, _ := v.(node)
			if !omitted[str(child, "@id")] {
				return omitted
			}
		}
		omitted[owner] = true
	}
	return omitted
}

// Export IDs can change after removing an import. Keep source order, positions
// and resolved references by substituting the ordinal of each surviving node.
type shape struct {
	nodes []node
	ord   map[string]int
	omit  map[string]bool
}

func surviving(graph []node, removed node) shape {
	s := shape{ord: map[string]int{}, omit: omittedNodes(graph, removed)}
	for _, n := range graph {
		id := str(n, "@id")
		if !s.omit[id] {
			s.ord[id] = len(s.nodes)
			s.nodes = append(s.nodes, n)
		}
	}
	return s
}
func (s shape) normalize(value any) any {
	switch v := value.(type) {
	case node:
		if id := str(v, "@id"); len(v) == 1 && id != "" {
			if i, ok := s.ord[id]; ok {
				return i
			}
			return id
		}
		m := node{}
		for key, x := range v {
			switch key {
			case "@id", "elementId", "ownedImport", "sysx:memberIndex", "sysx:positionalName", "sysx:sourceDocument", "sysx:sourceText", "sysx:sourceTail":
				continue
			}
			m[key] = s.normalize(x)
		}
		return m
	case []any:
		var items []any
		for _, x := range v {
			obj, _ := x.(node)
			if !s.omit[str(obj, "@id")] {
				items = append(items, s.normalize(x))
			}
		}
		return items
	}
	return value
}
func sameShape(graph, trial []node, removed node) bool {
	a, b := surviving(graph, removed), surviving(trial, nil)
	if len(a.nodes) != len(b.nodes) {
		return false
	}
	for i, n := range a.nodes {
		if !reflect.DeepEqual(a.normalize(n), b.normalize(b.nodes[i])) {
			return false
		}
	}
	return true
}
func (m model) imports(graph []node) (int, error) {
	items, err := m.statements(graph)
	if err != nil {
		return 0, err
	}
	total := len(items)
	duplicates, unused := 0, 0
	seen := map[string]bool{}
	for _, s := range items {
		if seen[s.key] {
			_, clause, err := s.mask(m.root)
			if err != nil {
				return 0, err
			}
			s.report("duplicate-import", clause)
			duplicates++
		}
		seen[s.key] = true
	}
	if duplicates > 0 {
		_, problems, err := m.validate()
		if err != nil {
			return 0, err
		}
		if len(problems) > 0 {
			return 0, fmt.Errorf("The model did not validate after masking duplicate imports.\n%s", strings.Join(problems, "\n"))
		}
		graph, err = m.export()
		if err != nil {
			return 0, err
		}
		items, err = m.statements(graph)
		if err != nil {
			return 0, err
		}
	}
	for _, item := range items {
		if str(item.elem, "visibility") != "private" {
			continue
		}
		i := slices.IndexFunc(items, func(x statement) bool { return x.location == item.location })
		if i < 0 {
			return 0, fmt.Errorf("missing private import at %v", item.location)
		}
		s := items[i]
		original, clause, err := s.mask(m.root)
		if err != nil {
			return 0, err
		}
		_, problems, err := m.validate()
		if err != nil {
			return 0, err
		}
		if len(problems) == 0 {
			trial, err := m.export()
			if err != nil {
				return 0, err
			}
			if sameShape(graph, trial, s.elem) {
				s.report("unused-import", clause)
				unused++
				graph = trial
				items, err = m.statements(graph)
				if err != nil {
					return 0, err
				}
				continue
			}
		}
		if err := os.WriteFile(filepath.Join(m.root, s.path), original, 0600); err != nil {
			return 0, err
		}
	}
	fmt.Printf("Import check: %d imports, %d duplicate, %d unused.\n", total, duplicates, unused)
	return duplicates + unused, nil
}
