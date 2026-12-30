//go:build darwin && arm64 && syseng_native_go_test

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeDesignRoute(t *testing.T) {
	inputs := nativeGoInputsFor(t, false, false)
	root := t.TempDir()
	_, snapshots := nativeGoMakeSnapshots(t, inputs, filepath.Join(root, "snapshots"))
	binary := nativeGoBuildSyseng(t, inputs, filepath.Join(root, "syseng"))
	for _, scenario := range []struct {
		name          string
		enabled       bool
		allowDesign   bool
		stepPermits   bool
		governedDraft bool
		verify        func(*testing.T, *nativeGoClient, map[string]map[string]any)
	}{
		{"disabled", false, false, false, false, nativeGoDisabledDesign},
		{"discovery", true, false, false, false, nativeGoDesignDiscovery},
		{"denied", true, false, false, false, nativeGoDesignDenied},
		{"allowed", true, true, true, false, nativeGoDesignAllowed},
		{"draft", true, true, true, true, nativeGoDesignDraftUnavailable},
	} {
		scenario := scenario
		t.Run(scenario.name, func(t *testing.T) {
			caseRoot := filepath.Join(root, scenario.name)
			if err := os.Mkdir(caseRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			config := nativeGoHostConfig(t, inputs, caseRoot, snapshots)
			if scenario.allowDesign {
				nativeGoAddDesignPolicy(config, scenario.stepPermits)
			}
			configPath := filepath.Join(caseRoot, "native.json")
			writeNativeGoConfig(t, configPath, config, nil)
			env := map[string]string{}
			if scenario.enabled {
				env["SYSENG_ENABLE_NATIVE_DESIGN"] = "1"
			}
			if scenario.governedDraft {
				env["SYSENG_ENABLE_GOVERNED_DRAFT"] = "1"
			}
			client := startNativeGoHost(t, binary, caseRoot, configPath, env)
			tools, err := client.initialize()
			if err != nil {
				t.Fatal(err)
			}
			scenario.verify(t, client, tools)
			if err := client.close(); err != nil {
				t.Fatalf("close native host: %v", err)
			}
			if scenario.governedDraft {
				for _, recordType := range nativeGoRecordTypes(t, config["RecordsPath"].(string)) {
					if strings.HasPrefix(strings.ToLower(recordType), "uc01-") {
						t.Fatalf("unavailable draft route wrote project state %q", recordType)
					}
				}
				verifyNativeGoDraftRoute(t, nativeGoHostEvents(t, client.logPath))
			}
		})
	}
}

func verifyNativeGoDraftRoute(t *testing.T, events []map[string]any) {
	t.Helper()
	var settled []map[string]any
	for _, event := range events {
		if event["sysengNativeDraft"] == "missing protected draft authority" {
			settled = append(settled, event)
		}
	}
	if len(settled) != 1 || settled[0]["write"] != "noAttempt" {
		t.Fatalf("draft route authority event = %v", settled)
	}
	attemptID, ok := settled[0]["attemptId"].(string)
	if !ok || attemptID == "" {
		t.Fatalf("draft route authority has no attempt ID: %v", settled[0])
	}
	paired, err := nativeGoMatchingObservation(events, attemptID)
	if err != nil {
		t.Fatalf("draft route attempt did not pair exactly once: %v", err)
	}
	var observations []map[string]any
	for _, event := range events {
		if observation, ok := event["sysengObservation"].(map[string]any); ok && observation["attemptId"] == attemptID {
			observations = append(observations, observation)
		}
	}
	if len(observations) != 1 || !jsonEqual(observations[0], paired) || !jsonEqual(observations[0]["effectOutcomes"], []any{"effect produced"}) {
		t.Fatalf("draft route observation does not pair one noAttempt effect: %v", observations)
	}
}

func nativeGoDisabledDesign(t *testing.T, client *nativeGoClient, tools map[string]map[string]any) {
	t.Helper()
	if _, ok := tools[nativeGoTool]; !ok {
		t.Fatalf("native Go source tool missing: %v", tools)
	}
	if _, ok := tools[nativeGoDesign]; ok {
		t.Fatalf("disabled design route is discoverable: %v", tools)
	}
	nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, map[string]any{
		"problemInput": map[string]any{"text": "Design a passive airflow monitor."},
	}))
	sourceFrame := mustNativeGoCall(t, client, nativeGoTool, map[string]any{
		"model": map[string]any{"snapshotKey": "and", "modelEntry": nativeGoEntry}, "targetLanguage": "Go",
	})
	if result, ok := sourceFrame["result"].(map[string]any); ok && nativeGoTruthy(result["isError"]) {
		diagnostics, _ := os.ReadFile(client.logPath)
		t.Fatalf("native source route refused the synthetic source request: frame=%v host-log=%s", sourceFrame, diagnostics)
	}
	source := nativeGoResultContent(t, sourceFrame)
	if files, ok := source["files"].([]any); !ok || len(files) == 0 {
		t.Fatalf("source generation did not run while design was disabled: %v", source)
	}
}

