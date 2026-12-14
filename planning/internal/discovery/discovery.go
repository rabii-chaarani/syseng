// Package discovery derives behavior obligations from the approved task graph
// and the generated model verification manifest.
package discovery

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Task is the portion of an existing plan task needed for behavior discovery.
type Task struct {
	ID            string   `json:"id"`
	Phase         string   `json:"phase"`
	Group         string   `json:"group"`
	Cases         []string `json:"cases"`
	Prerequisites []string `json:"prerequisites"`
}

// Obligation describes one model-backed verification behavior or its aggregate.
// An empty Unresolved means the available inputs establish the obligation.
type Obligation struct {
	ID            string   `json:"id"`
	Parent        string   `json:"parent"`
	Owner         string   `json:"owner"`
	Outcome       string   `json:"outcome"`
	Cases         []string `json:"cases"`
	Prerequisites []string `json:"prerequisites"`
	Unresolved    string   `json:"unresolved"`
}

type generatedManifest struct {
	Model        string               `json:"model"`
	NativeReplay *bool                `json:"nativeReplay"`
	Files        map[string]string    `json:"files"`
	Verification []verificationRecord `json:"verification"`
}

type verificationRecord struct {
	ID           string   `json:"id"`
	Model        string   `json:"model"`
	Owner        []string `json:"owner"`
	Path         []string `json:"path"`
	Procedure    string   `json:"procedure"`
	Requirements []string `json:"requirements"`
	GoTestPassed *bool    `json:"goTestPassed"`
}

// Discover emits one obligation per explicitly assigned verification case and
// one aggregate when a Green parent owns multiple cases. It keeps model and
// test metadata attached to a single case instead of inferring action links
// from shared use-case or component names.
func Discover(tasks []Task, manifest []byte) ([]Obligation, error) {
	parsed, err := decodeManifest(manifest)
	if err != nil {
		return nil, err
	}
	verification, paths, err := indexVerification(parsed.Verification)
	if err != nil {
		return nil, err
	}
	taskByID, err := indexTasks(tasks)
	if err != nil {
		return nil, err
	}
	parents, err := greenParents(tasks)
	if err != nil {
		return nil, err
	}
	behaviorIDs := caseBehaviorIDs(parents)
	cycleTasks := cyclicTasks(taskByID)

	var obligations []Obligation
	for _, parent := range parents {
		caseIDs := append([]string(nil), parent.Cases...)
		sort.Strings(caseIDs)
		caseObligations := make([]Obligation, 0, len(caseIDs))
		for _, caseID := range caseIDs {
			obligation := caseObligation(parent, caseID, verification, paths, taskByID, behaviorIDs, cycleTasks, parsed)
			caseObligations = append(caseObligations, obligation)
			obligations = append(obligations, obligation)
		}
		if len(caseObligations) > 1 {
			obligations = append(obligations, aggregateObligation(parent, caseObligations, taskByID))
		}
	}
	sort.Slice(obligations, func(i, j int) bool { return obligations[i].ID < obligations[j].ID })
	return obligations, nil
}

func decodeManifest(data []byte) (generatedManifest, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return generatedManifest{}, nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	var fields map[string]json.RawMessage
	if err := decoder.Decode(&fields); err != nil || fields == nil {
		if err == nil {
			err = fmt.Errorf("manifest must be an object")
		}
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); err == nil {
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: trailing JSON value")
	} else if !errors.Is(err, io.EOF) {
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: %w", err)
	}
	if _, ok := fields["verification"]; !ok || bytes.Equal(bytes.TrimSpace(fields["verification"]), []byte("null")) {
		return generatedManifest{}, fmt.Errorf("generated Go manifest verification must be an array")
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return generatedManifest{}, fmt.Errorf("encode generated Go manifest: %w", err)
	}
	var parsed generatedManifest
	if err := json.Unmarshal(data, &parsed); err != nil {
		return generatedManifest{}, fmt.Errorf("invalid generated Go manifest: %w", err)
	}
	return parsed, nil
}

