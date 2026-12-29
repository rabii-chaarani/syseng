package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/rabii-chaarani/syseng/tests/model/internal/owner"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type siteKey struct{ occurrence, route, graph, location, scope string }

func compareList(a, b string) int {
	if a == b {
		return 0
	}
	var left, right []any
	json.Unmarshal([]byte(a), &left)
	json.Unmarshal([]byte(b), &right)
	return slices.CompareFunc(left, right, func(x, y any) int {
		u, ok := x.(float64)
		v, also := y.(float64)
		if ok && also {
			if u < v {
				return -1
			}
			if u > v {
				return 1
			}
			return 0
		}
		return strings.Compare(fmt.Sprint(x), fmt.Sprint(y))
	})
}
func compareSites(a, b siteKey) int {
	if d := compareList(a.occurrence, b.occurrence); d != 0 {
		return d
	}
	if d := strings.Compare(a.route, b.route); d != 0 {
		return d
	}
	if d := strings.Compare(a.graph, b.graph); d != 0 {
		return d
	}
	if d := compareList(a.location, b.location); d != 0 {
		return d
	}
	return strings.Compare(a.scope, b.scope)
}

type assessment struct {
	MatchedRows         []node        `json:"matchedRows"`
	UnmatchedSites      []owner.Group `json:"unmatchedSites"`
	UnmatchedActions    []string      `json:"unmatchedActions"`
	WitnessedCallbacks  []string      `json:"witnessedCallbacks"`
	UnassessedCallbacks []string      `json:"unassessedCallbacks"`
}

func group(rows []node, keys map[siteKey]bool) (map[siteKey][]node, map[string]int, error) {
	grouped := map[siteKey][]node{}
	counts := map[string]int{}
	for _, r := range rows {
		s := child(r, "site")
		path, ok := r["occurrence"].([]any)
		location, array := s["location"].([]any)
		if !ok || !array || field(r, "model") == "" || field(r, "kind") == "" || field(s, "scope") == "" || field(s, "graph") == "" || field(r, "route") == "" {
			return nil, nil, errors.New("incomplete lifecycle row")
		}
		for _, v := range path {
			if _, ok := v.(string); !ok {
				return nil, nil, errors.New("invalid occurrence")
			}
		}
		for _, v := range location {
			switch v.(type) {
			case string, float64:
			default:
				return nil, nil, errors.New("invalid location")
			}
		}
		occurrence, _ := json.Marshal(r["occurrence"])
		loc, _ := json.Marshal(s["location"])
		key := siteKey{string(occurrence), field(r, "route"), field(s, "graph"), string(loc), field(s, "scope")}
		keys[key] = true
		grouped[key] = append(grouped[key], r)
		if r["kind"] == "provider-dispatch" {
			counts[key.scope]++
		}
	}
	return grouped, counts, nil
}

type witness struct {
	sites []string
	run   func([]node) ([]string, error)
}

func assess(previous, current []node, actions map[string]string, witnesses []witness) (assessment, error) {
	result := assessment{[]node{}, []owner.Group{}, []string{}, []string{}, []string{}}
	keys := map[siteKey]bool{}
	old, oldCounts, err := group(previous, keys)
	if err != nil {
		return result, err
	}
	live, liveCounts, err := group(current, keys)
	if err != nil {
		return result, err
	}
	for _, key := range slices.SortedFunc(maps.Keys(keys), compareSites) {
		if reflect.DeepEqual(old[key], live[key]) {
			result.MatchedRows = append(result.MatchedRows, live[key]...)
		} else {
			result.UnmatchedSites = append(result.UnmatchedSites, owner.Group{"installed": append([]node{}, old[key]...), "current": append([]node{}, live[key]...)})
		}
	}
	_, matched, err := group(result.MatchedRows, keys)
	if err != nil {
		return result, err
	}
	pending := set{}
	for scope := range oldCounts {
		pending[scope] = true
	}
	for scope := range liveCounts {
		pending[scope] = true
	}
next:
	for _, w := range witnesses {
		for _, site := range w.sites {
			if matched[site] != 1 || oldCounts[site] != 1 || liveCounts[site] != 1 {
				continue next
			}
		}
		observed, err := w.run(result.MatchedRows)
		if err != nil {
			return result, err
		}
		if len(observed) > 0 && !slices.Equal(observed, w.sites) {
			return result, errors.New("Unexpected callback witness")
		}
		result.WitnessedCallbacks = append(result.WitnessedCallbacks, observed...)
		for _, s := range observed {
			delete(pending, s)
		}
	}
	slices.Sort(result.WitnessedCallbacks)
	result.UnassessedCallbacks = append(result.UnassessedCallbacks, slices.Sorted(maps.Keys(pending))...)
	missing := maps.Clone(actions)
	for _, r := range result.MatchedRows {
		delete(missing, field(r, "model"))
	}
	result.UnmatchedActions = append(result.UnmatchedActions, slices.Sorted(maps.Values(missing))...)
	return result, nil
}
