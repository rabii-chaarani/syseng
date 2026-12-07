package codexAdapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	artifactcontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/artifactGeneration/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

const (
	componentStructureTool = "syseng_component_structure"
	repositoryScaffoldTool = "syseng_repository_scaffold"
	sourceGenerationTool   = "syseng_generate_source"
	selectTestsTool        = "syseng_select_tests"
	locateEditTargetsTool  = "syseng_locate_edit_targets"
)

func exactJSONFields(data []byte, allowed ...string) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	if token != json.Delim('{') {
		return nil, errors.New("JSON value must be an object")
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		field, ok := token.(string)
		if !ok {
			return nil, errors.New("expected JSON object field")
		}
		if !slices.Contains(allowed, field) {
			return nil, fmt.Errorf("unknown or noncanonical JSON field %q", field)
		}
		if _, ok := fields[field]; ok {
			return nil, fmt.Errorf("duplicate JSON field %q", field)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		fields[field] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("JSON object contains trailing values")
		}
		return nil, err
	}
	return fields, nil
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Result struct {
	StructuredContent contracts.ComponentStructureReply `json:"structuredContent"`
	Content           []ContentBlock                    `json:"content"`
}

type ScaffoldResult struct {
	StructuredContent contracts.ScaffoldReply `json:"structuredContent"`
	Content           []ContentBlock          `json:"content"`
}

type SourceGenerationResult struct {
	StructuredContent contracts.SourceGenerationReply `json:"structuredContent"`
	Content           []ContentBlock                  `json:"content"`
}

type TestSelectionResult struct {
	StructuredContent contracts.TestSelectionReply `json:"structuredContent"`
	Content           []ContentBlock               `json:"content"`
}

type EditLocationResult struct {
	StructuredContent contracts.EditLocationReply `json:"structuredContent"`
	Content           []ContentBlock              `json:"content"`
}

