//go:build darwin && arm64 && syseng_native_go_test

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type nativeGoInterviewNeeds struct {
	ProblemContext       string   `json:"problemContext"`
	AffectedStakeholders []string `json:"affectedStakeholders"`
	DesiredOutcomes      []string `json:"desiredOutcomes"`
	Rationale            []string `json:"rationale"`
	Examples             []string `json:"examples"`
	SignsOfSuccess       []string `json:"signsOfSuccess"`
	KnownConstraints     []string `json:"knownConstraints"`
	OpenQuestions        []string `json:"openQuestions"`
}

type nativeGoInterviewInput struct {
	ProblemInput struct {
		Text                         string   `json:"text"`
		SupportingMaterialReferences []string `json:"supportingMaterialReferences"`
	} `json:"problemInput"`
	NeedsInput nativeGoInterviewNeeds `json:"needsInput"`
}

func TestNativeCompleteInterview(t *testing.T) {
	inputs := nativeGoInputsFor(t, false, false)
	root := t.TempDir()
	_, snapshots := nativeGoMakeSnapshots(t, inputs, filepath.Join(root, "snapshots"))
	binary := nativeGoBuildSyseng(t, inputs, filepath.Join(root, "syseng"))
	for _, name := range []string{"off", "denied", "allowed"} {
		name := name
		t.Run(name, func(t *testing.T) {
			caseRoot := filepath.Join(root, name)
			if err := os.Mkdir(caseRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			config := nativeGoHostConfig(t, inputs, caseRoot, snapshots)
			allow := name == "allowed"
			if allow {
				nativeGoAddDesignPolicy(config, true)
			}
			configPath := filepath.Join(caseRoot, "native.json")
			writeNativeGoConfig(t, configPath, config, nil)
			env := map[string]string{}
			if name != "off" {
				env["SYSENG_ENABLE_NATIVE_DESIGN"] = "1"
			}
			client := startNativeGoHost(t, binary, caseRoot, configPath, env)
			tools, err := client.initialize()
			if err != nil {
				t.Fatal(err)
			}
			switch name {
			case "off":
				nativeGoDisabledDesign(t, client, tools)
			case "denied":
				before := nativeGoSQLiteTables(t, config["RecordsPath"].(string))
				nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, mustNativeGoMap(t, nativeGoInterview())))
				if after := nativeGoSQLiteTables(t, config["RecordsPath"].(string)); !jsonEqual(after, before) {
					t.Fatalf("denied interview changed Records: before=%v after=%v", before, after)
				}
			case "allowed":
				nativeGoEnabledCompleteInterview(t, client, tools, config["RecordsPath"].(string))
			}
			if err := client.close(); err != nil {
				t.Fatal(err)
			}
			if name == "denied" && len(nativeGoOwnerEvents(nativeGoHostEvents(t, client.logPath))) != 0 {
				t.Fatal("denied interview reached Design Control")
			}
			if name == "allowed" {
				verifyNativeGoCompleteInterviewOwner(t, nativeGoHostEvents(t, client.logPath))
			}
		})
	}
}

func nativeGoProblem() map[string]any {
	return map[string]any{"problemInput": map[string]any{"text": "Design a passive airflow monitor."}}
}

func nativeGoInterview() nativeGoInterviewInput {
	input := nativeGoInterviewInput{}
	input.ProblemInput.Text = "Design a passive airflow monitor."
	input.ProblemInput.SupportingMaterialReferences = []string{}
	input.NeedsInput = nativeGoInterviewNeeds{
		ProblemContext: "Monitor passive airflow at a facility.", AffectedStakeholders: []string{"facility operator"},
		DesiredOutcomes: []string{"Detect inadequate flow"}, Rationale: []string{"Reduce undetected interruption"},
		Examples: []string{}, SignsOfSuccess: []string{}, KnownConstraints: []string{}, OpenQuestions: []string{},
	}
	return input
}