func nativeGoDesignDiscovery(t *testing.T, _ *nativeGoClient, tools map[string]map[string]any) {
	t.Helper()
	if _, ok := tools[nativeGoTool]; !ok {
		t.Fatalf("native Go source tool missing from discovery: %v", tools)
	}
	tool, ok := tools[nativeGoDesign]
	if !ok {
		t.Fatalf("enabled design route is missing from discovery: %v", tools)
	}
	properties := tool["inputSchema"].(map[string]any)["properties"].(map[string]any)
	if len(properties) != 2 || properties["problemInput"] == nil || properties["needsInput"] == nil {
		t.Fatalf("unexpected discovery schema: %v", properties)
	}
}

func nativeGoDesignDenied(t *testing.T, client *nativeGoClient, _ map[string]map[string]any) {
	t.Helper()
	nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, map[string]any{
		"problemInput": map[string]any{"text": "Design a passive airflow monitor."},
	}))
}

func nativeGoDesignAllowed(t *testing.T, client *nativeGoClient, _ map[string]map[string]any) {
	t.Helper()
	draft := map[string]any{
		"stageName": "Behaviour", "baseRevision": "candidate",
		"files": []any{map[string]any{"path": "model/draft.sysml", "contents": "package Draft {}"}},
	}
	for _, rejected := range []map[string]any{
		{"problemInput": map[string]any{"text": float64(1)}},
		{"problemInput": map[string]any{"text": "Design a passive airflow monitor."}, "draft": draft},
	} {
		nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, rejected))
	}
	result := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, map[string]any{
		"problemInput": map[string]any{"text": "Design a passive airflow monitor."},
	}))
	want := map[string]any{"outcome": "question", "reason": "required needs information is missing"}
	if !jsonEqual(result, want) {
		t.Fatalf("design route reply = %v, want %v", result, want)
	}
}

func nativeGoDesignDraftUnavailable(t *testing.T, client *nativeGoClient, tools map[string]map[string]any) {
	t.Helper()
	properties := tools[nativeGoDesign]["inputSchema"].(map[string]any)["properties"].(map[string]any)
	draft := map[string]any{
		"stageName": "Needs", "baseRevision": "and",
		"files": []any{map[string]any{"path": "model/draft.sysml", "contents": "package Draft {}"}},
	}
	for _, invalid := range []map[string]any{
		{"draft": map[string]any{"stageName": "Needs", "baseRevision": "and", "files": []any{}}},
		{"draft": map[string]any{"stageName": "Needs", "baseRevision": "and", "files": []any{map[string]any{"path": "model/draft.sysml", "contents": "package Draft {}"}}, "authority": "client"}},
		{"draft": draft, "simulation": map[string]any{}},
		{"draft": map[string]any{"stageName": "Needs", "baseRevision": "and", "files": []any{map[string]any{"path": "x"}}}},
	} {
		nativeGoNoReply(t, mustNativeGoCall(t, client, nativeGoDesign, invalid))
	}
	arguments := map[string]any{"problemInput": map[string]any{"text": "Design a passive airflow monitor."}, "draft": draft}
	result := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, arguments))
	want := map[string]any{"outcome": "unavailable", "reason": "current draft preparation is unavailable"}
	if !jsonEqual(result, want) || len(properties) != 3 || properties["problemInput"] == nil || properties["needsInput"] == nil || properties["draft"] == nil {
		t.Fatalf("unavailable draft reply/schema = %v/%v, want %v and draft input", result, properties, want)
	}
	question := nativeGoResultContent(t, mustNativeGoCall(t, client, nativeGoDesign, map[string]any{
		"problemInput": map[string]any{"text": "Design a passive airflow monitor."},
	}))
	if !jsonEqual(question, map[string]any{"outcome": "question", "reason": "required needs information is missing"}) {
		t.Fatalf("normal design route changed after draft refusal: %v", question)
	}
}

func mustNativeGoCall(t *testing.T, client *nativeGoClient, tool string, arguments map[string]any) map[string]any {
	t.Helper()
	frame, err := client.call(tool, arguments)
	if err != nil {
		t.Fatalf("call %s: %v: %v", tool, err, frame)
	}
	return frame
}