func indexVerification(records []verificationRecord) (map[string]verificationRecord, map[string][]string, error) {
	indexed := make(map[string]verificationRecord, len(records))
	paths := make(map[string][]string, len(records))
	for _, record := range records {
		if record.ID == "" {
			return nil, nil, fmt.Errorf("generated manifest has a verification case with no ID")
		}
		if _, exists := indexed[record.ID]; exists {
			return nil, nil, fmt.Errorf("generated manifest has duplicate verification case %s", record.ID)
		}
		indexed[record.ID] = record
		if path := joinedPath(record.Path); path != "" {
			paths[path] = append(paths[path], record.ID)
		}
	}
	for path := range paths {
		sort.Strings(paths[path])
	}
	return indexed, paths, nil
}

func indexTasks(tasks []Task) (map[string]Task, error) {
	indexed := make(map[string]Task, len(tasks))
	for _, task := range tasks {
		if strings.TrimSpace(task.ID) == "" || strings.TrimSpace(task.ID) != task.ID {
			return nil, fmt.Errorf("behavior discovery task ID must be nonempty and canonical")
		}
		if _, exists := indexed[task.ID]; exists {
			return nil, fmt.Errorf("duplicate behavior discovery task %s", task.ID)
		}
		if hasDuplicates(task.Cases) {
			return nil, fmt.Errorf("task %s has duplicate verification cases", task.ID)
		}
		if hasDuplicates(task.Prerequisites) {
			return nil, fmt.Errorf("task %s has duplicate prerequisites", task.ID)
		}
		indexed[task.ID] = task
	}
	return indexed, nil
}

func greenParents(tasks []Task) ([]Task, error) {
	parents := make([]Task, 0, len(tasks))
	caseOwners := make(map[string]string)
	for _, task := range tasks {
		if isGeneratedBehaviorTask(task.ID) || !strings.EqualFold(task.Phase, "green") {
			continue
		}
		for _, caseID := range task.Cases {
			if strings.TrimSpace(caseID) == "" || strings.TrimSpace(caseID) != caseID {
				return nil, fmt.Errorf("task %s has an empty verification case ID", task.ID)
			}
			if previous, exists := caseOwners[caseID]; exists {
				return nil, fmt.Errorf("multiple Green owners for verification case %s: %s and %s", caseID, previous, task.ID)
			}
			caseOwners[caseID] = task.ID
		}
		if len(task.Cases) != 0 {
			parents = append(parents, task)
		}
	}
	sort.Slice(parents, func(i, j int) bool { return parents[i].ID < parents[j].ID })
	return parents, nil
}

func caseBehaviorIDs(parents []Task) map[string]string {
	ids := make(map[string]string)
	for _, parent := range parents {
		for _, caseID := range parent.Cases {
			ids[caseID] = behaviorID(caseID)
		}
	}
	return ids
}