func Call(ctx context.Context, tool string, arguments json.RawMessage, observed *contracts.AgentAttempt, dispatch func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)) (Result, error) {
	if tool != componentStructureTool {
		return Result{}, fmt.Errorf("unsupported tool %q", tool)
	}
	if ctx == nil || observed == nil || dispatch == nil {
		return Result{}, errors.New("context, observed attempt, and dispatcher are required")
	}

	var request contracts.GenerateComponentStructure
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return Result{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return Result{}, errors.New("arguments contain multiple JSON values")
		}
		return Result{}, fmt.Errorf("decode trailing arguments: %w", err)
	}
	fields, err := exactJSONFields(arguments, "model", "selection", "intendedUse")
	if err != nil {
		return Result{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if model, ok := fields["model"]; ok {
		if _, err := exactJSONFields(model, "modelEntry", "snapshotKey"); err != nil {
			return Result{}, fmt.Errorf("decode %s model selection: %w", tool, err)
		}
	}
	if strings.TrimSpace(request.Model.ModelEntry) == "" || strings.TrimSpace(request.Model.SnapshotKey) == "" {
		return Result{}, errors.New("model entry and snapshot key are required")
	}
	if request.IntendedUse != artifactcontracts.StructureUseSetup && request.IntendedUse != artifactcontracts.StructureUseComparison {
		return Result{}, fmt.Errorf("unsupported intendedUse %q", request.IntendedUse)
	}

	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	reply, err := dispatch(ctx, contracts.AgentDispatch{Attempt: *observed, Request: request})
	if err != nil {
		return Result{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	structure, ok := reply.(contracts.ComponentStructureReply)
	if !ok {
		return Result{}, fmt.Errorf("dispatch %s returned %T, want ComponentStructureReply", tool, reply)
	}
	if (structure.Structure == nil) == (structure.Failure == nil) {
		return Result{}, errors.New("component structure reply must contain exactly one of structure or failure")
	}
	text, err := json.Marshal(structure)
	if err != nil {
		return Result{}, fmt.Errorf("encode %s reply: %w", tool, err)
	}
	return Result{
		StructuredContent: structure,
		Content:           []ContentBlock{{Type: "text", Text: string(text)}},
	}, nil
}

// validJSONUnicode checks that a syntactically valid JSON document preserves Unicode values.
func validJSONUnicode(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for index := 0; index < len(data); index++ {
		if data[index] != '\\' {
			continue
		}
		index++
		if data[index] != 'u' {
			continue
		}
		unit, _ := strconv.ParseUint(string(data[index+1:index+5]), 16, 16)
		index += 4
		if unit < 0xD800 || unit > 0xDFFF {
			continue
		}
		if unit >= 0xDC00 || index+6 >= len(data) || data[index+1] != '\\' || data[index+2] != 'u' {
			return false
		}
		low, err := strconv.ParseUint(string(data[index+3:index+7]), 16, 16)
		if err != nil || low < 0xDC00 || low > 0xDFFF {
			return false
		}
		index += 6
	}
	return true
}

func CallRepositoryScaffold(ctx context.Context, tool string, arguments json.RawMessage, observed *contracts.AgentAttempt, enabled bool, dispatch func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)) (ScaffoldResult, error) {
	if tool != repositoryScaffoldTool {
		return ScaffoldResult{}, fmt.Errorf("unsupported tool %q", tool)
	}
	if ctx == nil || observed == nil || dispatch == nil {
		return ScaffoldResult{}, errors.New("context, observed attempt, and dispatcher are required")
	}
	if !enabled {
		return ScaffoldResult{}, errors.New("repository scaffold tool is disabled")
	}

	var request contracts.GenerateScaffold
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return ScaffoldResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return ScaffoldResult{}, errors.New("arguments contain multiple JSON values")
		}
		return ScaffoldResult{}, fmt.Errorf("decode trailing arguments: %w", err)
	}
	if !validJSONUnicode(arguments) {
		return ScaffoldResult{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	fields, err := exactJSONFields(arguments, "model")
	if err != nil {
		return ScaffoldResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if model, ok := fields["model"]; ok {
		if _, err := exactJSONFields(model, "modelEntry", "snapshotKey"); err != nil {
			return ScaffoldResult{}, fmt.Errorf("decode %s model selection: %w", tool, err)
		}
	}
	if strings.TrimSpace(request.Model.ModelEntry) == "" || strings.TrimSpace(request.Model.SnapshotKey) == "" {
		return ScaffoldResult{}, errors.New("model entry and snapshot key are required")
	}
	if err := ctx.Err(); err != nil {
		return ScaffoldResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	reply, err := dispatch(ctx, contracts.AgentDispatch{Attempt: *observed, Request: request})
	if err != nil {
		return ScaffoldResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	scaffold, ok := reply.(contracts.ScaffoldReply)
	if !ok {
		return ScaffoldResult{}, fmt.Errorf("dispatch %s returned %T, want ScaffoldReply", tool, reply)
	}
	if (scaffold.Scaffold == nil) == (scaffold.Blocker == nil) {
		return ScaffoldResult{}, errors.New("scaffold reply must contain exactly one of scaffold or blocker")
	}
	text, err := json.Marshal(scaffold)
	if err != nil {
		return ScaffoldResult{}, fmt.Errorf("encode %s reply: %w", tool, err)
	}
	return ScaffoldResult{
		StructuredContent: scaffold,
		Content:           []ContentBlock{{Type: "text", Text: string(text)}},
	}, nil
}

func CallSelectTests(ctx context.Context, tool string, arguments json.RawMessage, observed *contracts.AgentAttempt, enabled bool, dispatch func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)) (TestSelectionResult, error) {
	if tool != selectTestsTool {
		return TestSelectionResult{}, fmt.Errorf("unsupported tool %q", tool)
	}
	if ctx == nil || observed == nil || dispatch == nil {
		return TestSelectionResult{}, errors.New("context, observed attempt, and dispatcher are required")
	}
	if !enabled {
		return TestSelectionResult{}, errors.New("test selection tool is disabled")
	}

	var request contracts.SelectTests
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return TestSelectionResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return TestSelectionResult{}, errors.New("arguments contain multiple JSON values")
		}
		return TestSelectionResult{}, fmt.Errorf("decode trailing arguments: %w", err)
	}
	if !validJSONUnicode(arguments) {
		return TestSelectionResult{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	fields, err := exactJSONFields(arguments, "repository", "changedPaths")
	if err != nil {
		return TestSelectionResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	repository, present := fields["repository"]
	if !present {
		return TestSelectionResult{}, errors.New("repository is required")
	}
	repositoryFields, err := exactJSONFields(repository, "snapshotKey")
	if err != nil {
		return TestSelectionResult{}, fmt.Errorf("decode %s repository selection: %w", tool, err)
	}
	if _, present := repositoryFields["snapshotKey"]; !present {
		return TestSelectionResult{}, errors.New("repository snapshot key is required")
	}
	changedPaths, present := fields["changedPaths"]
	if !present {
		return TestSelectionResult{}, errors.New("changed paths are required")
	}
	var paths []*string
	if err := json.Unmarshal(changedPaths, &paths); err != nil {
		return TestSelectionResult{}, fmt.Errorf("decode %s changed paths: %w", tool, err)
	}
	for _, path := range paths {
		if path == nil {
			return TestSelectionResult{}, errors.New("changed path elements must be strings")
		}
	}
	if strings.TrimSpace(request.Repository.SnapshotKey) == "" {
		return TestSelectionResult{}, errors.New("repository snapshot key is required")
	}
	if err := ctx.Err(); err != nil {
		return TestSelectionResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	reply, err := dispatch(ctx, contracts.AgentDispatch{Attempt: *observed, Request: request})
	if err != nil {
		return TestSelectionResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	selection, ok := reply.(contracts.TestSelectionReply)
	if !ok {
		return TestSelectionResult{}, fmt.Errorf("dispatch %s returned %T, want TestSelectionReply", tool, reply)
	}
	text, err := json.Marshal(selection)
	if err != nil {
		return TestSelectionResult{}, fmt.Errorf("encode %s reply: %w", tool, err)
	}
	return TestSelectionResult{
		StructuredContent: selection,
		Content:           []ContentBlock{{Type: "text", Text: string(text)}},
	}, nil
}

func CallLocateEditTargets(ctx context.Context, tool string, arguments json.RawMessage, observed *contracts.AgentAttempt, enabled bool, dispatch func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)) (EditLocationResult, error) {
	if tool != locateEditTargetsTool {
		return EditLocationResult{}, fmt.Errorf("unsupported tool %q", tool)
	}
	if ctx == nil || observed == nil || dispatch == nil {
		return EditLocationResult{}, errors.New("context, observed attempt, and dispatcher are required")
	}
	if !enabled {
		return EditLocationResult{}, errors.New("edit target location tool is disabled")
	}

	var request contracts.LocateEditTargets
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return EditLocationResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return EditLocationResult{}, errors.New("arguments contain multiple JSON values")
		}
		return EditLocationResult{}, fmt.Errorf("decode trailing arguments: %w", err)
	}
	if !validJSONUnicode(arguments) {
		return EditLocationResult{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	fields, err := exactJSONFields(arguments, "repository", "intent")
	if err != nil {
		return EditLocationResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	repository, present := fields["repository"]
	if !present {
		return EditLocationResult{}, errors.New("repository is required")
	}
	repositoryFields, err := exactJSONFields(repository, "snapshotKey")
	if err != nil {
		return EditLocationResult{}, fmt.Errorf("decode %s repository selection: %w", tool, err)
	}
	if _, present := repositoryFields["snapshotKey"]; !present || strings.TrimSpace(request.Repository.SnapshotKey) == "" {
		return EditLocationResult{}, errors.New("repository snapshot key is required")
	}
	intent, present := fields["intent"]
	if !present {
		return EditLocationResult{}, errors.New("intent is required")
	}
	intentFields, err := exactJSONFields(intent, "requiredRoles", "openQuestions")
	if err != nil {
		return EditLocationResult{}, fmt.Errorf("decode %s intent: %w", tool, err)
	}
	for _, field := range []string{"requiredRoles", "openQuestions"} {
		values, present := intentFields[field]
		if !present {
			return EditLocationResult{}, fmt.Errorf("intent %s is required", field)
		}
		values = bytes.TrimSpace(values)
		if len(values) == 0 || values[0] != '[' {
			return EditLocationResult{}, fmt.Errorf("intent %s must be an array of strings", field)
		}
		var elements []*string
		if err := json.Unmarshal(values, &elements); err != nil {
			return EditLocationResult{}, fmt.Errorf("decode %s intent %s: %w", tool, field, err)
		}
		for _, element := range elements {
			if element == nil {
				return EditLocationResult{}, fmt.Errorf("intent %s elements must be strings", field)
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return EditLocationResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	reply, err := dispatch(ctx, contracts.AgentDispatch{Attempt: *observed, Request: request})
	if err != nil {
		return EditLocationResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	locations, ok := reply.(contracts.EditLocationReply)
	if !ok {
		return EditLocationResult{}, fmt.Errorf("dispatch %s returned %T, want EditLocationReply", tool, reply)
	}
	text, err := json.Marshal(locations)
	if err != nil {
		return EditLocationResult{}, fmt.Errorf("encode %s reply: %w", tool, err)
	}
	return EditLocationResult{
		StructuredContent: locations,
		Content:           []ContentBlock{{Type: "text", Text: string(text)}},
	}, nil
}

func CallGenerateSource(ctx context.Context, tool string, arguments json.RawMessage, observed *contracts.AgentAttempt, enabled bool, dispatch func(context.Context, contracts.AgentDispatch) (contracts.WorkflowReply, error)) (SourceGenerationResult, error) {
	if tool != sourceGenerationTool {
		return SourceGenerationResult{}, fmt.Errorf("unsupported tool %q", tool)
	}
	if ctx == nil || observed == nil || dispatch == nil {
		return SourceGenerationResult{}, errors.New("context, observed attempt, and dispatcher are required")
	}
	if !enabled {
		return SourceGenerationResult{}, errors.New("source generation tool is disabled")
	}

	var request contracts.GenerateSource
	decoder := json.NewDecoder(bytes.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return SourceGenerationResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return SourceGenerationResult{}, errors.New("arguments contain multiple JSON values")
		}
		return SourceGenerationResult{}, fmt.Errorf("decode trailing arguments: %w", err)
	}
	if !validJSONUnicode(arguments) {
		return SourceGenerationResult{}, fmt.Errorf("decode %s arguments: malformed Unicode", tool)
	}
	fields, err := exactJSONFields(arguments, "model", "targetLanguage")
	if err != nil {
		return SourceGenerationResult{}, fmt.Errorf("decode %s arguments: %w", tool, err)
	}
	if model, ok := fields["model"]; ok {
		if _, err := exactJSONFields(model, "modelEntry", "snapshotKey"); err != nil {
			return SourceGenerationResult{}, fmt.Errorf("decode %s model selection: %w", tool, err)
		}
	}
	if strings.TrimSpace(request.Model.ModelEntry) == "" || strings.TrimSpace(request.Model.SnapshotKey) == "" {
		return SourceGenerationResult{}, errors.New("model entry and snapshot key are required")
	}
	language, present := fields["targetLanguage"]
	if !present || bytes.Equal(bytes.TrimSpace(language), []byte("null")) {
		return SourceGenerationResult{}, errors.New("target language must be a JSON string")
	}
	if err := ctx.Err(); err != nil {
		return SourceGenerationResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	reply, err := dispatch(ctx, contracts.AgentDispatch{Attempt: *observed, Request: request})
	if err != nil {
		return SourceGenerationResult{}, fmt.Errorf("dispatch %s: %w", tool, err)
	}
	source, ok := reply.(contracts.SourceGenerationReply)
	if !ok {
		return SourceGenerationResult{}, fmt.Errorf("dispatch %s returned %T, want SourceGenerationReply", tool, reply)
	}
	text, err := json.Marshal(source)
	if err != nil {
		return SourceGenerationResult{}, fmt.Errorf("encode %s reply: %w", tool, err)
	}
	return SourceGenerationResult{
		StructuredContent: source,
		Content:           []ContentBlock{{Type: "text", Text: string(text)}},
	}, nil
}