func nativeGoEnabledCompleteInterview(t *testing.T, client *nativeGoClient, tools map[string]map[string]any, recordsPath string) {
	t.Helper()
	tool, ok := tools[nativeGoDesign]
	if !ok {
		t.Fatalf("design tool missing: %v", tools)
	}
	properties := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if properties["needsInput"] == nil {
		t.Fatalf("complete interview input is missing: %v", properties)
	}
	source := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoTool, map[string]any{
		"model": map[string]any{"snapshotKey": "and", "modelEntry": nativeGoEntry}, "targetLanguage": "Go",
	}))
	if files, ok := source["files"].([]any); !ok || len(files) == 0 {
		t.Fatalf("native source call failed: %v", source)
	}
	question := map[string]any{"outcome": "question", "reason": "required needs information is missing"}
	if result := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, nativeGoProblem())); !jsonEqual(result, question) {
		t.Fatalf("problem-only interview reply = %v", result)
	}
	before := nativeGoSQLiteTables(t, recordsPath)
	interview := nativeGoInterview()
	result := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, mustNativeGoMap(t, interview)))
	awaiting := map[string]any{"outcome": "question", "reason": "the next selected stage is awaiting its inputs"}
	if !jsonEqual(result, awaiting) {
		t.Fatalf("complete interview reply = %v, want %v", result, awaiting)
	}
	if after := nativeGoSQLiteTables(t, recordsPath); !jsonEqual(after, before) {
		t.Fatalf("complete interview changed project Records: before=%v after=%v", before, after)
	}
	malformed := mustNativeGoMap(t, interview)
	needs := malformed["needsInput"].(map[string]any)
	needs["unexpected"] = "not modeled"
	nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, malformed))
	incomplete := mustNativeGoMap(t, interview)
	incompleteNeeds := incomplete["needsInput"].(map[string]any)
	incompleteNeeds["rationale"] = []any{}
	if result := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, incomplete)); !jsonEqual(result, question) {
		t.Fatalf("incomplete interview reply = %v, want %v", result, question)
	}
	if after := nativeGoSQLiteTables(t, recordsPath); !jsonEqual(after, before) {
		t.Fatalf("interview controls changed project Records: before=%v after=%v", before, after)
	}
}

func mustNativeGoMap(t *testing.T, value any) map[string]any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func nativeGoOwnerEvents(events []map[string]any) []map[string]any {
	var result []map[string]any
	for _, event := range events {
		if event["sysengNativeDesign"] == "owner settled" {
			result = append(result, event)
		}
	}
	return result
}

func verifyNativeGoCompleteInterviewOwner(t *testing.T, events []map[string]any) {
	t.Helper()
	owners := nativeGoOwnerEvents(events)
	if len(owners) != 3 {
		t.Fatalf("native owner events = %v", owners)
	}
	interview := nativeGoInterview()
	canonical, err := json.Marshal(interview)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(append(append([]byte(nativeGoDesign), 0), canonical...))
	wantFingerprint := hex.EncodeToString(digest[:])
	var matchingOwners []map[string]any
	for _, item := range owners {
		if item["fingerprint"] == wantFingerprint {
			matchingOwners = append(matchingOwners, item)
		}
	}
	if len(matchingOwners) != 1 {
		t.Fatalf("complete interview owner fingerprint %s matched %d events: %v", wantFingerprint, len(matchingOwners), owners)
	}
	owner := matchingOwners[0]
	attemptID, attemptOK := owner["attemptId"].(string)
	invocationID, invocationOK := owner["invocationId"].(string)
	if owner["project"] != "native-source" || owner["principal"] != "native-agent" || owner["role"] != "agent" || !attemptOK || attemptID == "" || !invocationOK || invocationID == "" || owner["captureAction"] != "captureRequiredInformation" || owner["orderAction"] != "selectOrder" {
		t.Fatalf("complete interview owner evidence = %v", owner)
	}
	observation, err := nativeGoMatchingObservation(events, attemptID)
	if err != nil {
		t.Fatalf("complete interview report is not paired to owner attempt: %v", err)
	}
	if observation["decision"] != "passed" || !jsonEqual(observation["effectOutcomes"], []any{"effect produced"}) {
		t.Fatalf("complete interview report = %v", observation)
	}
}