func caseObligation(parent Task, caseID string, verification map[string]verificationRecord, paths map[string][]string, taskByID map[string]Task, behaviorIDs map[string]string, cycleTasks map[string]bool, manifest generatedManifest) Obligation {
	obligation := Obligation{
		ID:     behaviorID(caseID),
		Parent: parent.ID,
		Cases:  []string{caseID},
	}
	issues := make(map[string]bool)
	if existing, exists := taskByID[obligation.ID+".red"]; exists {
		issues["generated Red ID collides with existing task "+existing.ID] = true
	}
	if existing, exists := taskByID[obligation.ID+".green"]; exists {
		issues["generated Green ID collides with existing task "+existing.ID] = true
	}
	obligation.Prerequisites = parentPrerequisites(parent, taskByID, behaviorIDs, issues, cycleTasks)
	if manifest.Model == "" {
		issues["generated Go manifest has no model revision"] = true
	} else if !isSHA256(manifest.Model) {
		issues["generated Go manifest model revision is not a SHA-256 digest"] = true
	}

	record, exists := verification[caseID]
	if !exists {
		issues["generated Go manifest has no model-backed verification record for "+caseID] = true
	} else {
		obligation.Owner = qualifiedOwner(record.Owner)
		if obligation.Owner == "" {
			issues["verification case "+caseID+" has no model owner"] = true
		}
		if strings.TrimSpace(record.Model) == "" {
			issues["verification case "+caseID+" has no model element"] = true
		}
		if strings.TrimSpace(record.Procedure) == "" {
			issues["verification case "+caseID+" has no modeled procedure"] = true
		}
		if joinedPath(record.Path) == "" {
			issues["verification case "+caseID+" has no generated test path"] = true
		} else if owners := paths[joinedPath(record.Path)]; len(owners) > 1 {
			issues["verification cases "+strings.Join(owners, ", ")+" share one generated test path"] = true
		} else if hash, exists := manifest.Files[joinedPath(record.Path)]; !exists || !isSHA256(hash) {
			issues["verification case "+caseID+" test path is not bound to a generated source hash"] = true
		}
		if len(record.Requirements) == 0 || containsBlank(record.Requirements) {
			issues["verification case "+caseID+" has no linked requirements"] = true
		}
		if strings.TrimSpace(record.Model) != "" && strings.TrimSpace(record.Procedure) != "" &&
			len(record.Requirements) > 0 && !containsBlank(record.Requirements) {
			obligation.Outcome = verificationOutcome(caseID, record)
		}
	}
	if cycleTasks[parent.ID] {
		issues["parent task participates in a prerequisite cycle"] = true
	}
	obligation.Unresolved = joinIssues(issues)
	return obligation
}

func parentPrerequisites(parent Task, taskByID map[string]Task, behaviorIDs map[string]string, issues map[string]bool, cycleTasks map[string]bool) []string {
	prerequisites := append([]string(nil), parent.Prerequisites...)
	for _, prerequisite := range parent.Prerequisites {
		if strings.TrimSpace(prerequisite) == "" || strings.TrimSpace(prerequisite) != prerequisite {
			issues["parent task has a noncanonical prerequisite ID"] = true
		}
		dependency, exists := taskByID[prerequisite]
		if !exists {
			issues["unresolved prerequisite "+prerequisite] = true
			continue
		}
		if cycleTasks[prerequisite] {
			issues["prerequisite "+prerequisite+" participates in a prerequisite cycle"] = true
		}
		if strings.EqualFold(dependency.Phase, "green") && !isGeneratedBehaviorTask(dependency.ID) {
			caseIDs := append([]string(nil), dependency.Cases...)
			sort.Strings(caseIDs)
			for _, caseID := range caseIDs {
				if behaviorID, exists := behaviorIDs[caseID]; exists {
					prerequisites = append(prerequisites, behaviorID+".green")
				} else {
					issues["prerequisite "+prerequisite+" has no discovered verification behavior"] = true
				}
			}
		}
	}
	return uniqueStrings(prerequisites)
}

func aggregateObligation(parent Task, cases []Obligation, taskByID map[string]Task) Obligation {
	caseIDs := make([]string, 0, len(cases))
	owners := make(map[string]bool)
	ownerMissing := false
	issues := make(map[string]bool)
	prerequisites := append([]string(nil), parent.Prerequisites...)
	for _, obligation := range cases {
		caseIDs = append(caseIDs, obligation.Cases[0])
		if obligation.Owner != "" {
			owners[obligation.Owner] = true
		} else {
			ownerMissing = true
		}
		if obligation.Unresolved != "" {
			issues["aggregate contains unresolved case "+obligation.Cases[0]] = true
		}
		prerequisites = append(prerequisites, obligation.ID+".green")
	}
	sort.Strings(caseIDs)
	sort.Strings(prerequisites[len(parent.Prerequisites):])
	ownerNames := make([]string, 0, len(owners))
	for owner := range owners {
		ownerNames = append(ownerNames, owner)
	}
	sort.Strings(ownerNames)
	owner := ""
	if len(ownerNames) == 1 && !ownerMissing {
		owner = ownerNames[0]
	} else {
		issues["aggregate cases do not establish one common owner"] = true
	}
	if strings.TrimSpace(parent.Group) == "" {
		issues["parent task has no group for aggregate acceptance"] = true
	}
	if existing, exists := taskByID[aggregateID(parent.ID)+".red"]; exists {
		issues["generated aggregate Red ID collides with existing task "+existing.ID] = true
	}
	if existing, exists := taskByID[aggregateID(parent.ID)+".green"]; exists {
		issues["generated aggregate Green ID collides with existing task "+existing.ID] = true
	}
	outcome := "All model-backed verification cases for parent " + parent.ID + " pass together."
	if strings.TrimSpace(parent.Group) != "" {
		outcome = "All model-backed verification cases in group " + parent.Group + " for parent " + parent.ID + " pass together."
	}
	return Obligation{
		ID:            aggregateID(parent.ID),
		Parent:        parent.ID,
		Owner:         owner,
		Outcome:       outcome,
		Cases:         caseIDs,
		Prerequisites: uniqueStrings(prerequisites),
		Unresolved:    joinIssues(issues),
	}
}

func verificationOutcome(caseID string, record verificationRecord) string {
	return "Model-backed case " + caseID + " passes through procedure " + record.Procedure +
		" for model element " + record.Model + " and requirements " + strings.Join(record.Requirements, ", ") + "."
}

func qualifiedOwner(owner []string) string {
	if len(owner) == 0 {
		return ""
	}
	for _, part := range owner {
		if strings.TrimSpace(part) == "" || strings.TrimSpace(part) != part {
			return ""
		}
	}
	return strings.Join(owner, ".")
}

func joinedPath(path []string) string {
	if len(path) == 0 {
		return ""
	}
	for _, part := range path {
		if strings.TrimSpace(part) == "" || strings.TrimSpace(part) != part || strings.ContainsAny(part, "/\\") || part == "." || part == ".." {
			return ""
		}
	}
	return strings.Join(path, "/")
}

func behaviorID(caseID string) string { return "Behavior." + escapeIDPart(caseID) }

func aggregateID(parent string) string { return "Behavior.Aggregate." + escapeIDPart(parent) }

func escapeIDPart(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '.' || char == '-' {
			builder.WriteRune(char)
		} else {
			builder.WriteString(fmt.Sprintf("_%x_", char))
		}
	}
	return builder.String()
}

func joinIssues(issues map[string]bool) string {
	if len(issues) == 0 {
		return ""
	}
	values := make([]string, 0, len(issues))
	for issue := range issues {
		values = append(values, issue)
	}
	sort.Strings(values)
	return strings.Join(values, "; ")
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func hasDuplicates(values []string) bool {
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if seen[value] {
			return true
		}
		seen[value] = true
	}
	return false
}

func isGeneratedBehaviorTask(id string) bool { return strings.HasPrefix(id, "Behavior.") }

func containsBlank(values []string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return true
		}
	}
	return false
}

func isSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func cyclicTasks(tasks map[string]Task) map[string]bool {
	const (
		unseen = 0
		active = 1
		ready  = 2
	)
	state := make(map[string]int, len(tasks))
	stack := make([]string, 0, len(tasks))
	cyclic := make(map[string]bool)
	var visit func(string)
	visit = func(id string) {
		state[id] = active
		stack = append(stack, id)
		for _, prerequisite := range tasks[id].Prerequisites {
			if _, exists := tasks[prerequisite]; !exists {
				continue
			}
			switch state[prerequisite] {
			case unseen:
				visit(prerequisite)
			case active:
				for index := len(stack) - 1; index >= 0; index-- {
					cyclic[stack[index]] = true
					if stack[index] == prerequisite {
						break
					}
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = ready
	}
	ids := make([]string, 0, len(tasks))
	for id := range tasks {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if state[id] == unseen {
			visit(id)
		}
	}
	return cyclic
}
